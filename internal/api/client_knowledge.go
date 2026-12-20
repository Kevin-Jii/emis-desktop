package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
)

// ListKnowledgeDictionary 分页查询手术或疾病字典，查询参数使用 q、status、page 和 pageSize。
func (c *Client) ListKnowledgeDictionary(ctx context.Context, token, resource string, projectID int64, query KnowledgeDictionaryQuery) (KnowledgeDictionaryPage, error) {
	resource, err := knowledgeDictionaryAPIResource(resource)
	if err != nil {
		return KnowledgeDictionaryPage{}, err
	}
	values := url.Values{}
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		values.Set("q", keyword)
	}
	if status := strings.TrimSpace(query.Status); status != "" {
		values.Set("status", status)
	}
	if query.Page > 0 {
		values.Set("page", strconv.Itoa(query.Page))
	}
	if query.PageSize > 0 {
		values.Set("pageSize", strconv.Itoa(query.PageSize))
	}
	path := fmt.Sprintf("api/v1/projects/%d/%s", projectID, resource)
	if encoded := values.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var result envelope[KnowledgeDictionaryPage]
	err = c.request(ctx, http.MethodGet, path, token, nil, &result)
	return result.Data, err
}

// CreateKnowledgeDictionaryEntry 新增手术或疾病字典条目。
func (c *Client) CreateKnowledgeDictionaryEntry(ctx context.Context, token, resource string, projectID int64, input KnowledgeDictionaryMutation) (KnowledgeDictionaryEntry, error) {
	resource, err := knowledgeDictionaryAPIResource(resource)
	if err != nil {
		return KnowledgeDictionaryEntry{}, err
	}
	var result envelope[KnowledgeDictionaryEntry]
	err = c.request(ctx, http.MethodPost, fmt.Sprintf("api/v1/projects/%d/%s", projectID, resource), token, input, &result)
	return result.Data, err
}

// GetKnowledgeDictionaryEntry 按条目 ID 查询手术或疾病字典条目。
func (c *Client) GetKnowledgeDictionaryEntry(ctx context.Context, token, resource string, projectID, entryID int64) (KnowledgeDictionaryEntry, error) {
	resource, err := knowledgeDictionaryAPIResource(resource)
	if err != nil {
		return KnowledgeDictionaryEntry{}, err
	}
	var result envelope[KnowledgeDictionaryEntry]
	err = c.request(ctx, http.MethodGet, fmt.Sprintf("api/v1/projects/%d/%s/%d", projectID, resource, entryID), token, nil, &result)
	return result.Data, err
}

// UpdateKnowledgeDictionaryEntry 更新手术或疾病字典条目，必须携带有效 version。
func (c *Client) UpdateKnowledgeDictionaryEntry(ctx context.Context, token, resource string, projectID, entryID int64, input KnowledgeDictionaryMutation) (KnowledgeDictionaryEntry, error) {
	resource, err := knowledgeDictionaryAPIResource(resource)
	if err != nil {
		return KnowledgeDictionaryEntry{}, err
	}
	var result envelope[KnowledgeDictionaryEntry]
	err = c.request(ctx, http.MethodPut, fmt.Sprintf("api/v1/projects/%d/%s/%d", projectID, resource, entryID), token, input, &result)
	return result.Data, err
}

// DeleteKnowledgeDictionaryEntry 删除手术或疾病字典条目。
func (c *Client) DeleteKnowledgeDictionaryEntry(ctx context.Context, token, resource string, projectID, entryID int64) error {
	resource, err := knowledgeDictionaryAPIResource(resource)
	if err != nil {
		return err
	}
	var result envelope[json.RawMessage]
	return c.request(ctx, http.MethodDelete, fmt.Sprintf("api/v1/projects/%d/%s/%d", projectID, resource, entryID), token, nil, &result)
}

// ImportKnowledgeDictionary 上传一个 XLSX 文件导入字典条目，表单字段名为 file。
func (c *Client) ImportKnowledgeDictionary(ctx context.Context, token, resource string, projectID int64, filename string, data []byte) (KnowledgeDictionaryImportResult, error) {
	resource, err := knowledgeDictionaryAPIResource(resource)
	if err != nil {
		return KnowledgeDictionaryImportResult{}, err
	}
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, strings.ReplaceAll(filepath.Base(filename), `"`, "")))
	header.Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	part, err := writer.CreatePart(header)
	if err != nil {
		return KnowledgeDictionaryImportResult{}, fmt.Errorf("编码导入文件失败: %w", err)
	}
	if _, err := part.Write(data); err != nil {
		return KnowledgeDictionaryImportResult{}, fmt.Errorf("编码导入文件失败: %w", err)
	}
	if err := writer.Close(); err != nil {
		return KnowledgeDictionaryImportResult{}, fmt.Errorf("编码导入文件失败: %w", err)
	}
	var result envelope[KnowledgeDictionaryImportResult]
	err = c.requestMultipart(ctx, http.MethodPost, fmt.Sprintf("api/v1/projects/%d/%s/import", projectID, resource), token, writer.FormDataContentType(), body, &result)
	return result.Data, err
}

// ExportKnowledgeDictionary 下载手术或疾病字典 Excel。
func (c *Client) ExportKnowledgeDictionary(ctx context.Context, token, resource string, projectID int64) (string, []byte, error) {
	resource, err := knowledgeDictionaryAPIResource(resource)
	if err != nil {
		return "", nil, err
	}
	return c.requestDownload(ctx, http.MethodGet, fmt.Sprintf("api/v1/projects/%d/%s/export", projectID, resource), token)
}

func knowledgeDictionaryAPIResource(resource string) (string, error) {
	switch strings.Trim(strings.TrimSpace(resource), "/") {
	case "surgery-dictionary", "disease-dictionary":
		return strings.Trim(strings.TrimSpace(resource), "/"), nil
	default:
		return "", fmt.Errorf("字典类型无效")
	}
}

// KnowledgeBaseWorkspace 加载知识库管理页的目录、部门、字典类型和权限。
func (c *Client) KnowledgeBaseWorkspace(ctx context.Context, token string, projectID, departmentID int64) (KnowledgeBaseWorkspace, error) {
	path := fmt.Sprintf("api/v1/projects/%d/knowledge-base/management", projectID)
	if departmentID > 0 {
		path += "?departmentId=" + strconv.FormatInt(departmentID, 10)
	}
	var result envelope[KnowledgeBaseWorkspace]
	err := c.request(ctx, http.MethodGet, path, token, nil, &result)
	return result.Data, err
}

// ListKnowledgeBaseLibraries 列出项目下全部知识库目录，含停用项。
func (c *Client) ListKnowledgeBaseLibraries(ctx context.Context, token string, projectID int64) (KnowledgeBaseWorkspace, error) {
	var result envelope[KnowledgeBaseWorkspace]
	err := c.request(ctx, http.MethodGet, fmt.Sprintf("api/v1/projects/%d/knowledge-base/management/libraries", projectID), token, nil, &result)
	return result.Data, err
}

// CreateKnowledgeBase 创建知识库目录。
func (c *Client) CreateKnowledgeBase(ctx context.Context, token string, projectID int64, input KnowledgeBase) (KnowledgeBase, error) {
	var result envelope[KnowledgeBase]
	err := c.request(ctx, http.MethodPost, fmt.Sprintf("api/v1/projects/%d/knowledge-base/management/libraries", projectID), token, input, &result)
	return result.Data, err
}

// GetKnowledgeBase 按 ID 查询知识库目录。
func (c *Client) GetKnowledgeBase(ctx context.Context, token string, projectID, knowledgeBaseID int64) (KnowledgeBase, error) {
	var result envelope[KnowledgeBase]
	err := c.request(ctx, http.MethodGet, fmt.Sprintf("api/v1/projects/%d/knowledge-base/management/libraries/%d", projectID, knowledgeBaseID), token, nil, &result)
	return result.Data, err
}

// UpdateKnowledgeBase 更新知识库目录，必须携带有效 version。
func (c *Client) UpdateKnowledgeBase(ctx context.Context, token string, projectID int64, input KnowledgeBase) (KnowledgeBase, error) {
	var result envelope[KnowledgeBase]
	err := c.request(ctx, http.MethodPut, fmt.Sprintf("api/v1/projects/%d/knowledge-base/management/libraries/%d", projectID, input.ID), token, input, &result)
	return result.Data, err
}

// DeleteKnowledgeBase 删除知识库目录。
func (c *Client) DeleteKnowledgeBase(ctx context.Context, token string, projectID, knowledgeBaseID int64) error {
	var result envelope[json.RawMessage]
	return c.request(ctx, http.MethodDelete, fmt.Sprintf("api/v1/projects/%d/knowledge-base/management/libraries/%d", projectID, knowledgeBaseID), token, nil, &result)
}

// ListKnowledgeBaseNodes 列出指定知识库的全部节点，含停用项和选项。
func (c *Client) ListKnowledgeBaseNodes(ctx context.Context, token string, projectID, knowledgeBaseID int64) (KnowledgeBaseNodes, error) {
	var result envelope[KnowledgeBaseNodes]
	err := c.request(ctx, http.MethodGet, fmt.Sprintf("api/v1/projects/%d/knowledge-base/management/libraries/%d/nodes", projectID, knowledgeBaseID), token, nil, &result)
	return result.Data, err
}

// CreateKnowledgeBaseNode 创建知识库节点。
func (c *Client) CreateKnowledgeBaseNode(ctx context.Context, token string, projectID, knowledgeBaseID int64, input KnowledgeBaseNodeMutation) (KnowledgeBaseNode, error) {
	var result envelope[KnowledgeBaseNode]
	err := c.request(ctx, http.MethodPost, fmt.Sprintf("api/v1/projects/%d/knowledge-base/management/libraries/%d/nodes", projectID, knowledgeBaseID), token, input, &result)
	return result.Data, err
}

// GetKnowledgeBaseNode 按 ID 查询知识库节点；选项超过页面编辑上限时可能被省略。
func (c *Client) GetKnowledgeBaseNode(ctx context.Context, token string, projectID, knowledgeBaseID, nodeID int64) (KnowledgeBaseNode, error) {
	var result envelope[KnowledgeBaseNode]
	err := c.request(ctx, http.MethodGet, fmt.Sprintf("api/v1/projects/%d/knowledge-base/management/libraries/%d/nodes/%d", projectID, knowledgeBaseID, nodeID), token, nil, &result)
	return result.Data, err
}

// UpdateKnowledgeBaseNode 更新知识库节点，必须携带有效 version。选项随 Options 字段提交。
func (c *Client) UpdateKnowledgeBaseNode(ctx context.Context, token string, projectID, knowledgeBaseID, nodeID int64, input KnowledgeBaseNodeMutation) (KnowledgeBaseNode, error) {
	var result envelope[KnowledgeBaseNode]
	err := c.request(ctx, http.MethodPut, fmt.Sprintf("api/v1/projects/%d/knowledge-base/management/libraries/%d/nodes/%d", projectID, knowledgeBaseID, nodeID), token, input, &result)
	return result.Data, err
}

// DeleteKnowledgeBaseNode 删除知识库节点。
func (c *Client) DeleteKnowledgeBaseNode(ctx context.Context, token string, projectID, knowledgeBaseID, nodeID int64) error {
	var result envelope[json.RawMessage]
	return c.request(ctx, http.MethodDelete, fmt.Sprintf("api/v1/projects/%d/knowledge-base/management/libraries/%d/nodes/%d", projectID, knowledgeBaseID, nodeID), token, nil, &result)
}

// KnowledgeBaseDepartmentGrants 读取某部门已授权的知识库 ID。
func (c *Client) KnowledgeBaseDepartmentGrants(ctx context.Context, token string, projectID, departmentID int64) (KnowledgeBaseDepartmentGrants, error) {
	var result envelope[KnowledgeBaseDepartmentGrants]
	err := c.request(ctx, http.MethodGet, fmt.Sprintf("api/v1/projects/%d/knowledge-base/management/departments/%d/permissions", projectID, departmentID), token, nil, &result)
	return result.Data, err
}

// SetKnowledgeBaseDepartmentGrants 保存某部门可使用的知识库。
func (c *Client) SetKnowledgeBaseDepartmentGrants(ctx context.Context, token string, projectID, departmentID int64, knowledgeBaseIDs []int64) (KnowledgeBaseDepartmentGrants, error) {
	var result envelope[KnowledgeBaseDepartmentGrants]
	err := c.request(ctx, http.MethodPut, fmt.Sprintf("api/v1/projects/%d/knowledge-base/management/departments/%d/permissions", projectID, departmentID), token, map[string]any{"knowledgeBaseIds": knowledgeBaseIDs}, &result)
	return result.Data, err
}

// ImportKnowledgeBase 上传一个或多个 XLSX 文件导入知识库或节点选项，表单字段名为 file。
func (c *Client) ImportKnowledgeBase(ctx context.Context, token string, projectID, knowledgeBaseID, nodeID int64, filename string, data []byte) (KnowledgeBaseImportResult, error) {
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)
	if knowledgeBaseID > 0 {
		_ = writer.WriteField("knowledgeBaseId", strconv.FormatInt(knowledgeBaseID, 10))
	}
	if nodeID > 0 {
		_ = writer.WriteField("nodeId", strconv.FormatInt(nodeID, 10))
	}
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, strings.ReplaceAll(filepath.Base(filename), `"`, "")))
	header.Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	part, err := writer.CreatePart(header)
	if err != nil {
		return KnowledgeBaseImportResult{}, fmt.Errorf("编码导入文件失败: %w", err)
	}
	if _, err := part.Write(data); err != nil {
		return KnowledgeBaseImportResult{}, fmt.Errorf("编码导入文件失败: %w", err)
	}
	if err := writer.Close(); err != nil {
		return KnowledgeBaseImportResult{}, fmt.Errorf("编码导入文件失败: %w", err)
	}
	var result envelope[KnowledgeBaseImportResult]
	err = c.requestMultipart(ctx, http.MethodPost, fmt.Sprintf("api/v1/projects/%d/knowledge-base/management/import", projectID), token, writer.FormDataContentType(), body, &result)
	return result.Data, err
}

// ExportKnowledgeBase 导出知识库目录 Excel。
func (c *Client) ExportKnowledgeBase(ctx context.Context, token string, projectID, knowledgeBaseID int64) (string, []byte, error) {
	return c.requestDownload(ctx, http.MethodGet, fmt.Sprintf("api/v1/projects/%d/knowledge-base/management/libraries/%d/export", projectID, knowledgeBaseID), token)
}

// ExportKnowledgeBaseNodeOptions 导出知识库节点选项 Excel。
func (c *Client) ExportKnowledgeBaseNodeOptions(ctx context.Context, token string, projectID, knowledgeBaseID, nodeID int64) (string, []byte, error) {
	return c.requestDownload(ctx, http.MethodGet, fmt.Sprintf("api/v1/projects/%d/knowledge-base/management/libraries/%d/nodes/%d/options/export", projectID, knowledgeBaseID, nodeID), token)
}
