package app

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"emis-desktop/internal/api"
	"emis-desktop/internal/collapse"
)

func (a *App) loadDepartmentsAdmin() {
	a.adminLoadID++
	loadID := a.adminLoadID
	a.adminLoading, a.adminError = true, ""
	token, selectedID := a.token, a.departmentProjectID
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		resources, err := a.api.AdminResources(ctx, token)
		var projects []api.Project
		if err == nil {
			projects, err = a.api.Projects(ctx, token)
		}
		if selectedID <= 0 && len(projects) > 0 {
			selectedID = projects[0].ID
		}
		var rows api.AdminRows
		var options api.DepartmentAdminOptions
		if err == nil && selectedID > 0 {
			rows, err = a.api.AdminRows(ctx, token, "departments", selectedID)
		}
		if err == nil && selectedID > 0 {
			options, err = a.api.DepartmentAdminOptions(ctx, token, selectedID)
		}
		var campuses []api.Campus
		var campusesLoaded bool
		if err == nil {
			// 院区目录供部门适用院区多选与列表展示；失败降级不阻塞部门管理。
			campuses, campusesLoaded = a.fetchCampusDirectory(ctx, token)
		}
		a.post(func() {
			if loadID != a.adminLoadID || a.activeMenu.Path != "/departments" || (a.departmentProjectID > 0 && selectedID != a.departmentProjectID) {
				return
			}
			a.adminLoading = false
			if err != nil {
				a.adminError = err.Error()
				return
			}
			a.applyCampusDirectory(campuses, campusesLoaded)
			a.adminResources = make(map[string]api.AdminResource, len(resources))
			for _, item := range resources {
				a.adminResources[item.Key] = item
			}
			options.Departments = mergeDepartmentCampusIDs(options.Departments, rows.Rows)
			a.projects, a.departmentProjectID, a.departmentOptions = projects, selectedID, options
			a.departmentProjectSelection = a.projectLabel(selectedID)
			a.adminRows, a.adminTotal = rows.Rows, rows.Total
		})
	})
}

// mergeDepartmentCampusIDs 兼容部门适用院区只在管理行返回的口径：
// options 未带 campusIds 时从行 campus_ids/campusIds 补齐，供列表与表单使用。
func mergeDepartmentCampusIDs(departments []api.DepartmentOption, rows []map[string]any) []api.DepartmentOption {
	byID := make(map[int64][]int64, len(rows))
	for _, row := range rows {
		if ids := adminIDList(row, "campus_ids", "campusIds"); len(ids) > 0 {
			byID[adminInt64(row["dept_id"])] = ids
		}
	}
	for index := range departments {
		if len(departments[index].CampusIDs) == 0 {
			departments[index].CampusIDs = byID[departments[index].ID]
		}
	}
	return departments
}

func (a *App) selectDepartmentProject(id int64) {
	if id <= 0 || id == a.departmentProjectID {
		return
	}
	a.departmentProjectID, a.departmentProjectSelection, a.adminPage = id, a.projectLabel(id), 0
	a.departmentFormOpen, a.deleteConfirmOpen, a.adminEditingID = false, false, 0
	a.departmentName, a.departmentParent, a.departmentOrder, a.departmentStatus = "", "", "", ""
	a.loadDepartmentsAdmin()
}

func userDepartmentLabel(department api.DepartmentOption) string {
	return fmt.Sprintf("%s（#%d）", department.Name, department.ID)
}

func (a *App) selectUserProject(id int64) {
	if id <= 0 || id == a.userProjectID {
		return
	}
	a.userProjectID, a.userProjectSelection, a.adminPage = id, a.projectLabel(id), 0
	a.loadUsersAdmin()
}

func (a *App) loadRolesAdmin() {
	a.adminLoadID++
	loadID := a.adminLoadID
	a.adminLoading, a.adminError = true, ""
	token, selectedID := a.token, a.roleProjectID
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		resources, err := a.api.AdminResources(ctx, token)
		var projects []api.Project
		if err == nil {
			projects, err = a.api.Projects(ctx, token)
		}
		if selectedID <= 0 && len(projects) > 0 {
			selectedID = projects[0].ID
		}
		var options api.RoleAdminOptions
		if err == nil && selectedID > 0 {
			options, err = a.api.RoleAdminOptions(ctx, token, selectedID)
		}
		var campuses []api.Campus
		var campusesLoaded bool
		if err == nil {
			// 院区目录供角色适用院区多选、列表展示与授权树分组；失败降级。
			campuses, campusesLoaded = a.fetchCampusDirectory(ctx, token)
		}
		a.post(func() {
			if loadID != a.adminLoadID || a.activeMenu.Path != "/roles" || (a.roleProjectID > 0 && selectedID != a.roleProjectID) {
				return
			}
			a.adminLoading = false
			if err != nil {
				a.adminError = err.Error()
				return
			}
			a.applyCampusDirectory(campuses, campusesLoaded)
			a.adminResources = make(map[string]api.AdminResource, len(resources))
			for _, item := range resources {
				a.adminResources[item.Key] = item
			}
			a.projects, a.roleProjectID, a.roleOptions = projects, selectedID, options
			a.roleProjectSelection = a.projectLabel(selectedID)
			a.adminTotal = len(options.ManageableRoles)
		})
	})
}

func (a *App) selectRoleProject(id int64) {
	if id <= 0 || id == a.roleProjectID {
		return
	}
	a.roleProjectID, a.roleProjectSelection, a.adminPage = id, a.projectLabel(id), 0
	a.roleFormOpen, a.deleteConfirmOpen, a.adminEditingID = false, false, 0
	a.loadRolesAdmin()
}

func flattenRoleMenus(nodes []api.RoleMenuOption, depth int, result *[]roleMenuNode) {
	for _, node := range nodes {
		*result = append(*result, roleMenuNode{Option: node, Depth: depth})
		flattenRoleMenus(node.Children, depth+1, result)
	}
}

func flattenRoleDepartments(nodes []api.RoleDepartmentOption, depth int, result *[]roleDepartmentNode) {
	for _, node := range nodes {
		*result = append(*result, roleDepartmentNode{Option: node, Depth: depth})
		flattenRoleDepartments(node.Children, depth+1, result)
	}
}

// roleCheckState 是角色表单树节点的三态：未选、半选、全选。由勾选数据
// 推导，不单独存状态；视图层映射为 ui.CheckState 显示。
type roleCheckState uint8

const (
	roleCheckOff roleCheckState = iota
	roleCheckMixed
	roleCheckOn
)

// roleMenuBitCount 是菜单权限位个数：查、增、改、删、导出、导入、审核。
const roleMenuBitCount = 7

// roleSubtreeRange 返回扁平化树中 index 节点子树的 [start, end) 区间：
// 子孙是紧随其后、深度更大的连续节点。
func roleSubtreeRange[T any](nodes []T, index int, depth func(T) int) (int, int) {
	end := index + 1
	for end < len(nodes) && depth(nodes[end]) > depth(nodes[index]) {
		end++
	}
	return index, end
}

// roleAncestorIndexes 返回 index 的祖先下标，由近到远。
func roleAncestorIndexes[T any](nodes []T, index int, depth func(T) int) []int {
	ancestors := []int{}
	want := depth(nodes[index]) - 1
	for i := index - 1; i >= 0 && want >= 0; i-- {
		if depth(nodes[i]) == want {
			ancestors = append(ancestors, i)
			want--
		}
	}
	return ancestors
}

// roleParentIndexes 返回每个节点的父下标，根节点为 -1。
func roleParentIndexes[T any](nodes []T, depth func(T) int) []int {
	parents := make([]int, len(nodes))
	stack := []int{}
	for i, node := range nodes {
		for len(stack) > 0 && depth(nodes[stack[len(stack)-1]]) >= depth(node) {
			stack = stack[:len(stack)-1]
		}
		parents[i] = -1
		if len(stack) > 0 {
			parents[i] = stack[len(stack)-1]
		}
		stack = append(stack, i)
	}
	return parents
}

func roleMenuDepth(node roleMenuNode) int { return node.Depth }

func roleDepartmentDepth(node roleDepartmentNode) int { return node.Depth }

// roleMenuBitAvailable 报告某权限位当前可否勾选：节点可授予、非目录/按钮
// 类型（M/F 无权限位）、且在委托链可用掩码内。
func roleMenuBitAvailable(node roleMenuNode, bit int) bool {
	return node.Option.Grantable && node.Option.Menu.MenuType != "M" && node.Option.Menu.MenuType != "F" &&
		bit >= 0 && bit < roleMenuBitCount && node.Option.AvailableMask&(1<<bit) != 0
}

func roleMenuSelectedAt(selected []bool, index int) bool {
	return index >= 0 && index < len(selected) && selected[index]
}

func roleMenuBitAt(checks [][]bool, index, bit int) bool {
	return index >= 0 && index < len(checks) && bit >= 0 && bit < len(checks[index]) && checks[index][bit]
}

// roleMenuNodeStates 推导每个菜单节点的三态：全选要求本节点已选、可用
// 权限位全勾、且可授予的下级全部全选；只要本节点、任一权限位或任一下级
// 有选中即至少半选。不可授予的下级不参与“全选”判定（用户改不了它），
// 但它已选时仍让上级显示半选，如实反映已有授权。
func roleMenuNodeStates(nodes []roleMenuNode, selected []bool, checks [][]bool) []roleCheckState {
	states := make([]roleCheckState, len(nodes))
	descendantAny := make([]bool, len(nodes))
	grantableChildrenFull := make([]bool, len(nodes))
	for i := range grantableChildrenFull {
		grantableChildrenFull[i] = true
	}
	parents := roleParentIndexes(nodes, roleMenuDepth)
	for i := len(nodes) - 1; i >= 0; i-- {
		available, checkedAvailable, anyBit := 0, 0, false
		for bit := range roleMenuBitCount {
			if roleMenuBitAvailable(nodes[i], bit) {
				available++
				if roleMenuBitAt(checks, i, bit) {
					checkedAvailable++
				}
			}
			if roleMenuBitAt(checks, i, bit) {
				anyBit = true
			}
		}
		any := roleMenuSelectedAt(selected, i) || anyBit || descendantAny[i]
		full := roleMenuSelectedAt(selected, i) && checkedAvailable == available && grantableChildrenFull[i]
		switch {
		case full:
			states[i] = roleCheckOn
		case any:
			states[i] = roleCheckMixed
		default:
			states[i] = roleCheckOff
		}
		if parent := parents[i]; parent >= 0 {
			descendantAny[parent] = descendantAny[parent] || any
			if nodes[i].Option.Grantable && !full {
				grantableChildrenFull[parent] = false
			}
		}
	}
	return states
}

// setRoleMenuSubtree 勾选或取消一个菜单节点及其全部下级：勾选时本行与
// 下级节点的可用权限位全勾，取消时权限位全清。不可授予的节点不触碰
// （保留已有授权原样，界面上也不可改）。勾选后祖先目录一并选中，保证
// 目录授权（mask=0）随下级生成；取消后若祖先再无选中下级与权限位，
// 祖先一并取消。
func setRoleMenuSubtree(nodes []roleMenuNode, selected []bool, checks [][]bool, index int, on bool) {
	if index < 0 || index >= len(nodes) {
		return
	}
	start, end := roleSubtreeRange(nodes, index, roleMenuDepth)
	for i := start; i < end; i++ {
		if !nodes[i].Option.Grantable {
			continue
		}
		if i < len(selected) {
			selected[i] = on
		}
		if i < len(checks) {
			for bit := range roleMenuBitCount {
				if bit >= len(checks[i]) {
					continue
				}
				if on {
					if roleMenuBitAvailable(nodes[i], bit) {
						checks[i][bit] = true
					}
				} else {
					checks[i][bit] = false
				}
			}
		}
	}
	if on {
		for _, ancestor := range roleAncestorIndexes(nodes, index, roleMenuDepth) {
			if nodes[ancestor].Option.Grantable && ancestor < len(selected) {
				selected[ancestor] = true
			}
		}
		return
	}
	deselectEmptyRoleMenuAncestors(nodes, selected, checks, index)
}

// applyRoleMenuBitChange 在手动勾/取消一个权限位（位本身已由控件翻转）
// 后同步节点选中：任一位勾选则本节点与祖先选中；位全取消且无下级选中
// 则本节点取消，祖先同理逐级回收。
func applyRoleMenuBitChange(nodes []roleMenuNode, selected []bool, checks [][]bool, index int) {
	if index < 0 || index >= len(nodes) || !nodes[index].Option.Grantable {
		return
	}
	anyBit := false
	for bit := range roleMenuBitCount {
		if roleMenuBitAt(checks, index, bit) {
			anyBit = true
		}
	}
	if anyBit {
		if index < len(selected) {
			selected[index] = true
		}
		for _, ancestor := range roleAncestorIndexes(nodes, index, roleMenuDepth) {
			if nodes[ancestor].Option.Grantable && ancestor < len(selected) {
				selected[ancestor] = true
			}
		}
		return
	}
	if !roleMenuHasSelectedDescendant(nodes, selected, index) && index < len(selected) {
		selected[index] = false
	}
	deselectEmptyRoleMenuAncestors(nodes, selected, checks, index)
}

func roleMenuHasSelectedDescendant(nodes []roleMenuNode, selected []bool, index int) bool {
	start, end := roleSubtreeRange(nodes, index, roleMenuDepth)
	for i := start + 1; i < end; i++ {
		if roleMenuSelectedAt(selected, i) {
			return true
		}
	}
	return false
}

// deselectEmptyRoleMenuAncestors 逐级取消已无权限位、无选中下级的祖先；
// 不可授予的祖先不触碰。
func deselectEmptyRoleMenuAncestors(nodes []roleMenuNode, selected []bool, checks [][]bool, index int) {
	for _, ancestor := range roleAncestorIndexes(nodes, index, roleMenuDepth) {
		if !nodes[ancestor].Option.Grantable || ancestor >= len(selected) || !selected[ancestor] {
			continue
		}
		anyBit := false
		for bit := range roleMenuBitCount {
			if roleMenuBitAt(checks, ancestor, bit) {
				anyBit = true
			}
		}
		if !anyBit && !roleMenuHasSelectedDescendant(nodes, selected, ancestor) {
			selected[ancestor] = false
		}
	}
}

// roleDepartmentNodeStates 推导部门范围节点的三态，语义同菜单树：
// Available=false 的仅路径节点不参与上级“全选”判定。
func roleDepartmentNodeStates(nodes []roleDepartmentNode, checks []bool) []roleCheckState {
	states := make([]roleCheckState, len(nodes))
	descendantAny := make([]bool, len(nodes))
	availableChildrenFull := make([]bool, len(nodes))
	for i := range availableChildrenFull {
		availableChildrenFull[i] = true
	}
	parents := roleParentIndexes(nodes, roleDepartmentDepth)
	for i := len(nodes) - 1; i >= 0; i-- {
		checked := i < len(checks) && checks[i]
		any := checked || descendantAny[i]
		full := checked && availableChildrenFull[i]
		switch {
		case full:
			states[i] = roleCheckOn
		case any:
			states[i] = roleCheckMixed
		default:
			states[i] = roleCheckOff
		}
		if parent := parents[i]; parent >= 0 {
			descendantAny[parent] = descendantAny[parent] || any
			if nodes[i].Option.Available && !full {
				availableChildrenFull[parent] = false
			}
		}
	}
	return states
}

// setRoleDepartmentSubtree 勾选或取消一个部门及其全部下级，父子联动语义
// 同菜单树；Available=false 的仅路径节点跳过不勾、也不取消（提交时本就
// 不生成其部门 ID）。勾选下级时可用的祖先一并选中，取消到祖先无可用
// 选中下级时祖先一并取消。
func setRoleDepartmentSubtree(nodes []roleDepartmentNode, checks []bool, index int, on bool) {
	if index < 0 || index >= len(nodes) {
		return
	}
	start, end := roleSubtreeRange(nodes, index, roleDepartmentDepth)
	for i := start; i < end; i++ {
		if nodes[i].Option.Available && i < len(checks) {
			checks[i] = on
		}
	}
	ancestors := roleAncestorIndexes(nodes, index, roleDepartmentDepth)
	if on {
		for _, ancestor := range ancestors {
			if nodes[ancestor].Option.Available && ancestor < len(checks) {
				checks[ancestor] = true
			}
		}
		return
	}
	for _, ancestor := range ancestors {
		if !nodes[ancestor].Option.Available || ancestor >= len(checks) || !checks[ancestor] {
			continue
		}
		ancestorStart, ancestorEnd := roleSubtreeRange(nodes, ancestor, roleDepartmentDepth)
		anyAvailable := false
		for i := ancestorStart + 1; i < ancestorEnd; i++ {
			if nodes[i].Option.Available && i < len(checks) && checks[i] {
				anyAvailable = true
			}
		}
		if !anyAvailable {
			checks[ancestor] = false
		}
	}
}

// ensureRoleCheckSizes 把勾选切片补齐到当前树节点数，防止选项刷新后
// 视图按下标访问越界；已有勾选保留。
func (a *App) ensureRoleCheckSizes(menuCount, departmentCount int) {
	for len(a.roleMenuSelected) < menuCount {
		a.roleMenuSelected = append(a.roleMenuSelected, false)
	}
	for len(a.roleMenuChecks) < menuCount {
		a.roleMenuChecks = append(a.roleMenuChecks, make([]bool, roleMenuBitCount))
	}
	for i := range a.roleMenuChecks {
		for len(a.roleMenuChecks[i]) < roleMenuBitCount {
			a.roleMenuChecks[i] = append(a.roleMenuChecks[i], false)
		}
	}
	for len(a.roleDepartmentChecks) < departmentCount {
		a.roleDepartmentChecks = append(a.roleDepartmentChecks, false)
	}
}

// roleValidTimeLayout 是角色生效/失效时间提交后端的格式。
const roleValidTimeLayout = "2006-01-02T15:04"

// parseRoleValidTime 解析后端 validFrom/validUntil 字符串，返回选择器
// 时间与是否不限制：空串或无法解析一律按不限制处理（选择器停在
// fallback，用户取消勾选“不限制/长期有效”即可改），解析容忍带秒、
// 空格分隔、纯日期与 RFC3339 等历史格式。
func parseRoleValidTime(value string, fallback time.Time) (time.Time, bool) {
	if fallback.IsZero() {
		fallback = time.Now()
	}
	fallback = fallback.Truncate(time.Minute)
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback, true
	}
	for _, layout := range []string{roleValidTimeLayout, "2006-01-02T15:04:05", "2006-01-02 15:04", "2006-01-02 15:04:05", "2006-01-02", time.RFC3339} {
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return parsed.Truncate(time.Minute), false
		}
	}
	return fallback, true
}

// formatRoleValidTime 把选择器时间格式化回后端字符串；不限制时传空串，
// 表示立即生效/长期有效。
func formatRoleValidTime(value time.Time, unlimited bool) string {
	if unlimited {
		return ""
	}
	return value.Format(roleValidTimeLayout)
}

// roleFormNow 返回角色表单日期选择器的默认停靠时间（当前时刻，截到分钟）。
func (a *App) roleFormNow() time.Time {
	if a.now != nil {
		return a.now().Truncate(time.Minute)
	}
	return time.Now().Truncate(time.Minute)
}

func roleParentLabel(role api.RolePolicyRole) string {
	return fmt.Sprintf("%s（%s / #%d）", role.Name, role.Key, role.ID)
}

func (a *App) resetRoleForm() {
	a.adminEditingID = 0
	a.roleName, a.roleKey, a.roleParent = "", "", ""
	a.roleOriginalName = ""
	a.roleMenuCollapse = collapse.NewGroup(collapse.ModeMultiple, true)
	a.roleCampusCollapse = collapse.NewGroup(collapse.ModeMultiple, true)
	a.initRoleCampusForm(nil)
	a.roleCanDelegate, a.roleDataScope = false, "本部门"
	now := a.roleFormNow()
	a.roleValidFrom, a.roleValidFromUnlimited = now, true
	a.roleValidUntil, a.roleValidUntilUnlimited = now, true
	a.roleStatus, a.roleRemark = "正常", ""
	menus := []roleMenuNode{}
	flattenRoleMenus(a.roleOptions.MenuTree, 0, &menus)
	a.roleMenuSelected = make([]bool, len(menus))
	a.roleMenuChecks = make([][]bool, len(menus))
	for index := range menus {
		a.roleMenuChecks[index] = make([]bool, roleMenuBitCount)
	}
	departments := []roleDepartmentNode{}
	flattenRoleDepartments(a.roleOptions.Departments, 0, &departments)
	a.roleDepartmentChecks = make([]bool, len(departments))
}

func (a *App) openRoleForm(roleID int64) {
	a.adminLoadID++
	a.resetRoleForm()
	a.roleFormOpen = true
	if roleID <= 0 {
		return
	}
	loadID, token, projectID, path := a.adminLoadID, a.token, a.roleProjectID, a.activeMenu.Path
	a.adminLoading, a.adminError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		policy, err := a.api.RolePolicy(ctx, token, projectID, roleID)
		a.post(func() {
			if loadID != a.adminLoadID || path != a.activeMenu.Path || projectID != a.roleProjectID || !a.roleFormOpen {
				return
			}
			a.adminLoading = false
			if err != nil {
				a.adminError = err.Error()
				return
			}
			a.adminEditingID = policy.Role.ID
			a.roleName, a.roleKey = policy.Role.Name, policy.Role.Key
			a.roleOriginalName = policy.Role.Name
			a.roleCanDelegate, a.roleDataScope = policy.Role.CanDelegate, roleDataScopeLabel(policy.Role.DataScope)
			a.roleValidFrom, a.roleValidFromUnlimited = parseRoleValidTime(policy.Role.ValidFrom, a.roleFormNow())
			a.roleValidUntil, a.roleValidUntilUnlimited = parseRoleValidTime(policy.Role.ValidUntil, a.roleFormNow())
			a.roleStatus, a.roleRemark = dictionaryStatusLabel(policy.Role.Status), policy.Role.Remark
			roleCampusIDs := policy.Role.CampusIDs
			if len(roleCampusIDs) == 0 {
				roleCampusIDs = policy.CampusIDs
			}
			a.initRoleCampusForm(roleCampusIDs)
			for _, parent := range a.roleOptions.ParentRoles {
				if parent.ID == policy.Role.ParentRoleID {
					a.roleParent = roleParentLabel(parent)
				}
			}
			grants := map[int64]uint64{}
			for _, grant := range policy.MenuGrants {
				grants[grant.MenuID] = grant.PermissionMask
			}
			menus := []roleMenuNode{}
			flattenRoleMenus(a.roleOptions.MenuTree, 0, &menus)
			for index, node := range menus {
				mask, selected := grants[node.Option.Menu.ID]
				a.roleMenuSelected[index] = selected
				for bit := range roleMenuBitCount {
					a.roleMenuChecks[index][bit] = mask&(1<<bit) != 0
				}
			}
			selectedDepartments := map[int64]bool{}
			for _, id := range policy.DepartmentIDs {
				selectedDepartments[id] = true
			}
			departments := []roleDepartmentNode{}
			flattenRoleDepartments(a.roleOptions.Departments, 0, &departments)
			for index, node := range departments {
				a.roleDepartmentChecks[index] = selectedDepartments[node.Option.Department.ID]
			}
		})
	})
}

func roleDataScopeLabel(scope string) string {
	switch scope {
	case "SELF":
		return "仅本人"
	case "ALL":
		return "全部数据"
	case "DEPARTMENT_TREE":
		return "部门及下级"
	case "CUSTOM":
		return "自定义部门"
	default:
		return "本部门"
	}
}

func roleDataScopeValue(label string) string {
	switch label {
	case "仅本人":
		return "SELF"
	case "全部数据":
		return "ALL"
	case "部门及下级":
		return "DEPARTMENT_TREE"
	case "自定义部门":
		return "CUSTOM"
	default:
		return "DEPARTMENT"
	}
}

func (a *App) submitRole() {
	if a.adminLoading {
		return
	}
	name := strings.TrimSpace(a.roleName)
	if a.adminEditingID > 0 && a.roleOriginalName != "" {
		// 编辑角色不允许改名：提交始终使用加载策略时的原名称。
		name = a.roleOriginalName
	}
	if a.roleProjectID <= 0 || name == "" {
		a.adminError = "项目和角色名称不能为空"
		return
	}
	parentID := int64(0)
	for _, parent := range a.roleOptions.ParentRoles {
		if roleParentLabel(parent) == a.roleParent {
			parentID = parent.ID
		}
	}
	menus := []roleMenuNode{}
	flattenRoleMenus(a.roleOptions.MenuTree, 0, &menus)
	menuGrants := make([]string, 0)
	for index, node := range menus {
		mask := uint64(0)
		for bit := range roleMenuBitCount {
			if index < len(a.roleMenuChecks) && bit < len(a.roleMenuChecks[index]) && a.roleMenuChecks[index][bit] {
				mask |= 1 << bit
			}
		}
		if index < len(a.roleMenuSelected) && a.roleMenuSelected[index] {
			menuGrants = append(menuGrants, fmt.Sprintf("%d|%d", node.Option.Menu.ID, mask))
		}
	}
	departments := []roleDepartmentNode{}
	flattenRoleDepartments(a.roleOptions.Departments, 0, &departments)
	departmentIDs := make([]string, 0)
	for index, node := range departments {
		if index < len(a.roleDepartmentChecks) && a.roleDepartmentChecks[index] && node.Option.Available {
			departmentIDs = append(departmentIDs, strconv.FormatInt(node.Option.Department.ID, 10))
		}
	}
	if !a.roleValidFromUnlimited && !a.roleValidUntilUnlimited && a.roleValidUntil.Before(a.roleValidFrom) {
		a.adminError = "失效时间不能早于生效时间"
		return
	}
	dataScope := roleDataScopeValue(a.roleDataScope)
	status := "0"
	if a.roleStatus == "停用" {
		status = "1"
	}
	values := map[string]string{"projectId": strconv.FormatInt(a.roleProjectID, 10), "roleName": name, "roleKey": strings.TrimSpace(a.roleKey), "parentRoleId": strconv.FormatInt(parentID, 10), "canDelegate": strconv.FormatBool(a.roleCanDelegate), "dataScope": dataScope, "validFrom": formatRoleValidTime(a.roleValidFrom, a.roleValidFromUnlimited), "validUntil": formatRoleValidTime(a.roleValidUntil, a.roleValidUntilUnlimited), "status": status, "remark": strings.TrimSpace(a.roleRemark), "menuGrants": strings.Join(menuGrants, ","), "departmentIds": strings.Join(departmentIDs, ",")}
	// 适用院区：目录已加载显式带 campusIds（空集 = 全部院区通用），
	// 目录未加载不带键、不触碰已有集合（见 applyCampusIDsValue）。
	a.applyCampusIDsValue(values, a.roleCampusChecks, a.roleUnknownCampusIDs)
	id, token, projectID := a.adminEditingID, a.token, a.roleProjectID
	a.adminLoadID++
	mutationID, path := a.adminLoadID, a.activeMenu.Path
	a.adminLoading, a.adminError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var err error
		if id > 0 {
			err = a.api.UpdateAdminRow(ctx, token, "roles", id, values)
		} else {
			err = a.api.CreateAdminRow(ctx, token, "roles", values)
		}
		a.post(func() {
			if mutationID != a.adminLoadID || path != a.activeMenu.Path || projectID != a.roleProjectID {
				return
			}
			a.adminLoading = false
			if err != nil {
				a.adminError = err.Error()
				return
			}
			a.roleFormOpen = false
			a.messageSuccess("角色保存成功")
			a.loadRolesAdmin()
		})
	})
}

func (a *App) openUserForm(row map[string]any) {
	a.userFormOpen, a.adminEditingID = true, 0
	a.userEmployeeNo, a.userRealName, a.userDepartment = "", "", ""
	a.userOriginalEmployeeNo = ""
	a.userPhone, a.userEmail, a.userStatus, a.userPassword = "", "", "正常", ""
	a.userRoleChecks = make([]bool, len(a.userOptions.Roles))
	a.initUserCampusForm(row)
	if row == nil {
		return
	}
	a.adminEditingID = adminInt64(row["user_id"])
	a.userEmployeeNo, a.userRealName = adminString(row["employee_no"]), adminString(row["real_name"])
	a.userOriginalEmployeeNo = a.userEmployeeNo
	a.userPhone, a.userEmail = adminString(row["phonenumber"]), adminString(row["email"])
	a.userStatus = dictionaryStatusLabel(row["status"])
	deptID := adminInt64(row["dept_id"])
	for _, department := range a.userOptions.Departments {
		if department.ID == deptID {
			a.userDepartment = userDepartmentLabel(department)
		}
	}
	selected := map[int64]bool{}
	for _, value := range strings.Split(adminString(row["role_ids"]), ",") {
		if id, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64); err == nil {
			selected[id] = true
		}
	}
	for index, role := range a.userOptions.Roles {
		a.userRoleChecks[index] = selected[role.ID]
	}
}

func (a *App) submitUser() {
	if a.adminLoading {
		return
	}
	employeeNo, realName := strings.TrimSpace(a.userEmployeeNo), strings.TrimSpace(a.userRealName)
	if a.adminEditingID > 0 && a.userOriginalEmployeeNo != "" {
		// 编辑用户不允许改工号：提交始终使用打开表单时的原工号。
		employeeNo = strings.TrimSpace(a.userOriginalEmployeeNo)
	}
	if a.userProjectID <= 0 || employeeNo == "" || realName == "" || a.userDepartment == "" {
		a.adminError = "项目、工号、姓名和部门不能为空"
		return
	}
	if a.adminEditingID == 0 && a.userPassword == "" {
		a.adminError = "新增用户必须设置初始密码"
		return
	}
	deptID := int64(0)
	for _, department := range a.userOptions.Departments {
		if userDepartmentLabel(department) == a.userDepartment {
			deptID = department.ID
		}
	}
	roleIDs := make([]string, 0)
	for index, role := range a.userOptions.Roles {
		if index < len(a.userRoleChecks) && a.userRoleChecks[index] {
			roleIDs = append(roleIDs, strconv.FormatInt(role.ID, 10))
		}
	}
	status := "0"
	if a.userStatus == "停用" {
		status = "1"
	}
	values := map[string]string{"projectId": strconv.FormatInt(a.userProjectID, 10), "employeeNo": employeeNo, "realName": realName, "deptId": strconv.FormatInt(deptID, 10), "roleIds": strings.Join(roleIDs, ","), "phonenumber": strings.TrimSpace(a.userPhone), "email": strings.TrimSpace(a.userEmail), "status": status, "password": a.userPassword}
	if a.campusesLoaded {
		// 院区目录已加载才带院区归属（逗号串与 roleIds 同口径）；
		// 旧后端目录 404 时不带字段，绝不把已有归属清掉。
		campusIDs, defaultCampusID, err := a.userCampusSelection()
		if err != nil {
			a.adminError = err.Error()
			return
		}
		parts := make([]string, 0, len(campusIDs))
		for _, id := range campusIDs {
			parts = append(parts, strconv.FormatInt(id, 10))
		}
		values["campusIds"] = strings.Join(parts, ",")
		values["defaultCampusId"] = strconv.FormatInt(defaultCampusID, 10)
	}
	id, token, projectID := a.adminEditingID, a.token, a.userProjectID
	a.adminLoadID++
	mutationID, path := a.adminLoadID, a.activeMenu.Path
	a.adminLoading, a.adminError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var err error
		if id > 0 {
			err = a.api.UpdateAdminRow(ctx, token, "users", id, values)
		} else {
			err = a.api.CreateAdminRow(ctx, token, "users", values)
		}
		a.post(func() {
			if mutationID != a.adminLoadID || path != a.activeMenu.Path || projectID != a.userProjectID {
				return
			}
			a.adminLoading = false
			if err != nil {
				a.adminError = err.Error()
				return
			}
			a.userPassword, a.userFormOpen = "", false
			a.messageSuccess("用户保存成功")
			a.loadUsersAdmin()
		})
	})
}

func departmentOptionLabel(department api.DepartmentOption, depth int) string {
	return strings.Repeat("　", depth) + department.Name + fmt.Sprintf("（#%d）", department.ID)
}

func (a *App) departmentDepth(id int64) int {
	byID := make(map[int64]api.DepartmentOption, len(a.departmentOptions.Departments))
	for _, department := range a.departmentOptions.Departments {
		byID[department.ID] = department
	}
	depth, seen := 0, map[int64]bool{}
	for current := byID[id]; current.ParentID > 0 && !seen[current.ParentID] && depth < 2; {
		seen[current.ParentID] = true
		parent, ok := byID[current.ParentID]
		if !ok {
			break
		}
		depth++
		current = parent
	}
	return depth
}

func (a *App) openDepartmentForm(row map[string]any) {
	a.departmentFormOpen, a.adminEditingID = true, 0
	a.departmentName, a.departmentParent, a.departmentOrder, a.departmentStatus = "", "无（一级部门）", "0", "正常"
	a.initDepartmentCampusForm(row)
	if row == nil {
		return
	}
	a.adminEditingID = adminInt64(row["dept_id"])
	a.departmentName, a.departmentOrder = adminString(row["dept_name"]), adminString(row["order_num"])
	a.departmentStatus = dictionaryStatusLabel(row["status"])
	parentID := adminInt64(row["parent_id"])
	for _, department := range a.departmentOptions.Departments {
		if department.ID == parentID {
			a.departmentParent = departmentOptionLabel(department, a.departmentDepth(department.ID))
		}
	}
}

func (a *App) submitDepartment() {
	if a.adminLoading {
		return
	}
	name := strings.TrimSpace(a.departmentName)
	order, err := strconv.Atoi(strings.TrimSpace(a.departmentOrder))
	if a.departmentProjectID <= 0 || name == "" || err != nil || order < 0 {
		a.adminError = "项目、部门名称和非负排序值不能为空"
		return
	}
	parentID := int64(0)
	for _, department := range a.departmentOptions.Departments {
		if departmentOptionLabel(department, a.departmentDepth(department.ID)) == a.departmentParent {
			parentID = department.ID
		}
	}
	status := "0"
	if a.departmentStatus == "停用" {
		status = "1"
	}
	values := map[string]string{"projectId": strconv.FormatInt(a.departmentProjectID, 10), "deptName": name, "parentId": strconv.FormatInt(parentID, 10), "orderNum": strconv.Itoa(order), "status": status}
	// 适用院区口径同角色：显式空集清空为全部通用，未加载目录不触碰。
	a.applyCampusIDsValue(values, a.departmentCampusChecks, a.departmentUnknownCampusIDs)
	id, token, projectID := a.adminEditingID, a.token, a.departmentProjectID
	a.adminLoadID++
	mutationID, path := a.adminLoadID, a.activeMenu.Path
	a.adminLoading, a.adminError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var mutationErr error
		if id > 0 {
			mutationErr = a.api.UpdateAdminRow(ctx, token, "departments", id, values)
		} else {
			mutationErr = a.api.CreateAdminRow(ctx, token, "departments", values)
		}
		a.post(func() {
			if mutationID != a.adminLoadID || path != a.activeMenu.Path || projectID != a.departmentProjectID {
				return
			}
			a.adminLoading = false
			if mutationErr != nil {
				a.adminError = mutationErr.Error()
				return
			}
			a.departmentFormOpen = false
			a.messageSuccess("部门保存成功")
			a.loadDepartmentsAdmin()
		})
	})
}
