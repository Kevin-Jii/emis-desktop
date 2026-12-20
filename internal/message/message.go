// Package message 提供主动操作后的轻量反馈提示（Element Plus Message 语义）：
// 保存、删除、上传等用户主动操作完成后，顶部居中浮现、自动消失、可手动关闭，
// 多条堆叠成队列。它与 Notification 的区别是：Notification 是系统级被动提醒
// （通知中心、SSE 推送），Message 只回应用户刚刚完成的操作，不打断流程。
package message

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// Kind 是消息类型，决定图标与配色。
type Kind int

const (
	// KindInfo 普通信息提示。
	KindInfo Kind = iota
	// KindSuccess 操作成功。
	KindSuccess
	// KindWarning 需要注意但未失败。
	KindWarning
	// KindError 操作失败。
	KindError
)

// 默认停留时长：成功/信息短，警告稍长，错误留足阅读时间。
const (
	durationInfo    = 3 * time.Second
	durationSuccess = 3 * time.Second
	durationWarning = 4500 * time.Millisecond
	durationError   = 6 * time.Second
)

// maxItems 是队列上限，超出时丢弃最旧的一条，避免刷屏堆积。
const maxItems = 6

// Item 是一条消息。
type Item struct {
	ID        uint64
	Kind      Kind
	Text      string
	CreatedAt time.Time
	Duration  time.Duration
	Closable  bool
}

// Options 可覆盖单条消息的停留时长与关闭按钮；零值使用按类型默认。
type Options struct {
	Duration time.Duration
	Closable bool
}

// Queue 管理消息队列。零值可用，只应在 UI 线程使用。
type Queue struct {
	items  []Item
	nextID uint64
}

// Push 加入一条消息并返回其 ID；空文本忽略并返回 0。
func (q *Queue) Push(kind Kind, text string, now time.Time, opt Options) uint64 {
	text = strings.TrimSpace(text)
	if text == "" {
		return 0
	}
	duration := opt.Duration
	if duration <= 0 {
		duration = defaultDuration(kind)
	}
	q.nextID++
	item := Item{ID: q.nextID, Kind: kind, Text: text, CreatedAt: now, Duration: duration, Closable: opt.Closable}
	q.items = append(q.items, item)
	if len(q.items) > maxItems {
		q.items = append([]Item(nil), q.items[len(q.items)-maxItems:]...)
	}
	return item.ID
}

// Success 加入一条成功提示。
func (q *Queue) Success(text string, now time.Time) uint64 {
	return q.Push(KindSuccess, text, now, Options{Closable: true})
}

// Warning 加入一条警告提示。
func (q *Queue) Warning(text string, now time.Time) uint64 {
	return q.Push(KindWarning, text, now, Options{Closable: true})
}

// Error 加入一条错误提示。
func (q *Queue) Error(text string, now time.Time) uint64 {
	return q.Push(KindError, text, now, Options{Closable: true})
}

// Info 加入一条普通信息提示。
func (q *Queue) Info(text string, now time.Time) uint64 {
	return q.Push(KindInfo, text, now, Options{Closable: true})
}

// Dismiss 手动关闭指定消息。
func (q *Queue) Dismiss(id uint64) {
	for i, item := range q.items {
		if item.ID == id {
			q.items = append(q.items[:i], q.items[i+1:]...)
			return
		}
	}
}

// Items 返回 now 时刻仍在显示的消息（先到期的先移除），按加入顺序排列。
func (q *Queue) Items(now time.Time) []Item {
	kept := q.items[:0]
	for _, item := range q.items {
		if now.Sub(item.CreatedAt) < item.Duration {
			kept = append(kept, item)
		}
	}
	clear(q.items[len(kept):])
	q.items = kept
	return append([]Item(nil), q.items...)
}

// Len 返回队列中消息条数（不做过期清理）。
func (q *Queue) Len() int { return len(q.items) }

func defaultDuration(kind Kind) time.Duration {
	switch kind {
	case KindSuccess:
		return durationSuccess
	case KindWarning:
		return durationWarning
	case KindError:
		return durationError
	default:
		return durationInfo
	}
}

var (
	panelBG     = ui.Hex("#12243c")
	panelBorder = ui.Hex("#355273")
	textColor   = ui.Hex("#e8f5ff")
	mutedColor  = ui.Hex("#a1b7d0")
)

// UsePalette 切换消息的深色或浅色配色，与 loading/overlay 同口径。
func UsePalette(dark bool) {
	if dark {
		panelBG, panelBorder = ui.Hex("#12243c"), ui.Hex("#355273")
		textColor, mutedColor = ui.Hex("#e8f5ff"), ui.Hex("#a1b7d0")
		return
	}
	panelBG, panelBorder = ui.Hex("#ffffff"), ui.Hex("#e2e8f0")
	textColor, mutedColor = ui.Hex("#1f2937"), ui.Hex("#6b7280")
}

func kindStyle(kind Kind) (glyph string, accent ui.Color) {
	switch kind {
	case KindSuccess:
		return "✓", ui.Hex("#2fbf71")
	case KindWarning:
		return "!", ui.Hex("#e6a34a")
	case KindError:
		return "×", ui.Hex("#e5484d")
	default:
		return "i", ui.Hex("#55d7f0")
	}
}

// View 在窗口顶部居中绘制消息队列；每帧调用，过期自动移除。
// 有消息时请求下一帧，保证自动消失与浮现动画能推进。
func View(c *ui.Context, q *Queue, now time.Time) {
	if c == nil || q == nil {
		return
	}
	items := q.Items(now)
	if len(items) == 0 {
		return
	}
	c.Invalidate()
	ui.Overlay(c, func() {
		ui.Column(c.Key("message-queue")).Absolute().Left(0).Right(0).Top(18).
			AlignItems(ui.Center).Gap(8).Children(func() {
			for _, item := range items {
				itemView(c, q, item, now)
			}
		})
	})
}

func itemView(c *ui.Context, q *Queue, item Item, now time.Time) {
	glyph, accent := kindStyle(item.Kind)
	key := fmt.Sprintf("message-%d", item.ID)
	panel := ui.Row(c.Key(key)).Label(item.Text).AlignItems(ui.Center).Gap(9).
		Padding(10, 14).Radius(8).Background(panelBG).Border(1, panelBorder).
		Shadow(0, 6, 18, 0, ui.RGBA(0, 0, 0, 0.28)).MaxWidth(560)
	progress := float32(now.Sub(item.CreatedAt)) / float32(220*time.Millisecond)
	if progress > 1 {
		progress = 1
	}
	if progress < 0 {
		progress = 0
	}
	progress = 1 - (1-progress)*(1-progress)
	panel = panel.Opacity(progress).Translate(0, -10*(1-progress))
	panel.Children(func() {
		ui.Box(c.Key(key+"-icon")).Size(20, 20).Radius(10).Background(accent).Center().Children(func() {
			ui.Text(c, glyph).FontSize(12).Bold().TextColor(ui.Hex("#ffffff"))
		})
		ui.Text(c, item.Text).FontSize(13).TextColor(textColor)
		if item.Closable {
			if ui.Button(c.Key(key+"-close"), "×").Label("关闭提示").Padding(0).Width(22).TextColor(mutedColor).Clicked() {
				q.Dismiss(item.ID)
			}
		}
	})
	_ = panel.Clicked()
}
