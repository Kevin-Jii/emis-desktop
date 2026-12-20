package app

import (
	"context"
	"errors"
	"io"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"emis-desktop/internal/api"
)

type fakeAPI struct {
	login                        api.LoginData
	me                           api.User
	campuses                     []api.Campus
	campusesErr                  error
	projectsByCampus             map[int64][]api.Project
	lastBoundCampusID            int64
	projects                     []api.Project
	menus                        []api.PortalMenuGroup
	loginErr, meErr, projectsErr error
	profileErr, passwordErr      error
	notifications                api.NotificationPage
	summaries                    []api.NotificationSummary
	subscribeCalls               atomic.Int32
	healthOffline                atomic.Bool
	healthCalls                  atomic.Int32
	profileCalls, passwordCalls  int
	readCalls, readAllCalls      int
	adminRows                    api.AdminRows
	adminRowsByResource          map[string]api.AdminRows
	adminRowsByProject           map[int64]api.AdminRows
	adminResources               []api.AdminResource
	userOptions                  api.UserAdminOptions
	userOptionsByProject         map[int64]api.UserAdminOptions
	departmentOptions            api.DepartmentAdminOptions
	departmentOptionsByProject   map[int64]api.DepartmentAdminOptions
	roleOptions                  api.RoleAdminOptions
	roleOptionsByProject         map[int64]api.RoleAdminOptions
	rolePolicies                 map[int64]api.RolePolicyDetail
	projectMenuOptions           map[int64]api.ProjectMenuAdminOptions
	applicationOptions           api.BusinessApplicationAdminOptions
	applicationCreateCalls       int
	applicationUpdateCalls       int
	applicationDeleteCalls       int
	applicationCopyCalls         int
	applicationMenuCreateCalls   int
	applicationMenuUpdateCalls   int
	applicationMenuDeleteCalls   int
	applicationMenuReorderCalls  int
	applicationCatalog           []api.BusinessApplicationCatalogItem
	lastApplication              api.BusinessApplication
	lastApplicationCopy          api.BusinessApplicationCopyInput
	lastApplicationMenu          api.BusinessApplicationMenu
	lastApplicationMenuReorder   api.BusinessApplicationMenuReorderInput
	lastAdminProjectID           int64
	adminCreateCalls             int
	adminUpdateCalls             int
	adminDeleteCalls             int
	lastAdminResource            string
	lastAdminID                  int64
	lastAdminValues              map[string]string
	projectCreateCalls           int
	projectUpdateCalls           int
	projectDeleteCalls           int
	projectMenuCreateCalls       int
	projectMenuUpdateCalls       int
	projectMenuDeleteCalls       int
	lastProjectMenu              api.ProjectMenu
	dictionaries                 map[string]map[int64]api.KnowledgeDictionaryPage
	lastDictionaryResource       string
	lastDictionaryQuery          api.KnowledgeDictionaryQuery
	lastDictionaryMutation       api.KnowledgeDictionaryMutation
	lastDictionaryImportName     string
	dictionaryCreateCalls        int
	dictionaryUpdateCalls        int
	dictionaryDeleteCalls        int
	dictionaryImportCalls        int
	dictionaryExportCalls        int
	exportedDictionary           []byte
	knowledgeWorkspaces          map[int64]api.KnowledgeBaseWorkspace
	knowledgeNodes               map[int64]map[int64]api.KnowledgeBaseNodes
	knowledgeGrants              map[int64]map[int64]api.KnowledgeBaseDepartmentGrants
	lastKnowledgeBase            api.KnowledgeBase
	lastKnowledgeNode            api.KnowledgeBaseNodeMutation
	lastKnowledgeImportName      string
	lastKnowledgeGrantIDs        []int64
	knowledgeCreateCalls         int
	knowledgeUpdateCalls         int
	knowledgeDeleteCalls         int
	knowledgeNodeCreateCalls     int
	knowledgeNodeUpdateCalls     int
	knowledgeNodeDeleteCalls     int
	knowledgeGrantCalls          int
	knowledgeImportCalls         int
	knowledgeExportCalls         int
	exportedKnowledge            []byte
	platformFilePages            map[int64]api.PlatformFilePage
	lastPlatformFileQuery        api.PlatformFileQuery
	lastPlatformFileIntent       api.PlatformFileIntentInput
	lastPlatformFileToken        string
	lastPlatformFileChecksum     string
	lastPlatformFileVersion      int64
	platformFileListCalls        int
	platformFileIntentCalls      int
	platformFileUploadCalls      int
	platformFileCompleteCalls    int
	platformFileDownloadCalls    int
	platformFileQuarantineCalls  int
	exportedPlatformFile         []byte
	logoutCalls                  int
	baseURL                      string
	campusID                     int64
}

func (f *fakeAPI) BaseURL() string {
	if f.baseURL == "" {
		return "http://127.0.0.1:8921"
	}
	return f.baseURL
}
func (f *fakeAPI) SetBaseURL(raw string) error {
	normalized, err := api.NormalizeBaseURL(raw)
	if err != nil {
		return err
	}
	f.baseURL = normalized
	return nil
}
func (f *fakeAPI) SetCampusID(campusID int64) { f.campusID = campusID }
func (f *fakeAPI) Health(context.Context) error {
	f.healthCalls.Add(1)
	if f.healthOffline.Load() {
		return errors.New("无法连接身份认证平台")
	}
	return nil
}
func (f *fakeAPI) Login(context.Context, string, string, string) (api.LoginData, error) {
	return f.login, f.loginErr
}
func (f *fakeAPI) Me(context.Context, string) (api.User, error) { return f.me, f.meErr }
func (f *fakeAPI) Projects(context.Context, string) ([]api.Project, error) {
	return f.projects, f.projectsErr
}
func (f *fakeAPI) BoundProjects(_ context.Context, _ string, campusID int64) ([]api.Project, error) {
	f.lastBoundCampusID = campusID
	if projects, ok := f.projectsByCampus[campusID]; ok {
		return projects, f.projectsErr
	}
	return f.projects, f.projectsErr
}
func (f *fakeAPI) Campuses(context.Context, string) ([]api.Campus, error) {
	return f.campuses, f.campusesErr
}
func (f *fakeAPI) CreateProject(_ context.Context, _ string, project api.Project) (api.Project, error) {
	f.projectCreateCalls++
	project.ID = 99
	return project, nil
}
func (f *fakeAPI) UpdateProject(context.Context, string, api.Project) error {
	f.projectUpdateCalls++
	return nil
}
func (f *fakeAPI) DeleteProject(context.Context, string, int64) error {
	f.projectDeleteCalls++
	return nil
}
func (f *fakeAPI) PortalMenus(context.Context, string) ([]api.PortalMenuGroup, error) {
	return f.menus, nil
}
func (f *fakeAPI) AdminResources(context.Context, string) ([]api.AdminResource, error) {
	return f.adminResources, nil
}
func (f *fakeAPI) AdminRows(_ context.Context, _ string, resource string, projectID int64) (api.AdminRows, error) {
	f.lastAdminProjectID = projectID
	if rows, ok := f.adminRowsByProject[projectID]; ok && (resource == "users" || resource == "departments" || resource == "medications") {
		return rows, nil
	}
	if rows, ok := f.adminRowsByResource[resource]; ok {
		return rows, nil
	}
	return f.adminRows, nil
}
func (f *fakeAPI) UserAdminOptions(_ context.Context, _ string, projectID int64) (api.UserAdminOptions, error) {
	f.lastAdminProjectID = projectID
	if options, ok := f.userOptionsByProject[projectID]; ok {
		return options, nil
	}
	return f.userOptions, nil
}
func (f *fakeAPI) DepartmentAdminOptions(_ context.Context, _ string, projectID int64) (api.DepartmentAdminOptions, error) {
	f.lastAdminProjectID = projectID
	if options, ok := f.departmentOptionsByProject[projectID]; ok {
		return options, nil
	}
	return f.departmentOptions, nil
}
func (f *fakeAPI) RoleAdminOptions(_ context.Context, _ string, projectID int64) (api.RoleAdminOptions, error) {
	f.lastAdminProjectID = projectID
	if options, ok := f.roleOptionsByProject[projectID]; ok {
		return options, nil
	}
	return f.roleOptions, nil
}
func (f *fakeAPI) RolePolicy(_ context.Context, _ string, projectID, roleID int64) (api.RolePolicyDetail, error) {
	f.lastAdminProjectID, f.lastAdminID = projectID, roleID
	return f.rolePolicies[roleID], nil
}
func (f *fakeAPI) ProjectMenuAdminOptions(_ context.Context, _ string, projectID int64) (api.ProjectMenuAdminOptions, error) {
	if options, ok := f.projectMenuOptions[projectID]; ok {
		return options, nil
	}
	return api.ProjectMenuAdminOptions{}, nil
}
func (f *fakeAPI) CreateProjectMenu(_ context.Context, _ string, projectID int64, menu api.ProjectMenu) (api.ProjectMenu, error) {
	f.projectMenuCreateCalls++
	f.lastAdminProjectID, f.lastProjectMenu = projectID, menu
	menu.ID = 99
	return menu, nil
}
func (f *fakeAPI) UpdateProjectMenu(_ context.Context, _ string, projectID int64, menu api.ProjectMenu) error {
	f.projectMenuUpdateCalls++
	f.lastAdminProjectID, f.lastProjectMenu = projectID, menu
	return nil
}
func (f *fakeAPI) DeleteProjectMenu(_ context.Context, _ string, projectID, menuID int64) error {
	f.projectMenuDeleteCalls++
	f.lastAdminProjectID, f.lastAdminID = projectID, menuID
	return nil
}
func (f *fakeAPI) BusinessApplicationAdminOptions(context.Context, string, int64) (api.BusinessApplicationAdminOptions, error) {
	return f.applicationOptions, nil
}
func (f *fakeAPI) CreateBusinessApplication(_ context.Context, _ string, projectID int64, application api.BusinessApplication) (api.BusinessApplication, error) {
	f.applicationCreateCalls++
	f.lastAdminProjectID, f.lastApplication = projectID, application
	application.ID = 99
	return application, nil
}
func (f *fakeAPI) UpdateBusinessApplication(_ context.Context, _ string, projectID int64, application api.BusinessApplication) (api.BusinessApplication, error) {
	f.applicationUpdateCalls++
	f.lastAdminProjectID, f.lastApplication = projectID, application
	return application, nil
}
func (f *fakeAPI) DeleteBusinessApplication(_ context.Context, _ string, projectID, applicationID int64) error {
	f.applicationDeleteCalls++
	f.lastAdminProjectID, f.lastAdminID = projectID, applicationID
	return nil
}
func (f *fakeAPI) BusinessApplicationCatalog(context.Context, string, int64, string) ([]api.BusinessApplicationCatalogItem, error) {
	return f.applicationCatalog, nil
}
func (f *fakeAPI) CopyBusinessApplication(_ context.Context, _ string, projectID int64, input api.BusinessApplicationCopyInput) (api.BusinessApplication, error) {
	f.applicationCopyCalls++
	f.lastAdminProjectID, f.lastApplicationCopy = projectID, input
	return input.Application, nil
}
func (f *fakeAPI) ListBusinessApplicationMenus(_ context.Context, _ string, projectID, applicationID int64) ([]api.BusinessApplicationMenu, error) {
	f.lastAdminProjectID, f.lastAdminID = projectID, applicationID
	for _, application := range f.applicationOptions.Applications {
		if application.ID == applicationID {
			return application.Menus, nil
		}
	}
	return nil, nil
}
func (f *fakeAPI) CreateBusinessApplicationMenu(_ context.Context, _ string, projectID, applicationID int64, menu api.BusinessApplicationMenu) (api.BusinessApplicationMenu, error) {
	f.applicationMenuCreateCalls++
	f.lastAdminProjectID, f.lastAdminID, f.lastApplicationMenu = projectID, applicationID, menu
	menu.ID, menu.Version = 99, 1
	return menu, nil
}
func (f *fakeAPI) UpdateBusinessApplicationMenu(_ context.Context, _ string, projectID, applicationID int64, menu api.BusinessApplicationMenu) (api.BusinessApplicationMenu, error) {
	f.applicationMenuUpdateCalls++
	f.lastAdminProjectID, f.lastAdminID, f.lastApplicationMenu = projectID, applicationID, menu
	return menu, nil
}
func (f *fakeAPI) DeleteBusinessApplicationMenu(_ context.Context, _ string, projectID, applicationID, menuID int64) error {
	f.applicationMenuDeleteCalls++
	f.lastAdminProjectID, f.lastAdminID = projectID, applicationID
	f.lastApplicationMenu = api.BusinessApplicationMenu{ID: menuID}
	_ = menuID
	return nil
}
func (f *fakeAPI) ReorderBusinessApplicationMenus(_ context.Context, _ string, projectID, applicationID int64, input api.BusinessApplicationMenuReorderInput) error {
	f.applicationMenuReorderCalls++
	f.lastAdminProjectID, f.lastAdminID, f.lastApplicationMenuReorder = projectID, applicationID, input
	return nil
}
func (f *fakeAPI) CreateAdminRow(_ context.Context, _ string, resource string, values map[string]string) error {
	f.adminCreateCalls++
	f.lastAdminResource, f.lastAdminValues = resource, values
	return nil
}
func (f *fakeAPI) UpdateAdminRow(_ context.Context, _ string, resource string, id int64, values map[string]string) error {
	f.adminUpdateCalls++
	f.lastAdminResource, f.lastAdminID, f.lastAdminValues = resource, id, values
	return nil
}
func (f *fakeAPI) DeleteAdminRow(_ context.Context, _ string, resource string, id, projectID int64) error {
	f.adminDeleteCalls++
	f.lastAdminResource, f.lastAdminID, f.lastAdminProjectID = resource, id, projectID
	return nil
}
func (f *fakeAPI) ListKnowledgeDictionary(_ context.Context, _ string, resource string, projectID int64, query api.KnowledgeDictionaryQuery) (api.KnowledgeDictionaryPage, error) {
	f.lastDictionaryResource, f.lastDictionaryQuery, f.lastAdminProjectID = resource, query, projectID
	if byProject, ok := f.dictionaries[resource]; ok {
		if page, exists := byProject[projectID]; exists {
			return page, nil
		}
	}
	return api.KnowledgeDictionaryPage{}, nil
}
func (f *fakeAPI) CreateKnowledgeDictionaryEntry(_ context.Context, _ string, resource string, projectID int64, input api.KnowledgeDictionaryMutation) (api.KnowledgeDictionaryEntry, error) {
	f.dictionaryCreateCalls++
	f.lastDictionaryResource, f.lastAdminProjectID, f.lastDictionaryMutation = resource, projectID, input
	return api.KnowledgeDictionaryEntry{ID: 99, ProjectID: projectID, Code: input.Code, Name: input.Name, Version: 1}, nil
}
func (f *fakeAPI) UpdateKnowledgeDictionaryEntry(_ context.Context, _ string, resource string, projectID, entryID int64, input api.KnowledgeDictionaryMutation) (api.KnowledgeDictionaryEntry, error) {
	f.dictionaryUpdateCalls++
	f.lastDictionaryResource, f.lastAdminProjectID, f.lastAdminID, f.lastDictionaryMutation = resource, projectID, entryID, input
	return api.KnowledgeDictionaryEntry{ID: entryID, ProjectID: projectID, Code: input.Code, Name: input.Name, Version: input.Version + 1}, nil
}
func (f *fakeAPI) DeleteKnowledgeDictionaryEntry(_ context.Context, _ string, resource string, projectID, entryID int64) error {
	f.dictionaryDeleteCalls++
	f.lastDictionaryResource, f.lastAdminProjectID, f.lastAdminID = resource, projectID, entryID
	return nil
}
func (f *fakeAPI) ImportKnowledgeDictionary(_ context.Context, _ string, resource string, projectID int64, filename string, _ []byte) (api.KnowledgeDictionaryImportResult, error) {
	f.dictionaryImportCalls++
	f.lastDictionaryResource, f.lastAdminProjectID, f.lastDictionaryImportName = resource, projectID, filename
	return api.KnowledgeDictionaryImportResult{OptionCount: 2}, nil
}
func (f *fakeAPI) ExportKnowledgeDictionary(_ context.Context, _ string, resource string, projectID int64) (string, []byte, error) {
	f.dictionaryExportCalls++
	f.lastDictionaryResource, f.lastAdminProjectID = resource, projectID
	if len(f.exportedDictionary) > 0 {
		return resource + ".xlsx", f.exportedDictionary, nil
	}
	return resource + ".xlsx", []byte("xlsx"), nil
}

func (f *fakeAPI) KnowledgeBaseWorkspace(_ context.Context, _ string, projectID, departmentID int64) (api.KnowledgeBaseWorkspace, error) {
	f.lastAdminProjectID = projectID
	workspace := f.knowledgeWorkspaces[projectID]
	if departmentID > 0 && f.knowledgeGrants[projectID] != nil {
		if grants, ok := f.knowledgeGrants[projectID][departmentID]; ok {
			workspace.DepartmentID, workspace.KnowledgeBaseIDs = grants.DepartmentID, grants.KnowledgeBaseIDs
		}
	}
	return workspace, nil
}

func (f *fakeAPI) ListKnowledgeBaseLibraries(_ context.Context, _ string, projectID int64) (api.KnowledgeBaseWorkspace, error) {
	f.lastAdminProjectID = projectID
	return f.knowledgeWorkspaces[projectID], nil
}

func (f *fakeAPI) CreateKnowledgeBase(_ context.Context, _ string, projectID int64, input api.KnowledgeBase) (api.KnowledgeBase, error) {
	f.knowledgeCreateCalls++
	f.lastAdminProjectID = projectID
	f.lastKnowledgeBase = input
	input.ID = 11
	input.Version = 1
	return input, nil
}

func (f *fakeAPI) UpdateKnowledgeBase(_ context.Context, _ string, projectID int64, input api.KnowledgeBase) (api.KnowledgeBase, error) {
	f.knowledgeUpdateCalls++
	f.lastAdminProjectID, f.lastAdminID = projectID, input.ID
	f.lastKnowledgeBase = input
	input.Version++
	return input, nil
}

func (f *fakeAPI) DeleteKnowledgeBase(_ context.Context, _ string, projectID, knowledgeBaseID int64) error {
	f.knowledgeDeleteCalls++
	f.lastAdminProjectID, f.lastAdminID = projectID, knowledgeBaseID
	return nil
}

func (f *fakeAPI) ListKnowledgeBaseNodes(_ context.Context, _ string, projectID, knowledgeBaseID int64) (api.KnowledgeBaseNodes, error) {
	f.lastAdminProjectID, f.lastAdminID = projectID, knowledgeBaseID
	if f.knowledgeNodes[projectID] == nil {
		return api.KnowledgeBaseNodes{}, nil
	}
	return f.knowledgeNodes[projectID][knowledgeBaseID], nil
}

func (f *fakeAPI) CreateKnowledgeBaseNode(_ context.Context, _ string, projectID, knowledgeBaseID int64, input api.KnowledgeBaseNodeMutation) (api.KnowledgeBaseNode, error) {
	f.knowledgeNodeCreateCalls++
	f.lastAdminProjectID, f.lastAdminID = projectID, knowledgeBaseID
	f.lastKnowledgeNode = input
	return api.KnowledgeBaseNode{ID: 23, KnowledgeBaseID: knowledgeBaseID, Code: input.Code, Name: input.Name, ValueType: input.ValueType, Version: 1, Options: input.Options}, nil
}

func (f *fakeAPI) UpdateKnowledgeBaseNode(_ context.Context, _ string, projectID, knowledgeBaseID, nodeID int64, input api.KnowledgeBaseNodeMutation) (api.KnowledgeBaseNode, error) {
	f.knowledgeNodeUpdateCalls++
	f.lastAdminProjectID, f.lastAdminID = projectID, nodeID
	f.lastKnowledgeNode = input
	return api.KnowledgeBaseNode{ID: nodeID, KnowledgeBaseID: knowledgeBaseID, Code: input.Code, Name: input.Name, ValueType: input.ValueType, Version: input.Version + 1, Options: input.Options}, nil
}

func (f *fakeAPI) DeleteKnowledgeBaseNode(_ context.Context, _ string, projectID, _, nodeID int64) error {
	f.knowledgeNodeDeleteCalls++
	f.lastAdminProjectID, f.lastAdminID = projectID, nodeID
	return nil
}

func (f *fakeAPI) KnowledgeBaseDepartmentGrants(_ context.Context, _ string, projectID, departmentID int64) (api.KnowledgeBaseDepartmentGrants, error) {
	f.lastAdminProjectID = projectID
	if f.knowledgeGrants[projectID] == nil {
		return api.KnowledgeBaseDepartmentGrants{DepartmentID: departmentID}, nil
	}
	return f.knowledgeGrants[projectID][departmentID], nil
}

func (f *fakeAPI) SetKnowledgeBaseDepartmentGrants(_ context.Context, _ string, projectID, departmentID int64, knowledgeBaseIDs []int64) (api.KnowledgeBaseDepartmentGrants, error) {
	f.knowledgeGrantCalls++
	f.lastAdminProjectID = projectID
	f.lastKnowledgeGrantIDs = append([]int64(nil), knowledgeBaseIDs...)
	return api.KnowledgeBaseDepartmentGrants{DepartmentID: departmentID, KnowledgeBaseIDs: knowledgeBaseIDs}, nil
}

func (f *fakeAPI) ImportKnowledgeBase(_ context.Context, _ string, projectID, _, _ int64, filename string, _ []byte) (api.KnowledgeBaseImportResult, error) {
	f.knowledgeImportCalls++
	f.lastAdminProjectID = projectID
	f.lastKnowledgeImportName = filename
	return api.KnowledgeBaseImportResult{KnowledgeBaseID: 9, NodeID: 22, OptionCount: 2}, nil
}

func (f *fakeAPI) ExportKnowledgeBase(_ context.Context, _ string, projectID, knowledgeBaseID int64) (string, []byte, error) {
	f.knowledgeExportCalls++
	f.lastAdminProjectID, f.lastAdminID = projectID, knowledgeBaseID
	if f.exportedKnowledge == nil {
		return "知识库.xlsx", []byte("kb-bytes"), nil
	}
	return "知识库.xlsx", f.exportedKnowledge, nil
}

func (f *fakeAPI) ExportKnowledgeBaseNodeOptions(_ context.Context, _ string, projectID, _, nodeID int64) (string, []byte, error) {
	f.knowledgeExportCalls++
	f.lastAdminProjectID, f.lastAdminID = projectID, nodeID
	if f.exportedKnowledge == nil {
		return "选项.xlsx", []byte("option-bytes"), nil
	}
	return "选项.xlsx", f.exportedKnowledge, nil
}

func (f *fakeAPI) ListPlatformFiles(_ context.Context, _ string, projectID int64, query api.PlatformFileQuery) (api.PlatformFilePage, error) {
	f.platformFileListCalls++
	f.lastAdminProjectID = projectID
	f.lastPlatformFileQuery = query
	return f.platformFilePages[projectID], nil
}

func (f *fakeAPI) CreatePlatformFileIntent(_ context.Context, _ string, projectID int64, input api.PlatformFileIntentInput) (api.PlatformFileIntent, error) {
	f.platformFileIntentCalls++
	f.lastAdminProjectID = projectID
	f.lastPlatformFileIntent = input
	return api.PlatformFileIntent{File: api.PlatformFile{ID: 21, ProjectID: projectID, OriginalName: input.FileName, Purpose: input.Purpose, Version: 1}, UploadToken: "upload-secret", UploadURL: "/content", CompleteURL: "/complete"}, nil
}

func (f *fakeAPI) UploadPlatformFileContent(_ context.Context, _, uploadToken string, projectID, fileID int64, body io.Reader, size int64, progress api.UploadProgress) (api.PlatformFile, error) {
	if progress != nil {
		if body != nil {
			_, _ = io.Copy(io.Discard, body)
		}
		progress(size, size)
	}
	f.platformFileUploadCalls++
	f.lastAdminProjectID, f.lastAdminID = projectID, fileID
	f.lastPlatformFileToken = uploadToken
	return api.PlatformFile{ID: fileID, ProjectID: projectID, Status: "UPLOAD_PENDING", Version: 1}, nil
}

func (f *fakeAPI) CompletePlatformFile(_ context.Context, _, uploadToken string, projectID, fileID int64, checksum string) (api.PlatformFile, error) {
	f.platformFileCompleteCalls++
	f.lastAdminProjectID, f.lastAdminID = projectID, fileID
	f.lastPlatformFileToken = uploadToken
	f.lastPlatformFileChecksum = checksum
	return api.PlatformFile{ID: fileID, ProjectID: projectID, Status: "AVAILABLE", Version: 2, SHA256: checksum}, nil
}

func (f *fakeAPI) DownloadPlatformFile(_ context.Context, _ string, projectID, fileID int64) (string, []byte, error) {
	f.platformFileDownloadCalls++
	f.lastAdminProjectID, f.lastAdminID = projectID, fileID
	if f.exportedPlatformFile == nil {
		return "file.bin", []byte("file-bytes"), nil
	}
	return "file.bin", f.exportedPlatformFile, nil
}

func (f *fakeAPI) QuarantinePlatformFile(_ context.Context, _ string, projectID, fileID, version int64) (api.PlatformFile, error) {
	f.platformFileQuarantineCalls++
	f.lastAdminProjectID, f.lastAdminID = projectID, fileID
	f.lastPlatformFileVersion = version
	return api.PlatformFile{ID: fileID, ProjectID: projectID, Status: "QUARANTINED", Version: version + 1}, nil
}

func (f *fakeAPI) Notifications(context.Context, string, bool, string) (api.NotificationPage, error) {
	return f.notifications, nil
}
func (f *fakeAPI) SubscribeNotifications(ctx context.Context, _ string, callback func(api.NotificationSummary)) error {
	f.subscribeCalls.Add(1)
	for _, summary := range f.summaries {
		callback(summary)
	}
	<-ctx.Done()
	return ctx.Err()
}
func (f *fakeAPI) MarkNotificationRead(context.Context, string, int64) error {
	f.readCalls++
	return nil
}
func (f *fakeAPI) MarkAllNotificationsRead(context.Context, string) error {
	f.readAllCalls++
	return nil
}
func (f *fakeAPI) UpdateProfile(_ context.Context, _ string, name, phone, email string) (api.User, error) {
	f.profileCalls++
	return api.User{RealName: name, Phone: phone, Email: email}, f.profileErr
}
func (f *fakeAPI) ChangePassword(context.Context, string, string, string) error {
	f.passwordCalls++
	return f.passwordErr
}
func (f *fakeAPI) ResolveURL(path string) (string, error) {
	return "https://platform.example" + path, nil
}
func (f *fakeAPI) Logout(context.Context, string) error { f.logoutCalls++; return nil }

type memorySecrets struct {
	mu     sync.Mutex
	value  []byte
	values map[string][]byte
	err    error
}

func (s *memorySecrets) Get(key string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if value, ok := s.values[key]; ok {
		return append([]byte(nil), value...), s.err
	}
	if key == accessTokenKey {
		return append([]byte(nil), s.value...), s.err
	}
	return nil, s.err
}
func (s *memorySecrets) Set(key string, v []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.values == nil {
		s.values = map[string][]byte{}
	}
	s.values[key] = append([]byte(nil), v...)
	if key == accessTokenKey {
		s.value = append([]byte(nil), v...)
	}
	return s.err
}
func (s *memorySecrets) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.values, key)
	if key == accessTokenKey {
		s.value = nil
	}
	return nil
}

type memoryPrefs struct {
	username string
	apiURL   string
	theme    string
	campusID int64
}

func (p *memoryPrefs) RememberedUsername() string           { return p.username }
func (p *memoryPrefs) SetRememberedUsername(v string) error { p.username = v; return nil }
func (p *memoryPrefs) APIURL() string                       { return p.apiURL }
func (p *memoryPrefs) SetAPIURL(v string) error             { p.apiURL = v; return nil }
func (p *memoryPrefs) ThemeMode() string                    { return p.theme }
func (p *memoryPrefs) SetThemeMode(v string) error          { p.theme = v; return nil }
func (p *memoryPrefs) CampusID() int64                      { return p.campusID }
func (p *memoryPrefs) SetCampusID(v int64) error            { p.campusID = v; return nil }

func eventually(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for !condition() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if !condition() {
		t.Fatal("等待异步状态更新超时")
	}
}
