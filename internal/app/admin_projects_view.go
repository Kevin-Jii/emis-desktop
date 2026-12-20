package app

import (
	"fmt"
	"strings"

	"emis-desktop/internal/api"
	"emis-desktop/internal/loading"
	"github.com/egoist/mygo/ui"
)

func (a *App) projectsAdminView(c *ui.Context) {
	if a.applicationCenterOpen {
		if a.applicationMenuOpen {
			a.businessApplicationMenusView(c)
		} else {
			a.businessApplicationsView(c)
		}
		return
	}
	permission := a.adminResources["projects"]
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.TextInput(c.Key("project-search"), &a.adminSearch).Placeholder("搜索项目名称、编码或地址").Width(320)
		if ui.Button(c, "刷新").Disabled(a.adminLoading).Clicked() {
			a.loadProjectsAdmin()
		}
		ui.Text(c, fmt.Sprintf("共 %d 个项目", len(a.projects))).FontSize(11).TextColor(portalMuted)
		ui.Spacer(c)
		if permission.Permissions.Create && ui.PrimaryButton(c, "新增项目").Clicked() {
			a.openProjectForm(nil)
		}
	})
	if a.adminLoading {
		loading.Inline(c, "正在加载项目…")
		return
	}
	if a.adminError != "" {
		ui.Text(c, a.adminError).TextColor(loginDanger)
	}
	projects := filterProjects(a.projects, a.adminSearch)
	if len(projects) == 0 {
		ui.Column(c).Grow(1).Center().Children(func() { ui.Text(c, "暂无项目").FontSize(18).Bold() })
	} else {
		pageProjects, pages := paginateAdminRows(projects, a.adminPage, a.adminPageSize)
		adminTable(c, "projects-table", func() {
			a.adminRow(c, []string{"项目名称", "项目编码", "访问地址", "状态", "操作"}, true)
			for index := range pageProjects {
				project := pageProjects[index]
				styledTableRow(ui.Row(c).FillWidth().Padding(10, 12).Gap(12), false).Children(func() {
					ui.Text(c, project.Name).Width(180).SingleLine()
					ui.Text(c, project.Code).Width(180).SingleLine()
					ui.Text(c, project.BaseURL).Width(180).SingleLine()
					status := "停用"
					if project.Enabled {
						status = "正常"
					}
					ui.Text(c, status).Width(180)
					ui.Row(c).Width(180).Gap(4).Children(func() {
						if permission.Permissions.Read && ui.Button(c.Key(fmt.Sprintf("project-apps-%d", project.ID)), "业务中心").Clicked() {
							a.openApplicationCenter(project)
						}
						if permission.Permissions.Update && ui.Button(c.Key(fmt.Sprintf("project-edit-%d", project.ID)), "编辑").Clicked() {
							a.openProjectForm(&project)
						}
						if permission.Permissions.Delete && ui.Button(c.Key(fmt.Sprintf("project-delete-%d", project.ID)), "删除").Clicked() {
							a.requestDelete("projects", project.ID, project.Name)
						}
					})
				})
			}
		})
		a.adminPagination(c, pages)
	}
	a.projectDialog(c)
	a.deleteConfirmDialog(c)
}

func filterProjects(projects []api.Project, query string) []api.Project {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return projects
	}
	result := make([]api.Project, 0)
	for _, project := range projects {
		if strings.Contains(strings.ToLower(project.Name+" "+project.Code+" "+project.BaseURL+" "+project.Description), query) {
			result = append(result, project)
		}
	}
	return result
}

func (a *App) projectDialog(c *ui.Context) {
	ui.Modal(c, &a.projectFormOpen, func() {
		ui.Column(c).Width(520).Gap(12).Children(func() {
			title := "新增项目"
			if a.projectEditingID > 0 {
				title = "编辑项目"
			}
			ui.Text(c, title).FontSize(20).Bold()
			ui.Form(c, func() {
				ui.Field(c, "项目名称", func() {
					ui.TextInput(c.Key("project-name"), &a.projectName).Placeholder("例如：急诊系统").FillWidth()
				})
				ui.Field(c, "项目说明", func() {
					ui.TextInput(c.Key("project-description"), &a.projectDescription).Placeholder("简要说明项目用途，可选").FillWidth()
				})
				ui.Field(c, "访问地址", func() {
					ui.TextInput(c.Key("project-url"), &a.projectBaseURL).Placeholder("https://example.com").FillWidth()
				})
				ui.Field(c, "启用状态", func() {
					ui.Checkbox(c, &a.projectEnabled, "启用项目")
				})
			})
			ui.Text(c, "项目编码和系统标识由系统自动生成，无需填写。").FontSize(12).TextColor(portalMuted)
			if a.adminError != "" {
				ui.Text(c, a.adminError).TextColor(loginDanger)
			}
			ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.projectFormOpen = false
				}
				if ui.PrimaryButton(c, "保存项目").Disabled(a.adminLoading).Clicked() {
					a.submitProject()
				}
			})
		})
	})
}

func (a *App) campusDialog(c *ui.Context) {
	ui.Modal(c, &a.campusFormOpen, func() {
		ui.Column(c).Width(540).Gap(12).Children(func() {
			title := "新增院区"
			if a.adminEditingID > 0 {
				title = "编辑院区"
			}
			ui.Text(c, title).FontSize(20).Bold()
			ui.Scroll(c.Key("campus-form-scroll")).MaxHeight(560).FillWidth().Children(func() {
				ui.Form(c, func() {
					ui.Field(c, "院区名称", func() {
						ui.TextInput(c.Key("campus-name"), &a.campusName).FillWidth()
					})
					ui.Field(c, "院区说明", func() {
						ui.TextInput(c.Key("campus-description"), &a.campusDescription).FillWidth()
					})
					ui.Field(c, "绑定项目", func() {
						if len(a.projects) == 0 {
							ui.Text(c, "暂无可绑定项目").TextColor(portalMuted)
						} else {
							ui.Column(c).Gap(7).Padding(10, 12).Border(1, portalLine).Radius(5).Children(func() {
								for index, project := range a.projects {
									ui.Checkbox(c.Key(fmt.Sprintf("campus-project-%d", project.ID)), &a.campusProjectChecks[index], project.Name)
								}
							})
						}
					})
					ui.Field(c, "启用状态", func() {
						ui.Checkbox(c, &a.campusEnabled, "启用院区")
					})
				})
			})
			if a.adminError != "" {
				ui.Text(c, a.adminError).TextColor(loginDanger)
			}
			ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.campusFormOpen = false
				}
				if ui.PrimaryButton(c, "保存院区").Disabled(a.adminLoading).Clicked() {
					a.submitCampus()
				}
			})
		})
	})
}

func (a *App) dictionaryDialog(c *ui.Context) {
	ui.Modal(c, &a.dictionaryFormOpen, func() {
		ui.Column(c).Width(520).Gap(12).Children(func() {
			item := a.dictionaryResource == "dictionary-items"
			title, save := "新增字典", "保存字典"
			if item {
				title, save = "新增字典数据", "保存字典数据"
			}
			if a.adminEditingID > 0 {
				if item {
					title = "编辑字典数据"
				} else {
					title = "编辑字典"
				}
			}
			ui.Text(c, title).FontSize(20).Bold()
			ui.Form(c, func() {
				if item {
					ui.Field(c, "排序", func() {
						ui.TextInput(c.Key("dictionary-sort"), &a.dictionarySort).FillWidth()
					})
					ui.Field(c, "标签", func() {
						ui.TextInput(c.Key("dictionary-label"), &a.dictionaryLabel).FillWidth()
					})
					ui.Field(c, "值", func() {
						ui.TextInput(c.Key("dictionary-value"), &a.dictionaryValue).FillWidth()
					})
				} else {
					ui.Field(c, "字典名称", func() {
						ui.TextInput(c.Key("dictionary-name"), &a.dictionaryName).FillWidth()
					})
				}
				ui.Field(c, "字典类型", func() {
					ui.TextInput(c.Key("dictionary-type"), &a.dictionaryType).Placeholder("编辑时不可修改字典类型").Disabled(a.adminEditingID > 0 || item).FillWidth()
				})
				ui.Field(c, "状态", func() {
					ui.Select(c, &a.dictionaryStatus, []string{"正常", "停用"}).FillWidth()
				})
				ui.Field(c, "说明", func() {
					ui.TextInput(c.Key("dictionary-remark"), &a.dictionaryRemark).FillWidth()
				})
			})
			if a.adminError != "" {
				ui.Text(c, a.adminError).TextColor(loginDanger)
			}
			ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.dictionaryFormOpen = false
				}
				if ui.PrimaryButton(c, save).Disabled(a.adminLoading).Clicked() {
					a.submitDictionary()
				}
			})
		})
	})
}

func (a *App) deleteConfirmDialog(c *ui.Context) {
	ui.Modal(c, &a.deleteConfirmOpen, func() {
		ui.Column(c).Width(440).Gap(12).Children(func() {
			ui.Text(c, "确认删除").FontSize(20).Bold()
			ui.Text(c, "删除后无法恢复。确定删除“"+a.deleteLabel+"”吗？").TextColor(portalMuted)
			if a.adminError != "" {
				ui.Text(c, a.adminError).TextColor(loginDanger)
			}
			ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.deleteConfirmOpen = false
				}
				if ui.PrimaryButton(c, "确认删除").Disabled(a.adminLoading).Clicked() {
					a.confirmDelete()
				}
			})
		})
	})
}

func (a *App) configDialog(c *ui.Context) {
	ui.Modal(c, &a.adminFormOpen, func() {
		ui.Column(c).Width(500).Gap(12).Children(func() {
			title := "新增配置"
			if a.adminEditingID > 0 {
				title = "编辑配置"
			}
			ui.Text(c, title).FontSize(20).Bold()
			ui.Form(c, func() {
				ui.Field(c, "配置名称", func() {
					ui.TextInput(c.Key("config-name"), &a.configName).FillWidth()
				})
				ui.Field(c, "参数键", func() {
					ui.TextInput(c.Key("config-key"), &a.configKey).Placeholder("编辑配置时不可修改参数键").Disabled(a.adminEditingID > 0).FillWidth()
				})
				ui.Field(c, "参数值", func() {
					ui.TextInput(c.Key("config-value"), &a.configValue).FillWidth()
				})
				ui.Field(c, "配置类型", func() {
					ui.Select(c, &a.configType, []string{"Y", "N"}).FillWidth()
				})
				ui.Field(c, "说明", func() {
					ui.TextInput(c.Key("config-remark"), &a.configRemark).FillWidth()
				})
			})
			if a.adminError != "" {
				ui.Text(c, a.adminError).TextColor(loginDanger)
			}
			ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.adminFormOpen = false
				}
				if ui.PrimaryButton(c, "保存配置").Disabled(a.adminLoading).Clicked() {
					a.submitConfig()
				}
			})
		})
	})
}
