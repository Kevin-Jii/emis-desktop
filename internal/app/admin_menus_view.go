package app

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"emis-desktop/internal/api"
	"emis-desktop/internal/loading"
	"github.com/egoist/mygo/ui"
)

type projectMenuTreeNode struct {
	Menu  api.ProjectMenu
	Depth int
}

func projectMenuTree(menus []api.ProjectMenu) []projectMenuTreeNode {
	byParent := make(map[int64][]api.ProjectMenu)
	known := make(map[int64]bool, len(menus))
	for _, menu := range menus {
		known[menu.ID] = true
	}
	for _, menu := range menus {
		parentID := menu.ParentID
		if parentID == menu.ID || (parentID > 0 && !known[parentID]) {
			parentID = 0
		}
		byParent[parentID] = append(byParent[parentID], menu)
	}
	for parentID := range byParent {
		sort.SliceStable(byParent[parentID], func(i, j int) bool {
			if byParent[parentID][i].Order != byParent[parentID][j].Order {
				return byParent[parentID][i].Order < byParent[parentID][j].Order
			}
			return byParent[parentID][i].ID < byParent[parentID][j].ID
		})
	}
	result := make([]projectMenuTreeNode, 0, len(menus))
	visited := make(map[int64]bool, len(menus))
	var walk func(int64, int)
	walk = func(parentID int64, depth int) {
		for _, menu := range byParent[parentID] {
			if visited[menu.ID] {
				continue
			}
			visited[menu.ID] = true
			result = append(result, projectMenuTreeNode{Menu: menu, Depth: depth})
			walk(menu.ID, depth+1)
		}
	}
	walk(0, 0)
	// 防御历史循环数据：仍展示未遍历节点，但绝不递归死循环。
	remaining := append([]api.ProjectMenu(nil), menus...)
	sort.SliceStable(remaining, func(i, j int) bool { return remaining[i].ID < remaining[j].ID })
	for _, menu := range remaining {
		if !visited[menu.ID] {
			walk(menu.ParentID, 0)
			if !visited[menu.ID] {
				result = append(result, projectMenuTreeNode{Menu: menu})
				visited[menu.ID] = true
				walk(menu.ID, 1)
			}
		}
	}
	return result
}

func projectMenuHasChildren(menus []api.ProjectMenu) map[int64]bool {
	has := map[int64]bool{}
	tree := projectMenuTree(menus)
	for i, node := range tree {
		if i+1 < len(tree) && tree[i+1].Depth == node.Depth+1 {
			has[node.Menu.ID] = true
		}
	}
	return has
}

func projectMenuVisibleTree(menus []api.ProjectMenu, collapsed map[int64]bool) []projectMenuTreeNode {
	tree := projectMenuTree(menus)
	visible := make([]projectMenuTreeNode, 0, len(tree))
	skipDepth := -1
	for _, node := range tree {
		if skipDepth >= 0 {
			if node.Depth > skipDepth {
				continue
			}
			skipDepth = -1
		}
		visible = append(visible, node)
		if collapsed[node.Menu.ID] {
			skipDepth = node.Depth
		}
	}
	return visible
}

func projectMenuTypeLabel(code string) string {
	switch code {
	case "M":
		return "目录（M）"
	case "F":
		return "按钮（F）"
	default:
		return "菜单（C）"
	}
}

func projectMenuTypeCode(label string) string {
	switch label {
	case "目录（M）", "M":
		return "M"
	case "按钮（F）", "F":
		return "F"
	case "菜单（C）", "C":
		return "C"
	default:
		return ""
	}
}

// projectMenuLayoutLabel 把布局编码转中文标签；空串/未知值（后端未返回
// layout 的存量菜单）按标准页面展示。
func projectMenuLayoutLabel(code string) string {
	switch code {
	case api.MenuLayoutFullscreen:
		return "全屏页面"
	case api.MenuLayoutBigscreen:
		return "数据大屏"
	default:
		return "标准页面"
	}
}

// projectMenuLayoutCode 把表单中文标签转布局编码，未识别时回落 standard，
// 保证提交 payload 始终带合法 layout。
func projectMenuLayoutCode(label string) string {
	switch label {
	case "全屏页面", api.MenuLayoutFullscreen:
		return api.MenuLayoutFullscreen
	case "数据大屏", api.MenuLayoutBigscreen:
		return api.MenuLayoutBigscreen
	default:
		return api.MenuLayoutStandard
	}
}

func projectMenuTypeName(code string) string {
	switch code {
	case "M":
		return "目录"
	case "F":
		return "按钮"
	default:
		return "菜单"
	}
}

func projectMenuParentCandidates(menus []api.ProjectMenu, editingID int64) []projectMenuTreeNode {
	excluded := map[int64]bool{}
	if editingID > 0 {
		excluded = projectMenuDescendants(menus, editingID)
	}
	result := make([]projectMenuTreeNode, 0, len(menus))
	for _, node := range projectMenuTree(menus) {
		if !excluded[node.Menu.ID] && node.Menu.MenuType != "F" {
			result = append(result, node)
		}
	}
	return result
}

func projectMenuDescendants(menus []api.ProjectMenu, menuID int64) map[int64]bool {
	children := make(map[int64][]int64)
	for _, menu := range menus {
		children[menu.ParentID] = append(children[menu.ParentID], menu.ID)
	}
	result := map[int64]bool{menuID: true}
	queue := append([]int64(nil), children[menuID]...)
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if result[id] {
			continue
		}
		result[id] = true
		queue = append(queue, children[id]...)
	}
	return result
}

func (a *App) projectMenusAdminView(c *ui.Context) {
	labels := make([]string, 0, len(a.projects))
	for _, project := range a.projects {
		labels = append(labels, strconv.FormatInt(project.ID, 10)+"  "+project.Name)
	}
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		if len(labels) > 0 {
			ui.Select(c.Key("menu-project"), &a.menuProjectSelection, labels).Label("所属项目").Width(280)
		}
		if ui.Button(c, "刷新").Disabled(a.menuLoading).Clicked() {
			a.loadProjectMenusAdmin()
		}
		if a.campusesLoaded && len(a.campuses) > 0 {
			filterLabels := []string{"全部院区"}
			for _, campus := range a.campuses {
				filterLabels = append(filterLabels, campusLabel(campus))
			}
			if a.menuCampusFilter == "" {
				a.menuCampusFilter = "全部院区"
			}
			ui.Select(c.Key("menu-campus-filter"), &a.menuCampusFilter, filterLabels).Label("适用院区筛选").Width(200)
			a.menuCampusFilterID = 0
			for _, campus := range a.campuses {
				if campusLabel(campus) == a.menuCampusFilter {
					a.menuCampusFilterID = campus.ID
				}
			}
		}
		ui.Text(c, fmt.Sprintf("共 %d 个节点", len(filterMenusForCampus(a.menuOptions.Menus, a.menuCampusFilterID)))).FontSize(11).TextColor(portalMuted)
		ui.Spacer(c)
		if a.menuOptions.Permissions.Create && a.menuProjectID > 0 && ui.PrimaryButton(c, "新增菜单").Clicked() {
			a.openProjectMenuForm(nil)
		}
	})
	a.projectMenuDialog(c)
	a.projectMenuDeleteDialog(c)
	if a.menuProjectSelection != "" && a.menuProjectID > 0 {
		a.selectMenuProject(a.menuProjectSelection)
	}
	if a.menuLoading {
		loading.Inline(c, "正在加载项目菜单…")
		return
	}
	if a.menuError != "" {
		ui.Text(c, a.menuError).TextColor(loginDanger)
		return
	}
	if len(a.menuOptions.Menus) == 0 {
		ui.Column(c).Grow(1).Center().Children(func() { ui.Text(c, "暂无项目菜单").FontSize(18).Bold() })
		return
	}
	visibleMenus := filterMenusForCampus(a.menuOptions.Menus, a.menuCampusFilterID)
	hasChildren := projectMenuHasChildren(visibleMenus)
	adminTable(c, "project-menus-scroll", func() {
		styledTableRow(ui.Row(c).FillWidth().Padding(10, 12).Gap(12), false).Sticky().Top(0).Children(func() {
			for _, column := range []struct {
				label string
				width float32
			}{{"菜单名称", 180}, {"类型", 50}, {"布局", 70}, {"模块", 110}, {"路径", 130}, {"适用院区", 140}, {"状态", 80}, {"操作", 140}} {
				ui.Text(c, column.label).Width(column.width).SingleLine().Bold().TextColor(portalCyan)
			}
		})
		for _, node := range projectMenuVisibleTree(visibleMenus, a.menuCollapsed) {
			menu := node.Menu
			indent := strings.Repeat("　", node.Depth)
			if node.Depth > 0 {
				indent += "└ "
			}
			styledTableRow(ui.Row(c).FillWidth().Padding(9, 12).Gap(12), false).Children(func() {
				ui.Row(c).Width(180).Gap(4).AlignItems(ui.Center).Children(func() {
					if hasChildren[menu.ID] {
						fold := "▼"
						if a.menuCollapsed[menu.ID] {
							fold = "▶"
						}
						if ui.Button(c.Key("menu-fold-"+strconv.FormatInt(menu.ID, 10)), fold).Clicked() {
							a.toggleProjectMenuCollapsed(menu.ID)
						}
					}
					ui.Text(c, indent+menu.Name).Grow(1).SingleLine()
				})
				ui.Text(c, projectMenuTypeName(menu.MenuType)).Width(50)
				ui.Text(c, projectMenuLayoutLabel(menu.Layout)).Width(70).SingleLine()
				ui.Text(c, menu.ModuleCode).Width(110).SingleLine()
				ui.Text(c, menu.Path).Width(130).SingleLine()
				ui.Text(c, a.menuCampusScopeLabel(menu)).Width(140).SingleLine()
				ui.Text(c, menu.Status+" / "+menu.Visible).Width(80)
				ui.Row(c).Gap(6).Children(func() {
					if a.menuOptions.Permissions.Update && ui.Button(c.Key("menu-edit-"+strconv.FormatInt(menu.ID, 10)), "编辑").Clicked() {
						a.openProjectMenuForm(&menu)
					}
					if a.menuOptions.Permissions.Delete && ui.Button(c.Key("menu-delete-"+strconv.FormatInt(menu.ID, 10)), "删除").Clicked() {
						a.requestProjectMenuDelete(menu)
					}
				})
			})
		}
	})
}

func (a *App) projectMenuDialog(c *ui.Context) {
	ui.Modal(c, &a.menuFormOpen, func() {
		ui.Column(c).Width(620).Gap(10).Children(func() {
			title := "新增菜单"
			if a.menuEditingID > 0 {
				title = "编辑菜单"
			}
			ui.Text(c, title).FontSize(20).Bold()
			ui.Text(c, "按类型填写对应字段；完整权限码由后端按“项目 ID : 模块编码 : 权限位/按钮编码”生成。").FontSize(11).TextColor(portalMuted)
			ui.Scroll(c.Key("project-menu-form-scroll")).MaxHeight(560).FillWidth().Children(func() {
				ui.Form(c, func() {
					ui.Field(c, "菜单名称", func() {
						ui.TextInput(c.Key("menu-name"), &a.menuName).Placeholder("例如：患者列表").FillWidth()
					})
					parents := []string{"无（根节点）"}
					for _, node := range projectMenuParentCandidates(a.menuOptions.Menus, a.menuEditingID) {
						parents = append(parents, strings.Repeat("　", node.Depth)+menuFormParentLabel(node.Menu))
					}
					ui.Field(c, "上级菜单", func() {
						ui.Select(c.Key("menu-parent"), &a.menuParent, parents).FillWidth()
					})
					typeLabel := projectMenuTypeLabel(a.menuType)
					ui.Field(c, "类型", func() {
						ui.Select(c.Key("menu-type"), &typeLabel, []string{"目录（M）", "菜单（C）", "按钮（F）"}).FillWidth()
					}).Description("目录用于分组，菜单对应页面路由，按钮对应权限动作。")
					if code := projectMenuTypeCode(typeLabel); code != "" {
						a.menuType = code
					}
					ui.Field(c, "页面布局", func() {
						ui.Select(c.Key("menu-layout"), &a.menuLayout, []string{"标准页面", "全屏页面", "数据大屏"}).FillWidth()
					}).Description("标准页面：带侧栏的常规页面；全屏页面：无侧栏，占满整个窗口；数据大屏：大屏展示模式。仅对菜单（C）页面生效，目录与按钮忽略。")
					ui.Field(c, "模块编码", func() {
						ui.TextInput(c.Key("menu-module"), &a.menuModule).Placeholder("例如：PATIENT").FillWidth()
					})
					if a.menuType == "F" {
						ui.Field(c, "自定义动作编码", func() {
							ui.TextInput(c.Key("menu-action"), &a.menuAction).Placeholder("按钮类型，例如：PRINT").FillWidth()
						})
					}
					ui.Field(c, "路径", func() {
						ui.TextInput(c.Key("menu-path"), &a.menuPath).Placeholder("例如：patients").FillWidth()
					})
					ui.Field(c, "组件", func() {
						ui.TextInput(c.Key("menu-component"), &a.menuComponent).Placeholder("例如：menu-patient/list").FillWidth()
					})
					ui.Field(c, "图标", func() {
						ui.TextInput(c.Key("menu-icon"), &a.menuIcon).Placeholder("可选，例如：User").FillWidth()
					})
					ui.Field(c, "排序", func() {
						ui.TextInput(c.Key("menu-order"), &a.menuOrder).Placeholder("数字越小越靠前，例如：10").FillWidth()
					})
					a.menuCampusField(c)
					ui.Field(c, "可见性", func() {
						ui.Select(c.Key("menu-visible"), &a.menuVisible, []string{"显示", "隐藏"}).FillWidth()
					})
					ui.Field(c, "状态", func() {
						ui.Select(c.Key("menu-status"), &a.menuStatus, []string{"正常", "停用"}).FillWidth()
					})
				})
			})
			if a.menuError != "" {
				ui.Text(c, a.menuError).TextColor(loginDanger)
			}
			ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.menuFormOpen = false
				}
				if ui.PrimaryButton(c, "保存菜单").Disabled(a.menuLoading).Clicked() {
					a.submitProjectMenu()
				}
			})
		})
	})
}

func (a *App) projectMenuDeleteDialog(c *ui.Context) {
	ui.Modal(c, &a.menuDeleteOpen, func() {
		ui.Column(c).Width(440).Gap(12).Children(func() {
			ui.Text(c, "删除菜单").FontSize(20).Bold()
			ui.Text(c, "确认删除“"+a.menuDeleteLabel+"”？含子节点的菜单将被服务端拒绝。").TextColor(portalMuted)
			if a.menuError != "" {
				ui.Text(c, a.menuError).TextColor(loginDanger)
			}
			ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.menuDeleteOpen = false
				}
				if ui.PrimaryButton(c, "确认删除").Disabled(a.menuLoading).Clicked() {
					a.confirmProjectMenuDelete()
				}
			})
		})
	})
}
