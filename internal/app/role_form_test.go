package app

import (
	"testing"
	"time"

	"emis-desktop/internal/api"
)

// roleMenuFixture 构造菜单树：目录 M 下挂两个菜单 C、一个子目录 M（内含
// 按钮 F）与一个不可授予菜单。下标即扁平化顺序。
func roleMenuFixture() []roleMenuNode {
	return []roleMenuNode{
		{Option: api.RoleMenuOption{Menu: api.RoleMenu{ID: 1, Name: "急诊", MenuType: "M"}, Grantable: true, AvailableMask: 0x7f}, Depth: 0},
		{Option: api.RoleMenuOption{Menu: api.RoleMenu{ID: 2, Name: "患者列表", MenuType: "C"}, Grantable: true, AvailableMask: 0b0000111}, Depth: 1},
		{Option: api.RoleMenuOption{Menu: api.RoleMenu{ID: 3, Name: "病历", MenuType: "C"}, Grantable: true, AvailableMask: 0b0001001}, Depth: 1},
		{Option: api.RoleMenuOption{Menu: api.RoleMenu{ID: 4, Name: "统计", MenuType: "M"}, Grantable: true, AvailableMask: 0x7f}, Depth: 1},
		{Option: api.RoleMenuOption{Menu: api.RoleMenu{ID: 5, Name: "导出按钮", MenuType: "F"}, Grantable: true, AvailableMask: 0x7f}, Depth: 2},
		{Option: api.RoleMenuOption{Menu: api.RoleMenu{ID: 6, Name: "不可授予", MenuType: "C"}, Grantable: false, AvailableMask: 0b0000001}, Depth: 1},
	}
}

func roleMenuChecksFixture(count int) ([]bool, [][]bool) {
	selected := make([]bool, count)
	checks := make([][]bool, count)
	for i := range checks {
		checks[i] = make([]bool, roleMenuBitCount)
	}
	return selected, checks
}

func TestSetRoleMenuSubtreeChecksAllAvailableBitsAndDescendants(t *testing.T) {
	nodes := roleMenuFixture()
	selected, checks := roleMenuChecksFixture(len(nodes))

	setRoleMenuSubtree(nodes, selected, checks, 0, true)

	for i := 0; i <= 4; i++ {
		if !selected[i] {
			t.Fatalf("节点 %d 应被勾选，selected=%v", i, selected)
		}
	}
	if selected[5] {
		t.Fatal("不可授予节点不应被联动勾选")
	}
	// 患者列表可用位 查/增/改 全勾，其余不勾；病历可用位 查/删 全勾。
	for bit, want := range []bool{true, true, true, false, false, false, false} {
		if checks[1][bit] != want {
			t.Fatalf("患者列表权限位 %d = %v， want %v", bit, checks[1][bit], want)
		}
	}
	for bit, want := range []bool{true, false, false, true, false, false, false} {
		if checks[2][bit] != want {
			t.Fatalf("病历权限位 %d = %v， want %v", bit, checks[2][bit], want)
		}
	}
	// M/F 节点无权限位，即使掩码有值也不勾位，只选中节点本身。
	for _, i := range []int{0, 3, 4} {
		for bit := range roleMenuBitCount {
			if checks[i][bit] {
				t.Fatalf("M/F 节点 %d 不应勾权限位 %d", i, bit)
			}
		}
	}
	states := roleMenuNodeStates(nodes, selected, checks)
	for i := 0; i <= 4; i++ {
		if states[i] != roleCheckOn {
			t.Fatalf("节点 %d 状态 = %v， want 全选", i, states[i])
		}
	}
	if states[5] != roleCheckOff {
		t.Fatalf("不可授予节点状态 = %v， want 未选", states[5])
	}
}

func TestSetRoleMenuSubtreeUnchecksAllButKeepsNonGrantable(t *testing.T) {
	nodes := roleMenuFixture()
	selected, checks := roleMenuChecksFixture(len(nodes))
	for i := range selected {
		selected[i] = true
		for bit := range roleMenuBitCount {
			checks[i][bit] = true
		}
	}

	setRoleMenuSubtree(nodes, selected, checks, 0, false)

	for i := 0; i <= 4; i++ {
		if selected[i] {
			t.Fatalf("节点 %d 应被取消，selected=%v", i, selected)
		}
		for bit := range roleMenuBitCount {
			if checks[i][bit] {
				t.Fatalf("节点 %d 权限位 %d 应被清除", i, bit)
			}
		}
	}
	// 不可授予节点保留已有授权原样，上级因此显示半选而非未选。
	if !selected[5] || !checks[5][0] {
		t.Fatal("不可授予节点已有授权不应被联动改动")
	}
	states := roleMenuNodeStates(nodes, selected, checks)
	if states[0] != roleCheckMixed {
		t.Fatalf("根节点状态 = %v， want 半选（不可授予下级仍选中）", states[0])
	}
	if states[1] != roleCheckOff || states[3] != roleCheckOff {
		t.Fatalf("下级状态 = %v/%v， want 未选", states[1], states[3])
	}
}

func TestRoleMenuBitChangeSelectsNodeAndAncestorsHalfState(t *testing.T) {
	nodes := roleMenuFixture()
	selected, checks := roleMenuChecksFixture(len(nodes))

	// 手动勾一个权限位：本节点与祖先目录选中，本节点与根半选。
	checks[1][0] = true
	applyRoleMenuBitChange(nodes, selected, checks, 1)
	if !selected[1] || !selected[0] {
		t.Fatalf("勾权限位后本节点与祖先应选中，selected=%v", selected)
	}
	states := roleMenuNodeStates(nodes, selected, checks)
	if states[1] != roleCheckMixed || states[0] != roleCheckMixed {
		t.Fatalf("状态 = %v/%v， want 半选/半选", states[1], states[0])
	}

	// 可用位全勾：本节点全选，根仍因其他下级未选而半选。
	checks[1][1], checks[1][2] = true, true
	applyRoleMenuBitChange(nodes, selected, checks, 1)
	states = roleMenuNodeStates(nodes, selected, checks)
	if states[1] != roleCheckOn || states[0] != roleCheckMixed {
		t.Fatalf("状态 = %v/%v， want 全选/半选", states[1], states[0])
	}

	// 权限位全取消且无下级选中：本节点与祖先一并取消。
	checks[1][0], checks[1][1], checks[1][2] = false, false, false
	applyRoleMenuBitChange(nodes, selected, checks, 1)
	if selected[1] || selected[0] {
		t.Fatalf("权限位全取消后本节点与祖先应取消，selected=%v", selected)
	}
	states = roleMenuNodeStates(nodes, selected, checks)
	if states[1] != roleCheckOff || states[0] != roleCheckOff {
		t.Fatalf("状态 = %v/%v， want 未选/未选", states[1], states[0])
	}
}

func TestSetRoleMenuSubtreeDescendantLinkageAndAncestorRecycle(t *testing.T) {
	nodes := roleMenuFixture()
	selected, checks := roleMenuChecksFixture(len(nodes))

	// 勾子目录：其下按钮 F 一并选中，根目录祖先选中并半选。
	setRoleMenuSubtree(nodes, selected, checks, 3, true)
	if !selected[3] || !selected[4] || !selected[0] {
		t.Fatalf("子目录联动失败，selected=%v", selected)
	}
	if selected[1] || selected[2] {
		t.Fatalf("兄弟节点不应被勾选，selected=%v", selected)
	}
	states := roleMenuNodeStates(nodes, selected, checks)
	if states[3] != roleCheckOn || states[4] != roleCheckOn || states[0] != roleCheckMixed {
		t.Fatalf("状态 = %v/%v/%v， want 全选/全选/半选", states[3], states[4], states[0])
	}

	// 取消子目录：按钮取消，根无其他选中下级一并取消。
	setRoleMenuSubtree(nodes, selected, checks, 3, false)
	if selected[3] || selected[4] || selected[0] {
		t.Fatalf("取消子目录后应全部回收，selected=%v", selected)
	}

	// 只勾按钮 F：祖先链选中，子目录与根半选，按钮本身全选。
	setRoleMenuSubtree(nodes, selected, checks, 4, true)
	if !selected[4] || !selected[3] || !selected[0] {
		t.Fatalf("勾按钮应选中祖先链，selected=%v", selected)
	}
	states = roleMenuNodeStates(nodes, selected, checks)
	if states[4] != roleCheckOn || states[3] != roleCheckOn || states[0] != roleCheckMixed {
		t.Fatalf("状态 = %v/%v/%v， want 全选/全选/半选", states[4], states[3], states[0])
	}
}

// roleDepartmentFixture 构造部门树：总院下挂急诊科、仅路径可见的院区
// （其下有可用部门）与门诊部。
func roleDepartmentFixture() []roleDepartmentNode {
	return []roleDepartmentNode{
		{Option: api.RoleDepartmentOption{Department: api.DepartmentOption{ID: 1, Name: "总院"}, Available: true}, Depth: 0},
		{Option: api.RoleDepartmentOption{Department: api.DepartmentOption{ID: 2, Name: "急诊科"}, Available: true}, Depth: 1},
		{Option: api.RoleDepartmentOption{Department: api.DepartmentOption{ID: 3, Name: "东院区"}, Available: false}, Depth: 1},
		{Option: api.RoleDepartmentOption{Department: api.DepartmentOption{ID: 4, Name: "东院急诊"}, Available: true}, Depth: 2},
		{Option: api.RoleDepartmentOption{Department: api.DepartmentOption{ID: 5, Name: "门诊部"}, Available: true}, Depth: 1},
	}
}

func TestSetRoleDepartmentSubtreeLinkageSkipsUnavailablePath(t *testing.T) {
	nodes := roleDepartmentFixture()
	checks := make([]bool, len(nodes))

	setRoleDepartmentSubtree(nodes, checks, 0, true)
	for _, i := range []int{0, 1, 3, 4} {
		if !checks[i] {
			t.Fatalf("部门 %d 应被勾选，checks=%v", i, checks)
		}
	}
	if checks[2] {
		t.Fatal("仅路径可见部门不应被联动勾选")
	}
	states := roleDepartmentNodeStates(nodes, checks)
	if states[0] != roleCheckOn {
		t.Fatalf("根部门状态 = %v， want 全选（路径节点不参与判定）", states[0])
	}
	if states[2] != roleCheckMixed {
		t.Fatalf("路径节点状态 = %v， want 半选（下级已选、自身未选）", states[2])
	}

	setRoleDepartmentSubtree(nodes, checks, 0, false)
	for i, checked := range checks {
		if checked {
			t.Fatalf("部门 %d 应被取消，checks=%v", i, checks)
		}
	}
	states = roleDepartmentNodeStates(nodes, checks)
	if states[0] != roleCheckOff || states[2] != roleCheckOff {
		t.Fatalf("状态 = %v/%v， want 未选/未选", states[0], states[2])
	}
}

func TestSetRoleDepartmentLeafSelectsAvailableAncestorsHalfState(t *testing.T) {
	nodes := roleDepartmentFixture()
	checks := make([]bool, len(nodes))

	// 勾路径节点下的可用部门：可用祖先（总院）选中，路径节点跳过。
	setRoleDepartmentSubtree(nodes, checks, 3, true)
	if !checks[3] || !checks[0] || checks[2] {
		t.Fatalf("勾下级部门联动失败，checks=%v", checks)
	}
	states := roleDepartmentNodeStates(nodes, checks)
	if states[3] != roleCheckOn || states[2] != roleCheckMixed || states[0] != roleCheckMixed {
		t.Fatalf("状态 = %v/%v/%v， want 全选/半选/半选", states[3], states[2], states[0])
	}

	// 取消后祖先无可用选中下级，一并取消。
	setRoleDepartmentSubtree(nodes, checks, 3, false)
	if checks[3] || checks[0] {
		t.Fatalf("取消下级后祖先应回收，checks=%v", checks)
	}

	// 只勾一个子部门：根半选；再勾齐其余可用下级：根全选。
	setRoleDepartmentSubtree(nodes, checks, 1, true)
	states = roleDepartmentNodeStates(nodes, checks)
	if states[0] != roleCheckMixed {
		t.Fatalf("根部门状态 = %v， want 半选", states[0])
	}
	setRoleDepartmentSubtree(nodes, checks, 3, true)
	setRoleDepartmentSubtree(nodes, checks, 4, true)
	states = roleDepartmentNodeStates(nodes, checks)
	if states[0] != roleCheckOn {
		t.Fatalf("根部门状态 = %v， want 全选", states[0])
	}
}

func TestParseAndFormatRoleValidTime(t *testing.T) {
	fallback := time.Date(2026, 12, 21, 2, 32, 45, 0, time.Local)

	if value, unlimited := parseRoleValidTime("", fallback); !unlimited || !value.Equal(fallback.Truncate(time.Minute)) {
		t.Fatalf("空串应为不限制且停在 fallback，got %v unlimited=%v", value, unlimited)
	}
	if value, unlimited := parseRoleValidTime("  ", fallback); !unlimited || value.IsZero() {
		t.Fatalf("空白应为不限制，got %v unlimited=%v", value, unlimited)
	}
	if _, unlimited := parseRoleValidTime("不是时间", fallback); !unlimited {
		t.Fatal("无法解析应容错为不限制")
	}

	value, unlimited := parseRoleValidTime("2027-01-02T09:30", fallback)
	if unlimited || formatRoleValidTime(value, unlimited) != "2027-01-02T09:30" {
		t.Fatalf("标准格式往返失败，got %v unlimited=%v", value, unlimited)
	}
	for input, want := range map[string]string{
		"2027-01-02T09:30:15":       "2027-01-02T09:30",
		"2027-01-02 09:30":          "2027-01-02T09:30",
		"2027-01-02 09:30:15":       "2027-01-02T09:30",
		"2027-01-02":                "2027-01-02T00:00",
		"2027-01-02T09:30:00+08:00": "2027-01-02T09:30",
	} {
		parsed, unlimited := parseRoleValidTime(input, fallback)
		if unlimited || formatRoleValidTime(parsed, unlimited) != want {
			t.Fatalf("解析 %q = %q unlimited=%v， want %q", input, formatRoleValidTime(parsed, unlimited), unlimited, want)
		}
	}

	if got := formatRoleValidTime(value, true); got != "" {
		t.Fatalf("不限制应传空串，got %q", got)
	}
}

// 编辑角色不允许改名：即使表单名称被改动，提交仍使用原名称；新建可用填写的名称。
func TestSubmitRoleEditKeepsOriginalName(t *testing.T) {
	service := &fakeAPI{}
	a := New(service, &memorySecrets{}, &memoryPrefs{})
	a.async = func(fn func()) { fn() }
	a.roleProjectID = 1
	a.roleDataScope = "本部门"
	a.roleStatus = "正常"
	a.roleValidFromUnlimited, a.roleValidUntilUnlimited = true, true

	a.adminEditingID = 7
	a.roleOriginalName = "急诊护士"
	a.roleName = "被改掉的名字"
	a.submitRole()
	if service.adminUpdateCalls != 1 || service.lastAdminValues["roleName"] != "急诊护士" {
		t.Fatalf("编辑提交应保留原名称: calls=%d values=%v", service.adminUpdateCalls, service.lastAdminValues)
	}

	a.adminEditingID = 0
	a.adminLoading = false
	a.roleOriginalName = ""
	a.roleName = "新建角色"
	a.submitRole()
	if service.adminCreateCalls != 1 || service.lastAdminValues["roleName"] != "新建角色" {
		t.Fatalf("新建提交应使用填写的名称: calls=%d values=%v", service.adminCreateCalls, service.lastAdminValues)
	}
}
