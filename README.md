# YBub

基于 Wails 3、Vue 3、Nuxt UI 和 Tabler 的远程 Docker 项目管理工具。

- SSH 服务器配置与连接检查
- 首次连接显示 SSH 指纹，已知主机密钥变化时拒绝连接
- Compose 项目启动、停止、拉取镜像、查看日志
- 项目数据的手动与定时备份
- SSH 命令执行、实时输出、历史与常用命令
- 明暗主题、搜索、网格与列表视图

## 界面

![macOS 上的 Nuxt UI 备份管理界面](preview/ui-macos.jpg)

## 技术栈

Vue/Vite + Pinia；Nuxt UI 4 + Tailwind CSS 4；Go + Wails v3.0.0-alpha.36。
Nuxt UI 直接用于 Vue 项目，不依赖 Nuxt 服务端。Tabler 图标由 Nuxt UI 在构建时按需打包，运行时无需访问图标 CDN。界面仅保留 `frontend/src/assets/main.css` 中的基础窗口样式。

配置使用 `natefinch/atomic` 跨平台原子替换并保留上一版 `.bak`；SSH 信任基于 `x/crypto/ssh/knownhosts`；并行备份使用 `x/sync/errgroup` 设置并发上限和取消边界。

## 开发

安装 Go 1.26.7、Node.js 22.12+（建议 Node 22 LTS）、pnpm 10.17.1、Task，以及固定版本的 Wails CLI：

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0-alpha.36
task dev
```

macOS 还需要 Xcode Command Line Tools（`xcode-select --install`）。Windows 打包需要 NSIS 和 WebView2。CLI 和 Go 模块应保持相同 Wails 版本；升级 Go 后应重新编译 CLI。前端 runtime 使用该 Go 模块内置的 `3.0.0-alpha.72`，它的版本号与 Go 模块并不相同。

首次单独构建前端时先生成绑定：

```sh
task common:generate:bindings
cd frontend
pnpm install --frozen-lockfile
pnpm test
pnpm lint
pnpm build
pnpm typecheck
```

普通浏览器的 `pnpm dev` 不包含 Wails 原生服务，请通过 `task dev` 使用完整桌面功能。

## macOS

支持 **macOS 13.3+**，Apple Silicon 与 Intel。最低版本与 Tailwind 4 所需的 Safari/WebKit 16.4+ 对齐，参见 [Tailwind 浏览器要求](https://tailwindcss.com/docs/compatibility)。

```sh
task package                    # 当前架构 .app
task darwin:package:universal   # arm64 + x86_64 通用 .app
task darwin:archive             # 通用包 ZIP，保留 macOS 元数据
```

产物在 `bin/Ybub.app` 和 `bin/Ybub-macos-universal.zip`。归档当前架构时传入 `ARCH=arm64` 或 `ARCH=amd64`。

- 使用原生红黄绿窗口按钮，黄色按钮最小化；红色按钮隐藏窗口并继续后台备份。
- 从 Dock、菜单栏托盘的“显示 YBub”或再次启动应用恢复窗口。
- 使用应用菜单或 `⌘Q` 彻底退出。原生编辑菜单支持 `⌘C`、`⌘V` 等快捷键。
- 配置默认保存到 `~/Library/Application Support/YBub/ybub.yaml`；上一版配置和应用信任库分别为 `ybub.yaml.bak`、`known_hosts`，日志和备份在同一目录下的 `logs/`、`backups/`。
- Windows/Linux 使用 Go 的用户配置目录下的 `YBub/`，不向安装目录写数据。

### 旧配置迁移

首次运行不会覆盖或自动读取旧的工作目录配置。把旧 `ybub.yaml` 复制到上述用户目录，或使用明确路径继续便携模式：

```sh
YBUB_CONFIG=/absolute/path/ybub.yaml task dev
```

配置中的相对 `backup_dir` 现在相对于配置文件目录解析。已有绝对备份目录保持不变。配置包含明文 SSH 密码或私钥路径：Unix 上已有配置会收紧到 `0600`，Windows 依赖用户配置目录的账户 ACL；请优先使用受密码保护的系统账户和 SSH 私钥，不要提交或分享配置。

首次连接未知主机时，界面会显示算法和 SHA-256 指纹。请通过可信渠道核对后再确认；主机密钥发生变化时应用会停止连接，不能在确认弹窗里直接覆盖旧记录。

每次备份写入 `backups/<项目 ID 的 SHA-256>/<时间>-<运行 UUID>/`，包含 `data/` 和 `manifest.json`。下载期间使用 `.incomplete-*` 临时目录，全部文件落盘后才发布快照；失败信息会写回项目状态。文件级复制不能替代数据库或应用自身的一致性快照，备份数据库前仍应使用数据库导出、停写或卷快照机制。

### 签名与分发

默认构建使用 **ad-hoc 本地签名**。CI 同样只生成 ad-hoc 签名包；它不是 Apple 公证版本，也不能保证下载后直接通过 Gatekeeper。

可信分发需要自己的 Developer ID Application 证书和 Apple 公证凭据：

```sh
MACOS_SIGN_IDENTITY='Developer ID Application: Your Name (TEAMID)' task darwin:package:universal
task darwin:notarize NOTARY_PROFILE=your-keychain-profile
```

`NOTARY_PROFILE` 是通过 Apple `notarytool store-credentials` 预先保存在钥匙串中的配置名称。此任务会提交签名包、等待公证、附加票据并重新归档。参见 [Apple 公证说明](https://developer.apple.com/documentation/security/notarizing-macos-software-before-distribution)。不要通过禁用 Gatekeeper 或去除隔离属性替代签名与公证。

## 验证

```sh
cd frontend
pnpm lint
pnpm format:check
pnpm test
pnpm build
pnpm typecheck
cd ..
go test -race ./...
go vet ./...
govulncheck -tags production ./...
```

Go 测试只使用临时配置和本机 loopback SSH/SFTP fixture，不会连接保存的服务器或读取真实凭据。CI 还会执行生产依赖审计、前端构建和上述检查。

## 工作管理

长期工作从 [Flightdeck](flightdeck/deck.md) 进入。当前综合审查修复的范围、进展与验证记录位于 [Work](flightdeck/work/review-remediation/index.md)。
