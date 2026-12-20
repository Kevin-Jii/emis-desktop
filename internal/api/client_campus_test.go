package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// 三级模型一期契约：院区目录、bound 项目带 campusId、
// 用户 campusIds/defaultCampusId、菜单 campusIds 空集显式发送。
func TestCampusContract(t *testing.T) {
	var boundQuery, menuBody string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/api/v1/campuses":
			io.WriteString(w, `{"code":200,"message":"success","data":[{"campusId":1,"code":"MAIN","name":"总院","enabled":true},{"campusId":2,"code":"EAST","name":"东院区","enabled":false}]}`)
		case r.URL.Path == "/api/v1/projects":
			boundQuery = r.URL.RawQuery
			io.WriteString(w, `{"code":200,"message":"success","data":[{"id":10,"code":"ER","name":"急诊系统","enabled":true}]}`)
		case r.URL.Path == "/api/v1/auth/me":
			io.WriteString(w, `{"code":200,"message":"success","data":{"userId":1,"userName":"n001","empName":"张护士","campusIds":[1,2],"defaultCampusId":2}}`)
		case strings.HasPrefix(r.URL.Path, "/api/v1/projects/7/menus"):
			body, _ := io.ReadAll(r.Body)
			menuBody = string(body)
			io.WriteString(w, `{"code":200,"message":"success","data":{"menuId":8,"menuName":"患者","campusIds":[1,2]}}`)
		default:
			w.WriteHeader(http.StatusNotFound)
			io.WriteString(w, `{"code":404,"message":"资源不存在"}`)
		}
	}))
	defer server.Close()
	client, err := NewClient(server.URL, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	campuses, err := client.Campuses(ctx, "token")
	if err != nil || len(campuses) != 2 || campuses[0].ID != 1 || campuses[0].Code != "MAIN" || campuses[1].Enabled {
		t.Fatalf("院区目录解析错误: %#v %v", campuses, err)
	}

	if _, err := client.BoundProjects(ctx, "token", 2); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(boundQuery, "bound=1") || !strings.Contains(boundQuery, "campusId=2") {
		t.Fatalf("bound 项目未带 campusId: %q", boundQuery)
	}
	if _, err := client.BoundProjects(ctx, "token", 0); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(boundQuery, "campusId") {
		t.Fatalf("不限院区时不应传 campusId: %q", boundQuery)
	}

	user, err := client.Me(ctx, "token")
	if err != nil || len(user.CampusIDs) != 2 || user.DefaultCampusID != 2 {
		t.Fatalf("用户院区归属解析错误: %#v %v", user, err)
	}

	created, err := client.CreateProjectMenu(ctx, "token", 7, ProjectMenu{Name: "患者", MenuType: "C", CampusIDs: []int64{1, 2}})
	if err != nil || len(created.CampusIDs) != 2 {
		t.Fatalf("菜单创建响应院区解析错误: %#v %v", created, err)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(menuBody), &payload); err != nil {
		t.Fatal(err)
	}
	if ids, ok := payload["campusIds"].([]any); !ok || len(ids) != 2 {
		t.Fatalf("菜单保存未带 campusIds: %s", menuBody)
	}

	// 空集必须显式发 []，后端据此清除院区限定（全部院区适用）。
	if err := client.UpdateProjectMenu(ctx, "token", 7, ProjectMenu{ID: 8, Name: "患者", MenuType: "C"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(menuBody, `"campusIds":[]`) {
		t.Fatalf("菜单空适用院区应发 []: %s", menuBody)
	}
}

func TestCampusesNotFoundOnOldBackend(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, `{"code":404,"message":"资源不存在"}`)
	}))
	defer server.Close()
	client, err := NewClient(server.URL, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Campuses(context.Background(), "token")
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusNotFound {
		t.Fatalf("旧后端院区目录应返回 404 错误供降级: %v", err)
	}
}

// 三级模型二期契约：角色/部门选项与角色策略返回 campusIds
// （空集 = 全部院区通用），菜单树节点带适用院区供授权树分组。
func TestCampusPhase2Contract(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/admin/roles/options":
			io.WriteString(w, `{"code":200,"message":"success","data":{"manageableRoles":[{"roleId":11,"roleName":"总院护士","roleKey":"nurse-main","campusIds":[1]},{"roleId":12,"roleName":"通用角色","roleKey":"common","campusIds":[]}],"parentRoles":[],"menuTree":[{"menu":{"menuId":1,"menuName":"急诊","campusIds":[1,2]},"grantable":true,"availableMask":1,"children":[{"menu":{"menuId":2,"parentId":1,"menuName":"患者"},"grantable":true,"availableMask":1}]}],"departments":[{"department":{"deptId":6,"deptName":"东院急诊科","campusIds":[2]},"available":true}],"allowedDataScopes":["DEPARTMENT"],"permissions":{"read":true,"update":true}}}`)
		case "/api/v1/admin/roles/11/policy":
			io.WriteString(w, `{"code":200,"message":"success","data":{"role":{"roleId":11,"roleName":"总院护士","campusIds":[1]},"menuGrants":[],"departmentIds":[6],"campusIds":[1]}}`)
		case "/api/v1/admin/departments/options":
			io.WriteString(w, `{"code":200,"message":"success","data":{"departments":[{"deptId":6,"deptName":"东院急诊科","campusIds":[2]},{"deptId":7,"deptName":"通用科室"}],"permissions":{"read":true,"update":true}}}`)
		default:
			w.WriteHeader(http.StatusNotFound)
			io.WriteString(w, `{"code":404,"message":"资源不存在"}`)
		}
	}))
	defer server.Close()
	client, err := NewClient(server.URL, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	options, err := client.RoleAdminOptions(ctx, "token", 7)
	if err != nil || len(options.ManageableRoles) != 2 {
		t.Fatalf("角色选项解析错误: %#v %v", options, err)
	}
	if len(options.ManageableRoles[0].CampusIDs) != 1 || options.ManageableRoles[0].CampusIDs[0] != 1 {
		t.Fatalf("角色适用院区解析错误: %#v", options.ManageableRoles[0])
	}
	if len(options.ManageableRoles[1].CampusIDs) != 0 {
		t.Fatalf("通用角色应为空集: %#v", options.ManageableRoles[1])
	}
	if len(options.MenuTree) != 1 || len(options.MenuTree[0].Menu.CampusIDs) != 2 || len(options.MenuTree[0].Children[0].Menu.CampusIDs) != 0 {
		t.Fatalf("菜单树适用院区解析错误: %#v", options.MenuTree)
	}
	if len(options.Departments) != 1 || len(options.Departments[0].Department.CampusIDs) != 1 {
		t.Fatalf("角色部门范围适用院区解析错误: %#v", options.Departments)
	}

	policy, err := client.RolePolicy(ctx, "token", 7, 11)
	if err != nil || len(policy.Role.CampusIDs) != 1 || len(policy.CampusIDs) != 1 {
		t.Fatalf("角色策略适用院区解析错误: %#v %v", policy, err)
	}

	departments, err := client.DepartmentAdminOptions(ctx, "token", 7)
	if err != nil || len(departments.Departments) != 2 || len(departments.Departments[0].CampusIDs) != 1 || len(departments.Departments[1].CampusIDs) != 0 {
		t.Fatalf("部门选项适用院区解析错误: %#v %v", departments, err)
	}
}
