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

type businessApplicationMenuTreeNode struct {
	Menu  api.BusinessApplicationMenu
	Depth int
}

var applicationMenuPermissionBits = []struct {
	Label string
	Mask  uint64
}{
	{"查询", 1},
	{"新增", 2},
	{"修改", 4},
	{"删除", 8},
	{"导出", 16},
	{"导入", 32},
}

func businessApplicationMenuParentID(menu api.BusinessApplicationMenu) int64 {
	if menu.ParentMenuID == nil || *menu.ParentMenuID <= 0 {
		return 0
	}
	return *menu.ParentMenuID
}

func businessApplicationMenuNodeLabel(nodeType string) string {
	if nodeType == "DIRECTORY" {
		return "目录"
	}
	return "页面"
}

func businessApplicationMenuParentLabel(menu api.BusinessApplicationMenu) string {
	return menu.Title + "（" + menu.Key + "）"
}

func businessApplicationMenuTree(menus []api.BusinessApplicationMenu) []businessApplicationMenuTreeNode {
	byParent := make(map[int64][]api.BusinessApplicationMenu)
	known := make(map[int64]bool, len(menus))
	for _, menu := range menus {
		known[menu.ID] = true
	}
	for _, menu := range menus {
		parentID := businessApplicationMenuParentID(menu)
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
	result := make([]businessApplicationMenuTreeNode, 0, len(menus))
	visited := make(map[int64]bool, len(menus))
	var walk func(int64, int)
	walk = func(parentID int64, depth int) {
		for _, menu := range byParent[parentID] {
			if visited[menu.ID] {
				continue
			}
			visited[menu.ID] = true
			result = append(result, businessApplicationMenuTreeNode{Menu: menu, Depth: depth})
			walk(menu.ID, depth+1)
		}
	}
	walk(0, 0)
	remaining := append([]api.BusinessApplicationMenu(nil), menus...)
	sort.SliceStable(remaining, func(i, j int) bool { return remaining[i].ID < remaining[j].ID })
	for _, menu := range remaining {
		if !visited[menu.ID] {
			walk(businessApplicationMenuParentID(menu), 0)
			if !visited[menu.ID] {
				result = append(result, businessApplicationMenuTreeNode{Menu: menu})
				visited[menu.ID] = true
				walk(menu.ID, 1)
			}
		}
	}
	return result
}

func businessApplicationMenuDirectories(menus []api.BusinessApplicationMenu) []businessApplicationMenuTreeNode {
	result := make([]businessApplicationMenuTreeNode, 0, len(menus))
	for _, node := range businessApplicationMenuTree(menus) {
		if node.Menu.NodeType == "DIRECTORY" {
			result = append(result, node)
		}
	}
	return result
}

func businessApplicationMenuSiblings(menus []api.BusinessApplicationMenu, menuID int64) []api.BusinessApplicationMenu {
	var parentID int64
	found := false
	for _, menu := range menus {
		if menu.ID == menuID {
			parentID = businessApplicationMenuParentID(menu)
			found = true
			break
		}
	}
	if !found {
		return nil
	}
	siblings := make([]api.BusinessApplicationMenu, 0)
	for _, menu := range menus {
		if businessApplicationMenuParentID(menu) == parentID {
			siblings = append(siblings, menu)
		}
	}
	sort.SliceStable(siblings, func(i, j int) bool {
		if siblings[i].Order != siblings[j].Order {
			return siblings[i].Order < siblings[j].Order
		}
		return siblings[i].ID < siblings[j].ID
	})
	return siblings
}

func permissionChecksFromMask(mask uint64) []bool {
	checks := make([]bool, len(applicationMenuPermissionBits))
	for i, bit := range applicationMenuPermissionBits {
		checks[i] = mask&bit.Mask != 0
	}
	return checks
}

func permissionMaskFromChecks(checks []bool) uint64 {
	var mask uint64
	for i, bit := range applicationMenuPermissionBits {
		if i < len(checks) && checks[i] {
			mask |= bit.Mask
		}
	}
	return mask
}

func validateApplicationMenuPath(path string) error {
	path = strings.TrimSpace(path)
	if len(path) < 2 || len(path) > 180 || !strings.HasPrefix(path, "/") || strings.Contains(path, "..") || strings.ContainsAny(path, "?#") || strings.Contains(path, "://") {
		return fmt.Errorf("菜单路径必须是站内绝对路径")
	}
	return nil
}

func (a *App) businessApplicationMenusView(c *ui.Context) {
	permission := a.applicationOptions.Permissions
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		if ui.Button(c, "返回应用列表").Clicked() {
			a.closeBusinessApplicationMenus()
		}
		ui.Text(c, "应用菜单 · "+a.applicationMenuAppName).Bold()
		if ui.Button(c, "刷新").Disabled(a.applicationLoading).Clicked() {
			a.loadBusinessApplications()
		}
		ui.Text(c, fmt.Sprintf("共 %d 个节点", len(a.currentApplicationMenus()))).FontSize(11).TextColor(portalMuted)
		ui.Spacer(c)
		if permission.Create && ui.PrimaryButton(c, "新增菜单").Disabled(a.applicationLoading).Clicked() {
			a.openBusinessApplicationMenuForm(nil)
		}
	})
	a.businessApplicationMenuDialog(c)
	a.businessApplicationMenuDeleteDialog(c)
	if a.applicationLoading {
		loading.Inline(c, "正在加载应用菜单…")
		return
	}
	if a.applicationError != "" && !a.applicationMenuFormOpen && !a.applicationMenuDeleteOpen {
		ui.Text(c, a.applicationError).TextColor(loginDanger)
		return
	}
	menus := a.currentApplicationMenus()
	if len(menus) == 0 {
		ui.Column(c).Grow(1).Center().Children(func() { ui.Text(c, "当前应用暂无菜单").FontSize(18).Bold() })
		return
	}
	adminTable(c, "business-app-menus-table", func() {
		a.adminRow(c, []string{"菜单名称", "类型", "路径 / 模块", "权限", "状态", "操作"}, true)
		for _, node := range businessApplicationMenuTree(menus) {
			menu := node.Menu
			indent := strings.Repeat("　", node.Depth)
			if node.Depth > 0 {
				indent += "└ "
			}
			styledTableRow(ui.Row(c).FillWidth().Padding(9, 12).Gap(12), false).Children(func() {
				ui.Text(c, indent+menu.Title).Width(200).SingleLine()
				ui.Text(c, businessApplicationMenuNodeLabel(menu.NodeType)).Width(60)
				detail := menu.Path
				if menu.PermissionModule != "" {
					if detail != "" {
						detail += " / "
					}
					detail += menu.PermissionModule
				}
				ui.Text(c, detail).Width(200).SingleLine()
				ui.Text(c, applicationMenuPermissionSummary(menu)).Width(140).SingleLine()
				status := "停用"
				if menu.Enabled {
					status = "正常"
				}
				if !menu.NavigationVisible {
					status += " / 隐藏"
				}
				ui.Text(c, status).Width(90)
				ui.Row(c).Gap(5).Children(func() {
					if permission.Update && ui.Button(c.Key(fmt.Sprintf("app-menu-up-%d", menu.ID)), "上移").Clicked() {
						a.moveBusinessApplicationMenu(menu.ID, -1)
					}
					if permission.Update && ui.Button(c.Key(fmt.Sprintf("app-menu-down-%d", menu.ID)), "下移").Clicked() {
						a.moveBusinessApplicationMenu(menu.ID, 1)
					}
					if permission.Update && ui.Button(c.Key(fmt.Sprintf("app-menu-edit-%d", menu.ID)), "编辑").Clicked() {
						a.openBusinessApplicationMenuForm(&menu)
					}
					if permission.Delete && ui.Button(c.Key(fmt.Sprintf("app-menu-delete-%d", menu.ID)), "删除").Clicked() {
						a.requestBusinessApplicationMenuDelete(menu)
					}
				})
			})
		}
	})
}

func applicationMenuPermissionSummary(menu api.BusinessApplicationMenu) string {
	if menu.NodeType == "DIRECTORY" {
		return "—"
	}
	labels := make([]string, 0, len(applicationMenuPermissionBits)+len(menu.ButtonPermissions))
	for _, bit := range applicationMenuPermissionBits {
		if menu.PermissionMask&bit.Mask != 0 {
			labels = append(labels, bit.Label)
		}
	}
	if len(menu.ButtonPermissions) > 0 {
		labels = append(labels, fmt.Sprintf("按钮 %d", len(menu.ButtonPermissions)))
	}
	if len(labels) == 0 {
		return "未配置"
	}
	return strings.Join(labels, "、")
}

func (a *App) businessApplicationMenuDialog(c *ui.Context) {
	ui.Modal(c, &a.applicationMenuFormOpen, func() {
		ui.Column(c).Width(680).Gap(10).Children(func() {
			title := "新增应用菜单"
			if a.applicationMenuEditingID > 0 {
				title = "编辑应用菜单"
			}
			ui.Text(c, title).FontSize(20).Bold()
			ui.Scroll(c.Key("app-menu-form-scroll")).MaxHeight(560).FillWidth().Children(func() {
				ui.Form(c, func() {
					ui.Field(c, "菜单类型", func() {
						ui.Select(c.Key("app-menu-type"), &a.applicationMenuNodeType, []string{"页面", "目录"}).Disabled(a.applicationMenuEditingID > 0).FillWidth()
					})
					ui.Field(c, "菜单名称", func() {
						ui.TextInput(c.Key("app-menu-title"), &a.applicationMenuTitle).FillWidth()
					})
					ui.Field(c, "菜单标识", func() {
						ui.TextInput(c.Key("app-menu-key"), &a.applicationMenuKey).Disabled(a.applicationMenuEditingID > 0).FillWidth()
					})
					ui.Field(c, "图标编码", func() {
						ui.TextInput(c.Key("app-menu-icon"), &a.applicationMenuIcon).FillWidth()
					})
					ui.Field(c, "排序", func() {
						ui.TextInput(c.Key("app-menu-order"), &a.applicationMenuOrder).FillWidth()
					})
					if a.applicationMenuNodeType == "页面" {
						parents := []string{"无（根节点）"}
						for _, node := range businessApplicationMenuDirectories(a.currentApplicationMenus()) {
							parents = append(parents, strings.Repeat("　", node.Depth)+businessApplicationMenuParentLabel(node.Menu))
						}
						ui.Field(c, "上级目录", func() {
							ui.Select(c.Key("app-menu-parent"), &a.applicationMenuParent, parents).FillWidth()
						})
						ui.Field(c, "菜单路径", func() {
							ui.TextInput(c.Key("app-menu-path"), &a.applicationMenuPath).FillWidth()
						})
						ui.Field(c, "页面组件", func() {
							ui.TextInput(c.Key("app-menu-component"), &a.applicationMenuComponent).FillWidth()
						})
						ui.Field(c, "分组名称", func() {
							ui.TextInput(c.Key("app-menu-group"), &a.applicationMenuGroup).FillWidth()
						})
						ui.Field(c, "权限模块", func() {
							ui.TextInput(c.Key("app-menu-module"), &a.applicationMenuModule).FillWidth()
						})
						if len(a.applicationMenuPermissionChecks) != len(applicationMenuPermissionBits) {
							a.applicationMenuPermissionChecks = permissionChecksFromMask(0)
						}
						ui.Field(c, "操作权限", func() {
							ui.Row(c).Gap(8).Children(func() {
								for i, bit := range applicationMenuPermissionBits {
									i, bit := i, bit
									ui.Checkbox(c.Key(fmt.Sprintf("app-menu-perm-%d", i)), &a.applicationMenuPermissionChecks[i], bit.Label)
								}
							})
						})
						ui.Field(c, "患者上下文", func() {
							ui.Checkbox(c, &a.applicationMenuPatientContext, "需要患者上下文")
						})
						ui.Field(c, "自定义按钮", func() {
							for index, button := range a.applicationMenuButtons {
								index, button := index, button
								label := button.Code + "  " + button.Name
								if button.ID > 0 {
									label += "（已保存）"
								}
								ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
									ui.Text(c, label).Grow(1)
									if button.ID == 0 && ui.Button(c.Key(fmt.Sprintf("app-menu-button-remove-%d", index)), "移除").Clicked() {
										a.removeBusinessApplicationMenuButton(index)
									}
								})
							}
							ui.Form(c, func() {
								ui.Field(c, "按钮编码", func() {
									ui.TextInput(c.Key("app-menu-button-code"), &a.applicationMenuButtonCode).FillWidth()
								})
								ui.Field(c, "按钮名称", func() {
									ui.TextInput(c.Key("app-menu-button-name"), &a.applicationMenuButtonName).FillWidth()
								})
							})
							ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
								if ui.Button(c, "添加按钮").Clicked() {
									a.addBusinessApplicationMenuButton()
								}
							})
						}).Description("已保存的编码和名称不可修改")
					}
					ui.Field(c, "启用状态", func() {
						ui.Checkbox(c, &a.applicationMenuEnabled, "启用菜单")
					})
					ui.Field(c, "导航显示", func() {
						ui.Checkbox(c, &a.applicationMenuVisible, "在导航中显示")
					})
				})
			})
			if a.applicationError != "" {
				ui.Text(c, a.applicationError).TextColor(loginDanger)
			}
			ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.applicationMenuFormOpen = false
				}
				if ui.PrimaryButton(c, "保存菜单").Disabled(a.applicationLoading).Clicked() {
					a.submitBusinessApplicationMenu()
				}
			})
		})
	})
}

func (a *App) businessApplicationMenuDeleteDialog(c *ui.Context) {
	ui.Modal(c, &a.applicationMenuDeleteOpen, func() {
		ui.Column(c).Width(440).Gap(12).Children(func() {
			ui.Text(c, "删除应用菜单").FontSize(20).Bold()
			ui.Text(c, "确认删除“"+a.applicationMenuDeleteLabel+"”？目录下仍有子菜单时将无法删除。").TextColor(portalMuted)
			if a.applicationError != "" {
				ui.Text(c, a.applicationError).TextColor(loginDanger)
			}
			ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.applicationMenuDeleteOpen = false
				}
				if ui.PrimaryButton(c, "确认删除").Disabled(a.applicationLoading).Clicked() {
					a.confirmBusinessApplicationMenuDelete()
				}
			})
		})
	})
}

func (a *App) businessApplicationsView(c *ui.Context) {
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		if ui.Button(c, "返回项目列表").Clicked() {
			a.closeApplicationCenter()
		}
		ui.Text(c, "业务中心配置 · "+a.projectLabel(a.applicationProjectID)).Bold()
		if ui.Button(c, "刷新").Disabled(a.applicationLoading).Clicked() {
			a.loadBusinessApplications()
		}
		ui.Spacer(c)
		if a.applicationOptions.Permissions.Create && ui.Button(c, "跨院区复制").Disabled(a.applicationLoading).Clicked() {
			a.openBusinessApplicationCatalog()
		}
		if a.applicationOptions.Permissions.Create && ui.PrimaryButton(c, "新增业务应用").Disabled(a.applicationLoading).Clicked() {
			a.openBusinessApplicationForm(nil)
		}
	})
	a.businessApplicationDialog(c)
	a.businessApplicationDeleteDialog(c)
	a.businessApplicationCatalogDialog(c)
	if a.applicationLoading {
		loading.Inline(c, "正在加载业务应用…")
		return
	}
	if a.applicationError != "" {
		ui.Text(c, a.applicationError).TextColor(loginDanger)
		return
	}
	if len(a.applicationOptions.Applications) == 0 {
		ui.Column(c).Grow(1).Center().Children(func() { ui.Text(c, "当前项目暂无业务应用").FontSize(18).Bold() })
		return
	}
	adminTable(c, "business-apps-table", func() {
		a.adminRow(c, []string{"应用名称", "标识", "默认路径", "菜单数", "状态", "操作"}, true)
		for _, item := range a.applicationOptions.Applications {
			application := item
			styledTableRow(ui.Row(c).FillWidth().Padding(10, 12).Gap(12), false).Children(func() {
				ui.Text(c, application.Name).Width(180).SingleLine()
				ui.Text(c, application.Key).Width(140).SingleLine()
				ui.Text(c, application.DefaultPath).Width(180).SingleLine()
				ui.Text(c, strconv.Itoa(len(application.Menus))).Width(80)
				status := "停用"
				if application.Enabled {
					status = "正常"
				}
				ui.Text(c, status).Width(80)
				ui.Row(c).Gap(5).Children(func() {
					if ui.Button(c.Key(fmt.Sprintf("application-menus-%d", application.ID)), "菜单").Clicked() {
						a.openBusinessApplicationMenus(application)
					}
					if a.applicationOptions.Permissions.Update && ui.Button(c.Key(fmt.Sprintf("application-edit-%d", application.ID)), "编辑").Clicked() {
						a.openBusinessApplicationForm(&application)
					}
					if a.applicationOptions.Permissions.Delete && ui.Button(c.Key(fmt.Sprintf("application-delete-%d", application.ID)), "删除").Clicked() {
						a.requestBusinessApplicationDelete(application)
					}
				})
			})
		}
	})
}

func (a *App) businessApplicationDialog(c *ui.Context) {
	ui.Modal(c, &a.applicationFormOpen, func() {
		ui.Column(c).Width(620).Gap(10).Children(func() {
			title := "新增业务应用"
			if a.applicationEditingID > 0 {
				title = "编辑业务应用"
			}
			ui.Text(c, title).FontSize(20).Bold()
			ui.Scroll(c.Key("application-form-scroll")).MaxHeight(560).FillWidth().Children(func() {
				ui.Form(c, func() {
					ui.Field(c, "应用名称", func() {
						ui.TextInput(c.Key("application-name"), &a.applicationName).FillWidth()
					})
					ui.Field(c, "应用标识", func() {
						ui.TextInput(c.Key("application-key"), &a.applicationKey).Disabled(a.applicationEditingID > 0).FillWidth()
					})
					ui.Field(c, "应用简称", func() {
						ui.TextInput(c.Key("application-short"), &a.applicationShortName).FillWidth()
					})
					ui.Field(c, "图标编码", func() {
						ui.TextInput(c.Key("application-icon"), &a.applicationIcon).FillWidth()
					})
					ui.Field(c, "应用说明", func() {
						ui.TextInput(c.Key("application-description"), &a.applicationDescription).FillWidth()
					})
					ui.Field(c, "主题色", func() {
						ui.TextInput(c.Key("application-color"), &a.applicationColor).FillWidth()
					})
					ui.Field(c, "浅色背景", func() {
						ui.TextInput(c.Key("application-soft-color"), &a.applicationSoftColor).FillWidth()
					})
					ui.Field(c, "默认路径", func() {
						ui.TextInput(c.Key("application-path"), &a.applicationDefaultPath).FillWidth()
					})
					ui.Field(c, "排序", func() {
						ui.TextInput(c.Key("application-order"), &a.applicationOrder).FillWidth()
					})
					ui.Field(c, "启用状态", func() {
						ui.Checkbox(c, &a.applicationEnabled, "启用应用")
					})
				})
			})
			if a.applicationError != "" {
				ui.Text(c, a.applicationError).TextColor(loginDanger)
			}
			ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.applicationFormOpen = false
				}
				if ui.PrimaryButton(c, "保存应用").Disabled(a.applicationLoading).Clicked() {
					a.submitBusinessApplication()
				}
			})
		})
	})
}

func (a *App) businessApplicationDeleteDialog(c *ui.Context) {
	ui.Modal(c, &a.applicationDeleteOpen, func() {
		ui.Column(c).Width(440).Gap(12).Children(func() {
			ui.Text(c, "删除业务应用").FontSize(20).Bold()
			ui.Text(c, "确认删除“"+a.applicationDeleteLabel+"”？应用菜单和按钮权限将一并删除。").TextColor(portalMuted)
			if a.applicationError != "" {
				ui.Text(c, a.applicationError).TextColor(loginDanger)
			}
			ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.applicationDeleteOpen = false
				}
				if ui.PrimaryButton(c, "确认删除").Disabled(a.applicationLoading).Clicked() {
					a.confirmBusinessApplicationDelete()
				}
			})
		})
	})
}

func (a *App) businessApplicationCatalogDialog(c *ui.Context) {
	ui.Modal(c, &a.applicationCatalogOpen, func() {
		ui.Column(c).Width(700).Gap(10).Children(func() {
			ui.Text(c, "跨院区应用库").FontSize(20).Bold()
			ui.Row(c).Gap(8).Children(func() {
				ui.TextInput(c.Key("application-catalog-query"), &a.applicationCatalogQuery).Placeholder("搜索应用、院区或项目").Grow(1)
				if ui.Button(c, "搜索").Disabled(a.applicationCatalogLoading).Clicked() {
					a.searchBusinessApplicationCatalog()
				}
			})
			if a.applicationCatalogError != "" {
				ui.Text(c, a.applicationCatalogError).TextColor(loginDanger)
			}
			ui.Scroll(c.Key("application-catalog-scroll")).MaxHeight(560).FillWidth().Children(func() {
				ui.Column(c).FillWidth().Gap(10).Children(func() {
					if a.applicationCatalogLoading {
						loading.Status(c, "正在读取跨院区应用…")
					}
					for index, item := range a.applicationCatalog {
						index, item := index, item
						label := item.Application.Name + " · " + item.SourceCampusName + " / " + item.SourceProjectName
						if item.AlreadyAdded {
							label += "（已添加）"
						}
						if ui.Button(c.Key(fmt.Sprintf("catalog-%d-%d", item.SourceProjectID, item.Application.ID)), label).Disabled(item.AlreadyAdded).FillWidth().Clicked() {
							a.selectBusinessApplicationCatalog(index)
						}
					}
					if a.applicationCatalogSelected >= 0 {
						ui.Form(c, func() {
							ui.Fieldset(c, "复制后应用信息", func() {
								ui.Field(c, "应用名称", func() {
									ui.TextInput(c.Key("copy-application-name"), &a.applicationName).FillWidth()
								})
								ui.Field(c, "应用标识（沿用来源）", func() {
									ui.TextInput(c.Key("copy-application-key"), &a.applicationKey).Disabled(true).FillWidth()
								})
								ui.Field(c, "图标编码", func() {
									ui.TextInput(c.Key("copy-application-icon"), &a.applicationIcon).FillWidth()
								})
								ui.Field(c, "排序", func() {
									ui.TextInput(c.Key("copy-application-order"), &a.applicationOrder).FillWidth()
								})
								ui.Field(c, "复制范围", func() {
									ui.Checkbox(c, &a.applicationCopyMenus, "复制菜单树和按钮权限")
								})
							})
						})
					}
				})
			})
			ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.closeBusinessApplicationCatalog()
				}
				if ui.PrimaryButton(c, "复制应用").Disabled(a.applicationCatalogSelected < 0 || a.applicationLoading).Clicked() {
					a.copyBusinessApplication()
				}
			})
		})
	})
}
