# 桌面端版本检查与更新

桌面端有两条更新通道，互不替代：

1. **平台版本提示**（已启用）：启动时与每 24 小时请求平台公开接口
   `GET /api/v1/desktop/version?platform=<goos-goarch>&current=<当前版本>`，
   有新版弹窗显示更新说明，可立即下载（系统浏览器打开 `downloadUrl`）、
   稍后提醒（本次运行不再弹）、跳过此版本（持久化到用户数据目录
   `update-preferences.json`）；`forceUpdate` 时弹窗不可关闭，只能下载或退出应用。
   当前版本常量在 `internal/app/update.go` 的 `DesktopVersion`，
   必须与 `mygo.json` 的 `version` 一致，发版时两处一起改。
2. **MyGo 签名自动更新**（待配置密钥）：`main.go` 已装配
   `github.com/egoist/mygo/plugins/updater`（启动后后台检查、每 24 小时一次，
   应用菜单「检查更新…」手动检查）。只有构建时在 `mygo.json` 配置了
   `updates` 且用私钥签名的安装包才能自动下载安装；未配置的开发构建
   不后台检查，手动检查会说明原因。

## 为什么 mygo.json 现在没有 updates 段

MyGo 构建会校验 `updates`：`publicKey` 为空直接报错
`updates needs the publicKey of mygo keygen`，且 `github` 与 `url` 必须二选一、
`url` 必须是 https。所以不能先放空占位，等生成密钥后再整段写入。

## 启用签名自动更新（一次性，密钥由保管人生成）

```bash
# 1. 生成 Ed25519 密钥对（默认写到用户配置目录 mygo/update-keys/）
go tool mygo keygen
#    mygo-update.key 是私钥：只进密码管理器或 CI 密钥，绝不进仓库；
#    丢失私钥后已安装的应用将拒绝一切后续更新。
#    mygo-update.pub 是公钥，内容填入 mygo.json。

# 2. 在 mygo.json 增加 updates 段（url 换成生产域名，须 https）：
```

```json
"updates": {
  "publicKey": "<mygo-update.pub 的内容>",
  "url": "https://<生产域名>/api/v1/desktop/updates"
}
```

```bash
# 3. 构建时注入私钥签名（环境变量传私钥内容本身，不写进仓库）：
MYGO_UPDATER_PRIVATE_KEY="$(cat <mygo-update.key 路径>)" \
  go tool mygo build -platform darwin/arm64
```

构建产物除安装包外还有签名更新包与 `update-<platform>.json` 清单
（如 `update-darwin-arm64.json`），需发布到 `updates.url` 指向的位置，
已安装应用从该地址拉取清单、验签后自动安装。更新说明默认取
`CHANGELOG.md` 中 `## <version>` 一节（可用 `updates.changelog` 改路径）。

注意：第一版带 `updates` 配置的安装包需要用户手动安装一次，
之后版本才能自动更新。
