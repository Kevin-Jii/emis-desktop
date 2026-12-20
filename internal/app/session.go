package app

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"emis-desktop/internal/api"
	"github.com/egoist/mygo/ui"
)

type rememberedCredentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
	APIURL   string `json:"apiUrl,omitempty"`
}

// loadRememberedCredentials 从系统安全存储读记住的账号密码，失败按未记住处理。
func (a *App) loadRememberedCredentials() rememberedCredentials {
	raw, err := a.secrets.Get(rememberedCredentialsKey)
	if err != nil || len(raw) == 0 {
		return rememberedCredentials{}
	}
	var saved rememberedCredentials
	if json.Unmarshal(raw, &saved) != nil {
		return rememberedCredentials{}
	}
	saved.Username = strings.TrimSpace(saved.Username)
	saved.APIURL = strings.TrimSpace(saved.APIURL)
	if saved.Username == "" || saved.Password == "" {
		return rememberedCredentials{}
	}
	return saved
}

// clearRememberedCredentials 清除记住的账号密码（取消勾选或登录时未勾选）。
func (a *App) clearRememberedCredentials() {
	a.rememberedPassword = ""
	_ = a.secrets.Delete(rememberedCredentialsKey)
	if a.prefs != nil {
		_ = a.prefs.SetRememberedUsername("")
	}
}

// RestoreSession 启动时从安全存储恢复会话，无令牌时进登录页。
func (a *App) RestoreSession() {
	a.pending = true
	savedCampusID := a.savedCampusID()
	a.async(func() {
		if saved := a.loadRememberedCredentials(); saved.Username != "" {
			// 记住账号密码时一并记住 API 地址；偏好里已有地址时以偏好为准
			// （每次登录成功都会更新偏好），偏好为空才用凭据里的地址。
			if saved.APIURL != "" && (a.prefs == nil || a.prefs.APIURL() == "") {
				if err := a.api.SetBaseURL(saved.APIURL); err == nil {
					a.post(func() { a.apiURL = a.api.BaseURL() })
				}
			}
			a.post(func() {
				a.username, a.password, a.rememberedPassword, a.remember = saved.Username, saved.Password, saved.Password, true
			})
		}
		raw, err := a.secrets.Get(accessTokenKey)
		if err != nil || len(raw) == 0 {
			a.post(func() { a.showLogin("") })
			return
		}
		token := string(raw)
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		user, err := a.api.Me(ctx, token)
		if err != nil {
			_ = a.secrets.Delete(accessTokenKey)
			a.post(func() { a.showLogin(sessionError(err)) })
			return
		}
		// 院区目录尽力拉取：旧后端 404 时降级为无院区界面，不阻塞恢复会话。
		campuses, campusesLoaded := a.fetchCampusDirectory(ctx, token)
		currentCampusID := resolveCurrentCampus(user, savedCampusID)
		projects, err := a.api.BoundProjects(ctx, token, currentCampusID)
		if err != nil {
			if errors.Is(err, api.ErrUnauthorized) {
				_ = a.secrets.Delete(accessTokenKey)
				a.post(func() { a.showLogin("登录已失效，请重新登录") })
				return
			}
			a.post(func() { a.showLogin(err.Error()) })
			return
		}
		menus, err := a.api.PortalMenus(ctx, token)
		if err != nil {
			if errors.Is(err, api.ErrUnauthorized) {
				_ = a.secrets.Delete(accessTokenKey)
				a.post(func() { a.showLogin("登录已失效，请重新登录") })
				return
			}
			a.post(func() { a.showLogin(err.Error()) })
			return
		}
		a.post(func() {
			a.applyCampusDirectory(campuses, campusesLoaded)
			a.currentCampusID = currentCampusID
			a.syncClientCampus()
			a.campusSelection = a.campusOptionLabel(currentCampusID)
			a.showWorkbench(token, user, projects, menus)
		})
	})
}

func (a *App) submitLogin() {
	if a.pending {
		return
	}
	if strings.TrimSpace(a.username) == "" || a.password == "" {
		a.errorMessage = "请输入工号和密码"
		return
	}
	if !a.verified {
		a.errorMessage = "请先完成滑动验证"
		return
	}
	apiURL, err := api.NormalizeBaseURL(a.apiURL)
	if err != nil {
		a.errorMessage = err.Error()
		a.messageError(err.Error())
		return
	}
	if err := a.api.SetBaseURL(apiURL); err != nil {
		a.errorMessage = err.Error()
		a.messageError(err.Error())
		return
	}
	a.apiURL = apiURL
	a.pending = true
	a.errorMessage = ""
	username, password, remember := a.username, a.password, a.remember
	savedCampusID := a.savedCampusID()
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		login, err := a.api.Login(ctx, username, password, "100")
		if err == nil {
			err = a.secrets.Set(accessTokenKey, []byte(login.AccessToken))
		}
		var projects []api.Project
		var menus []api.PortalMenuGroup
		var campuses []api.Campus
		var campusesLoaded bool
		currentCampusID := int64(0)
		if err == nil {
			// 院区目录尽力拉取：旧后端 404 时降级，不阻塞登录。
			campuses, campusesLoaded = a.fetchCampusDirectory(ctx, login.AccessToken)
			currentCampusID = resolveCurrentCampus(login.User, savedCampusID)
			projects, err = a.api.BoundProjects(ctx, login.AccessToken, currentCampusID)
		}
		if err == nil {
			menus, err = a.api.PortalMenus(ctx, login.AccessToken)
		}
		if err != nil {
			if login.AccessToken != "" {
				_ = a.secrets.Delete(accessTokenKey)
			}
			a.post(func() {
				a.pending = false
				if !remember {
					a.password = ""
				}
				a.resetSlider()
				a.errorMessage = loginError(err)
			})
			return
		}
		// 不管勾没勾记住账号密码，登录成功一次就把 API 地址持久化到本机，
		// 下次启动自动填充，不用再输入。
		if a.prefs != nil {
			_ = a.prefs.SetAPIURL(apiURL)
		}
		if remember {
			if encoded, err := json.Marshal(rememberedCredentials{Username: strings.TrimSpace(username), Password: password, APIURL: apiURL}); err == nil {
				_ = a.secrets.Set(rememberedCredentialsKey, encoded)
			}
			if a.prefs != nil {
				_ = a.prefs.SetRememberedUsername(strings.TrimSpace(username))
			}
			a.post(func() { a.rememberedPassword = password })
		} else {
			a.clearRememberedCredentials()
		}
		a.post(func() {
			a.applyCampusDirectory(campuses, campusesLoaded)
			a.currentCampusID = currentCampusID
			a.syncClientCampus()
			a.campusSelection = a.campusOptionLabel(currentCampusID)
			a.showWorkbench(login.AccessToken, login.User, projects, menus)
		})
	})
}

// startPlatformHealthWatch 周期探活 platform /healthz，驱动顶栏 Wi-Fi 在线指示：
// 探活成功绿色、失败红色。进入工作台时刚完成登录/恢复请求，先按在线显示，
// 随后立即探活一次并每 platformHealthEvery 复查。
func (a *App) startPlatformHealthWatch() {
	a.stopPlatformHealthWatch()
	a.platformOnline = true
	if a.watch == nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.platformHealthCancel = cancel
	every := a.platformHealthEvery
	if every <= 0 {
		every = time.Minute
	}
	a.watch(func() {
		for {
			probeCtx, probeCancel := context.WithTimeout(ctx, 5*time.Second)
			err := a.api.Health(probeCtx)
			probeCancel()
			if ctx.Err() != nil {
				return
			}
			online := err == nil
			a.post(func() {
				if ctx.Err() == nil {
					a.platformOnline = online
				}
			})
			timer := time.NewTimer(every)
			select {
			case <-ctx.Done():
				if !timer.Stop() {
					<-timer.C
				}
				return
			case <-timer.C:
			}
		}
	})
}

func (a *App) stopPlatformHealthWatch() {
	if a.platformHealthCancel != nil {
		a.platformHealthCancel()
		a.platformHealthCancel = nil
	}
}

func (a *App) startNotificationStream() {
	a.StopNotificationStream()
	if a.watch == nil || a.token == "" {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.notificationCancel = cancel
	token, retry := a.token, a.notificationRetry
	a.watch(func() {
		for {
			a.post(func() { a.notificationStatus = "正在连接实时通知" })
			err := a.api.SubscribeNotifications(ctx, token, func(summary api.NotificationSummary) {
				a.post(func() {
					a.notificationPage.UnreadTotal = summary.UnreadTotal
					a.notificationPage.CriticalUnread = summary.CriticalUnread
					a.notificationStatus = "实时通知已连接"
					if a.notificationOpen {
						a.refreshNotifications()
					}
				})
			})
			if ctx.Err() != nil {
				return
			}
			a.post(func() {
				a.notificationStatus = "实时连接重试中 · 已降级为定时同步"
				a.refreshNotifications()
			})
			timer := time.NewTimer(retry)
			select {
			case <-ctx.Done():
				if !timer.Stop() {
					<-timer.C
				}
				return
			case <-timer.C:
			}
			_ = err
		}
	})
}

// StopNotificationStream 停止通知长连接与平台探活，窗口关闭与退出登录时调用。
func (a *App) StopNotificationStream() {
	a.stopPlatformHealthWatch()
	if a.notificationCancel != nil {
		a.notificationCancel()
		a.notificationCancel = nil
	}
	a.notificationStatus = ""
}

func (a *App) toggleNotifications() {
	a.notificationOpen = !a.notificationOpen
	if a.notificationOpen {
		a.refreshNotifications()
	}
}

func (a *App) refreshNotifications() {
	if a.notificationLoading {
		return
	}
	a.notificationLoading, a.notificationError = true, ""
	token, unreadOnly, category := a.token, a.notificationUnread, notificationCategoryCode(a.notificationCategory)
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		page, err := a.api.Notifications(ctx, token, unreadOnly, category)
		a.post(func() {
			a.notificationLoading = false
			if err != nil {
				a.notificationError = "通知服务暂不可用"
				return
			}
			a.notificationPage, a.notificationError = page, ""
		})
	})
}

func (a *App) openNotification(notification api.Notification) {
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		var err error
		if !notification.Read {
			err = a.api.MarkNotificationRead(ctx, a.token, notification.ID)
		}
		a.post(func() {
			if err != nil {
				a.notificationError = "通知状态同步失败"
				return
			}
			if notification.TargetURL != "" {
				a.launchPlatformPath(notification.TargetURL, "通知目标地址无效", "无法打开通知目标：")
			}
			a.refreshNotifications()
		})
	})
}

func (a *App) markAllNotificationsRead() {
	if a.notificationLoading {
		return
	}
	a.notificationLoading = true
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		err := a.api.MarkAllNotificationsRead(ctx, a.token)
		a.post(func() {
			a.notificationLoading = false
			if err != nil {
				a.notificationError = "全部已读操作失败"
				return
			}
			a.refreshNotifications()
		})
	})
}

func (a *App) closePlatformMenu() {
	if a.applicationCenterOpen {
		a.closeApplicationCenter()
	}
	a.activeMenu = api.PortalMenu{}
	a.screen = screenWorkbench
}

func (a *App) openProfile() {
	a.accountMenuOpen, a.profileOpen, a.passwordOpen = false, true, false
	a.profileName, a.profilePhone, a.profileEmail = a.user.RealName, a.user.Phone, a.user.Email
	a.accountMessage = ""
}

func (a *App) openPassword() {
	a.accountMenuOpen, a.passwordOpen, a.profileOpen = false, true, false
	a.currentPassword, a.newPassword, a.confirmPassword, a.accountMessage = "", "", "", ""
}

func (a *App) submitProfile() {
	if a.pending {
		return
	}
	if strings.TrimSpace(a.profileName) == "" {
		a.accountMessage = "姓名不能为空"
		return
	}
	a.pending, a.accountMessage = true, ""
	name, phone, email, token := a.profileName, a.profilePhone, a.profileEmail, a.token
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		updated, err := a.api.UpdateProfile(ctx, token, name, phone, email)
		a.post(func() {
			a.pending = false
			if err != nil {
				a.accountMessage = err.Error()
				return
			}
			a.user.RealName, a.user.Phone, a.user.Email = updated.RealName, updated.Phone, updated.Email
			a.profileOpen, a.accountMessage = false, ""
			a.messageSuccess("个人信息已更新")
		})
	})
}

func (a *App) submitPassword() {
	if a.pending {
		return
	}
	if a.currentPassword == "" {
		a.accountMessage = "请输入原密码"
		return
	}
	if a.newPassword != a.confirmPassword {
		a.accountMessage = "两次输入的新密码不一致"
		return
	}
	if len([]rune(a.newPassword)) < 8 {
		a.accountMessage = "新密码至少需要8个字符"
		return
	}
	a.pending, a.accountMessage = true, ""
	current, next, token := a.currentPassword, a.newPassword, a.token
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := a.api.ChangePassword(ctx, token, current, next)
		a.post(func() {
			a.pending = false
			a.currentPassword, a.newPassword, a.confirmPassword = "", "", ""
			if err != nil {
				a.accountMessage = err.Error()
				return
			}
			a.passwordOpen, a.accountMessage = false, ""
			a.messageSuccess("密码已修改，其他登录会话已退出")
		})
	})
}

func (a *App) logout() {
	if a.pending {
		return
	}
	a.pending = true
	a.StopNotificationStream()
	token := a.token
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		_ = a.api.Logout(ctx, token)
		_ = a.secrets.Delete(accessTokenKey)
		a.post(func() { a.showLogin("") })
	})
}

func (a *App) showLogin(message string) {
	a.StopNotificationStream()
	a.screen, a.pending = screenLogin, false
	a.token, a.password = "", ""
	if a.remember && a.rememberedPassword != "" {
		a.password = a.rememberedPassword
	}
	a.user, a.projects, a.menuGroups, a.activeMenu = api.User{}, nil, nil, api.PortalMenu{}
	a.campuses, a.campusesLoaded, a.currentCampusID, a.campusSelection = nil, false, 0, ""
	a.syncClientCampus()
	a.campusMenuOpen = false
	a.accountMenuOpen, a.profileOpen, a.passwordOpen, a.notificationOpen = false, false, false, false
	a.currentPassword, a.newPassword, a.confirmPassword = "", "", ""
	a.errorMessage, a.accountMessage = message, ""
	a.resetSlider()
}

func (a *App) showWorkbench(token string, user api.User, projects []api.Project, menus []api.PortalMenuGroup) {
	a.screen, a.pending = screenWorkbench, false
	a.token, a.user, a.projects, a.menuGroups, a.activeMenu = token, user, projects, menus, api.PortalMenu{}
	a.projectPage, a.notificationUnread = 0, true
	a.notificationCategory = "全部类型"
	a.notificationPage, a.notificationError = api.NotificationPage{}, ""
	a.password, a.errorMessage, a.accountMessage = "", "", ""
	a.resetSlider()
	a.startNotificationStream()
	a.startPlatformHealthWatch()
}

func (a *App) resetSlider() { a.slider, a.verified = ui.Point{}, false }

func loginError(err error) string {
	switch {
	case errors.Is(err, api.ErrUnauthorized):
		return "工号或密码错误"
	case errors.Is(err, api.ErrForbidden):
		return "当前账号没有访问权限"
	case errors.Is(err, errors.ErrUnsupported):
		return "系统安全凭据存储不可用，无法安全保存登录状态"
	case err == nil:
		return ""
	default:
		return err.Error()
	}
}

func sessionError(err error) string {
	if errors.Is(err, api.ErrUnauthorized) {
		return "登录已失效，请重新登录"
	}
	return loginError(err)
}
