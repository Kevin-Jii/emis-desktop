package app

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"emis-desktop/internal/api"
	"github.com/egoist/mygo/ui"
)

// TestExportReadmeScreenshots 在 EXPORT_README_SCREENSHOTS=1 时导出 README 展示截图。
func TestExportReadmeScreenshots(t *testing.T) {
	if os.Getenv("EXPORT_README_SCREENSHOTS") != "1" {
		t.Skip()
	}
	fixed := func() time.Time { return time.Date(2026, 12, 21, 9, 30, 0, 0, time.Local) }
	dir := filepath.Join("..", "..", "docs", "images")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	login := New(&fakeAPI{}, &memorySecrets{}, &memoryPrefs{username: "admin"})
	login.showLogin("")
	login.username = "admin"
	login.remember = true
	writeShot(t, login, 1440, 900, filepath.Join(dir, "login.png"))

	projects := []api.Project{
		{ID: 1, Name: "急诊综合系统", BaseURL: "https://business.example", Enabled: true},
		{ID: 2, Name: "急救中心", BaseURL: "https://business.example", Enabled: true},
		{ID: 3, Name: "动态表单平台", BaseURL: "https://business.example", Enabled: true},
		{ID: 4, Name: "急诊中心本地", BaseURL: "https://business.example", Enabled: true},
		{ID: 5, Name: "医美管理中心", BaseURL: "https://business.example", Enabled: true},
		{ID: 6, Name: "项目说明文档中心", BaseURL: "https://business.example", Enabled: true},
	}
	menus := []api.PortalMenuGroup{
		{Key: "assets", Name: "项目资产", Items: []api.PortalMenu{
			{ID: 10, Name: "院区配置", Path: "/campuses"},
			{ID: 9, Name: "项目管理", Path: "/projects"},
			{ID: 8, Name: "菜单管理", Path: "/project-menus"},
		}},
		{Key: "access", Name: "权限治理", Items: []api.PortalMenu{
			{ID: 12, Name: "用户与工号", Path: "/users"},
			{ID: 13, Name: "角色权限", Path: "/roles"},
			{ID: 14, Name: "部门管理", Path: "/departments"},
		}},
		{Key: "settings", Name: "系统设置", Items: []api.PortalMenu{
			{ID: 11, Name: "数据字典", Path: "/dictionaries"},
			{ID: 15, Name: "知识库", Path: "/knowledge-base"},
			{ID: 16, Name: "手术字典", Path: "/surgery-dictionary"},
			{ID: 17, Name: "疾病字典", Path: "/disease-dictionary"},
			{ID: 18, Name: "药品管理", Path: "/medications"},
			{ID: 19, Name: "文件管理", Path: "/files"},
			{ID: 20, Name: "配置管理", Path: "/configs"},
			{ID: 21, Name: "系统日志", Path: "/logs"},
		}},
	}
	workbench := &App{
		screen: screenWorkbench, platformOnline: true, token: "token", opener: &fakeOpener{}, now: fixed,
		user:     api.User{RealName: "系统管理员", EmployeeNo: "admin"},
		projects: projects, menuGroups: menus, themeMode: themeDark,
	}
	writeShot(t, workbench, 1440, 900, filepath.Join(dir, "workbench.png"))

	light := &App{
		screen: screenWorkbench, platformOnline: true, token: "token", opener: &fakeOpener{}, now: fixed,
		user:     api.User{RealName: "系统管理员", EmployeeNo: "admin"},
		projects: projects, menuGroups: menus, themeMode: themeLight,
	}
	writeShot(t, light, 1440, 900, filepath.Join(dir, "workbench-light.png"))
}

func writeShot(t *testing.T, app *App, width, height int, path string) {
	t.Helper()
	tt := ui.NewTester(app.View, width, height)
	tt.Frame()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := png.Encode(file, tt.Image()); err != nil {
		t.Fatal(err)
	}
}
