// Command emis-desktop 是 EMIS 主身份认证平台的原生桌面客户端入口。
// 本文件只做进程装配：读环境变量、注入依赖、建窗口、启动会话恢复；
// 业务状态与界面在 internal/app，系统适配器在 internal/desktop。
package main

import (
	"log"
	"os"
	"strings"
	"time"

	"emis-desktop/internal/api"
	"emis-desktop/internal/app"
	"emis-desktop/internal/desktop"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"
)

func main() {
	baseURL := strings.TrimSpace(os.Getenv("EMIS_PLATFORM_URL"))
	if baseURL == "" {
		baseURL = "http://127.0.0.1:8921"
	}
	client, err := api.NewClient(baseURL, nil)
	if err != nil {
		log.Fatal(err)
	}
	a := app.New(client, desktop.SecretStore{}, desktop.LoadPreferences())

	// MyGo 自动更新插件：签名构建（mygo.json 配置 updates，见 docs/updates.md）
	// 启动后后台检查、每 24 小时一次，Sparkle 式窗口安装/稍后/跳过；
	// 无 updates 配置的开发构建不后台检查，菜单手动检查会说明原因。
	// 平台版本接口的自有提示（internal/app/update.go）与之并行：
	// 前者负责签名自动安装，后者负责平台下发的版本与强制更新提示。
	mygo.Use(updater.New(updater.Options{Interval: 24 * time.Hour}))
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Label: "EMIS 主身份认证平台", Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleAbout},
			updater.MenuItem(),
			mygo.Separator(),
			{Role: mygo.RoleHide},
			{Role: mygo.RoleHideOthers},
			{Role: mygo.RoleUnhide},
			mygo.Separator(),
			{Role: mygo.RoleQuit},
		}},
		{Role: mygo.RoleEditMenu},
		{Role: mygo.RoleWindowMenu},
	}))

	mygo.App.WhenReady(func() {
		var window *mygo.Window
		window = mygo.NewWindow(mygo.WindowOptions{
			Title: "EMIS 主身份认证平台", Width: 1280, Height: 800,
			MinWidth: 720, MinHeight: 640, StateKey: "main",
			BackgroundColor: "#0c1b32", Content: ui.View(a.View),
		})
		a.SetUpdate(window.Update)
		a.SetWatch(func(fn func()) { go fn() })
		window.OnClosed(a.StopNotificationStream)
		window.OnClosed(app.StopUpdateCheck)
		dataDir, _ := mygo.App.Path(mygo.PathUserData)
		app.StartUpdateCheck(client, desktop.ShellOpener{}, window.Update, mygo.App.Quit, dataDir)
		a.RestoreSession()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
