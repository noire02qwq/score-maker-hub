# Docs · 整体设计与运维文档索引

本目录面向人类阅读，维护与当前实现严格同步的整体规格、架构、部署、模型与开发文档。

> 返回总览：[项目总 README](../README.md) · 分模块规格：[openspec/README.md](../openspec/README.md)

## 文档清单

| 文档 | 内容概要 | 适合读者 |
| --- | --- | --- |
| [SPEC.md](./SPEC.md) | 整体产品规格书（模型能力、双主题配色、页面与交互、API 与数据层） | 所有人 |
| [ARCHITECTURE.md](./ARCHITECTURE.md) | 系统拓扑、前后端分层、Python 最小职责红线、共享非推理制谱模块与 Wails 演进 | 开发者 / 架构师 |
| [DEPLOYMENT.md](./DEPLOYMENT.md) | Docker 5 容器部署、端口表、GPU 自动探测、单服务重建与常见故障排查 | 运维 / 使用者 |
| [MODELS.md](./MODELS.md) | 7 个权重目录约定、HF Token 获取与分仓库许可、ModelScope 镜像、完整产物说明 | 使用者 |
| [DEVELOPMENT.md](./DEVELOPMENT.md) | 环境红线、TDD 红-绿-重构、测试命令、原子提交与 Git 分支协作规范 | 贡献者 |

## 推荐阅读路径

- **首次部署使用**：[README.md](../README.md) → [DEPLOYMENT.md](./DEPLOYMENT.md) → [MODELS.md](./MODELS.md)
- **理解项目设计**：[SPEC.md](./SPEC.md) → [ARCHITECTURE.md](./ARCHITECTURE.md) → [openspec/README.md](../openspec/README.md)
- **参与开发贡献**：[DEVELOPMENT.md](./DEVELOPMENT.md) → 各层 `README.md`（[frontend](../frontend/README.md) / [backend](../backend/README.md) / [runtimes](../runtimes/README.md) / [scripts](../scripts/README.md)）
