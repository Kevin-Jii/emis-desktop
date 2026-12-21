package app

import (
	"testing"

	"emis-desktop/internal/api"
)

func TestProjectMenuLayoutLabelCode(t *testing.T) {
	cases := []struct{ code, label string }{
		{api.MenuLayoutStandard, "标准页面"},
		{api.MenuLayoutFullscreen, "全屏页面"},
		{api.MenuLayoutBigscreen, "数据大屏"},
		// 后端未返回 layout（空串）或未知值时按标准页面展示与提交。
		{"", "标准页面"},
		{"unknown", "标准页面"},
	}
	for _, tc := range cases {
		if got := projectMenuLayoutLabel(tc.code); got != tc.label {
			t.Fatalf("projectMenuLayoutLabel(%q) = %q, want %q", tc.code, got, tc.label)
		}
	}
	if got := projectMenuLayoutCode("全屏页面"); got != api.MenuLayoutFullscreen {
		t.Fatalf("全屏页面编码错误: %q", got)
	}
	if got := projectMenuLayoutCode("数据大屏"); got != api.MenuLayoutBigscreen {
		t.Fatalf("数据大屏编码错误: %q", got)
	}
	if got := projectMenuLayoutCode(""); got != api.MenuLayoutStandard {
		t.Fatalf("空标签应回落 standard: %q", got)
	}
}

func TestOpenProjectMenuFormLayout(t *testing.T) {
	a := &App{}
	a.openProjectMenuForm(nil)
	if a.menuLayout != "标准页面" {
		t.Fatalf("新增菜单默认布局错误: %q", a.menuLayout)
	}
	a.openProjectMenuForm(&api.ProjectMenu{ID: 1, Name: "大屏", MenuType: "C", Layout: api.MenuLayoutBigscreen})
	if a.menuLayout != "数据大屏" {
		t.Fatalf("编辑菜单布局回填错误: %q", a.menuLayout)
	}
	// 存量菜单后端未返回 layout 时回填标准页面。
	a.openProjectMenuForm(&api.ProjectMenu{ID: 2, Name: "患者列表", MenuType: "C"})
	if a.menuLayout != "标准页面" {
		t.Fatalf("无 layout 菜单应回填标准页面: %q", a.menuLayout)
	}
}
