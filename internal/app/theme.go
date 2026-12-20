package app

import (
	"strings"
	"time"

	"emis-desktop/internal/icons"
	"emis-desktop/internal/loading"
	"emis-desktop/internal/message"
	"emis-desktop/internal/overlay"

	"github.com/egoist/mygo/ui"
)

const themeTransition = 220 * time.Millisecond

const (
	themeDark  = "dark"
	themeLight = "light"
)

var (
	portalLine          = ui.Hex("#355273")
	portalSidebar       = ui.Hex("#10223b")
	portalHeader        = ui.Hex("#0c1b32")
	portalSelected      = ui.Hex("#16324f")
	portalHover         = ui.Hex("#142a45")
	portalSelectedHover = ui.Hex("#1c3d5e")
	portalDanger        = ui.Hex("#f87171")
	portalHexInner      = ui.Hex("#152844f5")
	portalActiveBG      = ui.Hex("#16324f")
	portalActiveInk     = ui.Hex("#55d7f0")
	emisDarkTheme       = newEmisDarkTheme()
	emisLightTheme      = newEmisLightTheme()
	emisLoginTheme      = newEmisLoginTheme()
)

func normalizeTheme(mode string) string {
	if strings.TrimSpace(strings.ToLower(mode)) == themeLight {
		return themeLight
	}
	return themeDark
}

func (a *App) currentTheme() string {
	if a == nil {
		return themeDark
	}
	return normalizeTheme(a.themeMode)
}

func (a *App) setThemeMode(mode string) {
	mode = normalizeTheme(mode)
	if mode == a.currentTheme() {
		return
	}
	a.themeFrom = a.currentTheme()
	a.themeMode = mode
	a.themeAnimAt = a.clock()
	applyPalette(mode)
	if a.prefs != nil {
		_ = a.prefs.SetThemeMode(mode)
	}
}

func (a *App) applyAppearance(c *ui.Context) {
	mode := a.currentTheme()
	progress := a.themeProgress()
	if progress < 1 && a.themeFrom != "" && a.themeFrom != mode {
		applyPaletteBlend(a.themeFrom, mode, progress)
		if c != nil {
			c.Invalidate()
		}
	} else {
		a.themeFrom = ""
		applyPalette(mode)
	}
	if c == nil {
		return
	}
	if a.screen == screenLogin {
		// 登录页固定浅色分栏。系统深色外观不能套到输入框和复选框上，
		// 否则白底表单会出现深色控件。
		c.SetTheme(emisLoginTheme)
		return
	}
	if mode == themeLight {
		c.SetTheme(emisLightTheme)
		return
	}
	c.SetTheme(emisDarkTheme)
}

func (a *App) themeProgress() float32 {
	if a == nil || a.themeFrom == "" || a.themeFrom == a.currentTheme() || a.themeAnimAt.IsZero() {
		return 1
	}
	elapsed := a.clock().Sub(a.themeAnimAt)
	if elapsed <= 0 {
		return 0
	}
	if elapsed >= themeTransition {
		return 1
	}
	t := float32(elapsed) / float32(themeTransition)
	return t * t * (3 - 2*t)
}

type portalPalette struct {
	bg, ink, muted, cyan, line, sidebar, header ui.Color
	selected, hover, selectedHover, danger      ui.Color
	hexInner, activeBG, activeInk               ui.Color
	dark                                        bool
}

func paletteFor(mode string) portalPalette {
	if mode == themeLight {
		return portalPalette{
			bg: ui.Hex("#f5f7fb"), ink: ui.Hex("#1f2937"), muted: ui.Hex("#6b7280"), cyan: ui.Hex("#3068e8"),
			line: ui.Hex("#e2e8f0"), sidebar: ui.Hex("#ffffff"), header: ui.Hex("#ffffff"),
			selected: ui.Hex("#e8eefc"), hover: ui.Hex("#e7eef9"), selectedHover: ui.Hex("#d7e3f8"),
			danger: ui.Hex("#dc2626"), hexInner: ui.Hex("#fffffff0"), activeBG: ui.Hex("#f0f4fd"), activeInk: ui.Hex("#3068e8"),
		}
	}
	return portalPalette{
		bg: ui.Hex("#0c1b32"), ink: ui.Hex("#e8f5ff"), muted: ui.Hex("#a1b7d0"), cyan: ui.Hex("#55d7f0"),
		line: ui.Hex("#355273"), sidebar: ui.Hex("#10223b"), header: ui.Hex("#0c1b32"),
		selected: ui.Hex("#16324f"), hover: ui.Hex("#142a45"), selectedHover: ui.Hex("#1c3d5e"),
		danger: ui.Hex("#f87171"), hexInner: ui.Hex("#152844f5"), activeBG: ui.Hex("#16324f"), activeInk: ui.Hex("#55d7f0"),
		dark: true,
	}
}

func applyPalette(mode string) {
	applyResolvedPalette(paletteFor(mode))
}

func applyPaletteBlend(from, to string, t float32) {
	start, end := paletteFor(from), paletteFor(to)
	applyResolvedPalette(portalPalette{
		bg: lerpColor(start.bg, end.bg, t), ink: lerpColor(start.ink, end.ink, t), muted: lerpColor(start.muted, end.muted, t),
		cyan: lerpColor(start.cyan, end.cyan, t), line: lerpColor(start.line, end.line, t), sidebar: lerpColor(start.sidebar, end.sidebar, t),
		header: lerpColor(start.header, end.header, t), selected: lerpColor(start.selected, end.selected, t),
		hover: lerpColor(start.hover, end.hover, t), selectedHover: lerpColor(start.selectedHover, end.selectedHover, t),
		danger: lerpColor(start.danger, end.danger, t), hexInner: lerpColor(start.hexInner, end.hexInner, t),
		activeBG: lerpColor(start.activeBG, end.activeBG, t), activeInk: lerpColor(start.activeInk, end.activeInk, t),
		dark: t < 0.5 && start.dark || t >= 0.5 && end.dark,
	})
}

func applyResolvedPalette(p portalPalette) {
	portalBG, portalInk, portalMuted, portalCyan = p.bg, p.ink, p.muted, p.cyan
	portalLine, portalSidebar, portalHeader = p.line, p.sidebar, p.header
	portalSelected, portalHover, portalSelectedHover = p.selected, p.hover, p.selectedHover
	portalDanger, portalHexInner = p.danger, p.hexInner
	portalActiveBG, portalActiveInk = p.activeBG, p.activeInk
	loading.UsePalette(p.dark)
	overlay.UsePalette(p.dark)
	message.UsePalette(p.dark)
}

func lerpColor(from, to ui.Color, t float32) ui.Color {
	if t <= 0 {
		return from
	}
	if t >= 1 {
		return to
	}
	mix := func(a, b uint8) uint8 {
		return uint8(float32(a) + (float32(b)-float32(a))*t + 0.5)
	}
	return ui.RGBA(mix(from.R, to.R), mix(from.G, to.G), mix(from.B, to.B), float32(mix(from.A, to.A))/255)
}

func newEmisDarkTheme() *ui.Theme {
	t := ui.DarkTheme()
	t.Background = ui.Hex("#0c1b32")
	t.Surface = ui.Hex("#12243c")
	t.SurfaceHover = ui.Hex("#16324f")
	t.SurfacePressed = ui.Hex("#1a3a5a")
	t.Border = ui.Hex("#355273")
	t.Text = ui.Hex("#e8f5ff")
	t.TextMuted = ui.Hex("#a1b7d0")
	t.Accent = ui.Hex("#55d7f0")
	t.AccentHover = ui.Hex("#7ae0f4")
	t.AccentPressed = ui.Hex("#3bc4de")
	t.AccentText = ui.Hex("#0c1b32")
	t.Danger = ui.Hex("#f87171")
	t.Selection = ui.RGBA(85, 215, 240, 0.28)
	t.Focus = ui.RGBA(85, 215, 240, 0.55)
	t.InactiveAccent = t.Accent
	return t
}

func newEmisLightTheme() *ui.Theme {
	t := ui.LightTheme()
	t.Background = ui.Hex("#f5f7fb")
	t.Surface = ui.Hex("#ffffff")
	t.SurfaceHover = ui.Hex("#eef2f7")
	t.SurfacePressed = ui.Hex("#e5eaf1")
	t.Border = ui.Hex("#e2e8f0")
	t.Text = ui.Hex("#1f2937")
	t.TextMuted = ui.Hex("#6b7280")
	t.Accent = ui.Hex("#3068e8")
	t.AccentHover = ui.Hex("#2557d6")
	t.AccentPressed = ui.Hex("#1e4cc0")
	t.AccentText = ui.Hex("#ffffff")
	t.Danger = ui.Hex("#dc2626")
	t.Selection = ui.RGBA(48, 104, 232, 0.22)
	t.Focus = ui.RGBA(48, 104, 232, 0.45)
	t.InactiveAccent = t.Accent
	return t
}

func newEmisLoginTheme() *ui.Theme {
	t := newEmisLightTheme()
	t.Background = ui.Hex("#ffffff")
	t.Surface = ui.Hex("#f3f7f9")
	t.SurfaceHover = ui.Hex("#e8eef2")
	t.SurfacePressed = ui.Hex("#dde6eb")
	t.Border = ui.Hex("#cbd5dc")
	t.Text = ui.Hex("#263746")
	t.TextMuted = ui.Hex("#71808d")
	t.Accent = ui.Hex("#3068e8")
	t.AccentHover = ui.Hex("#2557d6")
	t.AccentPressed = ui.Hex("#1e4cc0")
	t.AccentText = ui.Hex("#ffffff")
	t.Danger = ui.Hex("#c0392b")
	t.Selection = ui.RGBA(48, 104, 232, 0.22)
	t.Focus = ui.RGBA(48, 104, 232, 0.45)
	t.InactiveAccent = t.Accent
	t.Radius = 6
	return t
}

// themeSwitch 深浅主题开关：放账户下拉用户名右侧，
// 开=深色（月亮）、关=浅色（太阳），与当前主题同步。
func (a *App) themeSwitch(c *ui.Context) {
	dark := a.currentTheme() == themeDark
	icon := icons.Must(icons.Sun)
	if dark {
		icon = icons.Must(icons.Moon)
	}
	ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, icon).Size(15, 15).TextColor(portalCyan)
		if ui.Switch(c.Key("theme-switch"), &dark).Label("深色模式").Changed() {
			if dark {
				a.setThemeMode(themeDark)
			} else {
				a.setThemeMode(themeLight)
			}
		}
	})
}

func tableRowFill(selected, hovered bool) ui.Color {
	switch {
	case selected && hovered:
		return portalSelectedHover
	case selected:
		return portalSelected
	case hovered:
		return portalHover
	default:
		return portalBG
	}
}

func styledTableRow(row ui.Element, selected bool) ui.Element {
	return row.Background(tableRowFill(selected, row.Hovered()))
}
