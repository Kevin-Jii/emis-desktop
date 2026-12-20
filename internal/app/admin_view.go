package app

import (
	"fmt"
	"strings"

	"emis-desktop/internal/api"
	"emis-desktop/internal/icons"
	"emis-desktop/internal/loading"
	"emis-desktop/internal/visual"
	"github.com/egoist/mygo/ui"
)

func (a *App) platformAdminView(c *ui.Context) {
	ui.Row(c).Fill().Background(portalBG).TextColor(portalInk).Children(func() {
		a.platformSidebar(c)
		ui.Column(c).Grow(1).FillHeight().Children(func() {
			ui.Row(c).FillWidth().Height(visual.PortalHeaderHeight).Padding(0, 28).AlignItems(ui.Center).Justify(ui.SpaceBetween).BorderWidth(0, 0, 1, 0).BorderColor(portalLine).Background(portalHeader).Children(func() {
				ui.Column(c).Gap(3).Children(func() {
					ui.Text(c, "身份平台  /  "+a.activeMenu.GroupName).FontSize(10).TextColor(portalMuted)
					ui.Text(c, a.activeMenu.Name).FontSize(20).Bold()
				})
				ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
					a.platformStatusView(c)
					if ui.Button(c, "返回工作台").Clicked() {
						a.closePlatformMenu()
					}
				})
			})
			ui.Column(c).Grow(1).FillWidth().Padding(28, 32).Gap(18).Children(func() {
				ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					ui.Column(c).Gap(5).Children(func() {
						ui.Text(c, a.activeMenu.Name).FontSize(26).Bold()
						ui.Text(c, nativePageDescription(a.activeMenu.Path)).FontSize(12).TextColor(portalMuted)
					})
					ui.Text(c, "原生平台管理").FontSize(11).TextColor(portalCyan).Padding(7, 10).Border(1, portalLine).Radius(5)
				})
				if a.activeMenu.Path == "/projects" {
					a.projectsAdminView(c)
				} else if a.activeMenu.Path == "/project-menus" {
					a.projectMenusAdminView(c)
				} else if a.activeMenu.Path == "/users" {
					a.usersAdminView(c)
				} else if a.activeMenu.Path == "/departments" {
					a.departmentsAdminView(c)
				} else if a.activeMenu.Path == "/roles" {
					a.rolesAdminView(c)
				} else if a.activeMenu.Path == "/medications" {
					a.medicationsAdminView(c)
				} else if knowledgeDictionaryResource(a.activeMenu.Path) != "" {
					a.knowledgeDictionaryAdminView(c)
				} else if a.activeMenu.Path == "/knowledge-base" {
					a.knowledgeBaseAdminView(c)
				} else if a.activeMenu.Path == "/files" {
					a.platformFilesAdminView(c)
				} else if resource := adminResourceForPath(a.activeMenu.Path); resource != "" {
					a.adminResourceView(c, resource)
				} else {
					a.adminMigrationPlaceholder(c)
				}
			})
		})
	})
}

func (a *App) adminMigrationPlaceholder(c *ui.Context) {
	ui.Column(c).Grow(1).FillWidth().Center().Gap(10).Border(1, portalLine).Radius(8).Children(func() {
		ui.Icon(c, icons.ForMenu(a.activeMenu.Path, a.activeMenu.Icon)).Size(34, 34)
		ui.Text(c, a.activeMenu.Name+"正在迁移为原生页面").FontSize(18).Bold()
		ui.Text(c, "此入口已不再打开浏览器；列表、表单与权限交互将在这里完成。").FontSize(12).TextColor(portalMuted)
	})
}

func (a *App) adminResourceView(c *ui.Context, resource string) {
	if resource == "dictionaries" && a.dictionaryResource == "dictionary-items" {
		resource = "dictionary-items"
	}
	permission := a.adminResources[resource]
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		if resource == "dictionary-items" && ui.Button(c, "返回字典类型").Clicked() {
			a.closeDictionaryItems()
		}
		ui.TextInput(c.Key("admin-search"), &a.adminSearch).Placeholder("搜索当前列表").Width(300)
		if ui.Button(c, "刷新").Disabled(a.adminLoading).Clicked() {
			a.loadAdminResource(resource)
		}
		ui.Text(c, fmt.Sprintf("共 %d 条", a.adminTotal)).FontSize(11).TextColor(portalMuted)
		if resource == "dictionary-items" {
			ui.Text(c, "字典类型："+a.dictionarySelectedType).FontSize(11).TextColor(portalCyan)
		}
		ui.Spacer(c)
		switch {
		case resource == "configs" && permission.Permissions.Create:
			if ui.PrimaryButton(c, "新增配置").Clicked() {
				a.openConfigForm(nil)
			}
		case resource == "campuses" && permission.Permissions.Create:
			if ui.PrimaryButton(c, "新增院区").Clicked() {
				a.openCampusForm(nil)
			}
		case resource == "dictionaries" && permission.Permissions.Create:
			if ui.PrimaryButton(c, "新增字典").Clicked() {
				a.openDictionaryForm(resource, nil)
			}
		case resource == "dictionary-items" && permission.Permissions.Create:
			if ui.PrimaryButton(c, "新增字典数据").Clicked() {
				a.openDictionaryForm(resource, nil)
			}
		}
	})
	a.configDialog(c)
	a.campusDialog(c)
	a.dictionaryDialog(c)
	a.deleteConfirmDialog(c)
	if a.adminLoading {
		loading.Inline(c, "正在加载管理数据…")
		return
	}
	if a.adminError != "" {
		ui.Text(c, a.adminError).TextColor(loginDanger)
		return
	}
	rows := a.adminRows
	if resource == "dictionary-items" && a.dictionarySelectedType != "" {
		rows = filterDictionaryType(rows, a.dictionarySelectedType)
	}
	rows = filterAdminRows(rows, a.adminSearch)
	if len(rows) == 0 {
		ui.Column(c).Grow(1).Center().Gap(6).Children(func() {
			ui.Text(c, "暂无数据").FontSize(18).Bold()
			ui.Text(c, "调整搜索条件或刷新后重试").TextColor(portalMuted)
		})
		return
	}
	pageRows, pages := paginateAdminRows(rows, a.adminPage, a.adminPageSize)
	switch resource {
	case "logs":
		a.auditLogRows(c, pageRows)
	case "configs":
		a.configRows(c, pageRows, permission)
	case "campuses":
		a.campusRows(c, pageRows, permission)
	case "dictionaries", "dictionary-items":
		a.dictionaryRows(c, resource, pageRows, permission)
	default:
		a.genericAdminRows(c, pageRows)
	}
	a.adminPagination(c, pages)
}

func filterDictionaryType(rows []map[string]any, dictType string) []map[string]any {
	result := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		if adminString(row["dict_type"]) == dictType {
			result = append(result, row)
		}
	}
	return result
}

func paginateAdminRows[T any](rows []T, page, size int) ([]T, int) {
	if size <= 0 {
		size = 10
	}
	pages := (len(rows) + size - 1) / size
	if pages < 1 {
		pages = 1
	}
	if page < 0 {
		page = 0
	}
	if page >= pages {
		page = pages - 1
	}
	start := page * size
	if start >= len(rows) {
		return nil, pages
	}
	end := start + size
	if end > len(rows) {
		end = len(rows)
	}
	return rows[start:end], pages
}

func (a *App) adminPagination(c *ui.Context, pages int) {
	if pages <= 1 {
		return
	}
	ui.Row(c).Justify(ui.Center).AlignItems(ui.Center).Gap(10).Children(func() {
		if ui.Button(c, "上一页").Disabled(a.adminPage <= 0).Clicked() {
			a.adminPage--
		}
		ui.Text(c, fmt.Sprintf("%d / %d", a.adminPage+1, pages)).TextColor(portalMuted)
		if ui.Button(c, "下一页").Disabled(a.adminPage >= pages-1).Clicked() {
			a.adminPage++
		}
	})
}

func filterAdminRows(rows []map[string]any, query string) []map[string]any {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return rows
	}
	result := make([]map[string]any, 0)
	for _, row := range rows {
		for _, value := range row {
			if strings.Contains(strings.ToLower(fmt.Sprint(value)), query) {
				result = append(result, row)
				break
			}
		}
	}
	return result
}

func (a *App) auditLogRows(c *ui.Context, rows []map[string]any) {
	adminTable(c, "audit-logs-table", func() {
		a.adminRow(c, []string{"操作人", "模块", "动作", "请求路径", "时间"}, true)
		for _, row := range rows {
			a.adminRow(c, []string{adminString(row["username"]), adminString(row["module"]), adminString(row["action"]), adminString(row["path"]), adminString(row["create_time"])}, false)
		}
	})
}

func (a *App) configRows(c *ui.Context, rows []map[string]any, permission api.AdminResource) {
	adminTable(c, "configs-table", func() {
		a.adminRow(c, []string{"配置名称", "参数键", "参数值", "类型", "操作"}, true)
		for _, row := range rows {
			value := row
			styledTableRow(ui.Row(c).FillWidth().Padding(10, 12).Gap(12), false).Children(func() {
				for _, field := range []string{"config_name", "config_key", "config_value", "config_type"} {
					ui.Text(c, adminString(value[field])).Width(180).SingleLine()
				}
				ui.Row(c).Width(160).Gap(6).Children(func() {
					if permission.Permissions.Update && ui.Button(c.Key("edit-"+adminString(value["config_id"])), "编辑").Clicked() {
						a.openConfigForm(value)
					}
					if permission.Permissions.Delete && ui.Button(c.Key("delete-"+adminString(value["config_id"])), "删除").Clicked() {
						a.requestDelete("configs", adminInt64(value["config_id"]), adminString(value["config_name"]))
					}
				})
			})
		}
	})
}

func (a *App) campusRows(c *ui.Context, rows []map[string]any, permission api.AdminResource) {
	adminTable(c, "campuses-table", func() {
		a.adminRow(c, []string{"院区编码", "院区名称", "绑定项目", "项目名称", "状态", "操作"}, true)
		for _, row := range rows {
			value := row
			styledTableRow(ui.Row(c).FillWidth().Padding(10, 12).Gap(12), false).Children(func() {
				ui.Text(c, adminString(value["code"])).Width(150).SingleLine()
				ui.Text(c, adminString(value["name"])).Width(150).SingleLine()
				ui.Text(c, adminString(value["project_count"])).Width(150).SingleLine()
				ui.Text(c, adminString(value["project_names"])).Width(150).SingleLine()
				status := "停用"
				if adminBool(value["enabled"]) {
					status = "启用"
				}
				ui.Text(c, status).Width(150)
				ui.Row(c).Width(180).Gap(6).Children(func() {
					id := adminInt64(value["campus_id"])
					if permission.Permissions.Update && ui.Button(c.Key(fmt.Sprintf("campus-edit-%d", id)), "编辑").Clicked() {
						a.openCampusForm(value)
					}
					if permission.Permissions.Delete && ui.Button(c.Key(fmt.Sprintf("campus-delete-%d", id)), "删除").Clicked() {
						a.requestDelete("campuses", id, adminString(value["name"]))
					}
				})
			})
		}
	})
}

func (a *App) dictionaryRows(c *ui.Context, resource string, rows []map[string]any, permission api.AdminResource) {
	adminTable(c, resource+"-table", func() {
		if resource == "dictionaries" {
			a.adminRow(c, []string{"字典名称", "字典类型", "状态", "说明", "操作"}, true)
		} else {
			a.adminRow(c, []string{"排序", "标签", "值", "状态", "操作"}, true)
		}
		for _, row := range rows {
			value := row
			styledTableRow(ui.Row(c).FillWidth().Padding(10, 12).Gap(12), false).Children(func() {
				id, label := adminInt64(value["dict_id"]), adminString(value["dict_name"])
				if resource == "dictionaries" {
					ui.Text(c, label).Width(180).SingleLine()
					ui.Text(c, adminString(value["dict_type"])).Width(180).SingleLine()
					ui.Text(c, dictionaryStatusLabel(value["status"])).Width(180)
					ui.Text(c, adminString(value["remark"])).Width(180).SingleLine()
				} else {
					id, label = adminInt64(value["dict_code"]), adminString(value["dict_label"])
					ui.Text(c, adminString(value["dict_sort"])).Width(180).SingleLine()
					ui.Text(c, label).Width(180).SingleLine()
					ui.Text(c, adminString(value["dict_value"])).Width(180).SingleLine()
					ui.Text(c, dictionaryStatusLabel(value["status"])).Width(180)
				}
				ui.Row(c).Width(230).Gap(6).Children(func() {
					if resource == "dictionaries" && a.adminResources["dictionary-items"].Permissions.Read && ui.Button(c.Key(fmt.Sprintf("dictionary-items-%d", id)), "维护字典数据").Clicked() {
						a.openDictionaryItems(adminString(value["dict_type"]))
					}
					if permission.Permissions.Update && ui.Button(c.Key(fmt.Sprintf("dictionary-edit-%s-%d", resource, id)), "编辑").Clicked() {
						a.openDictionaryForm(resource, value)
					}
					if permission.Permissions.Delete && ui.Button(c.Key(fmt.Sprintf("dictionary-delete-%s-%d", resource, id)), "删除").Clicked() {
						a.requestDelete(resource, id, label)
					}
				})
			})
		}
	})
}

func (a *App) genericAdminRows(c *ui.Context, rows []map[string]any) {
	ui.Column(c).Grow(1).FillWidth().Gap(6).Children(func() {
		for _, row := range rows {
			ui.Text(c, fmt.Sprint(row)).FontSize(11).Padding(10, 12).Border(1, portalLine).Radius(4)
		}
	})
}
func adminTable(c *ui.Context, key string, body func()) {
	ui.Column(c).Grow(1).FillWidth().Background(portalBG).Children(func() {
		ui.Scroll(c.Key(key)).Grow(1).FillWidth().Children(func() {
			ui.Column(c).FillWidth().Gap(1).Background(portalLine).Padding(1).Children(body)
		})
	})
}

func (a *App) adminRow(c *ui.Context, values []string, header bool) {
	row := ui.Row(c).FillWidth().Padding(10, 12).Gap(12).Background(portalBG)
	if header {
		row.Sticky().Top(0)
	} else {
		row = styledTableRow(row, false)
	}
	row.Children(func() {
		for _, value := range values {
			text := ui.Text(c, value).Width(180).SingleLine()
			if header {
				text.Bold().TextColor(portalCyan)
			}
		}
	})
}

func (a *App) medicationsAdminView(c *ui.Context) {
	permission := a.adminResources["medications"]
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		labels := make([]string, 0, len(a.projects))
		for _, project := range a.projects {
			labels = append(labels, project.Name+"（"+project.Code+"）")
		}
		ui.Select(c.Key("medication-project"), &a.medicationProjectSelection, labels).Label("所属项目").Width(250)
		for _, project := range a.projects {
			if a.medicationProjectSelection == project.Name+"（"+project.Code+"）" && project.ID != a.medicationProjectID {
				a.selectMedicationProject(project.ID)
			}
		}
		ui.TextInput(c.Key("medication-search"), &a.adminSearch).Placeholder("搜索药品编码、名称、通用名或厂家").Width(300)
		if ui.Button(c, "刷新").Disabled(a.adminLoading).Clicked() {
			a.loadMedicationsAdmin()
		}
		ui.Text(c, fmt.Sprintf("共 %d 条药品", a.adminTotal)).FontSize(11).TextColor(portalMuted)
		ui.Spacer(c)
		if permission.Permissions.Create && a.medicationProjectID > 0 && ui.PrimaryButton(c, "新增药品").Clicked() {
			a.openMedicationForm(nil)
		}
	})
	a.medicationDialog(c)
	a.deleteConfirmDialog(c)
	if a.adminLoading {
		loading.Inline(c, "正在加载药品数据…")
		return
	}
	if a.adminError != "" && !a.medicationFormOpen {
		ui.Text(c, a.adminError).TextColor(loginDanger)
		return
	}
	rows := filterAdminRows(a.adminRows, a.adminSearch)
	if len(a.projects) == 0 {
		ui.Column(c).Grow(1).Center().Children(func() { ui.Text(c, "暂无可管理项目").FontSize(18).Bold() })
		return
	}
	if len(rows) == 0 {
		ui.Column(c).Grow(1).Center().Children(func() { ui.Text(c, "当前项目暂无药品").FontSize(18).Bold() })
		return
	}
	pageRows, pages := paginateAdminRows(rows, a.adminPage, a.adminPageSize)
	adminTable(c, "medications-table", func() {
		a.adminRow(c, []string{"药品编码", "药品名称", "通用名", "规格", "剂型", "生产厂家", "状态", "操作"}, true)
		for _, row := range pageRows {
			value := row
			styledTableRow(ui.Row(c).FillWidth().Padding(10, 12).Gap(12), false).Children(func() {
				ui.Text(c, adminString(value["drug_code"])).Width(140).SingleLine()
				ui.Text(c, adminString(value["drug_name"])).Width(160).SingleLine()
				ui.Text(c, adminString(value["generic_name"])).Width(140).SingleLine()
				ui.Text(c, adminString(value["specification"])).Width(120).SingleLine()
				ui.Text(c, adminString(value["dosage_form"])).Width(100).SingleLine()
				ui.Text(c, adminString(value["manufacturer"])).Width(160).SingleLine()
				ui.Text(c, dictionaryStatusLabel(value["status"])).Width(80)
				id := adminInt64(value["medication_id"])
				ui.Row(c).Width(160).Gap(6).Children(func() {
					if permission.Permissions.Update && ui.Button(c.Key(fmt.Sprintf("medication-edit-%d", id)), "编辑").Clicked() {
						a.openMedicationForm(value)
					}
					if permission.Permissions.Delete && ui.Button(c.Key(fmt.Sprintf("medication-delete-%d", id)), "删除").Clicked() {
						a.requestDelete("medications", id, adminString(value["drug_name"])+"（"+adminString(value["drug_code"])+"）")
					}
				})
			})
		}
	})
	a.adminPagination(c, pages)
}

func (a *App) medicationDialog(c *ui.Context) {
	ui.Modal(c, &a.medicationFormOpen, func() {
		ui.Column(c).Width(620).Gap(12).Children(func() {
			title := "新增药品"
			if a.adminEditingID > 0 {
				title = "编辑药品"
			}
			ui.Text(c, title).FontSize(20).Bold()
			ui.Text(c, "所属项目："+a.projectLabel(a.medicationProjectID)).FontSize(11).TextColor(portalCyan)
			ui.Row(c).Gap(12).Children(func() {
				ui.TextInput(c.Key("medication-code"), &a.medicationCode).Label("药品编码").Placeholder("请输入院内药品编码").Grow(1)
				ui.TextInput(c.Key("medication-name"), &a.medicationName).Label("药品名称").Grow(1)
			})
			ui.Row(c).Gap(12).Children(func() {
				ui.TextInput(c.Key("medication-generic"), &a.medicationGenericName).Label("通用名").Grow(1)
				ui.TextInput(c.Key("medication-pinyin"), &a.medicationPinyin).Label("拼音码").Grow(1)
			})
			ui.Row(c).Gap(12).Children(func() {
				ui.TextInput(c.Key("medication-spec"), &a.medicationSpecification).Label("规格").Grow(1)
				ui.TextInput(c.Key("medication-form"), &a.medicationDosageForm).Label("剂型").Grow(1)
				ui.TextInput(c.Key("medication-unit"), &a.medicationUnit).Label("单位").Grow(1)
			})
			ui.Row(c).Gap(12).Children(func() {
				ui.TextInput(c.Key("medication-manufacturer"), &a.medicationManufacturer).Label("生产厂家").Grow(1)
				ui.TextInput(c.Key("medication-approval"), &a.medicationApprovalNumber).Label("批准文号").Grow(1)
			})
			ui.Row(c).Gap(12).Children(func() {
				ui.TextInput(c.Key("medication-category"), &a.medicationCategory).Label("药品类别").Grow(1)
				ui.Select(c.Key("medication-status"), &a.medicationStatus, []string{"正常", "停用"}).Label("状态").Width(140)
			})
			ui.TextInput(c.Key("medication-remark"), &a.medicationRemark).Label("备注").FillWidth()
			if a.adminError != "" {
				ui.Text(c, a.adminError).TextColor(loginDanger)
			}
			ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.medicationFormOpen = false
				}
				if ui.PrimaryButton(c, "保存药品").Disabled(a.adminLoading).Clicked() {
					a.submitMedication()
				}
			})
		})
	})
}

func (a *App) platformSidebar(c *ui.Context) {
	groupName, items := a.sidebarGroup()
	ui.Column(c).Width(232).FillHeight().Background(portalSidebar).BorderWidth(0, 1, 0, 0).BorderColor(portalLine).Children(func() {
		ui.Scroll(c).Grow(1).FillWidth().Children(func() {
			ui.Column(c).FillWidth().Padding(16, 12).Gap(2).Children(func() {
				a.sidebarItem(c, "admin-menu-workbench", "工作台", icons.Must(icons.LayoutDashboard), false, func() {
					a.closePlatformMenu()
				})
				if groupName != "" {
					ui.Text(c, groupName).FontSize(12).TextColor(portalMuted).Padding(10, 12, 6, 12)
				}
				for _, item := range items {
					menu := item
					if menu.GroupKey == "" {
						menu.GroupKey = a.activeMenu.GroupKey
					}
					if menu.GroupName == "" {
						menu.GroupName = a.activeMenu.GroupName
					}
					a.sidebarItem(c, fmt.Sprintf("admin-menu-%d", menu.ID), menu.Name, icons.ForMenu(menu.Path, menu.Icon), menu.ID == a.activeMenu.ID || (menu.ID == 0 && menu.Path == a.activeMenu.Path), func() {
						a.openPlatformMenu(menu)
					})
				}
			})
		})
	})
}

func (a *App) sidebarGroup() (string, []api.PortalMenu) {
	for _, group := range a.menuGroups {
		if a.activeMenu.GroupKey != "" && group.Key == a.activeMenu.GroupKey {
			return group.Name, group.Items
		}
		if a.activeMenu.GroupName != "" && group.Name == a.activeMenu.GroupName {
			return group.Name, group.Items
		}
	}
	for _, group := range a.menuGroups {
		for _, item := range group.Items {
			if (a.activeMenu.ID != 0 && item.ID == a.activeMenu.ID) || (a.activeMenu.Path != "" && item.Path == a.activeMenu.Path) {
				return group.Name, group.Items
			}
		}
	}
	return a.activeMenu.GroupName, nil
}

func (a *App) sidebarItem(c *ui.Context, key, label string, icon *ui.SVG, active bool, onClick func()) {
	bg, ink := ui.Color{}, portalInk
	if active {
		bg, ink = portalActiveBG, portalActiveInk
	}
	item := ui.Button(c.Key(key), "").Label(label).FillWidth().Height(40).Radius(8).Background(bg).TextColor(ink).Border(0, ui.Color{})
	item.Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Padding(0, 12).Children(func() {
			if icon != nil {
				ui.Icon(c, icon).Size(18, 18)
			}
			ui.Text(c, label).FontSize(14)
		})
	})
	if item.Hovered() && !active {
		item.Background(portalSelected)
	}
	if !active && item.Clicked() {
		onClick()
	}
}

func nativePageDescription(path string) string {
	descriptions := map[string]string{
		"/campuses": "维护院区及其项目绑定关系", "/projects": "管理业务项目、访问地址与业务中心", "/project-menus": "配置项目菜单树与按钮权限",
		"/users": "维护用户工号、部门、角色与状态", "/roles": "管理角色、委托链与数据范围", "/departments": "维护项目部门层级与数据边界",
		"/dictionaries": "维护平台数据字典和字典项", "/knowledge-base": "维护知识库、节点、选项和部门权限", "/surgery-dictionary": "维护手术编码与名称字典",
		"/disease-dictionary": "维护疾病编码与名称字典", "/medications": "维护药品基础信息", "/files": "管理平台文件上传与下载", "/configs": "维护平台运行配置", "/logs": "查看平台操作审计日志",
	}
	if value := descriptions[path]; value != "" {
		return value
	}
	return "管理身份平台资源与权限边界"
}
