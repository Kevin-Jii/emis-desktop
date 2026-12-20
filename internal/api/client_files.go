package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ListPlatformFiles 分页查询项目文件，支持文件名关键词、状态和用途筛选。
func (c *Client) ListPlatformFiles(ctx context.Context, token string, projectID int64, query PlatformFileQuery) (PlatformFilePage, error) {
	values := url.Values{}
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		values.Set("q", keyword)
	}
	if status := strings.TrimSpace(query.Status); status != "" {
		values.Set("status", status)
	}
	if purpose := strings.TrimSpace(query.Purpose); purpose != "" {
		values.Set("purpose", purpose)
	}
	if query.Page > 0 {
		values.Set("page", strconv.Itoa(query.Page))
	}
	if query.PageSize > 0 {
		values.Set("pageSize", strconv.Itoa(query.PageSize))
	}
	path := fmt.Sprintf("api/v1/projects/%d/files", projectID)
	if encoded := values.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var result envelope[PlatformFilePage]
	err := c.request(ctx, http.MethodGet, path, token, nil, &result)
	return result.Data, err
}

// CreatePlatformFileIntent 创建文件上传意图。响应中的 uploadToken 只应在上传流程内部使用。
func (c *Client) CreatePlatformFileIntent(ctx context.Context, token string, projectID int64, input PlatformFileIntentInput) (PlatformFileIntent, error) {
	var result platformFileDataEnvelope[PlatformFileIntent]
	err := c.requestPlatformFile(ctx, http.MethodPost, fmt.Sprintf("api/v1/projects/%d/files/upload-intents", projectID), token, input, nil, &result)
	return result.Data, err
}

// UploadProgress 是上传进度回调：sent 为已发送字节，total 为总字节。
// 回调在请求 goroutine 中调用，调用方需自行切回 UI 线程。
type UploadProgress func(sent, total int64)

type progressReader struct {
	reader   io.Reader
	total    int64
	sent     int64
	progress UploadProgress
}

func (r *progressReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	if n > 0 {
		r.sent += int64(n)
		if r.progress != nil {
			r.progress(r.sent, r.total)
		}
	}
	return n, err
}

// UploadPlatformFileContent 使用上传令牌写入文件内容，progress 可为 nil。
// token 通过请求头传递，不得写入日志。
func (c *Client) UploadPlatformFileContent(ctx context.Context, token, uploadToken string, projectID, fileID int64, body io.Reader, size int64, progress UploadProgress) (PlatformFile, error) {
	var result platformFileDataEnvelope[PlatformFile]
	if progress != nil && body != nil {
		body = &progressReader{reader: body, total: size, progress: progress}
	}
	err := c.requestPlatformFileBody(ctx, http.MethodPut, fmt.Sprintf("api/v1/projects/%d/files/%d/content", projectID, fileID), token, uploadToken, "application/octet-stream", body, size, nil, &result)
	return result.Data, err
}

// CompletePlatformFile 完成文件上传。
func (c *Client) CompletePlatformFile(ctx context.Context, token, uploadToken string, projectID, fileID int64, checksum string) (PlatformFile, error) {
	var result platformFileDataEnvelope[PlatformFile]
	err := c.requestPlatformFile(ctx, http.MethodPost, fmt.Sprintf("api/v1/projects/%d/files/%d/complete", projectID, fileID), token, map[string]string{"sha256": checksum}, map[string]string{"X-Upload-Token": uploadToken}, &result)
	return result.Data, err
}

// DownloadPlatformFile 下载已完成的平台文件。
func (c *Client) DownloadPlatformFile(ctx context.Context, token string, projectID, fileID int64) (string, []byte, error) {
	return c.requestBinary(ctx, http.MethodGet, fmt.Sprintf("api/v1/projects/%d/files/%d/download", projectID, fileID), token)
}

// QuarantinePlatformFile 隔离文件，必须通过 If-Match 提交当前 version。
func (c *Client) QuarantinePlatformFile(ctx context.Context, token string, projectID, fileID, version int64) (PlatformFile, error) {
	var result platformFileDataEnvelope[PlatformFile]
	err := c.requestPlatformFile(ctx, http.MethodDelete, fmt.Sprintf("api/v1/projects/%d/files/%d", projectID, fileID), token, nil, map[string]string{"If-Match": strconv.FormatInt(version, 10)}, &result)
	return result.Data, err
}

type platformFileDataEnvelope[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data"`
	Error   *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func (e *platformFileDataEnvelope[T]) responseCode() int {
	if e.Error != nil && strings.TrimSpace(e.Error.Code) != "" && e.Code == 0 {
		return 0
	}
	if e.Code != 0 {
		return e.Code
	}
	return http.StatusOK
}

func (e *platformFileDataEnvelope[T]) responseMessage() string {
	if e.Error != nil && strings.TrimSpace(e.Error.Message) != "" {
		return e.Error.Message
	}
	return e.Message
}

func (c *Client) requestPlatformFile(ctx context.Context, method, path, token string, body any, headers map[string]string, target responseEnvelope) error {
	var source io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("编码请求失败: %w", err)
		}
		source = bytes.NewReader(encoded)
	}
	uploadToken := ""
	if headers != nil {
		uploadToken = headers["X-Upload-Token"]
	}
	return c.requestPlatformFileBody(ctx, method, path, token, uploadToken, "application/json", source, 0, headers, target)
}
