package app

import (
	"fmt"
	"testing"

	"emis-desktop/internal/api"
	"github.com/egoist/mygo/ui"
)

// TestDictionaryTwoColumnPagingAndSearch 左右两列搜索与分页各自独立，
// 左列翻页/搜索不影响右列数据，右列翻页不影响左列。
func TestDictionaryTwoColumnPagingAndSearch(t *testing.T) {
	permissions := api.AdminPermissions{Read: true, Create: true, Update: true, Delete: true}
	dictionaries := make([]map[string]any, 0, 12)
	for i := 1; i <= 12; i++ {
		dictionaries = append(dictionaries, map[string]any{
			"dict_id": float64(i), "dict_name": fmt.Sprintf("字典%02d", i),
			"dict_type": fmt.Sprintf("DICT_%02d", i), "status": "0", "remark": "",
		})
	}
	items := make([]map[string]any, 0, 13)
	for i := 1; i <= 12; i++ {
		items = append(items, map[string]any{
			"dict_code": float64(100 + i), "dict_sort": float64(i),
			"dict_label": fmt.Sprintf("数据%02d", i), "dict_value": fmt.Sprintf("V%02d", i),
			"dict_type": "DICT_01", "status": "0",
		})
	}
	items = append(items, map[string]any{
		"dict_code": float64(200), "dict_sort": float64(1), "dict_label": "第二字典数据",
		"dict_value": "X", "dict_type": "DICT_02", "status": "0",
	})
	service := &fakeAPI{
		adminResources: []api.AdminResource{
			{Key: "dictionaries", Label: "数据字典", Permissions: permissions},
			{Key: "dictionary-items", Label: "字典数据", Permissions: permissions},
		},
		adminRowsByResource: map[string]api.AdminRows{
			"dictionaries":     {Rows: dictionaries, Total: len(dictionaries)},
			"dictionary-items": {Rows: items, Total: len(items)},
		},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.showWorkbench("token", api.User{EmployeeNo: "A001"}, nil, nil)
	a.openPlatformMenu(api.PortalMenu{ID: 11, GroupName: "系统设置", Name: "数据字典", Path: "/dictionaries"})
	tt := ui.NewTester(a.View, 1440, 900)
	if !tt.HasText("字典01") || !tt.HasText("字典10") || tt.HasText("字典11") || !tt.HasText("数据01") || tt.HasText("数据11") {
		t.Fatalf("双列第一页错误: %q", tt.Texts())
	}
	// 左列翻到第二页，右列保持第一页数据。
	a.dictionaryPage = 1
	tt.Frame()
	if !tt.HasText("字典11") || !tt.HasText("字典12") || !tt.HasText("数据01") || a.dictionaryItemPage != 0 {
		t.Fatalf("左列翻页影响了右列: itemPage=%d texts=%q", a.dictionaryItemPage, tt.Texts())
	}
	// 右列翻到第二页，左列保持第二页。
	a.dictionaryItemPage = 1
	tt.Frame()
	if !tt.HasText("字典11") || !tt.HasText("数据11") || !tt.HasText("数据12") || tt.HasText("数据01") {
		t.Fatalf("右列翻页影响了左列: %q", tt.Texts())
	}
	// 左列搜索只过滤左列，选中字典与右列数据不变。
	a.dictionaryPage, a.dictionaryItemPage = 0, 0
	a.dictionarySearch = "字典02"
	tt.Frame()
	if hasExactText(tt, "字典01") || !tt.HasText("字典02") || !tt.HasText("数据01") || a.dictionarySelectedType != "DICT_01" {
		t.Fatalf("左列搜索影响了右列: selected=%q texts=%q", a.dictionarySelectedType, tt.Texts())
	}
	// 右列搜索只过滤右列。
	a.dictionarySearch, a.dictionaryItemSearch = "", "数据03"
	tt.Frame()
	if !hasExactText(tt, "字典01") || !tt.HasText("数据03") || tt.HasText("数据01") {
		t.Fatalf("右列搜索影响了左列: %q", tt.Texts())
	}
	// 选中第二条字典，右列联动为它的数据且搜索/分页重置。
	a.selectDictionary(dictionaries[1])
	tt.Frame()
	if a.dictionarySelectedType != "DICT_02" || a.dictionaryItemSearch != "" || a.dictionaryItemPage != 0 ||
		!tt.HasText("第二字典数据") || tt.HasText("数据03") {
		t.Fatalf("选中联动错误: selected=%q search=%q page=%d texts=%q",
			a.dictionarySelectedType, a.dictionaryItemSearch, a.dictionaryItemPage, tt.Texts())
	}
}

func hasExactText(tt *ui.Tester, want string) bool {
	for _, text := range tt.Texts() {
		if text == want {
			return true
		}
	}
	return false
}
