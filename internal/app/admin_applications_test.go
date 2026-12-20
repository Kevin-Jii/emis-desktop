package app

import (
	"strings"
	"testing"

	"emis-desktop/internal/api"
)

func TestBusinessApplicationCreateAndUpdatePayload(t *testing.T) {
	service := &fakeAPI{}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.activeMenu = api.PortalMenu{Path: "/projects"}
	a.applicationCenterOpen, a.applicationProjectID = true, 7
	a.openBusinessApplicationForm(nil)
	a.applicationKey, a.applicationName, a.applicationIcon = "nurse-workstation", "护士工作站", "user-filled"
	a.applicationColor, a.applicationSoftColor, a.applicationOrder, a.applicationDefaultPath = "#16856f", "#e8f6f2", "20", "/nurse/orders"
	a.submitBusinessApplication()
	eventually(t, func() bool { return service.applicationCreateCalls == 1 })
	if service.lastAdminProjectID != 7 || service.lastApplication.Color != "#16856F" || service.lastApplication.Order != 20 || !service.lastApplication.Enabled {
		t.Fatalf("应用创建 payload 错误: project=%d app=%#v", service.lastAdminProjectID, service.lastApplication)
	}

	application := api.BusinessApplication{ID: 8, ProjectID: 7, Key: "doctor", Name: "医生站", IconKey: "first-aid-kit", Color: "#2878D0", SoftColor: "#EAF3FC", Version: 3, Enabled: true}
	a.openBusinessApplicationForm(&application)
	a.applicationName = "医生工作站"
	a.submitBusinessApplication()
	eventually(t, func() bool { return service.applicationUpdateCalls == 1 })
	if service.lastApplication.ID != 8 || service.lastApplication.Key != "doctor" || service.lastApplication.Version != 3 || service.lastApplication.Name != "医生工作站" {
		t.Fatalf("应用更新 payload 错误: %#v", service.lastApplication)
	}
}

func TestBusinessApplicationDeleteAndCrossCampusCopy(t *testing.T) {
	catalog := []api.BusinessApplicationCatalogItem{
		{SourceProjectID: 9, SourceProjectName: "护理项目", SourceCampusName: "东院", Application: api.BusinessApplication{ID: 8, Key: "nursing", Name: "护理工作站", IconKey: "user-filled", Color: "#16856F", SoftColor: "#E8F6F2", Order: 20, Enabled: true, Version: 6}, MenuCount: 3},
		{SourceProjectID: 10, Application: api.BusinessApplication{ID: 10, Key: "existing", Name: "已存在"}, AlreadyAdded: true},
	}
	service := &fakeAPI{applicationCatalog: catalog}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.activeMenu = api.PortalMenu{Path: "/projects"}
	a.applicationCenterOpen, a.applicationProjectID = true, 7
	a.requestBusinessApplicationDelete(api.BusinessApplication{ID: 4, Name: "旧应用"})
	a.confirmBusinessApplicationDelete()
	eventually(t, func() bool { return service.applicationDeleteCalls == 1 })
	if service.lastAdminProjectID != 7 || service.lastAdminID != 4 || a.applicationDeleteOpen {
		t.Fatalf("应用删除错误: project=%d id=%d open=%v", service.lastAdminProjectID, service.lastAdminID, a.applicationDeleteOpen)
	}

	a.openBusinessApplicationCatalog()
	if len(a.applicationCatalog) != 2 {
		t.Fatalf("跨院区目录未加载: %#v", a.applicationCatalog)
	}
	a.selectBusinessApplicationCatalog(1)
	if a.applicationCatalogSelected != -1 {
		t.Fatal("已添加模板不得选择")
	}
	a.selectBusinessApplicationCatalog(0)
	if a.applicationKey != "nursing" || a.applicationName != "护理工作站" {
		t.Fatalf("模板未填入表单: key=%q name=%q", a.applicationKey, a.applicationName)
	}
	a.applicationKey, a.applicationName = "nursing-copy", "护理工作站副本"
	a.copyBusinessApplication()
	eventually(t, func() bool { return service.applicationCopyCalls == 1 })
	input := service.lastApplicationCopy
	if service.lastAdminProjectID != 7 || input.SourceProjectID != 9 || input.SourceApplicationID != 8 || input.SourceVersion != 6 || !input.CopyMenus || input.Application.Key != "nursing-copy" || input.Application.ID != 0 || input.Application.Version != 0 {
		t.Fatalf("跨院区复制 payload 错误: project=%d input=%#v", service.lastAdminProjectID, input)
	}
}

func TestBusinessApplicationCatalogOldLoadIsDiscardedAfterClose(t *testing.T) {
	service := &fakeAPI{applicationCatalog: []api.BusinessApplicationCatalogItem{{SourceProjectID: 9, Application: api.BusinessApplication{ID: 8, Name: "旧目录"}}}}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.activeMenu = api.PortalMenu{Path: "/projects"}
	a.applicationCenterOpen, a.applicationProjectID = true, 7
	var queued []func()
	a.async = func(fn func()) { queued = append(queued, fn) }
	a.openBusinessApplicationCatalog()
	a.applicationCatalogOpen = false
	a.applicationGeneration++
	queued[0]()
	if len(a.applicationCatalog) != 0 {
		t.Fatalf("关闭后的旧目录结果不应回写: %#v", a.applicationCatalog)
	}
}

func TestBusinessApplicationOldLoadDoesNotReopenClosedCenter(t *testing.T) {
	service := &fakeAPI{applicationOptions: api.BusinessApplicationAdminOptions{Applications: []api.BusinessApplication{{ID: 1, Name: "旧结果"}}}}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.activeMenu = api.PortalMenu{Path: "/projects"}
	var queued []func()
	a.async = func(fn func()) { queued = append(queued, fn) }
	a.openApplicationCenter(api.Project{ID: 7, Name: "急诊"})
	a.closeApplicationCenter()
	if len(queued) != 1 {
		t.Fatalf("预期一个加载任务，实际 %d", len(queued))
	}
	queued[0]()
	if a.applicationCenterOpen || len(a.applicationOptions.Applications) != 0 {
		t.Fatalf("关闭后的旧加载结果不应回写: open=%v options=%#v", a.applicationCenterOpen, a.applicationOptions)
	}
}

func TestBusinessApplicationFormValidation(t *testing.T) {
	a := New(&fakeAPI{}, &memorySecrets{}, &memoryPrefs{})
	a.applicationCenterOpen, a.applicationProjectID = true, 7
	a.openBusinessApplicationForm(nil)
	a.applicationName, a.applicationKey, a.applicationIcon, a.applicationOrder = "应用", "demo", "icon", "10000"
	a.submitBusinessApplication()
	if !strings.Contains(a.applicationError, "9999") {
		t.Fatalf("非法排序应被拒绝: %q", a.applicationError)
	}
}

func TestProjectMenuCreateUpdateAndDeleteState(t *testing.T) {
	service := &fakeAPI{}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.activeMenu = api.PortalMenu{Path: "/project-menus"}
	a.menuProjectID = 7
	a.menuOptions = api.ProjectMenuAdminOptions{Menus: []api.ProjectMenu{{ID: 3, Name: "父菜单", MenuType: "M"}}}
	a.openProjectMenuForm(nil)
	a.menuName, a.menuModule, a.menuType, a.menuParent = "导出", "patient", "F", "父菜单（#3）"
	a.menuAction, a.menuOrder, a.menuVisible, a.menuStatus = "export", "2", "隐藏", "停用"
	a.submitProjectMenu()
	eventually(t, func() bool { return service.projectMenuCreateCalls == 1 })
	if service.lastAdminProjectID != 7 || service.lastProjectMenu.ParentID != 3 || service.lastProjectMenu.CustomAction != "export" || service.lastProjectMenu.Visible != "1" || service.lastProjectMenu.Status != "1" {
		t.Fatalf("项目菜单创建 payload 错误: project=%d menu=%#v", service.lastAdminProjectID, service.lastProjectMenu)
	}
	menu := api.ProjectMenu{ID: 8, ProjectID: 7, Name: "患者", MenuType: "C", ModuleCode: "PATIENT", Order: 1, Visible: "0", Status: "0"}
	a.openProjectMenuForm(&menu)
	a.menuName = "患者列表"
	a.submitProjectMenu()
	eventually(t, func() bool { return service.projectMenuUpdateCalls == 1 })
	if service.lastProjectMenu.ID != 8 || service.lastProjectMenu.Name != "患者列表" {
		t.Fatalf("项目菜单更新错误: %#v", service.lastProjectMenu)
	}
	a.requestProjectMenuDelete(menu)
	a.confirmProjectMenuDelete()
	eventually(t, func() bool { return service.projectMenuDeleteCalls == 1 })
	if service.lastAdminID != 8 {
		t.Fatalf("项目菜单删除 ID 错误: %d", service.lastAdminID)
	}
}

func TestProjectMenuFormValidation(t *testing.T) {
	a := New(&fakeAPI{}, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.menuProjectID = 7
	a.openProjectMenuForm(nil)
	a.menuName, a.menuModule, a.menuType, a.menuOrder = "按钮", "PATIENT", "F", "-1"
	a.submitProjectMenu()
	if a.menuError == "" {
		t.Fatal("负排序必须在客户端被拒绝")
	}
	a.menuOrder, a.menuAction = "0", ""
	a.submitProjectMenu()
	if !strings.Contains(a.menuError, "动作") {
		t.Fatalf("按钮动作应必填: %q", a.menuError)
	}
}

func TestProjectMenuProjectSwitchDiscardsOldLoadAndMutation(t *testing.T) {
	service := &fakeAPI{projectMenuOptions: map[int64]api.ProjectMenuAdminOptions{
		2: {Menus: []api.ProjectMenu{{ID: 2, Name: "旧项目菜单"}}},
		3: {Menus: []api.ProjectMenu{{ID: 3, Name: "新项目菜单"}}},
	}}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.activeMenu = api.PortalMenu{Path: "/project-menus"}
	a.projects = []api.Project{{ID: 2, Name: "急诊"}, {ID: 3, Name: "病历"}}
	a.menuProjectID, a.menuProjectSelection = 2, "2  急诊"
	var queued []func()
	a.async = func(fn func()) { queued = append(queued, fn) }
	a.loadProjectMenusAdmin()
	a.selectMenuProject("3  病历")
	if len(queued) != 2 {
		t.Fatalf("预期两个菜单加载任务，实际 %d", len(queued))
	}
	queued[1]()
	queued[0]()
	if a.menuProjectID != 3 || len(a.menuOptions.Menus) != 1 || a.menuOptions.Menus[0].Name != "新项目菜单" {
		t.Fatalf("旧项目加载污染当前状态: project=%d options=%#v", a.menuProjectID, a.menuOptions)
	}

	queued = nil
	a.openProjectMenuForm(nil)
	a.menuName, a.menuModule, a.menuType, a.menuOrder = "新菜单", "NEW", "C", "0"
	a.submitProjectMenu()
	a.selectMenuProject("2  急诊")
	if len(queued) != 2 {
		t.Fatalf("预期菜单提交和切换加载任务，实际 %d", len(queued))
	}
	queued[1]()
	queued[0]()
	if a.menuProjectID != 2 || a.menuFormOpen || len(a.menuOptions.Menus) != 1 || a.menuOptions.Menus[0].Name != "旧项目菜单" || a.menuError != "" {
		t.Fatalf("旧 mutation 回调污染新项目: project=%d form=%v options=%#v error=%q", a.menuProjectID, a.menuFormOpen, a.menuOptions, a.menuError)
	}
}

func TestProjectMenuTreeBuildsDepthFirstHierarchy(t *testing.T) {
	menus := []api.ProjectMenu{
		{ID: 3, ParentID: 10, Order: 2}, {ID: 2, ParentID: 0, Order: 2},
		{ID: 10, ParentID: 0, Order: 1}, {ID: 4, ParentID: 10, Order: 1}, {ID: 5, ParentID: 4, Order: 1},
	}
	got := projectMenuTree(menus)
	wantIDs, wantDepths := []int64{10, 4, 5, 3, 2}, []int{0, 1, 2, 1, 0}
	for i, id := range wantIDs {
		if got[i].Menu.ID != id || got[i].Depth != wantDepths[i] {
			t.Fatalf("菜单 DFS 层级错误: got=%v", got)
		}
	}
	if descendants := projectMenuDescendants(menus, 10); !descendants[10] || !descendants[4] || !descendants[5] || !descendants[3] || descendants[2] {
		t.Fatalf("后代集合错误: %v", descendants)
	}
	if got := projectMenuParentCandidates(menus, 0); len(got) != len(menus) {
		t.Fatalf("新增菜单应允许选择所有非按钮父级: %#v", got)
	}
	if got := projectMenuParentCandidates(menus, 10); len(got) != 1 || got[0].Menu.ID != 2 {
		t.Fatalf("编辑菜单必须排除自身及全部后代: %#v", got)
	}
}

func TestProjectMenuTreeDefendsAgainstOrphansAndCycles(t *testing.T) {
	got := projectMenuTree([]api.ProjectMenu{{ID: 1, ParentID: 2}, {ID: 2, ParentID: 1}, {ID: 3, ParentID: 99}})
	if len(got) != 3 {
		t.Fatalf("孤儿或循环节点不应消失: %#v", got)
	}
}

func TestProjectMenuVisibleTreeHidesCollapsedDescendants(t *testing.T) {
	menus := []api.ProjectMenu{
		{ID: 10, ParentID: 0, Order: 1, Name: "门诊"},
		{ID: 4, ParentID: 10, Order: 1, Name: "分诊"},
		{ID: 5, ParentID: 4, Order: 1, Name: "登记"},
		{ID: 3, ParentID: 10, Order: 2, Name: "就诊"},
		{ID: 2, ParentID: 0, Order: 2, Name: "系统"},
	}
	has := projectMenuHasChildren(menus)
	if !has[10] || !has[4] || has[5] || has[3] || has[2] {
		t.Fatalf("子节点标记错误: %v", has)
	}
	got := projectMenuVisibleTree(menus, map[int64]bool{10: true})
	if len(got) != 2 || got[0].Menu.ID != 10 || got[1].Menu.ID != 2 {
		t.Fatalf("折叠根节点后仍应只显示根级: %#v", got)
	}
	got = projectMenuVisibleTree(menus, map[int64]bool{4: true})
	ids := make([]int64, len(got))
	for i, node := range got {
		ids[i] = node.Menu.ID
	}
	if len(ids) != 4 || ids[0] != 10 || ids[1] != 4 || ids[2] != 3 || ids[3] != 2 {
		t.Fatalf("折叠中间节点应只隐藏其后代: %v", ids)
	}
}

func TestProjectMenuTypeLabelsRoundTrip(t *testing.T) {
	if projectMenuTypeCode(projectMenuTypeLabel("M")) != "M" || projectMenuTypeName("F") != "按钮" || projectMenuTypeCode("C") != "C" {
		t.Fatalf("菜单类型提示映射错误")
	}
}

func TestProjectMenuProjectSwitchClearsCollapsedState(t *testing.T) {
	a := New(&fakeAPI{}, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.menuProjectID = 1
	a.menuCollapsed = map[int64]bool{10: true}
	a.selectMenuProject("2  急救")
	if a.menuProjectID != 2 {
		t.Fatalf("未切换项目: %d", a.menuProjectID)
	}
	if len(a.menuCollapsed) != 0 {
		t.Fatalf("切换项目后应清空折叠状态: %v", a.menuCollapsed)
	}
}

func TestMedicationAdminCRUDAndProjectSwitch(t *testing.T) {
	service := &fakeAPI{
		projects:       []api.Project{{ID: 2, Code: "ER", Name: "急诊"}, {ID: 3, Code: "FA", Name: "急救"}},
		adminResources: []api.AdminResource{{Key: "medications", Permissions: api.AdminPermissions{Read: true, Create: true, Update: true, Delete: true}}},
		adminRowsByProject: map[int64]api.AdminRows{
			2: {Rows: []map[string]any{{"medication_id": 5, "drug_code": "A001", "drug_name": "阿莫西林", "generic_name": "阿莫西林", "specification": "0.25g", "dosage_form": "胶囊", "manufacturer": "示例药厂", "status": "0"}}, Total: 1},
			3: {Rows: []map[string]any{{"medication_id": 8, "drug_code": "B002", "drug_name": "头孢克肟", "status": "0"}}, Total: 1},
		},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.openPlatformMenu(api.PortalMenu{Path: "/medications", Name: "药品管理"})
	if a.medicationProjectID != 2 || service.lastAdminProjectID != 2 || a.adminTotal != 1 {
		t.Fatalf("药品列表未按默认项目加载: selected=%d request=%d total=%d", a.medicationProjectID, service.lastAdminProjectID, a.adminTotal)
	}
	a.openMedicationForm(nil)
	a.medicationCode, a.medicationName, a.medicationGenericName, a.medicationSpecification = "C003", "布洛芬", "布洛芬", "0.2g"
	a.medicationDosageForm, a.medicationUnit, a.medicationManufacturer, a.medicationCategory = "片剂", "片", "示例药厂", "解热镇痛"
	a.submitMedication()
	eventually(t, func() bool { return service.adminCreateCalls == 1 })
	if service.lastAdminResource != "medications" || service.lastAdminValues["projectId"] != "2" || service.lastAdminValues["drugCode"] != "C003" || service.lastAdminValues["drugName"] != "布洛芬" || service.lastAdminValues["status"] != "0" || a.medicationFormOpen {
		t.Fatalf("药品创建错误: resource=%q values=%v open=%v", service.lastAdminResource, service.lastAdminValues, a.medicationFormOpen)
	}
	a.openMedicationForm(map[string]any{"medication_id": 5, "drug_code": "A001", "drug_name": "阿莫西林", "status": "0", "remark": "旧说明"})
	a.medicationCode, a.medicationName, a.medicationStatus, a.medicationRemark = "HACKED", "阿莫西林胶囊", "停用", "已停用"
	a.submitMedication()
	eventually(t, func() bool { return service.adminUpdateCalls == 1 })
	if service.lastAdminID != 5 || service.lastAdminValues["drugCode"] != "A001" || service.lastAdminValues["drugName"] != "阿莫西林胶囊" || service.lastAdminValues["status"] != "1" || service.lastAdminValues["projectId"] != "2" {
		t.Fatalf("药品更新错误: id=%d values=%v", service.lastAdminID, service.lastAdminValues)
	}
	a.openMedicationForm(map[string]any{"medication_id": 5, "drug_code": "A001", "drug_name": "阿莫西林"})
	a.selectMedicationProject(3)
	if a.medicationProjectID != 3 || service.lastAdminProjectID != 3 || a.medicationFormOpen || a.adminPage != 0 || a.adminTotal != 1 {
		t.Fatalf("药品项目切换错误: selected=%d request=%d open=%v page=%d total=%d", a.medicationProjectID, service.lastAdminProjectID, a.medicationFormOpen, a.adminPage, a.adminTotal)
	}
	a.requestDelete("medications", 8, "头孢克肟（B002）")
	a.confirmDelete()
	eventually(t, func() bool { return service.adminDeleteCalls == 1 })
	if service.lastAdminResource != "medications" || service.lastAdminID != 8 || service.lastAdminProjectID != 3 {
		t.Fatalf("药品 scoped 删除错误: resource=%q id=%d project=%d", service.lastAdminResource, service.lastAdminID, service.lastAdminProjectID)
	}
}

func TestMedicationFormValidationAndStaleLoad(t *testing.T) {
	a := New(&fakeAPI{projects: []api.Project{{ID: 2, Code: "ER", Name: "急诊"}}}, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.openPlatformMenu(api.PortalMenu{Path: "/medications", Name: "药品管理"})
	a.openMedicationForm(nil)
	a.submitMedication()
	if !strings.Contains(a.adminError, "药品编码") {
		t.Fatalf("空编码应被拒绝: %q", a.adminError)
	}

	service := &fakeAPI{
		projects:       []api.Project{{ID: 2, Code: "ER", Name: "急诊"}, {ID: 3, Code: "FA", Name: "急救"}},
		adminResources: []api.AdminResource{{Key: "medications", Permissions: api.AdminPermissions{Read: true}}},
		adminRowsByProject: map[int64]api.AdminRows{
			2: {Rows: []map[string]any{{"medication_id": 5, "drug_name": "旧项目药品"}}, Total: 1},
			3: {Rows: []map[string]any{{"medication_id": 8, "drug_name": "新项目药品"}}, Total: 1},
		},
	}
	a = New(service, &memorySecrets{}, &memoryPrefs{})
	var queued []func()
	a.async = func(fn func()) { queued = append(queued, fn) }
	a.openPlatformMenu(api.PortalMenu{Path: "/medications", Name: "药品管理"})
	if len(queued) != 1 {
		t.Fatalf("预期一个加载任务，实际 %d", len(queued))
	}
	a.selectMedicationProject(3)
	if len(queued) != 2 {
		t.Fatalf("项目切换后应追加加载任务，实际 %d", len(queued))
	}
	queued[0]()
	if a.medicationProjectID != 3 || a.adminTotal != 0 {
		t.Fatalf("过期加载结果不应回写: project=%d total=%d rows=%v", a.medicationProjectID, a.adminTotal, a.adminRows)
	}
	queued[1]()
	if a.medicationProjectID != 3 || a.adminTotal != 1 || adminString(a.adminRows[0]["drug_name"]) != "新项目药品" {
		t.Fatalf("最新项目结果未写入: project=%d total=%d rows=%v", a.medicationProjectID, a.adminTotal, a.adminRows)
	}
}

func TestBusinessApplicationMenuTreeBuildsHierarchyAndDefendsCycles(t *testing.T) {
	parent := int64(1)
	unknown := int64(90)
	self := int64(8)
	menus := []api.BusinessApplicationMenu{
		{ID: 2, Key: "triage", Title: "分诊", NodeType: "PAGE", ParentMenuID: &parent, Order: 20},
		{ID: 1, Key: "outpatient", Title: "门诊", NodeType: "DIRECTORY", Order: 10},
		{ID: 3, Key: "board", Title: "看板", NodeType: "PAGE", ParentMenuID: &parent, Order: 10},
		{ID: 8, Key: "loop", Title: "循环", NodeType: "PAGE", ParentMenuID: &self, Order: 1},
		{ID: 9, Key: "orphan", Title: "孤儿", NodeType: "PAGE", ParentMenuID: &unknown, Order: 1},
	}
	got := businessApplicationMenuTree(menus)
	if len(got) != 5 || got[0].Menu.Key != "loop" || got[0].Depth != 0 || got[1].Menu.Key != "orphan" || got[1].Depth != 0 || got[2].Menu.Key != "outpatient" || got[2].Depth != 0 || got[3].Menu.Key != "board" || got[3].Depth != 1 || got[4].Menu.Key != "triage" || got[4].Depth != 1 {
		t.Fatalf("菜单树层级错误: %#v", got)
	}
	keys := map[string]bool{}
	for _, node := range got {
		keys[node.Menu.Key] = true
	}
	if !keys["loop"] || !keys["orphan"] {
		t.Fatalf("循环和孤儿节点应仍被展示: %#v", got)
	}
}

func TestBusinessApplicationMenuCRUDValidationAndReorder(t *testing.T) {
	parentID := int64(1)
	service := &fakeAPI{
		applicationOptions: api.BusinessApplicationAdminOptions{
			Permissions: api.AdminPermissions{Read: true, Create: true, Update: true, Delete: true},
			Applications: []api.BusinessApplication{{
				ID: 6, Name: "护理工作站", Key: "nursing",
				Menus: []api.BusinessApplicationMenu{
					{ID: 1, Key: "outpatient", Title: "门诊", NodeType: "DIRECTORY", Order: 10, Version: 3, Enabled: true, NavigationVisible: true, IconKey: "list-tree"},
					{ID: 2, Key: "board", Title: "看板", NodeType: "PAGE", ParentMenuID: &parentID, Path: "/board", ComponentKey: "nurse-board", PermissionModule: "NURSE_BOARD", PermissionMask: 1, Order: 10, Version: 4, Enabled: true, NavigationVisible: true, IconKey: "file-text", ButtonPermissions: []api.BusinessApplicationMenuButtonPermission{{ID: 11, Code: "PRINT", Name: "打印"}}},
					{ID: 3, Key: "triage", Title: "分诊", NodeType: "PAGE", ParentMenuID: &parentID, Path: "/triage", ComponentKey: "triage-page", Order: 20, Version: 5, Enabled: true, NavigationVisible: true, IconKey: "file-text"},
				},
			}},
		},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.activeMenu = api.PortalMenu{Path: "/projects"}
	a.applicationCenterOpen, a.applicationProjectID = true, 7
	a.applicationOptions = service.applicationOptions
	a.openBusinessApplicationMenus(service.applicationOptions.Applications[0])
	if !a.applicationMenuOpen || a.applicationMenuAppID != 6 {
		t.Fatalf("未打开应用菜单页: open=%v id=%d", a.applicationMenuOpen, a.applicationMenuAppID)
	}
	a.openBusinessApplicationMenuForm(nil)
	a.submitBusinessApplicationMenu()
	if !strings.Contains(a.applicationError, "菜单名称") {
		t.Fatalf("空名称应被拒绝: %q", a.applicationError)
	}
	a.applicationMenuTitle, a.applicationMenuKey, a.applicationMenuPath, a.applicationMenuComponent = "入院评估", "admission-eval", "/admission", "admission-page"
	a.applicationMenuModule = "ADMISSION"
	a.applicationMenuParent = "门诊（outpatient）"
	a.applicationMenuPermissionChecks = []bool{true, true, false, false, false, false}
	a.applicationMenuButtonCode, a.applicationMenuButtonName = "print_sheet", "打印单"
	a.addBusinessApplicationMenuButton()
	if len(a.applicationMenuButtons) != 1 || a.applicationMenuButtons[0].Code != "PRINT_SHEET" {
		t.Fatalf("新增按钮未规范化: %#v", a.applicationMenuButtons)
	}
	a.submitBusinessApplicationMenu()
	eventually(t, func() bool { return service.applicationMenuCreateCalls == 1 })
	created := service.lastApplicationMenu
	if service.lastAdminProjectID != 7 || service.lastAdminID != 6 || created.Key != "admission-eval" || created.NodeType != "PAGE" || created.Path != "/admission" || created.PermissionModule != "ADMISSION" || created.PermissionMask != 3 || created.ParentMenuID == nil || *created.ParentMenuID != 1 || len(created.ButtonPermissions) != 1 || created.ButtonPermissions[0].Code != "PRINT_SHEET" || a.applicationMenuFormOpen {
		t.Fatalf("创建应用菜单错误: %#v open=%v", created, a.applicationMenuFormOpen)
	}

	a.openBusinessApplicationMenuForm(&service.applicationOptions.Applications[0].Menus[1])
	if a.applicationMenuParent != "门诊（outpatient）" || a.applicationMenuButtons[0].ID != 11 {
		t.Fatalf("编辑回填错误: parent=%q buttons=%#v", a.applicationMenuParent, a.applicationMenuButtons)
	}
	a.applicationMenuTitle, a.applicationMenuPermissionChecks[2] = "护理看板", true
	a.applicationMenuButtonCode, a.applicationMenuButtonName = "EXPORT", "导出"
	a.addBusinessApplicationMenuButton()
	a.submitBusinessApplicationMenu()
	eventually(t, func() bool { return service.applicationMenuUpdateCalls == 1 })
	updated := service.lastApplicationMenu
	if updated.ID != 2 || updated.Title != "护理看板" || updated.Version != 4 || updated.PermissionMask != 5 || updated.Key != "board" || len(updated.ButtonPermissions) != 2 {
		t.Fatalf("更新应用菜单错误: %#v", updated)
	}

	a.openBusinessApplicationMenuForm(nil)
	a.applicationMenuNodeType, a.applicationMenuTitle, a.applicationMenuKey, a.applicationMenuIcon = "目录", "住院", "inpatient", "list-tree"
	a.submitBusinessApplicationMenu()
	eventually(t, func() bool { return service.applicationMenuCreateCalls == 2 })
	if service.lastApplicationMenu.NodeType != "DIRECTORY" || service.lastApplicationMenu.Path != "" || service.lastApplicationMenu.ParentMenuID != nil || len(service.lastApplicationMenu.ButtonPermissions) != 0 {
		t.Fatalf("目录菜单不得带路径或权限: %#v", service.lastApplicationMenu)
	}

	a.moveBusinessApplicationMenu(3, -1)
	eventually(t, func() bool { return service.applicationMenuReorderCalls == 1 })
	items := service.lastApplicationMenuReorder.Menus
	if len(items) != 2 || items[0].MenuID != 3 || items[0].Order != 10 || items[0].Version != 5 || items[1].MenuID != 2 || items[1].Order != 20 || items[1].Version != 4 {
		t.Fatalf("同级重排错误: %#v", items)
	}

	a.requestBusinessApplicationMenuDelete(api.BusinessApplicationMenu{ID: 3, Key: "triage", Title: "分诊"})
	a.confirmBusinessApplicationMenuDelete()
	eventually(t, func() bool { return service.applicationMenuDeleteCalls == 1 })
	if service.lastApplicationMenu.ID != 3 || service.lastAdminID != 6 || service.lastAdminProjectID != 7 {
		t.Fatalf("删除应用菜单错误: %#v project=%d app=%d", service.lastApplicationMenu, service.lastAdminProjectID, service.lastAdminID)
	}
}

func TestBusinessApplicationMenuStaleMutationIsIgnored(t *testing.T) {
	service := &fakeAPI{
		applicationOptions: api.BusinessApplicationAdminOptions{
			Permissions:  api.AdminPermissions{Create: true, Update: true, Delete: true},
			Applications: []api.BusinessApplication{{ID: 6, Name: "护理工作站", Menus: []api.BusinessApplicationMenu{{ID: 2, Key: "board", Title: "看板", NodeType: "PAGE", Path: "/board", ComponentKey: "nurse-board", IconKey: "file-text", Version: 4}}}},
		},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	var queued []func()
	a.async = func(fn func()) { queued = append(queued, fn) }
	a.activeMenu = api.PortalMenu{Path: "/projects"}
	a.applicationCenterOpen, a.applicationProjectID = true, 7
	a.applicationOptions = service.applicationOptions
	a.openBusinessApplicationMenus(service.applicationOptions.Applications[0])
	if len(queued) != 1 {
		t.Fatalf("打开菜单页应触发一次加载，实际 %d", len(queued))
	}
	queued[0]()
	queued = nil
	a.openBusinessApplicationMenuForm(&service.applicationOptions.Applications[0].Menus[0])
	a.applicationMenuTitle = "新看板"
	a.submitBusinessApplicationMenu()
	if len(queued) != 1 {
		t.Fatalf("预期一个保存任务，实际 %d", len(queued))
	}
	a.closeBusinessApplicationMenus()
	queued[0]()
	if service.applicationMenuUpdateCalls != 1 {
		t.Fatalf("过期回调前请求仍应发出: calls=%d", service.applicationMenuUpdateCalls)
	}
	if a.applicationMenuOpen || a.applicationMenuFormOpen || !a.applicationCenterOpen {
		t.Fatalf("关闭菜单页后的旧保存结果不应回写: open=%v form=%v center=%v", a.applicationMenuOpen, a.applicationMenuFormOpen, a.applicationCenterOpen)
	}
}
