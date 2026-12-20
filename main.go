// Command emis-desktop 是 EMIS 主身份认证平台的原生桌面客户端入口。
// 本文件只做进程装配：读环境变量、注入依赖、建窗口、启动会话恢复；
// 业务状态与界面在 internal/app，系统适配器在 internal/desktop。
package main

import (
	"log"
	"os"
	"strings"

	"emis-desktop/internal/api"
	"emis-desktop/internal/app"
	"emis-desktop/internal/desktop"

	"github.com/egoist/mygo"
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
		a.RestoreSession()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
