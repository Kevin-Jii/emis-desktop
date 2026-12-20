package app

import (
	"context"
	"time"

	"emis-desktop/internal/api"
)

// loadDictionariesAdmin 加载左侧字典列表，加载完成后保留原选中字典
// （不存在时自动选中第一条），并联动加载右侧字典数据。
func (a *App) loadDictionariesAdmin() {
	a.dictionaryLoadID++
	loadID := a.dictionaryLoadID
	a.dictionaryLoading, a.adminError = true, ""
	token := a.token
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		resources, err := a.api.AdminResources(ctx, token)
		var rows api.AdminRows
		if err == nil {
			rows, err = a.api.AdminRows(ctx, token, "dictionaries", a.currentProjectID())
		}
		a.post(func() {
			if loadID != a.dictionaryLoadID || a.activeMenu.Path != "/dictionaries" {
				return
			}
			a.dictionaryLoading = false
			if err != nil {
				a.adminError = err.Error()
				return
			}
			a.adminResources = make(map[string]api.AdminResource, len(resources))
			for _, item := range resources {
				a.adminResources[item.Key] = item
			}
			a.dictionaryRows, a.dictionaryTotal = rows.Rows, rows.Total
			a.ensureDictionarySelection()
			if a.dictionarySelectedType != "" {
				a.loadDictionaryItemsAdmin()
			} else {
				a.dictionaryItems, a.dictionaryItemsLoading = nil, false
			}
		})
	})
}

// loadDictionaryItemsAdmin 加载右侧选中字典的数据项。
// 后端按资源返回全部字典项，这里按选中字典类型过滤（与原维护页口径一致）。
func (a *App) loadDictionaryItemsAdmin() {
	a.dictionaryItemLoadID++
	loadID := a.dictionaryItemLoadID
	dictType := a.dictionarySelectedType
	if dictType == "" || !a.adminResources["dictionary-items"].Permissions.Read {
		a.dictionaryItems, a.dictionaryItemsLoading = nil, false
		return
	}
	a.dictionaryItemsLoading, a.adminError = true, ""
	token := a.token
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		rows, err := a.api.AdminRows(ctx, token, "dictionary-items", a.currentProjectID())
		a.post(func() {
			if loadID != a.dictionaryItemLoadID || a.activeMenu.Path != "/dictionaries" || dictType != a.dictionarySelectedType {
				return
			}
			a.dictionaryItemsLoading = false
			if err != nil {
				a.adminError = err.Error()
				return
			}
			a.dictionaryItems = filterDictionaryType(rows.Rows, dictType)
		})
	})
}

// ensureDictionarySelection 校准选中字典：优先按 ID、其次按类型匹配，
// 都不存在时选中第一条；列表为空时清空选中与右侧数据。
func (a *App) ensureDictionarySelection() {
	for _, row := range a.dictionaryRows {
		if a.dictionarySelectedID > 0 && adminInt64(row["dict_id"]) == a.dictionarySelectedID {
			a.applyDictionarySelection(row)
			return
		}
	}
	for _, row := range a.dictionaryRows {
		if a.dictionarySelectedType != "" && adminString(row["dict_type"]) == a.dictionarySelectedType {
			a.applyDictionarySelection(row)
			return
		}
	}
	if len(a.dictionaryRows) > 0 {
		a.applyDictionarySelection(a.dictionaryRows[0])
		return
	}
	a.dictionarySelectedID, a.dictionarySelectedName, a.dictionarySelectedType = 0, "", ""
	a.dictionaryItems = nil
}

func (a *App) applyDictionarySelection(row map[string]any) {
	a.dictionarySelectedID = adminInt64(row["dict_id"])
	a.dictionarySelectedName = adminString(row["dict_name"])
	a.dictionarySelectedType = adminString(row["dict_type"])
}

// selectDictionary 选中左侧字典并联动加载右侧数据；
// 重复点击已选中项不重复加载（加载失败时可点击重试）。
func (a *App) selectDictionary(row map[string]any) {
	id, dictType := adminInt64(row["dict_id"]), adminString(row["dict_type"])
	if id == a.dictionarySelectedID && dictType == a.dictionarySelectedType && !a.dictionaryItemsLoading && a.adminError == "" {
		return
	}
	a.applyDictionarySelection(row)
	a.dictionaryItemSearch, a.dictionaryItemPage = "", 0
	a.loadDictionaryItemsAdmin()
}

// openDictionaryItems 按类型选中字典（兼容原维护入口调用）。
func (a *App) openDictionaryItems(dictType string) {
	for _, row := range a.dictionaryRows {
		if adminString(row["dict_type"]) == dictType {
			a.selectDictionary(row)
			return
		}
	}
	a.dictionarySelectedID, a.dictionarySelectedName, a.dictionarySelectedType = 0, "", dictType
	a.dictionaryItemSearch, a.dictionaryItemPage = "", 0
	a.loadDictionaryItemsAdmin()
}

func (a *App) dictionaryBusy() bool {
	return a.adminLoading || a.dictionaryLoading || a.dictionaryItemsLoading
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
