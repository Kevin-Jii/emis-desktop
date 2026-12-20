package app

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"emis-desktop/internal/api"
)

func (a *App) loadAdminResource(resource string) {
	a.adminLoadID++
	loadID := a.adminLoadID
	a.adminLoading, a.adminError = true, ""
	token := a.token
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		resources, err := a.api.AdminResources(ctx, token)
		var rows api.AdminRows
		var projects []api.Project
		if err == nil {
			projectID := int64(0)
			if resource == "configs" || resource == "files" {
				projectID = a.currentProjectID()
			}
			rows, err = a.api.AdminRows(ctx, token, resource, projectID)
		}
		if err == nil && resource == "campuses" {
			projects, err = a.api.Projects(ctx, token)
		}
		var campuses []api.Campus
		var campusesLoaded bool
		if err == nil && resource == "campuses" {
			campuses, campusesLoaded = a.fetchCampusDirectory(ctx, token)
		}
		a.post(func() {
			if loadID != a.adminLoadID || a.activeMenu.Path != pathForAdminResource(resource) {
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
			a.adminRows, a.adminTotal = rows.Rows, rows.Total
			if resource == "campuses" {
				a.projects = projects
				a.applyCampusDirectory(campuses, campusesLoaded)
			}
		})
	})
}

func pathForAdminResource(resource string) string {
	if resource == "dictionary-items" {
		return "/dictionaries"
	}
	return "/" + resource
}

func (a *App) loadUsersAdmin() {
	a.adminLoadID++
	loadID := a.adminLoadID
	a.adminLoading, a.adminError = true, ""
	token, selectedID := a.token, a.userProjectID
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
		var options api.UserAdminOptions
		if err == nil && selectedID > 0 {
			rows, err = a.api.AdminRows(ctx, token, "users", selectedID)
		}
		if err == nil && selectedID > 0 {
			options, err = a.api.UserAdminOptions(ctx, token, selectedID)
		}
		var campuses []api.Campus
		var campusesLoaded bool
		if err == nil {
			campuses, campusesLoaded = a.fetchCampusDirectory(ctx, token)
		}
		a.post(func() {
			if loadID != a.adminLoadID || a.activeMenu.Path != "/users" || (a.userProjectID > 0 && selectedID != a.userProjectID) {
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
			a.applyCampusDirectory(campuses, campusesLoaded)
			a.projects, a.userProjectID, a.userOptions = projects, selectedID, options
			a.userProjectSelection = a.projectLabel(selectedID)
			a.adminRows, a.adminTotal = rows.Rows, rows.Total
		})
	})
}

func (a *App) loadMedicationsAdmin() {
	a.adminLoadID++
	loadID := a.adminLoadID
	a.adminLoading, a.adminError = true, ""
	token := a.token
	projectID := a.medicationProjectID
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		resources, err := a.api.AdminResources(ctx, token)
		var projects []api.Project
		var rows api.AdminRows
		if err == nil {
			projects, err = a.api.Projects(ctx, token)
		}
		selectedID := projectID
		if err == nil && selectedID <= 0 && len(projects) > 0 {
			selectedID = projects[0].ID
		}
		if err == nil && selectedID > 0 {
			rows, err = a.api.AdminRows(ctx, token, "medications", selectedID)
		}
		a.post(func() {
			if loadID != a.adminLoadID || a.activeMenu.Path != "/medications" || (a.medicationProjectID > 0 && selectedID != a.medicationProjectID) {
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
			a.projects, a.medicationProjectID, a.adminRows, a.adminTotal = projects, selectedID, rows.Rows, rows.Total
			a.medicationProjectSelection = a.projectLabel(selectedID)
		})
	})
}

func (a *App) selectMedicationProject(id int64) {
	if id <= 0 || id == a.medicationProjectID {
		return
	}
	a.medicationProjectID = id
	a.medicationFormOpen, a.deleteConfirmOpen = false, false
	a.adminPage, a.adminSearch, a.adminError = 0, "", ""
	a.loadMedicationsAdmin()
}

func (a *App) openMedicationForm(row map[string]any) {
	a.medicationFormOpen, a.adminEditingID = true, 0
	a.medicationCode, a.medicationOriginalCode, a.medicationName, a.medicationGenericName, a.medicationPinyin = "", "", "", "", ""
	a.medicationSpecification, a.medicationDosageForm, a.medicationUnit = "", "", ""
	a.medicationManufacturer, a.medicationApprovalNumber, a.medicationCategory = "", "", ""
	a.medicationStatus, a.medicationRemark, a.adminError = "正常", "", ""
	if row == nil {
		return
	}
	a.adminEditingID = adminInt64(row["medication_id"])
	a.medicationCode, a.medicationName = adminString(row["drug_code"]), adminString(row["drug_name"])
	a.medicationOriginalCode = a.medicationCode
	a.medicationGenericName, a.medicationPinyin = adminString(row["generic_name"]), adminString(row["pinyin_code"])
	a.medicationSpecification, a.medicationDosageForm = adminString(row["specification"]), adminString(row["dosage_form"])
	a.medicationUnit, a.medicationManufacturer = adminString(row["unit"]), adminString(row["manufacturer"])
	a.medicationApprovalNumber, a.medicationCategory = adminString(row["approval_number"]), adminString(row["category"])
	a.medicationStatus = dictionaryStatusLabel(row["status"])
	a.medicationRemark = adminString(row["remark"])
}

func (a *App) submitMedication() {
	if a.adminLoading {
		return
	}
	code, name := strings.TrimSpace(a.medicationCode), strings.TrimSpace(a.medicationName)
	if a.adminEditingID > 0 && strings.TrimSpace(a.medicationOriginalCode) != "" {
		code = strings.TrimSpace(a.medicationOriginalCode)
	}
	if a.medicationProjectID <= 0 || code == "" || name == "" {
		a.adminError = "项目、药品编码和药品名称不能为空"
		return
	}
	status := "0"
	if a.medicationStatus == "停用" {
		status = "1"
	}
	values := map[string]string{
		"projectId":      strconv.FormatInt(a.medicationProjectID, 10),
		"drugCode":       code,
		"drugName":       name,
		"genericName":    strings.TrimSpace(a.medicationGenericName),
		"pinyinCode":     strings.TrimSpace(a.medicationPinyin),
		"specification":  strings.TrimSpace(a.medicationSpecification),
		"dosageForm":     strings.TrimSpace(a.medicationDosageForm),
		"unit":           strings.TrimSpace(a.medicationUnit),
		"manufacturer":   strings.TrimSpace(a.medicationManufacturer),
		"approvalNumber": strings.TrimSpace(a.medicationApprovalNumber),
		"category":       strings.TrimSpace(a.medicationCategory),
		"status":         status,
		"remark":         strings.TrimSpace(a.medicationRemark),
	}
	id, token, projectID := a.adminEditingID, a.token, a.medicationProjectID
	a.adminLoadID++
	mutationID, path := a.adminLoadID, a.activeMenu.Path
	a.adminLoading, a.adminError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var err error
		if id > 0 {
			err = a.api.UpdateAdminRow(ctx, token, "medications", id, values)
		} else {
			err = a.api.CreateAdminRow(ctx, token, "medications", values)
		}
		a.post(func() {
			if mutationID != a.adminLoadID || path != a.activeMenu.Path || projectID != a.medicationProjectID {
				return
			}
			a.adminLoading = false
			if err != nil {
				a.adminError = err.Error()
				return
			}
			a.medicationFormOpen = false
			a.messageSuccess("药品保存成功")
			a.loadMedicationsAdmin()
		})
	})
}

func (a *App) openCampusForm(row map[string]any) {
	a.adminEditingID, a.campusFormOpen = 0, true
	a.campusName, a.campusDescription, a.campusEnabled = "", "", true
	a.campusProjectIDs = map[int64]bool{}
	if row != nil {
		a.adminEditingID = adminInt64(row["campus_id"])
		a.campusName, a.campusDescription = adminString(row["name"]), adminString(row["description"])
		a.campusEnabled = adminBool(row["enabled"])
		for _, item := range strings.Split(adminString(row["project_ids"]), ",") {
			if id, err := strconv.ParseInt(strings.TrimSpace(item), 10, 64); err == nil {
				a.campusProjectIDs[id] = true
			}
		}
	}
	a.campusProjectChecks = make([]bool, len(a.projects))
	for index, project := range a.projects {
		a.campusProjectChecks[index] = a.campusProjectIDs[project.ID]
	}
}

func (a *App) submitCampus() {
	if a.adminLoading {
		return
	}
	if strings.TrimSpace(a.campusName) == "" {
		a.adminError = "院区名称不能为空"
		return
	}
	ids := make([]string, 0)
	for index, project := range a.projects {
		if index < len(a.campusProjectChecks) && a.campusProjectChecks[index] {
			ids = append(ids, strconv.FormatInt(project.ID, 10))
		}
	}
	values := map[string]string{"name": a.campusName, "description": a.campusDescription, "enabled": strconv.FormatBool(a.campusEnabled), "projectIds": strings.Join(ids, ",")}
	id, token := a.adminEditingID, a.token
	a.adminLoading, a.adminError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var err error
		if id > 0 {
			err = a.api.UpdateAdminRow(ctx, token, "campuses", id, values)
		} else {
			err = a.api.CreateAdminRow(ctx, token, "campuses", values)
		}
		a.post(func() {
			a.adminLoading = false
			if err != nil {
				a.adminError = err.Error()
				return
			}
			a.campusFormOpen = false
			a.messageSuccess("院区保存成功")
			a.loadAdminResource("campuses")
		})
	})
}

func (a *App) openDictionaryForm(resource string, row map[string]any) {
	a.dictionaryResource, a.dictionaryFormOpen, a.adminEditingID = resource, true, 0
	a.dictionaryName, a.dictionaryType, a.dictionaryOriginalType, a.dictionaryStatus = "", "", "", "正常"
	a.dictionaryRemark, a.dictionarySort, a.dictionaryLabel, a.dictionaryValue = "", "0", "", ""
	if resource == "dictionary-items" {
		a.dictionaryType = a.dictionarySelectedType
	}
	if row == nil {
		return
	}
	if resource == "dictionaries" {
		a.adminEditingID, a.dictionaryName, a.dictionaryType = adminInt64(row["dict_id"]), adminString(row["dict_name"]), adminString(row["dict_type"])
	} else {
		a.adminEditingID = adminInt64(row["dict_code"])
		a.dictionarySort, a.dictionaryLabel = adminString(row["dict_sort"]), adminString(row["dict_label"])
		a.dictionaryValue, a.dictionaryType = adminString(row["dict_value"]), adminString(row["dict_type"])
	}
	a.dictionaryOriginalType = a.dictionaryType
	a.dictionaryStatus = dictionaryStatusLabel(row["status"])
	a.dictionaryRemark = adminString(row["remark"])
}

func (a *App) submitDictionary() {
	resource := a.dictionaryResource
	if a.adminLoading {
		return
	}
	path := a.activeMenu.Path
	status := "0"
	if a.dictionaryStatus == "停用" {
		status = "1"
	}
	dictType := strings.TrimSpace(a.dictionaryType)
	if a.adminEditingID > 0 && strings.TrimSpace(a.dictionaryOriginalType) != "" {
		dictType = strings.TrimSpace(a.dictionaryOriginalType)
	}
	values := map[string]string{"dictType": dictType, "status": status, "remark": a.dictionaryRemark, "projectId": strconv.FormatInt(a.currentProjectID(), 10)}
	if resource == "dictionaries" {
		if strings.TrimSpace(a.dictionaryName) == "" || values["dictType"] == "" {
			a.adminError = "字典名称和字典类型不能为空"
			return
		}
		values["dictName"] = a.dictionaryName
	} else {
		if strings.TrimSpace(a.dictionaryLabel) == "" || strings.TrimSpace(a.dictionaryValue) == "" || values["dictType"] == "" {
			a.adminError = "标签、值和字典类型不能为空"
			return
		}
		values["dictSort"], values["dictLabel"], values["dictValue"] = a.dictionarySort, a.dictionaryLabel, a.dictionaryValue
	}
	id, token := a.adminEditingID, a.token
	a.adminLoading, a.adminError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var err error
		if id > 0 {
			err = a.api.UpdateAdminRow(ctx, token, resource, id, values)
		} else {
			err = a.api.CreateAdminRow(ctx, token, resource, values)
		}
		a.post(func() {
			a.adminLoading = false
			if path != a.activeMenu.Path {
				return
			}
			if err != nil {
				a.adminError = err.Error()
				return
			}
			a.dictionaryFormOpen = false
			a.messageSuccess("字典保存成功")
			if resource == "dictionaries" {
				// 新增/编辑后选中该字典，左侧刷新并联动右侧数据。
				a.dictionarySelectedID = id
				a.dictionarySelectedName, a.dictionarySelectedType = values["dictName"], values["dictType"]
				a.loadDictionariesAdmin()
			} else {
				a.loadDictionaryItemsAdmin()
			}
		})
	})
}

func adminBool(value any) bool {
	text := strings.ToLower(strings.TrimSpace(strings.TrimSuffix(fmt.Sprint(value), ".0")))
	return text == "1" || text == "true"
}

func dictionaryStatusLabel(value any) string {
	if strings.TrimSpace(strings.TrimSuffix(fmt.Sprint(value), ".0")) == "1" {
		return "停用"
	}
	return "正常"
}

func (a *App) openConfigForm(row map[string]any) {
	a.adminFormOpen, a.adminEditingID = true, 0
	a.configName, a.configKey, a.configOriginalKey, a.configValue, a.configType, a.configRemark = "", "", "", "", "Y", ""
	if row == nil {
		return
	}
	a.adminEditingID = adminInt64(row["config_id"])
	a.configName, a.configKey, a.configValue = adminString(row["config_name"]), adminString(row["config_key"]), adminString(row["config_value"])
	a.configOriginalKey = a.configKey
	a.configType, a.configRemark = adminString(row["config_type"]), adminString(row["remark"])
}

func (a *App) submitConfig() {
	if a.adminLoading {
		return
	}
	configKey := strings.TrimSpace(a.configKey)
	if a.adminEditingID > 0 && strings.TrimSpace(a.configOriginalKey) != "" {
		configKey = strings.TrimSpace(a.configOriginalKey)
	}
	if strings.TrimSpace(a.configName) == "" || configKey == "" {
		a.adminError = "配置名称和参数键不能为空"
		return
	}
	values := map[string]string{"configName": a.configName, "configKey": configKey, "configValue": a.configValue, "configType": a.configType, "remark": a.configRemark, "projectId": strconv.FormatInt(a.currentProjectID(), 10)}
	id, token := a.adminEditingID, a.token
	a.adminLoading, a.adminError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var err error
		if id > 0 {
			err = a.api.UpdateAdminRow(ctx, token, "configs", id, values)
		} else {
			err = a.api.CreateAdminRow(ctx, token, "configs", values)
		}
		a.post(func() {
			a.adminLoading = false
			if err != nil {
				a.adminError = err.Error()
				return
			}
			a.adminFormOpen = false
			a.messageSuccess("保存成功")
			a.loadAdminResource("configs")
		})
	})
}

func adminString(value any) string {
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}
func adminInt64(value any) int64 {
	parsed, _ := strconv.ParseInt(strings.TrimSuffix(fmt.Sprint(value), ".0"), 10, 64)
	return parsed
}
