# Docs · 整体设计与运维文档索引

本目录面向人类阅读，维护与当前实现严格同步的整体规格、架构、部署、模型与开发文档。

> 返回总览：[项目总 README](../README.md) · 分模块规格：[openspec/README.md](../openspec/README.md)

## 文档清单

| 文档 | 内容概要 | 适合读者 |
| --- | --- | --- |
| [specs/README.md](./specs/README.md) | **版本链规格目录**（按版本记录改动：[0-1-0.md](./specs/0-1-0.md) 基线、[0-2-0.md](./specs/0-2-0.md) 已合入 `dev`），与 `openspec/specs/` 构成双轨体系 | 所有人 |
| [ARCHITECTURE.md](./ARCHITECTURE.md) | 系统拓扑（Docker + Wails 桌面）、分层边界、Python 最小职责红线与 `smh-setup` 安装引导架构 | 开发者 / 架构师 |
| [DEPLOYMENT.md](./DEPLOYMENT.md) | Docker 5 容器部署、双端运维脚本、Wails 桌面跨平台打包与常见故障排查 | 运维 / 使用者 |
| [MODELS.md](./MODELS.md) | 7 个权重目录约定、HF Token 获取与分仓库许可、ModelScope 镜像、完整产物说明 | 使用者 |
| [DEVELOPMENT.md](./DEVELOPMENT.md) | 环境红线、TDD 红-绿-重构、测试命令、原子提交与 Git 分支协作规范 | 贡献者 |

## 推荐阅读路径

- **首次部署使用**：[README.md](../README.md) → [DEPLOYMENT.md](./DEPLOYMENT.md) → [MODELS.md](./MODELS.md)
- **理解项目设计**：[specs/README.md](./specs/README.md) → [ARCHITECTURE.md](./ARCHITECTURE.md) → [openspec/README.md](../openspec/README.md)
- **参与开发贡献**：[CONTRIBUTING.md](../CONTRIBUTING.md) / [AGENTS.md](../AGENTS.md) → [DEVELOPMENT.md](./DEVELOPMENT.md) → 各层 `README.md`（[frontend](../frontend/README.md) / [backend](../backend/README.md) / [runtimes](../runtimes/README.md) / [scripts](../scripts/README.md)）
