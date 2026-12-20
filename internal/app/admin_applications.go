package app

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"time"

	"emis-desktop/internal/api"
)

func (a *App) openApplicationCenter(project api.Project) {
	a.applicationCenterOpen, a.applicationProjectID = true, project.ID
	a.applicationOptions, a.applicationError = api.BusinessApplicationAdminOptions{}, ""
	a.applicationFormOpen, a.applicationDeleteOpen, a.applicationCatalogOpen = false, false, false
	a.applicationMenuOpen, a.applicationMenuFormOpen, a.applicationMenuDeleteOpen = false, false, false
	a.applicationDeleteID, a.applicationMenuAppID, a.applicationMenuDeleteID = 0, 0, 0
	a.loadBusinessApplications()
}

func (a *App) closeApplicationCenter() {
	a.applicationGeneration++
	a.applicationCenterOpen, a.applicationFormOpen, a.applicationDeleteOpen, a.applicationCatalogOpen = false, false, false, false
	a.applicationMenuOpen, a.applicationMenuFormOpen, a.applicationMenuDeleteOpen = false, false, false
	a.applicationLoading, a.applicationCatalogLoading = false, false
	a.applicationProjectID, a.applicationDeleteID, a.applicationMenuAppID, a.applicationMenuDeleteID = 0, 0, 0, 0
}

func (a *App) closeBusinessApplicationCatalog() {
	a.applicationGeneration++
	a.applicationCatalogOpen, a.applicationCatalogLoading = false, false
	a.applicationCatalogSelected = -1
}

func (a *App) loadBusinessApplications() {
	a.applicationGeneration++
	generation, projectID, token, path := a.applicationGeneration, a.applicationProjectID, a.token, a.activeMenu.Path
	if projectID <= 0 {
		return
	}
	a.applicationLoading, a.applicationError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		options, err := a.api.BusinessApplicationAdminOptions(ctx, token, projectID)
		a.post(func() {
			if generation != a.applicationGeneration || !a.applicationCenterOpen || projectID != a.applicationProjectID || path != a.activeMenu.Path {
				return
			}
			a.applicationLoading = false
			if err != nil {
				a.applicationError = err.Error()
				return
			}
			a.applicationOptions = options
			if a.applicationMenuOpen {
				found := false
				for _, item := range options.Applications {
					if item.ID == a.applicationMenuAppID {
						found = true
						a.applicationMenuAppName = item.Name
						break
					}
				}
				if !found {
					a.applicationMenuOpen, a.applicationMenuFormOpen, a.applicationMenuDeleteOpen = false, false, false
					a.applicationMenuAppID, a.applicationMenuDeleteID = 0, 0
				}
			}
		})
	})
}

func (a *App) openBusinessApplicationForm(application *api.BusinessApplication) {
	if a.applicationLoading {
		return
	}
	a.applicationGeneration++
	a.applicationFormOpen, a.applicationEditingID = true, 0
	a.applicationKey, a.applicationName, a.applicationShortName, a.applicationDescription = "", "", "", ""
	a.applicationIcon, a.applicationColor, a.applicationSoftColor = "panels-top-left", "#2878D0", "#EAF3FC"
	a.applicationOrder, a.applicationEnabled, a.applicationDefaultPath, a.applicationVersion = "0", true, "", 0
	a.applicationError = ""
	if application == nil {
		return
	}
	a.applicationEditingID, a.applicationKey, a.applicationName = application.ID, application.Key, application.Name
	a.applicationShortName, a.applicationDescription, a.applicationIcon = application.ShortName, application.Description, application.IconKey
	a.applicationColor, a.applicationSoftColor, a.applicationOrder = application.Color, application.SoftColor, strconv.Itoa(application.Order)
	a.applicationEnabled, a.applicationDefaultPath, a.applicationVersion = application.Enabled, application.DefaultPath, application.Version
}

func (a *App) submitBusinessApplication() {
	key, name, icon := strings.TrimSpace(a.applicationKey), strings.TrimSpace(a.applicationName), strings.TrimSpace(a.applicationIcon)
	order, err := strconv.Atoi(strings.TrimSpace(a.applicationOrder))
	if key == "" || name == "" || icon == "" {
		a.applicationError = "应用标识、名称和图标不能为空"
		return
	}
	if err != nil || order < 0 || order > 9999 {
		a.applicationError = "排序必须在 0 至 9999 之间"
		return
	}
	application := api.BusinessApplication{ID: a.applicationEditingID, ProjectID: a.applicationProjectID, Key: key, Name: name, ShortName: strings.TrimSpace(a.applicationShortName), Description: strings.TrimSpace(a.applicationDescription), IconKey: icon, Color: strings.ToUpper(strings.TrimSpace(a.applicationColor)), SoftColor: strings.ToUpper(strings.TrimSpace(a.applicationSoftColor)), Order: order, Enabled: a.applicationEnabled, DefaultPath: strings.TrimSpace(a.applicationDefaultPath), Version: a.applicationVersion}
	a.applicationGeneration++
	generation, projectID, token, path := a.applicationGeneration, a.applicationProjectID, a.token, a.activeMenu.Path
	a.applicationLoading, a.applicationError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var err error
		if application.ID > 0 {
			_, err = a.api.UpdateBusinessApplication(ctx, token, projectID, application)
		} else {
			_, err = a.api.CreateBusinessApplication(ctx, token, projectID, application)
		}
		a.post(func() {
			if generation != a.applicationGeneration || !a.applicationCenterOpen || projectID != a.applicationProjectID || path != a.activeMenu.Path {
				return
			}
			a.applicationLoading = false
			if err != nil {
				a.applicationError = err.Error()
				return
			}
			a.applicationFormOpen = false
			a.messageSuccess("应用保存成功")
			a.loadBusinessApplications()
		})
	})
}

func (a *App) requestBusinessApplicationDelete(application api.BusinessApplication) {
	a.applicationDeleteOpen, a.applicationDeleteID, a.applicationDeleteLabel = true, application.ID, application.Name
	a.applicationError = ""
}

func (a *App) confirmBusinessApplicationDelete() {
	if a.applicationDeleteID <= 0 || a.applicationLoading {
		return
	}
	a.applicationGeneration++
	generation, projectID, applicationID, token, path := a.applicationGeneration, a.applicationProjectID, a.applicationDeleteID, a.token, a.activeMenu.Path
	a.applicationLoading, a.applicationError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := a.api.DeleteBusinessApplication(ctx, token, projectID, applicationID)
		a.post(func() {
			if generation != a.applicationGeneration || !a.applicationCenterOpen || projectID != a.applicationProjectID || path != a.activeMenu.Path {
				return
			}
			a.applicationLoading = false
			if err != nil {
				a.applicationError = err.Error()
				return
			}
			a.applicationDeleteOpen, a.applicationDeleteID = false, 0
			a.messageSuccess("应用删除成功")
			a.loadBusinessApplications()
		})
	})
}

func (a *App) openBusinessApplicationCatalog() {
	if a.applicationLoading {
		return
	}
	a.applicationCatalogOpen, a.applicationCatalogQuery, a.applicationCatalogError = true, "", ""
	a.applicationCatalog, a.applicationCatalogSelected, a.applicationCopyMenus = nil, -1, true
	a.searchBusinessApplicationCatalog()
}

func (a *App) searchBusinessApplicationCatalog() {
	if !a.applicationCatalogOpen || a.applicationCatalogLoading {
		return
	}
	a.applicationGeneration++
	generation, projectID, token, path, query := a.applicationGeneration, a.applicationProjectID, a.token, a.activeMenu.Path, strings.TrimSpace(a.applicationCatalogQuery)
	a.applicationCatalogLoading, a.applicationCatalogError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		catalog, err := a.api.BusinessApplicationCatalog(ctx, token, projectID, query)
		a.post(func() {
			if generation != a.applicationGeneration || !a.applicationCatalogOpen || projectID != a.applicationProjectID || path != a.activeMenu.Path {
				return
			}
			a.applicationCatalogLoading = false
			if err != nil {
				a.applicationCatalogError = err.Error()
				return
			}
			a.applicationCatalog, a.applicationCatalogSelected = catalog, -1
		})
	})
}

func (a *App) selectBusinessApplicationCatalog(index int) {
	if index < 0 || index >= len(a.applicationCatalog) || a.applicationCatalog[index].AlreadyAdded {
		return
	}
	a.applicationCatalogSelected = index
	application := a.applicationCatalog[index].Application
	a.applicationKey, a.applicationName, a.applicationShortName, a.applicationDescription = application.Key, application.Name, application.ShortName, application.Description
	a.applicationIcon, a.applicationColor, a.applicationSoftColor = application.IconKey, application.Color, application.SoftColor
	a.applicationOrder, a.applicationEnabled, a.applicationDefaultPath = strconv.Itoa(application.Order), application.Enabled, application.DefaultPath
}

func (a *App) copyBusinessApplication() {
	if a.applicationCatalogSelected < 0 || a.applicationCatalogSelected >= len(a.applicationCatalog) || a.applicationLoading {
		return
	}
	item := a.applicationCatalog[a.applicationCatalogSelected]
	order, err := strconv.Atoi(strings.TrimSpace(a.applicationOrder))
	if err != nil || order < 0 || order > 9999 {
		a.applicationCatalogError = "排序必须在 0 至 9999 之间"
		return
	}
	application := api.BusinessApplication{Key: strings.TrimSpace(a.applicationKey), Name: strings.TrimSpace(a.applicationName), ShortName: strings.TrimSpace(a.applicationShortName), Description: strings.TrimSpace(a.applicationDescription), IconKey: strings.TrimSpace(a.applicationIcon), Color: strings.ToUpper(strings.TrimSpace(a.applicationColor)), SoftColor: strings.ToUpper(strings.TrimSpace(a.applicationSoftColor)), Order: order, Enabled: a.applicationEnabled, DefaultPath: strings.TrimSpace(a.applicationDefaultPath)}
	if application.Key == "" || application.Name == "" || application.IconKey == "" {
		a.applicationCatalogError = "应用标识、名称和图标不能为空"
		return
	}
	input := api.BusinessApplicationCopyInput{SourceProjectID: item.SourceProjectID, SourceApplicationID: item.Application.ID, SourceVersion: item.Application.Version, CopyMenus: a.applicationCopyMenus, Application: application}
	a.applicationGeneration++
	generation, projectID, token, path := a.applicationGeneration, a.applicationProjectID, a.token, a.activeMenu.Path
	a.applicationLoading, a.applicationCatalogError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_, err := a.api.CopyBusinessApplication(ctx, token, projectID, input)
		a.post(func() {
			if generation != a.applicationGeneration || !a.applicationCatalogOpen || projectID != a.applicationProjectID || path != a.activeMenu.Path {
				return
			}
			a.applicationLoading = false
			if err != nil {
				a.applicationCatalogError = err.Error()
				return
			}
			a.applicationCatalogOpen = false
			a.messageSuccess("应用复制成功")
			a.loadBusinessApplications()
		})
	})
}

var applicationMenuKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{1,63}$`)
var applicationMenuCodePattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]{1,63}$`)

func (a *App) currentApplicationMenus() []api.BusinessApplicationMenu {
	for _, application := range a.applicationOptions.Applications {
		if application.ID == a.applicationMenuAppID {
			if application.Menus == nil {
				return nil
			}
			return application.Menus
		}
	}
	return nil
}

func (a *App) openBusinessApplicationMenus(application api.BusinessApplication) {
	a.applicationMenuOpen, a.applicationMenuAppID, a.applicationMenuAppName = true, application.ID, application.Name
	a.applicationMenuFormOpen, a.applicationMenuDeleteOpen = false, false
	a.applicationFormOpen, a.applicationDeleteOpen, a.applicationCatalogOpen = false, false, false
	a.applicationMenuDeleteID = 0
	a.loadBusinessApplications()
}

func (a *App) closeBusinessApplicationMenus() {
	a.applicationGeneration++
	a.applicationMenuOpen, a.applicationMenuFormOpen, a.applicationMenuDeleteOpen = false, false, false
	a.applicationMenuAppID, a.applicationMenuDeleteID = 0, 0
}

func (a *App) openBusinessApplicationMenuForm(menu *api.BusinessApplicationMenu) {
	if a.applicationLoading {
		return
	}
	a.applicationGeneration++
	a.applicationMenuFormOpen, a.applicationMenuEditingID, a.applicationMenuVersion = true, 0, 0
	a.applicationMenuNodeType, a.applicationMenuParent = "页面", "无（根节点）"
	a.applicationMenuKey, a.applicationMenuTitle, a.applicationMenuPath, a.applicationMenuComponent = "", "", "", ""
	a.applicationMenuIcon, a.applicationMenuGroup, a.applicationMenuModule, a.applicationMenuOrder = "file-text", "", "", "0"
	a.applicationMenuEnabled, a.applicationMenuVisible, a.applicationMenuPatientContext = true, true, false
	a.applicationMenuPermissionChecks = []bool{true, false, false, false, false, false}
	a.applicationMenuButtons, a.applicationMenuButtonCode, a.applicationMenuButtonName = nil, "", ""
	a.applicationError = ""
	if menu == nil {
		return
	}
	a.applicationMenuEditingID, a.applicationMenuVersion = menu.ID, menu.Version
	a.applicationMenuNodeType = businessApplicationMenuNodeLabel(menu.NodeType)
	a.applicationMenuParent = "无（根节点）"
	if menu.ParentMenuID != nil {
		for _, item := range a.currentApplicationMenus() {
			if item.ID == *menu.ParentMenuID {
				a.applicationMenuParent = businessApplicationMenuParentLabel(item)
				break
			}
		}
	}
	a.applicationMenuKey, a.applicationMenuTitle = menu.Key, menu.Title
	a.applicationMenuPath, a.applicationMenuComponent = menu.Path, menu.ComponentKey
	a.applicationMenuIcon, a.applicationMenuGroup, a.applicationMenuModule = menu.IconKey, menu.GroupName, menu.PermissionModule
	a.applicationMenuOrder = strconv.Itoa(menu.Order)
	a.applicationMenuEnabled, a.applicationMenuVisible, a.applicationMenuPatientContext = menu.Enabled, menu.NavigationVisible, menu.PatientContextRequired
	a.applicationMenuPermissionChecks = permissionChecksFromMask(menu.PermissionMask)
	a.applicationMenuButtons = append([]api.BusinessApplicationMenuButtonPermission(nil), menu.ButtonPermissions...)
}

func (a *App) addBusinessApplicationMenuButton() {
	code := strings.ToUpper(strings.TrimSpace(a.applicationMenuButtonCode))
	name := strings.TrimSpace(a.applicationMenuButtonName)
	if !applicationMenuCodePattern.MatchString(code) {
		a.applicationError = "按钮权限编码必须由大写字母、数字和下划线组成"
		return
	}
	if name == "" || len([]rune(name)) > 80 {
		a.applicationError = "按钮权限名称为必填项且不能超过 80 个字符"
		return
	}
	for _, button := range a.applicationMenuButtons {
		if button.Code == code {
			a.applicationError = "按钮权限编码不能重复"
			return
		}
	}
	if len(a.applicationMenuButtons) >= 50 {
		a.applicationError = "按钮权限不能超过 50 项"
		return
	}
	a.applicationMenuButtons = append(a.applicationMenuButtons, api.BusinessApplicationMenuButtonPermission{Code: code, Name: name})
	a.applicationMenuButtonCode, a.applicationMenuButtonName, a.applicationError = "", "", ""
}

func (a *App) removeBusinessApplicationMenuButton(index int) {
	if index < 0 || index >= len(a.applicationMenuButtons) || a.applicationMenuButtons[index].ID > 0 {
		return
	}
	a.applicationMenuButtons = append(a.applicationMenuButtons[:index], a.applicationMenuButtons[index+1:]...)
}

func (a *App) submitBusinessApplicationMenu() {
	if a.applicationLoading {
		return
	}
	title, key, icon := strings.TrimSpace(a.applicationMenuTitle), strings.TrimSpace(a.applicationMenuKey), strings.TrimSpace(a.applicationMenuIcon)
	order, err := strconv.Atoi(strings.TrimSpace(a.applicationMenuOrder))
	if title == "" || len([]rune(title)) > 80 {
		a.applicationError = "菜单名称为必填项且不能超过 80 个字符"
		return
	}
	if a.applicationMenuEditingID == 0 && !applicationMenuKeyPattern.MatchString(key) {
		a.applicationError = "菜单标识必须由小写字母、数字和连字符组成"
		return
	}
	if !applicationMenuKeyPattern.MatchString(icon) {
		a.applicationError = "图标编码无效"
		return
	}
	if err != nil || order < 0 || order > 9999 {
		a.applicationError = "排序必须在 0 至 9999 之间"
		return
	}
	menu := api.BusinessApplicationMenu{
		ID: a.applicationMenuEditingID, ProjectID: a.applicationProjectID, ApplicationID: a.applicationMenuAppID,
		Key: key, Title: title, IconKey: icon, Order: order, Enabled: a.applicationMenuEnabled,
		NavigationVisible: a.applicationMenuVisible, Version: a.applicationMenuVersion,
	}
	if a.applicationMenuNodeType == "目录" {
		menu.NodeType = "DIRECTORY"
	} else {
		menu.NodeType = "PAGE"
		menu.Path = strings.TrimSpace(a.applicationMenuPath)
		menu.ComponentKey = strings.TrimSpace(a.applicationMenuComponent)
		menu.GroupName = strings.TrimSpace(a.applicationMenuGroup)
		menu.PermissionModule = strings.ToUpper(strings.TrimSpace(a.applicationMenuModule))
		menu.PermissionMask = permissionMaskFromChecks(a.applicationMenuPermissionChecks)
		menu.PatientContextRequired = a.applicationMenuPatientContext
		menu.ButtonPermissions = append([]api.BusinessApplicationMenuButtonPermission(nil), a.applicationMenuButtons...)
		menu.ParentMenuID = a.selectedApplicationMenuParentID()
		if err := validateApplicationMenuPath(menu.Path); err != nil {
			a.applicationError = err.Error()
			return
		}
		if !applicationMenuKeyPattern.MatchString(menu.ComponentKey) {
			a.applicationError = "页面组件编码无效"
			return
		}
		if len([]rune(menu.GroupName)) > 60 {
			a.applicationError = "分组名称不能超过 60 个字符"
			return
		}
		if menu.PermissionModule != "" && !applicationMenuCodePattern.MatchString(menu.PermissionModule) {
			a.applicationError = "权限模块编码无效"
			return
		}
	}
	a.applicationGeneration++
	generation, projectID, applicationID, token, path := a.applicationGeneration, a.applicationProjectID, a.applicationMenuAppID, a.token, a.activeMenu.Path
	a.applicationLoading, a.applicationError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var err error
		if menu.ID > 0 {
			_, err = a.api.UpdateBusinessApplicationMenu(ctx, token, projectID, applicationID, menu)
		} else {
			_, err = a.api.CreateBusinessApplicationMenu(ctx, token, projectID, applicationID, menu)
		}
		a.post(func() {
			if generation != a.applicationGeneration || !a.applicationCenterOpen || !a.applicationMenuOpen || projectID != a.applicationProjectID || applicationID != a.applicationMenuAppID || path != a.activeMenu.Path {
				return
			}
			a.applicationLoading = false
			if err != nil {
				a.applicationError = err.Error()
				return
			}
			a.applicationMenuFormOpen = false
			a.messageSuccess("应用菜单保存成功")
			a.loadBusinessApplications()
		})
	})
}

func (a *App) selectedApplicationMenuParentID() *int64 {
	if a.applicationMenuParent == "" || a.applicationMenuParent == "无（根节点）" {
		return nil
	}
	for _, node := range businessApplicationMenuDirectories(a.currentApplicationMenus()) {
		if businessApplicationMenuParentLabel(node.Menu) == a.applicationMenuParent {
			id := node.Menu.ID
			return &id
		}
	}
	return nil
}

func (a *App) requestBusinessApplicationMenuDelete(menu api.BusinessApplicationMenu) {
	a.applicationMenuDeleteOpen, a.applicationMenuDeleteID = true, menu.ID
	a.applicationMenuDeleteLabel = menu.Title + "（" + menu.Key + "）"
	a.applicationError = ""
}

func (a *App) confirmBusinessApplicationMenuDelete() {
	if a.applicationLoading || a.applicationMenuDeleteID <= 0 {
		return
	}
	a.applicationGeneration++
	generation, projectID, applicationID, menuID, token, path := a.applicationGeneration, a.applicationProjectID, a.applicationMenuAppID, a.applicationMenuDeleteID, a.token, a.activeMenu.Path
	a.applicationLoading, a.applicationError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := a.api.DeleteBusinessApplicationMenu(ctx, token, projectID, applicationID, menuID)
		a.post(func() {
			if generation != a.applicationGeneration || !a.applicationCenterOpen || !a.applicationMenuOpen || projectID != a.applicationProjectID || applicationID != a.applicationMenuAppID || path != a.activeMenu.Path {
				return
			}
			a.applicationLoading = false
			if err != nil {
				a.applicationError = err.Error()
				return
			}
			a.applicationMenuDeleteOpen = false
			a.messageSuccess("应用菜单删除成功")
			a.loadBusinessApplications()
		})
	})
}

func (a *App) moveBusinessApplicationMenu(menuID int64, delta int) {
	if a.applicationLoading || menuID <= 0 || delta == 0 {
		return
	}
	siblings := businessApplicationMenuSiblings(a.currentApplicationMenus(), menuID)
	index := -1
	for i, menu := range siblings {
		if menu.ID == menuID {
			index = i
			break
		}
	}
	next := index + delta
	if index < 0 || next < 0 || next >= len(siblings) {
		return
	}
	siblings[index], siblings[next] = siblings[next], siblings[index]
	items := make([]api.BusinessApplicationMenuReorderItem, 0, len(siblings))
	for i, menu := range siblings {
		items = append(items, api.BusinessApplicationMenuReorderItem{MenuID: menu.ID, ParentMenuID: menu.ParentMenuID, Order: (i + 1) * 10, Version: menu.Version})
	}
	a.applicationGeneration++
	generation, projectID, applicationID, token, path := a.applicationGeneration, a.applicationProjectID, a.applicationMenuAppID, a.token, a.activeMenu.Path
	a.applicationLoading, a.applicationError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := a.api.ReorderBusinessApplicationMenus(ctx, token, projectID, applicationID, api.BusinessApplicationMenuReorderInput{Menus: items})
		a.post(func() {
			if generation != a.applicationGeneration || !a.applicationCenterOpen || !a.applicationMenuOpen || projectID != a.applicationProjectID || applicationID != a.applicationMenuAppID || path != a.activeMenu.Path {
				return
			}
			a.applicationLoading = false
			if err != nil {
				a.applicationError = err.Error()
				return
			}
			a.loadBusinessApplications()
		})
	})
}
