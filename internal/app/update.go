package app

import (
	"context"
	"encoding/json"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"emis-desktop/internal/api"
	"emis-desktop/internal/overlay"

	"github.com/egoist/mygo/ui"
)

// DesktopVersion 是本客户端版本号，必须与 mygo.json 的 version 保持一致，
// 发版时两处一起改。版本检查把它作为 current 上报平台。
const DesktopVersion = "0.1.0"

const updateCheckInterval = 24 * time.Hour

// versionClient 是版本检查需要的最小平台契约，生产实现为 internal/api.Client。
type versionClient interface {
	DesktopVersion(ctx context.Context, platform, current string) (api.DesktopVersionInfo, error)
}

// updateChecker 持有版本检查的全部状态。状态独立于 App 结构体（包级单例），
// 界面状态只在 UI 线程改：后台检查结果经 updateFn（window.Update）回 UI 线程落状态。
type updateChecker struct {
	mu       sync.Mutex
	client   versionClient
	opener   ExternalOpener
	updateFn func(func())
	quitFn   func()
	dataDir  string
	stop     chan struct{}

	// 以下字段只在 UI 线程读写。
	info      *api.DesktopVersionInfo
	open      bool
	dismissed string // 本次运行点过「稍后提醒」的版本，不再弹
	skipped   string // 「跳过此版本」，持久化到 update-preferences.json
	notice    string // 弹窗内提示（下载打开失败等）
	noticeErr bool   // notice 是否为错误提示（红色），否则为普通提示
}

var updateState = &updateChecker{}

// StartUpdateCheck 启动版本检查：立即查一次，之后每 24 小时查一次。
// client 查平台版本接口，opener 用系统浏览器打开下载地址，
// updateFn 把状态变更调度回 UI 线程并刷新界面（window.Update），
// quitFn 供强制更新弹窗退出应用（mygo.App.Quit），
// dataDir 是用户数据目录，「跳过此版本」持久化在其中，为空则只记内存。
// 检查失败只记日志，不打扰用户。重复调用无副作用。
func StartUpdateCheck(client versionClient, opener ExternalOpener, updateFn func(func()), quitFn func(), dataDir string) {
	u := updateState
	u.mu.Lock()
	if u.stop != nil {
		u.mu.Unlock()
		return
	}
	u.client, u.opener, u.updateFn, u.quitFn, u.dataDir = client, opener, updateFn, quitFn, dataDir
	u.skipped = loadSkippedVersion(dataDir)
	u.stop = make(chan struct{})
	stop := u.stop
	u.mu.Unlock()
	go u.run(stop)
}

// StopUpdateCheck 停止定期版本检查，窗口关闭时调用。
func StopUpdateCheck() {
	u := updateState
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.stop != nil {
		close(u.stop)
		u.stop = nil
	}
}

func (u *updateChecker) run(stop <-chan struct{}) {
	u.check()
	ticker := time.NewTicker(updateCheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			u.check()
		}
	}
}

func (u *updateChecker) check() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	platform := runtime.GOOS + "-" + runtime.GOARCH
	info, err := u.client.DesktopVersion(ctx, platform, DesktopVersion)
	if err != nil {
		log.Printf("[update] 版本检查失败: %v", err)
		return
	}
	u.post(func() {
		u.info = &info
		if shouldPrompt(info, DesktopVersion, u.skipped, u.dismissed) {
			u.open = true
			u.notice = ""
		}
	})
}

// post 把状态变更调度回 UI 线程；未注入 updateFn 时直接执行（测试）。
func (u *updateChecker) post(fn func()) {
	if u.updateFn != nil {
		u.updateFn(fn)
		return
	}
	fn()
}

// shouldPrompt 判断是否弹出更新提示：平台未启用更新、已是最新版、
// 本次运行已稍后、已跳过此版本都不弹；强制更新无视稍后与跳过。
func shouldPrompt(info api.DesktopVersionInfo, current, skipped, dismissed string) bool {
	if !info.Enabled || strings.TrimSpace(info.LatestVersion) == "" {
		return false
	}
	if compareVersions(info.LatestVersion, current) <= 0 {
		return false
	}
	if info.ForceUpdate {
		return true
	}
	if !info.UpdateAvailable {
		return false
	}
	return info.LatestVersion != skipped && info.LatestVersion != dismissed
}

// compareVersions 比较点分版本号，返回 -1/0/1。容忍 v 前缀与
// -beta、+build 等后缀，缺失段按 0 处理（如 1.2 等于 1.2.0）。
func compareVersions(a, b string) int {
	left, right := parseVersion(a), parseVersion(b)
	for i := 0; i < max(len(left), len(right)); i++ {
		var x, y int
		if i < len(left) {
			x = left[i]
		}
		if i < len(right) {
			y = right[i]
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}

func parseVersion(version string) []int {
	version = strings.TrimSpace(version)
	version = strings.TrimPrefix(version, "v")
	version = strings.TrimPrefix(version, "V")
	if index := strings.IndexAny(version, "-+"); index >= 0 {
		version = version[:index]
	}
	parts := strings.Split(version, ".")
	segments := make([]int, 0, len(parts))
	for _, part := range parts {
		number, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || number < 0 {
			number = 0
		}
		segments = append(segments, number)
	}
	return segments
}

type updatePreferences struct {
	SkippedVersion string `json:"skippedVersion,omitempty"`
}

func skippedVersionPath(dataDir string) string {
	if strings.TrimSpace(dataDir) == "" {
		return ""
	}
	return filepath.Join(dataDir, "update-preferences.json")
}

func loadSkippedVersion(dataDir string) string {
	path := skippedVersionPath(dataDir)
	if path == "" {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var saved updatePreferences
	if json.Unmarshal(data, &saved) != nil {
		return ""
	}
	return strings.TrimSpace(saved.SkippedVersion)
}

func saveSkippedVersion(dataDir, version string) {
	path := skippedVersionPath(dataDir)
	if path == "" {
		return
	}
	data, err := json.Marshal(updatePreferences{SkippedVersion: version})
	if err == nil {
		err = os.MkdirAll(filepath.Dir(path), 0o700)
	}
	if err == nil {
		err = os.WriteFile(path, data, 0o600)
	}
	if err != nil {
		log.Printf("[update] 保存跳过版本失败: %v", err)
	}
}

// UpdateDialog 渲染更新提示弹窗，根视图每帧调用。普通更新可稍后或跳过；
// 强制更新（forceUpdate）不可关闭，只能立即下载或退出应用——
// 遮罩/Esc 关掉后下一帧会重新打开。
func UpdateDialog(c *ui.Context) {
	u := updateState
	if u.info == nil {
		return
	}
	info := *u.info
	if info.ForceUpdate {
		u.open = true
	}
	wasOpen := u.open
	overlay.DialogWith(c, &u.open, overlay.Options{Width: 520}, func() {
		u.updateDialogBody(c, info)
	})
	// 遮罩/Esc 关闭等同「稍后提醒」：本次运行不再弹同一版本。
	if wasOpen && !u.open && !info.ForceUpdate &&
		u.dismissed != info.LatestVersion && u.skipped != info.LatestVersion {
		u.dismissed = info.LatestVersion
	}
}

func (u *updateChecker) updateDialogBody(c *ui.Context, info api.DesktopVersionInfo) {
	title := "有新版本可用"
	if info.ForceUpdate {
		title = "必须更新到新版本"
	}
	ui.Column(c).Gap(12).Children(func() {
		ui.Text(c, title).FontSize(20).Bold()
		ui.Text(c, "当前版本 v"+DesktopVersion+"，最新版本 v"+info.LatestVersion+"。").
			FontSize(13).TextColor(portalMuted)
		if info.ForceUpdate {
			reason := "当前版本已不再受支持，更新后才能继续使用。"
			if strings.TrimSpace(info.MinSupportedVersion) != "" {
				reason = "最低支持版本为 v" + info.MinSupportedVersion + "，更新后才能继续使用。"
			}
			ui.Text(c, reason).FontSize(13).TextColor(loginDanger)
		}
		if notes := strings.TrimSpace(info.ReleaseNotes); notes != "" {
			ui.Text(c, "更新说明").FontSize(12).Bold()
			ui.Text(c, notes).FontSize(13).TextColor(portalMuted)
		}
		if published := strings.TrimSpace(info.PublishedAt); published != "" {
			ui.Text(c, "发布时间："+published).FontSize(11).TextColor(portalMuted)
		}
		if u.notice != "" {
			color := portalCyan
			if u.noticeErr {
				color = loginDanger
			}
			ui.Text(c, u.notice).FontSize(12).TextColor(color)
		}
		ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
			if info.ForceUpdate {
				if ui.Button(c, "退出应用").Clicked() && u.quitFn != nil {
					u.quitFn()
				}
			} else {
				if ui.Button(c, "跳过此版本").Clicked() {
					u.skipped = info.LatestVersion
					saveSkippedVersion(u.dataDir, u.skipped)
					u.open = false
				}
				if ui.Button(c, "稍后提醒").Clicked() {
					u.dismissed = info.LatestVersion
					u.open = false
				}
			}
			download := ui.PrimaryButton(c, "立即下载").Disabled(!validDownloadURL(info.DownloadURL))
			if download.Clicked() {
				u.openDownload(info)
			}
		})
		if !validDownloadURL(info.DownloadURL) {
			ui.Text(c, "平台暂未提供下载地址，请联系管理员。").FontSize(12).TextColor(loginDanger)
		}
	})
}

func (u *updateChecker) openDownload(info api.DesktopVersionInfo) {
	if u.opener == nil {
		u.notice, u.noticeErr = "无法打开下载地址：未注入浏览器打开器。", true
		return
	}
	if err := u.opener.OpenExternal(info.DownloadURL); err != nil {
		u.notice, u.noticeErr = "无法打开下载地址："+err.Error(), true
		return
	}
	if info.ForceUpdate {
		// 强制更新保持弹窗：下载安装完成后需重启应用。
		u.notice, u.noticeErr = "已打开下载页，安装完成后请重新启动应用。", false
		return
	}
	u.dismissed = info.LatestVersion
	u.open = false
}

func validDownloadURL(target string) bool {
	parsed, err := url.Parse(strings.TrimSpace(target))
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}
