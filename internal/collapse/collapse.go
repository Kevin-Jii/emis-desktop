// Package collapse 提供可复用的折叠面板：Group 管理一组面板的展开状态，
// Panel 渲染单个面板（头部行 + 可折叠内容区）。
//
// 默认 ModeMultiple 允许多个面板同时展开；ModeAccordion 为手风琴模式，
// 打开一个面板会自动收起同组其他面板。DefaultOpen 决定未被用户操作过的
// 面板初始是否展开。
package collapse

import "github.com/egoist/mygo/ui"

// Mode 是折叠组的展开模式。
type Mode int

const (
	// ModeMultiple 允许多个面板同时展开，是默认模式。
	ModeMultiple Mode = iota
	// ModeAccordion 手风琴模式：同组同时只展开一个面板。
	ModeAccordion
)

// Options 可覆盖面板外观；零值使用默认样式。
type Options struct {
	Border           ui.Color
	HeaderBackground ui.Color
	ChevronColor     ui.Color
}

var (
	defaultBorder  = ui.Hex("#355273")
	defaultChevron = ui.Hex("#8fb3d9")
)

// Group 管理一组折叠面板的展开状态。零值可用（多展开、默认收起），
// 也可用 NewGroup 指定模式与默认展开状态。Group 不是并发安全的，
// 只应在 UI 线程使用。
type Group struct {
	Mode        Mode
	DefaultOpen bool
	states      map[string]bool
}

// NewGroup 创建折叠组：mode 为展开模式，defaultOpen 为面板初始展开状态。
func NewGroup(mode Mode, defaultOpen bool) *Group {
	return &Group{Mode: mode, DefaultOpen: defaultOpen, states: map[string]bool{}}
}

// IsOpen 返回指定面板当前是否展开。
func (g *Group) IsOpen(key string) bool {
	if open, ok := g.states[key]; ok {
		return open
	}
	return g.DefaultOpen
}

// SetOpen 设置指定面板的展开状态；手风琴模式下展开一个会收起其他面板。
func (g *Group) SetOpen(key string, open bool) {
	if g.states == nil {
		g.states = map[string]bool{}
	}
	if open && g.Mode == ModeAccordion {
		for other := range g.states {
			if other != key {
				g.states[other] = false
			}
		}
		// 默认展开但未记录的面板也要收起：把 DefaultOpen 关掉，
		// 之后只有显式记录为展开的面板才展开。
		g.DefaultOpen = false
	}
	g.states[key] = open
}

// Toggle 切换指定面板的展开状态，返回切换后的状态。
func (g *Group) Toggle(key string) bool {
	open := !g.IsOpen(key)
	g.SetOpen(key, open)
	return open
}

// ExpandAll 展开给定的全部面板（手风琴模式下只展开第一个）。
func (g *Group) ExpandAll(keys ...string) {
	for _, key := range keys {
		g.SetOpen(key, true)
		if g.Mode == ModeAccordion {
			return
		}
	}
}

// CollapseAll 收起给定的全部面板。
func (g *Group) CollapseAll(keys ...string) {
	for _, key := range keys {
		g.SetOpen(key, false)
	}
}

// Reset 清除全部操作记录，恢复到 DefaultOpen 的初始状态。
func (g *Group) Reset() {
	g.states = map[string]bool{}
}

// Panel 渲染一个折叠面板：header 是始终可见的头部行（左侧带展开/收起
// 按钮），展开时在头部下方渲染 body。header/body 任一可为 nil。
func (g *Group) Panel(c *ui.Context, key string, header, body func()) {
	g.PanelWith(c, key, Options{}, header, body)
}

// PanelWith 与 Panel 相同，但可以指定外观。
func (g *Group) PanelWith(c *ui.Context, key string, opt Options, header, body func()) {
	open := g.IsOpen(key)
	border := opt.Border
	if border == (ui.Color{}) {
		border = defaultBorder
	}
	chevronColor := opt.ChevronColor
	if chevronColor == (ui.Color{}) {
		chevronColor = defaultChevron
	}
	chevron := "▸"
	if open {
		chevron = "▾"
	}
	ui.Column(c.Key(key)).FillWidth().Border(1, border).Radius(5).Children(func() {
		head := ui.Row(c).Gap(4).AlignItems(ui.Center).Padding(4, 6)
		if opt.HeaderBackground != (ui.Color{}) {
			head = head.Background(opt.HeaderBackground)
		}
		head.Children(func() {
			toggle := ui.Button(c.Key(key+"-toggle"), chevron).Padding(0).Width(24).TextColor(chevronColor)
			if toggle.Clicked() {
				g.Toggle(key)
			}
			if header != nil {
				header()
			}
		})
		if open && body != nil {
			ui.Column(c).FillWidth().Gap(5).Padding(6, 10).Children(body)
		}
	})
}
