package app

import (
	"context"
	"net/url"
	"strings"
	"time"

	"emis-desktop/internal/api"
)

func (a *App) loadProjectsAdmin() {
	a.adminLoadID++
	loadID := a.adminLoadID
	a.adminLoading, a.adminError = true, ""
	token := a.token
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		resources, err := a.api.AdminResources(ctx, token)
		var projects []api.Project
		if err == nil {
			projects, err = a.api.Projects(ctx, token)
		}
		a.post(func() {
			if loadID != a.adminLoadID || a.activeMenu.Path != "/projects" {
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
			a.projects, a.adminTotal = projects, len(projects)
		})
	})
}

func (a *App) openProjectForm(project *api.Project) {
	a.projectFormOpen, a.projectEditingID = true, 0
	a.projectName, a.projectDescription, a.projectBaseURL, a.projectEnabled = "", "", "", true
	if project == nil {
		return
	}
	a.projectEditingID, a.projectName, a.projectDescription, a.projectBaseURL, a.projectEnabled = project.ID, project.Name, project.Description, project.BaseURL, project.Enabled
}

func (a *App) submitProject() {
	if a.adminLoading {
		return
	}
	if strings.TrimSpace(a.projectName) == "" {
		a.adminError = "项目名称不能为空"
		return
	}
	address := strings.TrimSpace(a.projectBaseURL)
	if address != "" {
		parsed, err := url.ParseRequestURI(address)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			a.adminError = "访问地址必须是有效的 HTTP(S) URL"
			return
		}
	}
	project := api.Project{ID: a.projectEditingID, Name: a.projectName, Description: a.projectDescription, BaseURL: address, Enabled: a.projectEnabled}
	token := a.token
	a.adminLoading, a.adminError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var err error
		if project.ID > 0 {
			err = a.api.UpdateProject(ctx, token, project)
		} else {
			_, err = a.api.CreateProject(ctx, token, project)
		}
		a.post(func() {
			a.adminLoading = false
			if err != nil {
				a.adminError = err.Error()
				return
			}
			a.projectFormOpen = false
			a.messageSuccess("项目保存成功")
			a.loadProjectsAdmin()
		})
	})
}

func (a *App) requestDelete(resource string, id int64, label string) {
	a.requestDeleteVersion(resource, id, 0, label)
}

func (a *App) requestDeleteVersion(resource string, id, version int64, label string) {
	a.deleteResource, a.deleteID, a.deleteVersion, a.deleteLabel, a.deleteConfirmOpen = resource, id, version, label, true
}

func (a *App) confirmDelete() {
	if a.adminLoading || a.deleteID <= 0 {
		return
	}
	resource, id, token := a.deleteResource, a.deleteID, a.token
	projectID := int64(0)
	if resource == "users" {
		projectID = a.userProjectID
	} else if resource == "departments" {
		projectID = a.departmentProjectID
	} else if resource == "roles" {
		projectID = a.roleProjectID
	} else if resource == "medications" {
		projectID = a.medicationProjectID
	} else if resource == "surgery-dictionary" || resource == "disease-dictionary" {
		projectID = a.knowledgeDictionaryProjectID
	} else if resource == "knowledge-base-library" || resource == "knowledge-base-node" {
		projectID = a.knowledgeBaseProjectID
	} else if resource == "files" {
		projectID = a.platformFileProjectID
	} else if resource == "dictionaries" || resource == "dictionary-items" || resource == "configs" {
		projectID = a.currentProjectID()
	}
	a.adminLoadID++
	mutationID, path := a.adminLoadID, a.activeMenu.Path
	a.adminLoading, a.adminError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var err error
		if resource == "projects" {
			err = a.api.DeleteProject(ctx, token, id)
		} else if resource == "surgery-dictionary" || resource == "disease-dictionary" {
			err = a.api.DeleteKnowledgeDictionaryEntry(ctx, token, resource, projectID, id)
		} else if resource == "knowledge-base-library" {
			err = a.api.DeleteKnowledgeBase(ctx, token, projectID, id)
		} else if resource == "knowledge-base-node" {
			err = a.api.DeleteKnowledgeBaseNode(ctx, token, projectID, a.knowledgeBaseLibraryID, id)
		} else if resource == "files" {
			_, err = a.api.QuarantinePlatformFile(ctx, token, projectID, id, a.deleteVersion)
		} else {
			err = a.api.DeleteAdminRow(ctx, token, resource, id, projectID)
		}
		a.post(func() {
			if mutationID != a.adminLoadID || path != a.activeMenu.Path || (resource == "users" && projectID != a.userProjectID) || (resource == "departments" && projectID != a.departmentProjectID) || (resource == "roles" && projectID != a.roleProjectID) || (resource == "medications" && projectID != a.medicationProjectID) || ((resource == "surgery-dictionary" || resource == "disease-dictionary") && projectID != a.knowledgeDictionaryProjectID) || ((resource == "knowledge-base-library" || resource == "knowledge-base-node") && projectID != a.knowledgeBaseProjectID) || (resource == "files" && projectID != a.platformFileProjectID) {
				return
			}
			a.adminLoading = false
			if err != nil {
				a.adminError = err.Error()
				return
			}
			a.deleteConfirmOpen = false
			if resource == "files" {
				a.messageSuccess("文件已隔离")
			} else {
				a.messageSuccess("删除成功")
			}
			if resource == "projects" {
				a.loadProjectsAdmin()
			} else if resource == "users" {
				a.loadUsersAdmin()
			} else if resource == "departments" {
				a.loadDepartmentsAdmin()
			} else if resource == "roles" {
				a.loadRolesAdmin()
			} else if resource == "medications" {
				a.loadMedicationsAdmin()
			} else if resource == "surgery-dictionary" || resource == "disease-dictionary" {
				a.loadKnowledgeDictionaryAdmin()
			} else if resource == "knowledge-base-library" || resource == "knowledge-base-node" {
				if resource == "knowledge-base-library" {
					a.knowledgeBaseLibraryID, a.knowledgeBaseNodeID = 0, 0
				}
				a.loadKnowledgeBaseAdmin()
			} else if resource == "files" {
				a.loadPlatformFilesAdmin()
			} else if resource == "dictionaries" {
				if id == a.dictionarySelectedID {
					a.dictionarySelectedID, a.dictionarySelectedName, a.dictionarySelectedType = 0, "", ""
					a.dictionaryItems = nil
				}
				a.loadDictionariesAdmin()
			} else if resource == "dictionary-items" {
				a.loadDictionaryItemsAdmin()
			} else {
				a.loadAdminResource(resource)
			}
		})
	})
}
