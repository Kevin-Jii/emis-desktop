package app

import (
	"fmt"
	"strconv"
	"strings"

	"emis-desktop/internal/api"
	"emis-desktop/internal/icons"
	"emis-desktop/internal/loading"
	"emis-desktop/internal/overlay"
	"github.com/egoist/mygo/ui"
)

// 知识库页面布局：顶部工具卡（项目切换 / 内容与权限分段 / 导入导出），
// 内容维护为左右分栏——左卡知识库列表 + 节点树，右卡选中节点详情与操作；
// 部门权限为左部门列表、右可访问知识库勾选。颜色只用 portal* 主题令牌，
// 深浅主题随 applyPalette 自动切换，不写死色值。

func (a *App) knowledgeBaseAdminView(c *ui.Context) {
	permission := a.knowledgeBasePermissions
	if a.knowledgeBaseView == "" {
		a.knowledgeBaseView = "content"
	}
	a.knowledgeBaseToolbar(c, permission)
	a.deleteConfirmDialog(c)
	a.knowledgeBaseLibraryDialog(c)
	a.knowledgeBaseNodeDialog(c)
	a.knowledgeBaseOptionsDrawer(c)
	if a.adminLoading && !a.knowledgeBaseFormOpen && !a.knowledgeBaseLibraryFormOpen {
		ui.Column(c).Grow(1).FillWidth().Center().Border(1, portalLine).Radius(8).Background(portalSidebar).Children(func() {
			loading.Inline(c, "正在加载知识库…")
		})
		return
	}
	if a.adminError != "" && !a.knowledgeBaseFormOpen && !a.knowledgeBaseLibraryFormOpen && !a.knowledgeBaseOptionsOpen {
		knowledgeErrorBanner(c, a.adminError)
	}
	if a.knowledgeBaseView == "permissions" {
		a.knowledgeBasePermissionsView(c, permission)
		return
	}
	ui.Row(c).Grow(1).FillWidth().Gap(16).Children(func() {
		a.knowledgeBaseTreePanel(c, permission)
		a.knowledgeBaseNodeDetailPanel(c, permission)
	})
}

func (a *App) knowledgeBaseToolbar(c *ui.Context, permission api.AdminPermissions) {
	ui.Row(c).FillWidth().Wrap().Padding(12, 14).Gap(10).AlignItems(ui.Center).
		Border(1, portalLine).Radius(8).Background(portalSidebar).Children(func() {
		ui.Icon(c, icons.Must(icons.LibraryBig)).Size(18, 18).TextColor(portalCyan)
		labels := make([]string, 0, len(a.projects))
		for _, project := range a.projects {
			labels = append(labels, project.Name+"（"+project.Code+"）")
		}
		ui.Text(c, "所属项目").FontSize(11).TextColor(portalMuted)
		ui.Select(c.Key("knowledge-project"), &a.knowledgeBaseProjectSelection, labels).Width(220)
		for _, project := range a.projects {
			if a.knowledgeBaseProjectSelection == project.Name+"（"+project.Code+"）" && project.ID != a.knowledgeBaseProjectID {
				a.adminSearch = ""
				a.selectKnowledgeBaseProject(project.ID)
			}
		}
		ui.Row(c).Gap(2).Padding(3).Border(1, portalLine).Radius(7).Background(portalBG).Children(func() {
			a.knowledgeViewSegment(c, "knowledge-view-content", "内容维护", a.knowledgeBaseView == "content", func() {
				a.knowledgeBaseView = "content"
				a.syncKnowledgeBaseEditorAfterLoad()
			})
			a.knowledgeViewSegment(c, "knowledge-view-permissions", "部门权限", a.knowledgeBaseView == "permissions", func() {
				a.knowledgeBaseView = "permissions"
			})
		})
		ui.Spacer(c)
		if a.knowledgeBaseView == "content" && permission.Update && a.knowledgeBaseProjectID > 0 && ui.Button(c, "导入 Excel").Disabled(a.adminLoading).Clicked() {
			a.importKnowledgeBase()
		}
		if a.knowledgeBaseView == "content" && permission.Read && a.knowledgeBaseLibraryID > 0 && ui.Button(c, "导出知识库").Disabled(a.adminLoading).Clicked() {
			a.exportKnowledgeBase()
		}
	})
}

// knowledgeViewSegment 分段切换按钮：选中态用主题激活色填充，不再靠禁用态暗示。
func (a *App) knowledgeViewSegment(c *ui.Context, key, label string, active bool, onClick func()) {
	bg, ink := ui.Color{}, portalMuted
	if active {
		bg, ink = portalActiveBG, portalActiveInk
	}
	segment := ui.Button(c.Key(key), label).Height(30).Radius(5).Background(bg).TextColor(ink).Border(0, ui.Color{})
	if segment.Hovered() && !active {
		segment.Background(portalHover).TextColor(portalInk)
	}
	if segment.Clicked() && !active {
		onClick()
	}
}

func knowledgeErrorBanner(c *ui.Context, message string) {
	ui.Row(c).FillWidth().Padding(10, 12).Border(1, portalDanger).Radius(6).Background(portalSidebar).Children(func() {
		ui.Text(c, message).TextColor(portalDanger)
	})
}

func knowledgeStatusChip(c *ui.Context, status string) {
	label := dictionaryStatusLabel(status)
	color := portalCyan
	if label == "停用" {
		color = portalDanger
	}
	ui.Text(c, label).FontSize(11).TextColor(color).Padding(3, 8).Border(1, portalLine).Radius(9)
}

// knowledgeMetaPair 详情元信息两列排布，label/value 各占一格。
func knowledgeMetaPair(c *ui.Context, pairs ...[2]string) {
	ui.Row(c).FillWidth().Gap(8).Children(func() {
		for _, pair := range pairs {
			item := pair
			ui.Row(c).Grow(1).Padding(7, 10).Gap(8).AlignItems(ui.Center).Background(portalBG).Radius(5).Children(func() {
				ui.Text(c, item[0]).Width(58).FontSize(11).SingleLine().TextColor(portalMuted)
				ui.Text(c, item[1]).Grow(1).SingleLine()
			})
		}
	})
}

// knowledgeBaseTreePanel 左卡：上半知识库列表（点选切换），下半节点树（搜索/折叠/选中）。
func (a *App) knowledgeBaseTreePanel(c *ui.Context, permission api.AdminPermissions) {
	ui.Column(c).Grow(3).Basis(520).MinWidth(380).FillHeight().Padding(14).Gap(12).
		Border(1, portalLine).Radius(8).Background(portalSidebar).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, "知识库").FontSize(16).Bold()
			ui.Text(c, fmt.Sprintf("共 %d 个", len(a.knowledgeBaseWorkspace.Libraries))).FontSize(11).TextColor(portalMuted)
			ui.Spacer(c)
			if permission.Create && a.knowledgeBaseProjectID > 0 && ui.PrimaryButton(c, "新增知识库").Disabled(a.adminLoading).Clicked() {
				a.openKnowledgeBaseLibraryForm(nil)
			}
		})
		a.knowledgeBaseLibraryList(c, permission)
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Icon(c, icons.Must(icons.ListTree)).Size(16, 16).TextColor(portalCyan)
			ui.Text(c, "节点").FontSize(16).Bold()
			ui.Text(c, fmt.Sprintf("%d 个节点", len(a.knowledgeBaseNodes))).FontSize(11).TextColor(portalMuted)
			ui.Spacer(c)
			if permission.Create && a.knowledgeBaseLibraryID > 0 && ui.Button(c, "新增根节点").Disabled(a.adminLoading).Clicked() {
				a.openKnowledgeBaseNodeForm(nil, 0)
			}
		})
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.TextInput(c.Key("knowledge-node-search"), &a.adminSearch).Placeholder("搜索节点名称、编码或类型").Grow(1)
			if ui.Button(c.Key("knowledge-expand-all"), "全部展开").Disabled(len(a.knowledgeBaseNodes) == 0).Clicked() {
				a.knowledgeBaseCollapsed = map[int64]bool{}
			}
			if ui.Button(c.Key("knowledge-collapse-all"), "全部收起").Disabled(len(a.knowledgeBaseNodes) == 0).Clicked() {
				a.knowledgeBaseCollapsed = knowledgeBaseCollapseAll(a.knowledgeBaseNodes)
			}
		})
		a.knowledgeBaseNodeTree(c, permission)
	})
}

func (a *App) knowledgeBaseLibraryList(c *ui.Context, permission api.AdminPermissions) {
	libraries := a.knowledgeBaseWorkspace.Libraries
	if len(libraries) == 0 {
		ui.Column(c).FillWidth().Padding(16, 12).Center().Gap(6).Border(1, portalLine).Radius(6).Background(portalBG).Children(func() {
			ui.Text(c, "暂无知识库").FontSize(15).Bold()
			ui.Text(c, "请先新增一个知识库目录，再维护它的节点").FontSize(12).TextColor(portalMuted)
		})
		return
	}
	ui.Scroll(c.Key("knowledge-library-list")).MaxHeight(176).FillWidth().Children(func() {
		ui.Column(c).FillWidth().Gap(1).Background(portalLine).Padding(1).Children(func() {
			for _, library := range libraries {
				item := library
				selected := item.ID == a.knowledgeBaseLibraryID
				accent, nameColor := ui.Color{}, portalInk
				if selected {
					accent, nameColor = portalCyan, portalActiveInk
				}
				styledTableRow(ui.Row(c).FillWidth().Height(52).AlignItems(ui.Center), selected).Children(func() {
					ui.Box(c).Width(4).Height(52).Background(accent)
					hit := ui.Box(c.Key(fmt.Sprintf("knowledge-library-%d", item.ID))).Grow(1).Padding(6, 10).Children(func() {
						ui.Column(c).Gap(3).Children(func() {
							name := ui.Text(c, item.Name).SingleLine().TextColor(nameColor)
							if selected {
								name.Bold()
							}
							meta := item.Code
							if item.Description != "" {
								meta += " · " + item.Description
							}
							ui.Text(c, meta).FontSize(11).SingleLine().TextColor(portalMuted)
						})
					})
					if hit.Clicked() && !selected {
						a.adminSearch = ""
						a.selectKnowledgeBaseLibrary(item.ID)
					}
					knowledgeStatusChip(c, item.Status)
					ui.Box(c).Width(8)
					if selected {
						ui.Row(c).Gap(6).Padding(0, 8, 0, 0).Children(func() {
							if permission.Update && ui.Button(c.Key("knowledge-library-edit"), "编辑").Disabled(a.adminLoading).Clicked() {
								a.openKnowledgeBaseLibraryForm(&item)
							}
							if permission.Delete && ui.Button(c.Key("knowledge-library-delete"), "删除").Disabled(a.adminLoading).Clicked() {
								a.requestDelete("knowledge-base-library", item.ID, item.Name+"（"+item.Code+"）")
							}
						})
					}
				})
			}
		})
	})
}

func (a *App) knowledgeBaseNodeTree(c *ui.Context, permission api.AdminPermissions) {
	if a.knowledgeBaseLibraryID <= 0 {
		dictionaryEmptyState(c, "未选择知识库", "在上方选中一个知识库后，这里展示它的节点树")
		return
	}
	if len(a.knowledgeBaseNodes) == 0 {
		ui.Column(c).Grow(1).FillWidth().Center().Gap(8).Children(func() {
			ui.Text(c, "该知识库还没有节点").FontSize(16).Bold()
			ui.Text(c, "新增根节点后，可继续为它添加子节点").FontSize(12).TextColor(portalMuted)
			if permission.Create && ui.PrimaryButton(c.Key("knowledge-node-create-empty"), "新增根节点").Disabled(a.adminLoading).Clicked() {
				a.openKnowledgeBaseNodeForm(nil, 0)
			}
		})
		return
	}
	visible := knowledgeBaseFilteredTree(a.knowledgeBaseNodes, a.knowledgeBaseCollapsed, a.adminSearch)
	ui.Row(c).FillWidth().Padding(0, 10).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "节点名称").Grow(1).SingleLine().Bold().TextColor(portalCyan)
		ui.Text(c, "编码").Width(84).SingleLine().Bold().TextColor(portalCyan)
		ui.Text(c, "类型").Width(64).SingleLine().Bold().TextColor(portalCyan)
		ui.Text(c, "状态").Width(44).SingleLine().Bold().TextColor(portalCyan)
	})
	if len(visible) == 0 {
		dictionaryEmptyState(c, "没有匹配的节点", "调整搜索关键词，或清空搜索后查看全部节点")
		return
	}
	hasChildren := knowledgeBaseNodeHasChildren(a.knowledgeBaseNodes)
	searching := strings.TrimSpace(a.adminSearch) != ""
	ui.Scroll(c.Key("knowledge-nodes-scroll")).Grow(1).FillWidth().Children(func() {
		ui.Column(c).FillWidth().Gap(1).Background(portalLine).Padding(1).Children(func() {
			for _, item := range visible {
				a.knowledgeBaseNodeRow(c, item, hasChildren[item.Node.ID], searching)
			}
		})
	})
}

// knowledgeBaseNodeRow 单击只选中并在右侧看详情，双击打开编辑对话框。
func (a *App) knowledgeBaseNodeRow(c *ui.Context, item knowledgeBaseTreeNode, hasChildren, searching bool) {
	node := item.Node
	selected := node.ID == a.knowledgeBaseNodeID
	accent, nameColor := ui.Color{}, portalInk
	if selected {
		accent, nameColor = portalCyan, portalActiveInk
	}
	styledTableRow(ui.Row(c).FillWidth().Height(42).AlignItems(ui.Center), selected).Children(func() {
		ui.Box(c).Width(4).Height(42).Background(accent)
		ui.Row(c).Grow(1).Gap(4).Padding(0, 6).AlignItems(ui.Center).Children(func() {
			if depth := item.Depth; depth > 0 {
				if depth > 6 {
					depth = 6
				}
				ui.Box(c).Width(float32(depth * 16))
			}
			if hasChildren && !searching {
				fold := "▼"
				if a.knowledgeBaseCollapsed[node.ID] {
					fold = "▶"
				}
				if ui.Button(c.Key(fmt.Sprintf("knowledge-fold-%d", node.ID)), fold).Width(28).Height(28).Clicked() {
					a.toggleKnowledgeBaseNodeCollapsed(node.ID)
				}
			} else {
				ui.Box(c).Width(28)
			}
			label := node.Name
			if item.Depth > 0 {
				label = "└ " + label
			}
			hit := ui.Box(c.Key(fmt.Sprintf("knowledge-node-%d", node.ID))).Grow(1).Padding(6, 4).Children(func() {
				name := ui.Text(c, label).SingleLine().TextColor(nameColor)
				if selected {
					name.Bold()
				}
			})
			if hit.DoubleClicked() {
				a.selectKnowledgeBaseNode(node.ID)
			} else if hit.Clicked() {
				a.knowledgeBaseNodeID = node.ID
			}
		})
		ui.Text(c, node.Code).Width(84).SingleLine().TextColor(portalMuted)
		ui.Text(c, knowledgeBaseValueTypeLabel(node.ValueType)).Width(64).SingleLine().TextColor(portalCyan)
		status := dictionaryStatusLabel(node.Status)
		statusColor := portalMuted
		if status == "停用" {
			statusColor = portalDanger
		}
		ui.Text(c, status).Width(44).TextColor(statusColor)
	})
}

// knowledgeBaseNodeDetailPanel 右卡：选中节点详情、选项预览与全部节点操作。
func (a *App) knowledgeBaseNodeDetailPanel(c *ui.Context, permission api.AdminPermissions) {
	ui.Column(c).Grow(2).Basis(400).MinWidth(320).FillHeight().Padding(14).Gap(12).
		Border(1, portalLine).Radius(8).Background(portalSidebar).Children(func() {
		node, ok := a.selectedKnowledgeBaseNode()
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, "节点详情").FontSize(16).Bold()
			ui.Spacer(c)
			if ok {
				knowledgeStatusChip(c, node.Status)
			}
		})
		if !ok {
			dictionaryEmptyState(c, "未选择节点", "在左侧选中一个节点后，这里展示详情与操作")
			return
		}
		ui.Scroll(c.Key("knowledge-node-detail-scroll")).Grow(1).FillWidth().Children(func() {
			ui.Column(c).FillWidth().Gap(10).Children(func() {
				ui.Column(c).Gap(4).Children(func() {
					ui.Text(c, node.Name).FontSize(20).Bold().SingleLine()
					ui.Text(c, node.Code+" · "+knowledgeBaseValueTypeLabel(node.ValueType)).FontSize(12).TextColor(portalCyan).SingleLine()
				})
				parent := "无上级节点"
				for _, candidate := range a.knowledgeBaseNodes {
					if candidate.ID == node.ParentID {
						parent = candidate.Name + "（" + candidate.Code + "）"
					}
				}
				maxLength := "不限制"
				if node.MaxLength > 0 {
					maxLength = strconv.Itoa(node.MaxLength)
				}
				knowledgeMetaPair(c,
					[2]string{"上级节点", parent},
					[2]string{"子节点", fmt.Sprintf("%d 个", knowledgeBaseChildCount(a.knowledgeBaseNodes, node.ID))},
				)
				knowledgeMetaPair(c,
					[2]string{"排序", strconv.Itoa(node.OrderNum)},
					[2]string{"长度限制", maxLength},
				)
				if node.BusinessDomain != "" || node.DictionaryType != "" {
					extra := make([][2]string, 0, 2)
					if node.BusinessDomain != "" {
						extra = append(extra, [2]string{"业务域", node.BusinessDomain})
					}
					if node.DictionaryType != "" {
						extra = append(extra, [2]string{"系统字典", node.DictionaryType})
					}
					knowledgeMetaPair(c, extra...)
				}
				libraryLabel := "—"
				if library, found := a.selectedKnowledgeBaseLibrary(); found {
					libraryLabel = library.Name + "（" + library.Code + "）"
				}
				knowledgeMetaPair(c,
					[2]string{"所属知识库", libraryLabel},
					[2]string{"所属项目", a.projectLabel(a.knowledgeBaseProjectID)},
				)
				if knowledgeBaseNodeSupportsOptions(node.ValueType) {
					a.knowledgeBaseNodeOptionsPreview(c, node)
				}
			})
		})
		ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
			if permission.Update && ui.PrimaryButton(c.Key("knowledge-node-edit"), "编辑节点").Disabled(a.adminLoading).Clicked() {
				item := node
				a.openKnowledgeBaseNodeForm(&item, item.ParentID)
			}
			if permission.Create && ui.Button(c.Key("knowledge-node-add-child"), "新增子节点").Disabled(a.adminLoading).Clicked() {
				a.openKnowledgeBaseNodeForm(nil, node.ID)
			}
			if permission.Read && knowledgeBaseNodeSupportsOptions(node.ValueType) && ui.Button(c.Key("knowledge-node-export-options"), "导出选项").Disabled(a.adminLoading).Clicked() {
				a.exportKnowledgeBaseNodeOptions()
			}
			if permission.Delete && ui.Button(c.Key("knowledge-node-delete"), "删除节点").Disabled(a.adminLoading).Clicked() {
				a.requestDelete("knowledge-base-node", node.ID, node.Name+"（"+node.Code+"）")
			}
		})
		ui.Text(c, "提示：单击节点看详情，双击节点打开编辑").FontSize(11).TextColor(portalMuted)
	})
}

func (a *App) knowledgeBaseNodeOptionsPreview(c *ui.Context, node api.KnowledgeBaseNode) {
	count := node.OptionCount
	if count < len(node.Options) {
		count = len(node.Options)
	}
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Text(c, "节点选项").FontSize(13).Bold()
		ui.Text(c, fmt.Sprintf("共 %d 条", count)).FontSize(11).TextColor(portalMuted)
		ui.Spacer(c)
		if ui.Button(c.Key("knowledge-node-maintain-options"), "维护选项").Disabled(a.adminLoading).Clicked() {
			item := node
			a.openKnowledgeBaseNodeForm(&item, item.ParentID)
		}
	})
	if knowledgeBaseOptionsExceedLimit(node) {
		ui.Text(c, a.knowledgeBaseOptionsLimitHint()).FontSize(11).TextColor(portalMuted)
		return
	}
	if len(node.Options) == 0 {
		ui.Text(c, "暂无选项，点击「维护选项」添加").FontSize(12).TextColor(portalMuted)
		return
	}
	preview := node.Options
	if len(preview) > 8 {
		preview = preview[:8]
	}
	ui.Column(c).FillWidth().Gap(1).Background(portalLine).Padding(1).Radius(5).Children(func() {
		for _, option := range preview {
			item := option
			styledTableRow(ui.Row(c).FillWidth().Padding(7, 10).Gap(10).AlignItems(ui.Center), false).Children(func() {
				ui.Text(c, item.Text).Grow(1).SingleLine()
				ui.Text(c, item.Value).Grow(1).SingleLine().TextColor(portalMuted)
				status := dictionaryStatusLabel(item.Status)
				statusColor := portalMuted
				if status == "停用" {
					statusColor = portalDanger
				}
				ui.Text(c, status).Width(44).TextColor(statusColor)
			})
		}
	})
	if len(node.Options) > len(preview) {
		ui.Text(c, fmt.Sprintf("另有 %d 条选项未展示", len(node.Options)-len(preview))).FontSize(11).TextColor(portalMuted)
	}
}

func knowledgeBaseChildCount(nodes []api.KnowledgeBaseNode, parentID int64) int {
	count := 0
	for _, node := range nodes {
		if node.ParentID == parentID {
			count++
		}
	}
	return count
}

func knowledgeBaseCollapseAll(nodes []api.KnowledgeBaseNode) map[int64]bool {
	collapsed := map[int64]bool{}
	for id := range knowledgeBaseNodeHasChildren(nodes) {
		collapsed[id] = true
	}
	return collapsed
}

// knowledgeBaseFilteredTree 无关键词时按折叠状态展示；搜索时展示命中节点及其祖先链，
// 忽略折叠，保证命中结果的层级上下文完整。
func knowledgeBaseFilteredTree(nodes []api.KnowledgeBaseNode, collapsed map[int64]bool, query string) []knowledgeBaseTreeNode {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return knowledgeBaseVisibleTree(nodes, collapsed)
	}
	byID := make(map[int64]api.KnowledgeBaseNode, len(nodes))
	for _, node := range nodes {
		byID[node.ID] = node
	}
	keep := map[int64]bool{}
	for _, node := range nodes {
		haystack := strings.ToLower(node.Name + " " + node.Code + " " + knowledgeBaseValueTypeLabel(node.ValueType))
		if !strings.Contains(haystack, query) {
			continue
		}
		for current := node; ; {
			keep[current.ID] = true
			parent, ok := byID[current.ParentID]
			if !ok || parent.ID == current.ID {
				break
			}
			current = parent
		}
	}
	out := make([]knowledgeBaseTreeNode, 0, len(keep))
	for _, item := range knowledgeBaseNodeTree(nodes) {
		if keep[item.Node.ID] {
			out = append(out, item)
		}
	}
	return out
}

// knowledgeBasePermissionsView 部门权限左右分栏：左部门列表，右可访问知识库勾选与保存。
func (a *App) knowledgeBasePermissionsView(c *ui.Context, permission api.AdminPermissions) {
	if a.knowledgeBaseGrantChecks == nil {
		a.syncKnowledgeBaseGrantChecks()
	}
	ui.Row(c).Grow(1).FillWidth().Gap(16).Children(func() {
		ui.Column(c).Grow(2).Basis(380).MinWidth(300).FillHeight().Padding(14).Gap(12).
			Border(1, portalLine).Radius(8).Background(portalSidebar).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, "部门").FontSize(16).Bold()
				ui.Text(c, fmt.Sprintf("共 %d 个", len(a.knowledgeBaseWorkspace.Departments))).FontSize(11).TextColor(portalMuted)
			})
			if len(a.knowledgeBaseWorkspace.Departments) == 0 {
				dictionaryEmptyState(c, "暂无可授权的部门", "当前项目还没有可授权的部门")
				return
			}
			ui.Scroll(c.Key("knowledge-department-list")).Grow(1).FillWidth().Children(func() {
				ui.Column(c).FillWidth().Gap(1).Background(portalLine).Padding(1).Children(func() {
					for _, department := range a.knowledgeBaseWorkspace.Departments {
						item := department
						selected := item.ID == a.knowledgeBaseDepartmentID
						accent, nameColor := ui.Color{}, portalInk
						if selected {
							accent, nameColor = portalCyan, portalActiveInk
						}
						styledTableRow(ui.Row(c).FillWidth().Height(46).AlignItems(ui.Center), selected).Children(func() {
							ui.Box(c).Width(4).Height(46).Background(accent)
							hit := ui.Box(c.Key(fmt.Sprintf("knowledge-department-%d", item.ID))).Grow(1).Padding(8, 10).Children(func() {
								name := ui.Text(c, item.Name).SingleLine().TextColor(nameColor)
								if selected {
									name.Bold()
								}
							})
							if hit.Clicked() && !selected {
								a.selectKnowledgeBaseDepartment(item.ID)
							}
						})
					}
				})
			})
		})
		ui.Column(c).Grow(3).Basis(520).MinWidth(360).FillHeight().Padding(14).Gap(12).
			Border(1, portalLine).Radius(8).Background(portalSidebar).Children(func() {
			granted := 0
			for _, library := range a.knowledgeBaseWorkspace.Libraries {
				if a.knowledgeBaseGrantChecks[library.ID] {
					granted++
				}
			}
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Column(c).Gap(3).Children(func() {
					ui.Text(c, "可访问知识库").FontSize(16).Bold()
					subtitle := "请先在左侧选择部门"
					if a.knowledgeBaseDepartmentSelection != "" {
						subtitle = a.knowledgeBaseDepartmentSelection
					}
					ui.Text(c, subtitle).FontSize(11).SingleLine().TextColor(portalCyan)
				})
				ui.Spacer(c)
				ui.Text(c, fmt.Sprintf("已授权 %d / %d", granted, len(a.knowledgeBaseWorkspace.Libraries))).FontSize(11).TextColor(portalMuted)
			})
			if len(a.knowledgeBaseWorkspace.Libraries) == 0 {
				dictionaryEmptyState(c, "暂无知识库", "当前项目还没有知识库可授权")
			} else {
				ui.Scroll(c.Key("knowledge-grants")).Grow(1).FillWidth().Children(func() {
					ui.Column(c).FillWidth().Gap(1).Background(portalLine).Padding(1).Children(func() {
						for _, library := range a.knowledgeBaseWorkspace.Libraries {
							item := library
							checked := a.knowledgeBaseGrantChecks[item.ID]
							styledTableRow(ui.Row(c).FillWidth().Height(50).Padding(0, 12).Gap(10).AlignItems(ui.Center), checked).Children(func() {
								label := item.Name + "（" + item.Code + "）"
								ui.Checkbox(c.Key(fmt.Sprintf("knowledge-grant-%d", item.ID)), &checked, label)
								ui.Spacer(c)
								knowledgeStatusChip(c, item.Status)
							})
							a.knowledgeBaseGrantChecks[item.ID] = checked
						}
					})
				})
			}
			ui.Row(c).FillWidth().Justify(ui.End).AlignItems(ui.Center).Gap(10).Children(func() {
				ui.Text(c, "勾选后点击保存生效").FontSize(11).TextColor(portalMuted)
				if permission.Update && a.knowledgeBaseDepartmentID > 0 && ui.PrimaryButton(c, "保存部门权限").Disabled(a.adminLoading).Clicked() {
					a.saveKnowledgeBaseDepartmentGrants()
				}
			})
		})
	})
}

func (a *App) knowledgeBaseLibraryDialog(c *ui.Context) {
	overlay.DialogWith(c, &a.knowledgeBaseLibraryFormOpen, overlay.Options{Width: 620}, func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			title := "新增知识库"
			if a.adminEditingID > 0 {
				title = "编辑知识库"
			}
			ui.Column(c).Gap(3).Children(func() {
				ui.Text(c, title).FontSize(20).Bold()
				ui.Text(c, "所属项目："+a.projectLabel(a.knowledgeBaseProjectID)).FontSize(11).TextColor(portalCyan)
			})
			ui.Form(c, func() {
				ui.Field(c, "编码", func() {
					editing := a.adminEditingID > 0
					ui.TextInput(c.Key("knowledge-library-code"), &a.knowledgeBaseCode).Placeholder("例如：VITAL").ReadOnly(editing).FillWidth()
					if editing {
						ui.Text(c, "编码创建后不可修改").FontSize(11).TextColor(portalMuted)
					}
				})
				ui.Field(c, "名称", func() {
					ui.TextInput(c.Key("knowledge-library-name"), &a.knowledgeBaseName).Placeholder("例如：生命体征").FillWidth()
				})
				ui.Field(c, "说明", func() {
					ui.TextInput(c.Key("knowledge-library-description"), &a.knowledgeBaseDescription).Placeholder("简要说明用途，可选").FillWidth()
				})
				ui.Field(c, "排序", func() {
					ui.TextInput(c.Key("knowledge-library-order"), &a.knowledgeBaseOrder).FillWidth()
				})
				ui.Field(c, "状态", func() {
					ui.Select(c.Key("knowledge-library-status"), &a.knowledgeBaseStatusForm, []string{"正常", "停用"}).FillWidth()
				})
			})
			if a.adminError != "" {
				ui.Text(c, a.adminError).TextColor(portalDanger)
			}
			ui.Row(c).Gap(10).Justify(ui.End).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.cancelKnowledgeBaseLibraryForm()
				}
				if ui.PrimaryButton(c, "保存").Disabled(a.adminLoading).Clicked() {
					a.submitKnowledgeBase()
				}
			})
		})
	})
}

func (a *App) knowledgeBaseNodeDialog(c *ui.Context) {
	overlay.DialogWith(c, &a.knowledgeBaseFormOpen, overlay.Options{Width: 640, MaxHeight: 720}, func() {
		if a.knowledgeBaseFormKind != "node" {
			return
		}
		permission := a.knowledgeBasePermissions
		title := "新增节点"
		if a.adminEditingID > 0 {
			title = "编辑节点"
		}
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Gap(3).Children(func() {
					ui.Text(c, title).FontSize(18).Bold()
					ui.Text(c, "所属项目："+a.projectLabel(a.knowledgeBaseProjectID)).FontSize(11).TextColor(portalCyan)
				})
				ui.Row(c).Gap(8).Children(func() {
					if a.adminEditingID > 0 && permission.Create && ui.Button(c, "新增子节点").Clicked() {
						a.openKnowledgeBaseNodeForm(nil, a.adminEditingID)
					}
					if a.adminEditingID > 0 && permission.Delete && ui.Button(c, "删除节点").Clicked() {
						if node, ok := a.selectedKnowledgeBaseNode(); ok {
							a.requestDelete("knowledge-base-node", node.ID, node.Name+"（"+node.Code+"）")
						}
					}
				})
			})
			ui.Scroll(c.Key("knowledge-node-form")).MaxHeight(560).FillWidth().Children(func() {
				ui.Form(c, func() {
					ui.Text(c, "基本信息").FontSize(12).Bold().TextColor(portalCyan)
					ui.Field(c, "编码", func() {
						ui.TextInput(c.Key("knowledge-code"), &a.knowledgeBaseCode).Placeholder("编辑节点时不可修改编码").Disabled(a.adminEditingID > 0).FillWidth()
					})
					ui.Field(c, "名称", func() {
						ui.TextInput(c.Key("knowledge-name"), &a.knowledgeBaseName).Placeholder("例如：生命体征").FillWidth()
					})
					parents := []string{"无上级节点"}
					for _, node := range knowledgeBaseNodeTree(a.knowledgeBaseNodes) {
						if node.Node.ID != a.adminEditingID {
							parents = append(parents, strings.Repeat("　", node.Depth)+node.Node.Name+"（"+node.Node.Code+"）")
						}
					}
					ui.Field(c, "标识", func() {
						ui.TextInput(c.Key("knowledge-identifier"), &a.knowledgeBaseIdentifier).Placeholder("可选业务标识").FillWidth()
					})
					ui.Field(c, "类型", func() {
						typeSelect := ui.Select(c.Key("knowledge-value-type"), &a.knowledgeBaseValueTypeLabel, knowledgeBaseValueTypeLabels()).FillWidth()
						if typeSelect.Changed() && knowledgeBaseNodeSupportsOptions(knowledgeBaseValueTypeValue(a.knowledgeBaseValueTypeLabel)) {
							a.knowledgeBaseOptionsOpen = true
						}
					})
					ui.Field(c, "上级节点", func() {
						ui.Select(c.Key("knowledge-parent"), &a.knowledgeBaseParentLabel, parents).FillWidth()
					})
					ui.Text(c, "属性").FontSize(12).Bold().TextColor(portalCyan)
					ui.Field(c, "长度", func() {
						ui.TextInput(c.Key("knowledge-max-length"), &a.knowledgeBaseMaxLength).Placeholder("0 表示不限制").FillWidth()
					})
					ui.Field(c, "业务域", func() {
						ui.TextInput(c.Key("knowledge-business"), &a.knowledgeBaseBusinessDomain).Placeholder("可选").FillWidth()
					})
					if a.knowledgeBaseValueTypeLabel == "系统字典" {
						types := a.knowledgeBaseDictionaryTypeLabels()
						ui.Field(c, "系统字典", func() {
							if len(types) > 0 {
								ui.Select(c.Key("knowledge-dictionary-type"), &a.knowledgeBaseDictionaryType, types).FillWidth()
							} else {
								ui.TextInput(c.Key("knowledge-dictionary-type"), &a.knowledgeBaseDictionaryType).Placeholder("例如：gender").FillWidth()
							}
						})
					}
					ui.Field(c, "排序", func() {
						ui.TextInput(c.Key("knowledge-order"), &a.knowledgeBaseOrder).FillWidth()
					})
					ui.Field(c, "状态", func() {
						ui.Select(c.Key("knowledge-status"), &a.knowledgeBaseStatusForm, []string{"正常", "停用"}).FillWidth()
					})
				})
			})
			if knowledgeBaseNodeSupportsOptions(knowledgeBaseValueTypeValue(a.knowledgeBaseValueTypeLabel)) {
				ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "节点选项在右侧抽屉中维护").FontSize(11).TextColor(portalMuted)
					if ui.Button(c, "维护选项").Clicked() {
						a.knowledgeBaseOptionsOpen = true
					}
				})
				if a.knowledgeBaseOptionsTruncated {
					ui.Text(c, a.knowledgeBaseOptionsLimitHint()).TextColor(portalMuted)
				}
			}
			if a.adminError != "" {
				ui.Text(c, a.adminError).TextColor(portalDanger)
			}
			ui.Row(c).Gap(10).Justify(ui.End).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.cancelKnowledgeBaseForm()
				}
				if ui.PrimaryButton(c, "保存").Disabled(a.adminLoading).Clicked() {
					a.submitKnowledgeBase()
				}
			})
		})
	})
}

func (a *App) knowledgeBaseOptionsLimitHint() string {
	count := 0
	if node, ok := a.selectedKnowledgeBaseNode(); ok {
		count = node.OptionCount
		if count < len(node.Options) {
			count = len(node.Options)
		}
	}
	return fmt.Sprintf("该节点有 %d 条选项，超过页面编辑上限 %d 条，请使用导入或导出 Excel 维护选项。", count, knowledgeBaseInlineOptionLimit)
}

func (a *App) knowledgeBaseOptionsDrawer(c *ui.Context) {
	if !a.knowledgeBaseFormOpen || a.knowledgeBaseFormKind != "node" {
		return
	}
	if !knowledgeBaseNodeSupportsOptions(knowledgeBaseValueTypeValue(a.knowledgeBaseValueTypeLabel)) && !a.knowledgeBaseOptionsOpen {
		return
	}
	overlay.DrawerWith(c, &a.knowledgeBaseOptionsOpen, overlay.Options{Width: 880}, func() {
		ui.Column(c).FillWidth().FillHeight().Gap(12).Children(func() {
			ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Gap(3).Children(func() {
					ui.Text(c, "节点选项").FontSize(18).Bold()
					subtitle := a.knowledgeBaseName
					if a.knowledgeBaseCode != "" {
						subtitle += "（" + a.knowledgeBaseCode + "）"
					}
					if subtitle != "" {
						ui.Text(c, subtitle).FontSize(11).TextColor(portalCyan)
					}
				})
				if ui.Button(c, "关闭").Clicked() {
					a.knowledgeBaseOptionsOpen = false
				}
			})
			if a.knowledgeBaseOptionsTruncated {
				ui.Text(c, a.knowledgeBaseOptionsLimitHint()).TextColor(portalMuted)
				return
			}
			ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Text(c, fmt.Sprintf("共 %d 条", len(a.knowledgeBaseOptions))).FontSize(11).TextColor(portalMuted)
				if ui.PrimaryButton(c, "新增选项").Clicked() {
					a.addKnowledgeBaseOption()
				}
			})
			if len(a.knowledgeBaseOptions) == 0 {
				ui.Column(c).Grow(1).FillWidth().Center().Gap(6).Children(func() {
					ui.Text(c, "暂无选项").FontSize(16).Bold()
					ui.Text(c, "点击「新增选项」添加第一条选项").FontSize(12).TextColor(portalMuted)
				})
				return
			}
			ui.Scroll(c.Key("knowledge-options")).Grow(1).FillWidth().Children(func() {
				ui.Column(c).FillWidth().Gap(8).Children(func() {
					ui.Row(c).Gap(8).Padding(4, 0).Background(portalBG).Sticky().Top(0).Children(func() {
						ui.Text(c, "排序").Width(70).FontSize(11).Bold().TextColor(portalMuted)
						ui.Text(c, "选项文本").Grow(1).FontSize(11).Bold().TextColor(portalMuted)
						ui.Text(c, "选项值").Grow(1).FontSize(11).Bold().TextColor(portalMuted)
						ui.Text(c, "拼音码").Width(90).FontSize(11).Bold().TextColor(portalMuted)
						ui.Text(c, "五笔码").Width(90).FontSize(11).Bold().TextColor(portalMuted)
						ui.Text(c, "备注").Grow(1).FontSize(11).Bold().TextColor(portalMuted)
						ui.Text(c, "状态").Width(90).FontSize(11).Bold().TextColor(portalMuted)
						ui.Text(c, "操作").Width(56).FontSize(11).Bold().TextColor(portalMuted)
					})
					for index := range a.knowledgeBaseOptions {
						optionIndex := index
						ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
							order := strconv.Itoa(a.knowledgeBaseOptions[optionIndex].OrderNum)
							ui.TextInput(c.Key(fmt.Sprintf("knowledge-option-order-%d", optionIndex)), &order).Width(70)
							if parsed, err := strconv.Atoi(strings.TrimSpace(order)); err == nil {
								a.knowledgeBaseOptions[optionIndex].OrderNum = parsed
							}
							ui.TextInput(c.Key(fmt.Sprintf("knowledge-option-text-%d", optionIndex)), &a.knowledgeBaseOptions[optionIndex].Text).Placeholder("选项文本").Grow(1)
							ui.TextInput(c.Key(fmt.Sprintf("knowledge-option-value-%d", optionIndex)), &a.knowledgeBaseOptions[optionIndex].Value).Placeholder("选项值").Grow(1)
							ui.TextInput(c.Key(fmt.Sprintf("knowledge-option-pinyin-%d", optionIndex)), &a.knowledgeBaseOptions[optionIndex].PinyinCode).Placeholder("拼音码").Width(90)
							ui.TextInput(c.Key(fmt.Sprintf("knowledge-option-wubi-%d", optionIndex)), &a.knowledgeBaseOptions[optionIndex].WubiCode).Placeholder("五笔码").Width(90)
							ui.TextInput(c.Key(fmt.Sprintf("knowledge-option-comment-%d", optionIndex)), &a.knowledgeBaseOptions[optionIndex].Comment).Placeholder("备注").Grow(1)
							status := dictionaryStatusLabel(a.knowledgeBaseOptions[optionIndex].Status)
							ui.Select(c.Key(fmt.Sprintf("knowledge-option-status-%d", optionIndex)), &status, []string{"正常", "停用"}).Width(90)
							if status == "停用" {
								a.knowledgeBaseOptions[optionIndex].Status = "1"
							} else {
								a.knowledgeBaseOptions[optionIndex].Status = "0"
							}
							if ui.Button(c, "删除").Width(56).Clicked() {
								a.removeKnowledgeBaseOption(optionIndex)
							}
						})
					}
				})
			})
		})
	})
}

func (a *App) platformFilesAdminView(c *ui.Context) {
	ui.Row(c).Gap(10).Wrap().AlignItems(ui.Center).Children(func() {
		labels := make([]string, 0, len(a.projects))
		for _, project := range a.projects {
			labels = append(labels, project.Name+"（"+project.Code+"）")
		}
		ui.Text(c, "所属项目").FontSize(11).TextColor(portalMuted)
		ui.Select(c.Key("files-project"), &a.platformFileProjectSelection, labels).Width(220)
		for _, project := range a.projects {
			if a.platformFileProjectSelection == project.Name+"（"+project.Code+"）" && project.ID != a.platformFileProjectID {
				a.selectPlatformFileProject(project.ID)
			}
		}
		ui.Text(c, "文件名").FontSize(11).TextColor(portalMuted)
		ui.TextInput(c.Key("files-search"), &a.platformFileKeyword).Placeholder("搜索文件名").Width(180)
		ui.Text(c, "状态").FontSize(11).TextColor(portalMuted)
		ui.Select(c.Key("files-status"), &a.platformFileStatusLabel, []string{"全部", "上传中", "完成", "已隔离"}).Width(110)
		if mapped := platformFileStatusValue(a.platformFileStatusLabel); mapped != a.platformFileStatus {
			a.platformFileStatus = mapped
			a.platformFilePage = 1
			a.loadPlatformFilesAdmin()
		}
		ui.Text(c, "文件分类").FontSize(11).TextColor(portalMuted)
		if a.platformFilePurposeLabel == "" {
			a.platformFilePurposeLabel = "全部"
		}
		ui.Select(c.Key("files-purpose"), &a.platformFilePurposeLabel, platformFilePurposeOptions(a.platformFilePurpose, true)).Width(140)
		if mapped := platformFilePurposeCode(a.platformFilePurposeLabel); a.platformFilePurposeLabel == "全部" && a.platformFilePurpose != "" {
			a.platformFilePurpose, a.platformFilePage = "", 1
			a.loadPlatformFilesAdmin()
		} else if a.platformFilePurposeLabel != "全部" && mapped != a.platformFilePurpose {
			a.platformFilePurpose, a.platformFilePage = mapped, 1
			a.loadPlatformFilesAdmin()
		}
		ui.Text(c, "每页").FontSize(11).TextColor(portalMuted)
		ui.Select(c.Key("files-page-size"), &a.platformFilePageSizeLabel, []string{"20", "50", "100"}).Width(80)
		if size, err := strconv.Atoi(a.platformFilePageSizeLabel); err == nil && size != a.platformFilePageSize && (size == 20 || size == 50 || size == 100) {
			a.platformFilePageSize = size
			a.platformFilePage = 1
			a.loadPlatformFilesAdmin()
		}
		if ui.Button(c, "查询").Disabled(a.adminLoading).Clicked() {
			a.platformFilePage = 1
			a.loadPlatformFilesAdmin()
		}
		if a.platformFileProjectID > 0 && ui.PrimaryButton(c, "上传文件").Clicked() {
			a.openPlatformFileUploadForm()
		}
	})
	a.platformFileDialog(c)
	if a.adminLoading && !a.platformFileFormOpen {
		loading.Inline(c, "正在加载文件…")
		return
	}
	if a.adminError != "" && !a.platformFileFormOpen {
		ui.Text(c, a.adminError).TextColor(portalDanger)
	}
	ui.Text(c, fmt.Sprintf("共 %d 个文件", a.platformFileTotal)).FontSize(11).TextColor(portalMuted)
	if len(a.platformFiles) == 0 {
		ui.Text(c, "暂无文件").TextColor(portalMuted)
	} else {
		for _, file := range a.platformFiles {
			item := file
			styledTableRow(ui.Row(c).FillWidth().Padding(8, 10).Gap(10).AlignItems(ui.Center), false).Children(func() {
				ui.Text(c, item.OriginalName).Width(240).SingleLine()
				ui.Text(c, platformFileStatusLabel(item.Status)).Width(80)
				ui.Text(c, platformFilePurposeLabel(item.Purpose)).Label("文件分类").Width(140).SingleLine()
				ui.Text(c, fmt.Sprintf("%d B", item.SizeBytes)).Width(90)
				if item.Status == "AVAILABLE" && ui.Button(c, "下载").Clicked() {
					a.downloadPlatformFile(item)
				}
				if item.Status != "QUARANTINED" && ui.Button(c, "隔离").Clicked() {
					a.requestDeleteVersion("files", item.ID, item.Version, item.OriginalName)
				}
			})
		}
	}
	pages := a.platformFileTotalPages
	if pages > 1 {
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			if ui.Button(c, "上一页").Disabled(a.adminLoading || a.platformFilePage <= 1).Clicked() {
				a.platformFilePage--
				a.loadPlatformFilesAdmin()
			}
			ui.Text(c, fmt.Sprintf("%d / %d", a.platformFilePage, pages)).TextColor(portalMuted)
			if ui.Button(c, "下一页").Disabled(a.adminLoading || a.platformFilePage >= pages).Clicked() {
				a.platformFilePage++
				a.loadPlatformFilesAdmin()
			}
		})
	}
}

func (a *App) platformFileDialog(c *ui.Context) {
	ui.Modal(c, &a.platformFileFormOpen, func() {
		ui.Column(c).Width(480).Gap(12).Children(func() {
			ui.Text(c, "上传文件").FontSize(18).Bold()
			ui.Text(c, "所属项目："+a.projectLabel(a.platformFileProjectID)).FontSize(11).TextColor(portalCyan)
			ui.Form(c, func() {
				ui.Field(c, "文件", func() {
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						name := a.platformFileUploadName
						if name == "" {
							name = "尚未选择文件"
						}
						ui.Text(c, name).Grow(1).SingleLine()
						if ui.Button(c, "选择文件").Disabled(a.platformFileUploading).Clicked() {
							a.choosePlatformFileUpload()
						}
					})
				})
				ui.Field(c, "文件分类", func() {
					if a.platformFileUploadPurposeLabel == "" {
						a.platformFileUploadPurposeLabel = platformFilePurposeLabel(a.platformFileUploadPurpose)
					}
					ui.Select(c.Key("files-upload-purpose"), &a.platformFileUploadPurposeLabel, platformFilePurposeOptions(a.platformFileUploadPurpose, false)).FillWidth().Disabled(a.platformFileUploading)
					a.platformFileUploadPurpose = platformFilePurposeCode(a.platformFileUploadPurposeLabel)
				})
				ui.Field(c, "业务类型", func() {
					ui.TextInput(c.Key("files-upload-business-type"), &a.platformFileUploadBusinessType).FillWidth()
				})
				ui.Field(c, "业务编号", func() {
					ui.TextInput(c.Key("files-upload-business-id"), &a.platformFileUploadBusinessID).FillWidth()
				})
			})
			if a.platformFileUploading {
				// 显示进度向真实进度平滑过渡，保证进度条有可见动画而非跳变。
				target := float64(a.platformFileUploadPercent)
				if a.platformFileUploadDisplay < target {
					a.platformFileUploadDisplay += (target - a.platformFileUploadDisplay) * 0.22
					if target-a.platformFileUploadDisplay < 0.6 {
						a.platformFileUploadDisplay = target
					}
					c.Invalidate()
				} else if a.platformFileUploadDisplay > target {
					a.platformFileUploadDisplay = target
				}
				ui.Column(c).FillWidth().Gap(6).Children(func() {
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
						ui.Text(c, a.platformFileUploadStage).FontSize(12).TextColor(portalMuted)
						ui.Text(c, fmt.Sprintf("%d%%", a.platformFileUploadPercent)).FontSize(12).Bold().TextColor(portalCyan)
					})
					ui.Progress(c, a.platformFileUploadDisplay/100).Label("上传进度").FillWidth().TextColor(portalCyan)
					ui.Text(c, formatFileBytes(a.platformFileUploadSent)+" / "+formatFileBytes(a.platformFileUploadTotal)).FontSize(11).TextColor(portalMuted)
				})
			}
			if a.adminError != "" {
				ui.Text(c, a.adminError).TextColor(portalDanger)
			}
			ui.Row(c).Gap(10).Justify(ui.End).Children(func() {
				if ui.Button(c, "取消").Disabled(a.platformFileUploading).Clicked() {
					a.platformFileFormOpen = false
				}
				if ui.PrimaryButton(c, "开始上传").Disabled(a.adminLoading).Clicked() {
					a.uploadPlatformFile()
				}
			})
		})
	})
}
