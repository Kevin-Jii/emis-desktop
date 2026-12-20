package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"emis-desktop/internal/api"
	"github.com/egoist/mygo/ui"
)

type stubFileDialog struct {
	openPath, savePath string
	openErr, saveErr   error
	openCalls          int
	saveCalls          int
}

func (s *stubFileDialog) OpenExcel(string) (string, error) {
	s.openCalls++
	return s.openPath, s.openErr
}

func (s *stubFileDialog) SaveExcel(string, string) (string, error) {
	s.saveCalls++
	return s.savePath, s.saveErr
}

func (s *stubFileDialog) OpenFile(string) (string, error) {
	return s.OpenExcel("")
}

func (s *stubFileDialog) SaveFile(string, string) (string, error) {
	return s.SaveExcel("", "")
}

func TestKnowledgeDictionaryAdminCRUDAndProjectSwitch(t *testing.T) {
	service := &fakeAPI{
		projects: []api.Project{{ID: 2, Code: "ER", Name: "急诊"}, {ID: 3, Code: "FA", Name: "急救"}},
		dictionaries: map[string]map[int64]api.KnowledgeDictionaryPage{
			"surgery-dictionary": {
				2: {Entries: []api.KnowledgeDictionaryEntry{{ID: 5, Code: "47.01", Name: "阑尾切除术", Status: "0", Version: 1}}, Total: 1, Page: 1, PageSize: 50, TotalPages: 1, Permissions: api.AdminPermissions{Read: true, Create: true, Update: true, Delete: true}},
				3: {Entries: []api.KnowledgeDictionaryEntry{{ID: 8, Code: "54.21", Name: "腹腔镜检查", Status: "0", Version: 2}}, Total: 1, Page: 1, PageSize: 50, TotalPages: 1, Permissions: api.AdminPermissions{Read: true, Create: true, Update: true, Delete: true}},
			},
		},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.openPlatformMenu(api.PortalMenu{Path: "/surgery-dictionary", Name: "手术字典"})
	if a.knowledgeDictionaryProjectID != 2 || service.lastAdminProjectID != 2 || service.lastDictionaryResource != "surgery-dictionary" || a.knowledgeDictionaryTotal != 1 {
		t.Fatalf("手术字典未按默认项目加载: selected=%d request=%d resource=%q total=%d", a.knowledgeDictionaryProjectID, service.lastAdminProjectID, service.lastDictionaryResource, a.knowledgeDictionaryTotal)
	}
	tt := ui.NewTester(a.View, 1280, 800)
	if !tt.HasText("新增手术字典") || !tt.HasText("导入 Excel") || !tt.HasText("导出 Excel") || !tt.HasText("查询") || !tt.HasText("共 1 条") || !tt.HasText("每页") || !tt.HasText("上一页") || !tt.HasText("下一页") || !tt.HasText("1 / 1") {
		t.Fatalf("手术字典工具栏或底部分页缺失: %q", tt.Texts())
	}
	a.knowledgeDictionaryKeyword, a.knowledgeDictionaryStatus, a.knowledgeDictionaryPage, a.knowledgeDictionaryPageSize = "阑尾", "0", 2, 20
	a.loadKnowledgeDictionaryAdmin()
	if service.lastDictionaryQuery.Keyword != "阑尾" || service.lastDictionaryQuery.Status != "0" || service.lastDictionaryQuery.Page != 2 || service.lastDictionaryQuery.PageSize != 20 {
		t.Fatalf("筛选分页查询错误: %#v", service.lastDictionaryQuery)
	}
	a.openKnowledgeDictionaryForm(nil)
	a.knowledgeDictionaryCode, a.knowledgeDictionaryName, a.knowledgeDictionaryPinyin, a.knowledgeDictionaryOrder = "33.22", "纤维支气管镜检查", "XWZQJJC", "4"
	a.submitKnowledgeDictionary()
	eventually(t, func() bool { return service.dictionaryCreateCalls == 1 })
	if service.lastDictionaryResource != "surgery-dictionary" || service.lastDictionaryMutation.Code != "33.22" || service.lastDictionaryMutation.Name != "纤维支气管镜检查" || service.lastDictionaryMutation.Status != "0" || a.knowledgeDictionaryFormOpen {
		t.Fatalf("手术字典创建错误: resource=%q mutation=%#v open=%v", service.lastDictionaryResource, service.lastDictionaryMutation, a.knowledgeDictionaryFormOpen)
	}
	entry := api.KnowledgeDictionaryEntry{ID: 5, Code: "47.01", Name: "阑尾切除术", Status: "0", Version: 1, Comment: "旧说明"}
	a.openKnowledgeDictionaryForm(&entry)
	a.knowledgeDictionaryCode, a.knowledgeDictionaryName, a.knowledgeDictionaryStatusForm, a.knowledgeDictionaryComment = "99.99", "阑尾切除术（修订）", "停用", "已停用"
	a.submitKnowledgeDictionary()
	eventually(t, func() bool { return service.dictionaryUpdateCalls == 1 })
	if service.lastAdminID != 5 || service.lastDictionaryMutation.Code != "47.01" || service.lastDictionaryMutation.Name != "阑尾切除术（修订）" || service.lastDictionaryMutation.Status != "1" || service.lastDictionaryMutation.Version != 1 || service.lastAdminProjectID != 2 {
		t.Fatalf("手术字典更新错误: id=%d mutation=%#v project=%d", service.lastAdminID, service.lastDictionaryMutation, service.lastAdminProjectID)
	}
	a.openKnowledgeDictionaryForm(&entry)
	a.selectKnowledgeDictionaryProject(3)
	if a.knowledgeDictionaryProjectID != 3 || service.lastAdminProjectID != 3 || a.knowledgeDictionaryFormOpen || a.deleteConfirmOpen || a.knowledgeDictionaryPage != 1 || a.knowledgeDictionaryTotal != 1 || a.knowledgeDictionaryEntries[0].Code != "54.21" {
		t.Fatalf("手术字典项目切换错误: selected=%d request=%d open=%v page=%d total=%d entries=%v", a.knowledgeDictionaryProjectID, service.lastAdminProjectID, a.knowledgeDictionaryFormOpen, a.knowledgeDictionaryPage, a.knowledgeDictionaryTotal, a.knowledgeDictionaryEntries)
	}
	a.requestDelete("surgery-dictionary", 8, "腹腔镜检查（54.21）")
	a.confirmDelete()
	eventually(t, func() bool { return service.dictionaryDeleteCalls == 1 })
	if service.lastDictionaryResource != "surgery-dictionary" || service.lastAdminID != 8 || service.lastAdminProjectID != 3 {
		t.Fatalf("手术字典删除错误: resource=%q id=%d project=%d", service.lastDictionaryResource, service.lastAdminID, service.lastAdminProjectID)
	}
}

func TestKnowledgeDictionaryFormValidationAndStaleMutation(t *testing.T) {
	a := New(&fakeAPI{projects: []api.Project{{ID: 2, Code: "ER", Name: "急诊"}}}, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.openPlatformMenu(api.PortalMenu{Path: "/disease-dictionary", Name: "疾病字典"})
	a.openKnowledgeDictionaryForm(nil)
	a.submitKnowledgeDictionary()
	if !strings.Contains(a.adminError, "编码和名称不能为空") {
		t.Fatalf("空编码应被拒绝: %q", a.adminError)
	}

	service := &fakeAPI{
		projects: []api.Project{{ID: 2, Code: "ER", Name: "急诊"}, {ID: 3, Code: "FA", Name: "急救"}},
		dictionaries: map[string]map[int64]api.KnowledgeDictionaryPage{
			"disease-dictionary": {
				2: {Entries: []api.KnowledgeDictionaryEntry{{ID: 5, Code: "A00.001", Name: "旧项目疾病"}}, Total: 1, Page: 1, PageSize: 50, Permissions: api.AdminPermissions{Read: true, Update: true}},
				3: {Entries: []api.KnowledgeDictionaryEntry{{ID: 8, Code: "J18.900", Name: "新项目疾病"}}, Total: 1, Page: 1, PageSize: 50, Permissions: api.AdminPermissions{Read: true, Update: true}},
			},
		},
	}
	a = New(service, &memorySecrets{}, &memoryPrefs{})
	var queued []func()
	a.async = func(fn func()) { queued = append(queued, fn) }
	a.openPlatformMenu(api.PortalMenu{Path: "/disease-dictionary", Name: "疾病字典"})
	if len(queued) != 1 {
		t.Fatalf("预期一个加载任务，实际 %d", len(queued))
	}
	a.selectKnowledgeDictionaryProject(3)
	if len(queued) != 2 {
		t.Fatalf("项目切换后应追加加载任务，实际 %d", len(queued))
	}
	queued[0]()
	if a.knowledgeDictionaryProjectID != 3 || a.knowledgeDictionaryTotal != 0 {
		t.Fatalf("过期加载结果不应回写: project=%d total=%d entries=%v", a.knowledgeDictionaryProjectID, a.knowledgeDictionaryTotal, a.knowledgeDictionaryEntries)
	}
	queued[1]()
	if a.knowledgeDictionaryProjectID != 3 || a.knowledgeDictionaryTotal != 1 || a.knowledgeDictionaryEntries[0].Name != "新项目疾病" {
		t.Fatalf("最新项目结果未写入: project=%d total=%d entries=%v", a.knowledgeDictionaryProjectID, a.knowledgeDictionaryTotal, a.knowledgeDictionaryEntries)
	}

	a.openKnowledgeDictionaryForm(&api.KnowledgeDictionaryEntry{ID: 8, Code: "J18.900", Name: "新项目疾病", Version: 2})
	a.requestDelete("disease-dictionary", 8, "新项目疾病")
	a.selectKnowledgeDictionaryProject(2)
	if a.knowledgeDictionaryFormOpen || a.deleteConfirmOpen {
		t.Fatal("项目切换后应关闭表单和删除确认")
	}
	queued[2]()
	a.openKnowledgeDictionaryForm(&api.KnowledgeDictionaryEntry{ID: 8, Code: "J18.900", Name: "新项目疾病", Version: 2})
	a.knowledgeDictionaryCode, a.knowledgeDictionaryName = "J18.900", "肺炎"
	start := len(queued)
	a.submitKnowledgeDictionary()
	if len(queued) != start+1 {
		t.Fatalf("预期追加更新任务，实际 %d", len(queued))
	}
	a.selectKnowledgeDictionaryProject(3)
	queued[start]()
	if service.dictionaryUpdateCalls != 1 {
		t.Fatalf("过期更新仍会发出请求，但回调必须被忽略, calls=%d", service.dictionaryUpdateCalls)
	}
	if a.knowledgeDictionaryProjectID != 3 || a.knowledgeDictionaryFormOpen {
		t.Fatalf("过期更新不应回写新项目状态: project=%d open=%v", a.knowledgeDictionaryProjectID, a.knowledgeDictionaryFormOpen)
	}
}

func TestKnowledgeDictionaryImportExportUsesNativeFiles(t *testing.T) {
	dir := t.TempDir()
	importPath := filepath.Join(dir, "surgery.xlsx")
	exportPath := filepath.Join(dir, "export.xlsx")
	if err := os.WriteFile(importPath, []byte("import-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	dialog := &stubFileDialog{openPath: importPath, savePath: exportPath}
	service := &fakeAPI{
		projects:           []api.Project{{ID: 2, Code: "ER", Name: "急诊"}},
		exportedDictionary: []byte("exported-xlsx"),
		dictionaries: map[string]map[int64]api.KnowledgeDictionaryPage{
			"surgery-dictionary": {
				2: {Entries: []api.KnowledgeDictionaryEntry{{ID: 1, Code: "47.01", Name: "阑尾切除术"}}, Total: 1, Permissions: api.AdminPermissions{Read: true, Update: true}},
			},
		},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.files = dialog
	a.openPlatformMenu(api.PortalMenu{Path: "/surgery-dictionary", Name: "手术字典"})
	a.importKnowledgeDictionary()
	if dialog.openCalls != 1 || service.dictionaryImportCalls != 1 || service.lastDictionaryImportName != "surgery.xlsx" || service.lastDictionaryResource != "surgery-dictionary" {
		t.Fatalf("导入未走原生文件选择: open=%d calls=%d name=%q resource=%q", dialog.openCalls, service.dictionaryImportCalls, service.lastDictionaryImportName, service.lastDictionaryResource)
	}
	a.exportKnowledgeDictionary()
	if dialog.saveCalls != 1 || service.dictionaryExportCalls != 1 {
		t.Fatalf("导出未走原生保存对话框: save=%d calls=%d", dialog.saveCalls, service.dictionaryExportCalls)
	}
	data, err := os.ReadFile(exportPath)
	if err != nil || string(data) != "exported-xlsx" {
		t.Fatalf("导出文件内容错误: %q %v", data, err)
	}
}

func TestAdminResourceForPathDoesNotTreatClinicalDictionariesAsGenericAdmin(t *testing.T) {
	if resource := adminResourceForPath("/surgery-dictionary"); resource != "" {
		t.Fatalf("手术字典不得进入通用 admin JSON: %q", resource)
	}
	if resource := adminResourceForPath("/disease-dictionary"); resource != "" {
		t.Fatalf("疾病字典不得进入通用 admin JSON: %q", resource)
	}
}

func TestKnowledgeBaseVisibleTreeFoldsChildren(t *testing.T) {
	nodes := []api.KnowledgeBaseNode{
		{ID: 1, Code: "ROOT", Name: "根节点", OrderNum: 1},
		{ID: 2, ParentID: 1, Code: "CHILD", Name: "子节点", OrderNum: 1},
	}
	visible := knowledgeBaseVisibleTree(nodes, nil)
	if len(visible) != 2 || visible[0].Node.ID != 1 || visible[1].Node.ID != 2 || visible[1].Depth != 1 {
		t.Fatalf("完整树错误: %+v", visible)
	}
	folded := knowledgeBaseVisibleTree(nodes, map[int64]bool{1: true})
	if len(folded) != 1 || folded[0].Node.ID != 1 {
		t.Fatalf("折叠后仍看到子节点: %+v", folded)
	}
}

func TestKnowledgeBaseAdminCRUDAndProjectSwitch(t *testing.T) {
	service := &fakeAPI{
		projects: []api.Project{{ID: 2, Code: "ER", Name: "急诊"}, {ID: 3, Code: "FA", Name: "急救"}},
		knowledgeWorkspaces: map[int64]api.KnowledgeBaseWorkspace{
			2: {Libraries: []api.KnowledgeBase{{ID: 9, Code: "VITAL", Name: "生命体征", Status: "0", Version: 2}}, Departments: []api.DepartmentOption{{ID: 4, Name: "急诊科"}}, Permissions: api.AdminPermissions{Read: true, Create: true, Update: true, Delete: true}},
			3: {Libraries: []api.KnowledgeBase{{ID: 15, Code: "EXAM", Name: "体格检查", Status: "0", Version: 1}}, Departments: []api.DepartmentOption{{ID: 8, Name: "抢救室"}}, Permissions: api.AdminPermissions{Read: true, Create: true, Update: true, Delete: true}},
		},
		knowledgeNodes: map[int64]map[int64]api.KnowledgeBaseNodes{
			2: {9: {Nodes: []api.KnowledgeBaseNode{{ID: 21, Code: "TEMP", Name: "体温", ValueType: "list", Version: 1, OptionCount: 1, Options: []api.KnowledgeBaseNodeOption{{Text: "正常", Value: "normal", PinyinCode: "ZC", WubiCode: "WX", Comment: "基线"}}}}}},
			3: {15: {Nodes: []api.KnowledgeBaseNode{{ID: 31, Code: "BP", Name: "血压", ValueType: "text", Version: 1}}}},
		},
		knowledgeGrants: map[int64]map[int64]api.KnowledgeBaseDepartmentGrants{
			2: {4: {DepartmentID: 4, KnowledgeBaseIDs: []int64{9}}},
			3: {8: {DepartmentID: 8, KnowledgeBaseIDs: []int64{15}}},
		},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.openPlatformMenu(api.PortalMenu{Path: "/knowledge-base", Name: "知识库"})
	tt := ui.NewTesterWith(a.View, 1400, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if a.knowledgeBaseProjectID != 2 || a.knowledgeBaseLibraryID != 9 || a.knowledgeBaseNodeID != 21 || len(a.knowledgeBaseWorkspace.Libraries) != 1 || len(a.knowledgeBaseNodes) != 1 {
		t.Fatalf("知识库未按默认项目加载: project=%d library=%d node=%d libraries=%d nodes=%d", a.knowledgeBaseProjectID, a.knowledgeBaseLibraryID, a.knowledgeBaseNodeID, len(a.knowledgeBaseWorkspace.Libraries), len(a.knowledgeBaseNodes))
	}
	if a.knowledgeBaseFormOpen || a.knowledgeBaseLibraryFormOpen {
		t.Fatalf("打开知识库后不应自动弹出编辑框: open=%v library=%v kind=%q id=%d", a.knowledgeBaseFormOpen, a.knowledgeBaseLibraryFormOpen, a.knowledgeBaseFormKind, a.adminEditingID)
	}
	if !tt.HasText("所属项目") || !tt.HasText("生命体征") || !tt.HasText("体温") || !tt.HasText("节点名称") || tt.HasText("标识") || tt.HasText("拼音码") {
		t.Fatalf("知识库页面应展示节点表格且不打开编辑弹窗: %q", tt.Texts())
	}
	a.openKnowledgeBaseLibraryForm(nil)
	tt.Frame()
	if !a.knowledgeBaseLibraryFormOpen || !tt.HasText("新增知识库") || !tt.HasText("编码") || !tt.HasText("名称") || !tt.HasText("说明") {
		t.Fatalf("新增知识库应使用弹窗: open=%v texts=%q", a.knowledgeBaseLibraryFormOpen, tt.Texts())
	}
	library := api.KnowledgeBase{ID: 9, Code: "VITAL", Name: "生命体征", Version: 2}
	a.openKnowledgeBaseLibraryForm(&library)
	tt.Frame()
	if !tt.HasText("编辑知识库") || !tt.HasText("编码创建后不可修改") || a.knowledgeBaseCode != "VITAL" {
		t.Fatalf("编辑知识库时应禁止修改编码: code=%q texts=%q", a.knowledgeBaseCode, tt.Texts())
	}
	a.cancelKnowledgeBaseLibraryForm()
	tt.Frame()
	a.openKnowledgeBaseLibraryForm(nil)
	a.knowledgeBaseCode, a.knowledgeBaseName, a.knowledgeBaseOrder = "LAB", "检验", "3"
	a.submitKnowledgeBase()
	eventually(t, func() bool { return service.knowledgeCreateCalls == 1 })
	if service.lastKnowledgeBase.Code != "LAB" || service.lastKnowledgeBase.Name != "检验" {
		t.Fatalf("创建知识库错误: %#v", service.lastKnowledgeBase)
	}
	a.openKnowledgeBaseLibraryForm(&library)
	a.knowledgeBaseCode, a.knowledgeBaseName, a.knowledgeBaseStatusForm = "HACKED", "生命体征（修订）", "停用"
	a.submitKnowledgeBase()
	eventually(t, func() bool { return service.knowledgeUpdateCalls == 1 })
	if service.lastKnowledgeBase.Code != "VITAL" || service.lastKnowledgeBase.Name != "生命体征（修订）" || service.lastKnowledgeBase.Status != "1" || service.lastKnowledgeBase.Version != 2 {
		t.Fatalf("更新知识库错误: %#v", service.lastKnowledgeBase)
	}
	a.openKnowledgeBaseNodeForm(&api.KnowledgeBaseNode{ID: 21, Code: "TEMP", Name: "体温", ValueType: "list", Version: 1, Options: []api.KnowledgeBaseNodeOption{{Text: "正常", Value: "normal", PinyinCode: "ZC", WubiCode: "WX", Comment: "基线"}}}, 0)
	tt.Frame()
	if !a.knowledgeBaseFormOpen || !a.knowledgeBaseOptionsOpen || !tt.HasText("编辑节点") || !tt.HasText("维护选项") || !tt.HasText("拼音码") || !tt.HasText("五笔码") || !tt.HasText("备注") {
		t.Fatalf("编辑节点应使用对话框，选项应在抽屉中: form=%v drawer=%v texts=%q", a.knowledgeBaseFormOpen, a.knowledgeBaseOptionsOpen, tt.Texts())
	}
	a.cancelKnowledgeBaseForm()
	tt.Frame()
	a.openKnowledgeBaseNodeForm(nil, 0)
	a.knowledgeBaseCode, a.knowledgeBaseName, a.knowledgeBaseValueTypeLabel = "CONSCIOUS", "意识", "复选框"
	a.knowledgeBaseOptions = []api.KnowledgeBaseNodeOption{{Text: "清醒", Value: "awake", PinyinCode: "QX", Status: "0"}}
	a.submitKnowledgeBase()
	eventually(t, func() bool { return service.knowledgeNodeCreateCalls == 1 })
	if service.lastKnowledgeNode.Code != "CONSCIOUS" || !service.lastKnowledgeNode.OptionsProvided || len(service.lastKnowledgeNode.Options) != 1 || service.lastKnowledgeNode.Options[0].PinyinCode != "QX" {
		t.Fatalf("创建节点错误: %#v", service.lastKnowledgeNode)
	}
	a.knowledgeBaseGrantChecks = map[int64]bool{9: true, 10: true}
	a.knowledgeBaseWorkspace.Libraries = []api.KnowledgeBase{{ID: 9}, {ID: 10}}
	a.knowledgeBaseDepartmentID = 4
	a.saveKnowledgeBaseDepartmentGrants()
	eventually(t, func() bool { return service.knowledgeGrantCalls == 1 })
	if len(service.lastKnowledgeGrantIDs) != 2 || service.lastKnowledgeGrantIDs[1] != 10 {
		t.Fatalf("部门授权错误: %v", service.lastKnowledgeGrantIDs)
	}
	a.openKnowledgeBaseLibraryForm(&library)
	a.selectKnowledgeBaseProject(3)
	if a.knowledgeBaseProjectID != 3 || a.deleteConfirmOpen || a.knowledgeBaseLibraryID != 15 || a.knowledgeBaseNodes[0].Code != "BP" {
		t.Fatalf("项目切换错误: project=%d library=%d nodes=%v", a.knowledgeBaseProjectID, a.knowledgeBaseLibraryID, a.knowledgeBaseNodes)
	}
	a.requestDelete("knowledge-base-library", 15, "体格检查")
	a.confirmDelete()
	eventually(t, func() bool { return service.knowledgeDeleteCalls == 1 })
	if service.lastAdminID != 15 || service.lastAdminProjectID != 3 {
		t.Fatalf("删除知识库错误: id=%d project=%d", service.lastAdminID, service.lastAdminProjectID)
	}
}

func TestKnowledgeBaseFormValidationAndStaleMutation(t *testing.T) {
	a := New(&fakeAPI{projects: []api.Project{{ID: 2, Code: "ER", Name: "急诊"}}}, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.openPlatformMenu(api.PortalMenu{Path: "/knowledge-base", Name: "知识库"})
	a.openKnowledgeBaseLibraryForm(nil)
	a.submitKnowledgeBase()
	if !strings.Contains(a.adminError, "编码和名称不能为空") {
		t.Fatalf("空编码应被拒绝: %q", a.adminError)
	}

	service := &fakeAPI{
		projects: []api.Project{{ID: 2, Code: "ER", Name: "急诊"}, {ID: 3, Code: "FA", Name: "急救"}},
		knowledgeWorkspaces: map[int64]api.KnowledgeBaseWorkspace{
			2: {Libraries: []api.KnowledgeBase{{ID: 9, Code: "OLD", Name: "旧库"}}, Permissions: api.AdminPermissions{Read: true, Update: true}},
			3: {Libraries: []api.KnowledgeBase{{ID: 15, Code: "NEW", Name: "新库"}}, Permissions: api.AdminPermissions{Read: true, Update: true}},
		},
	}
	a = New(service, &memorySecrets{}, &memoryPrefs{})
	var queued []func()
	a.async = func(fn func()) { queued = append(queued, fn) }
	a.openPlatformMenu(api.PortalMenu{Path: "/knowledge-base", Name: "知识库"})
	if len(queued) != 1 {
		t.Fatalf("预期一个加载任务，实际 %d", len(queued))
	}
	a.selectKnowledgeBaseProject(3)
	if len(queued) != 2 {
		t.Fatalf("项目切换后应追加加载任务，实际 %d", len(queued))
	}
	queued[0]()
	if a.knowledgeBaseProjectID != 3 || len(a.knowledgeBaseWorkspace.Libraries) != 0 {
		t.Fatalf("过期加载结果不应回写: project=%d libraries=%v", a.knowledgeBaseProjectID, a.knowledgeBaseWorkspace.Libraries)
	}
	queued[1]()
	if a.knowledgeBaseProjectID != 3 || a.knowledgeBaseWorkspace.Libraries[0].Code != "NEW" {
		t.Fatalf("最新项目结果未写入: project=%d libraries=%v", a.knowledgeBaseProjectID, a.knowledgeBaseWorkspace.Libraries)
	}
	a.openKnowledgeBaseLibraryForm(&api.KnowledgeBase{ID: 15, Code: "NEW", Name: "新库", Version: 2})
	a.requestDelete("knowledge-base-library", 15, "新库")
	a.selectKnowledgeBaseProject(2)
	if a.knowledgeBaseFormOpen || a.deleteConfirmOpen {
		t.Fatal("项目切换后应关闭表单和删除确认")
	}
	queued[2]()
	a.openKnowledgeBaseLibraryForm(&api.KnowledgeBase{ID: 15, Code: "NEW", Name: "新库", Version: 2})
	a.knowledgeBaseCode, a.knowledgeBaseName = "NEW", "修订库"
	start := len(queued)
	a.submitKnowledgeBase()
	if len(queued) != start+1 {
		t.Fatalf("预期追加更新任务，实际 %d", len(queued))
	}
	a.selectKnowledgeBaseProject(3)
	queued[start]()
	if service.knowledgeUpdateCalls != 1 {
		t.Fatalf("过期更新仍会发出请求，但回调必须被忽略, calls=%d", service.knowledgeUpdateCalls)
	}
	if a.knowledgeBaseProjectID != 3 || a.knowledgeBaseFormOpen {
		t.Fatalf("过期更新不应回写新项目状态: project=%d open=%v", a.knowledgeBaseProjectID, a.knowledgeBaseFormOpen)
	}
}

func TestKnowledgeBaseTruncatedOptionsDoNotSubmitPartialList(t *testing.T) {
	service := &fakeAPI{
		projects: []api.Project{{ID: 2, Code: "ER", Name: "急诊"}},
		knowledgeWorkspaces: map[int64]api.KnowledgeBaseWorkspace{
			2: {Libraries: []api.KnowledgeBase{{ID: 9, Code: "VITAL", Name: "生命体征", Version: 2}}, Permissions: api.AdminPermissions{Read: true, Update: true}},
		},
		knowledgeNodes: map[int64]map[int64]api.KnowledgeBaseNodes{
			2: {9: {Nodes: []api.KnowledgeBaseNode{{ID: 21, Code: "TEMP", Name: "体温", ValueType: "list", Version: 3, OptionCount: 201, OptionsTruncated: true}}}},
		},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.openPlatformMenu(api.PortalMenu{Path: "/knowledge-base", Name: "知识库"})
	node := service.knowledgeNodes[2][9].Nodes[0]
	a.openKnowledgeBaseNodeForm(&node, 0)
	if !a.knowledgeBaseOptionsTruncated || len(a.knowledgeBaseOptions) != 0 {
		t.Fatalf("超限选项不应进入表单编辑: truncated=%v options=%d", a.knowledgeBaseOptionsTruncated, len(a.knowledgeBaseOptions))
	}
	tt := ui.NewTesterWith(a.View, 1400, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if !a.knowledgeBaseFormOpen || !a.knowledgeBaseOptionsOpen || !tt.HasText("超过页面编辑上限") {
		t.Fatalf("超限提示缺失: form=%v drawer=%v texts=%q", a.knowledgeBaseFormOpen, a.knowledgeBaseOptionsOpen, tt.Texts())
	}
	a.knowledgeBaseCode, a.knowledgeBaseName, a.knowledgeBaseValueTypeLabel = "HACKED", "体温", "列表"
	a.submitKnowledgeBase()
	eventually(t, func() bool { return service.knowledgeNodeUpdateCalls == 1 })
	if service.lastKnowledgeNode.Code != "TEMP" || service.lastKnowledgeNode.OptionsProvided || len(service.lastKnowledgeNode.Options) != 0 {
		t.Fatalf("超限节点保存不应提交残缺选项: %#v", service.lastKnowledgeNode)
	}
}

func TestKnowledgeBaseTreeSelectionOpensDialogAndFolds(t *testing.T) {
	service := &fakeAPI{
		projects: []api.Project{{ID: 2, Code: "ER", Name: "急诊"}},
		knowledgeWorkspaces: map[int64]api.KnowledgeBaseWorkspace{
			2: {Libraries: []api.KnowledgeBase{{ID: 9, Code: "VITAL", Name: "生命体征", Version: 2}}, Permissions: api.AdminPermissions{Read: true, Create: true, Update: true, Delete: true}},
		},
		knowledgeNodes: map[int64]map[int64]api.KnowledgeBaseNodes{
			2: {9: {Nodes: []api.KnowledgeBaseNode{
				{ID: 20, Code: "ROOT", Name: "基础项", ValueType: "text", Version: 1, OrderNum: 1},
				{ID: 21, ParentID: 20, Code: "TEMP", Name: "体温", ValueType: "number", Version: 1, OrderNum: 1},
			}}},
		},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.openPlatformMenu(api.PortalMenu{Path: "/knowledge-base", Name: "知识库"})
	tt := ui.NewTesterWith(a.View, 1400, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if !tt.HasText("节点名称") || !tt.HasText("编码") || !tt.HasText("类型") || !tt.HasText("状态") || !tt.HasText("基础项") || !tt.HasText("└ 体温") || a.knowledgeBaseNodeID != 20 || a.knowledgeBaseFormOpen || tt.HasText("标识") {
		t.Fatalf("节点二级表格不应自动打开编辑弹窗: node=%d open=%v texts=%q", a.knowledgeBaseNodeID, a.knowledgeBaseFormOpen, tt.Texts())
	}
	a.selectKnowledgeBaseNode(21)
	tt.Frame()
	if a.adminEditingID != 21 || a.knowledgeBaseCode != "TEMP" || !a.knowledgeBaseFormOpen || !tt.HasText("编辑节点") || !tt.HasText("新增子节点") || !tt.HasText("标识") {
		t.Fatalf("点击节点未打开编辑对话框: id=%d code=%q open=%v texts=%q", a.adminEditingID, a.knowledgeBaseCode, a.knowledgeBaseFormOpen, tt.Texts())
	}
	a.toggleKnowledgeBaseNodeCollapsed(20)
	tt.Frame()
	if tt.HasText("└ 体温") {
		t.Fatalf("折叠后仍显示子节点: %q", tt.Texts())
	}
	if !tt.HasText("基础项") {
		t.Fatalf("折叠后根节点应仍可见: %q", tt.Texts())
	}
}

func TestPlatformFilesAdminUploadDownloadAndProjectSwitch(t *testing.T) {
	dir := t.TempDir()
	uploadPath := filepath.Join(dir, "consent.pdf")
	downloadPath := filepath.Join(dir, "saved.pdf")
	if err := os.WriteFile(uploadPath, []byte("pdf-body"), 0o644); err != nil {
		t.Fatal(err)
	}
	service := &fakeAPI{
		projects: []api.Project{{ID: 2, Code: "ER", Name: "急诊"}, {ID: 3, Code: "FA", Name: "急救"}},
		platformFilePages: map[int64]api.PlatformFilePage{
			2: {Files: []api.PlatformFile{{ID: 21, OriginalName: "consent.pdf", Status: "AVAILABLE", Purpose: "SIGNATURE", Version: 3, SizeBytes: 8}}, Total: 1, Page: 1, PageSize: 50, TotalPages: 1},
			3: {Files: []api.PlatformFile{{ID: 33, OriginalName: "lab.png", Status: "UPLOAD_PENDING", Purpose: "PLATFORM", Version: 1}}, Total: 1, Page: 1, PageSize: 50, TotalPages: 1},
		},
		exportedPlatformFile: []byte("downloaded"),
	}
	files := &stubFileDialog{openPath: uploadPath, savePath: downloadPath}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.files = files
	a.async = func(fn func()) { fn() }
	a.openPlatformMenu(api.PortalMenu{Path: "/files", Name: "文件管理"})
	if a.platformFileProjectID != 2 || service.lastAdminProjectID != 2 || a.platformFileTotal != 1 {
		t.Fatalf("文件管理未按默认项目加载: selected=%d request=%d total=%d", a.platformFileProjectID, service.lastAdminProjectID, a.platformFileTotal)
	}
	a.platformFileKeyword, a.platformFileStatus, a.platformFilePurpose, a.platformFilePage, a.platformFilePageSize = "consent", "AVAILABLE", "SIGNATURE", 2, 20
	a.loadPlatformFilesAdmin()
	if service.lastPlatformFileQuery.Keyword != "consent" || service.lastPlatformFileQuery.Status != "AVAILABLE" || service.lastPlatformFileQuery.Purpose != "SIGNATURE" || service.lastPlatformFileQuery.Page != 2 {
		t.Fatalf("筛选分页查询错误: %#v", service.lastPlatformFileQuery)
	}
	a.openPlatformFileUploadForm()
	a.platformFileUploadPath, a.platformFileUploadPurpose = uploadPath, "SIGNATURE"
	a.uploadPlatformFile()
	eventually(t, func() bool { return service.platformFileCompleteCalls == 1 })
	if service.platformFileIntentCalls != 1 || service.platformFileUploadCalls != 1 || service.lastPlatformFileIntent.Purpose != "SIGNATURE" || service.lastPlatformFileIntent.SHA256 == "" || service.lastPlatformFileToken != "upload-secret" || a.platformFileFormOpen {
		t.Fatalf("上传流程错误: intent=%#v token=%q complete=%d open=%v", service.lastPlatformFileIntent, service.lastPlatformFileToken, service.platformFileCompleteCalls, a.platformFileFormOpen)
	}
	if a.platformFileUploadPercent != 100 || a.platformFileUploading {
		t.Fatalf("上传进度未完成: percent=%d uploading=%v", a.platformFileUploadPercent, a.platformFileUploading)
	}
	if items := a.messages.Items(a.clock()); len(items) != 1 || items[0].Text != "文件上传成功：consent.pdf" {
		t.Fatalf("上传成功提示缺失: %#v", items)
	}
	a.downloadPlatformFileToPath(api.PlatformFile{ID: 21, OriginalName: "consent.pdf"}, downloadPath)
	eventually(t, func() bool { return service.platformFileDownloadCalls == 1 })
	content, err := os.ReadFile(downloadPath)
	if err != nil || string(content) != "downloaded" {
		t.Fatalf("下载文件错误: %s %v", content, err)
	}
	a.platformFileFormOpen = true
	a.selectPlatformFileProject(3)
	if a.platformFileProjectID != 3 || a.platformFileFormOpen || a.deleteConfirmOpen || a.platformFilePage != 1 || a.platformFiles[0].OriginalName != "lab.png" {
		t.Fatalf("文件项目切换错误: project=%d open=%v page=%d files=%v", a.platformFileProjectID, a.platformFileFormOpen, a.platformFilePage, a.platformFiles)
	}
	a.requestDeleteVersion("files", 33, 1, "lab.png")
	a.confirmDelete()
	eventually(t, func() bool { return service.platformFileQuarantineCalls == 1 })
	if service.lastAdminID != 33 || service.lastPlatformFileVersion != 1 || service.lastAdminProjectID != 3 {
		t.Fatalf("隔离文件错误: id=%d version=%d project=%d", service.lastAdminID, service.lastPlatformFileVersion, service.lastAdminProjectID)
	}
}

func TestPlatformFilesStaleMutationIsDiscarded(t *testing.T) {
	service := &fakeAPI{
		projects: []api.Project{{ID: 2, Code: "ER", Name: "急诊"}, {ID: 3, Code: "FA", Name: "急救"}},
		platformFilePages: map[int64]api.PlatformFilePage{
			2: {Files: []api.PlatformFile{{ID: 21, OriginalName: "old.pdf"}}, Total: 1, Page: 1, PageSize: 50},
			3: {Files: []api.PlatformFile{{ID: 33, OriginalName: "new.png"}}, Total: 1, Page: 1, PageSize: 50},
		},
	}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	var queued []func()
	a.async = func(fn func()) { queued = append(queued, fn) }
	a.openPlatformMenu(api.PortalMenu{Path: "/files", Name: "文件管理"})
	a.selectPlatformFileProject(3)
	queued[0]()
	if a.platformFileProjectID != 3 || len(a.platformFiles) != 0 {
		t.Fatalf("过期加载结果不应回写: project=%d files=%v", a.platformFileProjectID, a.platformFiles)
	}
	queued[1]()
	if a.platformFiles[0].OriginalName != "new.png" {
		t.Fatalf("最新项目结果未写入: %v", a.platformFiles)
	}
}
