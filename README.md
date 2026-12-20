# EMIS 主身份认证平台桌面端

EMIS 统一身份平台的原生桌面客户端。使用 MyGo 绘制窗口和控件，不嵌入 WebView。登录、工作台、通知和平台管理都在本机窗口中完成；业务数据全部来自平台 HTTP API，客户端不连接数据库。

后端服务在 [emis-modern-go](https://github.com/Kevin-Jii/emis-modern-go)。本仓库只包含桌面端。

## 界面

登录页固定浅色表单，左侧是品牌介绍。

![登录页](docs/images/login.png)

工作台按服务端授权展示项目入口和平台管理菜单，可切换深色和浅色主题。

![工作台深色主题](docs/images/workbench.png)

![工作台浅色主题](docs/images/workbench-light.png)

## 技术栈

![Go](https://img.shields.io/badge/Go-1.27.4-00ADD8?logo=go&logoColor=white)
![MyGo](https://img.shields.io/badge/MyGo-v0.9.0-111111)
![Native UI](https://img.shields.io/badge/Native%20UI-No%20WebView-1565C0)
![go tool mygo](https://img.shields.io/badge/go%20tool%20mygo-CLI-00ADD8?logo=go&logoColor=white)
![net/http](https://img.shields.io/badge/net%2Fhttp-REST-00ADD8?logo=go&logoColor=white)
![SSE](https://img.shields.io/badge/SSE-Notifications-FF6F00)
![JSON](https://img.shields.io/badge/JSON-Preferences-000000?logo=json&logoColor=white)
![Secrets](https://img.shields.io/badge/Secrets-Keychain%20%7C%20Credential%20Manager%20%7C%20Secret%20Service-2E7D32)
![go:embed](https://img.shields.io/badge/go%3Aembed-Resources-00ADD8?logo=go&logoColor=white)
![Lucide](https://img.shields.io/badge/Lucide-1.94.0-F56565)
![testing](https://img.shields.io/badge/testing-MyGo%20Tester-2E7D32)
![mygo build](https://img.shields.io/badge/mygo%20build-macOS%20%7C%20Windows%20%7C%20Linux-2088FF)

Go 工具链按 `go.mod` 的 `1.27.4` 自动下载。界面由 [MyGo](https://github.com/egoist/mygo) `v0.9.0` 绘制，通过 `go tool mygo` 调用，不必全局安装。图标使用 [Lucide](https://lucide.dev/) `1.94.0` 官方 SVG，由 `internal/icons` 按名称封装后交给 MyGo 绘制。客户端用标准库 `net/http` 访问平台 JSON API，通知走 `GET /api/v1/notifications/stream`。本地偏好只记工号、API 请求地址和浅色/深色主题；登录页可输入 API 请求地址，登录成功一次即持久化到本机、下次自动填充，记住账号密码时一并记住地址；登录令牌写入系统安全存储，勾选「记住账号密码」时账号密码也只进系统安全存储、不勾清除。主动操作反馈用 `internal/message` 顶部提示，与通知中心系统级提醒区分；文件上传带真实进度条与成功/失败提示，上传选文件分类、列表按分类筛选。品牌图用 `go:embed` 打进二进制。测试覆盖单元、交互和截图基线；打包产物为 macOS `.app`/`.dmg`、Windows `.exe`，以及 Linux 二进制、`tar.gz`、`deb`、`rpm`、`PKGBUILD`。

运行时还间接依赖 MyGo 自带的图形、字体和打包库，例如 `purego`、`go-text/typesetting`。这些版本以 `go.mod` / `go.sum` 为准。

## 功能

- 工号密码登录、滑块验证、会话恢复和退出
- 工作台六边形项目入口，按服务端授权结果展示
- 账户资料修改、密码修改
- 用户级通知列表、已读状态和 SSE 实时摘要；断线后回退为 REST 同步，并在 60 秒后重连
- 平台管理页在客户端内原生打开，包括项目、院区、用户、角色、部门、菜单、字典、知识库、药品、文件、配置和日志
- 工作台可切换浅色和深色主题；登录页固定使用浅色表单

菜单是否可见以 `GET /api/v1/portal/menus` 为准。增删改能力以服务端返回和接口鉴权为准，客户端不复制权限算法。

## 架构边界

- 只访问平台 HTTP API，默认地址 `http://127.0.0.1:8921`
- 不连接 MySQL，不导入后端 `internal` 包
- 平台管理菜单不打开浏览器
- 只有业务项目入口通过系统浏览器打开，当前沿用 URL 携带 `access_token`、`project_id`、`systemid` 的兼容方式，逻辑集中在 `launcher.go`
- 登录 Token 只写入系统安全存储；安全存储不可用时拒绝持久登录

## 目录

```text
main.go                 进程入口，只做装配（根目录唯一 Go 文件）
internal/app/           界面状态与业务动作：会话/工作台/平台管理/知识库（按域分文件）
internal/app/assets/    嵌入的品牌图
internal/app/testdata/  登录和工作台视觉基线
internal/desktop/       系统适配器：安全存储/外部打开/文件对话框/本地偏好
internal/api/           平台 HTTP 客户端
internal/icons/         Lucide 图标库与按名称取用的封装
internal/visual/        与 Web 登录页、工作台对齐的尺寸和颜色令牌
internal/loading/       全局加载遮罩
internal/overlay/       对话框和抽屉
internal/collapse/      折叠面板（多展开/手风琴）
internal/message/       主动操作反馈提示（成功/警告/错误/信息）
resources/              应用图标
docs/images/            README 展示用的登录和工作台截图
docs/visual-contract.md 登录与工作台视觉约定
docs/CODE_STYLE.md      编码规范（分层、命名、异步、错误、测试）
mygo.json               应用名、标识和版本
```

## 环境要求

- Go 1.27.4 或可由 Go 自动下载该工具链的版本
- 可访问的 EMIS 平台服务
- macOS、Windows 或 Linux 桌面环境

先启动平台服务，再启动桌面端。平台默认监听 `8921`。

## 启动

```bash
go tool mygo doctor
go tool mygo dev
```

`mygo dev` 会构建开发版应用，并在代码变更后重新启动。平台不在本机时：

```bash
EMIS_PLATFORM_URL=http://127.0.0.1:8921 go tool mygo dev
```

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `EMIS_PLATFORM_URL` | `http://127.0.0.1:8921` | 平台 HTTP API 地址 |

## 测试

```bash
go test ./...
go test -race ./...
```

视觉基线在 `testdata/`，覆盖登录和工作台的 `1440×900`、`1024×768` 截图。日常验证不要设置 `UPDATE_VISUAL_BASELINES`。确认界面变更后才更新基线：

```bash
UPDATE_VISUAL_BASELINES=1 go test ./...
```

## 构建

```bash
go tool mygo build -platform darwin/arm64
go tool mygo build -platform windows/amd64 -skip-installer
go tool mygo build -platform linux/amd64
```

产物写到 `build/<平台>/`：

- macOS：`.app` 和 `.dmg`
- Windows：`.exe`；安装包需要 NSIS，非 Windows 机器使用 `-skip-installer`
- Linux：可执行文件、`tar.gz`、`deb`、`rpm` 和 `PKGBUILD`

`build/` 和 `.mygo/` 不入库，需要时重新生成。

## License

[MIT](LICENSE)
