package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"emis-desktop/internal/api"
)

// platformFilePurpose 是文件分类（后端 purpose）：上传时选分类、列表按分类
// 筛选与展示。后端按 purpose 校验格式并映射权限模块，自由文本拼写错误会
// 造出新分类且权限对不上，所以桌面端只给已知分类选择。
type platformFilePurpose struct {
	code  string
	label string
}

var platformFilePurposes = []platformFilePurpose{
	{"PLATFORM", "平台文件"},
	{"SIGNATURE", "签名文件"},
	{"CONSENT_DOCUMENT", "知情同意书"},
	{"TREATMENT_DOCUMENT", "治疗文档"},
	{"TREATMENT_PRE_PHOTO", "术前照片"},
	{"TREATMENT_POST_PHOTO", "术后照片"},
	{"CUSTOMER_ATTACHMENT", "客户附件"},
	{"IMPORT_SOURCE", "导入文件"},
}

// platformFilePurposeLabel 返回分类中文名，未知分类原样显示编码。
func platformFilePurposeLabel(code string) string {
	code = strings.ToUpper(strings.TrimSpace(code))
	for _, purpose := range platformFilePurposes {
		if purpose.code == code {
			return purpose.label
		}
	}
	return code
}

// platformFilePurposeCode 由中文名（或未知分类编码）还原分类编码。
func platformFilePurposeCode(label string) string {
	label = strings.TrimSpace(label)
	for _, purpose := range platformFilePurposes {
		if purpose.label == label || purpose.code == strings.ToUpper(label) {
			return purpose.code
		}
	}
	return strings.ToUpper(label)
}

// platformFilePurposeOptions 返回分类下拉选项；current 是未知分类时一并列出，
// 避免已有数据在下拉里无处安放。withAll 为 true 时首项是「全部」。
func platformFilePurposeOptions(current string, withAll bool) []string {
	options := make([]string, 0, len(platformFilePurposes)+2)
	if withAll {
		options = append(options, "全部")
	}
	known := false
	for _, purpose := range platformFilePurposes {
		options = append(options, purpose.label)
		if purpose.code == strings.ToUpper(strings.TrimSpace(current)) {
			known = true
		}
	}
	if current = strings.TrimSpace(current); current != "" && !known {
		options = append(options, strings.ToUpper(current))
	}
	return options
}

func formatFileBytes(size int64) string {
	switch {
	case size >= 1<<30:
		return strconv.FormatFloat(float64(size)/(1<<30), 'f', 1, 64) + " GB"
	case size >= 1<<20:
		return strconv.FormatFloat(float64(size)/(1<<20), 'f', 1, 64) + " MB"
	case size >= 1<<10:
		return strconv.FormatFloat(float64(size)/(1<<10), 'f', 1, 64) + " KB"
	default:
		return strconv.FormatInt(size, 10) + " B"
	}
}

func platformFileStatusLabel(status string) string {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "UPLOAD_PENDING":
		return "上传中"
	case "AVAILABLE":
		return "完成"
	case "QUARANTINED":
		return "已隔离"
	default:
		return status
	}
}

func platformFileStatusValue(label string) string {
	switch label {
	case "上传中":
		return "UPLOAD_PENDING"
	case "完成":
		return "AVAILABLE"
	case "已隔离":
		return "QUARANTINED"
	default:
		return ""
	}
}

func (a *App) loadPlatformFilesAdmin() {
	a.adminLoadID++
	loadID := a.adminLoadID
	a.adminLoading, a.adminError = true, ""
	token, path := a.token, a.activeMenu.Path
	projectID := a.platformFileProjectID
	keyword, status, purpose := a.platformFileKeyword, a.platformFileStatus, a.platformFilePurpose
	page, pageSize := a.platformFilePage, a.platformFilePageSize
	if page < 1 {
		page = 1
	}
	if pageSize != 20 && pageSize != 50 && pageSize != 100 {
		pageSize = 50
	}
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		projects, err := a.api.Projects(ctx, token)
		selectedID := projectID
		if err == nil && selectedID <= 0 && len(projects) > 0 {
			selectedID = projects[0].ID
		}
		var pageData api.PlatformFilePage
		if err == nil && selectedID > 0 {
			pageData, err = a.api.ListPlatformFiles(ctx, token, selectedID, api.PlatformFileQuery{
				Keyword: keyword, Status: status, Purpose: purpose, Page: page, PageSize: pageSize,
			})
		}
		a.post(func() {
			if loadID != a.adminLoadID || a.activeMenu.Path != path || (a.platformFileProjectID > 0 && selectedID != a.platformFileProjectID) {
				return
			}
			a.adminLoading = false
			if err != nil {
				a.adminError = err.Error()
				return
			}
			a.projects = projects
			a.platformFileProjectID = selectedID
			a.platformFileProjectSelection = a.projectLabel(selectedID)
			a.platformFiles = pageData.Files
			a.platformFileTotal = pageData.Total
			a.platformFilePage = pageData.Page
			if a.platformFilePage < 1 {
				a.platformFilePage = 1
			}
			a.platformFilePageSize = pageData.PageSize
			if a.platformFilePageSize != 20 && a.platformFilePageSize != 50 && a.platformFilePageSize != 100 {
				a.platformFilePageSize = pageSize
			}
			a.platformFileTotalPages = pageData.TotalPages
			a.platformFilePageSizeLabel = strconv.Itoa(a.platformFilePageSize)
		})
	})
}

func (a *App) selectPlatformFileProject(id int64) {
	if id <= 0 || id == a.platformFileProjectID {
		return
	}
	a.platformFileProjectID = id
	a.platformFileFormOpen, a.deleteConfirmOpen = false, false
	a.platformFilePage, a.platformFileKeyword, a.platformFileStatus, a.platformFilePurpose = 1, "", "", ""
	a.platformFileStatusLabel, a.adminError = "全部", ""
	a.loadPlatformFilesAdmin()
}

func (a *App) openPlatformFileUploadForm() {
	a.platformFileFormOpen, a.adminError = true, ""
	a.platformFileUploadName, a.platformFileUploadPath = "", ""
	if strings.TrimSpace(a.platformFileUploadPurpose) == "" {
		a.platformFileUploadPurpose = "PLATFORM"
	}
	a.platformFileUploadPurposeLabel = platformFilePurposeLabel(a.platformFileUploadPurpose)
	a.platformFileUploading, a.platformFileUploadStage = false, ""
	a.platformFileUploadPercent, a.platformFileUploadSent, a.platformFileUploadTotal = 0, 0, 0
	a.platformFileUploadDisplay = 0
	a.platformFileUploadBusinessType, a.platformFileUploadBusinessID = "", ""
}

func (a *App) choosePlatformFileUpload() {
	if a.files == nil {
		return
	}
	path, err := a.files.OpenFile("选择要上传的文件")
	if err != nil {
		a.adminError = err.Error()
		return
	}
	if strings.TrimSpace(path) == "" {
		return
	}
	a.platformFileUploadPath = path
	a.platformFileUploadName = filepath.Base(path)
}

func (a *App) uploadPlatformFile() {
	if a.adminLoading {
		return
	}
	if a.platformFileProjectID <= 0 {
		a.adminError = "请先选择项目"
		return
	}
	path := strings.TrimSpace(a.platformFileUploadPath)
	if path == "" {
		a.adminError = "请选择要上传的文件"
		return
	}
	purpose := strings.ToUpper(strings.TrimSpace(a.platformFileUploadPurpose))
	if purpose == "" {
		a.adminError = "请填写文件用途"
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		a.adminError = "读取上传文件失败"
		return
	}
	sum := sha256.Sum256(data)
	checksum := hex.EncodeToString(sum[:])
	contentType := mime.TypeByExtension(strings.ToLower(filepath.Ext(path)))
	if contentType == "" {
		contentType = http.DetectContentType(data)
	}
	input := api.PlatformFileIntentInput{
		FileName: filepath.Base(path), ContentType: contentType, SizeBytes: int64(len(data)),
		SHA256: checksum, Purpose: purpose, BusinessType: strings.TrimSpace(a.platformFileUploadBusinessType),
		BusinessID: strings.TrimSpace(a.platformFileUploadBusinessID),
	}
	token, projectID, menuPath := a.token, a.platformFileProjectID, a.activeMenu.Path
	a.adminLoadID++
	mutationID := a.adminLoadID
	a.adminLoading, a.adminError = true, ""
	a.platformFileUploading, a.platformFileUploadStage = true, "正在创建上传…"
	a.platformFileUploadPercent, a.platformFileUploadSent, a.platformFileUploadDisplay = 0, 0, 0
	a.platformFileUploadTotal = int64(len(data))
	fileName := input.FileName
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		intent, err := a.api.CreatePlatformFileIntent(ctx, token, projectID, input)
		if err == nil {
			lastPercent := -1
			_, err = a.api.UploadPlatformFileContent(ctx, token, intent.UploadToken, projectID, intent.File.ID, bytes.NewReader(data), int64(len(data)), func(sent, total int64) {
				percent := 100
				if total > 0 {
					percent = int(sent * 100 / total)
				}
				if percent == lastPercent {
					return
				}
				lastPercent = percent
				a.post(func() {
					if mutationID != a.adminLoadID {
						return
					}
					a.platformFileUploadStage = "正在上传…"
					a.platformFileUploadPercent = percent
					a.platformFileUploadSent, a.platformFileUploadTotal = sent, total
				})
			})
		}
		if err == nil {
			a.post(func() {
				if mutationID == a.adminLoadID {
					a.platformFileUploadStage = "正在完成确认…"
					a.platformFileUploadPercent = 100
					a.platformFileUploadSent = a.platformFileUploadTotal
				}
			})
			_, err = a.api.CompletePlatformFile(ctx, token, intent.UploadToken, projectID, intent.File.ID, checksum)
			if err == nil {
				a.post(func() {
					if mutationID == a.adminLoadID {
						a.platformFileUploadStage = "上传完成"
					}
				})
				// 小文件进度一闪而过：完成态停留片刻，让进度条动画与 100% 可见后再关弹窗。
				time.Sleep(700 * time.Millisecond)
			}
		}
		a.post(func() {
			if mutationID != a.adminLoadID || menuPath != a.activeMenu.Path || projectID != a.platformFileProjectID {
				return
			}
			a.adminLoading, a.platformFileUploading = false, false
			if err != nil {
				a.adminError = err.Error()
				a.platformFileUploadStage = ""
				a.messageError("文件上传失败：" + err.Error())
				return
			}
			a.platformFileFormOpen = false
			a.platformFileUploadStage = ""
			a.messageSuccess("文件上传成功：" + fileName)
			a.platformFilePage = 1
			a.loadPlatformFilesAdmin()
		})
	})
}

func (a *App) downloadPlatformFile(file api.PlatformFile) {
	if a.adminLoading || a.files == nil || file.ID <= 0 {
		return
	}
	path, err := a.files.SaveFile("下载文件", file.OriginalName)
	if err != nil {
		a.adminError = err.Error()
		return
	}
	if strings.TrimSpace(path) == "" {
		return
	}
	a.downloadPlatformFileToPath(file, path)
}

func (a *App) downloadPlatformFileToPath(file api.PlatformFile, path string) {
	if a.adminLoading || a.platformFileProjectID <= 0 || file.ID <= 0 {
		return
	}
	token, projectID, menuPath := a.token, a.platformFileProjectID, a.activeMenu.Path
	a.adminLoadID++
	mutationID := a.adminLoadID
	a.adminLoading, a.adminError = true, ""
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		name, data, err := a.api.DownloadPlatformFile(ctx, token, projectID, file.ID)
		if err == nil {
			if filepath.Ext(path) == "" && name != "" {
				path = path + filepath.Ext(name)
			}
			err = os.WriteFile(path, data, 0o644)
		}
		a.post(func() {
			if mutationID != a.adminLoadID || menuPath != a.activeMenu.Path || projectID != a.platformFileProjectID {
				return
			}
			a.adminLoading = false
			if err != nil {
				a.adminError = err.Error()
				a.messageError("文件下载失败：" + err.Error())
				return
			}
			a.messageSuccess("文件下载成功：" + file.OriginalName)
		})
	})
}
