package icons

import (
	"fmt"
	"sync"

	"github.com/egoist/mygo/ui"
)

var cache sync.Map

// Lookup 按名称读取并解析 Lucide 图标。名称可以是 kebab-case 或服务端保存的 PascalCase。
func Lookup(name string) (*ui.SVG, error) {
	key := normalizeName(name)
	if key == "" {
		return nil, fmt.Errorf("图标名为空")
	}
	if cached, ok := cache.Load(key); ok {
		return cached.(*ui.SVG), nil
	}
	data, err := svgFS.ReadFile("svg/" + key + ".svg")
	if err != nil {
		return nil, fmt.Errorf("找不到 Lucide 图标 %q: %w", key, err)
	}
	svg, err := ui.ParseSVG(data)
	if err != nil {
		return nil, fmt.Errorf("解析 Lucide 图标 %q: %w", key, err)
	}
	cache.Store(key, svg)
	return svg, nil
}

// Must 读取应用内固定使用的图标。缺失或无法解析时立即失败。
func Must(name Name) *ui.SVG {
	svg, err := Lookup(string(name))
	if err != nil {
		panic(err)
	}
	return svg
}
