package app

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"emis-desktop/internal/api"
)

func (a *App) openPlatformMenu(menu api.PortalMenu) {
	if a.applicationCenterOpen {
		a.closeApplicationCenter()
	}
	a.activeMenu = menu
	a.screen = screenPlatformAdmin
	a.adminLoadID++
	a.adminLoading = false
	a.errorMessage, a.adminSearch, a.adminError, a.adminPage = "", "", "", 0
	if menu.Path == "/dictionaries" {
		a.dictionaryResource = "dictionaries"
		a.dictionaryFormOpen, a.deleteConfirmOpen = false, false
		a.dictionarySearch, a.dictionaryItemSearch = "", ""
		a.dictionaryPage, a.dictionaryItemPage = 0, 0
		a.dictionarySelectedID, a.dictionarySelectedName, a.dictionarySelectedType = 0, "", ""
		a.dictionaryRows, a.dictionaryItems, a.dictionaryTotal = nil, nil, 0
		a.loadDictionariesAdmin()
		return
	}
	if menu.Path == "/projects" {
		a.loadProjectsAdmin()
		return
	}
	if menu.Path == "/users" {
		a.loadUsersAdmin()
		return
	}
	if menu.Path == "/departments" {
		a.loadDepartmentsAdmin()
		return
	}
	if menu.Path == "/roles" {
		a.loadRolesAdmin()
		return
	}
	if menu.Path == "/project-menus" {
		a.loadProjectMenusAdmin()
		return
	}
	if menu.Path == "/medications" {
		a.loadMedicationsAdmin()
		return
	}
	if knowledgeDictionaryResource(menu.Path) != "" {
		a.knowledgeDictionaryFormOpen, a.deleteConfirmOpen = false, false
		a.knowledgeDictionaryKeyword, a.knowledgeDictionaryStatus, a.knowledgeDictionaryStatusLabel = "", "", "全部"
		a.knowledgeDictionaryPage, a.knowledgeDictionaryPageSize, a.knowledgeDictionaryPageSizeLabel = 1, 50, "50"
		a.loadKnowledgeDictionaryAdmin()
		return
	}
	if menu.Path == "/knowledge-base" {
		a.knowledgeBaseFormOpen, a.knowledgeBaseLibraryFormOpen, a.knowledgeBaseOptionsOpen, a.deleteConfirmOpen = false, false, false, false
		a.knowledgeBaseView = "content"
		a.knowledgeBaseCollapsed = map[int64]bool{}
		a.loadKnowledgeBaseAdmin()
		return
	}
	if menu.Path == "/files" {
		a.platformFileFormOpen, a.deleteConfirmOpen = false, false
		a.platformFileKeyword, a.platformFileStatus, a.platformFileStatusLabel, a.platformFilePurpose = "", "", "全部", ""
		a.platformFilePage, a.platformFilePageSize, a.platformFilePageSizeLabel = 1, 50, "50"
		a.loadPlatformFilesAdmin()
		return
	}
	if resource := adminResourceForPath(menu.Path); resource != "" {
		a.loadAdminResource(resource)
	}
}

func adminResourceForPath(path string) string {
	switch path {
	case "/configs":
		return "configs"
	case "/logs":
		return "logs"
	case "/campuses":
		return "campuses"
	case "/users":
		return "users"
	case "/roles":
		return "roles"
	case "/departments":
		return "departments"
	case "/dictionaries":
		return "dictionaries"
	case "/medications":
		return "medications"
	default:
		return ""
	}
}

func (a *App) loadProjectMenusAdmin() {
	a.menuGeneration++
	generation := a.menuGeneration
	a.menuLoading, a.menuError = true, ""
	projectID := a.menuProjectID
	if projectID <= 0 && len(a.projects) > 0 {
		projectID = a.projects[0].ID
		a.menuProjectID = projectID
		a.menuProjectSelection = strconv.FormatInt(projectID, 10) + "  " + a.projects[0].Name
	}
	if projectID <= 0 {
		a.menuLoading = false
		a.menuError = "暂无可管理项目"
		return
	}
	token, path := a.token, a.activeMenu.Path
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		campuses, campusesLoaded := a.fetchCampusDirectory(ctx, token)
		options, err := a.api.ProjectMenuAdminOptions(ctx, token, projectID)
		a.post(func() {
			if generation != a.menuGeneration || path != a.activeMenu.Path || projectID != a.menuProjectID {
				return
			}
			a.applyCampusDirectory(campuses, campusesLoaded)
			a.menuLoading = false
			if err != nil {
				a.menuError = err.Error()
				return
			}
			a.menuOptions = options
		})
	})
}

func (a *App) selectMenuProject(value string) {
	idValue := strings.TrimSpace(strings.SplitN(value, "  ", 2)[0])
	id, err := strconv.ParseInt(idValue, 10, 64)
	if err != nil || id <= 0 || id == a.menuProjectID {
		return
	}
	a.menuProjectID, a.menuProjectSelection = id, value
	a.menuOptions = api.ProjectMenuAdminOptions{}
	a.menuFormOpen, a.menuDeleteOpen = false, false
	a.menuDeleteID = 0
	a.menuCollapsed = map[int64]bool{}
	a.loadProjectMenusAdmin()
}

func (a *App) toggleProjectMenuCollapsed(id int64) {
	if a.menuCollapsed == nil {
		a.menuCollapsed = map[int64]bool{}
	}
	a.menuCollapsed[id] = !a.menuCollapsed[id]
}

func menuFormParentLabel(menu api.ProjectMenu) string {
	return fmt.Sprintf("%s（#%d）", menu.Name, menu.ID)
}

func (a *App) openProjectMenuForm(menu *api.ProjectMenu) {
	a.menuGeneration++
	a.menuFormOpen, a.menuEditingID = true, 0
	a.menuName, a.menuParent, a.menuType = "", "无（根节点）", "C"
	a.menuModule, a.menuAction, a.menuPath, a.menuComponent, a.menuIcon = "", "", "", "", ""
	a.menuOrder, a.menuVisible, a.menuStatus, a.menuError = "0", "显示", "正常", ""
	a.menuLayout = projectMenuLayoutLabel(api.MenuLayoutStandard)
	a.initMenuCampusForm(menu)
	if menu == nil {
		return
	}
	a.menuEditingID = menu.ID
	a.menuName, a.menuType, a.menuModule, a.menuAction = menu.Name, menu.MenuType, menu.ModuleCode, menu.CustomAction
	a.menuPath, a.menuComponent, a.menuIcon, a.menuOrder = menu.Path, menu.Component, menu.Icon, strconv.Itoa(menu.Order)
	// 后端未返回 layout（空串/未知值）时回填标准页面。
	a.menuLayout = projectMenuLayoutLabel(menu.Layout)
	if menu.Visible == "1" {
		a.menuVisible = "隐藏"
	}
	if menu.Status == "1" {
		a.menuStatus = "停用"
	}
	for _, node := range projectMenuTree(a.menuOptions.Menus) {
		if node.Menu.ID == menu.ParentID {
			a.menuParent = strings.Repeat("　", node.Depth) + menuFormParentLabel(node.Menu)
		}
	}
}

func (a *App) submitProjectMenu() {
	name, module := strings.TrimSpace(a.menuName), strings.TrimSpace(a.menuModule)
	order, err := strconv.Atoi(strings.TrimSpace(a.menuOrder))
	if name == "" || module == "" {
		a.menuError = "菜单名称和模块编码不能为空"
		return
	}
	if err != nil || order < 0 {
		a.menuError = "排序必须是非负整数"
		return
	}
	if a.menuType == "F" && strings.TrimSpace(a.menuAction) == "" {
		a.menuError = "按钮菜单必须填写自定义动作编码"
		return
	}
	parentID := int64(0)
	for _, parent := range a.menuOptions.Menus {
		if strings.HasSuffix(a.menuParent, menuFormParentLabel(parent)) {
			parentID = parent.ID
		}
	}
	action := ""
	if a.menuType == "F" {
		action = strings.TrimSpace(a.menuAction)
	}
	menu := api.ProjectMenu{ID: a.menuEditingID, ProjectID: a.menuProjectID, ParentID: parentID, Name: name, MenuType: a.menuType, ModuleCode: module, CustomAction: action, Path: strings.TrimSpace(a.menuPath), Component: strings.TrimSpace(a.menuComponent), Icon: strings.TrimSpace(a.menuIcon), Order: order, Visible: "0", Status: "0", Layout: projectMenuLayoutCode(a.menuLayout), CampusIDs: a.checkedCampusIDs(a.menuCampusChecks, a.menuUnknownCampusIDs)}
	if a.menuVisible == "隐藏" {
		menu.Visible = "1"
	}
	if a.menuStatus == "停用" {
		menu.Status = "1"
	}
	a.menuGeneration++
	generation, token, projectID, path := a.menuGeneration, a.token, a.menuProjectID, a.activeMenu.Path
	a.menuLoading, a.menuError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var err error
		if menu.ID > 0 {
			err = a.api.UpdateProjectMenu(ctx, token, projectID, menu)
		} else {
			_, err = a.api.CreateProjectMenu(ctx, token, projectID, menu)
		}
		a.post(func() {
			if generation != a.menuGeneration || projectID != a.menuProjectID || path != a.activeMenu.Path {
				return
			}
			a.menuLoading = false
			if err != nil {
				a.menuError = err.Error()
				return
			}
			a.menuFormOpen = false
			a.messageSuccess("菜单保存成功")
			a.loadProjectMenusAdmin()
		})
	})
}

func (a *App) requestProjectMenuDelete(menu api.ProjectMenu) {
	a.menuDeleteOpen, a.menuDeleteID, a.menuDeleteLabel = true, menu.ID, menu.Name
}

func (a *App) confirmProjectMenuDelete() {
	if a.menuDeleteID <= 0 || a.menuLoading {
		return
	}
	a.menuGeneration++
	generation, token, projectID, menuID, path := a.menuGeneration, a.token, a.menuProjectID, a.menuDeleteID, a.activeMenu.Path
	a.menuLoading, a.menuError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := a.api.DeleteProjectMenu(ctx, token, projectID, menuID)
		a.post(func() {
			if generation != a.menuGeneration || projectID != a.menuProjectID || path != a.activeMenu.Path {
				return
			}
			a.menuLoading = false
			if err != nil {
				a.menuError = err.Error()
				return
			}
			a.menuDeleteOpen, a.menuDeleteID = false, 0
			a.messageSuccess("菜单删除成功")
			a.loadProjectMenusAdmin()
		})
	})
}
