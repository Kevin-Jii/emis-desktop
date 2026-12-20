package app

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"emis-desktop/internal/api"
)

// 三级模型（项目 × 院区 × 菜单）桌面端逻辑：一期当前院区解析与切换、
// 用户/菜单表单的院区勾选、院区菜单配置；二期角色/部门适用院区多选、
// 列表适用院区展示与角色授权树按院区分组。服务端为准：桌面端只声明
// 当前院区与维护适用集合，不靠前端隐藏做隔离（session 按当前院区过滤
// 角色在服务端完成）。
// 兼容口径：后端未上线时院区目录接口 404、用户/角色/部门无 campusIds，
// 界面退化为改造前现状，不报错、不清已有归属/适用集合。

const defaultCampusNoneLabel = "无默认院区"

// resolveCurrentCampus 按「本机上次选择 → 默认院区 → 第一个归属」解析当前院区。
// 用户无院区归属返回 0（不限/全部院区）；本机偏好不在归属内时不生效，
// 避免换账号登录串到上一个用户的院区。
func resolveCurrentCampus(user api.User, savedCampusID int64) int64 {
	if len(user.CampusIDs) == 0 {
		return 0
	}
	for _, id := range user.CampusIDs {
		if id == savedCampusID && id > 0 {
			return id
		}
	}
	for _, id := range user.CampusIDs {
		if id == user.DefaultCampusID && id > 0 {
			return id
		}
	}
	for _, id := range user.CampusIDs {
		if id > 0 {
			return id
		}
	}
	return 0
}

// campusLabel 是院区下拉选项文案“名称（编码）”，无编码时只显示名称。
func campusLabel(campus api.Campus) string {
	if strings.TrimSpace(campus.Code) == "" {
		return campus.Name
	}
	return campus.Name + "（" + campus.Code + "）"
}

// campusOptionLabel 按 ID 返回选项文案；目录里没有（目录未加载或院区已删）
// 时回落“院区 #ID”，保证切换器与表单仍可辨认、不丢选择。
func (a *App) campusOptionLabel(id int64) string {
	for _, campus := range a.campuses {
		if campus.ID == id {
			return campusLabel(campus)
		}
	}
	return fmt.Sprintf("院区 #%d", id)
}

// campusCheckboxLabel 是勾选列表文案，停用院区加后缀提示。
func campusCheckboxLabel(campus api.Campus) string {
	label := campusLabel(campus)
	if !campus.Enabled {
		label += "（停用）"
	}
	return label
}

// userCampusIDs 返回去重后的用户院区归属（保持服务端顺序）。
func userCampusIDs(user api.User) []int64 {
	seen := map[int64]bool{}
	ids := make([]int64, 0, len(user.CampusIDs))
	for _, id := range user.CampusIDs {
		if id > 0 && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	return ids
}

// fetchCampusDirectory 尽力拉院区目录：失败（旧后端 404、无权限、网络）
// 返回 loaded=false，调用方保留已有目录并退化为无院区界面，绝不阻塞主流程。
func (a *App) fetchCampusDirectory(ctx context.Context, token string) ([]api.Campus, bool) {
	campuses, err := a.api.Campuses(ctx, token)
	if err != nil {
		return nil, false
	}
	return campuses, true
}

// applyCampusDirectory 在 UI 线程落院区目录；loaded=false 时保留旧目录。
func (a *App) applyCampusDirectory(campuses []api.Campus, loaded bool) {
	if !loaded {
		return
	}
	a.campuses, a.campusesLoaded = campuses, true
}

// savedCampusID 读本机偏好的上次院区选择（UI 线程调用）。
func (a *App) savedCampusID() int64 {
	if a.prefs == nil {
		return 0
	}
	return a.prefs.CampusID()
}

// switchCampus 切换工作台当前院区：持久化本机偏好并按院区刷新项目列表。
// 刷新失败时回滚到原院区，避免界面院区与项目列表不一致。
func (a *App) switchCampus(id int64) {
	if id <= 0 || id == a.currentCampusID {
		a.campusSelection = a.campusOptionLabel(a.currentCampusID)
		return
	}
	allowed := false
	for _, campusID := range userCampusIDs(a.user) {
		if campusID == id {
			allowed = true
		}
	}
	if !allowed {
		a.campusSelection = a.campusOptionLabel(a.currentCampusID)
		return
	}
	previous := a.currentCampusID
	a.currentCampusID = id
	a.campusSelection = a.campusOptionLabel(id)
	if a.prefs != nil {
		_ = a.prefs.SetCampusID(id)
	}
	a.campusLoadID++
	loadID, token := a.campusLoadID, a.token
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		projects, err := a.api.BoundProjects(ctx, token, id)
		a.post(func() {
			if loadID != a.campusLoadID || a.token != token {
				return
			}
			if err != nil {
				a.currentCampusID = previous
				a.campusSelection = a.campusOptionLabel(previous)
				if a.prefs != nil {
					_ = a.prefs.SetCampusID(previous)
				}
				a.errorMessage = "切换院区失败：" + err.Error()
				return
			}
			a.projects, a.projectPage, a.errorMessage = projects, 0, ""
		})
	})
}

// initCampusChecks 把已选院区 ID 拆成与目录对齐的勾选状态，
// 目录外的 ID（目录未加载/院区已删/停用未返回）单独保留，
// 保存时合并回去，绝不因目录缺失把已有归属清掉。
func (a *App) initCampusChecks(selected []int64) ([]bool, []int64) {
	checks := make([]bool, len(a.campuses))
	known := make(map[int64]bool, len(a.campuses))
	for index, campus := range a.campuses {
		known[campus.ID] = true
		for _, id := range selected {
			if id == campus.ID {
				checks[index] = true
			}
		}
	}
	unknown := make([]int64, 0)
	for _, id := range selected {
		if id > 0 && !known[id] {
			unknown = append(unknown, id)
		}
	}
	return checks, unknown
}

// checkedCampusIDs 合并勾选与目录外保留 ID，得到要保存的院区集合。
func (a *App) checkedCampusIDs(checks []bool, unknown []int64) []int64 {
	ids := make([]int64, 0, len(unknown))
	seen := map[int64]bool{}
	for index, campus := range a.campuses {
		if index < len(checks) && checks[index] && !seen[campus.ID] {
			seen[campus.ID] = true
			ids = append(ids, campus.ID)
		}
	}
	for _, id := range unknown {
		if id > 0 && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	return ids
}

// adminIDList 从管理行里宽容解析 ID 集合：兼容逗号串（role_ids 同口径）、
// JSON 数组与单个数值；按 keys 顺序取第一个有值的键。
func adminIDList(row map[string]any, keys ...string) []int64 {
	for _, key := range keys {
		value, ok := row[key]
		if !ok || value == nil {
			continue
		}
		var ids []int64
		switch typed := value.(type) {
		case string:
			for _, item := range strings.Split(typed, ",") {
				if id, err := strconv.ParseInt(strings.TrimSpace(item), 10, 64); err == nil && id > 0 {
					ids = append(ids, id)
				}
			}
		case []any:
			for _, item := range typed {
				if id := adminInt64(item); id > 0 {
					ids = append(ids, id)
				}
			}
		case []int64:
			for _, id := range typed {
				if id > 0 {
					ids = append(ids, id)
				}
			}
		default:
			if id := adminInt64(value); id > 0 {
				ids = append(ids, id)
			}
		}
		if len(ids) > 0 {
			return ids
		}
	}
	return nil
}

// adminCampusID 从管理行宽容解析单个院区 ID（蛇形/驼峰键都认）。
func adminCampusID(row map[string]any, keys ...string) int64 {
	for _, key := range keys {
		if value, ok := row[key]; ok && value != nil {
			if id := adminInt64(value); id > 0 {
				return id
			}
		}
	}
	return 0
}

// initUserCampusForm 打开用户表单时初始化院区多选与默认院区。
func (a *App) initUserCampusForm(row map[string]any) {
	a.userCampusChecks, a.userUnknownCampusIDs = a.initCampusChecks(nil)
	a.userDefaultCampus = defaultCampusNoneLabel
	if row == nil {
		return
	}
	selected := adminIDList(row, "campus_ids", "campusIds")
	a.userCampusChecks, a.userUnknownCampusIDs = a.initCampusChecks(selected)
	if defaultID := adminCampusID(row, "default_campus_id", "defaultCampusId"); defaultID > 0 {
		a.userDefaultCampus = a.campusOptionLabel(defaultID)
	}
}

// userCampusSelection 解析用户表单院区选择：返回归属集合与默认院区。
// 默认院区必须在归属内；勾了院区未选默认时取第一个勾选院区。
func (a *App) userCampusSelection() ([]int64, int64, error) {
	ids := a.checkedCampusIDs(a.userCampusChecks, a.userUnknownCampusIDs)
	defaultID := int64(0)
	if a.userDefaultCampus != "" && a.userDefaultCampus != defaultCampusNoneLabel {
		for _, campus := range a.campuses {
			if campusLabel(campus) == a.userDefaultCampus {
				defaultID = campus.ID
			}
		}
		if defaultID == 0 {
			for _, id := range a.userUnknownCampusIDs {
				if a.campusOptionLabel(id) == a.userDefaultCampus {
					defaultID = id
				}
			}
		}
	}
	if defaultID > 0 {
		included := false
		for _, id := range ids {
			if id == defaultID {
				included = true
			}
		}
		if !included {
			return nil, 0, fmt.Errorf("默认院区必须在已勾选的院区内")
		}
	} else if len(ids) > 0 {
		defaultID = ids[0]
	}
	return ids, defaultID, nil
}

// initMenuCampusForm 打开菜单表单时初始化适用院区多选。
func (a *App) initMenuCampusForm(menu *api.ProjectMenu) {
	var selected []int64
	if menu != nil {
		selected = menu.CampusIDs
	}
	a.menuCampusChecks, a.menuUnknownCampusIDs = a.initCampusChecks(selected)
}

// initRoleCampusForm 打开角色表单时初始化适用院区多选（二期）。
// 目录未加载时已选 ID 全部进 unknown 保留，保存不带字段、不清空。
func (a *App) initRoleCampusForm(selected []int64) {
	a.roleCampusChecks, a.roleUnknownCampusIDs = a.initCampusChecks(selected)
}

// initDepartmentCampusForm 打开部门表单时初始化适用院区多选（二期）。
// 优先用部门选项里的 campusIds，选项未带时回落管理行 campus_ids/campusIds。
func (a *App) initDepartmentCampusForm(row map[string]any) {
	var selected []int64
	if row != nil {
		selected = adminIDList(row, "campus_ids", "campusIds")
		if id := adminInt64(row["dept_id"]); id > 0 {
			for _, department := range a.departmentOptions.Departments {
				if department.ID == id && len(department.CampusIDs) > 0 {
					selected = department.CampusIDs
				}
			}
		}
	}
	a.departmentCampusChecks, a.departmentUnknownCampusIDs = a.initCampusChecks(selected)
}

// applyCampusIDsValue 把适用院区集合写进通用管理行 values（二期角色/部门）。
// 与一期用户同口径：目录已加载才带 campusIds（逗号串），空集显式带空串，
// 后端按“显式空集 = 清空为全部院区通用”处理；目录未加载（旧后端 404）
// 不带键，后端按“未携带不触碰”保留已有集合，绝不误清。
func (a *App) applyCampusIDsValue(values map[string]string, checks []bool, unknown []int64) {
	if !a.campusesLoaded {
		return
	}
	ids := a.checkedCampusIDs(checks, unknown)
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, strconv.FormatInt(id, 10))
	}
	values["campusIds"] = strings.Join(parts, ",")
}

// campusScopeLabel 是适用院区集合文案：空集 = 全部院区，
// 非空按目录顺序列名称，目录外 ID 回落“院区 #ID”。
func (a *App) campusScopeLabel(ids []int64) string {
	if len(ids) == 0 {
		return "全部院区"
	}
	names := make([]string, 0, len(ids))
	seen := map[int64]bool{}
	for _, id := range ids {
		if id > 0 && !seen[id] {
			seen[id] = true
			names = append(names, a.campusOptionLabel(id))
		}
	}
	if len(names) == 0 {
		return "全部院区"
	}
	return strings.Join(names, "、")
}

// menuApplicableToCampus 判断菜单在某院区是否适用：空集 = 全部院区适用。
func menuApplicableToCampus(menu api.ProjectMenu, campusID int64) bool {
	if campusID <= 0 || len(menu.CampusIDs) == 0 {
		return true
	}
	for _, id := range menu.CampusIDs {
		if id == campusID {
			return true
		}
	}
	return false
}

// filterMenusForCampus 按院区过滤菜单列表（菜单管理筛选）：
// 保留适用菜单及其祖先目录，与服务端 session 过滤口径一致。
func filterMenusForCampus(menus []api.ProjectMenu, campusID int64) []api.ProjectMenu {
	if campusID <= 0 {
		return menus
	}
	byID := make(map[int64]api.ProjectMenu, len(menus))
	for _, menu := range menus {
		byID[menu.ID] = menu
	}
	keep := map[int64]bool{}
	for _, menu := range menus {
		if !menuApplicableToCampus(menu, campusID) {
			continue
		}
		for current := menu; ; {
			keep[current.ID] = true
			parent, ok := byID[current.ParentID]
			if !ok || parent.ID == current.ID || keep[parent.ID] {
				break
			}
			current = parent
		}
	}
	filtered := make([]api.ProjectMenu, 0, len(menus))
	for _, menu := range menus {
		if keep[menu.ID] {
			filtered = append(filtered, menu)
		}
	}
	return filtered
}

// menuCampusScopeLabel 是菜单列表的适用院区文案。
func (a *App) menuCampusScopeLabel(menu api.ProjectMenu) string {
	return a.campusScopeLabel(menu.CampusIDs)
}

// campusTreeGroup 是授权树按适用院区分组的一组：一级节点（模块/部门根）
// 按其自身适用院区集合归组，整棵子树跟随根节点不拆散，勾选联动不变。
// 无限定（空集）归“全部院区”组；多院区集合按集合整体归组（如“总院、东院区”），
// 避免同一子树在多个院区组重复渲染。
type campusTreeGroup struct {
	// Key 是折叠面板稳定键：空集为 all，非空为排序后 ID 逗号串。
	Key string
	// CampusIDs 是该组适用院区集合（去重排序，空 = 全部院区）。
	CampusIDs []int64
	// Roots 是一级节点在扁平化树中的下标（保持原顺序）。
	Roots []int
}

// groupTreeRootsByCampus 把扁平化树的一级节点按适用院区分组。
// 组序：全部院区组在前，其余按集合首个院区 ID、集合长度、键序稳定排序；
// 组内一级节点保持原顺序。depth/campusIDs 由调用方按节点类型提供。
func groupTreeRootsByCampus[T any](nodes []T, depth func(T) int, campusIDs func(T) []int64) []campusTreeGroup {
	groups := []campusTreeGroup{}
	indexByKey := map[string]int{}
	for index, node := range nodes {
		if depth(node) != 0 && len(groups) > 0 {
			continue
		}
		ids := normalizedCampusIDs(campusIDs(node))
		key := campusGroupKey(ids)
		if at, ok := indexByKey[key]; ok {
			groups[at].Roots = append(groups[at].Roots, index)
			continue
		}
		indexByKey[key] = len(groups)
		groups = append(groups, campusTreeGroup{Key: key, CampusIDs: ids, Roots: []int{index}})
	}
	// 稳定排序：全部院区（空集）最前，其余按首个院区 ID 升序。
	for i := 1; i < len(groups); i++ {
		for j := i; j > 0 && campusGroupLess(groups[j], groups[j-1]); j-- {
			groups[j], groups[j-1] = groups[j-1], groups[j]
		}
	}
	return groups
}

func campusGroupLess(a, b campusTreeGroup) bool {
	if len(a.CampusIDs) == 0 || len(b.CampusIDs) == 0 {
		return len(a.CampusIDs) == 0 && len(b.CampusIDs) != 0
	}
	if a.CampusIDs[0] != b.CampusIDs[0] {
		return a.CampusIDs[0] < b.CampusIDs[0]
	}
	if len(a.CampusIDs) != len(b.CampusIDs) {
		return len(a.CampusIDs) < len(b.CampusIDs)
	}
	return a.Key < b.Key
}

// normalizedCampusIDs 去重、去非正、升序，得到可比较的院区集合。
func normalizedCampusIDs(ids []int64) []int64 {
	seen := map[int64]bool{}
	normalized := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id > 0 && !seen[id] {
			seen[id] = true
			normalized = append(normalized, id)
		}
	}
	for i := 1; i < len(normalized); i++ {
		for j := i; j > 0 && normalized[j] < normalized[j-1]; j-- {
			normalized[j], normalized[j-1] = normalized[j-1], normalized[j]
		}
	}
	return normalized
}

func campusGroupKey(ids []int64) string {
	if len(ids) == 0 {
		return "all"
	}
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, strconv.FormatInt(id, 10))
	}
	return strings.Join(parts, "-")
}

// campusGroupingNeeded 判断授权树是否需要院区分组层：
// 只有一组且为全部院区（存量/旧后端）时不加分组层，退化为原树形。
func campusGroupingNeeded(groups []campusTreeGroup) bool {
	return len(groups) > 1 || (len(groups) == 1 && len(groups[0].CampusIDs) > 0)
}

// campusMenuChanges 计算院区菜单配置保存要更新的菜单（勾选 = 适用该院区）。
// 两种无法用 campusIds 表达的取消会被拦截并整体取消保存：
//   - 菜单仅限定本院区，取消后集合变空 = 全部院区适用，与意图相反；
//   - 菜单全部院区适用但目录里没有其他院区，无法限定为“除本院区外”。
//
// 全部院区适用菜单被取消时，改为限定为目录中的其他院区集合。
func campusMenuChanges(menus []api.ProjectMenu, checks []bool, campusID int64, directory []api.Campus) ([]api.ProjectMenu, error) {
	var updates []api.ProjectMenu
	var blocked []string
	for index, menu := range menus {
		desired := index < len(checks) && checks[index]
		if desired == menuApplicableToCampus(menu, campusID) {
			continue
		}
		updated := menu
		if desired {
			updated.CampusIDs = append(append([]int64(nil), menu.CampusIDs...), campusID)
			updates = append(updates, updated)
			continue
		}
		if len(menu.CampusIDs) == 0 {
			others := make([]int64, 0, len(directory))
			for _, campus := range directory {
				if campus.ID != campusID && campus.ID > 0 {
					others = append(others, campus.ID)
				}
			}
			if len(others) == 0 {
				blocked = append(blocked, menu.Name)
				continue
			}
			updated.CampusIDs = others
			updates = append(updates, updated)
			continue
		}
		remaining := make([]int64, 0, len(menu.CampusIDs))
		for _, id := range menu.CampusIDs {
			if id != campusID {
				remaining = append(remaining, id)
			}
		}
		if len(remaining) == 0 {
			blocked = append(blocked, menu.Name)
			continue
		}
		updated.CampusIDs = remaining
		updates = append(updates, updated)
	}
	if len(blocked) > 0 {
		return nil, fmt.Errorf("以下菜单取消适用后将变为全部院区适用或无其他院区可限定，已取消保存，请先在菜单管理中调整其适用院区：%s", strings.Join(blocked, "、"))
	}
	return updates, nil
}

// openCampusMenuConfig 从院区列表打开该院区的菜单配置：选项目后
// 勾选菜单是否适用该院区，保存走菜单更新 campusIds。
func (a *App) openCampusMenuConfig(row map[string]any) {
	a.campusMenuCampusID = adminInt64(row["campus_id"])
	a.campusMenuCampusName = adminString(row["name"])
	a.campusMenuOpen, a.campusMenuError = true, ""
	a.campusMenuOptions, a.campusMenuChecks = api.ProjectMenuAdminOptions{}, nil
	if a.campusMenuProjectID <= 0 && len(a.projects) > 0 {
		a.campusMenuProjectID = a.projects[0].ID
	}
	a.campusMenuProjectSelection = a.projectLabel(a.campusMenuProjectID)
	a.loadCampusMenus()
}

func (a *App) selectCampusMenuProject(id int64) {
	if id <= 0 || id == a.campusMenuProjectID {
		return
	}
	a.campusMenuProjectID = id
	a.campusMenuProjectSelection = a.projectLabel(id)
	a.loadCampusMenus()
}

func (a *App) loadCampusMenus() {
	a.campusMenuGeneration++
	generation := a.campusMenuGeneration
	projectID, campusID, token := a.campusMenuProjectID, a.campusMenuCampusID, a.token
	if projectID <= 0 {
		a.campusMenuLoading, a.campusMenuError = false, "暂无可管理项目"
		return
	}
	a.campusMenuLoading, a.campusMenuError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		campuses, campusesLoaded := a.fetchCampusDirectory(ctx, token)
		options, err := a.api.ProjectMenuAdminOptions(ctx, token, projectID)
		a.post(func() {
			if generation != a.campusMenuGeneration || projectID != a.campusMenuProjectID || campusID != a.campusMenuCampusID {
				return
			}
			a.applyCampusDirectory(campuses, campusesLoaded)
			a.campusMenuLoading = false
			if err != nil {
				a.campusMenuError = err.Error()
				return
			}
			a.campusMenuOptions = options
			a.campusMenuChecks = make([]bool, len(options.Menus))
			for index, menu := range options.Menus {
				a.campusMenuChecks[index] = menuApplicableToCampus(menu, campusID)
			}
		})
	})
}

func (a *App) submitCampusMenuConfig() {
	if a.campusMenuLoading {
		return
	}
	if !a.campusMenuOptions.Permissions.Update {
		a.campusMenuError = "当前账号没有修改项目菜单的权限"
		return
	}
	updates, err := campusMenuChanges(a.campusMenuOptions.Menus, a.campusMenuChecks, a.campusMenuCampusID, a.campuses)
	if err != nil {
		a.campusMenuError = err.Error()
		return
	}
	if len(updates) == 0 {
		a.campusMenuError = ""
		a.messageInfo("该院区菜单适用范围未变化")
		return
	}
	a.campusMenuGeneration++
	generation, token, projectID := a.campusMenuGeneration, a.token, a.campusMenuProjectID
	a.campusMenuLoading, a.campusMenuError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		var saveErr error
		saved := 0
		for _, menu := range updates {
			if saveErr = a.api.UpdateProjectMenu(ctx, token, projectID, menu); saveErr != nil {
				break
			}
			saved++
		}
		a.post(func() {
			if generation != a.campusMenuGeneration {
				return
			}
			a.campusMenuLoading = false
			if saveErr != nil {
				a.campusMenuError = fmt.Sprintf("已保存 %d/%d 个菜单后失败：%s", saved, len(updates), saveErr.Error())
			} else {
				a.messageSuccess(fmt.Sprintf("院区菜单已保存（更新 %d 个菜单）", saved))
			}
			a.loadCampusMenus()
		})
	})
}
