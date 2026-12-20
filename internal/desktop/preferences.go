package desktop

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
)

// FilePreferences 是本地 JSON 偏好，只记工号、API 地址与主题，不存令牌与密码。
type FilePreferences struct {
	path     string
	username string
	apiURL   string
	theme    string
}

type preferenceData struct {
	Username string `json:"rememberedUsername,omitempty"`
	APIURL   string `json:"apiUrl,omitempty"`
	Theme    string `json:"theme,omitempty"`
}

// LoadPreferences 从用户数据目录读取偏好，失败时返回空偏好不阻塞启动。
func LoadPreferences() *FilePreferences {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return &FilePreferences{}
	}
	p := &FilePreferences{path: filepath.Join(dir, "login-preferences.json")}
	data, err := os.ReadFile(p.path)
	if err == nil {
		var saved preferenceData
		if json.Unmarshal(data, &saved) == nil {
			p.username = strings.TrimSpace(saved.Username)
			p.apiURL = strings.TrimSpace(saved.APIURL)
			p.theme = normalizeThemeMode(saved.Theme)
		}
	}
	return p
}

func (p *FilePreferences) RememberedUsername() string { return p.username }

func (p *FilePreferences) SetRememberedUsername(username string) error {
	p.username = strings.TrimSpace(username)
	return p.save()
}

func (p *FilePreferences) APIURL() string { return p.apiURL }

func (p *FilePreferences) SetAPIURL(apiURL string) error {
	p.apiURL = strings.TrimSpace(apiURL)
	return p.save()
}

func (p *FilePreferences) ThemeMode() string { return normalizeThemeMode(p.theme) }

func (p *FilePreferences) SetThemeMode(mode string) error {
	p.theme = normalizeThemeMode(mode)
	return p.save()
}

func (p *FilePreferences) save() error {
	if p.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(p.path), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(preferenceData{Username: p.username, APIURL: p.apiURL, Theme: normalizeThemeMode(p.theme)})
	if err != nil {
		return err
	}
	return os.WriteFile(p.path, data, 0o600)
}

// normalizeThemeMode 与 app 主题口径一致：只有 light 是浅色，其余归深色。
// 本包不依赖 internal/app，避免适配器反向依赖业务包。
func normalizeThemeMode(mode string) string {
	if strings.TrimSpace(strings.ToLower(mode)) == "light" {
		return "light"
	}
	return "dark"
}
