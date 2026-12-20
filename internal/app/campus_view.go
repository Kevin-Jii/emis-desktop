package app

import (
	"fmt"
	"strconv"
	"strings"

	"emis-desktop/internal/loading"
	"github.com/egoist/mygo/ui"
)

// campusSwitcher 是工作台顶栏院区切换器：有院区归属才可切换；
// 无归属显示“全部院区”；院区目录未加载（旧后端）时不显示，退化为现状。
func (a *App) campusSwitcher(c *ui.Context) {
	ids := userCampusIDs(a.user)
	if len(ids) == 0 {
		if a.campusesLoaded && len(a.campuses) > 0 {
			ui.Text(c, "全部院区").FontSize(11).TextColor(portalMuted)
		}
		return
	}
	labels := make([]string, 0, len(ids))
	for _, id := range ids {
		labels = append(labels, a.campusOptionLabel(id))
	}
	valid := false
	for _, label := range labels {
		if label == a.campusSelection {
			valid = true
		}
	}
	if !valid {
		a.campusSelection = a.campusOptionLabel(a.currentCampusID)
	}
	ui.Text(c, "当前院区").FontSize(11).TextColor(portalMuted)
	before := a.campusSelection
	ui.Select(c.Key("campus-switcher"), &a.campusSelection, labels).Label("当前院区").Width(190)
	if before != a.campusSelection {
		for _, id := range ids {
			if a.campusOptionLabel(id) == a.campusSelection {
				a.switchCampus(id)
			}
		}
	}
}

// campusCheckboxes 渲染院区多选勾选列（用户归属/菜单适用共用）。
func (a *App) campusCheckboxes(c *ui.Context, keyPrefix string, checks []bool) {
	ui.Column(c).Gap(7).Padding(10, 12).Border(1, portalLine).Radius(5).Children(func() {
		for index, campus := range a.campuses {
			if index < len(checks) {
				ui.Checkbox(c.Key(fmt.Sprintf("%s-%d", keyPrefix, campus.ID)), &checks[index], campusCheckboxLabel(campus))
			}
		}
	})
}

// unknownCampusHint 提示目录外保留的院区 ID，保存时不会被清掉。
func unknownCampusHint(c *ui.Context, unknown []int64) {
	if len(unknown) == 0 {
		return
	}
	parts := make([]string, 0, len(unknown))
	for _, id := range unknown {
		parts = append(parts, "#"+strconv.FormatInt(id, 10))
	}
	ui.Text(c, "另有目录外院区 "+strings.Join(parts, "、")+"，保存时保留").FontSize(11).TextColor(portalMuted)
}

// userCampusFields 是用户编辑表单的院区归属多选 + 默认院区选择。
// 目录未加载（旧后端）时不显示，保存也不带院区字段，不清已有归属。
func (a *App) userCampusFields(c *ui.Context) {
	if !a.campusesLoaded {
		unknownCampusHint(c, a.userUnknownCampusIDs)
		return
	}
	ui.Field(c, "院区归属", func() {
		if len(a.campuses) == 0 {
			ui.Text(c, "暂无院区，不受院区收窄").TextColor(portalMuted)
			return
		}
		a.campusCheckboxes(c, "user-campus", a.userCampusChecks)
		unknownCampusHint(c, a.userUnknownCampusIDs)
	}).Description("不勾选 = 不受院区收窄；勾选后只可见归属院区的项目与菜单。")
	defaultOptions := []string{defaultCampusNoneLabel}
	for index, campus := range a.campuses {
		if index < len(a.userCampusChecks) && a.userCampusChecks[index] {
			defaultOptions = append(defaultOptions, campusLabel(campus))
		}
	}
	valid := false
	for _, option := range defaultOptions {
		if option == a.userDefaultCampus {
			valid = true
		}
	}
	if !valid {
		// 默认院区被取消勾选后回落“无默认”，保存时自动取第一个勾选院区。
		a.userDefaultCampus = defaultCampusNoneLabel
	}
	ui.Field(c, "默认院区", func() {
		ui.Select(c.Key("user-default-campus"), &a.userDefaultCampus, defaultOptions).FillWidth()
	}).Description("登录后默认进入的院区；不选时取第一个勾选院区。")
}

// menuCampusField 是菜单编辑表单的适用院区多选（空 = 全部院区适用）。
func (a *App) menuCampusField(c *ui.Context) {
	if !a.campusesLoaded {
		unknownCampusHint(c, a.menuUnknownCampusIDs)
		return
	}
	ui.Field(c, "适用院区", func() {
		if len(a.campuses) == 0 {
			ui.Text(c, "暂无院区，全部院区适用").TextColor(portalMuted)
			return
		}
		a.campusCheckboxes(c, "menu-campus", a.menuCampusChecks)
		unknownCampusHint(c, a.menuUnknownCampusIDs)
	}).Description("不勾选 = 全部院区适用；勾选后只在所选院区显示。")
}

// campusScopeField 是适用院区多选字段（角色/部门共用，二期）。
// 目录未加载（旧后端）时不显示勾选，保存也不带 campusIds，不触碰已有集合；
// 空选 = 全部院区通用。
func (a *App) campusScopeField(c *ui.Context, keyPrefix string, checks []bool, unknown []int64, description string) {
	if !a.campusesLoaded {
		unknownCampusHint(c, unknown)
		return
	}
	ui.Field(c, "适用院区", func() {
		if len(a.campuses) == 0 {
			ui.Text(c, "暂无院区，全部院区通用").TextColor(portalMuted)
			return
		}
		a.campusCheckboxes(c, keyPrefix, checks)
		unknownCampusHint(c, unknown)
	}).Description(description)
}

// roleCampusField 是角色编辑表单的适用院区多选（空 = 全部院区通用）。
func (a *App) roleCampusField(c *ui.Context) {
	a.campusScopeField(c, "role-campus", a.roleCampusChecks, a.roleUnknownCampusIDs,
		"不勾选 = 全部院区通用；勾选后该角色只在所选院区生效。")
}

// departmentCampusField 是部门编辑表单的适用院区多选（空 = 全部院区通用）。
func (a *App) departmentCampusField(c *ui.Context) {
	a.campusScopeField(c, "department-campus", a.departmentCampusChecks, a.departmentUnknownCampusIDs,
		"不勾选 = 全部院区通用；勾选后该部门只适用于所选院区。")
}

// campusMenuConfigDialog 是院区配置里的菜单适用配置：选项目后勾选
// 菜单是否适用该院区，保存逐个走菜单更新 campusIds。
func (a *App) campusMenuConfigDialog(c *ui.Context) {
	ui.Modal(c, &a.campusMenuOpen, func() {
		ui.Column(c).Width(640).Gap(10).Children(func() {
			ui.Text(c, "院区菜单配置 · "+a.campusMenuCampusName).FontSize(20).Bold()
			ui.Text(c, "勾选 = 菜单适用于该院区；未限定院区的菜单对全部院区适用，取消勾选将改为限定其他院区。父级目录会随子菜单自动保留。").FontSize(11).TextColor(portalMuted)
			labels := make([]string, 0, len(a.projects))
			for _, project := range a.projects {
				labels = append(labels, a.projectLabel(project.ID))
			}
			if len(labels) > 0 {
				ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "所属项目").FontSize(11).TextColor(portalMuted)
					ui.Select(c.Key("campus-menu-project"), &a.campusMenuProjectSelection, labels).Label("所属项目").Width(280)
					if ui.Button(c, "刷新").Disabled(a.campusMenuLoading).Clicked() {
						a.loadCampusMenus()
					}
				})
				for _, project := range a.projects {
					if a.campusMenuProjectSelection == a.projectLabel(project.ID) && project.ID != a.campusMenuProjectID {
						a.selectCampusMenuProject(project.ID)
					}
				}
			}
			if a.campusMenuLoading {
				loading.Inline(c, "正在加载项目菜单…")
			} else if len(a.campusMenuOptions.Menus) == 0 {
				ui.Text(c, "该项目暂无菜单").TextColor(portalMuted)
			} else {
				indexByID := make(map[int64]int, len(a.campusMenuOptions.Menus))
				for index, menu := range a.campusMenuOptions.Menus {
					indexByID[menu.ID] = index
				}
				ui.Scroll(c.Key("campus-menu-scroll")).MaxHeight(420).FillWidth().Children(func() {
					ui.Column(c).Gap(7).Padding(10, 12).Border(1, portalLine).Radius(5).Children(func() {
						for _, node := range projectMenuTree(a.campusMenuOptions.Menus) {
							index, ok := indexByID[node.Menu.ID]
							if !ok || index >= len(a.campusMenuChecks) {
								continue
							}
							scope := "（已限定其他院区）"
							if len(node.Menu.CampusIDs) == 0 {
								scope = "（全部院区适用）"
							} else if menuApplicableToCampus(node.Menu, a.campusMenuCampusID) {
								scope = "（已限定含本院区）"
							}
							label := strings.Repeat("　", node.Depth) + node.Menu.Name + scope
							ui.Checkbox(c.Key(fmt.Sprintf("campus-menu-%d", node.Menu.ID)), &a.campusMenuChecks[index], label).
								Disabled(!a.campusMenuOptions.Permissions.Update)
						}
					})
				})
			}
			if a.campusMenuError != "" {
				ui.Text(c, a.campusMenuError).TextColor(loginDanger)
			}
			ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
				if ui.Button(c, "关闭").Clicked() {
					a.campusMenuOpen = false
				}
				if ui.PrimaryButton(c, "保存院区菜单").Disabled(a.campusMenuLoading || !a.campusMenuOptions.Permissions.Update).Clicked() {
					a.submitCampusMenuConfig()
				}
			})
		})
	})
}
