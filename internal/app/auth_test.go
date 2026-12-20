package app

import (
	"errors"
	"strings"
	"testing"
	"time"

	"emis-desktop/internal/api"
	"github.com/egoist/mygo/ui"
)

func TestLoginViewValidationAndPasswordVisibility(t *testing.T) {
	a := New(&fakeAPI{}, &memorySecrets{}, &memoryPrefs{username: "admin"})
	a.async = func(fn func()) { fn() }
	a.showLogin("")
	tt := ui.NewTester(a.View, 1280, 800)
	if !tt.HasText("登录认证平台") || !tt.HasText("一处身份，") || !tt.HasText("记住账号密码") {
		t.Fatalf("登录关键文本缺失: %q", tt.Texts())
	}
	if err := tt.Click("登录平台"); err != nil {
		t.Fatal(err)
	}
	if a.errorMessage != "请输入工号和密码" {
		t.Fatalf("校验错误: %q", a.errorMessage)
	}
	if err := tt.Click("密码"); err != nil {
		t.Fatal(err)
	}
	tt.Type("secret")
	if err := tt.Click("显示密码"); err != nil {
		t.Fatal(err)
	}
	if !a.showPassword {
		t.Fatal("密码显隐未切换")
	}
}

func TestGlobalLoadingOverlayShowsOnLoginAndRestore(t *testing.T) {
	a := New(&fakeAPI{}, &memorySecrets{}, &memoryPrefs{})
	a.pending = true
	tt := ui.NewTester(a.View, 1280, 800)
	if !tt.HasText("正在恢复安全登录状态…") {
		t.Fatalf("恢复登录时应显示加载提示: %q", tt.Texts())
	}

	a.showLogin("")
	a.pending = true
	tt = ui.NewTester(a.View, 1280, 800)
	if !tt.HasText("正在登录…") || !tt.HasText("登录认证平台") {
		t.Fatalf("登录等待时应显示全局加载遮罩: %q", tt.Texts())
	}
	if err := tt.Click("登录平台"); err == nil {
		t.Fatal("登录加载遮罩应挡住底层登录按钮")
	}
	a.pending = false
	tt.Frame()
	if tt.HasText("正在登录…") {
		t.Fatalf("结束后应关闭全局加载遮罩: %q", tt.Texts())
	}
}

func TestLoginSuccessPersistsTokenAndShowsWorkbench(t *testing.T) {
	service := &fakeAPI{
		login:    api.LoginData{AccessToken: "token", User: api.User{ID: 1, RealName: "管理员", EmployeeNo: "A001"}},
		projects: []api.Project{{ID: 2, Name: "急诊系统", Enabled: true}},
	}
	secrets, prefs := &memorySecrets{}, &memoryPrefs{}
	a := New(service, secrets, prefs)
	a.async = func(fn func()) { fn() }
	a.showLogin("")
	a.username, a.password, a.remember, a.verified = "A001", "secret", true, true
	a.submitLogin()
	eventually(t, func() bool { return a.screen == screenWorkbench })
	if string(secrets.value) != "token" || prefs.username != "A001" || a.password != "" {
		t.Fatalf("登录持久化状态错误: token=%q prefs=%q password=%q", secrets.value, prefs.username, a.password)
	}
	tt := ui.NewTester(a.View, 1280, 800)
	if !tt.HasText("急诊系统") || !tt.HasText("认证服务在线") || !tt.HasText("管理员") {
		t.Fatalf("工作台关键文本缺失: %q", tt.Texts())
	}
}

func TestNotificationStreamStartsUpdatesAndStops(t *testing.T) {
	service := &fakeAPI{summaries: []api.NotificationSummary{{UnreadTotal: 4, CriticalUnread: 1}}}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	updates := make(chan func(), 8)
	a.update = func(fn func()) { updates <- fn }
	a.watch = func(fn func()) { go fn() }
	a.showWorkbench("token", api.User{RealName: "管理员"}, nil, nil)
	deadline := time.After(time.Second)
	for a.notificationPage.UnreadTotal != 4 {
		select {
		case fn := <-updates:
			fn()
		case <-deadline:
			t.Fatal("实时摘要更新超时")
		}
	}
	if a.notificationStatus != "实时通知已连接" || service.subscribeCalls.Load() != 1 {
		t.Fatalf("实时状态错误: %q calls=%d", a.notificationStatus, service.subscribeCalls.Load())
	}
	a.showLogin("")
	if a.notificationCancel != nil || a.notificationStatus != "" {
		t.Fatalf("通知订阅未停止: cancel=%v status=%q", a.notificationCancel != nil, a.notificationStatus)
	}
}

func TestPlatformHealthWatchTogglesOnlineIndicator(t *testing.T) {
	service := &fakeAPI{}
	service.healthOffline.Store(true)
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	updates := make(chan func(), 64)
	a.update = func(fn func()) { updates <- fn }
	a.watch = func(fn func()) { go fn() }
	a.platformHealthEvery = 10 * time.Millisecond
	a.showWorkbench("token", api.User{RealName: "管理员"}, nil, nil)
	drain := func(want bool) {
		deadline := time.After(2 * time.Second)
		for a.platformOnline != want {
			select {
			case fn := <-updates:
				fn()
			case <-deadline:
				t.Fatalf("在线指示未切换到 %v（calls=%d）", want, service.healthCalls.Load())
			}
		}
	}
	drain(false)
	tt := ui.NewTester(a.View, 1280, 800)
	if !tt.HasText("认证服务离线") {
		t.Fatalf("离线文案缺失: %q", tt.Texts())
	}
	service.healthOffline.Store(false)
	drain(true)
	tt.Frame()
	if !tt.HasText("认证服务在线") {
		t.Fatalf("在线文案缺失: %q", tt.Texts())
	}
	a.showLogin("")
	if a.platformHealthCancel != nil {
		t.Fatal("退出登录后平台探活未停止")
	}
}

func TestNotificationCenterLoadsAndMarksRead(t *testing.T) {
	service := &fakeAPI{notifications: api.NotificationPage{Rows: []api.Notification{{ID: 8, Category: "BED", Title: "新床位可用", Content: "急诊留观区", OccurredAt: "2026-11-13 18:40"}}, UnreadTotal: 1}}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.showWorkbench("token", api.User{RealName: "管理员", EmployeeNo: "A001"}, nil, nil)
	tt := ui.NewTester(a.View, 1024, 768)
	if err := tt.Click("消息中心"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.notificationOpen || !tt.HasText("新床位可用") || !tt.HasText("全部标为已读") {
		t.Fatalf("通知中心内容缺失: %q", tt.Texts())
	}
	if err := tt.Click("床位提醒：新床位可用"); err != nil {
		t.Fatal(err)
	}
	if service.readCalls != 1 {
		t.Fatalf("单条已读调用次数: %d", service.readCalls)
	}
	if err := tt.Click("全部标为已读"); err != nil {
		t.Fatal(err)
	}
	if service.readAllCalls != 1 {
		t.Fatalf("全部已读调用次数: %d", service.readAllCalls)
	}
}

func TestPlatformMenuNavigatesNativelyWithoutBrowser(t *testing.T) {
	opener := &fakeOpener{}
	menu := api.PortalMenu{ID: 9, GroupKey: "assets", GroupName: "项目资产", Name: "项目管理", Path: "/projects"}
	a := New(&fakeAPI{}, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.opener = opener
	a.showWorkbench("token", api.User{RealName: "管理员", EmployeeNo: "A001"}, nil, []api.PortalMenuGroup{{Key: "assets", Name: "项目资产", Items: []api.PortalMenu{menu}}})
	tt := ui.NewTester(a.View, 1024, 768)
	if err := tt.Click("项目管理"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.screen != screenPlatformAdmin || a.activeMenu.Path != "/projects" {
		t.Fatalf("未进入原生页面: screen=%d menu=%#v", a.screen, a.activeMenu)
	}
	if opener.target != "" {
		t.Fatalf("平台菜单不得打开浏览器: %q", opener.target)
	}
	if !tt.HasText("原生平台管理") || !tt.HasText("返回工作台") {
		t.Fatalf("原生管理壳缺失: %q", tt.Texts())
	}
	if err := tt.Click("返回工作台"); err != nil {
		t.Fatal(err)
	}
	if a.screen != screenWorkbench {
		t.Fatalf("未返回工作台: %d", a.screen)
	}
}

func TestAccountMenuOpensProfileAndPasswordDialogs(t *testing.T) {
	a := New(&fakeAPI{}, &memorySecrets{}, &memoryPrefs{})
	a.showWorkbench("token", api.User{RealName: "管理员", EmployeeNo: "A001"}, nil, nil)
	tt := ui.NewTester(a.View, 1024, 768)
	if err := tt.Click("账户菜单"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("修改个人信息") || !tt.HasText("修改密码") || !tt.HasText("退出登录") {
		t.Fatalf("账户菜单内容缺失: %q", tt.Texts())
	}
	if err := tt.Click("修改个人信息"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.profileOpen || !tt.HasText("保存信息") || !tt.HasText("手机号") || !tt.HasText("邮箱") {
		t.Fatalf("个人资料弹窗缺失: %q", tt.Texts())
	}
	a.profileOpen = false
	a.openPassword()
	tt.Frame()
	if !tt.HasText("原密码") || !tt.HasText("确认新密码") || !tt.HasText("确认修改") {
		t.Fatalf("密码弹窗内容缺失: %q", tt.Texts())
	}
}

func TestAccountProfileAndPasswordFlows(t *testing.T) {
	service := &fakeAPI{}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.showWorkbench("token", api.User{RealName: "原姓名", EmployeeNo: "A001"}, nil, nil)

	a.openProfile()
	if !a.profileOpen || a.profileName != "原姓名" {
		t.Fatalf("资料弹窗初始化错误: %#v", a)
	}
	a.profileName, a.profilePhone, a.profileEmail = "新姓名", "13800138000", "new@example.com"
	a.submitProfile()
	if a.profileOpen || a.user.RealName != "新姓名" || service.profileCalls != 1 {
		t.Fatalf("资料更新错误: user=%#v calls=%d", a.user, service.profileCalls)
	}

	a.openPassword()
	a.currentPassword, a.newPassword, a.confirmPassword = "old-password", "new-password", "different"
	a.submitPassword()
	if a.accountMessage != "两次输入的新密码不一致" || service.passwordCalls != 0 {
		t.Fatalf("密码确认校验错误: %q", a.accountMessage)
	}
	a.confirmPassword = "new-password"
	a.submitPassword()
	items := a.messages.Items(a.clock())
	if a.passwordOpen || service.passwordCalls != 1 || a.currentPassword != "" || len(items) != 2 || items[1].Text != "密码已修改，其他登录会话已退出" {
		t.Fatalf("密码更新错误: calls=%d messages=%#v", service.passwordCalls, items)
	}
}

func TestRestoreSessionAndLogout(t *testing.T) {
	service := &fakeAPI{
		me:       api.User{ID: 1, RealName: "管理员", EmployeeNo: "A001"},
		projects: []api.Project{{ID: 2, Name: "急诊系统"}},
	}
	secrets := &memorySecrets{value: []byte("saved-token")}
	a := New(service, secrets, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.RestoreSession()
	if a.screen != screenWorkbench || a.token != "saved-token" || len(a.projects) != 1 {
		t.Fatalf("会话恢复错误: screen=%d token=%q projects=%d", a.screen, a.token, len(a.projects))
	}
	a.logout()
	if a.screen != screenLogin || len(secrets.value) != 0 || service.logoutCalls != 1 {
		t.Fatalf("退出错误: screen=%d token=%q calls=%d", a.screen, secrets.value, service.logoutCalls)
	}
}

func TestRestoreInvalidSessionClearsToken(t *testing.T) {
	service := &fakeAPI{meErr: api.ErrUnauthorized}
	secrets := &memorySecrets{value: []byte("expired")}
	a := New(service, secrets, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.RestoreSession()
	eventually(t, func() bool { return a.screen == screenLogin })
	if len(secrets.value) != 0 || a.errorMessage != "登录已失效，请重新登录" {
		t.Fatalf("失效会话处理错误: token=%q error=%q", secrets.value, a.errorMessage)
	}
}

func TestLoginRejectsUnavailableCredentialStore(t *testing.T) {
	a := New(&fakeAPI{login: api.LoginData{AccessToken: "token"}}, &memorySecrets{err: errors.ErrUnsupported}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.showLogin("")
	a.username, a.password, a.verified = "A001", "secret", true
	a.submitLogin()
	eventually(t, func() bool { return !a.pending })
	if a.errorMessage != "系统安全凭据存储不可用，无法安全保存登录状态" {
		t.Fatalf("安全存储错误不正确: %q", a.errorMessage)
	}
}

func TestRememberCredentialsSavedFilledAndCleared(t *testing.T) {
	service := &fakeAPI{
		login:    api.LoginData{AccessToken: "token", User: api.User{ID: 1, EmployeeNo: "A001"}},
		projects: []api.Project{{ID: 2, Name: "急诊系统", Enabled: true}},
	}
	secrets, prefs := &memorySecrets{}, &memoryPrefs{}
	a := New(service, secrets, prefs)
	a.async = func(fn func()) { fn() }
	a.showLogin("")
	a.username, a.password, a.remember, a.verified = "A001", "secret", true, true
	a.apiURL = "https://example.com:18921/"
	a.submitLogin()
	eventually(t, func() bool { return a.screen == screenWorkbench })
	saved, err := secrets.Get(rememberedCredentialsKey)
	if err != nil || !strings.Contains(string(saved), `"username":"A001"`) || !strings.Contains(string(saved), `"password":"secret"`) || !strings.Contains(string(saved), `"apiUrl":"https://example.com:18921"`) {
		t.Fatalf("记住账号密码未存安全存储: %s %v", saved, err)
	}
	// 下次启动：无令牌时自动填充账号密码并勾选。
	_ = secrets.Delete(accessTokenKey)
	b := New(service, secrets, prefs)
	b.async = func(fn func()) { fn() }
	b.RestoreSession()
	eventually(t, func() bool { return b.screen == screenLogin })
	if b.username != "A001" || b.password != "secret" || !b.remember || b.apiURL != "https://example.com:18921" {
		t.Fatalf("记住账号密码未自动填充: user=%q remember=%v filled=%v", b.username, b.remember, b.password != "")
	}
	// 不勾选登录成功后清除。
	b.verified = true
	b.remember = false
	b.submitLogin()
	eventually(t, func() bool { return b.screen == screenWorkbench })
	if raw, _ := secrets.Get(rememberedCredentialsKey); len(raw) != 0 || prefs.username != "" {
		t.Fatalf("取消记住后未清除: raw=%s prefs=%q", raw, prefs.username)
	}
}

func TestLoginAPIURLPersistedRegardlessRemember(t *testing.T) {
	service := &fakeAPI{login: api.LoginData{AccessToken: "token", User: api.User{ID: 1, EmployeeNo: "A001"}}}
	secrets, prefs := &memorySecrets{}, &memoryPrefs{}
	a := New(service, secrets, prefs)
	a.async = func(fn func()) { fn() }
	a.showLogin("")
	if a.apiURL != "http://127.0.0.1:8921" {
		t.Fatalf("默认 API 地址错误: %q", a.apiURL)
	}
	// 不勾记住：登录成功仍持久化 API 地址，账号密码不保存。
	a.username, a.password, a.remember, a.verified = "A001", "secret", false, true
	a.apiURL = "example.com:18921/"
	a.submitLogin()
	eventually(t, func() bool { return a.screen == screenWorkbench })
	if prefs.apiURL != "http://example.com:18921" || service.baseURL != "http://example.com:18921" {
		t.Fatalf("API 地址未持久化/未切换: prefs=%q service=%q", prefs.apiURL, service.baseURL)
	}
	if raw, _ := secrets.Get(rememberedCredentialsKey); len(raw) != 0 {
		t.Fatalf("未勾记住不应保存账号密码: %s", raw)
	}
	// 下次启动自动填充，不用再输入。
	b := New(service, secrets, prefs)
	if b.apiURL != "http://example.com:18921" {
		t.Fatalf("启动未自动填充 API 地址: %q", b.apiURL)
	}
}

func TestLoginAPIURLInvalidShowsMessage(t *testing.T) {
	a := New(&fakeAPI{}, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.showLogin("")
	a.username, a.password, a.verified = "A001", "secret", true
	a.apiURL = "ftp://example.com"
	a.submitLogin()
	if a.pending || !strings.Contains(a.errorMessage, "API 请求地址") {
		t.Fatalf("无效 API 地址未拦截: pending=%v err=%q", a.pending, a.errorMessage)
	}
	items := a.messages.Items(a.clock())
	if len(items) != 1 || !strings.Contains(items[0].Text, "API 请求地址") {
		t.Fatalf("无效 API 地址未弹 Message: %#v", items)
	}
}

func TestSliderVerifiedStaysRightWithPassedLabel(t *testing.T) {
	a := New(&fakeAPI{}, &memorySecrets{}, &memoryPrefs{})
	a.showLogin("")
	a.verified = true
	tt := ui.NewTester(a.View, 1280, 800)
	if !tt.HasText("验证已通过") {
		t.Fatalf("滑块已通过文字缺失: %q", tt.Texts())
	}
	tt.Frame()
	if a.slider.X <= 0 {
		t.Fatalf("验证通过后滑块应停留在最右边: x=%v", a.slider.X)
	}
}
