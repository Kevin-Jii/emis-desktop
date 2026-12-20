package icons

// Name 是 Lucide 图标的 kebab-case 名称。
type Name string

const (
	LayoutDashboard   Name = "layout-dashboard"
	LayoutGrid        Name = "layout-grid"
	Building2         Name = "building-2"
	ClipboardList     Name = "clipboard-list"
	ListTree          Name = "list-tree"
	Users             Name = "users"
	ShieldCheck       Name = "shield-check"
	Network           Name = "network"
	BookOpen          Name = "book-open"
	LibraryBig        Name = "library-big"
	Stethoscope       Name = "stethoscope"
	BookHeart         Name = "book-heart"
	PillBottle        Name = "pill-bottle"
	FolderOpen        Name = "folder-open"
	SlidersHorizontal Name = "sliders-horizontal"
	ScrollText        Name = "scroll-text"
	Sun               Name = "sun"
	Moon              Name = "moon"
	Bell              Name = "bell"
	Wifi              Name = "wifi"
	Eye               Name = "eye"
	EyeOff            Name = "eye-off"
	ChevronsRight     Name = "chevrons-right"
	Check             Name = "check"
	Activity          Name = "activity"
	Database          Name = "database"
)

// ProjectIcons 与 Web 工作台项目入口使用同一组 Lucide 图标，按项目顺序循环。
var ProjectIcons = []Name{Activity, Stethoscope, ShieldCheck, Building2, LayoutGrid, Database}
