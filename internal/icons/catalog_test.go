package icons

import "testing"

func TestLookupReadsOfficialLucideSVG(t *testing.T) {
	svg, err := Lookup("building-2")
	if err != nil {
		t.Fatal(err)
	}
	if svg == nil {
		t.Fatal("building-2 解析结果为空")
	}
}

func TestLookupAcceptsServerPascalCase(t *testing.T) {
	kebab, err := Lookup("shield-check")
	if err != nil {
		t.Fatal(err)
	}
	pascal, err := Lookup("ShieldCheck")
	if err != nil {
		t.Fatal(err)
	}
	if kebab != pascal {
		t.Fatal("ShieldCheck 与 shield-check 应命中同一图标")
	}
}

func TestLookupAppliesAliases(t *testing.T) {
	aliased, err := Lookup("user-filled")
	if err != nil {
		t.Fatal(err)
	}
	canonical, err := Lookup("user-round")
	if err != nil {
		t.Fatal(err)
	}
	if aliased != canonical {
		t.Fatal("user-filled 应映射到 user-round")
	}
}

func TestLookupRejectsUnknownName(t *testing.T) {
	if _, err := Lookup("not-a-real-lucide-icon"); err == nil {
		t.Fatal("未知图标应返回错误")
	}
	if _, err := Lookup(" "); err == nil {
		t.Fatal("空图标名应返回错误")
	}
}

func TestForMenuPrefersServerIcon(t *testing.T) {
	got := ForMenu("/users", "Users")
	want := Must(Users)
	if got != want {
		t.Fatal("菜单应优先使用服务端图标名")
	}
}

func TestForMenuFallsBackToPath(t *testing.T) {
	got := ForMenu("/campuses", "")
	want := Must(Building2)
	if got != want {
		t.Fatal("缺少图标名时应按路径选择 Lucide 图标")
	}
}

func TestEmbeddedCatalogContainsDesktopIcons(t *testing.T) {
	for _, name := range []Name{
		LayoutDashboard, LayoutGrid, Building2, ClipboardList, ListTree, Users, ShieldCheck,
		Network, BookOpen, LibraryBig, Stethoscope, BookHeart, PillBottle, FolderOpen,
		SlidersHorizontal, ScrollText, Sun, Moon, Bell, ChevronsRight, Check,
		Activity, Database, Wifi, Eye, EyeOff,
	} {
		if _, err := Lookup(string(name)); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
}
