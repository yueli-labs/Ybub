<img src="frontend/src/assets/ybub.svg" alt="" width="64" height="64" />

# YBub

基于 Wails 3、Vue 3、Nuxt UI 和 Tabler 的远程 Docker 项目管理工具。

- SSH 服务器配置与连接检查
- 首次连接显示 SSH 指纹，已知主机密钥变化时拒绝连接
- 按服务器管理 Compose 项目，启动、停止、拉取镜像、读取日志并核实容器状态
- 手动与定时备份，查看已发布的本地快照和最近失败原因
- 从加密快照回滚单个 PostgreSQL 数据库或 Vaultwarden SQLite，自动保存回滚前快照
- 按项目从服务器拉取图片等普通文件，也可将本机修改推送回同一目录
- 交互式 SSH 终端，可在终端内切换目标服务器，每台服务器保留独立的命令草稿和运行输出
- 最近 64 次任务的结果跨重启保存，执行当次可跨页面查看输出和取消任务
- 在「设置 → 外观 → 界面语言」中选择跟随系统、简体中文或 English。切换即时生效，服务器名称、路径和终端输出保留原文。
- 三层中性灰工作台，以墨绿标记主操作、选中项和焦点。左侧按环境查找项目，中央查看服务镜像、端口、健康状态与操作记录

## 界面

### 排查失败的操作

打开「设置 → 任务记录」或展开项目的「最近操作」，找到对应的任务 ID。同一次操作在桌面与 MCP 使用同一个 ID。当前会话提供原始错误和输出，任务记录只持久化结果与恢复建议所需的错误码。重启后仍可查看新版记录的建议。操作在创建任务前被拒绝时，直接在当前窗口或 MCP 工具响应中查看原因。

| 情况 | 下一步 |
| --- | --- |
| SSH 指纹或凭据有问题 | 通过服务器控制台独立核对指纹。登录失败时检查用户名和密钥；凭据库被锁定时先解锁，再在服务器设置保存密码。 |
| 备份磁盘已满 | 检查报错路径所在卷的可用空间和写权限。处理后创建新快照并校验。 |
| 同步预览已过期 | 重新预览两个目录，核对新增和覆盖项目。上传仍需在桌面确认两次。 |
| 快照校验或数据库恢复失败 | 停止使用可疑快照。核对完整性、目标库与回滚前快照，保持业务暂停写入，确认库的实际状态后决定下一步。 |
| 超时、中断或取消 | 先核对远端服务和文件。客户端停止等待时，远端可能已完成部分操作。 |

Agent 可以用 `get_task` 查询 `state`、`error` 和 `recovery`。其中 `recovery.code` 用于匹配错误类型，`recovery.zh` 和 `recovery.en` 给出操作建议。创建任务之前的工具错误使用 MCP 的 `isError` 返回。

### 桌面预览

![macOS 深色工作台，示例项目 Atlas API](preview/workspace-macos.png)

[查看浅色工作台](preview/workspace-macos-light.png)

[查看 macOS 设置页](preview/settings-macos.png)

## 技术栈

桌面端使用 Go 1.27.4 和 Wails 3.1.0。前端使用 Vue 3.5、Vite 8.4、Pinia 4.1、Nuxt UI 4.13.1、Tailwind CSS 4.3 和 TypeScript 6.0.3。
Nuxt UI 直接用于 Vue 项目，不依赖 Nuxt 服务端。Tabler 图标由 Nuxt UI 在构建时按需打包，运行时无需访问图标 CDN。布局、交互状态与响应式样式使用 Vue 模板内的 Tailwind 工具类。`frontend/src/assets/main.css` 管理主题色、全局基础样式、卡片表面和原生窗口拖拽区域。

应用标志的矢量源文件是 `frontend/src/assets/ybub.svg`，Windows 标题栏和网页图标直接引用它。macOS 工具栏以系统窗口按钮和工作台导航开头，Dock 和菜单栏展示应用标志。改图后在 macOS 仓库根目录运行 `swift build/darwin/render-icons.swift`，再运行 `task common:generate:icons`，即可更新应用 PNG、菜单栏单色模板、macOS ICNS 和 Windows ICO。

配置由 go-yaml v4 解析，使用原子替换并保留上一版 `.bak`。SSH 主机信任基于 known_hosts，密码通过 go-keyring 读写操作系统凭据库。SFTP 备份使用 errgroup 限制并发，并在流式下载期间计算文件摘要。

## 操作与数据

窗口右上角的「设置」可切换跟随系统、浅色或深色主题，设置窗口置顶、登录时自动启动，以及显示菜单栏或系统托盘图标。macOS 可按 `⌘,` 打开，Windows 可按 `Ctrl+,` 打开。全部任务可在「设置 → 任务记录」中查看，项目详情也可直接打开任务记录。

远端主机需要支持 `docker compose` 插件命令。在服务器卡片点击「检查 Compose」可查看版本。选中服务器后，项目详情显示最近一次实际检查的容器状态与时间。启动和停止会重新检查；「停止」执行 `docker compose down`。

Go 的 `services/workspace` 提供桌面接口，`services/server` 执行 SSH、Compose 和 SFTP 操作，`internal/tasks` 负责并发、取消、有界输出与退出时的收尾。桌面最多同时执行 12 次任务。最近 64 次操作的对象、时间和结果原子写入配置旁的 `ybub.yaml.tasks.json`。任务记录中的命令正文、输出、详细错误只在当次运行可见。终端的命令输入历史单独保存在本机，可在「终端 → 更多 → 命令历史」清除。重启时，上次未完成的任务标记为中断，可在项目页重新检查。取消会关闭本机操作使用的连接；远端状态可从项目页重新检查。备份快照历史来自磁盘上的 manifest，重启后仍可查看。

在「终端」的「目标服务器」选择主机，连接后输入 `top` 并回车，即可查看实时进程列表。按 `q` 返回命令框，按 `Ctrl+C` 向当前程序发送中断。桌面命令使用独立的 SSH 伪终端，支持交互式输入、ANSI 屏幕重绘和窗口尺寸变化。

## 用 Agent 管理项目（MCP）

### 本机操作入口

在桌面「设置 → MCP 接入」管理本机 Agent 通道。打开「客户端接入配置」，默认显示适合 Claude Desktop 等客户端的通用 JSON（`mcpServers`）。也可以复制 VS Code 的 `mcp.json` 配置（`servers`）或 Codex 注册命令。三种方式使用同一本机 stdio 服务，命令和路径取自当前安装及配置。「正在监听」表示桌面端已准备接受连接。关闭开关会断开当前 Agent 连接，已提交的任务继续运行，再次启用后可让客户端重连。

在「项目 → 文件同步 → 配置同步目录」选择一个已存在的本机文件夹，再填写 Linux 服务器上的实际目录。例如，图库容器把宿主机 `/srv/gallery/data/images` 挂载为 `/app/images` 时，应填写前者。选择图片、附件等业务文件目录，运行中的数据库使用下方的数据库恢复入口。文件传输需要远端 Python 3 和 SSH 账户对相应目录的读写权限。

保存后选择方向，点击「检查变化」只查看差异。拉取、推送和完整校验都会跳过两端任意层级名为 `.DS_Store` 的条目。第一次读取两端文件并建立索引，后续检查遍历目录，复用元数据相同的文件哈希，重算新增和疑似改动的文件。索引保存在本机备份目录的 `.ybub-sync-index/`，重启后仍可用。Mac 和 Linux 的判断包括文件标识、大小、修改时间及状态变更时间。其他平台使用大小、修改时间和权限。需要独立验证磁盘内容时点「完整 SHA-256 校验」，逐文件重读两端内容，两种检查都只读业务目录。

差异清单按所选方向列出新增或覆盖的路径，并根据上次确认两端内容相同的版本标记哪一端改动。首次看到两份不同内容时，界面提示缺少共同版本。可以在预览中确认传输，也可以直接点击「从服务器拉取」或「推送到服务器」。拉取覆盖前会请你确认。每次上传（包括仅新增）都必须在 YBub 桌面确认两次：先核对来源和服务器目录，再核对新增与覆盖数量并确认上传。取消任一步或确认超时，均不会创建上传任务。执行前重新完整核对预览，传输中校验文件内容，保留目标端独有的文件。遇到符号链接、特殊文件或文件名冲突时会提示。中断后可重试，已完成的文件会跳过。

在「项目 → 备份 → 本地快照」点击「回滚数据库」，选定逻辑库并核对服务器、项目和归档时间。恢复前请暂停业务写入。YBub 先校验来源快照，再为当前项目创建加密快照，成功后才会写入所选数据库。需要与归档公钥配对的未加密 OpenSSH 私钥，可在项目中填写路径，留空时使用服务器配置里的 SSH 私钥。任务记录中的 `snapshotId` 指向回滚前快照，可用于撤回这次操作。

PostgreSQL 在一个事务中重建所选归档里的对象并恢复数据。快照之后新建的对象可能保留，遇到依赖冲突时会撤销整个事务。Vaultwarden 通过 SQLite 在线备份 API 在写事务中恢复 `db.sqlite3`，附件目录可单独进行文件同步。

### 连接 Agent

先打开 YBub，添加服务器与 Compose 项目，并在桌面端核对首次 SSH 主机指纹。随后在 MCP 客户端选择 stdio，将命令指向 **YBub 的可执行文件**，参数填写 `mcp`。桌面窗口可以隐藏到托盘。macOS 使用当前账户的 Unix socket，Windows 使用限制为当前用户的本地命名管道。

在本仓库根目录为 Codex 注册 macOS 构建：

```sh
codex mcp add ybub -- "$PWD/bin/Ybub.app/Contents/MacOS/Ybub" mcp
codex mcp get ybub
```

如果程序放在「应用程序」，将命令路径改为 `/Applications/Ybub.app/Contents/MacOS/Ybub`。Windows 可在本仓库根目录运行 `codex mcp add ybub -- "$PWD/bin/Ybub.exe" mcp`，安装版则使用安装目录中的 `Ybub.exe`。便携模式下，桌面进程和 MCP 客户端应设置指向同一文件的 `YBUB_CONFIG`。如果完全退出了桌面端，重新打开 YBub 并让客户端重新连接。

| 工具 | 用途 |
| --- | --- |
| `list_projects` | 按服务器名称定位项目，取得稳定的项目 ID。 |
| `inspect_services` | 请求一次实时 Compose 检查。 |
| `start_project` | 对已配置项目执行 `docker compose up -d`，随后检查实际服务状态。 |
| `backup_project` | 按项目已保存的数据来源创建快照。 |
| `list_snapshots`、`verify_snapshot` | 浏览项目快照，按快照 ID 在本机逐文件校验。 |
| `preview_sync`、`apply_sync` | 传入项目 ID 和 `pull` 或 `push`，默认 `mode: quick`，完整哈希使用 `mode: full`。后续页带回 `previewId` 和 `nextOffset`（作为 `offset`），直接读取首次结果。每页默认 100 项，可用 `pageSize` 调小。要看目标端独有文件的路径，使用同一 `previewId` 和 `list: retained`。`scan` 统计始终属于首次检查。预览有效期最多 10 分钟，容量用满时先释放最早的预览。执行时提交原方向及 `digest`；推送还需桌面操作者两次确认。 |
| `list_restore_targets`、`restore_database` | 按项目和快照列出可恢复的库，提交选中库的名称与 `digest`。桌面端会弹窗要求人工确认。 |
| `get_task`、`list_tasks` | 查询任务状态、检查结果和失败原因，或按项目查找最近任务。 |

接入站群时可在项目表单选择「按名称接入已有部署」，填写 Compose 项目名。需要手动数据库备份时，选择 PostgreSQL 并填写服务名和逻辑库名单，或选择 Vaultwarden SQLite 并填写服务名。Agent 可从 `list_projects` 查看配置，用 `backup_project` 导出已选目标，再用 `verify_snapshot` 校验本地快照。Compose 启停仍由部署端管理。

数据库导出使用远端 Linux 主机的 Python 3 和 Docker。PostgreSQL 使用所选服务内的 pg_dump 和 pg_restore，分别生成并完整读取每个库的自定义格式归档。Vaultwarden 使用 SQLite 在线备份 API 和完整性检查处理 /data/db.sqlite3。远端临时产物以用户私有权限创建，导出结束后清理。YBub 在接收数据时用项目指定的 OpenSSH RSA 或 Ed25519 公钥进行 age 加密，比对明文传输摘要，再发布加密归档与其 SHA-256 清单。恢复时可用 `age -d -i <配对私钥路径> -o <输出文件> <归档.age>` 解密。

例如可以对 Agent 说「预览 gallery 从服务器拉取图片的差异，列出会覆盖的文件，等我确认」或「列出 content 最新快照中可以恢复的数据库」。同步、恢复、备份等执行工具返回 `taskId`，用 `get_task` 跟踪结果。备份任务返回的 `snapshotId` 可用于核验刚创建的快照。任务提交后由桌面端继续执行，切换聊天或断开客户端后可按原 ID 查询。SSH 登录、凭据读取和主机信任由桌面端负责。

## 开发

安装 Go 1.27.4、Node.js 26（本次使用 26.14.0）、pnpm 12.25.1、Task，以及固定版本的 Wails CLI：

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
task dev
```

macOS 还需要 Xcode Command Line Tools（`xcode-select --install`）。Windows 打包需要 NSIS 和 WebView2。CLI 和 Go 模块应保持相同 Wails 版本；升级 Go 后应重新编译 CLI。本版本的前端 runtime 与 Go 模块均固定为 3.1.0。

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

## Windows

在 Windows 主机安装 NSIS 后运行 `task windows:package ARCH=amd64`。程序和安装包分别位于 `bin/Ybub.exe` 与 `bin/Ybub-amd64-installer.exe`。安装程序会检查 WebView2 Runtime，缺少时通过微软引导程序下载安装。卸载会移除程序、快捷方式和卸载记录，配置与备份由用户管理。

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

配置中的相对 `backup_dir` 现在相对于配置文件目录解析。已有绝对备份目录保持不变。新版会逐份处理所选配置及其同名 `.bak` 中的旧密码。每份文件中的密码必须全部写入系统凭据库并回读一致，才会原子替换该文件中的明文。失败的文件保留原内容，解锁凭据库后可重新启动继续迁移。macOS 使用钥匙串，Windows 使用凭据管理器，Linux 使用 Secret Service。新配置仅保存绑定至账户和 SSH 地址的引用或本机私钥路径，迁移到另一台电脑时需重新输入密码或设置私钥。Unix 配置文件权限为 `0600`，Windows 使用账户目录 ACL。

首次连接未知主机时，界面会显示算法和 SHA-256 指纹。请通过可信渠道核对后再确认；主机密钥发生变化时应用会停止连接，不能在确认弹窗里直接覆盖旧记录。

每次备份写入 `backups/<项目 ID 的 SHA-256>/<时间>-<运行 UUID>/`，包含 `data/`、`manifest.json` 和记录相对路径、字节数及 SHA-256 的 `checksums.ndjson`。选择「备份 → 本地快照 → 校验文件」可离线读取实际文件，识别缺失、多出或内容变化的文件。旧快照仍可浏览，只有含摘要的新快照提供校验。下载期间使用 `.incomplete-*` 临时目录，全部文件落盘后才发布快照；失败信息会写回项目状态。文件级复制不能替代数据库或应用自身的一致性快照，备份数据库前仍应使用数据库导出、停写或卷快照机制。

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
