package app

// FileDialog 是文件选择契约，生产实现为 internal/desktop.FileDialog，
// 测试用内存 fake，不依赖真实文件系统对话框。
type FileDialog interface {
	OpenExcel(title string) (string, error)
	SaveExcel(title, defaultName string) (string, error)
	OpenFile(title string) (string, error)
	SaveFile(title, defaultName string) (string, error)
}
