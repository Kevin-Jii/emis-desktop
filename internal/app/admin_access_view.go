package app

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"emis-desktop/internal/api"
	"emis-desktop/internal/loading"
	"github.com/egoist/mygo/ui"
)

func (a *App) usersAdminView(c *ui.Context) {
	permission := a.adminResources["users"]
	if a.userProjectID > 0 {
		permission.Permissions = a.userOptions.Permissions
	}
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		labels := make([]string, 0, len(a.projects))
		for _, project := range a.projects {
			labels = append(labels, project.Name+"（"+project.Code+"）")
		}
		ui.Select(c.Key("user-project"), &a.userProjectSelection, labels).Label("所属项目").Width(250)
		for _, project := range a.projects {
			if a.userProjectSelection == project.Name+"（"+project.Code+"）" && project.ID != a.userProjectID {
				a.selectUserProject(project.ID)
			}
		}
		ui.TextInput(c.Key("user-search"), &a.adminSearch).Placeholder("搜索工号、姓名、部门或联系方式").Width(300)
		if ui.Button(c, "刷新").Disabled(a.adminLoading).Clicked() {
			a.loadUsersAdmin()
		}
		ui.Text(c, fmt.Sprintf("共 %d 名用户", a.adminTotal)).FontSize(11).TextColor(portalMuted)
		ui.Spacer(c)
		if permission.Permissions.Create && a.userProjectID > 0 && ui.PrimaryButton(c, "新增用户").Clicked() {
			a.openUserForm(nil)
		}
	})
	a.userDialog(c)
	a.deleteConfirmDialog(c)
	if a.adminLoading {
		loading.Inline(c, "正在加载用户与授权选项…")
		return
	}
	if a.adminError != "" {
		ui.Text(c, a.adminError).TextColor(loginDanger)
		return
	}
	rows := filterAdminRows(a.adminRows, a.adminSearch)
	if len(a.projects) == 0 {
		ui.Column(c).Grow(1).Center().Children(func() { ui.Text(c, "暂无可管理项目").FontSize(18).Bold() })
		return
	}
	if len(rows) == 0 {
		ui.Column(c).Grow(1).Center().Children(func() { ui.Text(c, "当前项目暂无用户").FontSize(18).Bold() })
		return
	}
	pageRows, pages := paginateAdminRows(rows, a.adminPage, a.adminPageSize)
	adminTable(c, "users-table", func() {
		a.adminRow(c, []string{"工号", "姓名", "部门", "联系方式", "状态", "操作"}, true)
		for _, row := range pageRows {
			value := row
			styledTableRow(ui.Row(c).FillWidth().Padding(10, 12).Gap(12), false).Children(func() {
				ui.Text(c, adminString(value["employee_no"])).Width(180).SingleLine()
				ui.Text(c, adminString(value["real_name"])).Width(180).SingleLine()
				ui.Text(c, adminString(value["dept_name"])).Width(180).SingleLine()
				contact := strings.TrimSpace(adminString(value["phonenumber"]) + " " + adminString(value["email"]))
				ui.Text(c, contact).Width(180).SingleLine()
				ui.Text(c, dictionaryStatusLabel(value["status"])).Width(180)
				id := adminInt64(value["user_id"])
				ui.Row(c).Width(180).Gap(6).Children(func() {
					if permission.Permissions.Update && ui.Button(c.Key(fmt.Sprintf("user-edit-%d", id)), "编辑").Clicked() {
						a.openUserForm(value)
					}
					if permission.Permissions.Delete && ui.Button(c.Key(fmt.Sprintf("user-delete-%d", id)), "删除").Clicked() {
						a.requestDelete("users", id, adminString(value["real_name"])+"（"+adminString(value["employee_no"])+"）")
					}
				})
			})
		}
	})
	a.adminPagination(c, pages)
}

func (a *App) userDialog(c *ui.Context) {
	ui.Modal(c, &a.userFormOpen, func() {
		ui.Column(c).Width(560).Gap(12).Children(func() {
			title := "新增用户"
			if a.adminEditingID > 0 {
				title = "编辑用户"
			}
			ui.Text(c, title).FontSize(20).Bold()
			ui.Text(c, "所属项目："+a.projectLabel(a.userProjectID)).FontSize(11).TextColor(portalCyan)
			ui.TextInput(c.Key("user-employee-no"), &a.userEmployeeNo).Label("工号").FillWidth()
			ui.TextInput(c.Key("user-real-name"), &a.userRealName).Label("姓名").FillWidth()
			departments := make([]string, 0, len(a.userOptions.Departments))
			for _, department := range a.userOptions.Departments {
				if department.Status == "0" || userDepartmentLabel(department) == a.userDepartment {
					departments = append(departments, userDepartmentLabel(department))
				}
			}
			ui.Select(c.Key("user-department"), &a.userDepartment, departments).Label("部门").FillWidth()
			ui.Text(c, "项目角色").FontSize(12).TextColor(portalMuted)
			if len(a.userOptions.Roles) == 0 {
				ui.Text(c, "当前项目暂无可分配角色").TextColor(portalMuted)
			} else {
				ui.Column(c).Gap(7).Padding(10, 12).Border(1, portalLine).Radius(5).Children(func() {
					for index, role := range a.userOptions.Roles {
						ui.Checkbox(c.Key(fmt.Sprintf("user-role-%d", role.ID)), &a.userRoleChecks[index], role.Name+"（"+role.Key+"）")
					}
				})
			}
			ui.TextInput(c.Key("user-phone"), &a.userPhone).Label("手机号码").FillWidth()
			ui.TextInput(c.Key("user-email"), &a.userEmail).Label("电子邮箱").FillWidth()
			ui.Select(c.Key("user-status"), &a.userStatus, []string{"正常", "停用"}).Label("状态")
			password := ui.TextInput(c.Key("user-password"), &a.userPassword).Label("密码").Password().FillWidth()
			if a.adminEditingID > 0 {
				password.Placeholder("留空则保留原密码")
			} else {
				password.Placeholder("新增用户必须设置初始密码")
			}
			if a.adminError != "" {
				ui.Text(c, a.adminError).TextColor(loginDanger)
			}
			ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.userPassword, a.userFormOpen = "", false
				}
				if ui.PrimaryButton(c, "保存用户").Disabled(a.adminLoading).Clicked() {
					a.submitUser()
				}
			})
		})
	})
}

type roleMenuNode struct {
	Option api.RoleMenuOption
	Depth  int
}

type roleDepartmentNode struct {
	Option api.RoleDepartmentOption
	Depth  int
}

func (a *App) rolesAdminView(c *ui.Context) {
	permission := a.adminResources["roles"]
	if a.roleProjectID > 0 {
		permission.Permissions = a.roleOptions.Permissions
	}
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		labels := make([]string, 0, len(a.projects))
		for _, project := range a.projects {
			labels = append(labels, project.Name+"（"+project.Code+"）")
		}
		ui.Select(c.Key("role-project"), &a.roleProjectSelection, labels).Label("所属项目").Width(250)
		for _, project := range a.projects {
			if a.roleProjectSelection == project.Name+"（"+project.Code+"）" && project.ID != a.roleProjectID {
				a.selectRoleProject(project.ID)
			}
		}
		ui.TextInput(c.Key("role-search"), &a.adminSearch).Placeholder("搜索角色名称、标识或数据范围").Width(300)
		if ui.Button(c, "刷新").Disabled(a.adminLoading).Clicked() {
			a.loadRolesAdmin()
		}
		ui.Text(c, fmt.Sprintf("共 %d 个可管理角色", a.adminTotal)).FontSize(11).TextColor(portalMuted)
		ui.Spacer(c)
		if permission.Permissions.Create && a.roleProjectID > 0 && ui.PrimaryButton(c, "新增角色").Clicked() {
			a.openRoleForm(0)
		}
	})
	a.roleDialog(c)
	a.deleteConfirmDialog(c)
	if a.adminLoading && !a.roleFormOpen {
		loading.Inline(c, "正在加载角色授权…")
		return
	}
	if a.adminError != "" && !a.roleFormOpen {
		ui.Text(c, a.adminError).TextColor(loginDanger)
		return
	}
	roles := make([]api.RolePolicyRole, 0)
	needle := strings.ToLower(strings.TrimSpace(a.adminSearch))
	for _, role := range a.roleOptions.ManageableRoles {
		if needle == "" || strings.Contains(strings.ToLower(role.Name+" "+role.Key+" "+role.DataScope), needle) {
			roles = append(roles, role)
		}
	}
	if len(roles) == 0 {
		ui.Column(c).Grow(1).Center().Children(func() { ui.Text(c, "当前委托链下暂无可管理角色").FontSize(18).Bold() })
		return
	}
	pageRoles, pages := paginateAdminRows(roles, a.adminPage, a.adminPageSize)
	adminTable(c, "roles-table", func() {
		a.adminRow(c, []string{"角色名称", "角色标识", "数据范围", "委托/有效期", "状态", "操作"}, true)
		for _, role := range pageRoles {
			value := role
			styledTableRow(ui.Row(c).FillWidth().Padding(10, 12).Gap(12), false).Children(func() {
				ui.Text(c, value.Name).Width(180).SingleLine()
				ui.Text(c, value.Key).Width(180).SingleLine()
				ui.Text(c, roleDataScopeLabel(value.DataScope)).Width(180)
				validity := "长期有效"
				if value.ValidFrom != "" || value.ValidUntil != "" {
					validity = value.ValidFrom + " 至 " + value.ValidUntil
				}
				if value.CanDelegate {
					validity = "可委托 · " + validity
				}
				ui.Text(c, validity).Width(180).SingleLine()
				ui.Text(c, dictionaryStatusLabel(value.Status)).Width(180)
				ui.Row(c).Width(180).Gap(6).Children(func() {
					if permission.Permissions.Update && ui.Button(c.Key(fmt.Sprintf("role-edit-%d", value.ID)), "编辑").Clicked() {
						a.openRoleForm(value.ID)
					}
					if permission.Permissions.Delete && ui.Button(c.Key(fmt.Sprintf("role-delete-%d", value.ID)), "删除").Clicked() {
						a.requestDelete("roles", value.ID, value.Name)
					}
				})
			})
		}
	})
	a.adminPagination(c, pages)
}

func (a *App) roleDialog(c *ui.Context) {
	ui.Modal(c, &a.roleFormOpen, func() {
		ui.Column(c).Width(760).Gap(10).Children(func() {
			title := "新增角色"
			if a.adminEditingID > 0 {
				title = "编辑角色"
			}
			ui.Text(c, title).FontSize(20).Bold()
			ui.Text(c, "所属项目："+a.projectLabel(a.roleProjectID)).FontSize(11).TextColor(portalCyan)
			ui.Row(c).Gap(10).Children(func() {
				ui.TextInput(c.Key("role-name"), &a.roleName).Label("角色名称").Grow(1)
				ui.TextInput(c.Key("role-key"), &a.roleKey).Label("角色标识（新增可留空自动生成）").Disabled(a.adminEditingID > 0).Grow(1)
			})
			parentLabels := make([]string, 0, len(a.roleOptions.ParentRoles))
			for _, role := range a.roleOptions.ParentRoles {
				if role.ID != a.adminEditingID {
					parentLabels = append(parentLabels, roleParentLabel(role))
				}
			}
			ui.Select(c.Key("role-parent"), &a.roleParent, parentLabels).Label("委托来源角色").FillWidth()
			dataScopeLabels := make([]string, 0, len(a.roleOptions.AllowedDataScopes))
			for _, scope := range a.roleOptions.AllowedDataScopes {
				dataScopeLabels = append(dataScopeLabels, roleDataScopeLabel(scope))
			}
			ui.Row(c).Gap(10).Children(func() {
				ui.Select(c.Key("role-data-scope"), &a.roleDataScope, dataScopeLabels).Label("数据范围").Grow(1)
				ui.Select(c.Key("role-status"), &a.roleStatus, []string{"正常", "停用"}).Label("状态").Grow(1)
			})
			ui.Checkbox(c.Key("role-can-delegate"), &a.roleCanDelegate, "允许继续委托下级角色")
			ui.Row(c).Gap(10).Children(func() {
				ui.TextInput(c.Key("role-valid-from"), &a.roleValidFrom).Label("生效时间（YYYY-MM-DDTHH:MM）").Grow(1)
				ui.TextInput(c.Key("role-valid-until"), &a.roleValidUntil).Label("失效时间（YYYY-MM-DDTHH:MM）").Grow(1)
			})
			ui.TextInput(c.Key("role-remark"), &a.roleRemark).Label("备注").FillWidth()
			menus := []roleMenuNode{}
			flattenRoleMenus(a.roleOptions.MenuTree, 0, &menus)
			ui.Text(c, "菜单权限（查 / 增 / 改 / 删 / 导出 / 导入 / 审核）").FontSize(12).TextColor(portalMuted)
			if len(menus) == 0 {
				ui.Text(c, "当前委托链暂无可分配菜单权限").TextColor(portalMuted)
			} else {
				ui.Column(c).Gap(5).Padding(8, 10).Border(1, portalLine).Radius(5).Children(func() {
					for index, node := range menus {
						rowIndex, item := index, node
						ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
							ui.Checkbox(c.Key(fmt.Sprintf("role-menu-node-%d", item.Option.Menu.ID)), &a.roleMenuSelected[rowIndex], strings.Repeat("　", item.Depth)+item.Option.Menu.Name).Disabled(!item.Option.Grantable).Width(210)
							for bit, label := range []string{"查", "增", "改", "删", "出", "入", "审"} {
								available := item.Option.Grantable && item.Option.Menu.MenuType != "M" && item.Option.Menu.MenuType != "F" && item.Option.AvailableMask&(1<<bit) != 0
								ui.Checkbox(c.Key(fmt.Sprintf("role-menu-%d-%d", item.Option.Menu.ID, bit)), &a.roleMenuChecks[rowIndex][bit], label).Disabled(!available)
								if a.roleMenuChecks[rowIndex][bit] {
									a.roleMenuSelected[rowIndex] = true
								}
							}
						})
					}
				})
			}
			if a.roleDataScope == "自定义部门" {
				departments := []roleDepartmentNode{}
				flattenRoleDepartments(a.roleOptions.Departments, 0, &departments)
				ui.Text(c, "部门范围").FontSize(12).TextColor(portalMuted)
				ui.Column(c).Gap(5).Padding(8, 10).Border(1, portalLine).Radius(5).Children(func() {
					for index, node := range departments {
						label := strings.Repeat("　", node.Depth) + node.Option.Department.Name
						if !node.Option.Available {
							label += "（仅路径可见）"
						}
						ui.Checkbox(c.Key(fmt.Sprintf("role-department-%d", node.Option.Department.ID)), &a.roleDepartmentChecks[index], label).Disabled(!node.Option.Available)
					}
				})
			}
			if a.adminLoading {
				loading.Status(c, "正在加载角色策略…")
			}
			if a.adminError != "" {
				ui.Text(c, a.adminError).TextColor(loginDanger)
			}
			ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.roleFormOpen = false
				}
				if ui.PrimaryButton(c, "保存角色").Disabled(a.adminLoading).Clicked() {
					a.submitRole()
				}
			})
		})
	})
}

type departmentTreeNode struct {
	Department api.DepartmentOption
	Depth      int
	Manageable bool
}

func buildDepartmentTree(options []api.DepartmentOption, writableRows []map[string]any, query string) []departmentTreeNode {
	writable := make(map[int64]bool, len(writableRows))
	for _, row := range writableRows {
		writable[adminInt64(row["dept_id"])] = true
	}
	byParent := make(map[int64][]api.DepartmentOption)
	byID := make(map[int64]api.DepartmentOption, len(options))
	for _, department := range options {
		byID[department.ID] = department
		byParent[department.ParentID] = append(byParent[department.ParentID], department)
	}
	for parentID := range byParent {
		sort.SliceStable(byParent[parentID], func(i, j int) bool {
			if byParent[parentID][i].Order == byParent[parentID][j].Order {
				return byParent[parentID][i].ID < byParent[parentID][j].ID
			}
			return byParent[parentID][i].Order < byParent[parentID][j].Order
		})
	}
	needle := strings.ToLower(strings.TrimSpace(query))
	include := make(map[int64]bool, len(options))
	if needle == "" {
		for id := range byID {
			include[id] = true
		}
	} else {
		for _, department := range options {
			if !strings.Contains(strings.ToLower(department.Name), needle) {
				continue
			}
			for current := department; current.ID > 0 && !include[current.ID]; current = byID[current.ParentID] {
				include[current.ID] = true
			}
		}
	}
	result := make([]departmentTreeNode, 0, len(include))
	visited := make(map[int64]bool)
	var walk func(int64, int)
	walk = func(parentID int64, depth int) {
		for _, department := range byParent[parentID] {
			if visited[department.ID] {
				continue
			}
			visited[department.ID] = true
			if include[department.ID] {
				result = append(result, departmentTreeNode{Department: department, Depth: depth, Manageable: writable[department.ID]})
			}
			walk(department.ID, depth+1)
		}
	}
	walk(0, 0)
	return result
}

func (a *App) departmentsAdminView(c *ui.Context) {
	permission := a.adminResources["departments"]
	if a.departmentProjectID > 0 {
		permission.Permissions = a.departmentOptions.Permissions
	}
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		labels := make([]string, 0, len(a.projects))
		for _, project := range a.projects {
			labels = append(labels, project.Name+"（"+project.Code+"）")
		}
		ui.Select(c.Key("department-project"), &a.departmentProjectSelection, labels).Label("所属项目").Width(250)
		for _, project := range a.projects {
			if a.departmentProjectSelection == project.Name+"（"+project.Code+"）" && project.ID != a.departmentProjectID {
				a.selectDepartmentProject(project.ID)
			}
		}
		ui.TextInput(c.Key("department-search"), &a.adminSearch).Placeholder("搜索部门名称（保留上级路径）").Width(300)
		if ui.Button(c, "刷新").Disabled(a.adminLoading).Clicked() {
			a.loadDepartmentsAdmin()
		}
		ui.Text(c, fmt.Sprintf("共 %d 个可管理部门", a.adminTotal)).FontSize(11).TextColor(portalMuted)
		ui.Spacer(c)
		if permission.Permissions.Create && a.departmentProjectID > 0 && ui.PrimaryButton(c, "新增部门").Clicked() {
			a.openDepartmentForm(nil)
		}
	})
	a.departmentDialog(c)
	a.deleteConfirmDialog(c)
	if a.adminLoading {
		loading.Inline(c, "正在加载部门树…")
		return
	}
	if a.adminError != "" {
		ui.Text(c, a.adminError).TextColor(loginDanger)
		return
	}
	nodes := buildDepartmentTree(a.departmentOptions.Departments, a.adminRows, a.adminSearch)
	if len(nodes) == 0 {
		ui.Column(c).Grow(1).Center().Children(func() { ui.Text(c, "当前项目暂无部门").FontSize(18).Bold() })
		return
	}
	adminTable(c, "departments-table", func() {
		a.adminRow(c, []string{"部门层级", "排序", "状态", "操作"}, true)
		for _, node := range nodes {
			value := node
			styledTableRow(ui.Row(c).FillWidth().Padding(10, 12).Gap(12), false).Children(func() {
				prefix := strings.Repeat("　", value.Depth)
				if value.Depth > 0 {
					prefix += "└ "
				}
				ui.Text(c, prefix+value.Department.Name).Width(180).SingleLine()
				ui.Text(c, strconv.Itoa(value.Department.Order)).Width(180)
				ui.Text(c, dictionaryStatusLabel(value.Department.Status)).Width(180)
				ui.Row(c).Width(180).Gap(6).Children(func() {
					if !value.Manageable {
						ui.Text(c, "仅路径可见").FontSize(11).TextColor(portalMuted)
						return
					}
					row := map[string]any{"dept_id": value.Department.ID, "parent_id": value.Department.ParentID, "dept_name": value.Department.Name, "order_num": value.Department.Order, "status": value.Department.Status}
					if permission.Permissions.Update && ui.Button(c.Key(fmt.Sprintf("department-edit-%d", value.Department.ID)), "编辑").Clicked() {
						a.openDepartmentForm(row)
					}
					if permission.Permissions.Delete && ui.Button(c.Key(fmt.Sprintf("department-delete-%d", value.Department.ID)), "删除").Clicked() {
						a.requestDelete("departments", value.Department.ID, value.Department.Name)
					}
				})
			})
		}
	})
}

func (a *App) departmentDialog(c *ui.Context) {
	ui.Modal(c, &a.departmentFormOpen, func() {
		ui.Column(c).Width(520).Gap(12).Children(func() {
			title := "新增部门"
			if a.adminEditingID > 0 {
				title = "编辑部门"
			}
			ui.Text(c, title).FontSize(20).Bold()
			ui.Text(c, "所属项目："+a.projectLabel(a.departmentProjectID)).FontSize(11).TextColor(portalCyan)
			ui.TextInput(c.Key("department-name"), &a.departmentName).Label("部门名称").FillWidth()
			parents := []string{"无（一级部门）"}
			for _, node := range buildDepartmentTree(a.departmentOptions.Departments, a.adminRows, "") {
				currentParent := node.Department.ID > 0 && departmentOptionLabel(node.Department, node.Depth) == a.departmentParent
				if (node.Manageable || currentParent) && node.Department.ID != a.adminEditingID && node.Depth < 2 {
					parents = append(parents, departmentOptionLabel(node.Department, node.Depth))
				}
			}
			ui.Select(c.Key("department-parent"), &a.departmentParent, parents).Label("上级部门").FillWidth()
			ui.TextInput(c.Key("department-order"), &a.departmentOrder).Label("排序").FillWidth()
			ui.Select(c.Key("department-status"), &a.departmentStatus, []string{"正常", "停用"}).Label("状态")
			if a.adminError != "" {
				ui.Text(c, a.adminError).TextColor(loginDanger)
			}
			ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.departmentFormOpen = false
				}
				if ui.PrimaryButton(c, "保存部门").Disabled(a.adminLoading).Clicked() {
					a.submitDepartment()
				}
			})
		})
	})
}
