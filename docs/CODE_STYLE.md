# EMIS 桌面端编码规范

本文按本项目现有代码的实际习惯归纳，新代码与既有风格保持一致；与本文冲突时先改本文再改代码，不要一处一个样。

## 1. 分层与边界

- 原生桌面客户端（MyGo 绘制，无 WebView）。只访问平台 HTTP API，不连接数据库，不导入后端 `internal` 包，不在客户端复制服务端权限算法；菜单可见性、增删改能力以服务端返回为准。
- 模块化分包，根目录只留 `main.go` 装配，业务代码不裸露根目录：`internal/app` 持有全部界面状态与业务动作（会话/工作台/平台管理/知识库，按域分文件、同一状态结构体不为拆而拆子包）；`internal/desktop` 是操作系统/MyGo 适配器（安全存储、外部打开、文件对话框、本地偏好），不依赖业务包；`internal/api` 平台客户端、`icons` 图标、`visual` 视觉令牌、`loading` 加载遮罩、`overlay` 对话框/抽屉、`collapse` 折叠面板、`message` 主动操作反馈提示。依赖方向：`main → app/desktop/api`，`app → api/desktop/icons/visual/loading/overlay/collapse/message`，`desktop → mygo`，禁止反向与循环依赖。
- `main.go` 只做进程装配：读环境变量、建窗口、注入依赖、启动会话恢复。业务状态与逻辑不进 `main.go`。
- 依赖通过接口注入（`app.PlatformAPI`、`SecretStore`、`Preferences`、`ExternalOpener`、`FileDialog`），`app.App` 结构体持有全部界面状态，导出面只留 `New/View/RestoreSession/StopNotificationStream/SetUpdate/SetWatch` 与接口；测试用 fake 实现接口，不 mock 框架。
- 登录令牌只进系统安全存储；本地 JSON 只记工号、API 请求地址与主题；登录成功一次即持久化 API 地址（不依赖记住账号密码勾选），下次启动自动填充。密码默认只存在于请求生命周期；用户勾选「记住账号密码」时账号密码只进系统安全存储自动填充，取消勾选立即清除，绝不进本地 JSON 与日志。

## 2. 文件组织

- 单文件控制在约 800 行内；超过就按域拆分（状态/动作与视图分开：`admin_access.go` 对 `admin_access_view.go`）。
- 文件名小写蛇形，按域命名：`session.go`、`admin_menus.go`、`knowledge_base_actions.go`；视图文件加 `_view` 后缀，测试文件与被测域同名加 `_test`。
- 拆分、搬移是机械变换：声明逐字搬移，不顺手改逻辑、命名、注释；语义改动（去重、改名、改行为）单独一批、单独提交。
- 同一域的 load / openForm / submit / delete 放在同一文件；跨域共用的小 helper 放 `app.go`（如 `projectLabel`），不要每个域复制一份。

当前文件地图：

| 位置 | 职责 |
| --- | --- |
| `main.go` | 进程入口与装配（根目录唯一 Go 文件） |
| `internal/app/app.go` | 接口定义、`App` 状态结构体、`New`、共用 helper |
| `internal/app/session.go` | 会话恢复、登录、通知、账户资料/密码、退出 |
| `internal/app/view.go` / `theme.go` / `workbench_background.go` | 登录与工作台界面、主题、工作台 GPU 背景 |
| `internal/app/admin_menus.go` / `admin_menus_view.go` | 平台菜单导航与项目菜单管理 |
| `internal/app/admin_access.go` / `admin_access_view.go` | 用户、部门、角色 |
| `internal/app/admin_projects.go` / `admin_projects_view.go` | 项目、院区、字典、配置表单 |
| `internal/app/admin_applications.go` / `admin_applications_view.go` | 应用中心与应用菜单 |
| `internal/app/admin_resources.go` / `admin_view.go` | 通用资源、药品、配置等管理动作与管理页框架 |
| `internal/app/admin_dictionaries.go` / `admin_dictionaries_view.go` | 数据字典左右双列状态、联动加载与视图 |
| `internal/app/knowledge_base.go` / `knowledge_base_actions.go` / `admin_knowledge_views.go` | 知识库状态、提交/导入导出、知识库与临床字典视图 |
| `internal/app/knowledge_dictionary.go` / `platform_files.go` | 临床字典、平台文件 |
| `internal/app/launcher.go` / `file_dialog.go` / `branding.go` | 浏览器跳板、文件对话框契约、品牌图（`assets/emis-logo.png` 嵌入） |
| `internal/app/fake_api_test.go` | 测试 fake 与内存实现 |
| `internal/app/*_test.go` / `internal/app/testdata/` | 按域分的交互与状态测试、视觉基线 |
| `internal/desktop/desktop.go` / `preferences.go` | 安全存储、外部打开、文件对话框、本地偏好适配器 |

`internal/api` 按域分文件：`client.go`（认证/项目/通知）、`client_admin.go`、`client_knowledge.go`、`client_files.go`、`client_request.go`（请求/响应/下载基础设施），模型统一在 `models.go`。

## 3. 命名

- 遵循 Go 惯例：导出名大驼峰、未导出小驼峰，缩略词全大写（`ID`、`URL`、`API`、`SSE`）；不用拼音，不用无意义缩写。
- 状态字段带域前缀，避免裸名冲突：`adminLoading`、`applicationFormOpen`、`knowledgeDictionaryPage`。
- 状态字段后缀统一：开关 `…Open`、加载 `…Loading`、错误 `…Error`、编辑对象 `…EditingID`、删除对象 `…DeleteID/…DeleteLabel`、防陈旧代次 `…Generation` / `…LoadID`。
- 动作函数用动词短语并带域：`loadUsersAdmin`、`openRoleForm`、`submitRole`、`requestProjectMenuDelete`、`confirmProjectMenuDelete`；视图函数 `…View(c *ui.Context)`，弹窗 `…Dialog(c *ui.Context)`，抽屉 `…Drawer`。
- 枚举用具名类型 + iota 常量（如 `screen` / `screenLogin`），不用裸字符串或裸数字表示状态；主题等字符串状态集中在 `theme.go` 归一化。
- 下拉选项文案函数叫 `…Label`，编码与文案互转成对出现（`…Label` / `…Value` 或 `…Code` / `…Name`）。

## 4. 状态与异步

- 界面状态只在 UI 线程改。异步请求走 `a.async(...)`，结果用 `a.post(...)` 回 UI 线程落状态；不在 goroutine 里直接改字段。
- 每次请求带超时上下文：普通请求 15 秒、通知类短请求 8 秒、导入导出等慢操作 30/60 秒；`defer cancel()` 紧跟创建。
- 发起请求前先把需要的状态快照到局部变量（`id, token := a.adminEditingID, a.token`），异步闭包不直接读会被改的字段。
- 防陈旧结果：切页、切项目、关弹窗后旧回调不得回写。用代次计数（发起时捕获 `generation := a.menuGeneration`，回写前比对代次 + 当前路径/项目 ID），不靠时序猜测。
- 防重复提交：提交类动作入口先查 `pending` / `…Loading` 并置位，回调里复位；表单校验在发请求前完成，校验文案直接写 `…Error` 字段展示。
- SSE 通知断线回退 REST 同步并定时重连；流式响应只限制单行/单事件大小，不用总响应体上限截断长连接。

## 5. 错误处理

- 错误文案中文、面向用户，能直接展示；技术细节不拼给用户看。
- `internal/api` 用哨兵错误表达可分支的失败（`ErrUnauthorized`、`ErrForbidden`），调用方用 `errors.Is` 判断；其余错误用 `fmt.Errorf("…: %w", err)` 包装保留链。
- 响应体、下载有大小上限（`maxResponseBytes` / `maxDownloadBytes`）；服务端业务错误透传服务端 message，不在客户端另编一套。
- 不吞错误：忽略的错误也要显式 `_ =`（如清理失效令牌、写偏好），并只在失败不影响主流程时忽略。
- `panic` 只允许在程序员错误且无恢复意义处（嵌入资源解码失败、图标目录损坏）；业务路径一律返回 error。
- 登录/会话错误集中转换（`loginError` / `sessionError`），不散落在各调用点拼文案。

## 6. 注释与文案

- 导出类型、导出函数写中文文档注释，以名字开头，说明职责与边界（如“不在客户端推导权限”），不复述代码。
- 未导出代码只在意图不 obvious 时注释：为什么这样做、平台/协议约束、降级原因（如无 GPU 时的静态绘制）；不写逐行翻译。
- 界面文案中文、简洁、动词明确；同一概念全站一个叫法（工号、项目、院区、字典）。
- TODO 写清触发条件与替换点（如一次性 web-launch code），不留无主 TODO。

## 7. 界面与视觉

- 视觉数值以 `docs/visual-contract.md` 与 `internal/visual` 令牌为准，不在视图里散写魔法数；新颜色/尺寸先加令牌再引用。
- 对话框、抽屉、加载遮罩用 `internal/overlay`、`internal/loading` 的独立组件，不在页面里手搓遮罩层；折叠面板用 `internal/collapse`（默认多展开，可切手风琴模式）。主动操作（保存/删除/上传）成功失败用 `internal/message` 顶部提示反馈，与通知中心系统级被动提醒（Notification）区分，不混用。
- 图标只用 Lucide 官方 SVG，经 `internal/icons` 按名称取用；不手绘、不引第二套图标。
- 深/浅主题共用同一布局，只换 palette；登录页固定浅色。动画克制：帧率节流，尊重系统“减少动态效果”，无 GPU 时降级静态绘制。

## 8. 测试

- 每个域有对应测试文件；新功能先补状态/交互测试，再改实现。测试名说清场景与断言：`TestNativeRolePolicyCRUDAndScopedPayload`、`TestAdminAsyncResultsDoNotPolluteNewerPage`。
- 异步与防陈旧必须有测试：旧结果不覆盖新页面、切项目丢弃旧回调、重复提交被拦截。
- fake 实现 `platformAPI` 全接口（`fake_api_test.go`），记录调用参数供断言 payload；不连真实平台、不依赖网络与真实文件系统（用内存实现与临时目录）。
- 表格驱动用于同类多用例（`tests := []struct{...}` + `t.Run`）；视觉基线在 `internal/app/testdata/`，日常不更新，确认界面变更后才 `UPDATE_VISUAL_BASELINES=1 go test ./...`。
- 提交前真跑：`gofmt -l .` 无输出、`go vet ./...`、`go test ./...`（含 `-race` 更佳）。没跑的验证要在交付说明里写明，不假装通过。

## 9. 提交与交付

- 机械搬移与语义改动分开提交；大批拆分先单独提交，再叠功能改动。
- 交付说明写清状态：已落盘 / 已同步 / 已构建 / 已测试 / 待真机验收是不同状态，未验证项逐项列明。
- 不把密钥、令牌、真实账号数据写进代码、测试与文档；示例一律用假数据。
