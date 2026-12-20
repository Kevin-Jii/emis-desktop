package app

import (
	"testing"
	"time"
)

func TestDarkAmountFollowsTheme(t *testing.T) {
	now := time.Now()
	a := &App{themeMode: themeDark, now: func() time.Time { return now }}
	if got := a.darkAmount(); got != 1 {
		t.Fatalf("dark theme darkAmount = %v, want 1", got)
	}
	a.themeMode = themeLight
	if got := a.darkAmount(); got != 0 {
		t.Fatalf("light theme darkAmount = %v, want 0", got)
	}
	// 切换过渡中途：背景深色程度在两端之间。
	a.themeFrom = themeDark
	a.themeAnimAt = now.Add(-themeTransition / 2)
	if got := a.darkAmount(); got <= 0 || got >= 1 {
		t.Fatalf("mid-transition darkAmount = %v, want between 0 and 1", got)
	}
	// 过渡结束回到目标主题。
	a.themeAnimAt = now.Add(-themeTransition)
	if got := a.darkAmount(); got != 0 {
		t.Fatalf("finished transition darkAmount = %v, want 0", got)
	}
}
