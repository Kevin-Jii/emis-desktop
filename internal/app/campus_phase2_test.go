package app

import (
	"testing"

	"emis-desktop/internal/api"
	"github.com/egoist/mygo/ui"
)

// 三级模型二期：角色适用院区多选保存口径与一期用户一致——
// 目录已加载显式带 campusIds（空集 = 全部院区通用），
// 目录未加载不带键、不触碰已有集合，目录外 ID 保留。
func TestRoleFormCampusSelectionPayload(t *testing.T) {
	permissions := api.AdminPermissions{Read: true, Create: true, Update: true, Delete: true}
	role := api.RolePolicyRole{ID: 11, ProjectID: 2, Name: "总院护士", Key: "nurse-main", DataScope: "DEPARTMENT", Status: "0", CampusIDs: []int64{1, 99}}
	service := &fakeAPI{
		campuses:       testCampuses,
		projects:       []api.Project{{ID: 2, Code: "ER", Name: "急诊系统"}},
		adminResources: []api.AdminResource{{Key: "roles", Permissions: permissions}},
		roleOptions: api.RoleAdminOptions{
			ManageableRoles:   []api.RolePolicyRole{role},
			AllowedDataScopes: []string{"DEPARTMENT"},
			Permissions:       permissions,
		},
		rolePolicies: map[int64]api.RolePolicyDetail{11: {Role: role}},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.showWorkbench("token", api.User{EmployeeNo: "A001"}, nil, nil)
	a.openPlatformMenu(api.PortalMenu{GroupName: "权限治理", Name: "角色权限", Path: "/roles"})
	if !a.campusesLoaded {
		t.Fatal("角色页应加载院区目录供适用院区多选")
	}

	a.openRoleForm(11)
	if len(a.roleCampusChecks) != 3 || !a.roleCampusChecks[0] || a.roleCampusChecks[1] || len(a.roleUnknownCampusIDs) != 1 {
		t.Fatalf("角色适用院区初始化错误: checks=%v unknown=%v", a.roleCampusChecks, a.roleUnknownCampusIDs)
	}
	a.roleCampusChecks[1] = true
	a.submitRole()
	// 目录外院区 99 必须保留，不能被保存清掉。
	if service.adminUpdateCalls != 1 || service.lastAdminValues["campusIds"] != "1,2,99" {
		t.Fatalf("角色适用院区保存错误: calls=%d values=%v", service.adminUpdateCalls, service.lastAdminValues)
	}

	// 全部取消勾选 = 全部院区通用，空集显式带键发送。
	a.openRoleForm(11)
	a.roleCampusChecks = []bool{false, false, false}
	a.roleUnknownCampusIDs = nil
	a.submitRole()
	if value, ok := service.lastAdminValues["campusIds"]; !ok || value != "" {
		t.Fatalf("角色空适用院区应显式带空集: %v", service.lastAdminValues)
	}

	// 目录未加载（旧后端）时不带 campusIds，不清已有适用集合。
	service.campusesErr = &api.Error{Status: 404, Message: "资源不存在"}
	a.campuses, a.campusesLoaded = nil, false
	a.openRoleForm(11)
	if len(a.roleUnknownCampusIDs) != 2 {
		t.Fatalf("目录未加载时已有适用院区应保留为 unknown: %v", a.roleUnknownCampusIDs)
	}
	a.submitRole()
	if _, ok := service.lastAdminValues["campusIds"]; ok {
		t.Fatalf("旧后端不应带 campusIds: %v", service.lastAdminValues)
	}
}

func TestDepartmentFormCampusSelectionPayload(t *testing.T) {
	permissions := api.AdminPermissions{Read: true, Create: true, Update: true, Delete: true}
	departments := []api.DepartmentOption{
		{ID: 6, ProjectID: 2, Name: "东院急诊科", Status: "0", CampusIDs: []int64{2}},
		{ID: 7, ProjectID: 2, Name: "通用科室", Order: 1, Status: "0"},
	}
	service := &fakeAPI{
		campuses:          testCampuses,
		projects:          []api.Project{{ID: 2, Code: "ER", Name: "急诊系统"}},
		adminResources:    []api.AdminResource{{Key: "departments", Permissions: permissions}},
		departmentOptions: api.DepartmentAdminOptions{Departments: departments, Permissions: permissions},
		adminRows:         api.AdminRows{Rows: []map[string]any{{"dept_id": float64(6)}, {"dept_id": float64(7)}}, Total: 2},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.showWorkbench("token", api.User{EmployeeNo: "A001"}, nil, nil)
	a.openPlatformMenu(api.PortalMenu{GroupName: "权限治理", Name: "部门管理", Path: "/departments"})
	if !a.campusesLoaded {
		t.Fatal("部门页应加载院区目录供适用院区多选")
	}
	tt := ui.NewTester(a.View, 1400, 1000)
	if !tt.HasText("适用院区") || !tt.HasText("东院区（EAST）") || !tt.HasText("全部院区") {
		t.Fatalf("部门列表应显示适用院区: %q", tt.Texts())
	}

	row := map[string]any{"dept_id": float64(6), "parent_id": float64(0), "dept_name": "东院急诊科", "order_num": float64(0), "status": "0"}
	a.openDepartmentForm(row)
	if len(a.departmentCampusChecks) != 3 || a.departmentCampusChecks[0] || !a.departmentCampusChecks[1] {
		t.Fatalf("部门适用院区初始化错误: %v", a.departmentCampusChecks)
	}
	a.submitDepartment()
	if service.adminUpdateCalls != 1 || service.lastAdminResource != "departments" || service.lastAdminValues["campusIds"] != "2" {
		t.Fatalf("部门适用院区保存错误: calls=%d values=%v", service.adminUpdateCalls, service.lastAdminValues)
	}

	// 全部取消勾选 = 全部院区通用，空集显式带键发送。
	a.openDepartmentForm(row)
	a.departmentCampusChecks = []bool{false, false, false}
	a.departmentUnknownCampusIDs = nil
	a.submitDepartment()
	if value, ok := service.lastAdminValues["campusIds"]; !ok || value != "" {
		t.Fatalf("部门空适用院区应显式带空集: %v", service.lastAdminValues)
	}

	// 目录未加载时不带 campusIds，不触碰已有集合。
	service.campusesErr = &api.Error{Status: 404, Message: "资源不存在"}
	a.campuses, a.campusesLoaded = nil, false
	a.openDepartmentForm(row)
	a.submitDepartment()
	if _, ok := service.lastAdminValues["campusIds"]; ok {
		t.Fatalf("旧后端不应带 campusIds: %v", service.lastAdminValues)
	}
}

func TestRoleListAndDialogShowCampusScope(t *testing.T) {
	permissions := api.AdminPermissions{Read: true, Create: true, Update: true, Delete: true}
	role := api.RolePolicyRole{ID: 11, ProjectID: 2, Name: "总院护士", Key: "nurse-main", DataScope: "CUSTOM", Status: "0", CampusIDs: []int64{1}}
	common := api.RolePolicyRole{ID: 12, ProjectID: 2, Name: "通用角色", Key: "common", DataScope: "DEPARTMENT", Status: "0"}
	service := &fakeAPI{
		campuses:       testCampuses,
		projects:       []api.Project{{ID: 2, Code: "ER", Name: "急诊系统"}},
		adminResources: []api.AdminResource{{Key: "roles", Permissions: permissions}},
		roleOptions: api.RoleAdminOptions{
			ManageableRoles: []api.RolePolicyRole{role, common},
			MenuTree: []api.RoleMenuOption{
				{Menu: api.RoleMenu{ID: 1, Name: "通用模块", MenuType: "M"}, Grantable: true, AvailableMask: 1, Children: []api.RoleMenuOption{{Menu: api.RoleMenu{ID: 2, ParentID: 1, Name: "通用菜单", MenuType: "C"}, Grantable: true, AvailableMask: 1}}},
				{Menu: api.RoleMenu{ID: 3, Name: "总院模块", MenuType: "M", CampusIDs: []int64{1}}, Grantable: true, AvailableMask: 1, Children: []api.RoleMenuOption{{Menu: api.RoleMenu{ID: 4, ParentID: 3, Name: "总院菜单", MenuType: "C", CampusIDs: []int64{1}}, Grantable: true, AvailableMask: 1}}},
			},
			Departments: []api.RoleDepartmentOption{
				{Department: api.DepartmentOption{ID: 6, Name: "东院急诊科", CampusIDs: []int64{2}}, Available: true},
				{Department: api.DepartmentOption{ID: 7, Name: "通用科室"}, Available: true},
			},
			AllowedDataScopes: []string{"DEPARTMENT", "CUSTOM"},
			Permissions:       permissions,
		},
		rolePolicies: map[int64]api.RolePolicyDetail{11: {Role: role}},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.showWorkbench("token", api.User{EmployeeNo: "A001"}, nil, nil)
	a.openPlatformMenu(api.PortalMenu{GroupName: "权限治理", Name: "角色权限", Path: "/roles"})
	tt := ui.NewTester(a.View, 1400, 1000)
	if !tt.HasText("适用院区") || !tt.HasText("总院（MAIN）") || !tt.HasText("全部院区") {
		t.Fatalf("角色列表应显示适用院区: %q", tt.Texts())
	}

	a.openRoleForm(11)
	dialog := ui.NewTester(a.View, 1400, 1000)
	// 菜单授权树按院区分组：无限定归全部院区组，限定归对应院区组；
	// 部门范围树（自定义部门）同样分组。
	for _, want := range []string{"适用院区：全部院区", "适用院区：总院（MAIN）", "适用院区：东院区（EAST）", "通用模块", "总院模块", "东院急诊科"} {
		if !dialog.HasText(want) {
			t.Fatalf("角色表单缺失 %q: %q", want, dialog.Texts())
		}
	}
}

func TestGroupTreeRootsByCampus(t *testing.T) {
	node := func(id int64, depth int, campusIDs ...int64) roleMenuNode {
		return roleMenuNode{Option: api.RoleMenuOption{Menu: api.RoleMenu{ID: id, CampusIDs: campusIDs}}, Depth: depth}
	}
	menus := []roleMenuNode{
		node(1, 0), node(2, 1, 1),
		node(3, 0, 2),
		node(4, 0, 2, 1),
		node(5, 0, 1),
		node(6, 0, 2),
	}
	groups := groupTreeRootsByCampus(menus, roleMenuDepth, func(n roleMenuNode) []int64 { return n.Option.Menu.CampusIDs })
	if len(groups) != 4 {
		t.Fatalf("分组数错误: %#v", groups)
	}
	// 组序：全部院区、[1]、[1,2]、[2]；组内保持原顺序。
	wantKeys := []string{"all", "1", "1-2", "2"}
	for index, want := range wantKeys {
		if groups[index].Key != want {
			t.Fatalf("组序错误: %#v", groups)
		}
	}
	if len(groups[3].Roots) != 2 || groups[3].Roots[0] != 2 || groups[3].Roots[1] != 5 {
		t.Fatalf("同院区组内根节点错误: %#v", groups[3])
	}
	if !campusGroupingNeeded(groups) {
		t.Fatal("存在院区限定时应启用分组层")
	}
	common := groupTreeRootsByCampus([]roleMenuNode{node(1, 0), node(2, 1)}, roleMenuDepth, func(n roleMenuNode) []int64 { return n.Option.Menu.CampusIDs })
	if campusGroupingNeeded(common) {
		t.Fatal("全部无限定应退化为原树形，不加分组层")
	}
	onlyScoped := groupTreeRootsByCampus([]roleMenuNode{node(1, 0, 1)}, roleMenuDepth, func(n roleMenuNode) []int64 { return n.Option.Menu.CampusIDs })
	if !campusGroupingNeeded(onlyScoped) {
		t.Fatal("仅一组但有限定时应显示院区分组")
	}
}

func TestCampusScopeLabel(t *testing.T) {
	a := &App{campuses: testCampuses, campusesLoaded: true}
	if got := a.campusScopeLabel(nil); got != "全部院区" {
		t.Fatalf("空集文案错误: %q", got)
	}
	if got := a.campusScopeLabel([]int64{2, 1, 2}); got != "东院区（EAST）、总院（MAIN）" {
		t.Fatalf("适用院区文案错误: %q", got)
	}
	if got := a.campusScopeLabel([]int64{99}); got != "院区 #99" {
		t.Fatalf("目录外院区文案错误: %q", got)
	}
}

func TestMergeDepartmentCampusIDsFromRows(t *testing.T) {
	departments := []api.DepartmentOption{
		{ID: 6, Name: "东院急诊科"},
		{ID: 7, Name: "总院科室", CampusIDs: []int64{1}},
		{ID: 8, Name: "通用科室"},
	}
	rows := []map[string]any{
		{"dept_id": float64(6), "campus_ids": "2"},
		{"dept_id": float64(7), "campus_ids": "2"},
	}
	merged := mergeDepartmentCampusIDs(departments, rows)
	if len(merged[0].CampusIDs) != 1 || merged[0].CampusIDs[0] != 2 {
		t.Fatalf("行内适用院区未补齐: %#v", merged[0])
	}
	if len(merged[1].CampusIDs) != 1 || merged[1].CampusIDs[0] != 1 {
		t.Fatalf("options 已有适用院区不应被行覆盖: %#v", merged[1])
	}
	if len(merged[2].CampusIDs) != 0 {
		t.Fatalf("通用部门应保持空集: %#v", merged[2])
	}
}
