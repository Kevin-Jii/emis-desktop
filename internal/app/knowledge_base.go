package app

import (
	"context"
	"strconv"
	"strings"
	"time"

	"emis-desktop/internal/api"
)

type knowledgeBaseTreeNode struct {
	Node  api.KnowledgeBaseNode
	Depth int
}

const knowledgeBaseInlineOptionLimit = 200

func knowledgeBaseOptionsExceedLimit(node api.KnowledgeBaseNode) bool {
	count := node.OptionCount
	if count < len(node.Options) {
		count = len(node.Options)
	}
	return node.OptionsTruncated || count > knowledgeBaseInlineOptionLimit
}

func knowledgeBaseNodeSupportsOptions(valueType string) bool {
	switch strings.TrimSpace(valueType) {
	case "list", "single", "multiple":
		return true
	default:
		return false
	}
}

func knowledgeBaseValueTypeLabel(valueType string) string {
	switch strings.TrimSpace(valueType) {
	case "text":
		return "文本"
	case "date":
		return "日期"
	case "time":
		return "时间"
	case "number":
		return "数值"
	case "list":
		return "列表"
	case "single":
		return "单选框"
	case "multiple":
		return "复选框"
	case "system_dictionary":
		return "系统字典"
	default:
		return valueType
	}
}

func knowledgeBaseValueTypeValue(label string) string {
	switch label {
	case "文本":
		return "text"
	case "日期":
		return "date"
	case "时间":
		return "time"
	case "数值":
		return "number"
	case "列表":
		return "list"
	case "单选框":
		return "single"
	case "复选框":
		return "multiple"
	case "系统字典":
		return "system_dictionary"
	default:
		return "text"
	}
}

func knowledgeBaseValueTypeLabels() []string {
	return []string{"文本", "日期", "时间", "数值", "列表", "单选框", "复选框", "系统字典"}
}

func knowledgeBaseNodeTree(nodes []api.KnowledgeBaseNode) []knowledgeBaseTreeNode {
	byParent := make(map[int64][]api.KnowledgeBaseNode)
	known := make(map[int64]bool, len(nodes))
	for _, node := range nodes {
		known[node.ID] = true
	}
	for _, node := range nodes {
		parentID := node.ParentID
		if parentID == node.ID || (parentID > 0 && !known[parentID]) {
			parentID = 0
		}
		byParent[parentID] = append(byParent[parentID], node)
	}
	var walk func(int64, int)
	out := make([]knowledgeBaseTreeNode, 0, len(nodes))
	walk = func(parentID int64, depth int) {
		children := byParent[parentID]
		for i := 0; i < len(children); i++ {
			for j := i + 1; j < len(children); j++ {
				if children[j].OrderNum < children[i].OrderNum || (children[j].OrderNum == children[i].OrderNum && children[j].ID < children[i].ID) {
					children[i], children[j] = children[j], children[i]
				}
			}
		}
		for _, node := range children {
			out = append(out, knowledgeBaseTreeNode{Node: node, Depth: depth})
			walk(node.ID, depth+1)
		}
	}
	walk(0, 0)
	return out
}

func knowledgeBaseNodeHasChildren(nodes []api.KnowledgeBaseNode) map[int64]bool {
	known := make(map[int64]bool, len(nodes))
	for _, node := range nodes {
		known[node.ID] = true
	}
	has := make(map[int64]bool)
	for _, node := range nodes {
		parentID := node.ParentID
		if parentID == node.ID || (parentID > 0 && !known[parentID]) {
			continue
		}
		if parentID > 0 {
			has[parentID] = true
		}
	}
	return has
}

func knowledgeBaseVisibleTree(nodes []api.KnowledgeBaseNode, collapsed map[int64]bool) []knowledgeBaseTreeNode {
	byParent := make(map[int64][]api.KnowledgeBaseNode)
	known := make(map[int64]bool, len(nodes))
	for _, node := range nodes {
		known[node.ID] = true
	}
	for _, node := range nodes {
		parentID := node.ParentID
		if parentID == node.ID || (parentID > 0 && !known[parentID]) {
			parentID = 0
		}
		byParent[parentID] = append(byParent[parentID], node)
	}
	var walk func(int64, int)
	out := make([]knowledgeBaseTreeNode, 0, len(nodes))
	walk = func(parentID int64, depth int) {
		children := byParent[parentID]
		for i := 0; i < len(children); i++ {
			for j := i + 1; j < len(children); j++ {
				if children[j].OrderNum < children[i].OrderNum || (children[j].OrderNum == children[i].OrderNum && children[j].ID < children[i].ID) {
					children[i], children[j] = children[j], children[i]
				}
			}
		}
		for _, node := range children {
			out = append(out, knowledgeBaseTreeNode{Node: node, Depth: depth})
			if collapsed[node.ID] {
				continue
			}
			walk(node.ID, depth+1)
		}
	}
	walk(0, 0)
	return out
}

func (a *App) loadKnowledgeBaseAdmin() {
	a.adminLoadID++
	loadID := a.adminLoadID
	a.adminLoading, a.adminError = true, ""
	token, path := a.token, a.activeMenu.Path
	projectID := a.knowledgeBaseProjectID
	departmentID := a.knowledgeBaseDepartmentID
	libraryID := a.knowledgeBaseLibraryID
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		projects, err := a.api.Projects(ctx, token)
		selectedID := projectID
		if err == nil && selectedID <= 0 && len(projects) > 0 {
			selectedID = projects[0].ID
		}
		var workspace api.KnowledgeBaseWorkspace
		if err == nil && selectedID > 0 {
			workspace, err = a.api.KnowledgeBaseWorkspace(ctx, token, selectedID, departmentID)
		}
		selectedLibraryID := libraryID
		if err == nil && selectedID > 0 && selectedLibraryID <= 0 && len(workspace.Libraries) > 0 {
			selectedLibraryID = workspace.Libraries[0].ID
		}
		var nodes api.KnowledgeBaseNodes
		if err == nil && selectedID > 0 && selectedLibraryID > 0 {
			nodes, err = a.api.ListKnowledgeBaseNodes(ctx, token, selectedID, selectedLibraryID)
		}
		var grants api.KnowledgeBaseDepartmentGrants
		if err == nil && selectedID > 0 && departmentID > 0 {
			grants, err = a.api.KnowledgeBaseDepartmentGrants(ctx, token, selectedID, departmentID)
		}
		a.post(func() {
			if loadID != a.adminLoadID || a.activeMenu.Path != path || (a.knowledgeBaseProjectID > 0 && selectedID != a.knowledgeBaseProjectID) {
				return
			}
			a.adminLoading = false
			if err != nil {
				a.adminError = err.Error()
				return
			}
			a.projects = projects
			a.knowledgeBaseProjectID = selectedID
			a.knowledgeBaseProjectSelection = a.projectLabel(selectedID)
			a.knowledgeBaseWorkspace = workspace
			a.knowledgeBasePermissions = workspace.Permissions
			if a.knowledgeBaseDepartmentID <= 0 && len(workspace.Departments) > 0 {
				a.knowledgeBaseDepartmentID = workspace.Departments[0].ID
				a.knowledgeBaseDepartmentSelection = workspace.Departments[0].Name
			}
			if grants.DepartmentID > 0 {
				a.knowledgeBaseGrantedIDs = append([]int64(nil), grants.KnowledgeBaseIDs...)
				a.syncKnowledgeBaseGrantChecks()
			} else if a.knowledgeBaseDepartmentID > 0 && departmentID == 0 {
				a.loadKnowledgeBaseAdmin()
				return
			}
			a.knowledgeBaseLibraryID = selectedLibraryID
			a.knowledgeBaseLibrarySelection = a.knowledgeBaseLibraryLabel(selectedLibraryID)
			a.knowledgeBaseNodes = nodes.Nodes
			if a.knowledgeBaseNodeID > 0 {
				found := false
				for _, node := range nodes.Nodes {
					if node.ID == a.knowledgeBaseNodeID {
						found = true
						break
					}
				}
				if !found {
					a.knowledgeBaseNodeID = 0
				}
			}
			if a.knowledgeBaseNodeID == 0 && len(nodes.Nodes) > 0 {
				a.knowledgeBaseNodeID = nodes.Nodes[0].ID
			}
			a.syncKnowledgeBaseEditorAfterLoad()
		})
	})
}

func (a *App) selectKnowledgeBaseProject(id int64) {
	if id <= 0 || id == a.knowledgeBaseProjectID {
		return
	}
	a.knowledgeBaseProjectID = id
	a.knowledgeBaseLibraryID, a.knowledgeBaseNodeID, a.knowledgeBaseDepartmentID = 0, 0, 0
	a.knowledgeBaseFormOpen, a.knowledgeBaseLibraryFormOpen, a.knowledgeBaseOptionsOpen, a.deleteConfirmOpen = false, false, false, false
	a.knowledgeBaseCollapsed = map[int64]bool{}
	a.knowledgeBaseLibrarySelection = ""
	a.knowledgeBaseWorkspace = api.KnowledgeBaseWorkspace{}
	a.knowledgeBaseNodes = nil
	a.knowledgeBaseGrantedIDs = nil
	a.adminError = ""
	a.loadKnowledgeBaseAdmin()
}

func (a *App) knowledgeBaseLibraryLabel(id int64) string {
	for _, library := range a.knowledgeBaseWorkspace.Libraries {
		if library.ID == id {
			return library.Name + "（" + library.Code + "）"
		}
	}
	return ""
}

func (a *App) selectKnowledgeBaseLibrary(id int64) {
	if id <= 0 || id == a.knowledgeBaseLibraryID {
		return
	}
	a.knowledgeBaseLibraryID, a.knowledgeBaseNodeID = id, 0
	a.knowledgeBaseFormOpen, a.knowledgeBaseLibraryFormOpen, a.knowledgeBaseOptionsOpen, a.deleteConfirmOpen = false, false, false, false
	a.knowledgeBaseCollapsed = map[int64]bool{}
	a.knowledgeBaseLibrarySelection = a.knowledgeBaseLibraryLabel(id)
	a.loadKnowledgeBaseAdmin()
}

func (a *App) selectKnowledgeBaseNode(id int64) {
	if id <= 0 {
		return
	}
	if a.knowledgeBaseFormOpen && a.knowledgeBaseFormKind == "node" && a.adminEditingID == id {
		a.knowledgeBaseNodeID = id
		return
	}
	for _, node := range a.knowledgeBaseNodes {
		if node.ID == id {
			item := node
			a.knowledgeBaseNodeID = id
			a.openKnowledgeBaseNodeForm(&item, item.ParentID)
			return
		}
	}
}

func (a *App) closeKnowledgeBaseNodeForm() {
	a.knowledgeBaseFormOpen = false
	a.knowledgeBaseOptionsOpen = false
}

func (a *App) toggleKnowledgeBaseNodeCollapsed(id int64) {
	if id <= 0 {
		return
	}
	if a.knowledgeBaseCollapsed == nil {
		a.knowledgeBaseCollapsed = map[int64]bool{}
	}
	a.knowledgeBaseCollapsed[id] = !a.knowledgeBaseCollapsed[id]
}

func (a *App) cancelKnowledgeBaseForm() {
	a.adminError = ""
	a.closeKnowledgeBaseNodeForm()
}

func (a *App) cancelKnowledgeBaseLibraryForm() {
	a.adminError = ""
	a.knowledgeBaseLibraryFormOpen = false
}

func (a *App) syncKnowledgeBaseEditorAfterLoad() {
	if a.knowledgeBaseView == "permissions" {
		a.closeKnowledgeBaseNodeForm()
		a.knowledgeBaseLibraryFormOpen = false
		return
	}
	if a.knowledgeBaseFormOpen && a.knowledgeBaseFormKind == "node" && a.adminEditingID > 0 {
		if _, ok := a.selectedKnowledgeBaseNode(); !ok {
			a.closeKnowledgeBaseNodeForm()
		}
	}
}

func (a *App) selectKnowledgeBaseDepartment(id int64) {
	if id <= 0 || id == a.knowledgeBaseDepartmentID {
		return
	}
	a.knowledgeBaseDepartmentID = id
	for _, department := range a.knowledgeBaseWorkspace.Departments {
		if department.ID == id {
			a.knowledgeBaseDepartmentSelection = department.Name
		}
	}
	a.loadKnowledgeBaseAdmin()
}

func (a *App) syncKnowledgeBaseGrantChecks() {
	granted := map[int64]bool{}
	for _, id := range a.knowledgeBaseGrantedIDs {
		granted[id] = true
	}
	a.knowledgeBaseGrantChecks = make(map[int64]bool, len(a.knowledgeBaseWorkspace.Libraries))
	for _, library := range a.knowledgeBaseWorkspace.Libraries {
		a.knowledgeBaseGrantChecks[library.ID] = granted[library.ID]
	}
}

func (a *App) openKnowledgeBaseLibraryForm(library *api.KnowledgeBase) {
	a.closeKnowledgeBaseNodeForm()
	a.knowledgeBaseLibraryFormOpen, a.knowledgeBaseFormKind, a.adminEditingID, a.knowledgeBaseVersion = true, "library", 0, 0
	a.knowledgeBaseCode, a.knowledgeBaseOriginalCode, a.knowledgeBaseName, a.knowledgeBaseDescription = "", "", "", ""
	a.knowledgeBaseOrder, a.knowledgeBaseStatusForm, a.adminError = "0", "正常", ""
	a.knowledgeBaseOptions, a.knowledgeBaseOptionsTruncated = nil, false
	if library == nil {
		return
	}
	a.adminEditingID = library.ID
	a.knowledgeBaseVersion = library.Version
	a.knowledgeBaseCode, a.knowledgeBaseName, a.knowledgeBaseDescription = library.Code, library.Name, library.Description
	a.knowledgeBaseOriginalCode = library.Code
	a.knowledgeBaseOrder = strconv.Itoa(library.OrderNum)
	a.knowledgeBaseStatusForm = dictionaryStatusLabel(library.Status)
}

func (a *App) openKnowledgeBaseNodeForm(node *api.KnowledgeBaseNode, parentID int64) {
	a.knowledgeBaseFormOpen, a.knowledgeBaseLibraryFormOpen, a.knowledgeBaseFormKind, a.adminEditingID, a.knowledgeBaseVersion = true, false, "node", 0, 0
	a.knowledgeBaseOptionsOpen = false
	a.knowledgeBaseCode, a.knowledgeBaseOriginalCode, a.knowledgeBaseName, a.knowledgeBaseIdentifier = "", "", "", ""
	a.knowledgeBaseBusinessDomain, a.knowledgeBaseDictionaryType = "", ""
	a.knowledgeBaseMaxLength, a.knowledgeBaseOrder = "0", "0"
	a.knowledgeBaseValueTypeLabel, a.knowledgeBaseStatusForm = "文本", "正常"
	a.knowledgeBaseParentLabel, a.knowledgeBaseOptions, a.knowledgeBaseOptionsTruncated, a.adminError = "无上级节点", nil, false, ""
	if parentID > 0 {
		a.knowledgeBaseParentLabel = knowledgeBaseParentLabel(a.knowledgeBaseNodes, parentID)
	}
	if node == nil {
		return
	}
	a.adminEditingID = node.ID
	a.knowledgeBaseNodeID = node.ID
	a.knowledgeBaseVersion = node.Version
	a.knowledgeBaseCode, a.knowledgeBaseName = node.Code, node.Name
	a.knowledgeBaseOriginalCode = node.Code
	a.knowledgeBaseIdentifier, a.knowledgeBaseBusinessDomain = node.Identifier, node.BusinessDomain
	a.knowledgeBaseDictionaryType = node.DictionaryType
	a.knowledgeBaseMaxLength = strconv.Itoa(node.MaxLength)
	a.knowledgeBaseOrder = strconv.Itoa(node.OrderNum)
	a.knowledgeBaseValueTypeLabel = knowledgeBaseValueTypeLabel(node.ValueType)
	a.knowledgeBaseStatusForm = dictionaryStatusLabel(node.Status)
	a.knowledgeBaseParentLabel = knowledgeBaseParentLabel(a.knowledgeBaseNodes, node.ParentID)
	a.knowledgeBaseOptionsTruncated = knowledgeBaseOptionsExceedLimit(*node)
	if a.knowledgeBaseOptionsTruncated {
		a.knowledgeBaseOptions = nil
	} else {
		a.knowledgeBaseOptions = append([]api.KnowledgeBaseNodeOption(nil), node.Options...)
	}
	a.knowledgeBaseOptionsOpen = knowledgeBaseNodeSupportsOptions(node.ValueType)
}

func (a *App) selectedKnowledgeBaseLibrary() (api.KnowledgeBase, bool) {
	for _, library := range a.knowledgeBaseWorkspace.Libraries {
		if library.ID == a.knowledgeBaseLibraryID {
			return library, true
		}
	}
	return api.KnowledgeBase{}, false
}

func (a *App) selectedKnowledgeBaseNode() (api.KnowledgeBaseNode, bool) {
	for _, node := range a.knowledgeBaseNodes {
		if node.ID == a.knowledgeBaseNodeID {
			return node, true
		}
	}
	return api.KnowledgeBaseNode{}, false
}

func (a *App) knowledgeBaseDictionaryTypeLabels() []string {
	labels := append([]string(nil), a.knowledgeBaseWorkspace.DictionaryTypes...)
	current := strings.TrimSpace(a.knowledgeBaseDictionaryType)
	if current != "" {
		found := false
		for _, item := range labels {
			if item == current {
				found = true
				break
			}
		}
		if !found {
			labels = append([]string{current}, labels...)
		}
	}
	return labels
}

func knowledgeBaseParentLabel(nodes []api.KnowledgeBaseNode, parentID int64) string {
	if parentID <= 0 {
		return "无上级节点"
	}
	for _, node := range knowledgeBaseNodeTree(nodes) {
		if node.Node.ID == parentID {
			return strings.Repeat("　", node.Depth) + node.Node.Name + "（" + node.Node.Code + "）"
		}
	}
	return "无上级节点"
}

func (a *App) knowledgeBaseParentID() int64 {
	if a.knowledgeBaseParentLabel == "无上级节点" {
		return 0
	}
	for _, node := range a.knowledgeBaseNodes {
		if strings.HasSuffix(a.knowledgeBaseParentLabel, node.Name+"（"+node.Code+"）") && node.ID != a.adminEditingID {
			return node.ID
		}
	}
	return 0
}
