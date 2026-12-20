package app

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// 工作台背景：原生 GPU fragment shader（MyGo ui/shader，Metal/D3D11/OpenGL
// 渲染，无 WebView）。深/浅两套配色由 Dark uniform 在 0..1 间混合，主题
// 切换的 220ms 过渡里背景同步渐变；无 GPU（虚拟机/软件渲染）时降级为
// Painter 渐变+网格的静态绘制，避免 CPU 逐像素跑 shader。
// 动画克制：30fps 节流、辉光与粒子缓慢漂移；系统开启“减少动态效果”时静止。

var workbenchBackgroundShader = shader.MustCompile(`package main

var Time float
var Dark float

func hash(p vec2) float {
	return fract(sin(dot(p, vec2(127.1, 311.7))) * 43758.5453)
}

func glow(uv vec2, center vec2, aspect float, radius float) float {
	d := (uv - center) * vec2(aspect, 1)
	return exp(-dot(d, d) / (radius * radius))
}

func Fragment(dst vec4, pos vec2) vec4 {
	size := rectSize()
	uv := pos / size
	aspect := size.x / size.y
	t := Time

	// 底色：对角多层渐变。
	diag := clamp(uv.x*0.45+uv.y*0.75, 0, 1)
	darkBase := mix(vec3(0.051, 0.125, 0.212), vec3(0.031, 0.078, 0.137), diag)
	darkBase = mix(darkBase, vec3(0.039, 0.102, 0.180), smoothstep(0.55, 1, uv.y))
	lightBase := mix(vec3(0.914, 0.949, 0.969), vec3(0.839, 0.902, 0.941), diag)
	lightBase = mix(lightBase, vec3(0.867, 0.933, 0.910), smoothstep(0.55, 1, uv.y))
	col := mix(lightBase, darkBase, Dark)

	// 辉光：右上青、左下金（深色）/ 薄荷（浅色），随时间缓慢呼吸漂移。
	drift := vec2(sin(t*0.07), cos(t*0.05)) * 0.02
	cyanGlow := glow(uv, vec2(0.86, 0.08)+drift, aspect, 0.55)
	goldGlow := glow(uv, vec2(0.08, 0.94)-drift, aspect, 0.60)
	centerGlow := glow(uv, vec2(0.5, 0.46), aspect, 0.72)
	col += mix(vec3(0.30, 0.58, 0.75), vec3(0.10, 0.42, 0.52), Dark) * cyanGlow * mix(0.14, 0.30, Dark)
	col += mix(vec3(0.45, 0.80, 0.72), vec3(0.72, 0.55, 0.30), Dark) * goldGlow * mix(0.13, 0.20, Dark)
	col += mix(vec3(1, 1, 1), vec3(0.16, 0.30, 0.48), Dark) * centerGlow * mix(0.07, 0.22, Dark)

	// 流光带：两条极缓的对角波纹，只在深色下明显。
	wave := sin((uv.x*1.4+uv.y*2.2)*3.14159 - t*0.12)
	wave = pow(max(wave, 0), 6)
	col += vec3(0.20, 0.55, 0.65) * wave * 0.05 * Dark
	wave2 := sin((uv.x*2.0-uv.y*1.2)*3.14159 + t*0.09 + 1.7)
	wave2 = pow(max(wave2, 0), 8)
	col += vec3(0.75, 0.60, 0.35) * wave2 * 0.035 * Dark

	// 网格：64 DIP 间距，中心淡、四周略显，低对比不抢内容。
	cell := pos / 64
	f := fract(cell)
	lineDist := min(min(f.x, 1-f.x), min(f.y, 1-f.y)) * 64
	grid := exp(-lineDist * lineDist * 0.9)
	edge := smoothstep(0.15, 0.85, length((uv-0.5)*vec2(aspect, 1)))
	gridColor := mix(vec3(0.38, 0.55, 0.70), vec3(0.45, 0.65, 0.85), Dark)
	col = mix(col, gridColor, grid*mix(0.11, 0.07, Dark)*(0.45+0.55*edge))

	// 粒子：哈希格点缓慢上浮闪烁，深色如星尘、浅色几乎不可见。
	particles := 0.0
	gridPos := pos / 110
	baseCell := floor(gridPos)
	for i := -1; i <= 1; i++ {
		for j := -1; j <= 1; j++ {
			c := baseCell + vec2(float(i), float(j))
			h := hash(c)
			if h > 0.55 {
				p := c + vec2(hash(c+7.3), hash(c+3.1))
				p.y -= fract(t*0.008*(0.5+h) + h) * 0.6
				d := (gridPos - p) * 110
				twinkle := 0.55 + 0.45*sin(t*(0.6+h)+h*40)
				particles += exp(-dot(d, d)/7) * twinkle * (h - 0.55)
			}
		}
	}
	col += mix(vec3(0.55, 0.70, 0.85), vec3(0.75, 0.88, 1), Dark) * particles * mix(0.05, 0.55, Dark)

	// 暗角：深色压四角聚拢视线，浅色几乎不压。
	vignette := smoothstep(0.55, 1.25, length((uv-0.5)*vec2(aspect, 1)))
	col *= 1 - vignette*mix(0.05, 0.22, Dark)

	return vec4(clamp(col, vec3(0), vec3(1)), 1)
}
`)

var (
	backgroundTimeUniform = workbenchBackgroundShader.Uniform("Time")
	backgroundDarkUniform = workbenchBackgroundShader.Uniform("Dark")
	backgroundValues      = workbenchBackgroundShader.NewValues()
	backgroundStart       = time.Now()
)

// darkAmount 是当前主题的深色程度：深色 1、浅色 0，切换过渡中按进度混合。
func (a *App) darkAmount() float32 {
	amount := func(mode string) float32 {
		if mode == themeLight {
			return 0
		}
		return 1
	}
	progress := a.themeProgress()
	if progress >= 1 || a.themeFrom == "" {
		return amount(a.currentTheme())
	}
	from, to := amount(a.themeFrom), amount(a.currentTheme())
	return from + (to-from)*progress
}

// drawWorkbenchBackground 作为工作台根元素的 Draw 回调：画在根背景之上、
// 所有子元素（navbar/蜂窝/菜单栏）之下。still 为系统“减少动态效果”。
func (a *App) drawWorkbenchBackground(still bool) func(p *ui.Painter, r ui.Rect) {
	dark := a.darkAmount()
	return func(p *ui.Painter, r ui.Rect) {
		if !p.Accelerated() {
			paintWorkbenchBackgroundFallback(p, r, dark)
			return
		}
		elapsed := float32(0)
		if !still {
			elapsed = float32(p.Now().Sub(backgroundStart).Seconds())
			p.AnimationFrameRate(30)
		}
		workbenchBackgroundShader.Draw(p, r, shader.Options{
			Values: backgroundValues.
				Float(backgroundTimeUniform, elapsed).
				Float(backgroundDarkUniform, dark),
		})
	}
}

// paintWorkbenchBackgroundFallback 无 GPU 时的静态降级：线性渐变底 +
// 右上/左下径向辉光 + 低对比网格，配色与 shader 两套一致。
func paintWorkbenchBackgroundFallback(p *ui.Painter, r ui.Rect, dark float32) {
	blend := func(light, darkColor ui.Color) ui.Color { return lerpColor(light, darkColor, dark) }
	p.FillGradient(r, ui.LinearGradient{
		Angle: 150,
		Stops: []ui.GradientStop{
			{Color: blend(ui.Hex("#e9f2f7"), ui.Hex("#0d2036")), At: 0},
			{Color: blend(ui.Hex("#d6e6f0"), ui.Hex("#081423")), At: 0.55},
			{Color: blend(ui.Hex("#ddeee8"), ui.Hex("#0a1a2e")), At: 1},
		},
		Oklab: true,
	}, 0)
	glowRadius := float32(math.Max(float64(r.W), float64(r.H))) * 0.62
	p.FillRadialGradient(r, ui.RadialGradient{
		Center: ui.Point{X: 0.86, Y: 0.08},
		Radius: glowRadius,
		Stops: []ui.GradientStop{
			{Color: blend(ui.RGBA(90, 180, 210, 0.16), ui.RGBA(38, 140, 170, 0.34)), At: 0},
			{Color: ui.Transparent, At: 1},
		},
	}, 0)
	p.FillRadialGradient(r, ui.RadialGradient{
		Center: ui.Point{X: 0.08, Y: 0.94},
		Radius: glowRadius,
		Stops: []ui.GradientStop{
			{Color: blend(ui.RGBA(120, 205, 185, 0.14), ui.RGBA(190, 150, 85, 0.22)), At: 0},
			{Color: ui.Transparent, At: 1},
		},
	}, 0)
	grid := blend(ui.RGBA(115, 155, 185, 0.10), ui.RGBA(115, 165, 215, 0.09))
	for x := r.X + 64; x < r.X+r.W; x += 64 {
		p.Line(x, r.Y, x, r.Y+r.H, 1, grid)
	}
	for y := r.Y + 64; y < r.Y+r.H; y += 64 {
		p.Line(r.X, y, r.X+r.W, y, 1, grid)
	}
}
