package icons

import (
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
)

var aliases = map[string]string{
	"data-analysis": "chart-no-axes-combined",
	"document":      "file-text",
	"first-aid-kit": "briefcase-medical",
	"home":          "house",
	"setting":       "settings",
	"user-filled":   "user-round",
}

var menuPathIcons = map[string]Name{
	"/campuses":           Building2,
	"/projects":           LayoutGrid,
	"/project-menus":      ListTree,
	"/users":              Users,
	"/roles":              ShieldCheck,
	"/departments":        Network,
	"/dictionaries":       BookOpen,
	"/knowledge-base":     LibraryBig,
	"/surgery-dictionary": Stethoscope,
	"/disease-dictionary": BookHeart,
	"/medications":        PillBottle,
	"/files":              FolderOpen,
	"/configs":            SlidersHorizontal,
	"/logs":               ScrollText,
}

// Resolve 解析界面上的图标名。未知名称回退为 layout-grid，与 Web 管理端一致。
func Resolve(name string) *ui.SVG {
	if svg, err := Lookup(name); err == nil {
		return svg
	}
	return Must(LayoutGrid)
}

// ForMenu 优先使用服务端下发的图标名，缺失时再按平台菜单路径选择。
func ForMenu(path, icon string) *ui.SVG {
	if strings.TrimSpace(icon) != "" {
		return Resolve(icon)
	}
	if name, ok := menuPathIcons[path]; ok {
		return Must(name)
	}
	return Must(LayoutGrid)
}

func normalizeName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	key := kebabName(name)
	if alias, ok := aliases[key]; ok {
		return alias
	}
	return key
}

func kebabName(name string) string {
	if strings.Contains(name, "-") || name == strings.ToLower(name) {
		return strings.ToLower(name)
	}
	var b strings.Builder
	runes := []rune(name)
	for i, r := range runes {
		if unicode.IsUpper(r) {
			if i > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(unicode.ToLower(r))
			continue
		}
		if unicode.IsDigit(r) && i > 0 {
			prev := runes[i-1]
			if !unicode.IsDigit(prev) && prev != '-' {
				b.WriteByte('-')
			}
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}
