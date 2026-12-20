package app

import (
	"errors"
	"strings"
	"testing"

	"emis-desktop/internal/api"
	"github.com/egoist/mygo/ui"
)

var testCampuses = []api.Campus{
	{ID: 1, Code: "MAIN", Name: "总院", Enabled: true},
	{ID: 2, Code: "EAST", Name: "东院区", Enabled: true},
	{ID: 3, Code: "WEST", Name: "西院区", Enabled: false},
}

func TestResolveCurrentCampus(t *testing.T) {
	user := api.User{CampusIDs: []int64{1, 2}, DefaultCampusID: 2}
	for _, tc := range []struct {
		name  string
		user  api.User
		saved int64
		want  int64
	}{
		{"本机选择在归属内优先", user, 1, 1},
		{"本机选择不在归属内回落默认", user, 3, 2},
		{"无本机选择用默认", user, 0, 2},
		{"无默认取第一个归属", api.User{CampusIDs: []int64{2, 1}}, 0, 2},
		{"默认不在归属内取第一个", api.User{CampusIDs: []int64{1, 2}, DefaultCampusID: 9}, 0, 1},
		{"无归属不限", api.User{}, 1, 0},
	} {
		if got := resolveCurrentCampus(tc.user, tc.saved); got != tc.want {
			t.Errorf("%s: got %d want %d", tc.name, got, tc.want)
		}
	}
}

func TestLoginWithCampusScopeUsesSavedCampus(t *testing.T) {
	service := &fakeAPI{
		login:    api.LoginData{AccessToken: "token", User: api.User{ID: 1, RealName: "护士", EmployeeNo: "N001", CampusIDs: []int64{1, 2}, DefaultCampusID: 2}},
		campuses: testCampuses,
		projectsByCampus: map[int64][]api.Project{
			1: {{ID: 10, Name: "总院急诊", Enabled: true}},
			2: {{ID: 20, Name: "东院急诊", Enabled: true}},
		},
	}
	prefs := &memoryPrefs{campusID: 1}
	a := New(service, &memorySecrets{}, prefs)
	a.async = func(fn func()) { fn() }
	a.showLogin("")
	a.username, a.password, a.verified = "N001", "secret", true
	a.submitLogin()
	eventually(t, func() bool { return a.screen == screenWorkbench })
	if a.currentCampusID != 1 || service.lastBoundCampusID != 1 {
		t.Fatalf("应按本机保存院区加载项目: current=%d bound=%d", a.currentCampusID, service.lastBoundCampusID)
	}
	if len(a.projects) != 1 || a.projects[0].Name != "总院急诊" {
		t.Fatalf("工作台项目未按院区过滤: %#v", a.projects)
	}
	tt := ui.NewTester(a.View, 1280, 800)
	if !tt.HasText("当前院区") || !tt.HasText("总院（MAIN）") {
		t.Fatalf("工作台应显示院区切换器: %q", tt.Texts())
	}
	// 跳板透传当前院区。
	target, err := projectLaunchURL(api.Project{ID: 10, BaseURL: "https://business.example/app", SystemID: "ER"}, "token", a.currentCampusID)
	if err != nil || !strings.Contains(target, "campus_id=1") {
		t.Fatalf("跳板未透传 campus_id: %q %v", target, err)
	}
}

func TestLoginDegradesWhenCampusDirectoryMissing(t *testing.T) {
	// 后端未上线一期：院区目录 404、用户无 campusIds，登录退化为现状。
	service := &fakeAPI{
		login:       api.LoginData{AccessToken: "token", User: api.User{ID: 1, RealName: "管理员", EmployeeNo: "A001"}},
		campusesErr: &api.Error{Status: 404, Code: 404, Message: "资源不存在"},
		projects:    []api.Project{{ID: 2, Name: "急诊系统", Enabled: true}},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{campusID: 5})
	a.async = func(fn func()) { fn() }
	a.showLogin("")
	a.username, a.password, a.verified = "A001", "secret", true
	a.submitLogin()
	eventually(t, func() bool { return a.screen == screenWorkbench })
	if a.currentCampusID != 0 || service.lastBoundCampusID != 0 || a.campusesLoaded {
		t.Fatalf("旧后端应退化为不限院区: current=%d bound=%d loaded=%v", a.currentCampusID, service.lastBoundCampusID, a.campusesLoaded)
	}
	tt := ui.NewTester(a.View, 1280, 800)
	if tt.HasText("当前院区") || tt.HasText("全部院区") || !tt.HasText("急诊系统") {
		t.Fatalf("旧后端工作台不应出现院区切换器: %q", tt.Texts())
	}
}

func TestSwitchCampusRefreshesProjectsAndPersists(t *testing.T) {
	service := &fakeAPI{
		campuses: testCampuses,
		projectsByCampus: map[int64][]api.Project{
			1: {{ID: 10, Name: "总院急诊"}},
			2: {{ID: 20, Name: "东院急诊"}},
		},
	}
	prefs := &memoryPrefs{}
	a := New(service, &memorySecrets{}, prefs)
	a.async = func(fn func()) { fn() }
	a.campuses, a.campusesLoaded = testCampuses, true
	a.currentCampusID, a.campusSelection = 1, a.campusOptionLabel(1)
	a.showWorkbench("token", api.User{RealName: "护士", CampusIDs: []int64{1, 2}}, service.projectsByCampus[1], nil)

	a.switchCampus(2)
	if a.currentCampusID != 2 || prefs.campusID != 2 || len(a.projects) != 1 || a.projects[0].Name != "东院急诊" {
		t.Fatalf("切换院区未刷新项目/持久化: current=%d pref=%d projects=%#v", a.currentCampusID, prefs.campusID, a.projects)
	}
	// 不在归属内的院区不允许切换。
	a.switchCampus(3)
	if a.currentCampusID != 2 {
		t.Fatalf("不应切换到归属外院区: %d", a.currentCampusID)
	}
	// 刷新失败回滚。
	service.projectsErr = errors.New("网络错误")
	a.switchCampus(1)
	if a.currentCampusID != 2 || prefs.campusID != 2 || a.errorMessage == "" {
		t.Fatalf("切换失败应回滚: current=%d pref=%d error=%q", a.currentCampusID, prefs.campusID, a.errorMessage)
	}
}

func TestUserFormCampusSelectionPayload(t *testing.T) {
	service := &fakeAPI{
		campuses:    testCampuses,
		projects:    []api.Project{{ID: 2, Code: "ER", Name: "急诊系统"}},
		userOptions: api.UserAdminOptions{Departments: []api.DepartmentOption{{ID: 6, Name: "急诊科", Status: "0"}}},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.token, a.activeMenu = "token", api.PortalMenu{Path: "/users"}
	a.userProjectID = 2
	a.userOptions = api.UserAdminOptions{Departments: []api.DepartmentOption{{ID: 6, Name: "急诊科", Status: "0"}}}
	a.campuses, a.campusesLoaded = testCampuses, true

	row := map[string]any{"user_id": float64(31), "employee_no": "N001", "real_name": "张护士", "dept_id": float64(6), "status": "0", "campus_ids": "1,2", "default_campus_id": float64(2)}
	a.openUserForm(row)
	if len(a.userCampusChecks) != 3 || !a.userCampusChecks[0] || !a.userCampusChecks[1] || a.userCampusChecks[2] {
		t.Fatalf("用户院区勾选初始化错误: %v", a.userCampusChecks)
	}
	if a.userDefaultCampus != "东院区（EAST）" {
		t.Fatalf("默认院区初始化错误: %q", a.userDefaultCampus)
	}
	a.userCampusChecks[0] = false
	a.submitUser()
	if service.adminUpdateCalls != 1 || service.lastAdminValues["campusIds"] != "2" || service.lastAdminValues["defaultCampusId"] != "2" {
		t.Fatalf("用户院区保存参数错误: calls=%d values=%v", service.adminUpdateCalls, service.lastAdminValues)
	}

	// 目录未加载（旧后端）时不带院区字段，不清已有归属。
	a.campuses, a.campusesLoaded = nil, false
	service.campusesErr = &api.Error{Status: 404, Message: "资源不存在"}
	a.openUserForm(row)
	a.submitUser()
	if _, ok := service.lastAdminValues["campusIds"]; ok {
		t.Fatalf("旧后端不应带 campusIds: %v", service.lastAdminValues)
	}
}

func TestMenuFormCampusSelectionPayload(t *testing.T) {
	service := &fakeAPI{campuses: testCampuses}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.activeMenu = api.PortalMenu{Path: "/project-menus"}
	a.menuProjectID = 7
	a.campuses, a.campusesLoaded = testCampuses, true

	menu := api.ProjectMenu{ID: 8, ProjectID: 7, Name: "患者", MenuType: "C", ModuleCode: "PATIENT", Visible: "0", Status: "0", CampusIDs: []int64{1, 99}}
	a.openProjectMenuForm(&menu)
	if !a.menuCampusChecks[0] || a.menuCampusChecks[1] || len(a.menuUnknownCampusIDs) != 1 {
		t.Fatalf("菜单适用院区初始化错误: checks=%v unknown=%v", a.menuCampusChecks, a.menuUnknownCampusIDs)
	}
	a.menuCampusChecks[1] = true
	a.submitProjectMenu()
	eventually(t, func() bool { return service.projectMenuUpdateCalls == 1 })
	// 目录外院区 99 必须保留，不能被保存清掉。
	if got := service.lastProjectMenu.CampusIDs; len(got) != 3 || got[0] != 1 || got[1] != 2 || got[2] != 99 {
		t.Fatalf("菜单适用院区保存错误: %v", got)
	}

	// 全部取消勾选 = 全部院区适用（空集显式发送）。
	a.openProjectMenuForm(&menu)
	a.menuCampusChecks = []bool{false, false, false}
	a.menuUnknownCampusIDs = nil
	a.submitProjectMenu()
	eventually(t, func() bool { return service.projectMenuUpdateCalls == 2 })
	if len(service.lastProjectMenu.CampusIDs) != 0 {
		t.Fatalf("取消全部勾选应保存空集: %v", service.lastProjectMenu.CampusIDs)
	}
}

func TestFilterMenusForCampusKeepsAncestors(t *testing.T) {
	menus := []api.ProjectMenu{
		{ID: 1, Name: "目录", MenuType: "M", CampusIDs: []int64{2}},
		{ID: 2, ParentID: 1, Name: "总院菜单", MenuType: "C", CampusIDs: []int64{1}},
		{ID: 3, ParentID: 1, Name: "东院菜单", MenuType: "C", CampusIDs: []int64{2}},
		{ID: 4, Name: "通用菜单", MenuType: "C"},
	}
	filtered := filterMenusForCampus(menus, 1)
	names := []string{}
	for _, menu := range filtered {
		names = append(names, menu.Name)
	}
	// 总院菜单适用、通用菜单适用，父目录因下级可见而保留，东院菜单过滤。
	if strings.Join(names, ",") != "目录,总院菜单,通用菜单" {
		t.Fatalf("按院区过滤错误: %v", names)
	}
	if len(filterMenusForCampus(menus, 0)) != 4 {
		t.Fatal("不限院区应返回全部菜单")
	}
}

func TestCampusMenuChanges(t *testing.T) {
	menus := []api.ProjectMenu{
		{ID: 1, Name: "通用", CampusIDs: nil},
		{ID: 2, Name: "总院专属", CampusIDs: []int64{1}},
		{ID: 3, Name: "东院专属", CampusIDs: []int64{2}},
		{ID: 4, Name: "总东共用", CampusIDs: []int64{1, 2}},
	}
	// 配置总院(1)：通用保持、总院专属保持、东院专属勾上、总东共用取消。
	checks := []bool{true, true, true, false}
	updates, err := campusMenuChanges(menus, checks, 1, testCampuses)
	if err != nil || len(updates) != 2 {
		t.Fatalf("院区菜单变更计算错误: updates=%#v err=%v", updates, err)
	}
	if updates[0].ID != 3 || len(updates[0].CampusIDs) != 2 {
		t.Fatalf("勾上东院专属应追加总院: %#v", updates[0])
	}
	if updates[1].ID != 4 || len(updates[1].CampusIDs) != 1 || updates[1].CampusIDs[0] != 2 {
		t.Fatalf("取消总东共用应只剩东院: %#v", updates[1])
	}
	// 取消通用菜单对总院的适用 -> 限定为其他院区。
	updates, err = campusMenuChanges(menus[:1], []bool{false}, 1, testCampuses)
	if err != nil || len(updates) != 1 || len(updates[0].CampusIDs) != 2 {
		t.Fatalf("取消通用菜单应限定其他院区: %#v %v", updates, err)
	}
	// 取消仅限定本院区的菜单会被拦截（变空 = 全部适用，与意图相反）。
	if _, err = campusMenuChanges(menus[1:2], []bool{false}, 1, testCampuses); err == nil {
		t.Fatal("取消本院区专属菜单应被拦截")
	}
	// 目录里没有其他院区时，取消通用菜单被拦截。
	if _, err = campusMenuChanges(menus[:1], []bool{false}, 1, testCampuses[:1]); err == nil {
		t.Fatal("无其他院区时取消通用菜单应被拦截")
	}
}

func TestCampusMenuConfigSubmit(t *testing.T) {
	permissions := api.AdminPermissions{Read: true, Update: true}
	service := &fakeAPI{
		campuses: testCampuses,
		projects: []api.Project{{ID: 7, Code: "ER", Name: "急诊系统"}},
		projectMenuOptions: map[int64]api.ProjectMenuAdminOptions{
			7: {Permissions: permissions, Menus: []api.ProjectMenu{
				{ID: 1, Name: "通用菜单", MenuType: "C", ModuleCode: "A", Visible: "0", Status: "0"},
				{ID: 2, Name: "东院菜单", MenuType: "C", ModuleCode: "B", Visible: "0", Status: "0", CampusIDs: []int64{2}},
			}},
		},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.token = "token"
	a.projects = service.projects
	a.openCampusMenuConfig(map[string]any{"campus_id": float64(1), "name": "总院"})
	if !a.campusMenuOpen || len(a.campusMenuChecks) != 2 || !a.campusMenuChecks[0] || a.campusMenuChecks[1] {
		t.Fatalf("院区菜单配置初始化错误: open=%v checks=%v error=%q", a.campusMenuOpen, a.campusMenuChecks, a.campusMenuError)
	}
	a.campusMenuChecks[1] = true
	a.submitCampusMenuConfig()
	if service.projectMenuUpdateCalls != 1 || service.lastProjectMenu.ID != 2 || len(service.lastProjectMenu.CampusIDs) != 2 {
		t.Fatalf("院区菜单保存错误: calls=%d menu=%#v error=%q", service.projectMenuUpdateCalls, service.lastProjectMenu, a.campusMenuError)
	}
}
