package api

import (
	"context"
	"net/http"
	"net/url"
	"strings"
)

// DesktopVersionInfo 是平台发布的桌面端版本信息（公开接口，无需登录）。
// UpdateAvailable / ForceUpdate 由服务端按请求携带的当前版本计算；
// Mandatory 是该版本的发布级强制标记，ForceUpdate 是对本客户端的计算结果。
type DesktopVersionInfo struct {
	Enabled             bool   `json:"enabled"`
	LatestVersion       string `json:"latestVersion"`
	MinSupportedVersion string `json:"minSupportedVersion"`
	DownloadURL         string `json:"downloadUrl"`
	ReleaseNotes        string `json:"releaseNotes"`
	Mandatory           bool   `json:"mandatory"`
	PublishedAt         string `json:"publishedAt"`
	UpdateAvailable     bool   `json:"updateAvailable"`
	ForceUpdate         bool   `json:"forceUpdate"`
}

// DesktopVersion 查询桌面端最新版本。platform 形如 darwin-arm64，
// current 为本客户端当前版本；接口公开，不带令牌。
func (c *Client) DesktopVersion(ctx context.Context, platform, current string) (DesktopVersionInfo, error) {
	query := url.Values{
		"platform": {strings.TrimSpace(platform)},
		"current":  {strings.TrimSpace(current)},
	}
	var result envelope[DesktopVersionInfo]
	err := c.request(ctx, http.MethodGet, "api/v1/desktop/version?"+query.Encode(), "", nil, &result)
	return result.Data, err
}
