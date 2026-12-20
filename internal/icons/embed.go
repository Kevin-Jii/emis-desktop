package icons

import "embed"

// lucide-static 1.94.0 的官方 SVG。许可证见 LICENSE。
//
//go:embed svg/*.svg
var svgFS embed.FS

const (
	Library = "lucide"
	Version = "1.94.0"
)
