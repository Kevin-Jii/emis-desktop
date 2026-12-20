package app

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"emis-desktop/internal/api"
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
		a.post(func() {
			if loadID != a.adminLoadID || a.activeMenu.Path != "/departments" || (a.departmentProjectID > 0 && selectedID != a.departmentProjectID) {
				return
			}
			a.adminLoading = false
			if err != nil {
				a.adminError = err.Error()
				return
			}
			a.adminResources = make(map[string]api.AdminResource, len(resources))
			for _, item := range resources {
				a.adminResources[item.Key] = item
			}
			a.projects, a.departmentProjectID, a.departmentOptions = projects, selectedID, options
			a.departmentProjectSelection = a.projectLabel(selectedID)
			a.adminRows, a.adminTotal = rows.Rows, rows.Total
		})
	})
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
		a.post(func() {
			if loadID != a.adminLoadID || a.activeMenu.Path != "/roles" || (a.roleProjectID > 0 && selectedID != a.roleProjectID) {
				return
			}
			a.adminLoading = false
			if err != nil {
				a.adminError = err.Error()
				return
			}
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

func roleParentLabel(role api.RolePolicyRole) string {
	return fmt.Sprintf("%s（%s / #%d）", role.Name, role.Key, role.ID)
}

func (a *App) resetRoleForm() {
	a.adminEditingID = 0
	a.roleName, a.roleKey, a.roleParent = "", "", ""
	a.roleCanDelegate, a.roleDataScope = false, "本部门"
	a.roleValidFrom, a.roleValidUntil, a.roleStatus, a.roleRemark = "", "", "正常", ""
	menus := []roleMenuNode{}
	flattenRoleMenus(a.roleOptions.MenuTree, 0, &menus)
	a.roleMenuSelected = make([]bool, len(menus))
	a.roleMenuChecks = make([][]bool, len(menus))
	for index := range menus {
		a.roleMenuChecks[index] = make([]bool, 7)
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
			a.roleCanDelegate, a.roleDataScope = policy.Role.CanDelegate, roleDataScopeLabel(policy.Role.DataScope)
			a.roleValidFrom, a.roleValidUntil = policy.Role.ValidFrom, policy.Role.ValidUntil
			a.roleStatus, a.roleRemark = dictionaryStatusLabel(policy.Role.Status), policy.Role.Remark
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
				for bit := range 7 {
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
		for bit := range 7 {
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
	dataScope := roleDataScopeValue(a.roleDataScope)
	status := "0"
	if a.roleStatus == "停用" {
		status = "1"
	}
	values := map[string]string{"projectId": strconv.FormatInt(a.roleProjectID, 10), "roleName": name, "roleKey": strings.TrimSpace(a.roleKey), "parentRoleId": strconv.FormatInt(parentID, 10), "canDelegate": strconv.FormatBool(a.roleCanDelegate), "dataScope": dataScope, "validFrom": strings.TrimSpace(a.roleValidFrom), "validUntil": strings.TrimSpace(a.roleValidUntil), "status": status, "remark": strings.TrimSpace(a.roleRemark), "menuGrants": strings.Join(menuGrants, ","), "departmentIds": strings.Join(departmentIDs, ",")}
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
			a.loadRolesAdmin()
		})
	})
}

func (a *App) openUserForm(row map[string]any) {
	a.userFormOpen, a.adminEditingID = true, 0
	a.userEmployeeNo, a.userRealName, a.userDepartment = "", "", ""
	a.userPhone, a.userEmail, a.userStatus, a.userPassword = "", "", "正常", ""
	a.userRoleChecks = make([]bool, len(a.userOptions.Roles))
	if row == nil {
		return
	}
	a.adminEditingID = adminInt64(row["user_id"])
	a.userEmployeeNo, a.userRealName = adminString(row["employee_no"]), adminString(row["real_name"])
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
			a.loadDepartmentsAdmin()
		})
	})
}
