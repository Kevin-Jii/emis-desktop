package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
)

func (c *Client) requestPlatformFileBody(ctx context.Context, method, path, token, uploadToken, contentType string, body io.Reader, size int64, headers map[string]string, target responseEnvelope) error {
	reference, err := url.Parse(path)
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base().ResolveReference(reference).String(), body)
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if contentType != "" && body != nil {
		req.Header.Set("Content-Type", contentType)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
		c.applyCampusHeader(req)
	}
	if uploadToken = strings.TrimSpace(uploadToken); uploadToken != "" {
		req.Header.Set("X-Upload-Token", uploadToken)
	}
	for key, value := range headers {
		if key == "" || strings.TrimSpace(value) == "" {
			continue
		}
		req.Header.Set(key, value)
	}
	if size > 0 {
		req.ContentLength = size
	}
	return c.doJSON(req, target, maxResponseBytes)
}

func (c *Client) requestBinary(ctx context.Context, method, path, token string) (string, []byte, error) {
	reference, err := url.Parse(path)
	if err != nil {
		return "", nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base().ResolveReference(reference).String(), nil)
	if err != nil {
		return "", nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Accept", "application/octet-stream, application/json, */*")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
		c.applyCampusHeader(req)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return "", nil, fmt.Errorf("无法连接身份认证平台: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxDownloadBytes+1))
	if err != nil {
		return "", nil, fmt.Errorf("读取平台响应失败: %w", err)
	}
	if len(data) > maxDownloadBytes {
		return "", nil, fmt.Errorf("平台响应超过大小限制")
	}
	contentType := resp.Header.Get("Content-Type")
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || strings.Contains(contentType, "application/json") {
		var result envelope[json.RawMessage]
		if err := json.Unmarshal(data, &result); err != nil {
			var fileError platformFileDataEnvelope[json.RawMessage]
			if json.Unmarshal(data, &fileError) == nil {
				if resp.StatusCode < 200 || resp.StatusCode >= 300 {
					message := strings.TrimSpace(fileError.responseMessage())
					if message == "" {
						message = fmt.Sprintf("平台请求失败（%d）", resp.StatusCode)
					}
					return "", nil, &Error{Status: resp.StatusCode, Message: message}
				}
			}
			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				return "", nil, fmt.Errorf("平台请求失败（%d）", resp.StatusCode)
			}
			return "", nil, fmt.Errorf("平台返回了无效数据")
		}
		if err := interpretResponse(resp.StatusCode, &result); err != nil {
			return "", nil, err
		}
		if strings.Contains(contentType, "application/json") && (resp.StatusCode < 200 || resp.StatusCode >= 300) {
			return "", nil, interpretResponse(resp.StatusCode, &result)
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return "", nil, interpretResponse(resp.StatusCode, &result)
		}
		if strings.Contains(contentType, "application/json") && result.Code != 0 && result.Code != http.StatusOK {
			return "", nil, interpretResponse(resp.StatusCode, &result)
		}
		if strings.Contains(contentType, "application/json") && (result.Code == http.StatusOK || result.Code == 0) && len(result.Data) == 0 {
			return filenameFromDisposition(resp.Header.Get("Content-Disposition")), data, nil
		}
	}
	return filenameFromDisposition(resp.Header.Get("Content-Disposition")), data, nil
}

func (c *Client) request(ctx context.Context, method, path, token string, body any, target responseEnvelope) error {
	var source io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("编码请求失败: %w", err)
		}
		source = bytes.NewReader(encoded)
	}
	reference, err := url.Parse(path)
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}
	u := c.base().ResolveReference(reference)
	req, err := http.NewRequestWithContext(ctx, method, u.String(), source)
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
		c.applyCampusHeader(req)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("无法连接身份认证平台: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return fmt.Errorf("读取平台响应失败: %w", err)
	}
	if len(data) > maxResponseBytes {
		return fmt.Errorf("平台响应超过大小限制")
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("平台返回了无效数据")
	}
	if resp.StatusCode == http.StatusUnauthorized || target.responseCode() == http.StatusUnauthorized {
		return ErrUnauthorized
	}
	if resp.StatusCode == http.StatusForbidden || target.responseCode() == http.StatusForbidden {
		return ErrForbidden
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || target.responseCode() != http.StatusOK {
		message := strings.TrimSpace(target.responseMessage())
		if message == "" || strings.EqualFold(message, "success") {
			message = fmt.Sprintf("平台请求失败（%d）", resp.StatusCode)
		}
		return &Error{Status: resp.StatusCode, Code: target.responseCode(), Message: message}
	}
	return nil
}

type adminRowsEnvelope struct {
	Code    int              `json:"code"`
	Message string           `json:"message"`
	Data    []map[string]any `json:"data"`
	Total   int              `json:"total"`
}

func (e *adminRowsEnvelope) responseCode() int       { return e.Code }
func (e *adminRowsEnvelope) responseMessage() string { return e.Message }

type responseEnvelope interface {
	responseCode() int
	responseMessage() string
}

type envelope[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

func (e *envelope[T]) responseCode() int       { return e.Code }
func (e *envelope[T]) responseMessage() string { return e.Message }

// Error 是服务端返回且可直接展示给用户的业务错误。
type Error struct {
	Status  int
	Code    int
	Message string
}

func (e *Error) Error() string { return e.Message }

func (c *Client) requestMultipart(ctx context.Context, method, path, token, contentType string, body io.Reader, target responseEnvelope) error {
	reference, err := url.Parse(path)
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base().ResolveReference(reference).String(), body)
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", contentType)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
		c.applyCampusHeader(req)
	}
	return c.doJSON(req, target, maxResponseBytes)
}

func (c *Client) requestDownload(ctx context.Context, method, path, token string) (string, []byte, error) {
	reference, err := url.Parse(path)
	if err != nil {
		return "", nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base().ResolveReference(reference).String(), nil)
	if err != nil {
		return "", nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet, application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
		c.applyCampusHeader(req)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return "", nil, fmt.Errorf("无法连接身份认证平台: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxDownloadBytes+1))
	if err != nil {
		return "", nil, fmt.Errorf("读取平台响应失败: %w", err)
	}
	if len(data) > maxDownloadBytes {
		return "", nil, fmt.Errorf("平台响应超过大小限制")
	}
	contentType := resp.Header.Get("Content-Type")
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || strings.Contains(contentType, "application/json") {
		var result envelope[json.RawMessage]
		if err := json.Unmarshal(data, &result); err != nil {
			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				return "", nil, fmt.Errorf("平台请求失败（%d）", resp.StatusCode)
			}
			return "", nil, fmt.Errorf("平台返回了无效数据")
		}
		if err := interpretResponse(resp.StatusCode, &result); err != nil {
			return "", nil, err
		}
	}
	return filenameFromDisposition(resp.Header.Get("Content-Disposition")), data, nil
}

func (c *Client) doJSON(req *http.Request, target responseEnvelope, limit int) error {
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("无法连接身份认证平台: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, int64(limit)+1))
	if err != nil {
		return fmt.Errorf("读取平台响应失败: %w", err)
	}
	if len(data) > limit {
		return fmt.Errorf("平台响应超过大小限制")
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("平台返回了无效数据")
	}
	return interpretResponse(resp.StatusCode, target)
}

func interpretResponse(status int, target responseEnvelope) error {
	if status == http.StatusUnauthorized || target.responseCode() == http.StatusUnauthorized {
		return ErrUnauthorized
	}
	if status == http.StatusForbidden || target.responseCode() == http.StatusForbidden {
		return ErrForbidden
	}
	if status < 200 || status >= 300 || target.responseCode() != http.StatusOK {
		message := strings.TrimSpace(target.responseMessage())
		if message == "" || strings.EqualFold(message, "success") {
			message = fmt.Sprintf("平台请求失败（%d）", status)
		}
		return &Error{Status: status, Code: target.responseCode(), Message: message}
	}
	return nil
}

func filenameFromDisposition(header string) string {
	header = strings.TrimSpace(header)
	if header == "" {
		return ""
	}
	_, params, err := mime.ParseMediaType("attachment; " + strings.TrimPrefix(strings.TrimSpace(header), "attachment;"))
	if err != nil {
		_, params, err = mime.ParseMediaType(header)
	}
	if err == nil {
		if name := strings.TrimSpace(params["filename*"]); name != "" {
			return name
		}
		if name := strings.TrimSpace(params["filename"]); name != "" {
			return name
		}
	}
	return ""
}
