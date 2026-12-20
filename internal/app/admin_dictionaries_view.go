package app

import (
	"fmt"

	"emis-desktop/internal/loading"
	"github.com/egoist/mygo/ui"
)

// dictionariesAdminView 数据字典左右两列：左列字典名称列表，
// 右列选中字典的数据项，选中左侧联动加载右侧，搜索与分页各自独立。
func (a *App) dictionariesAdminView(c *ui.Context) {
	a.dictionaryDialog(c)
	a.deleteConfirmDialog(c)
	if a.adminError != "" && !a.dictionaryFormOpen && !a.deleteConfirmOpen {
		ui.Text(c, a.adminError).TextColor(loginDanger)
	}
	ui.Row(c).Grow(1).FillWidth().Gap(16).Children(func() {
		a.dictionaryListPanel(c)
		a.dictionaryItemsPanel(c)
	})
}

func (a *App) dictionaryListPanel(c *ui.Context) {
	permission := a.adminResources["dictionaries"]
	rows := filterAdminRows(a.dictionaryRows, a.dictionarySearch)
	pageRows, pages := dictionaryPageRows(rows, &a.dictionaryPage, a.adminPageSize)
	ui.Column(c).Grow(2).Basis(380).MinWidth(340).FillHeight().Padding(14).Gap(12).
		Border(1, portalLine).Radius(8).Background(portalBG).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, "字典").FontSize(16).Bold()
			ui.Text(c, fmt.Sprintf("共 %d 条", len(rows))).FontSize(11).TextColor(portalMuted)
			ui.Spacer(c)
			if permission.Permissions.Create && ui.PrimaryButton(c.Key("dictionary-create"), "新增字典").Disabled(a.adminLoading).Clicked() {
				a.openDictionaryForm("dictionaries", nil)
			}
		})
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			search := ui.TextInput(c.Key("dictionary-search"), &a.dictionarySearch).Placeholder("搜索字典名称或类型").Grow(1)
			if search.Changed() {
				a.dictionaryPage = 0
			}
			if ui.Button(c.Key("dictionary-refresh"), "刷新").Disabled(a.dictionaryLoading || a.adminLoading).Clicked() {
				a.loadDictionariesAdmin()
			}
		})
		ui.Row(c).FillWidth().Padding(0, 12).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "字典名称").Grow(1).Bold().TextColor(portalCyan)
			ui.Text(c, "状态").Width(52).Bold().TextColor(portalCyan)
			ui.Text(c, "操作").Width(124).Bold().TextColor(portalCyan)
		})
		switch {
		case a.dictionaryLoading && len(a.dictionaryRows) == 0:
			ui.Column(c).Grow(1).FillWidth().Center().Children(func() {
				loading.Inline(c, "正在加载字典…")
			})
		case len(rows) == 0:
			ui.Column(c).Grow(1).FillWidth().Center().Gap(6).Children(func() {
				ui.Text(c, "暂无字典").FontSize(16).Bold()
				ui.Text(c, "调整搜索条件或新增字典").FontSize(12).TextColor(portalMuted)
			})
		default:
			ui.Scroll(c.Key("dictionary-list-scroll")).Grow(1).FillWidth().Children(func() {
				ui.Column(c).FillWidth().Gap(1).Background(portalLine).Padding(1).Children(func() {
					for _, row := range pageRows {
						a.dictionaryListRow(c, row, permission.Permissions.Update, permission.Permissions.Delete)
					}
				})
			})
		}
		a.dictionaryPagination(c, "dictionary", &a.dictionaryPage, pages)
	})
}

func (a *App) dictionaryListRow(c *ui.Context, row map[string]any, canUpdate, canDelete bool) {
	id := adminInt64(row["dict_id"])
	selected := id > 0 && id == a.dictionarySelectedID || id == 0 && adminString(row["dict_type"]) == a.dictionarySelectedType && a.dictionarySelectedType != ""
	accent := ui.Color{}
	nameColor := portalInk
	if selected {
		accent, nameColor = portalCyan, portalActiveInk
	}
	meta := adminString(row["dict_type"])
	if remark := adminString(row["remark"]); remark != "" {
		meta += " · " + remark
	}
	styledTableRow(ui.Row(c).FillWidth().Height(48).AlignItems(ui.Center), selected).Children(func() {
		ui.Box(c).Width(4).Height(48).Background(accent)
		hit := ui.Box(c.Key(fmt.Sprintf("dictionary-select-%d", id))).Grow(1).Padding(6, 10).Children(func() {
			ui.Column(c).Gap(3).Children(func() {
				name := ui.Text(c, adminString(row["dict_name"])).SingleLine().TextColor(nameColor)
				if selected {
					name.Bold()
				}
				ui.Text(c, meta).FontSize(11).SingleLine().TextColor(portalMuted)
			})
		})
		if hit.Clicked() {
			a.selectDictionary(row)
		}
		status := dictionaryStatusLabel(row["status"])
		statusColor := portalMuted
		if status == "停用" {
			statusColor = portalDanger
		}
		ui.Text(c, status).Width(52).TextColor(statusColor)
		ui.Row(c).Width(124).Gap(6).Children(func() {
			if canUpdate && ui.Button(c.Key(fmt.Sprintf("dictionary-edit-%d", id)), "编辑").Disabled(a.adminLoading).Clicked() {
				a.openDictionaryForm("dictionaries", row)
			}
			if canDelete && ui.Button(c.Key(fmt.Sprintf("dictionary-delete-%d", id)), "删除").Disabled(a.adminLoading).Clicked() {
				a.requestDelete("dictionaries", id, adminString(row["dict_name"]))
			}
		})
	})
}

func (a *App) dictionaryItemsPanel(c *ui.Context) {
	permission := a.adminResources["dictionary-items"]
	rows := filterAdminRows(a.dictionaryItems, a.dictionaryItemSearch)
	pageRows, pages := dictionaryPageRows(rows, &a.dictionaryItemPage, a.adminPageSize)
	ui.Column(c).Grow(3).Basis(560).MinWidth(460).FillHeight().Padding(14).Gap(12).
		Border(1, portalLine).Radius(8).Background(portalBG).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Column(c).Gap(3).Children(func() {
				ui.Text(c, "字典数据").FontSize(16).Bold()
				subtitle := "请先在左侧选择字典"
				if a.dictionarySelectedType != "" {
					subtitle = a.dictionarySelectedName + " · " + a.dictionarySelectedType
				}
				ui.Text(c, subtitle).FontSize(11).SingleLine().TextColor(portalCyan)
			})
			ui.Spacer(c)
			if permission.Permissions.Create && ui.PrimaryButton(c.Key("dictionary-item-create"), "新增字典数据").
				Disabled(a.adminLoading || a.dictionarySelectedType == "").Clicked() {
				a.openDictionaryForm("dictionary-items", nil)
			}
		})
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			search := ui.TextInput(c.Key("dictionary-item-search"), &a.dictionaryItemSearch).Placeholder("搜索标签、值或说明").Grow(1)
			if search.Changed() {
				a.dictionaryItemPage = 0
			}
			ui.Text(c, fmt.Sprintf("共 %d 条", len(rows))).FontSize(11).TextColor(portalMuted)
			if ui.Button(c.Key("dictionary-item-refresh"), "刷新").
				Disabled(a.dictionaryItemsLoading || a.adminLoading || a.dictionarySelectedType == "").Clicked() {
				a.loadDictionaryItemsAdmin()
			}
		})
		ui.Row(c).FillWidth().Padding(0, 12).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "排序").Width(56).Bold().TextColor(portalCyan)
			ui.Text(c, "标签").Grow(1).Bold().TextColor(portalCyan)
			ui.Text(c, "值").Grow(1).Bold().TextColor(portalCyan)
			ui.Text(c, "状态").Width(52).Bold().TextColor(portalCyan)
			ui.Text(c, "说明").Grow(1).Bold().TextColor(portalCyan)
			ui.Text(c, "操作").Width(124).Bold().TextColor(portalCyan)
		})
		switch {
		case a.dictionarySelectedType == "":
			dictionaryEmptyState(c, "未选择字典", "在左侧选中一个字典后，这里展示它的数据项")
		case !permission.Permissions.Read:
			dictionaryEmptyState(c, "暂无查看权限", "当前账号没有字典数据的查看权限")
		case a.dictionaryItemsLoading && len(a.dictionaryItems) == 0:
			ui.Column(c).Grow(1).FillWidth().Center().Children(func() {
				loading.Inline(c, "正在加载字典数据…")
			})
		case len(rows) == 0:
			dictionaryEmptyState(c, "暂无字典数据", "该字典还没有数据项，或调整搜索条件后重试")
		default:
			ui.Scroll(c.Key("dictionary-items-scroll")).Grow(1).FillWidth().Children(func() {
				ui.Column(c).FillWidth().Gap(1).Background(portalLine).Padding(1).Children(func() {
					for _, row := range pageRows {
						a.dictionaryItemRow(c, row, permission.Permissions.Update, permission.Permissions.Delete)
					}
				})
			})
		}
		a.dictionaryPagination(c, "dictionary-item", &a.dictionaryItemPage, pages)
	})
}

func (a *App) dictionaryItemRow(c *ui.Context, row map[string]any, canUpdate, canDelete bool) {
	id := adminInt64(row["dict_code"])
	styledTableRow(ui.Row(c).FillWidth().Height(48).Padding(0, 12).Gap(10).AlignItems(ui.Center), false).Children(func() {
		ui.Text(c, adminString(row["dict_sort"])).Width(56).SingleLine()
		ui.Text(c, adminString(row["dict_label"])).Grow(1).SingleLine()
		ui.Text(c, adminString(row["dict_value"])).Grow(1).SingleLine()
		status := dictionaryStatusLabel(row["status"])
		statusColor := portalMuted
		if status == "停用" {
			statusColor = portalDanger
		}
		ui.Text(c, status).Width(52).TextColor(statusColor)
		ui.Text(c, adminString(row["remark"])).Grow(1).SingleLine().TextColor(portalMuted)
		ui.Row(c).Width(124).Gap(6).Children(func() {
			if canUpdate && ui.Button(c.Key(fmt.Sprintf("dictionary-item-edit-%d", id)), "编辑").Disabled(a.adminLoading).Clicked() {
				a.openDictionaryForm("dictionary-items", row)
			}
			if canDelete && ui.Button(c.Key(fmt.Sprintf("dictionary-item-delete-%d", id)), "删除").Disabled(a.adminLoading).Clicked() {
				a.requestDelete("dictionary-items", id, adminString(row["dict_label"]))
			}
		})
	})
}

func dictionaryEmptyState(c *ui.Context, title, hint string) {
	ui.Column(c).Grow(1).FillWidth().Center().Gap(6).Children(func() {
		ui.Text(c, title).FontSize(16).Bold()
		ui.Text(c, hint).FontSize(12).TextColor(portalMuted)
	})
}

// dictionaryPageRows 分页并把页码夹回有效范围，左右两列各自调用、互不影响。
func dictionaryPageRows(rows []map[string]any, page *int, size int) ([]map[string]any, int) {
	pageRows, pages := paginateAdminRows(rows, *page, size)
	if *page >= pages {
		*page = pages - 1
	}
	if *page < 0 {
		*page = 0
	}
	return pageRows, pages
}

func (a *App) dictionaryPagination(c *ui.Context, key string, page *int, pages int) {
	if pages <= 1 {
		return
	}
	ui.Row(c).FillWidth().Justify(ui.Center).AlignItems(ui.Center).Gap(10).Children(func() {
		if ui.Button(c.Key(key+"-prev-page"), "上一页").Disabled(*page <= 0).Clicked() {
			*page--
		}
		ui.Text(c, fmt.Sprintf("%d / %d", *page+1, pages)).TextColor(portalMuted)
		if ui.Button(c.Key(key+"-next-page"), "下一页").Disabled(*page >= pages-1).Clicked() {
			*page++
		}
	})
}
