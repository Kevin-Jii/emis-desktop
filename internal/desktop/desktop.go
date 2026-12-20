// Package desktop 提供操作系统与 MyGo 运行时适配器：安全存储、外部打开、
// 文件对话框与本地偏好。业务状态在 internal/app，本包不依赖业务包，
// 适配器以结构化接口满足 app 的注入点。
package desktop

import "github.com/egoist/mygo"

// SecretStore 让令牌只进入操作系统凭据存储。
type SecretStore struct{}

// Get 读取安全存储中的值。
func (SecretStore) Get(key string) ([]byte, error) { return mygo.Secrets.Get(key) }

// Set 写入安全存储。
func (SecretStore) Set(key string, value []byte) error { return mygo.Secrets.Set(key, value) }

// Delete 删除安全存储中的值。
func (SecretStore) Delete(key string) error { return mygo.Secrets.Delete(key) }

// ShellOpener 用系统默认浏览器打开外部地址。
type ShellOpener struct{}

// OpenExternal 打开外部地址。
func (ShellOpener) OpenExternal(target string) error { return mygo.Shell.OpenExternal(target) }

// FileDialog 是 MyGo 原生文件对话框适配器。
type FileDialog struct{}

// OpenExcel 选择 Excel 工作簿。
func (FileDialog) OpenExcel(title string) (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Title:   title,
		Filters: []mygo.FileFilter{{Name: "Excel 工作簿", Extensions: []string{"xlsx"}}},
	})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}

// SaveExcel 选择 Excel 保存路径。
func (FileDialog) SaveExcel(title, defaultName string) (string, error) {
	return mygo.Dialog.Save(mygo.SaveDialogOptions{
		Title:       title,
		DefaultPath: defaultName,
		Filters:     []mygo.FileFilter{{Name: "Excel 工作簿", Extensions: []string{"xlsx"}}},
	})
}

// OpenFile 选择任意文件。
func (FileDialog) OpenFile(title string) (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Title: title})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}

// SaveFile 选择保存路径。
func (FileDialog) SaveFile(title, defaultName string) (string, error) {
	return mygo.Dialog.Save(mygo.SaveDialogOptions{Title: title, DefaultPath: defaultName})
}
