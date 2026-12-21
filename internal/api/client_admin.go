package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func (c *Client) AdminResources(ctx context.Context, token string) ([]AdminResource, error) {
	var result envelope[[]AdminResource]
	err := c.request(ctx, http.MethodGet, "api/v1/admin/resources", token, nil, &result)
	return result.Data, err
}

func (c *Client) AdminRows(ctx context.Context, token, resource string, projectID int64) (AdminRows, error) {
	if !validAdminResource(resource) {
		return AdminRows{}, fmt.Errorf("管理资源无效")
	}
	query := url.Values{}
	if projectID > 0 {
		query.Set("project_id", fmt.Sprint(projectID))
	}
	path := "api/v1/admin/" + resource
	if encoded := query.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var result adminRowsEnvelope
	err := c.request(ctx, http.MethodGet, path, token, nil, &result)
	return AdminRows{Rows: result.Data, Total: result.Total}, err
}

func (c *Client) UserAdminOptions(ctx context.Context, token string, projectID int64) (UserAdminOptions, error) {
	if projectID <= 0 {
		return UserAdminOptions{}, fmt.Errorf("项目 ID 无效")
	}
	var result envelope[UserAdminOptions]
	err := c.request(ctx, http.MethodGet, fmt.Sprintf("api/v1/admin/users/options?project_id=%d", projectID), token, nil, &result)
	return result.Data, err
}

func (c *Client) DepartmentAdminOptions(ctx context.Context, token string, projectID int64) (DepartmentAdminOptions, error) {
	if projectID <= 0 {
		return DepartmentAdminOptions{}, fmt.Errorf("项目 ID 无效")
	}
	var result envelope[DepartmentAdminOptions]
	err := c.request(ctx, http.MethodGet, fmt.Sprintf("api/v1/admin/departments/options?project_id=%d", projectID), token, nil, &result)
	return result.Data, err
}

func (c *Client) ProjectMenuAdminOptions(ctx context.Context, token string, projectID int64) (ProjectMenuAdminOptions, error) {
	if projectID <= 0 {
		return ProjectMenuAdminOptions{}, fmt.Errorf("项目 ID 无效")
	}
	var result envelope[ProjectMenuAdminOptions]
	err := c.request(ctx, http.MethodGet, fmt.Sprintf("api/v1/projects/%d/menus/options", projectID), token, nil, &result)
	return result.Data, err
}

func (c *Client) CreateProjectMenu(ctx context.Context, token string, projectID int64, menu ProjectMenu) (ProjectMenu, error) {
	if projectID <= 0 {
		return ProjectMenu{}, fmt.Errorf("项目 ID 无效")
	}
	// 适用院区空集必须显式发 []（全部院区适用），不能发 null。
	if menu.CampusIDs == nil {
		menu.CampusIDs = []int64{}
	}
	// 布局未选时按标准页面提交，payload 始终带 layout。
	if menu.Layout == "" {
		menu.Layout = MenuLayoutStandard
	}
	var result envelope[ProjectMenu]
	err := c.request(ctx, http.MethodPost, fmt.Sprintf("api/v1/projects/%d/menus", projectID), token, menu, &result)
	return result.Data, err
}

func (c *Client) UpdateProjectMenu(ctx context.Context, token string, projectID int64, menu ProjectMenu) error {
	if projectID <= 0 || menu.ID <= 0 {
		return fmt.Errorf("项目或菜单 ID 无效")
	}
	// 同 CreateProjectMenu：空集发 [] 才能清除已有院区限定。
	if menu.CampusIDs == nil {
		menu.CampusIDs = []int64{}
	}
	if menu.Layout == "" {
		menu.Layout = MenuLayoutStandard
	}
	var result envelope[json.RawMessage]
	return c.request(ctx, http.MethodPut, fmt.Sprintf("api/v1/projects/%d/menus/%d", projectID, menu.ID), token, menu, &result)
}

func (c *Client) DeleteProjectMenu(ctx context.Context, token string, projectID, menuID int64) error {
	if projectID <= 0 || menuID <= 0 {
		return fmt.Errorf("项目或菜单 ID 无效")
	}
	var result envelope[json.RawMessage]
	return c.request(ctx, http.MethodDelete, fmt.Sprintf("api/v1/projects/%d/menus/%d", projectID, menuID), token, nil, &result)
}

func (c *Client) BusinessApplicationAdminOptions(ctx context.Context, token string, projectID int64) (BusinessApplicationAdminOptions, error) {
	if projectID <= 0 {
		return BusinessApplicationAdminOptions{}, fmt.Errorf("项目 ID 无效")
	}
	var result envelope[BusinessApplicationAdminOptions]
	err := c.request(ctx, http.MethodGet, fmt.Sprintf("api/v1/projects/%d/application-center/applications/options", projectID), token, nil, &result)
	return result.Data, err
}

func (c *Client) CreateBusinessApplication(ctx context.Context, token string, projectID int64, application BusinessApplication) (BusinessApplication, error) {
	if projectID <= 0 {
		return BusinessApplication{}, fmt.Errorf("项目 ID 无效")
	}
	var result envelope[BusinessApplication]
	err := c.request(ctx, http.MethodPost, fmt.Sprintf("api/v1/projects/%d/application-center/applications", projectID), token, application, &result)
	return result.Data, err
}

func (c *Client) UpdateBusinessApplication(ctx context.Context, token string, projectID int64, application BusinessApplication) (BusinessApplication, error) {
	if projectID <= 0 || application.ID <= 0 {
		return BusinessApplication{}, fmt.Errorf("项目或应用 ID 无效")
	}
	var result envelope[BusinessApplication]
	err := c.request(ctx, http.MethodPut, fmt.Sprintf("api/v1/projects/%d/application-center/applications/%d", projectID, application.ID), token, application, &result)
	return result.Data, err
}

func (c *Client) DeleteBusinessApplication(ctx context.Context, token string, projectID, applicationID int64) error {
	if projectID <= 0 || applicationID <= 0 {
		return fmt.Errorf("项目或应用 ID 无效")
	}
	var result envelope[json.RawMessage]
	return c.request(ctx, http.MethodDelete, fmt.Sprintf("api/v1/projects/%d/application-center/applications/%d", projectID, applicationID), token, nil, &result)
}

func (c *Client) BusinessApplicationCatalog(ctx context.Context, token string, projectID int64, query string) ([]BusinessApplicationCatalogItem, error) {
	if projectID <= 0 {
		return nil, fmt.Errorf("项目 ID 无效")
	}
	var result envelope[[]BusinessApplicationCatalogItem]
	path := fmt.Sprintf("api/v1/projects/%d/application-center/application-catalog?query=%s", projectID, url.QueryEscape(strings.TrimSpace(query)))
	err := c.request(ctx, http.MethodGet, path, token, nil, &result)
	return result.Data, err
}

func (c *Client) CopyBusinessApplication(ctx context.Context, token string, projectID int64, input BusinessApplicationCopyInput) (BusinessApplication, error) {
	if projectID <= 0 {
		return BusinessApplication{}, fmt.Errorf("项目 ID 无效")
	}
	var result envelope[BusinessApplication]
	err := c.request(ctx, http.MethodPost, fmt.Sprintf("api/v1/projects/%d/application-center/application-copies", projectID), token, input, &result)
	return result.Data, err
}

func (c *Client) ListBusinessApplicationMenus(ctx context.Context, token string, projectID, applicationID int64) ([]BusinessApplicationMenu, error) {
	if projectID <= 0 || applicationID <= 0 {
		return nil, fmt.Errorf("项目或应用 ID 无效")
	}
	var result envelope[[]BusinessApplicationMenu]
	err := c.request(ctx, http.MethodGet, fmt.Sprintf("api/v1/projects/%d/application-center/applications/%d/menus", projectID, applicationID), token, nil, &result)
	return result.Data, err
}

func (c *Client) CreateBusinessApplicationMenu(ctx context.Context, token string, projectID, applicationID int64, menu BusinessApplicationMenu) (BusinessApplicationMenu, error) {
	if projectID <= 0 || applicationID <= 0 {
		return BusinessApplicationMenu{}, fmt.Errorf("项目或应用 ID 无效")
	}
	var result envelope[BusinessApplicationMenu]
	err := c.request(ctx, http.MethodPost, fmt.Sprintf("api/v1/projects/%d/application-center/applications/%d/menus", projectID, applicationID), token, menu, &result)
	return result.Data, err
}

func (c *Client) UpdateBusinessApplicationMenu(ctx context.Context, token string, projectID, applicationID int64, menu BusinessApplicationMenu) (BusinessApplicationMenu, error) {
	if projectID <= 0 || applicationID <= 0 || menu.ID <= 0 {
		return BusinessApplicationMenu{}, fmt.Errorf("项目、应用或菜单 ID 无效")
	}
	var result envelope[BusinessApplicationMenu]
	err := c.request(ctx, http.MethodPut, fmt.Sprintf("api/v1/projects/%d/application-center/applications/%d/menus/%d", projectID, applicationID, menu.ID), token, menu, &result)
	return result.Data, err
}

func (c *Client) DeleteBusinessApplicationMenu(ctx context.Context, token string, projectID, applicationID, menuID int64) error {
	if projectID <= 0 || applicationID <= 0 || menuID <= 0 {
		return fmt.Errorf("项目、应用或菜单 ID 无效")
	}
	var result envelope[map[string]any]
	return c.request(ctx, http.MethodDelete, fmt.Sprintf("api/v1/projects/%d/application-center/applications/%d/menus/%d", projectID, applicationID, menuID), token, nil, &result)
}

func (c *Client) ReorderBusinessApplicationMenus(ctx context.Context, token string, projectID, applicationID int64, input BusinessApplicationMenuReorderInput) error {
	if projectID <= 0 || applicationID <= 0 {
		return fmt.Errorf("项目或应用 ID 无效")
	}
	var result envelope[map[string]any]
	return c.request(ctx, http.MethodPut, fmt.Sprintf("api/v1/projects/%d/application-center/applications/%d/menus/reorder", projectID, applicationID), token, input, &result)
}

func (c *Client) RoleAdminOptions(ctx context.Context, token string, projectID int64) (RoleAdminOptions, error) {
	if projectID <= 0 {
		return RoleAdminOptions{}, fmt.Errorf("项目 ID 无效")
	}
	var result envelope[RoleAdminOptions]
	err := c.request(ctx, http.MethodGet, fmt.Sprintf("api/v1/admin/roles/options?project_id=%d", projectID), token, nil, &result)
	return result.Data, err
}

func (c *Client) RolePolicy(ctx context.Context, token string, projectID, roleID int64) (RolePolicyDetail, error) {
	if projectID <= 0 || roleID <= 0 {
		return RolePolicyDetail{}, fmt.Errorf("项目或角色 ID 无效")
	}
	var result envelope[RolePolicyDetail]
	err := c.request(ctx, http.MethodGet, fmt.Sprintf("api/v1/admin/roles/%d/policy?project_id=%d", roleID, projectID), token, nil, &result)
	return result.Data, err
}

func (c *Client) CreateAdminRow(ctx context.Context, token, resource string, values map[string]string) error {
	if !validAdminResource(resource) {
		return fmt.Errorf("管理资源无效")
	}
	var result envelope[json.RawMessage]
	return c.request(ctx, http.MethodPost, "api/v1/admin/"+resource, token, values, &result)
}

func (c *Client) UpdateAdminRow(ctx context.Context, token, resource string, id int64, values map[string]string) error {
	if !validAdminResource(resource) || id <= 0 {
		return fmt.Errorf("管理资源无效")
	}
	var result envelope[json.RawMessage]
	return c.request(ctx, http.MethodPut, fmt.Sprintf("api/v1/admin/%s/%d", resource, id), token, values, &result)
}

func (c *Client) DeleteAdminRow(ctx context.Context, token, resource string, id, projectID int64) error {
	if !validAdminResource(resource) || id <= 0 {
		return fmt.Errorf("管理资源无效")
	}
	path := fmt.Sprintf("api/v1/admin/%s/%d", resource, id)
	if projectID > 0 {
		path += "?project_id=" + strconv.FormatInt(projectID, 10)
	}
	var result envelope[json.RawMessage]
	return c.request(ctx, http.MethodDelete, path, token, nil, &result)
}

func validAdminResource(resource string) bool {
	switch resource {
	case "campuses", "users", "roles", "departments", "dictionaries", "dictionary-items", "medications", "files", "configs", "logs":
		return true
	default:
		return false
	}
}
