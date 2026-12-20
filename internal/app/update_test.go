package app

import (
	"os"
	"path/filepath"
	"testing"

	"emis-desktop/internal/api"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.1.0", "0.1.0", 0},
		{"0.2.0", "0.1.9", 1},
		{"0.1.9", "0.2.0", -1},
		{"1.0.0", "0.9.9", 1},
		{"v1.2.3", "1.2.3", 0},
		{"1.2", "1.2.0", 0},
		{"1.2.1", "1.2", 1},
		{"2.0.0-beta.1", "2.0.0", 0},
		{"1.10.0", "1.9.0", 1},
		{"", "0.0.1", -1},
		{" 0.3.0 ", "0.3.0", 0},
	}
	for _, tc := range cases {
		if got := compareVersions(tc.a, tc.b); got != tc.want {
			t.Errorf("compareVersions(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestShouldPrompt(t *testing.T) {
	base := api.DesktopVersionInfo{
		Enabled: true, LatestVersion: "0.2.0", UpdateAvailable: true,
	}
	cases := []struct {
		name      string
		mutate    func(*api.DesktopVersionInfo)
		current   string
		skipped   string
		dismissed string
		want      bool
	}{
		{name: "有新版提示", current: "0.1.0", want: true},
		{name: "已是最新不提示", current: "0.2.0", want: false},
		{name: "本地更新不提示", current: "0.3.0", want: false},
		{name: "未启用不提示", mutate: func(i *api.DesktopVersionInfo) { i.Enabled = false }, current: "0.1.0", want: false},
		{name: "服务端未开放更新不提示", mutate: func(i *api.DesktopVersionInfo) { i.UpdateAvailable = false }, current: "0.1.0", want: false},
		{name: "稍后提醒同版本不再弹", current: "0.1.0", dismissed: "0.2.0", want: false},
		{name: "稍后提醒后有更新版本仍弹", mutate: func(i *api.DesktopVersionInfo) { i.LatestVersion = "0.3.0" }, current: "0.1.0", dismissed: "0.2.0", want: true},
		{name: "跳过同版本不再弹", current: "0.1.0", skipped: "0.2.0", want: false},
		{name: "跳过后有更新版本仍弹", mutate: func(i *api.DesktopVersionInfo) { i.LatestVersion = "0.3.0" }, current: "0.1.0", skipped: "0.2.0", want: true},
		{name: "强制更新无视跳过与稍后", mutate: func(i *api.DesktopVersionInfo) { i.ForceUpdate = true }, current: "0.1.0", skipped: "0.2.0", dismissed: "0.2.0", want: true},
		{name: "强制更新无视服务端未开放", mutate: func(i *api.DesktopVersionInfo) { i.ForceUpdate = true; i.UpdateAvailable = false }, current: "0.1.0", want: true},
		{name: "强制更新但已是最新不弹", mutate: func(i *api.DesktopVersionInfo) { i.ForceUpdate = true }, current: "0.2.0", want: false},
		{name: "无最新版本不弹", mutate: func(i *api.DesktopVersionInfo) { i.LatestVersion = "" }, current: "0.1.0", want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			info := base
			if tc.mutate != nil {
				tc.mutate(&info)
			}
			if got := shouldPrompt(info, tc.current, tc.skipped, tc.dismissed); got != tc.want {
				t.Errorf("shouldPrompt(%+v, %q, skipped=%q, dismissed=%q) = %v, want %v",
					info, tc.current, tc.skipped, tc.dismissed, got, tc.want)
			}
		})
	}
}

func TestSkippedVersionPersistence(t *testing.T) {
	dir := t.TempDir()
	if got := loadSkippedVersion(dir); got != "" {
		t.Fatalf("loadSkippedVersion(empty) = %q, want empty", got)
	}
	saveSkippedVersion(dir, "0.2.0")
	if got := loadSkippedVersion(dir); got != "0.2.0" {
		t.Fatalf("loadSkippedVersion = %q, want 0.2.0", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "update-preferences.json")); err != nil {
		t.Fatalf("跳过版本未持久化: %v", err)
	}
	// 无数据目录时只记内存，不报错。
	saveSkippedVersion("", "0.2.0")
	if got := loadSkippedVersion(""); got != "" {
		t.Fatalf("loadSkippedVersion(no dir) = %q, want empty", got)
	}
}

func TestValidDownloadURL(t *testing.T) {
	for _, target := range []string{"https://example.com/app.dmg", "http://127.0.0.1:8921/app.dmg"} {
		if !validDownloadURL(target) {
			t.Errorf("validDownloadURL(%q) = false, want true", target)
		}
	}
	for _, target := range []string{"", "file:///etc/passwd", "javascript:alert(1)", "example.com/app.dmg"} {
		if validDownloadURL(target) {
			t.Errorf("validDownloadURL(%q) = true, want false", target)
		}
	}
}
