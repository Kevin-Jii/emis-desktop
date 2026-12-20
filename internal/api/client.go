// Package api 提供 EMIS 桌面端访问统一身份平台所需的最小 HTTP 契约。
package api

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	ErrUnauthorized = errors.New("登录已失效")
	ErrForbidden    = errors.New("没有执行该操作的权限")
)

const (
	maxResponseBytes = 4 << 20
	maxDownloadBytes = 32 << 20
)

// Client 仅访问平台 HTTP API；它不连接数据库，也不复制服务端权限算法。
type Client struct {
	mu       sync.RWMutex
	baseURL  *url.URL
	http     *http.Client
	campusID int64
}

// SetCampusID 设置当前院区：后续全部请求透传 X-Campus-ID 请求头
// （三期平台数据隔离，知识库/字典/药品/文件/配置按院区单独数据）；
// 为 0 时不传头，服务端按用户默认院区或不限处理，兼容旧后端。
func (c *Client) SetCampusID(campusID int64) {
	c.mu.Lock()
	c.campusID = campusID
	c.mu.Unlock()
}

// CampusID 返回当前声明的院区 ID（0=不限）。
func (c *Client) CampusID() int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.campusID
}

// applyCampusHeader 给请求透传当前院区声明。
func (c *Client) applyCampusHeader(req *http.Request) {
	if campusID := c.CampusID(); campusID > 0 {
		req.Header.Set("X-Campus-ID", strconv.FormatInt(campusID, 10))
	}
}

// NormalizeBaseURL 规范化用户输入的 API 请求地址：缺协议补 http://、
// 去尾斜杠；只接受 http/https 且必须有主机，不接受账号、查询串与片段。
func NormalizeBaseURL(raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" || strings.ContainsAny(value, " \t\r\n") {
		return "", fmt.Errorf("API 请求地址无效，请输入如 http://127.0.0.1:8921")
	}
	if !strings.Contains(value, "://") {
		value = "http://" + value
	}
	u, err := url.Parse(value)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("API 请求地址无效，请输入如 http://127.0.0.1:8921")
	}
	u.Scheme = strings.ToLower(u.Scheme)
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("API 请求地址只支持 HTTP 或 HTTPS")
	}
	u.Path = strings.TrimRight(u.Path, "/")
	return u.String(), nil
}

// BaseURL 返回当前 API 请求地址（无尾斜杠）。
func (c *Client) BaseURL() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return strings.TrimRight(c.baseURL.String(), "/")
}

// SetBaseURL 切换 API 请求地址，后续登录与全部平台请求走新地址。
func (c *Client) SetBaseURL(raw string) error {
	normalized, err := NormalizeBaseURL(raw)
	if err != nil {
		return err
	}
	u, err := url.Parse(normalized + "/")
	if err != nil {
		return fmt.Errorf("API 请求地址无效，请输入如 http://127.0.0.1:8921")
	}
	c.mu.Lock()
	c.baseURL = u
	c.mu.Unlock()
	return nil
}

func (c *Client) base() *url.URL {
	c.mu.RLock()
	defer c.mu.RUnlock()
	copied := *c.baseURL
	return &copied
}

// NewClient 创建 API 客户端。baseURL 应指向统一身份平台，例如 http://127.0.0.1:8921。
func NewClient(baseURL string, transport *http.Client) (*Client, error) {
	normalized, err := NormalizeBaseURL(baseURL)
	if err != nil {
		return nil, err
	}
	u, err := url.Parse(normalized + "/")
	if err != nil {
		return nil, fmt.Errorf("API 请求地址无效，请输入如 http://127.0.0.1:8921")
	}
	if transport == nil {
		transport = &http.Client{Timeout: 15 * time.Second}
	}
	return &Client{baseURL: u, http: transport}, nil
}

// Health 探活统一身份平台（GET /healthz，无需令牌），供顶栏在线指示使用。
// healthz 响应为 {"code":200,"status":"ok","service":...}，status 在顶层而非 data 内，
// 故不走通用 envelope 请求，单独解析校验。
func (c *Client) Health(ctx context.Context) error {
	u := c.base().ResolveReference(&url.URL{Path: "healthz"})
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return fmt.Errorf("创建健康检查请求失败: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("无法连接身份认证平台: %w", err)
	}
	defer resp.Body.Close()
	var probe struct {
		Code    int    `json:"code"`
		Status  string `json:"status"`
		Service string `json:"service"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(&probe); err != nil {
		return fmt.Errorf("平台返回了无效数据")
	}
	if resp.StatusCode != http.StatusOK || probe.Code != http.StatusOK || probe.Status != "ok" {
		return fmt.Errorf("身份认证平台健康检查未通过（%d）", resp.StatusCode)
	}
	return nil
}

// Login 使用工号或账号、密码和滑块验证结果换取访问令牌。
// sliderVerification 为滑块终点值，验证通过时传 "100"，与平台 apiLogin 校验一致。
func (c *Client) Login(ctx context.Context, username, password, sliderVerification string) (LoginData, error) {
	var result envelope[LoginData]
	err := c.request(ctx, http.MethodPost, "api/v1/auth/login", "", map[string]string{
		"username": strings.TrimSpace(username), "password": password,
		"sliderVerification": sliderVerification,
	}, &result)
	return result.Data, err
}

// Me 恢复当前令牌对应的用户身份。
func (c *Client) Me(ctx context.Context, token string) (User, error) {
	var result envelope[User]
	err := c.request(ctx, http.MethodGet, "api/v1/auth/me", token, nil, &result)
	return result.Data, err
}

// Projects 获取全部项目（平台管理口径），不在客户端推导权限。
func (c *Client) Projects(ctx context.Context, token string) ([]Project, error) {
	return c.projects(ctx, token, "api/v1/projects")
}

// BoundProjects 获取当前用户绑定的项目（工作台跳板口径，bound=1）。
// campusID > 0 时声明当前院区，只返回该院区绑定的项目；
// 为 0 时不传参数，行为与院区改造前一致（无归属用户/旧后端兼容）。
func (c *Client) BoundProjects(ctx context.Context, token string, campusID int64) ([]Project, error) {
	path := "api/v1/projects?bound=1"
	if campusID > 0 {
		path += "&campusId=" + strconv.FormatInt(campusID, 10)
	}
	return c.projects(ctx, token, path)
}

// Campuses 获取院区目录（工作台切换器与表单院区选择用）。
// 后端未上线一期时返回 404 错误，调用方应降级为无院区目录、
// 不阻塞登录与现有界面。
func (c *Client) Campuses(ctx context.Context, token string) ([]Campus, error) {
	var result envelope[[]Campus]
	err := c.request(ctx, http.MethodGet, "api/v1/campuses", token, nil, &result)
	return result.Data, err
}

func (c *Client) projects(ctx context.Context, token, path string) ([]Project, error) {
	var result envelope[[]Project]
	err := c.request(ctx, http.MethodGet, path, token, nil, &result)
	return result.Data, err
}

func (c *Client) CreateProject(ctx context.Context, token string, project Project) (Project, error) {
	var result envelope[Project]
	err := c.request(ctx, http.MethodPost, "api/v1/projects", token, map[string]any{"name": strings.TrimSpace(project.Name), "description": strings.TrimSpace(project.Description), "baseUrl": strings.TrimSpace(project.BaseURL), "enabled": project.Enabled}, &result)
	return result.Data, err
}

func (c *Client) UpdateProject(ctx context.Context, token string, project Project) error {
	if project.ID <= 0 {
		return fmt.Errorf("项目 ID 无效")
	}
	var result envelope[json.RawMessage]
	return c.request(ctx, http.MethodPut, fmt.Sprintf("api/v1/projects/%d", project.ID), token, map[string]any{"name": strings.TrimSpace(project.Name), "description": strings.TrimSpace(project.Description), "baseUrl": strings.TrimSpace(project.BaseURL), "enabled": project.Enabled}, &result)
}

func (c *Client) DeleteProject(ctx context.Context, token string, id int64) error {
	if id <= 0 {
		return fmt.Errorf("项目 ID 无效")
	}
	var result envelope[json.RawMessage]
	return c.request(ctx, http.MethodDelete, fmt.Sprintf("api/v1/projects/%d", id), token, nil, &result)
}

// PortalMenus 获取服务端按当前用户权限过滤后的平台管理菜单。
func (c *Client) PortalMenus(ctx context.Context, token string) ([]PortalMenuGroup, error) {
	var result envelope[[]PortalMenuGroup]
	err := c.request(ctx, http.MethodGet, "api/v1/portal/menus", token, nil, &result)
	return result.Data, err
}

// Notifications 获取当前用户的通知摘要和列表。
func (c *Client) Notifications(ctx context.Context, token string, unreadOnly bool, category string) (NotificationPage, error) {
	status := "all"
	if unreadOnly {
		status = "unread"
	}
	query := url.Values{"status": {status}, "pageNum": {"1"}, "pageSize": {"30"}}
	if category != "" {
		query.Set("category", category)
	}
	var result envelope[NotificationPage]
	err := c.request(ctx, http.MethodGet, "api/v1/notifications?"+query.Encode(), token, nil, &result)
	return result.Data, err
}

// SubscribeNotifications 消费用户级 SSE 摘要流，直到上下文取消或连接断开。
func (c *Client) SubscribeNotifications(ctx context.Context, token string, onSummary func(NotificationSummary)) error {
	u := c.base().ResolveReference(&url.URL{Path: "api/v1/notifications/stream"})
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return fmt.Errorf("创建通知订阅失败: %w", err)
	}
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Authorization", "Bearer "+token)
	c.applyCampusHeader(req)
	streamClient := *c.http
	streamClient.Timeout = 0
	resp, err := streamClient.Do(req)
	if err != nil {
		return fmt.Errorf("通知实时连接失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return ErrUnauthorized
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("通知实时连接失败（%d）", resp.StatusCode)
	}
	if !strings.Contains(resp.Header.Get("Content-Type"), "text/event-stream") {
		return fmt.Errorf("通知实时连接返回了无效数据")
	}
	// SSE 是无限流；只限制单行/单事件大小，不能用总响应体上限截断长连接。
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 4096), 256<<10)
	event, data := "", ""
	dispatch := func() error {
		if event != "notification-summary" || data == "" {
			event, data = "", ""
			return nil
		}
		var summary NotificationSummary
		if err := json.Unmarshal([]byte(data), &summary); err != nil {
			return fmt.Errorf("通知实时连接返回了无效数据")
		}
		onSummary(summary)
		event, data = "", ""
		return nil
	}
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case line == "":
			if err := dispatch(); err != nil {
				return err
			}
		case strings.HasPrefix(line, "event:"):
			event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		case strings.HasPrefix(line, "data:"):
			data += strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("通知实时连接中断: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return fmt.Errorf("通知实时连接已断开")
}

func (c *Client) MarkNotificationRead(ctx context.Context, token string, id int64) error {
	var result envelope[json.RawMessage]
	return c.request(ctx, http.MethodPut, fmt.Sprintf("api/v1/notifications/%d/read", id), token, nil, &result)
}

func (c *Client) MarkAllNotificationsRead(ctx context.Context, token string) error {
	var result envelope[json.RawMessage]
	return c.request(ctx, http.MethodPut, "api/v1/notifications/read-all", token, nil, &result)
}

// UpdateProfile 更新当前账户资料并返回服务端规范化后的用户字段。
func (c *Client) UpdateProfile(ctx context.Context, token, realName, phone, email string) (User, error) {
	var result envelope[User]
	err := c.request(ctx, http.MethodPut, "api/v1/auth/profile", token, map[string]string{
		"realName": strings.TrimSpace(realName), "phonenumber": strings.TrimSpace(phone), "email": strings.TrimSpace(email),
	}, &result)
	return result.Data, err
}

// ChangePassword 修改当前账户密码；密码只存在于请求生命周期中。
func (c *Client) ChangePassword(ctx context.Context, token, currentPassword, newPassword string) error {
	var result envelope[json.RawMessage]
	return c.request(ctx, http.MethodPut, "api/v1/auth/password", token, map[string]string{
		"currentPassword": currentPassword, "newPassword": newPassword,
	}, &result)
}

// ResolveURL 将平台内相对路径解析为绝对 URL。
func (c *Client) ResolveURL(path string) (string, error) {
	reference, err := url.Parse(strings.TrimSpace(path))
	if err != nil {
		return "", fmt.Errorf("平台菜单地址无效")
	}
	resolved := c.base().ResolveReference(reference)
	if resolved.Scheme != "http" && resolved.Scheme != "https" {
		return "", fmt.Errorf("平台菜单地址无效")
	}
	return resolved.String(), nil
}

// Logout 吊销当前访问令牌。
func (c *Client) Logout(ctx context.Context, token string) error {
	var result envelope[json.RawMessage]
	return c.request(ctx, http.MethodPost, "api/v1/auth/logout", token, nil, &result)
}
