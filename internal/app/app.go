// Package app 持有桌面端全部界面状态与业务动作：会话、工作台、平台管理、
// 知识库与临床字典。只访问平台 HTTP API，不连接数据库，不复制服务端权限算法；
// 操作系统能力经接口注入，默认适配器在 internal/desktop。
package app

import (
	"context"
	"io"
	"time"

	"emis-desktop/internal/api"
	"emis-desktop/internal/desktop"
	"github.com/egoist/mygo/ui"
)

const accessTokenKey = "access-token"

// PlatformAPI 是平台 HTTP API 的客户端契约，生产实现为 internal/api.Client。
type PlatformAPI interface {
	Health(context.Context) error
	Login(context.Context, string, string, string) (api.LoginData, error)
	Me(context.Context, string) (api.User, error)
	Projects(context.Context, string) ([]api.Project, error)
	BoundProjects(context.Context, string) ([]api.Project, error)
	CreateProject(context.Context, string, api.Project) (api.Project, error)
	UpdateProject(context.Context, string, api.Project) error
	DeleteProject(context.Context, string, int64) error
	PortalMenus(context.Context, string) ([]api.PortalMenuGroup, error)
	AdminResources(context.Context, string) ([]api.AdminResource, error)
	AdminRows(context.Context, string, string, int64) (api.AdminRows, error)
	UserAdminOptions(context.Context, string, int64) (api.UserAdminOptions, error)
	DepartmentAdminOptions(context.Context, string, int64) (api.DepartmentAdminOptions, error)
	RoleAdminOptions(context.Context, string, int64) (api.RoleAdminOptions, error)
	RolePolicy(context.Context, string, int64, int64) (api.RolePolicyDetail, error)
	ProjectMenuAdminOptions(context.Context, string, int64) (api.ProjectMenuAdminOptions, error)
	CreateProjectMenu(context.Context, string, int64, api.ProjectMenu) (api.ProjectMenu, error)
	UpdateProjectMenu(context.Context, string, int64, api.ProjectMenu) error
	DeleteProjectMenu(context.Context, string, int64, int64) error
	BusinessApplicationAdminOptions(context.Context, string, int64) (api.BusinessApplicationAdminOptions, error)
	CreateBusinessApplication(context.Context, string, int64, api.BusinessApplication) (api.BusinessApplication, error)
	UpdateBusinessApplication(context.Context, string, int64, api.BusinessApplication) (api.BusinessApplication, error)
	DeleteBusinessApplication(context.Context, string, int64, int64) error
	BusinessApplicationCatalog(context.Context, string, int64, string) ([]api.BusinessApplicationCatalogItem, error)
	CopyBusinessApplication(context.Context, string, int64, api.BusinessApplicationCopyInput) (api.BusinessApplication, error)
	ListBusinessApplicationMenus(context.Context, string, int64, int64) ([]api.BusinessApplicationMenu, error)
	CreateBusinessApplicationMenu(context.Context, string, int64, int64, api.BusinessApplicationMenu) (api.BusinessApplicationMenu, error)
	UpdateBusinessApplicationMenu(context.Context, string, int64, int64, api.BusinessApplicationMenu) (api.BusinessApplicationMenu, error)
	DeleteBusinessApplicationMenu(context.Context, string, int64, int64, int64) error
	ReorderBusinessApplicationMenus(context.Context, string, int64, int64, api.BusinessApplicationMenuReorderInput) error
	CreateAdminRow(context.Context, string, string, map[string]string) error
	UpdateAdminRow(context.Context, string, string, int64, map[string]string) error
	DeleteAdminRow(context.Context, string, string, int64, int64) error
	ListKnowledgeDictionary(context.Context, string, string, int64, api.KnowledgeDictionaryQuery) (api.KnowledgeDictionaryPage, error)
	CreateKnowledgeDictionaryEntry(context.Context, string, string, int64, api.KnowledgeDictionaryMutation) (api.KnowledgeDictionaryEntry, error)
	UpdateKnowledgeDictionaryEntry(context.Context, string, string, int64, int64, api.KnowledgeDictionaryMutation) (api.KnowledgeDictionaryEntry, error)
	DeleteKnowledgeDictionaryEntry(context.Context, string, string, int64, int64) error
	ImportKnowledgeDictionary(context.Context, string, string, int64, string, []byte) (api.KnowledgeDictionaryImportResult, error)
	ExportKnowledgeDictionary(context.Context, string, string, int64) (string, []byte, error)
	KnowledgeBaseWorkspace(context.Context, string, int64, int64) (api.KnowledgeBaseWorkspace, error)
	ListKnowledgeBaseLibraries(context.Context, string, int64) (api.KnowledgeBaseWorkspace, error)
	CreateKnowledgeBase(context.Context, string, int64, api.KnowledgeBase) (api.KnowledgeBase, error)
	UpdateKnowledgeBase(context.Context, string, int64, api.KnowledgeBase) (api.KnowledgeBase, error)
	DeleteKnowledgeBase(context.Context, string, int64, int64) error
	ListKnowledgeBaseNodes(context.Context, string, int64, int64) (api.KnowledgeBaseNodes, error)
	CreateKnowledgeBaseNode(context.Context, string, int64, int64, api.KnowledgeBaseNodeMutation) (api.KnowledgeBaseNode, error)
	UpdateKnowledgeBaseNode(context.Context, string, int64, int64, int64, api.KnowledgeBaseNodeMutation) (api.KnowledgeBaseNode, error)
	DeleteKnowledgeBaseNode(context.Context, string, int64, int64, int64) error
	KnowledgeBaseDepartmentGrants(context.Context, string, int64, int64) (api.KnowledgeBaseDepartmentGrants, error)
	SetKnowledgeBaseDepartmentGrants(context.Context, string, int64, int64, []int64) (api.KnowledgeBaseDepartmentGrants, error)
	ImportKnowledgeBase(context.Context, string, int64, int64, int64, string, []byte) (api.KnowledgeBaseImportResult, error)
	ExportKnowledgeBase(context.Context, string, int64, int64) (string, []byte, error)
	ExportKnowledgeBaseNodeOptions(context.Context, string, int64, int64, int64) (string, []byte, error)
	ListPlatformFiles(context.Context, string, int64, api.PlatformFileQuery) (api.PlatformFilePage, error)
	CreatePlatformFileIntent(context.Context, string, int64, api.PlatformFileIntentInput) (api.PlatformFileIntent, error)
	UploadPlatformFileContent(context.Context, string, string, int64, int64, io.Reader, int64) (api.PlatformFile, error)
	CompletePlatformFile(context.Context, string, string, int64, int64, string) (api.PlatformFile, error)
	DownloadPlatformFile(context.Context, string, int64, int64) (string, []byte, error)
	QuarantinePlatformFile(context.Context, string, int64, int64, int64) (api.PlatformFile, error)
	Notifications(context.Context, string, bool, string) (api.NotificationPage, error)
	SubscribeNotifications(context.Context, string, func(api.NotificationSummary)) error
	MarkNotificationRead(context.Context, string, int64) error
	MarkAllNotificationsRead(context.Context, string) error
	UpdateProfile(context.Context, string, string, string, string) (api.User, error)
	ChangePassword(context.Context, string, string, string) error
	ResolveURL(string) (string, error)
	Logout(context.Context, string) error
}

// SecretStore 是系统安全存储契约，登录令牌只进这里。
type SecretStore interface {
	Get(string) ([]byte, error)
	Set(string, []byte) error
	Delete(string) error
}

// Preferences 是本地偏好契约，只记工号与主题。
type Preferences interface {
	RememberedUsername() string
	SetRememberedUsername(string) error
	ThemeMode() string
	SetThemeMode(string) error
}

// ExternalOpener 用系统浏览器打开业务项目入口。
type ExternalOpener interface {
	OpenExternal(string) error
}

type screen uint8

const (
	screenRestoring screen = iota
	screenLogin
	screenWorkbench
	screenPlatformAdmin
)

// App 持有全部界面状态；界面状态只在 UI 线程改，异步结果经 post 回 UI 线程。
type App struct {
	api     PlatformAPI
	secrets SecretStore
	prefs   Preferences
	opener  ExternalOpener
	update  func(func())
	async   func(func())
	now     func() time.Time
	watch   func(func())

	screen       screen
	themeMode    string
	themeFrom    string
	themeAnimAt  time.Time
	pending      bool
	username     string
	password     string
	showPassword bool
	remember     bool
	slider       ui.Point
	verified     bool
	errorMessage string

	token                               string
	user                                api.User
	projects                            []api.Project
	menuGroups                          []api.PortalMenuGroup
	projectPage                         int
	activeMenu                          api.PortalMenu
	adminResources                      map[string]api.AdminResource
	adminRows                           []map[string]any
	adminTotal                          int
	adminSearch                         string
	adminLoading                        bool
	adminLoadID                         uint64
	adminError                          string
	adminFormOpen                       bool
	adminEditingID                      int64
	adminPage                           int
	adminPageSize                       int
	deleteConfirmOpen                   bool
	deleteVersion                       int64
	deleteResource                      string
	deleteID                            int64
	deleteLabel                         string
	configName                          string
	configKey                           string
	configValue                         string
	configType                          string
	configRemark                        string
	projectFormOpen                     bool
	projectEditingID                    int64
	projectName                         string
	projectDescription                  string
	projectBaseURL                      string
	projectEnabled                      bool
	applicationCenterOpen               bool
	applicationProjectID                int64
	applicationOptions                  api.BusinessApplicationAdminOptions
	applicationGeneration               uint64
	applicationLoading                  bool
	applicationError                    string
	applicationFormOpen                 bool
	applicationEditingID                int64
	applicationKey                      string
	applicationName                     string
	applicationShortName                string
	applicationDescription              string
	applicationIcon                     string
	applicationColor                    string
	applicationSoftColor                string
	applicationOrder                    string
	applicationEnabled                  bool
	applicationDefaultPath              string
	applicationVersion                  int64
	applicationDeleteOpen               bool
	applicationDeleteID                 int64
	applicationDeleteLabel              string
	applicationCatalogOpen              bool
	applicationCatalogQuery             string
	applicationCatalog                  []api.BusinessApplicationCatalogItem
	applicationCatalogLoading           bool
	applicationCatalogError             string
	applicationCatalogSelected          int
	applicationCopyMenus                bool
	applicationMenuOpen                 bool
	applicationMenuAppID                int64
	applicationMenuAppName              string
	applicationMenuFormOpen             bool
	applicationMenuDeleteOpen           bool
	applicationMenuDeleteID             int64
	applicationMenuDeleteLabel          string
	applicationMenuEditingID            int64
	applicationMenuVersion              int64
	applicationMenuNodeType             string
	applicationMenuParent               string
	applicationMenuKey                  string
	applicationMenuTitle                string
	applicationMenuPath                 string
	applicationMenuComponent            string
	applicationMenuIcon                 string
	applicationMenuGroup                string
	applicationMenuModule               string
	applicationMenuOrder                string
	applicationMenuEnabled              bool
	applicationMenuVisible              bool
	applicationMenuPatientContext       bool
	applicationMenuPermissionChecks     []bool
	applicationMenuButtons              []api.BusinessApplicationMenuButtonPermission
	applicationMenuButtonCode           string
	applicationMenuButtonName           string
	campusFormOpen                      bool
	campusName                          string
	campusDescription                   string
	campusEnabled                       bool
	campusProjectIDs                    map[int64]bool
	campusProjectChecks                 []bool
	dictionaryResource                  string
	dictionarySelectedType              string
	dictionaryFormOpen                  bool
	dictionaryName                      string
	dictionaryType                      string
	dictionaryStatus                    string
	dictionaryRemark                    string
	dictionarySort                      string
	dictionaryLabel                     string
	dictionaryValue                     string
	userProjectID                       int64
	userProjectSelection                string
	userOptions                         api.UserAdminOptions
	userFormOpen                        bool
	userEmployeeNo                      string
	userRealName                        string
	userDepartment                      string
	userRoleChecks                      []bool
	userPhone                           string
	userEmail                           string
	userStatus                          string
	userPassword                        string
	medicationProjectID                 int64
	medicationProjectSelection          string
	medicationFormOpen                  bool
	medicationCode                      string
	medicationName                      string
	medicationGenericName               string
	medicationPinyin                    string
	medicationSpecification             string
	medicationDosageForm                string
	medicationUnit                      string
	medicationManufacturer              string
	medicationApprovalNumber            string
	medicationCategory                  string
	medicationStatus                    string
	medicationRemark                    string
	knowledgeDictionaryProjectID        int64
	knowledgeDictionaryProjectSelection string
	knowledgeDictionaryEntries          []api.KnowledgeDictionaryEntry
	knowledgeDictionaryTotal            int64
	knowledgeDictionaryActive           int64
	knowledgeDictionaryInactive         int64
	knowledgeDictionaryPage             int
	knowledgeDictionaryPageSize         int
	knowledgeDictionaryTotalPages       int
	knowledgeDictionaryKeyword          string
	knowledgeDictionaryStatus           string
	knowledgeDictionaryStatusLabel      string
	knowledgeDictionaryPageSizeLabel    string
	knowledgeDictionaryPermissions      api.AdminPermissions
	knowledgeDictionaryFormOpen         bool
	knowledgeDictionaryCode             string
	knowledgeDictionaryName             string
	knowledgeDictionaryPinyin           string
	knowledgeDictionaryWubi             string
	knowledgeDictionaryComment          string
	knowledgeDictionaryOrder            string
	knowledgeDictionaryStatusForm       string
	knowledgeDictionaryVersion          int64
	knowledgeBaseProjectID              int64
	knowledgeBaseProjectSelection       string
	knowledgeBaseWorkspace              api.KnowledgeBaseWorkspace
	knowledgeBaseNodes                  []api.KnowledgeBaseNode
	knowledgeBasePermissions            api.AdminPermissions
	knowledgeBaseLibraryID              int64
	knowledgeBaseLibrarySelection       string
	knowledgeBaseCollapsed              map[int64]bool
	knowledgeBaseNodeID                 int64
	knowledgeBaseDepartmentID           int64
	knowledgeBaseDepartmentSelection    string
	knowledgeBaseGrantedIDs             []int64
	knowledgeBaseGrantChecks            map[int64]bool
	knowledgeBaseView                   string
	knowledgeBaseFormOpen               bool
	knowledgeBaseLibraryFormOpen        bool
	knowledgeBaseOptionsOpen            bool
	knowledgeBaseFormKind               string
	knowledgeBaseCode                   string
	knowledgeBaseName                   string
	knowledgeBaseDescription            string
	knowledgeBaseIdentifier             string
	knowledgeBaseBusinessDomain         string
	knowledgeBaseDictionaryType         string
	knowledgeBaseValueTypeLabel         string
	knowledgeBaseParentLabel            string
	knowledgeBaseMaxLength              string
	knowledgeBaseOrder                  string
	knowledgeBaseStatusForm             string
	knowledgeBaseVersion                int64
	knowledgeBaseOptions                []api.KnowledgeBaseNodeOption
	knowledgeBaseOptionsTruncated       bool
	platformFileProjectID               int64
	platformFileProjectSelection        string
	platformFiles                       []api.PlatformFile
	platformFileTotal                   int64
	platformFilePage                    int
	platformFilePageSize                int
	platformFileTotalPages              int
	platformFileKeyword                 string
	platformFileStatus                  string
	platformFileStatusLabel             string
	platformFilePurpose                 string
	platformFilePageSizeLabel           string
	platformFileFormOpen                bool
	platformFileUploadPath              string
	platformFileUploadName              string
	platformFileUploadPurpose           string
	platformFileUploadBusinessType      string
	platformFileUploadBusinessID        string
	files                               FileDialog
	departmentProjectID                 int64
	departmentProjectSelection          string
	departmentOptions                   api.DepartmentAdminOptions
	departmentFormOpen                  bool
	departmentName                      string
	departmentParent                    string
	departmentOrder                     string
	departmentStatus                    string
	roleProjectID                       int64
	roleProjectSelection                string
	roleOptions                         api.RoleAdminOptions
	roleFormOpen                        bool
	roleName                            string
	roleKey                             string
	roleParent                          string
	roleCanDelegate                     bool
	roleDataScope                       string
	roleValidFrom                       string
	roleValidUntil                      string
	roleStatus                          string
	roleRemark                          string
	roleMenuSelected                    []bool
	roleMenuChecks                      [][]bool
	roleDepartmentChecks                []bool
	menuProjectID                       int64
	menuProjectSelection                string
	menuOptions                         api.ProjectMenuAdminOptions
	menuFormOpen                        bool
	menuEditingID                       int64
	menuName                            string
	menuParent                          string
	menuType                            string
	menuModule                          string
	menuAction                          string
	menuPath                            string
	menuComponent                       string
	menuIcon                            string
	menuOrder                           string
	menuVisible                         string
	menuStatus                          string
	menuDeleteOpen                      bool
	menuDeleteID                        int64
	menuDeleteLabel                     string
	menuLoading                         bool
	menuError                           string
	menuGeneration                      uint64
	menuCollapsed                       map[int64]bool

	accountMenuOpen bool
	profileOpen     bool
	passwordOpen    bool
	profileName     string
	profilePhone    string
	profileEmail    string
	currentPassword string
	newPassword     string
	confirmPassword string
	accountMessage  string

	notificationOpen     bool
	notificationUnread   bool
	notificationCategory string
	notificationLoading  bool
	notificationPage     api.NotificationPage
	notificationError    string
	notificationStatus   string
	notificationCancel   context.CancelFunc
	notificationRetry    time.Duration
	platformOnline       bool
	platformHealthCancel context.CancelFunc
	platformHealthEvery  time.Duration
}

// New 装配应用状态，外部打开与文件对话框默认用 internal/desktop 适配器。
func New(client PlatformAPI, secrets SecretStore, prefs Preferences) *App {
	a := &App{api: client, secrets: secrets, prefs: prefs, opener: desktop.ShellOpener{}, files: desktop.FileDialog{}, screen: screenRestoring}
	a.update = func(fn func()) { fn() }
	a.async = func(fn func()) { go fn() }
	a.now = time.Now
	a.notificationRetry = 60 * time.Second
	a.platformHealthEvery = time.Minute
	a.adminPageSize = 10
	a.knowledgeDictionaryPage, a.knowledgeDictionaryPageSize = 1, 50
	a.knowledgeDictionaryStatusLabel, a.knowledgeDictionaryPageSizeLabel = "全部", "50"
	if prefs != nil {
		a.username = prefs.RememberedUsername()
		a.remember = a.username != ""
		a.themeMode = normalizeTheme(prefs.ThemeMode())
	} else {
		a.themeMode = themeDark
	}
	applyPalette(a.currentTheme())
	return a
}

func (a *App) post(fn func()) { a.update(fn) }

// projectLabel 返回项目下拉选项文案“名称（编码）”，未找到返回空串。
func (a *App) projectLabel(id int64) string {
	for _, project := range a.projects {
		if project.ID == id {
			return project.Name + "（" + project.Code + "）"
		}
	}
	return ""
}

// SetUpdate 注入窗口 UI 线程调度器，异步结果经它回 UI 线程落状态。
func (a *App) SetUpdate(update func(func())) { a.update = update }

// SetWatch 注入通知长连接的后台运行器。
func (a *App) SetWatch(watch func(func())) { a.watch = watch }
