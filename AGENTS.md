# YBub 项目规则

AGENTS version: 1.0.2

YBub 是通过 SSH 管理远程 Compose 项目和本地备份的 Wails 桌面应用。涉及桌面桥接时，从 Go 服务重新生成 TypeScript bindings；开发、双平台打包与验证入口见 [README](README.md)。

跨阶段工作从本机 [Flightdeck](flightdeck/deck.md) 恢复，维护当前 Work 的上下文、进度、验证和下一步。项目级使用和构建说明放在 README。
