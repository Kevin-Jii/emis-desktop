package app

import (
	"testing"

	"emis-desktop/internal/api"
	"github.com/egoist/mygo/ui"
)

func TestNativeAdminLogsAndConfigForm(t *testing.T) {
	service := &fakeAPI{
		adminResources: []api.AdminResource{{Key: "configs", Label: "配置管理", Permissions: api.AdminPermissions{Read: true, Create: true, Update: true, Delete: true}}, {Key: "logs", Label: "系统日志", ReadOnly: true, Permissions: api.AdminPermissions{Read: true}}},
		adminRows:      api.AdminRows{Rows: []map[string]any{{"config_id": float64(1), "config_name": "平台主题", "config_key": "theme", "config_value": "dark", "config_type": "Y"}}, Total: 1},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.showWorkbench("token", api.User{EmployeeNo: "A001"}, nil, nil)
	a.openPlatformMenu(api.PortalMenu{ID: 1, GroupName: "系统设置", Name: "配置管理", Path: "/configs"})
	tt := ui.NewTester(a.View, 1200, 800)
	if !tt.HasText("平台主题") || !tt.HasText("新增配置") || !tt.HasText("共 1 条") {
		t.Fatalf("配置原生列表缺失: %q", tt.Texts())
	}
	if err := tt.Click("新增配置"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("保存配置") || !a.adminFormOpen {
		t.Fatalf("配置表单未打开: %q", tt.Texts())
	}
	a.configName, a.configKey, a.configValue = "新配置", "new.key", "value"
	a.submitConfig()
	if service.adminCreateCalls != 1 || a.adminFormOpen {
		t.Fatalf("配置创建失败: calls=%d open=%v", service.adminCreateCalls, a.adminFormOpen)
	}
	a.openConfigForm(map[string]any{"config_id": float64(1), "config_name": "平台主题", "config_key": "theme", "config_value": "dark", "config_type": "Y"})
	a.configKey, a.configValue = "hacked.key", "light"
	a.submitConfig()
	if service.adminUpdateCalls != 1 || service.lastAdminValues["configKey"] != "theme" {
		t.Fatalf("编辑配置不应修改参数键: calls=%d values=%v", service.adminUpdateCalls, service.lastAdminValues)
	}
	a.requestDelete("configs", 1, "平台主题")
	tt.Frame()
	if !tt.HasText("删除后无法恢复。确定删除“平台主题”吗？") {
		t.Fatalf("配置删除确认缺失: %q", tt.Texts())
	}
	a.confirmDelete()
	if service.adminDeleteCalls != 1 || a.deleteConfirmOpen {
		t.Fatalf("配置删除失败: calls=%d open=%v", service.adminDeleteCalls, a.deleteConfirmOpen)
	}

	service.adminRows = api.AdminRows{Rows: []map[string]any{{"username": "admin", "module": "configs", "action": "update", "path": "/api/v1/admin/configs/1", "create_time": "2026-11-16 18:00"}}, Total: 1}
	a.openPlatformMenu(api.PortalMenu{ID: 2, GroupName: "系统设置", Name: "系统日志", Path: "/logs"})
	tt.Frame()
	if !tt.HasText("admin") || !tt.HasText("请求路径") || tt.HasText("新增配置") {
		t.Fatalf("日志只读列表错误: %q", tt.Texts())
	}
}

func TestNativeProjectManagementAndDeleteConfirmation(t *testing.T) {
	service := &fakeAPI{
		projects:       []api.Project{{ID: 7, Code: "PRJ-7", Name: "急诊系统", Description: "急诊业务", BaseURL: "https://er.example.com", Enabled: true}},
		adminResources: []api.AdminResource{{Key: "projects", Label: "项目管理", Permissions: api.AdminPermissions{Read: true, Create: true, Update: true, Delete: true}}},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.showWorkbench("token", api.User{EmployeeNo: "A001"}, nil, nil)
	a.openPlatformMenu(api.PortalMenu{ID: 9, GroupName: "项目资产", Name: "项目管理", Path: "/projects"})
	tt := ui.NewTester(a.View, 1200, 800)
	if !tt.HasText("急诊系统") || !tt.HasText("PRJ-7") || !tt.HasText("新增项目") || !tt.HasText("业务中心") {
		t.Fatalf("项目原生列表缺失: %q", tt.Texts())
	}
	if err := tt.Click("业务中心"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.applicationCenterOpen || !tt.HasText("业务中心配置 · 急诊系统") || !tt.HasText("当前项目暂无业务应用") {
		t.Fatalf("业务中心原生子页未打开: open=%v texts=%q", a.applicationCenterOpen, tt.Texts())
	}
	if err := tt.Click("返回项目列表"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("新增项目"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("项目名称") || !tt.HasText("项目说明") || !tt.HasText("访问地址") || !tt.HasText("启用项目") || !tt.HasText("项目编码和系统标识由系统自动生成，无需填写。") {
		t.Fatalf("新增项目表单标签缺失: %q", tt.Texts())
	}
	a.projectName, a.projectBaseURL = "病历系统", "https://emr.example.com"
	a.submitProject()
	if service.projectCreateCalls != 1 || a.projectFormOpen {
		t.Fatalf("项目创建失败: calls=%d open=%v", service.projectCreateCalls, a.projectFormOpen)
	}
	a.requestDelete("projects", 7, "急诊系统")
	tt.Frame()
	if !tt.HasText("删除后无法恢复。确定删除“急诊系统”吗？") {
		t.Fatalf("删除确认缺失: %q", tt.Texts())
	}
	a.confirmDelete()
	if service.projectDeleteCalls != 1 || a.deleteConfirmOpen {
		t.Fatalf("项目删除失败: calls=%d open=%v", service.projectDeleteCalls, a.deleteConfirmOpen)
	}
}

func TestNativeCampusManagementAndProjectBinding(t *testing.T) {
	service := &fakeAPI{
		projects: []api.Project{{ID: 11, Name: "急诊系统"}, {ID: 22, Name: "病历系统"}},
		adminResources: []api.AdminResource{{
			Key: "campuses", Label: "院区配置",
			Permissions: api.AdminPermissions{Read: true, Create: true, Update: true, Delete: true},
		}},
		adminRows: api.AdminRows{Rows: []map[string]any{{
			"campus_id": float64(3), "code": "12345678", "name": "东院区", "description": "东区",
			"project_ids": "11", "project_count": float64(1), "project_names": "急诊系统", "enabled": true,
		}}, Total: 1},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.showWorkbench("token", api.User{EmployeeNo: "A001"}, nil, nil)
	a.openPlatformMenu(api.PortalMenu{ID: 10, GroupName: "项目资产", Name: "院区配置", Path: "/campuses"})
	tt := ui.NewTester(a.View, 1200, 800)
	if !tt.HasText("东院区") || !tt.HasText("12345678") || !tt.HasText("新增院区") || !tt.HasText("急诊系统") {
		t.Fatalf("院区原生列表缺失: %q", tt.Texts())
	}
	a.openCampusForm(service.adminRows.Rows[0])
	tt.Frame()
	if !tt.HasText("绑定项目") || !tt.HasText("病历系统") || len(a.campusProjectChecks) != 2 || !a.campusProjectChecks[0] || a.campusProjectChecks[1] {
		t.Fatalf("院区项目绑定初始化错误: checks=%v texts=%q", a.campusProjectChecks, tt.Texts())
	}
	a.campusProjectChecks[1] = true
	a.submitCampus()
	if service.adminUpdateCalls != 1 || service.lastAdminResource != "campuses" || service.lastAdminID != 3 || service.lastAdminValues["projectIds"] != "11,22" || a.campusFormOpen {
		t.Fatalf("院区更新错误: calls=%d resource=%q id=%d values=%v open=%v", service.adminUpdateCalls, service.lastAdminResource, service.lastAdminID, service.lastAdminValues, a.campusFormOpen)
	}
	a.openCampusForm(nil)
	a.campusName = "西院区"
	a.submitCampus()
	if service.adminCreateCalls != 1 || service.lastAdminResource != "campuses" {
		t.Fatalf("院区创建错误: calls=%d resource=%q", service.adminCreateCalls, service.lastAdminResource)
	}
	a.requestDelete("campuses", 3, "东院区")
	a.confirmDelete()
	if service.adminDeleteCalls != 1 || service.lastAdminResource != "campuses" || service.lastAdminID != 3 {
		t.Fatalf("院区删除错误: calls=%d resource=%q id=%d", service.adminDeleteCalls, service.lastAdminResource, service.lastAdminID)
	}
}

func TestNativeUserManagementProjectScopeAndPasswordSemantics(t *testing.T) {
	permissions := api.AdminPermissions{Read: true, Create: true, Update: true, Delete: true}
	userRow := map[string]any{
		"user_id": float64(31), "employee_no": "N001", "real_name": "张护士", "dept_id": float64(6),
		"dept_name": "急诊科", "role_ids": "9", "phonenumber": "13800138000", "email": "nurse@example.com", "status": "0",
	}
	service := &fakeAPI{
		projects:       []api.Project{{ID: 2, Code: "ER", Name: "急诊系统"}, {ID: 3, Code: "EMR", Name: "病历系统"}},
		adminResources: []api.AdminResource{{Key: "users", Label: "用户与工号", Permissions: permissions}},
		adminRowsByResource: map[string]api.AdminRows{
			"users": {Rows: []map[string]any{userRow}, Total: 1},
		},
		userOptions: api.UserAdminOptions{
			Departments: []api.DepartmentOption{{ID: 6, Name: "急诊科", Status: "0"}, {ID: 7, Name: "停用科室", Status: "1"}},
			Roles:       []api.RoleOption{{ID: 9, Name: "护士", Key: "nurse", Status: "0"}, {ID: 10, Name: "医生", Key: "doctor", Status: "0"}},
			Permissions: permissions,
		},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.showWorkbench("token", api.User{EmployeeNo: "A001"}, nil, nil)
	a.openPlatformMenu(api.PortalMenu{ID: 12, GroupName: "权限治理", Name: "用户与工号", Path: "/users"})
	if a.userProjectID != 2 || service.lastAdminProjectID != 2 {
		t.Fatalf("用户列表未按默认项目加载: selected=%d request=%d", a.userProjectID, service.lastAdminProjectID)
	}
	tt := ui.NewTester(a.View, 1280, 900)
	if !tt.HasText("急诊系统（ER）") || !tt.HasText("张护士") || !tt.HasText("急诊科") || !tt.HasText("新增用户") {
		t.Fatalf("用户原生列表缺失: %q", tt.Texts())
	}

	a.openUserForm(nil)
	a.userEmployeeNo, a.userRealName, a.userDepartment = "N002", "李护士", "急诊科（#6）"
	a.submitUser()
	if service.adminCreateCalls != 0 || a.adminError != "新增用户必须设置初始密码" {
		t.Fatalf("新增密码校验错误: calls=%d error=%q", service.adminCreateCalls, a.adminError)
	}
	a.userPassword = "initial-secret"
	a.userRoleChecks[0] = true
	a.userPhone, a.userEmail = "13900139000", "new@example.com"
	a.submitUser()
	if service.adminCreateCalls != 1 || service.lastAdminResource != "users" || a.userFormOpen {
		t.Fatalf("用户创建失败: calls=%d resource=%q open=%v", service.adminCreateCalls, service.lastAdminResource, a.userFormOpen)
	}
	values := service.lastAdminValues
	if values["projectId"] != "2" || values["deptId"] != "6" || values["roleIds"] != "9" || values["password"] != "initial-secret" || values["employeeNo"] != "N002" {
		t.Fatalf("用户创建参数错误: %v", values)
	}

	a.openUserForm(userRow)
	if a.adminEditingID != 31 || a.userDepartment != "急诊科（#6）" || len(a.userRoleChecks) != 2 || !a.userRoleChecks[0] || a.userRoleChecks[1] {
		t.Fatalf("用户编辑初始化错误: id=%d department=%q roles=%v", a.adminEditingID, a.userDepartment, a.userRoleChecks)
	}
	a.userRoleChecks[1] = true
	a.userPassword = ""
	// 编辑用户不允许改工号：即使表单工号被改动，提交仍使用原工号。
	a.userEmployeeNo = "N999"
	a.submitUser()
	if service.adminUpdateCalls != 1 || service.lastAdminValues["employeeNo"] != "N001" || service.lastAdminValues["roleIds"] != "9,10" || service.lastAdminValues["password"] != "" {
		t.Fatalf("用户更新、原工号保留或空密码语义错误: calls=%d values=%v", service.adminUpdateCalls, service.lastAdminValues)
	}

	a.selectUserProject(3)
	if a.userProjectID != 3 || service.lastAdminProjectID != 3 || a.adminPage != 0 {
		t.Fatalf("用户项目切换错误: selected=%d request=%d page=%d", a.userProjectID, service.lastAdminProjectID, a.adminPage)
	}
	a.requestDelete("users", 31, "张护士（N001）")
	a.confirmDelete()
	if service.adminDeleteCalls != 1 || service.lastAdminResource != "users" || service.lastAdminID != 31 || service.lastAdminProjectID != 3 {
		t.Fatalf("用户 scoped 删除错误: calls=%d resource=%q id=%d project=%d", service.adminDeleteCalls, service.lastAdminResource, service.lastAdminID, service.lastAdminProjectID)
	}
}

func TestNativeRolePolicyCRUDAndScopedPayload(t *testing.T) {
	permissions := api.AdminPermissions{Read: true, Create: true, Update: true, Delete: true}
	role := api.RolePolicyRole{ID: 8, ProjectID: 2, ParentRoleID: 7, Name: "急诊护士", Key: "nurse", CanDelegate: true, DataScope: "DEPARTMENT", ValidFrom: "2026-01-01T08:00", ValidUntil: "2026-12-31T18:00", Status: "0"}
	service := &fakeAPI{
		projects:       []api.Project{{ID: 2, Code: "ER", Name: "急诊系统"}, {ID: 3, Code: "EMR", Name: "病历系统"}},
		adminResources: []api.AdminResource{{Key: "roles", Label: "角色权限", Permissions: permissions}},
		roleOptions: api.RoleAdminOptions{
			ManageableRoles:   []api.RolePolicyRole{role},
			ParentRoles:       []api.RolePolicyRole{{ID: 7, Name: "护理主管", Key: "manager"}},
			MenuTree:          []api.RoleMenuOption{{Menu: api.RoleMenu{ID: 1, Name: "急诊工作台", MenuType: "M"}, Grantable: true, AvailableMask: 3, Children: []api.RoleMenuOption{{Menu: api.RoleMenu{ID: 2, ParentID: 1, Name: "患者列表", MenuType: "C"}, Grantable: true, AvailableMask: 5}}}},
			Departments:       []api.RoleDepartmentOption{{Department: api.DepartmentOption{ID: 1, Name: "全院"}, Available: false, Children: []api.RoleDepartmentOption{{Department: api.DepartmentOption{ID: 6, ParentID: 1, Name: "急诊科"}, Available: true}}}},
			AllowedDataScopes: []string{"ALL", "DEPARTMENT_TREE", "DEPARTMENT", "CUSTOM", "SELF"},
			Permissions:       permissions,
		},
		rolePolicies: map[int64]api.RolePolicyDetail{8: {Role: role, MenuGrants: []api.RoleMenuGrant{{MenuID: 1, PermissionMask: 0}, {MenuID: 2, PermissionMask: 5}}, DepartmentIDs: []int64{6}}},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.showWorkbench("token", api.User{EmployeeNo: "A001"}, nil, nil)
	a.openPlatformMenu(api.PortalMenu{GroupName: "权限治理", Name: "角色权限", Path: "/roles"})
	if a.roleProjectID != 2 || service.lastAdminProjectID != 2 {
		t.Fatalf("角色列表未按默认项目加载: project=%d request=%d", a.roleProjectID, service.lastAdminProjectID)
	}
	tt := ui.NewTester(a.View, 1400, 1000)
	if !tt.HasText("急诊护士") || !tt.HasText("本部门") || !tt.HasText("新增角色") {
		t.Fatalf("角色原生列表缺失: %q", tt.Texts())
	}
	a.openRoleForm(8)
	if a.adminEditingID != 8 || a.roleParent != "护理主管（manager / #7）" || !a.roleCanDelegate || !a.roleMenuSelected[0] || a.roleMenuChecks[0][0] || !a.roleMenuSelected[1] || !a.roleMenuChecks[1][0] || !a.roleMenuChecks[1][2] || !a.roleDepartmentChecks[1] {
		t.Fatalf("角色策略初始化错误: edit=%d parent=%q menu=%v departments=%v", a.adminEditingID, a.roleParent, a.roleMenuChecks, a.roleDepartmentChecks)
	}
	a.roleName, a.roleRemark = "急诊护理", "夜班权限"
	a.submitRole()
	if service.adminUpdateCalls != 1 || service.lastAdminResource != "roles" || service.lastAdminID != 8 {
		t.Fatalf("角色更新错误: calls=%d resource=%q id=%d", service.adminUpdateCalls, service.lastAdminResource, service.lastAdminID)
	}
	values := service.lastAdminValues
	if values["projectId"] != "2" || values["parentRoleId"] != "7" || values["dataScope"] != "DEPARTMENT" || values["menuGrants"] != "1|0,2|5" || values["departmentIds"] != "6" || values["validUntil"] != "2026-12-31T18:00" {
		t.Fatalf("角色策略 payload 错误: %v", values)
	}
	a.openRoleForm(0)
	a.roleName, a.roleParent = "留观护士", "护理主管（manager / #7）"
	a.roleMenuSelected[0] = true
	a.roleDataScope = "自定义部门"
	a.roleDepartmentChecks[1] = true
	customForm := ui.NewTester(a.View, 1400, 1000)
	if !customForm.HasText("部门范围") || !customForm.HasText("急诊科") {
		t.Fatalf("自定义部门范围未显示部门选择器: %q", customForm.Texts())
	}
	a.submitRole()
	if service.adminCreateCalls != 1 || service.lastAdminValues["dataScope"] != "CUSTOM" || service.lastAdminValues["departmentIds"] != "6" {
		t.Fatalf("角色创建或自定义部门范围语义错误: calls=%d values=%v", service.adminCreateCalls, service.lastAdminValues)
	}
	a.requestDelete("roles", 8, "急诊护士")
	a.confirmDelete()
	if service.adminDeleteCalls != 1 || service.lastAdminResource != "roles" || service.lastAdminProjectID != 2 {
		t.Fatalf("角色 scoped 删除错误: calls=%d resource=%q project=%d", service.adminDeleteCalls, service.lastAdminResource, service.lastAdminProjectID)
	}
}

func TestRoleDataScopeRoundTripsWithoutDowngrade(t *testing.T) {
	for value, label := range map[string]string{"ALL": "全部数据", "DEPARTMENT_TREE": "部门及下级", "DEPARTMENT": "本部门", "CUSTOM": "自定义部门", "SELF": "仅本人"} {
		if got := roleDataScopeLabel(value); got != label {
			t.Fatalf("数据范围 %s 标签错误: %s", value, got)
		}
		if got := roleDataScopeValue(label); got != value {
			t.Fatalf("数据范围 %s 被降级为 %s", value, got)
		}
	}
}

func TestRoleProjectSwitchDiscardsStalePolicy(t *testing.T) {
	permissions := api.AdminPermissions{Read: true, Create: true, Update: true, Delete: true}
	service := &fakeAPI{
		projects:       []api.Project{{ID: 2, Code: "ER", Name: "急诊系统"}, {ID: 3, Code: "EMR", Name: "病历系统"}},
		adminResources: []api.AdminResource{{Key: "roles", Permissions: permissions}},
		roleOptionsByProject: map[int64]api.RoleAdminOptions{
			2: {ManageableRoles: []api.RolePolicyRole{{ID: 8, Name: "急诊护士"}}, Permissions: permissions},
			3: {ManageableRoles: []api.RolePolicyRole{{ID: 9, Name: "病案员"}}, Permissions: permissions},
		},
		rolePolicies: map[int64]api.RolePolicyDetail{8: {Role: api.RolePolicyRole{ID: 8, Name: "旧策略"}}},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.showWorkbench("token", api.User{EmployeeNo: "A001"}, nil, nil)
	a.openPlatformMenu(api.PortalMenu{Name: "角色权限", Path: "/roles"})
	var queued []func()
	a.async = func(fn func()) { queued = append(queued, fn) }
	a.openRoleForm(8)
	a.selectRoleProject(3)
	queued[1]()
	queued[0]()
	if a.roleProjectID != 3 || a.roleFormOpen || a.adminEditingID != 0 || len(a.roleOptions.ManageableRoles) != 1 || a.roleOptions.ManageableRoles[0].Name != "病案员" {
		t.Fatalf("旧角色策略污染新项目: project=%d form=%v edit=%d options=%#v", a.roleProjectID, a.roleFormOpen, a.adminEditingID, a.roleOptions)
	}
}

func TestOpeningNewRoleFormDiscardsStaleEditPolicy(t *testing.T) {
	permissions := api.AdminPermissions{Read: true, Create: true, Update: true}
	service := &fakeAPI{
		projects:       []api.Project{{ID: 2, Code: "ER", Name: "急诊系统"}},
		adminResources: []api.AdminResource{{Key: "roles", Permissions: permissions}},
		roleOptions:    api.RoleAdminOptions{ManageableRoles: []api.RolePolicyRole{{ID: 8, Name: "急诊护士"}}, Permissions: permissions},
		rolePolicies:   map[int64]api.RolePolicyDetail{8: {Role: api.RolePolicyRole{ID: 8, Name: "旧编辑策略"}}},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.showWorkbench("token", api.User{EmployeeNo: "A001"}, nil, nil)
	a.openPlatformMenu(api.PortalMenu{Name: "角色权限", Path: "/roles"})
	var queued []func()
	a.async = func(fn func()) { queued = append(queued, fn) }
	a.openRoleForm(8)
	a.openRoleForm(0)
	a.roleName = "新建角色"
	queued[0]()
	if !a.roleFormOpen || a.adminEditingID != 0 || a.roleName != "新建角色" {
		t.Fatalf("旧编辑策略污染新建表单: open=%v edit=%d name=%q", a.roleFormOpen, a.adminEditingID, a.roleName)
	}
}

func TestRoleProjectSwitchDiscardsStaleMutationAndClosesDeleteConfirm(t *testing.T) {
	permissions := api.AdminPermissions{Read: true, Create: true, Update: true, Delete: true}
	service := &fakeAPI{
		projects:       []api.Project{{ID: 2, Code: "ER", Name: "急诊系统"}, {ID: 3, Code: "EMR", Name: "病历系统"}},
		adminResources: []api.AdminResource{{Key: "roles", Permissions: permissions}},
		roleOptionsByProject: map[int64]api.RoleAdminOptions{
			2: {ManageableRoles: []api.RolePolicyRole{{ID: 8, Name: "急诊护士"}}, Permissions: permissions},
			3: {ManageableRoles: []api.RolePolicyRole{{ID: 9, Name: "病案员"}}, Permissions: permissions},
		},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.showWorkbench("token", api.User{EmployeeNo: "A001"}, nil, nil)
	a.openPlatformMenu(api.PortalMenu{Name: "角色权限", Path: "/roles"})
	var queued []func()
	a.async = func(fn func()) { queued = append(queued, fn) }

	a.requestDelete("roles", 8, "急诊护士")
	a.selectRoleProject(3)
	if a.deleteConfirmOpen {
		t.Fatal("角色项目切换后仍显示旧项目删除确认")
	}
	queued[0]()
	queued = queued[:0]

	a.openRoleForm(0)
	a.roleName = "病案审核员"
	a.submitRole()
	a.selectRoleProject(2)
	if len(queued) != 2 {
		t.Fatalf("异步任务数量错误: %d", len(queued))
	}
	queued[1]()
	a.openRoleForm(0)
	a.roleName = "新项目表单"
	queued[0]()
	if a.roleProjectID != 2 || !a.roleFormOpen || a.roleName != "新项目表单" || a.adminError != "" || len(a.roleOptions.ManageableRoles) != 1 || a.roleOptions.ManageableRoles[0].Name != "急诊护士" {
		t.Fatalf("旧角色 mutation 回调污染新项目: project=%d form=%v name=%q error=%q options=%#v", a.roleProjectID, a.roleFormOpen, a.roleName, a.adminError, a.roleOptions)
	}
}

func TestNativeDepartmentTreeCRUDAndProjectScope(t *testing.T) {
	permissions := api.AdminPermissions{Read: true, Create: true, Update: true, Delete: true}
	rows := []map[string]any{
		{"dept_id": float64(2), "parent_id": float64(1), "dept_name": "急诊中心", "order_num": float64(2), "status": "0"},
		{"dept_id": float64(3), "parent_id": float64(2), "dept_name": "急诊科", "order_num": float64(1), "status": "0"},
	}
	service := &fakeAPI{
		projects:       []api.Project{{ID: 2, Code: "ER", Name: "急诊系统"}, {ID: 3, Code: "EMR", Name: "病历系统"}},
		adminResources: []api.AdminResource{{Key: "departments", Label: "部门管理", Permissions: permissions}},
		adminRows:      api.AdminRows{Rows: rows, Total: 2},
		departmentOptions: api.DepartmentAdminOptions{
			Departments: []api.DepartmentOption{
				{ID: 3, ProjectID: 2, ParentID: 2, Name: "急诊科", Order: 1, Status: "0"},
				{ID: 1, ProjectID: 2, Name: "全院", Order: 1, Status: "0"},
				{ID: 2, ProjectID: 2, ParentID: 1, Name: "急诊中心", Order: 2, Status: "0"},
			},
			Permissions: permissions,
		},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.showWorkbench("token", api.User{EmployeeNo: "A001"}, nil, nil)
	a.openPlatformMenu(api.PortalMenu{GroupName: "权限治理", Name: "部门管理", Path: "/departments"})
	if a.departmentProjectID != 2 || service.lastAdminProjectID != 2 {
		t.Fatalf("部门列表未按默认项目加载: selected=%d request=%d", a.departmentProjectID, service.lastAdminProjectID)
	}
	nodes := buildDepartmentTree(a.departmentOptions.Departments, a.adminRows, "急诊科")
	if len(nodes) != 3 || nodes[0].Department.Name != "全院" || nodes[0].Manageable || nodes[1].Depth != 1 || !nodes[2].Manageable || nodes[2].Depth != 2 {
		t.Fatalf("乱序部门未生成三级树或搜索未保留祖先: %#v", nodes)
	}
	tt := ui.NewTester(a.View, 1280, 900)
	if !tt.HasText("全院") || !tt.HasText("└ 急诊中心") || !tt.HasText("　　└ 急诊科") || !tt.HasText("仅路径可见") || !tt.HasText("新增部门") {
		t.Fatalf("部门原生树缺失: %q", tt.Texts())
	}

	a.openDepartmentForm(nil)
	a.departmentName, a.departmentParent, a.departmentOrder = "留观区", "　急诊中心（#2）", "4"
	a.submitDepartment()
	if service.adminCreateCalls != 1 || service.lastAdminResource != "departments" || service.lastAdminValues["projectId"] != "2" || service.lastAdminValues["parentId"] != "2" || service.lastAdminValues["orderNum"] != "4" {
		t.Fatalf("部门创建参数错误: calls=%d resource=%q values=%v", service.adminCreateCalls, service.lastAdminResource, service.lastAdminValues)
	}
	a.openDepartmentForm(rows[1])
	a.departmentName = "急诊诊区"
	a.submitDepartment()
	if service.adminUpdateCalls != 1 || service.lastAdminID != 3 || service.lastAdminValues["deptName"] != "急诊诊区" || service.lastAdminValues["parentId"] != "2" {
		t.Fatalf("部门更新错误: calls=%d id=%d values=%v", service.adminUpdateCalls, service.lastAdminID, service.lastAdminValues)
	}
	a.selectDepartmentProject(3)
	a.requestDelete("departments", 3, "急诊科")
	a.confirmDelete()
	if service.adminDeleteCalls != 1 || service.lastAdminResource != "departments" || service.lastAdminProjectID != 3 {
		t.Fatalf("部门 scoped 删除错误: calls=%d resource=%q project=%d", service.adminDeleteCalls, service.lastAdminResource, service.lastAdminProjectID)
	}
}

func TestDepartmentProjectAsyncResultsKeepLatestSelection(t *testing.T) {
	service := &fakeAPI{
		projects:       []api.Project{{ID: 2, Code: "ER", Name: "急诊系统"}, {ID: 3, Code: "EMR", Name: "病历系统"}},
		adminResources: []api.AdminResource{{Key: "departments", Permissions: api.AdminPermissions{Read: true}}},
		adminRowsByProject: map[int64]api.AdminRows{
			2: {Rows: []map[string]any{{"dept_id": float64(2), "dept_name": "急诊科"}}, Total: 1},
			3: {Rows: []map[string]any{{"dept_id": float64(3), "dept_name": "病案科"}}, Total: 1},
		},
		departmentOptionsByProject: map[int64]api.DepartmentAdminOptions{
			2: {Departments: []api.DepartmentOption{{ID: 2, ProjectID: 2, Name: "急诊科"}}},
			3: {Departments: []api.DepartmentOption{{ID: 3, ProjectID: 3, Name: "病案科"}}},
		},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.showWorkbench("token", api.User{EmployeeNo: "A001"}, nil, nil)
	a.openPlatformMenu(api.PortalMenu{Name: "部门管理", Path: "/departments"})
	var queued []func()
	a.async = func(fn func()) { queued = append(queued, fn) }
	a.selectDepartmentProject(3)
	a.selectDepartmentProject(2)
	queued[1]()
	queued[0]()
	if a.departmentProjectID != 2 || len(a.adminRows) != 1 || a.adminRows[0]["dept_name"] != "急诊科" || a.departmentOptions.Departments[0].Name != "急诊科" {
		t.Fatalf("旧部门项目结果覆盖最新选择: project=%d rows=%#v options=%#v", a.departmentProjectID, a.adminRows, a.departmentOptions)
	}
}

func TestDepartmentMutationCallbackDoesNotPolluteNewProject(t *testing.T) {
	permissions := api.AdminPermissions{Read: true, Create: true, Update: true, Delete: true}
	service := &fakeAPI{
		projects:           []api.Project{{ID: 2, Code: "ER", Name: "急诊系统"}, {ID: 3, Code: "EMR", Name: "病历系统"}},
		adminResources:     []api.AdminResource{{Key: "departments", Permissions: permissions}},
		adminRowsByProject: map[int64]api.AdminRows{3: {Rows: []map[string]any{{"dept_id": float64(30), "dept_name": "病案科"}}, Total: 1}},
		departmentOptionsByProject: map[int64]api.DepartmentAdminOptions{
			2: {Departments: []api.DepartmentOption{{ID: 2, ProjectID: 2, Name: "急诊科"}}, Permissions: permissions},
			3: {Departments: []api.DepartmentOption{{ID: 30, ProjectID: 3, Name: "病案科"}}, Permissions: permissions},
		},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.showWorkbench("token", api.User{EmployeeNo: "A001"}, nil, nil)
	a.openPlatformMenu(api.PortalMenu{Name: "部门管理", Path: "/departments"})
	var queued []func()
	a.async = func(fn func()) { queued = append(queued, fn) }
	a.openDepartmentForm(nil)
	a.departmentName, a.departmentParent, a.departmentOrder = "留观区", "急诊科（#2）", "1"
	a.submitDepartment()
	a.selectDepartmentProject(3)
	if len(queued) != 2 {
		t.Fatalf("预期部门提交和项目加载两个任务，实际 %d", len(queued))
	}
	queued[1]()
	queued[0]()
	if a.departmentProjectID != 3 || len(a.adminRows) != 1 || a.adminRows[0]["dept_name"] != "病案科" || a.departmentFormOpen || a.adminEditingID != 0 || a.adminError != "" {
		t.Fatalf("旧部门提交回调污染新项目或旧表单未关闭: project=%d rows=%#v form=%v edit=%d error=%q", a.departmentProjectID, a.adminRows, a.departmentFormOpen, a.adminEditingID, a.adminError)
	}
}

func TestAdminAsyncResultsDoNotOverwriteNewerMenu(t *testing.T) {
	service := &fakeAPI{
		adminResources: []api.AdminResource{
			{Key: "users", Permissions: api.AdminPermissions{Read: true}},
			{Key: "configs", Permissions: api.AdminPermissions{Read: true}},
		},
		projects: []api.Project{{ID: 2, Code: "ER", Name: "急诊系统"}},
		adminRowsByResource: map[string]api.AdminRows{
			"users":   {Rows: []map[string]any{{"user_id": float64(31), "real_name": "旧用户结果"}}, Total: 1},
			"configs": {Rows: []map[string]any{{"config_id": float64(8), "config_name": "新配置结果"}}, Total: 1},
		},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	var queued []func()
	a.async = func(fn func()) { queued = append(queued, fn) }
	a.showWorkbench("token", api.User{EmployeeNo: "A001"}, nil, nil)
	a.openPlatformMenu(api.PortalMenu{Name: "用户与工号", Path: "/users"})
	a.openPlatformMenu(api.PortalMenu{Name: "配置管理", Path: "/configs"})
	if len(queued) != 2 {
		t.Fatalf("预期两个待执行加载，实际 %d", len(queued))
	}
	queued[1]()
	queued[0]()
	if a.activeMenu.Path != "/configs" || len(a.adminRows) != 1 || a.adminRows[0]["config_name"] != "新配置结果" || a.adminRows[0]["real_name"] != nil {
		t.Fatalf("旧菜单异步结果覆盖了当前页面: menu=%q rows=%#v", a.activeMenu.Path, a.adminRows)
	}
}

func TestAdminMutationCallbacksDoNotPolluteNewerPage(t *testing.T) {
	permissions := api.AdminPermissions{Read: true, Create: true, Update: true, Delete: true}
	service := &fakeAPI{
		projects:       []api.Project{{ID: 2, Code: "ER", Name: "急诊系统"}},
		adminResources: []api.AdminResource{{Key: "users", Permissions: permissions}, {Key: "configs", Permissions: permissions}},
		adminRowsByResource: map[string]api.AdminRows{
			"configs": {Rows: []map[string]any{{"config_id": float64(8), "config_name": "当前配置"}}, Total: 1},
		},
		userOptions: api.UserAdminOptions{
			Departments: []api.DepartmentOption{{ID: 6, Name: "急诊科"}},
			Roles:       []api.RoleOption{{ID: 9, Name: "护士"}},
			Permissions: permissions,
		},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.showWorkbench("token", api.User{EmployeeNo: "A001"}, nil, nil)
	a.openPlatformMenu(api.PortalMenu{Name: "用户与工号", Path: "/users"})

	var queued []func()
	a.async = func(fn func()) { queued = append(queued, fn) }
	a.openUserForm(nil)
	a.userEmployeeNo, a.userRealName, a.userDepartment, a.userPassword = "N002", "李护士", "急诊科（#6）", "initial-secret"
	a.userRoleChecks[0] = true
	a.submitUser()
	a.openPlatformMenu(api.PortalMenu{Name: "配置管理", Path: "/configs"})
	if len(queued) != 2 {
		t.Fatalf("预期用户提交和配置加载各一个异步任务，实际 %d", len(queued))
	}
	queued[0]()
	if a.activeMenu.Path != "/configs" || !a.userFormOpen || a.adminError != "" {
		t.Fatalf("旧用户提交回调污染了新页面: menu=%q form=%v error=%q", a.activeMenu.Path, a.userFormOpen, a.adminError)
	}
	queued[1]()
	if len(a.adminRows) != 1 || a.adminRows[0]["config_name"] != "当前配置" {
		t.Fatalf("新页面未保持配置结果: %#v", a.adminRows)
	}

	queued = nil
	a.openPlatformMenu(api.PortalMenu{Name: "用户与工号", Path: "/users"})
	queued[0]()
	queued = nil
	a.requestDelete("users", 31, "张护士")
	a.confirmDelete()
	a.selectUserProject(2) // 同项目不触发加载；改用切页使旧删除回调失效。
	a.openPlatformMenu(api.PortalMenu{Name: "配置管理", Path: "/configs"})
	if len(queued) != 2 {
		t.Fatalf("预期用户删除和配置加载各一个异步任务，实际 %d", len(queued))
	}
	queued[0]()
	if a.activeMenu.Path != "/configs" || !a.deleteConfirmOpen || a.adminError != "" {
		t.Fatalf("旧删除回调污染了新页面: menu=%q confirm=%v error=%q", a.activeMenu.Path, a.deleteConfirmOpen, a.adminError)
	}
}

func TestUserProjectAsyncResultsKeepLatestSelection(t *testing.T) {
	service := &fakeAPI{
		adminResources: []api.AdminResource{{Key: "users", Permissions: api.AdminPermissions{Read: true}}},
		projects:       []api.Project{{ID: 2, Code: "ER", Name: "急诊系统"}, {ID: 3, Code: "EMR", Name: "病历系统"}},
		adminRowsByProject: map[int64]api.AdminRows{
			2: {Rows: []map[string]any{{"user_id": float64(2), "real_name": "急诊用户"}}, Total: 1},
			3: {Rows: []map[string]any{{"user_id": float64(3), "real_name": "病历用户"}}, Total: 1},
		},
		userOptionsByProject: map[int64]api.UserAdminOptions{
			2: {Departments: []api.DepartmentOption{{ID: 2, Name: "急诊科"}}},
			3: {Departments: []api.DepartmentOption{{ID: 3, Name: "病案科"}}},
		},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.showWorkbench("token", api.User{EmployeeNo: "A001"}, nil, nil)
	a.openPlatformMenu(api.PortalMenu{Name: "用户与工号", Path: "/users"})

	var queued []func()
	a.async = func(fn func()) { queued = append(queued, fn) }
	a.selectUserProject(3)
	a.selectUserProject(2)
	if len(queued) != 2 {
		t.Fatalf("预期两个项目加载，实际 %d", len(queued))
	}
	queued[1]()
	queued[0]()
	if a.userProjectID != 2 || len(a.adminRows) != 1 || a.adminRows[0]["real_name"] != "急诊用户" || a.userOptions.Departments[0].Name != "急诊科" {
		t.Fatalf("旧项目异步结果覆盖了最新选择: project=%d rows=%#v options=%#v", a.userProjectID, a.adminRows, a.userOptions)
	}
}

func TestNativeDictionaryAndItemsCRUD(t *testing.T) {
	permissions := api.AdminPermissions{Read: true, Create: true, Update: true, Delete: true}
	dictionaryRow := map[string]any{"dict_id": float64(5), "dict_name": "患者性别", "dict_type": "PATIENT_SEX", "status": "0", "remark": "通用"}
	statusRow := map[string]any{"dict_id": float64(6), "dict_name": "启用状态", "dict_type": "STATUS", "status": "0", "remark": ""}
	itemRow := map[string]any{"dict_code": float64(8), "dict_sort": float64(1), "dict_label": "男", "dict_value": "M", "dict_type": "PATIENT_SEX", "status": "0"}
	service := &fakeAPI{
		adminResources: []api.AdminResource{{Key: "dictionaries", Label: "数据字典", Permissions: permissions}, {Key: "dictionary-items", Label: "字典数据", Permissions: permissions}},
		adminRowsByResource: map[string]api.AdminRows{
			"dictionaries":     {Rows: []map[string]any{dictionaryRow, statusRow}, Total: 2},
			"dictionary-items": {Rows: []map[string]any{itemRow, {"dict_code": float64(9), "dict_label": "启用", "dict_value": "1", "dict_type": "STATUS", "status": "0"}}, Total: 2},
		},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.showWorkbench("token", api.User{EmployeeNo: "A001"}, nil, nil)
	a.openPlatformMenu(api.PortalMenu{ID: 11, GroupName: "系统设置", Name: "数据字典", Path: "/dictionaries"})
	tt := ui.NewTester(a.View, 1440, 900)
	// 左右两列同屏：左列字典名称、右列自动选中第一条字典的数据项。
	if !tt.HasText("患者性别") || !tt.HasText("启用状态") || !tt.HasText("新增字典") || !tt.HasText("新增字典数据") || !tt.HasText("男") || len(a.dictionaryItems) != 1 {
		t.Fatalf("字典双列初始联动错误: %q", tt.Texts())
	}
	if a.dictionarySelectedType != "PATIENT_SEX" {
		t.Fatalf("未自动选中第一条字典: %q", a.dictionarySelectedType)
	}
	// 点击左侧另一字典，右侧联动切换数据项。
	if err := tt.Click("启用状态"); err != nil {
		t.Fatal(err)
	}
	if a.dictionarySelectedType != "STATUS" || len(a.dictionaryItems) != 1 || adminString(a.dictionaryItems[0]["dict_label"]) != "启用" || tt.HasText("男") {
		t.Fatalf("选中字典后右侧未联动: selected=%q texts=%q", a.dictionarySelectedType, tt.Texts())
	}
	if err := tt.Click("患者性别"); err != nil {
		t.Fatal(err)
	}
	if a.dictionarySelectedType != "PATIENT_SEX" || !tt.HasText("男") {
		t.Fatalf("切回字典后右侧未联动: selected=%q texts=%q", a.dictionarySelectedType, tt.Texts())
	}

	a.openDictionaryForm("dictionaries", nil)
	a.dictionaryName, a.dictionaryType = "就诊状态", "VISIT_STATUS"
	a.submitDictionary()
	if service.adminCreateCalls != 1 || service.lastAdminResource != "dictionaries" || service.lastAdminValues["dictName"] != "就诊状态" {
		t.Fatalf("字典创建错误: calls=%d resource=%q values=%v", service.adminCreateCalls, service.lastAdminResource, service.lastAdminValues)
	}
	a.openDictionaryForm("dictionaries", dictionaryRow)
	a.dictionaryName, a.dictionaryType = "患者性别选项", "HACKED_TYPE"
	a.submitDictionary()
	if service.adminUpdateCalls != 1 || service.lastAdminResource != "dictionaries" || service.lastAdminID != 5 || service.lastAdminValues["dictType"] != "PATIENT_SEX" {
		t.Fatalf("字典更新错误: calls=%d resource=%q id=%d", service.adminUpdateCalls, service.lastAdminResource, service.lastAdminID)
	}
	a.requestDelete("dictionaries", 5, "患者性别")
	a.confirmDelete()
	if service.adminDeleteCalls != 1 || service.lastAdminResource != "dictionaries" {
		t.Fatalf("字典删除错误: calls=%d resource=%q", service.adminDeleteCalls, service.lastAdminResource)
	}

	a.openDictionaryItems("PATIENT_SEX")
	tt.Frame()
	if !tt.HasText("患者性别 · PATIENT_SEX") || !tt.HasText("男") || len(a.dictionaryItems) != 1 || !tt.HasText("新增字典数据") {
		t.Fatalf("字典数据筛选列表错误: %q", tt.Texts())
	}
	a.openDictionaryForm("dictionary-items", nil)
	if a.dictionaryType != "PATIENT_SEX" {
		t.Fatalf("新增字典数据未继承类型: %q", a.dictionaryType)
	}
	a.dictionaryLabel, a.dictionaryValue, a.dictionarySort = "女", "F", "2"
	a.submitDictionary()
	if service.adminCreateCalls != 2 || service.lastAdminResource != "dictionary-items" || service.lastAdminValues["dictType"] != "PATIENT_SEX" {
		t.Fatalf("字典数据创建错误: calls=%d resource=%q values=%v", service.adminCreateCalls, service.lastAdminResource, service.lastAdminValues)
	}
	a.openDictionaryForm("dictionary-items", itemRow)
	a.dictionaryLabel, a.dictionaryType = "男性", "HACKED_TYPE"
	a.submitDictionary()
	if service.adminUpdateCalls != 2 || service.lastAdminResource != "dictionary-items" || service.lastAdminID != 8 || service.lastAdminValues["dictType"] != "PATIENT_SEX" {
		t.Fatalf("字典数据更新错误: calls=%d resource=%q id=%d", service.adminUpdateCalls, service.lastAdminResource, service.lastAdminID)
	}
	a.requestDelete("dictionary-items", 8, "男")
	a.confirmDelete()
	if service.adminDeleteCalls != 2 || service.lastAdminResource != "dictionary-items" || service.lastAdminID != 8 {
		t.Fatalf("字典数据删除错误: calls=%d resource=%q id=%d", service.adminDeleteCalls, service.lastAdminResource, service.lastAdminID)
	}
}

func TestAdminPagination(t *testing.T) {
	rows := make([]int, 23)
	for index := range rows {
		rows[index] = index + 1
	}
	page, pages := paginateAdminRows(rows, 1, 10)
	if pages != 3 || len(page) != 10 || page[0] != 11 || page[9] != 20 {
		t.Fatalf("分页错误: page=%v pages=%d", page, pages)
	}
	page, pages = paginateAdminRows(rows, 99, 10)
	if pages != 3 || len(page) != 3 || page[0] != 21 {
		t.Fatalf("尾页分页错误: page=%v pages=%d", page, pages)
	}
}
