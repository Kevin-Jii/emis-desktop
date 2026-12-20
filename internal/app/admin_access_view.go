package app

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"emis-desktop/internal/api"
	"emis-desktop/internal/collapse"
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
			departments := make([]string, 0, len(a.userOptions.Departments))
			for _, department := range a.userOptions.Departments {
				if department.Status == "0" || userDepartmentLabel(department) == a.userDepartment {
					departments = append(departments, userDepartmentLabel(department))
				}
			}
			ui.Form(c, func() {
				ui.Field(c, "工号", func() {
					ui.TextInput(c.Key("user-employee-no"), &a.userEmployeeNo).Placeholder("编辑用户时不可修改工号").Disabled(a.adminEditingID > 0).FillWidth()
				})
				ui.Field(c, "姓名", func() {
					ui.TextInput(c.Key("user-real-name"), &a.userRealName).FillWidth()
				})
				ui.Field(c, "部门", func() {
					ui.Select(c.Key("user-department"), &a.userDepartment, departments).FillWidth()
				})
				ui.Field(c, "项目角色", func() {
					if len(a.userOptions.Roles) == 0 {
						ui.Text(c, "当前项目暂无可分配角色").TextColor(portalMuted)
					} else {
						ui.Column(c).Gap(7).Padding(10, 12).Border(1, portalLine).Radius(5).Children(func() {
							for index, role := range a.userOptions.Roles {
								if index < len(a.userRoleChecks) {
									ui.Checkbox(c.Key(fmt.Sprintf("user-role-%d", role.ID)), &a.userRoleChecks[index], role.Name+"（"+role.Key+"）")
								}
							}
						})
					}
				})
				a.userCampusFields(c)
				ui.Field(c, "手机号码", func() {
					ui.TextInput(c.Key("user-phone"), &a.userPhone).FillWidth()
				})
				ui.Field(c, "电子邮箱", func() {
					ui.TextInput(c.Key("user-email"), &a.userEmail).FillWidth()
				})
				ui.Field(c, "状态", func() {
					ui.Select(c.Key("user-status"), &a.userStatus, []string{"正常", "停用"}).FillWidth()
				})
				ui.Field(c, "密码", func() {
					password := ui.TextInput(c.Key("user-password"), &a.userPassword).Password().FillWidth()
					if a.adminEditingID > 0 {
						password.Placeholder("留空则保留原密码")
					} else {
						password.Placeholder("新增用户必须设置初始密码")
					}
				})
			})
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
		if needle == "" || strings.Contains(strings.ToLower(role.Name+" "+role.Key+" "+role.DataScope+" "+a.campusScopeLabel(role.CampusIDs)), needle) {
			roles = append(roles, role)
		}
	}
	if len(roles) == 0 {
		ui.Column(c).Grow(1).Center().Children(func() { ui.Text(c, "当前委托链下暂无可管理角色").FontSize(18).Bold() })
		return
	}
	pageRoles, pages := paginateAdminRows(roles, a.adminPage, a.adminPageSize)
	adminTable(c, "roles-table", func() {
		a.adminRow(c, []string{"角色名称", "角色标识", "数据范围", "适用院区", "委托/有效期", "状态", "操作"}, true)
		for _, role := range pageRoles {
			value := role
			styledTableRow(ui.Row(c).FillWidth().Padding(10, 12).Gap(12), false).Children(func() {
				ui.Text(c, value.Name).Width(180).SingleLine()
				ui.Text(c, value.Key).Width(180).SingleLine()
				ui.Text(c, roleDataScopeLabel(value.DataScope)).Width(180)
				ui.Text(c, a.campusScopeLabel(value.CampusIDs)).Width(180).SingleLine()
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

// uiCheckState 把角色表单推导的三态映射为 MyGo 复选框状态。
func uiCheckState(state roleCheckState) ui.CheckState {
	switch state {
	case roleCheckOn:
		return ui.CheckOn
	case roleCheckMixed:
		return ui.CheckMixed
	default:
		return ui.CheckOff
	}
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
			menus := []roleMenuNode{}
			flattenRoleMenus(a.roleOptions.MenuTree, 0, &menus)
			departments := []roleDepartmentNode{}
			flattenRoleDepartments(a.roleOptions.Departments, 0, &departments)
			a.ensureRoleCheckSizes(len(menus), len(departments))
			parentLabels := make([]string, 0, len(a.roleOptions.ParentRoles))
			for _, role := range a.roleOptions.ParentRoles {
				if role.ID != a.adminEditingID {
					parentLabels = append(parentLabels, roleParentLabel(role))
				}
			}
			dataScopeLabels := make([]string, 0, len(a.roleOptions.AllowedDataScopes))
			for _, scope := range a.roleOptions.AllowedDataScopes {
				dataScopeLabels = append(dataScopeLabels, roleDataScopeLabel(scope))
			}
			ui.Scroll(c.Key("role-form-scroll")).FillWidth().MaxHeight(560).Children(func() {
				ui.Column(c).FillWidth().Gap(10).Padding(4, 2).Children(func() {
					ui.Form(c, func() {
						ui.Field(c, "角色名称", func() {
							ui.TextInput(c.Key("role-name"), &a.roleName).Placeholder("编辑角色时不可修改名称").Disabled(a.adminEditingID > 0).FillWidth()
						})
						ui.Field(c, "角色标识", func() {
							ui.TextInput(c.Key("role-key"), &a.roleKey).Placeholder("新增可留空自动生成").Disabled(a.adminEditingID > 0).FillWidth()
						})
						ui.Field(c, "委托来源角色", func() {
							ui.Select(c.Key("role-parent"), &a.roleParent, parentLabels).FillWidth()
						})
						ui.Field(c, "数据范围", func() {
							ui.Select(c.Key("role-data-scope"), &a.roleDataScope, dataScopeLabels).FillWidth()
						})
						ui.Field(c, "状态", func() {
							ui.Select(c.Key("role-status"), &a.roleStatus, []string{"正常", "停用"}).FillWidth()
						})
						ui.Field(c, "允许委托", func() {
							ui.Checkbox(c.Key("role-can-delegate"), &a.roleCanDelegate, "允许继续委托下级角色")
						})
						ui.Field(c, "生效时间", func() {
							ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
								ui.DateInput(c.Key("role-valid-from-date"), &a.roleValidFrom).Disabled(a.roleValidFromUnlimited).Width(170)
								ui.TimeInput(c.Key("role-valid-from-time"), &a.roleValidFrom).Disabled(a.roleValidFromUnlimited).Width(120)
								ui.Checkbox(c.Key("role-valid-from-unlimited"), &a.roleValidFromUnlimited, "不限制")
							})
						})
						ui.Field(c, "失效时间", func() {
							ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
								ui.DateInput(c.Key("role-valid-until-date"), &a.roleValidUntil).Disabled(a.roleValidUntilUnlimited).Width(170)
								ui.TimeInput(c.Key("role-valid-until-time"), &a.roleValidUntil).Disabled(a.roleValidUntilUnlimited).Width(120)
								ui.Checkbox(c.Key("role-valid-until-unlimited"), &a.roleValidUntilUnlimited, "长期有效")
							})
						})
						ui.Field(c, "备注", func() {
							ui.TextInput(c.Key("role-remark"), &a.roleRemark).FillWidth()
						})
						a.roleCampusField(c)
					})
					ui.Text(c, "菜单权限（勾选模块联动下级与全部可用权限位：查 / 增 / 改 / 删 / 导出 / 导入 / 审核）").FontSize(12).TextColor(portalMuted)
					if len(menus) == 0 {
						ui.Text(c, "当前委托链暂无可分配菜单权限").TextColor(portalMuted)
					} else {
						menuStates := roleMenuNodeStates(menus, a.roleMenuSelected, a.roleMenuChecks)
						if a.roleMenuCollapse == nil {
							a.roleMenuCollapse = collapse.NewGroup(collapse.ModeMultiple, true)
						}
						renderMenuRow := func(rowIndex int) {
							item := menus[rowIndex]
							ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
								state := uiCheckState(menuStates[rowIndex])
								nodeBox := ui.CheckboxState(c.Key(fmt.Sprintf("role-menu-node-%d", item.Option.Menu.ID)), &state, strings.Repeat("　", item.Depth)+item.Option.Menu.Name).Disabled(!item.Option.Grantable).Width(210)
								if nodeBox.Changed() {
									setRoleMenuSubtree(menus, a.roleMenuSelected, a.roleMenuChecks, rowIndex, state == ui.CheckOn)
								}
								for bit, label := range []string{"查", "增", "改", "删", "出", "入", "审"} {
									bitIndex, bitLabel := bit, label
									available := roleMenuBitAvailable(item, bitIndex)
									bitBox := ui.Checkbox(c.Key(fmt.Sprintf("role-menu-%d-%d", item.Option.Menu.ID, bitIndex)), &a.roleMenuChecks[rowIndex][bitIndex], bitLabel).Disabled(!available)
									if bitBox.Changed() {
										applyRoleMenuBitChange(menus, a.roleMenuSelected, a.roleMenuChecks, rowIndex)
									}
								}
								if len(item.Option.Menu.CampusIDs) > 0 {
									ui.Text(c, "适用："+a.campusScopeLabel(item.Option.Menu.CampusIDs)).FontSize(11).TextColor(portalMuted).SingleLine()
								}
							})
						}
						// 按一级模块分组折叠：一级模块行作面板头部，下级行进内容区；
						// 外层再按一级模块的适用院区分组（无限定归“全部院区”组，
						// 默认多展开）。全部模块无院区限定时不加院区分组层，退化原样。
						type menuGroup struct {
							head int
							rows []int
						}
						groups := []menuGroup{}
						groupByHead := map[int]int{}
						for index, node := range menus {
							if node.Depth == 0 || len(groups) == 0 {
								groupByHead[index] = len(groups)
								groups = append(groups, menuGroup{head: index})
							} else {
								groups[len(groups)-1].rows = append(groups[len(groups)-1].rows, index)
							}
						}
						renderMenuGroup := func(group menuGroup) {
							if len(group.rows) == 0 {
								ui.Column(c).Padding(4, 34).Border(1, portalLine).Radius(5).Children(func() {
									renderMenuRow(group.head)
								})
								return
							}
							key := fmt.Sprintf("role-menu-group-%d", menus[group.head].Option.Menu.ID)
							a.roleMenuCollapse.PanelWith(c, key, collapse.Options{Border: portalLine, ChevronColor: portalMuted}, func() {
								renderMenuRow(group.head)
							}, func() {
								for _, rowIndex := range group.rows {
									renderMenuRow(rowIndex)
								}
							})
						}
						campusGroups := groupTreeRootsByCampus(menus, roleMenuDepth, func(node roleMenuNode) []int64 {
							return node.Option.Menu.CampusIDs
						})
						if !campusGroupingNeeded(campusGroups) {
							ui.Column(c).Gap(6).Children(func() {
								for _, group := range groups {
									renderMenuGroup(group)
								}
							})
						} else {
							if a.roleCampusCollapse == nil {
								a.roleCampusCollapse = collapse.NewGroup(collapse.ModeMultiple, true)
							}
							ui.Column(c).Gap(6).Children(func() {
								for _, campusGroup := range campusGroups {
									campusGroup := campusGroup
									header := "适用院区：" + a.campusScopeLabel(campusGroup.CampusIDs) + fmt.Sprintf("（%d 个模块）", len(campusGroup.Roots))
									a.roleCampusCollapse.PanelWith(c, "role-menu-campus-"+campusGroup.Key, collapse.Options{Border: portalLine, ChevronColor: portalMuted}, func() {
										ui.Text(c, header).FontSize(12).Bold().TextColor(portalCyan)
									}, func() {
										for _, root := range campusGroup.Roots {
											if at, ok := groupByHead[root]; ok {
												renderMenuGroup(groups[at])
											}
										}
									})
								}
							})
						}
					}
					if a.roleDataScope == "自定义部门" {
						departmentStates := roleDepartmentNodeStates(departments, a.roleDepartmentChecks)
						ui.Text(c, "部门范围（勾选部门联动下级，按部门适用院区分组）").FontSize(12).TextColor(portalMuted)
						renderDepartmentRow := func(rowIndex int) {
							item := departments[rowIndex]
							label := strings.Repeat("　", item.Depth) + item.Option.Department.Name
							if len(item.Option.Department.CampusIDs) > 0 {
								label += "（适用：" + a.campusScopeLabel(item.Option.Department.CampusIDs) + "）"
							}
							if !item.Option.Available {
								label += "（仅路径可见）"
							}
							state := uiCheckState(departmentStates[rowIndex])
							box := ui.CheckboxState(c.Key(fmt.Sprintf("role-department-%d", item.Option.Department.ID)), &state, label).Disabled(!item.Option.Available)
							if box.Changed() {
								setRoleDepartmentSubtree(departments, a.roleDepartmentChecks, rowIndex, state == ui.CheckOn)
							}
						}
						campusGroups := groupTreeRootsByCampus(departments, roleDepartmentDepth, func(node roleDepartmentNode) []int64 {
							return node.Option.Department.CampusIDs
						})
						if !campusGroupingNeeded(campusGroups) {
							ui.Column(c).Gap(5).Padding(8, 10).Border(1, portalLine).Radius(5).Children(func() {
								for index := range departments {
									renderDepartmentRow(index)
								}
							})
						} else {
							if a.roleCampusCollapse == nil {
								a.roleCampusCollapse = collapse.NewGroup(collapse.ModeMultiple, true)
							}
							ui.Column(c).Gap(6).Children(func() {
								for _, campusGroup := range campusGroups {
									campusGroup := campusGroup
									header := "适用院区：" + a.campusScopeLabel(campusGroup.CampusIDs)
									a.roleCampusCollapse.PanelWith(c, "role-department-campus-"+campusGroup.Key, collapse.Options{Border: portalLine, ChevronColor: portalMuted}, func() {
										ui.Text(c, header).FontSize(12).Bold().TextColor(portalCyan)
									}, func() {
										for _, root := range campusGroup.Roots {
											start, end := roleSubtreeRange(departments, root, roleDepartmentDepth)
											for rowIndex := start; rowIndex < end; rowIndex++ {
												renderDepartmentRow(rowIndex)
											}
										}
									})
								}
							})
						}
					}
				})
			})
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
		a.adminRow(c, []string{"部门层级", "适用院区", "排序", "状态", "操作"}, true)
		for _, node := range nodes {
			value := node
			styledTableRow(ui.Row(c).FillWidth().Padding(10, 12).Gap(12), false).Children(func() {
				prefix := strings.Repeat("　", value.Depth)
				if value.Depth > 0 {
					prefix += "└ "
				}
				ui.Text(c, prefix+value.Department.Name).Width(180).SingleLine()
				ui.Text(c, a.campusScopeLabel(value.Department.CampusIDs)).Width(180).SingleLine()
				ui.Text(c, strconv.Itoa(value.Department.Order)).Width(180)
				ui.Text(c, dictionaryStatusLabel(value.Department.Status)).Width(180)
				ui.Row(c).Width(180).Gap(6).Children(func() {
					if !value.Manageable {
						ui.Text(c, "仅路径可见").FontSize(11).TextColor(portalMuted)
						return
					}
					row := map[string]any{"dept_id": value.Department.ID, "parent_id": value.Department.ParentID, "dept_name": value.Department.Name, "order_num": value.Department.Order, "status": value.Department.Status, "campusIds": value.Department.CampusIDs}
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
			parents := []string{"无（一级部门）"}
			for _, node := range buildDepartmentTree(a.departmentOptions.Departments, a.adminRows, "") {
				currentParent := node.Department.ID > 0 && departmentOptionLabel(node.Department, node.Depth) == a.departmentParent
				if (node.Manageable || currentParent) && node.Department.ID != a.adminEditingID && node.Depth < 2 {
					parents = append(parents, departmentOptionLabel(node.Department, node.Depth))
				}
			}
			ui.Form(c, func() {
				ui.Field(c, "部门名称", func() {
					ui.TextInput(c.Key("department-name"), &a.departmentName).FillWidth()
				})
				ui.Field(c, "上级部门", func() {
					ui.Select(c.Key("department-parent"), &a.departmentParent, parents).FillWidth()
				})
				ui.Field(c, "排序", func() {
					ui.TextInput(c.Key("department-order"), &a.departmentOrder).FillWidth()
				})
				ui.Field(c, "状态", func() {
					ui.Select(c.Key("department-status"), &a.departmentStatus, []string{"正常", "停用"}).FillWidth()
				})
				a.departmentCampusField(c)
			})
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
