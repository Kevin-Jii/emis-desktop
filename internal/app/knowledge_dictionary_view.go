package app

import (
	"fmt"
	"strconv"

	"emis-desktop/internal/icons"
	"emis-desktop/internal/loading"
	"github.com/egoist/mygo/ui"
)

// knowledgeDictionaryAdminView 手术/疾病字典：顶部筛选工具卡 + 条目表格卡（分页在卡内页脚）。
func (a *App) knowledgeDictionaryAdminView(c *ui.Context) {
	title := knowledgeDictionaryTitle(a.activeMenu.Path)
	permission := a.knowledgeDictionaryPermissions
	ui.Column(c).FillWidth().Padding(12, 14).Gap(10).Border(1, portalLine).Radius(8).Background(portalSidebar).Children(func() {
		ui.Row(c).FillWidth().Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, icons.Must(icons.BookOpen)).Size(18, 18).TextColor(portalCyan)
			labels := make([]string, 0, len(a.projects))
			for _, project := range a.projects {
				labels = append(labels, project.Name+"（"+project.Code+"）")
			}
			ui.Text(c, "所属项目").FontSize(11).TextColor(portalMuted)
			ui.Select(c.Key("dictionary-project"), &a.knowledgeDictionaryProjectSelection, labels).Width(220)
			for _, project := range a.projects {
				if a.knowledgeDictionaryProjectSelection == project.Name+"（"+project.Code+"）" && project.ID != a.knowledgeDictionaryProjectID {
					a.selectKnowledgeDictionaryProject(project.ID)
				}
			}
			ui.Spacer(c)
			if permission.Update && a.knowledgeDictionaryProjectID > 0 && ui.Button(c, "导入 Excel").Disabled(a.adminLoading).Clicked() {
				a.importKnowledgeDictionary()
			}
			if permission.Read && a.knowledgeDictionaryProjectID > 0 && ui.Button(c, "导出 Excel").Disabled(a.adminLoading).Clicked() {
				a.exportKnowledgeDictionary()
			}
			if permission.Create && a.knowledgeDictionaryProjectID > 0 && ui.PrimaryButton(c, "新增"+title).Disabled(a.adminLoading).Clicked() {
				a.openKnowledgeDictionaryForm(nil)
			}
		})
		ui.Row(c).FillWidth().Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "关键词").FontSize(11).TextColor(portalMuted)
			ui.TextInput(c.Key("dictionary-search"), &a.knowledgeDictionaryKeyword).Placeholder("搜索编码、名称、拼音码或五笔码").Grow(1).MinWidth(220)
			ui.Text(c, "状态").FontSize(11).TextColor(portalMuted)
			ui.Select(c.Key("dictionary-status"), &a.knowledgeDictionaryStatusLabel, []string{"全部", "正常", "停用"}).Width(110)
			if mapped := knowledgeDictionaryStatusValue(a.knowledgeDictionaryStatusLabel); mapped != a.knowledgeDictionaryStatus {
				a.knowledgeDictionaryStatus = mapped
				a.knowledgeDictionaryPage = 1
				a.loadKnowledgeDictionaryAdmin()
			}
			if ui.PrimaryButton(c, "查询").Disabled(a.adminLoading).Clicked() {
				a.knowledgeDictionaryPage = 1
				a.loadKnowledgeDictionaryAdmin()
			}
			if ui.Button(c, "刷新").Disabled(a.adminLoading).Clicked() {
				a.loadKnowledgeDictionaryAdmin()
			}
		})
	})
	a.knowledgeDictionaryDialog(c)
	a.deleteConfirmDialog(c)
	if a.adminLoading && !a.knowledgeDictionaryFormOpen {
		ui.Column(c).Grow(1).FillWidth().Center().Border(1, portalLine).Radius(8).Background(portalSidebar).Children(func() {
			loading.Inline(c, "正在加载"+title+"…")
		})
		return
	}
	if a.adminError != "" && !a.knowledgeDictionaryFormOpen {
		knowledgeErrorBanner(c, a.adminError)
		return
	}
	ui.Column(c).Grow(1).FillWidth().Padding(14).Gap(12).Border(1, portalLine).Radius(8).Background(portalSidebar).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, title+"条目").FontSize(16).Bold()
			ui.Text(c, fmt.Sprintf("共 %d 条", a.knowledgeDictionaryTotal)).FontSize(11).TextColor(portalMuted)
			ui.Spacer(c)
			ui.Text(c, fmt.Sprintf("启用 %d · 停用 %d", a.knowledgeDictionaryActive, a.knowledgeDictionaryInactive)).FontSize(11).TextColor(portalMuted)
		})
		switch {
		case len(a.projects) == 0:
			dictionaryEmptyState(c, "暂无可管理项目", "当前账号没有可管理的项目")
		case len(a.knowledgeDictionaryEntries) == 0:
			dictionaryEmptyState(c, "暂无"+title+"条目", "当前筛选条件下没有条目，调整关键词或状态后重试")
		default:
			ui.Row(c).FillWidth().Padding(0, 12).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "编码").Width(140).SingleLine().Bold().TextColor(portalCyan)
				ui.Text(c, "名称").Grow(1).SingleLine().Bold().TextColor(portalCyan)
				ui.Text(c, "拼音码").Width(140).SingleLine().Bold().TextColor(portalCyan)
				ui.Text(c, "五笔码").Width(120).SingleLine().Bold().TextColor(portalCyan)
				ui.Text(c, "排序").Width(60).SingleLine().Bold().TextColor(portalCyan)
				ui.Text(c, "状态").Width(64).SingleLine().Bold().TextColor(portalCyan)
				ui.Text(c, "操作").Width(160).SingleLine().Bold().TextColor(portalCyan)
			})
			ui.Scroll(c.Key("knowledge-dictionary-scroll")).Grow(1).FillWidth().Children(func() {
				ui.Column(c).FillWidth().Gap(1).Background(portalLine).Padding(1).Children(func() {
					for _, entry := range a.knowledgeDictionaryEntries {
						value := entry
						styledTableRow(ui.Row(c).FillWidth().Height(50).Padding(0, 12).Gap(12).AlignItems(ui.Center), false).Children(func() {
							ui.Text(c, value.Code).Width(140).SingleLine().TextColor(portalCyan)
							ui.Column(c).Grow(1).Gap(2).Children(func() {
								ui.Text(c, value.Name).SingleLine().Bold()
								if value.Comment != "" {
									ui.Text(c, value.Comment).FontSize(11).SingleLine().TextColor(portalMuted)
								}
							})
							ui.Text(c, value.PinyinCode).Width(140).SingleLine().TextColor(portalMuted)
							ui.Text(c, value.WubiCode).Width(120).SingleLine().TextColor(portalMuted)
							ui.Text(c, strconv.Itoa(value.OrderNum)).Width(60)
							status := dictionaryStatusLabel(value.Status)
							statusColor := portalMuted
							if status == "停用" {
								statusColor = portalDanger
							}
							ui.Text(c, status).Width(64).TextColor(statusColor)
							ui.Row(c).Width(160).Gap(6).Children(func() {
								if permission.Update && ui.Button(c.Key(fmt.Sprintf("dictionary-edit-%d", value.ID)), "编辑").Disabled(a.adminLoading).Clicked() {
									item := value
									a.openKnowledgeDictionaryForm(&item)
								}
								if permission.Delete && ui.Button(c.Key(fmt.Sprintf("dictionary-delete-%d", value.ID)), "删除").Disabled(a.adminLoading).Clicked() {
									a.requestDelete(knowledgeDictionaryResource(a.activeMenu.Path), value.ID, value.Name+"（"+value.Code+"）")
								}
							})
						})
					}
				})
			})
		}
		a.knowledgeDictionaryPagination(c)
	})
}

func (a *App) knowledgeDictionaryPagination(c *ui.Context) {
	pages := a.knowledgeDictionaryTotalPages
	if pages < 1 {
		pages = 1
	}
	ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(10).Children(func() {
		ui.Text(c, fmt.Sprintf("共 %d 条，启用 %d，停用 %d", a.knowledgeDictionaryTotal, a.knowledgeDictionaryActive, a.knowledgeDictionaryInactive)).FontSize(11).TextColor(portalMuted)
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "每页").FontSize(11).TextColor(portalMuted)
			ui.Select(c.Key("dictionary-page-size"), &a.knowledgeDictionaryPageSizeLabel, []string{"20", "50", "100"}).Width(80)
			if size, err := strconv.Atoi(a.knowledgeDictionaryPageSizeLabel); err == nil && size != a.knowledgeDictionaryPageSize && (size == 20 || size == 50 || size == 100) {
				a.knowledgeDictionaryPageSize = size
				a.knowledgeDictionaryPage = 1
				a.loadKnowledgeDictionaryAdmin()
			}
			if ui.Button(c, "上一页").Disabled(a.adminLoading || a.knowledgeDictionaryPage <= 1).Clicked() {
				a.knowledgeDictionaryPage--
				a.loadKnowledgeDictionaryAdmin()
			}
			ui.Text(c, fmt.Sprintf("%d / %d", a.knowledgeDictionaryPage, pages)).TextColor(portalMuted)
			if ui.Button(c, "下一页").Disabled(a.adminLoading || a.knowledgeDictionaryPage >= pages).Clicked() {
				a.knowledgeDictionaryPage++
				a.loadKnowledgeDictionaryAdmin()
			}
		})
	})
}

func (a *App) knowledgeDictionaryDialog(c *ui.Context) {
	ui.Modal(c, &a.knowledgeDictionaryFormOpen, func() {
		ui.Column(c).Width(620).Gap(12).Children(func() {
			title := "新增" + knowledgeDictionaryTitle(a.activeMenu.Path)
			if a.adminEditingID > 0 {
				title = "编辑" + knowledgeDictionaryTitle(a.activeMenu.Path)
			}
			ui.Column(c).Gap(3).Children(func() {
				ui.Text(c, title).FontSize(20).Bold()
				ui.Text(c, "所属项目："+a.projectLabel(a.knowledgeDictionaryProjectID)).FontSize(11).TextColor(portalCyan)
			})
			ui.Form(c, func() {
				ui.Field(c, "编码", func() {
					ui.TextInput(c.Key("dictionary-code"), &a.knowledgeDictionaryCode).Placeholder("编辑时不可修改编码").Disabled(a.adminEditingID > 0).FillWidth()
					if a.adminEditingID > 0 {
						ui.Text(c, "编码创建后不可修改").FontSize(11).TextColor(portalMuted)
					}
				})
				ui.Field(c, "名称", func() {
					ui.TextInput(c.Key("dictionary-name"), &a.knowledgeDictionaryName).FillWidth()
				})
				ui.Field(c, "拼音码", func() {
					ui.TextInput(c.Key("dictionary-pinyin"), &a.knowledgeDictionaryPinyin).FillWidth()
				})
				ui.Field(c, "五笔码", func() {
					ui.TextInput(c.Key("dictionary-wubi"), &a.knowledgeDictionaryWubi).FillWidth()
				})
				ui.Field(c, "排序", func() {
					ui.TextInput(c.Key("dictionary-order"), &a.knowledgeDictionaryOrder).FillWidth()
				})
				ui.Field(c, "状态", func() {
					ui.Select(c.Key("dictionary-form-status"), &a.knowledgeDictionaryStatusForm, []string{"正常", "停用"}).FillWidth()
				})
				ui.Field(c, "备注", func() {
					ui.TextInput(c.Key("dictionary-comment"), &a.knowledgeDictionaryComment).FillWidth()
				})
			})
			if a.adminError != "" {
				ui.Text(c, a.adminError).TextColor(portalDanger)
			}
			ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.knowledgeDictionaryFormOpen = false
				}
				if ui.PrimaryButton(c, "保存").Disabled(a.adminLoading).Clicked() {
					a.submitKnowledgeDictionary()
				}
			})
		})
	})
}
