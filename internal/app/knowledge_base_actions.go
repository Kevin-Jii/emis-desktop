package app

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"emis-desktop/internal/api"
)

func (a *App) submitKnowledgeBase() {
	if a.knowledgeBaseFormKind == "node" {
		a.submitKnowledgeBaseNode()
		return
	}
	if a.adminLoading {
		return
	}
	code, name := strings.TrimSpace(a.knowledgeBaseCode), strings.TrimSpace(a.knowledgeBaseName)
	if a.adminEditingID > 0 && strings.TrimSpace(a.knowledgeBaseOriginalCode) != "" {
		code = strings.TrimSpace(a.knowledgeBaseOriginalCode)
	}
	if a.knowledgeBaseProjectID <= 0 || code == "" || name == "" {
		a.adminError = "知识库的编码和名称不能为空"
		return
	}
	orderNum := 0
	if strings.TrimSpace(a.knowledgeBaseOrder) != "" {
		parsed, err := strconv.Atoi(strings.TrimSpace(a.knowledgeBaseOrder))
		if err != nil || parsed < 0 {
			a.adminError = "排序必须是大于等于 0 的整数"
			return
		}
		orderNum = parsed
	}
	status := "0"
	if a.knowledgeBaseStatusForm == "停用" {
		status = "1"
	}
	input := api.KnowledgeBase{
		ID: a.adminEditingID, Code: code, Name: name, Description: strings.TrimSpace(a.knowledgeBaseDescription),
		OrderNum: orderNum, Status: status, Version: a.knowledgeBaseVersion,
	}
	if input.ID > 0 && input.Version <= 0 {
		a.adminError = "更新必须携带有效 version"
		return
	}
	id, token, projectID, path := a.adminEditingID, a.token, a.knowledgeBaseProjectID, a.activeMenu.Path
	a.adminLoadID++
	mutationID := a.adminLoadID
	a.adminLoading, a.adminError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var err error
		var saved api.KnowledgeBase
		if id > 0 {
			saved, err = a.api.UpdateKnowledgeBase(ctx, token, projectID, input)
		} else {
			saved, err = a.api.CreateKnowledgeBase(ctx, token, projectID, input)
		}
		a.post(func() {
			if mutationID != a.adminLoadID || path != a.activeMenu.Path || projectID != a.knowledgeBaseProjectID {
				return
			}
			a.adminLoading = false
			if err != nil {
				a.adminError = err.Error()
				return
			}
			a.knowledgeBaseFormOpen, a.knowledgeBaseLibraryFormOpen, a.knowledgeBaseOptionsOpen = false, false, false
			a.messageSuccess("知识库保存成功")
			if saved.ID > 0 {
				a.knowledgeBaseLibraryID = saved.ID
			}
			a.loadKnowledgeBaseAdmin()
		})
	})
}

func (a *App) submitKnowledgeBaseNode() {
	if a.adminLoading {
		return
	}
	code, name := strings.TrimSpace(a.knowledgeBaseCode), strings.TrimSpace(a.knowledgeBaseName)
	if a.adminEditingID > 0 && strings.TrimSpace(a.knowledgeBaseOriginalCode) != "" {
		code = strings.TrimSpace(a.knowledgeBaseOriginalCode)
	}
	if a.knowledgeBaseProjectID <= 0 || a.knowledgeBaseLibraryID <= 0 || code == "" || name == "" {
		a.adminError = "节点的编码和名称不能为空"
		return
	}
	orderNum, maxLength := 0, 0
	if strings.TrimSpace(a.knowledgeBaseOrder) != "" {
		parsed, err := strconv.Atoi(strings.TrimSpace(a.knowledgeBaseOrder))
		if err != nil || parsed < 0 {
			a.adminError = "排序必须是大于等于 0 的整数"
			return
		}
		orderNum = parsed
	}
	if strings.TrimSpace(a.knowledgeBaseMaxLength) != "" {
		parsed, err := strconv.Atoi(strings.TrimSpace(a.knowledgeBaseMaxLength))
		if err != nil || parsed < 0 {
			a.adminError = "长度必须是大于等于 0 的整数"
			return
		}
		maxLength = parsed
	}
	status := "0"
	if a.knowledgeBaseStatusForm == "停用" {
		status = "1"
	}
	valueType := knowledgeBaseValueTypeValue(a.knowledgeBaseValueTypeLabel)
	input := api.KnowledgeBaseNodeMutation{
		ParentID: a.knowledgeBaseParentID(), Identifier: strings.TrimSpace(a.knowledgeBaseIdentifier),
		Code: code, Name: name, BusinessDomain: strings.TrimSpace(a.knowledgeBaseBusinessDomain),
		MaxLength: maxLength, ValueType: valueType, DictionaryType: strings.TrimSpace(a.knowledgeBaseDictionaryType),
		OrderNum: orderNum, Status: status, Version: a.knowledgeBaseVersion,
	}
	if knowledgeBaseNodeSupportsOptions(valueType) && !a.knowledgeBaseOptionsTruncated {
		input.OptionsProvided, input.Options = true, append([]api.KnowledgeBaseNodeOption(nil), a.knowledgeBaseOptions...)
	}
	if a.adminEditingID > 0 && input.Version <= 0 {
		a.adminError = "更新必须携带有效 version"
		return
	}
	id, token, projectID, libraryID, path := a.adminEditingID, a.token, a.knowledgeBaseProjectID, a.knowledgeBaseLibraryID, a.activeMenu.Path
	a.adminLoadID++
	mutationID := a.adminLoadID
	a.adminLoading, a.adminError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var err error
		var saved api.KnowledgeBaseNode
		if id > 0 {
			saved, err = a.api.UpdateKnowledgeBaseNode(ctx, token, projectID, libraryID, id, input)
		} else {
			saved, err = a.api.CreateKnowledgeBaseNode(ctx, token, projectID, libraryID, input)
		}
		a.post(func() {
			if mutationID != a.adminLoadID || path != a.activeMenu.Path || projectID != a.knowledgeBaseProjectID || libraryID != a.knowledgeBaseLibraryID {
				return
			}
			a.adminLoading = false
			if err != nil {
				a.adminError = err.Error()
				return
			}
			a.knowledgeBaseFormOpen, a.knowledgeBaseOptionsOpen = false, false
			a.messageSuccess("知识库节点保存成功")
			if saved.ID > 0 {
				a.knowledgeBaseNodeID = saved.ID
			}
			a.loadKnowledgeBaseAdmin()
		})
	})
}

func (a *App) addKnowledgeBaseOption() {
	a.knowledgeBaseOptions = append(a.knowledgeBaseOptions, api.KnowledgeBaseNodeOption{OrderNum: len(a.knowledgeBaseOptions) + 1, Status: "0"})
}

func (a *App) removeKnowledgeBaseOption(index int) {
	if index < 0 || index >= len(a.knowledgeBaseOptions) {
		return
	}
	a.knowledgeBaseOptions = append(a.knowledgeBaseOptions[:index], a.knowledgeBaseOptions[index+1:]...)
}

func (a *App) saveKnowledgeBaseDepartmentGrants() {
	if a.adminLoading || a.knowledgeBaseProjectID <= 0 || a.knowledgeBaseDepartmentID <= 0 {
		return
	}
	ids := make([]int64, 0)
	for _, library := range a.knowledgeBaseWorkspace.Libraries {
		if a.knowledgeBaseGrantChecks[library.ID] {
			ids = append(ids, library.ID)
		}
	}
	token, projectID, departmentID, path := a.token, a.knowledgeBaseProjectID, a.knowledgeBaseDepartmentID, a.activeMenu.Path
	a.adminLoadID++
	mutationID := a.adminLoadID
	a.adminLoading, a.adminError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_, err := a.api.SetKnowledgeBaseDepartmentGrants(ctx, token, projectID, departmentID, ids)
		a.post(func() {
			if mutationID != a.adminLoadID || path != a.activeMenu.Path || projectID != a.knowledgeBaseProjectID || departmentID != a.knowledgeBaseDepartmentID {
				return
			}
			a.adminLoading = false
			if err != nil {
				a.adminError = err.Error()
				return
			}
			a.knowledgeBaseGrantedIDs = ids
			a.messageSuccess("部门授权保存成功")
			a.loadKnowledgeBaseAdmin()
		})
	})
}

func (a *App) importKnowledgeBase() {
	if a.adminLoading || a.files == nil {
		return
	}
	path, err := a.files.OpenExcel("导入知识库")
	if err != nil {
		a.adminError = err.Error()
		return
	}
	if strings.TrimSpace(path) == "" {
		return
	}
	a.importKnowledgeBaseFromPath(path)
}

func (a *App) importKnowledgeBaseFromPath(path string) {
	if a.adminLoading {
		return
	}
	if a.knowledgeBaseProjectID <= 0 {
		a.adminError = "请先选择项目"
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		a.adminError = "读取导入文件失败"
		return
	}
	token, projectID, libraryID, nodeID, menuPath := a.token, a.knowledgeBaseProjectID, a.knowledgeBaseLibraryID, a.knowledgeBaseNodeID, a.activeMenu.Path
	a.adminLoadID++
	mutationID := a.adminLoadID
	a.adminLoading, a.adminError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		result, err := a.api.ImportKnowledgeBase(ctx, token, projectID, libraryID, nodeID, filepath.Base(path), data)
		a.post(func() {
			if mutationID != a.adminLoadID || menuPath != a.activeMenu.Path || projectID != a.knowledgeBaseProjectID {
				return
			}
			a.adminLoading = false
			if err != nil {
				a.adminError = err.Error()
				return
			}
			if result.KnowledgeBaseID > 0 {
				a.knowledgeBaseLibraryID = result.KnowledgeBaseID
			}
			if result.NodeID > 0 {
				a.knowledgeBaseNodeID = result.NodeID
			}
			a.messageSuccess("知识库导入成功")
			a.loadKnowledgeBaseAdmin()
		})
	})
}

func (a *App) exportKnowledgeBase() {
	if a.adminLoading || a.files == nil {
		return
	}
	if a.knowledgeBaseLibraryID <= 0 {
		a.adminError = "请先选择知识库目录"
		return
	}
	name := "知识库-数据.xlsx"
	for _, library := range a.knowledgeBaseWorkspace.Libraries {
		if library.ID == a.knowledgeBaseLibraryID {
			name = library.Name + "-知识库.xlsx"
		}
	}
	path, err := a.files.SaveExcel("导出知识库", name)
	if err != nil {
		a.adminError = err.Error()
		return
	}
	if strings.TrimSpace(path) == "" {
		return
	}
	a.exportKnowledgeBaseToPath(path, false)
}

func (a *App) exportKnowledgeBaseNodeOptions() {
	if a.adminLoading || a.files == nil {
		return
	}
	if a.knowledgeBaseLibraryID <= 0 || a.knowledgeBaseNodeID <= 0 {
		a.adminError = "请先选择要导出选项的节点"
		return
	}
	name := "节点-选项.xlsx"
	for _, node := range a.knowledgeBaseNodes {
		if node.ID == a.knowledgeBaseNodeID {
			if !knowledgeBaseNodeSupportsOptions(node.ValueType) {
				a.adminError = "当前节点不支持选项导出"
				return
			}
			name = node.Name + "-选项.xlsx"
		}
	}
	path, err := a.files.SaveExcel("导出节点选项", name)
	if err != nil {
		a.adminError = err.Error()
		return
	}
	if strings.TrimSpace(path) == "" {
		return
	}
	a.exportKnowledgeBaseToPath(path, true)
}

func (a *App) exportKnowledgeBaseToPath(path string, optionsOnly bool) {
	if a.adminLoading {
		return
	}
	if a.knowledgeBaseProjectID <= 0 || a.knowledgeBaseLibraryID <= 0 {
		a.adminError = "请先选择项目和知识库"
		return
	}
	token, projectID, libraryID, nodeID, menuPath := a.token, a.knowledgeBaseProjectID, a.knowledgeBaseLibraryID, a.knowledgeBaseNodeID, a.activeMenu.Path
	a.adminLoadID++
	mutationID := a.adminLoadID
	a.adminLoading, a.adminError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		var err error
		var data []byte
		if optionsOnly {
			_, data, err = a.api.ExportKnowledgeBaseNodeOptions(ctx, token, projectID, libraryID, nodeID)
		} else {
			_, data, err = a.api.ExportKnowledgeBase(ctx, token, projectID, libraryID)
		}
		if err == nil {
			if !strings.EqualFold(filepath.Ext(path), ".xlsx") {
				path += ".xlsx"
			}
			err = os.WriteFile(path, data, 0o644)
		}
		a.post(func() {
			if mutationID != a.adminLoadID || menuPath != a.activeMenu.Path || projectID != a.knowledgeBaseProjectID {
				return
			}
			a.adminLoading = false
			if err != nil {
				a.adminError = err.Error()
				a.messageError("导出失败：" + err.Error())
				return
			}
			a.messageSuccess("导出成功")
		})
	})
}

func selectedKnowledgeBase(libraries []api.KnowledgeBase, id int64) *api.KnowledgeBase {
	for i := range libraries {
		if libraries[i].ID == id {
			return &libraries[i]
		}
	}
	return nil
}

func selectedKnowledgeBaseNode(nodes []api.KnowledgeBaseNode, id int64) *api.KnowledgeBaseNode {
	for i := range nodes {
		if nodes[i].ID == id {
			return &nodes[i]
		}
	}
	return nil
}
