# Docs · 版本链规格目录（`docs/specs/`）

本目录按**版本演进**记录 Score Maker Hub 的基线规格与每个版本的增量改动（命名格式：`<major>-<minor>-<patch>.md`）。

> 返回总览：[项目总 README](../../README.md) · 文档索引：[docs/README.md](../README.md) · 架构分模块规格：[openspec/README.md](../../openspec/README.md)

## 双轨规格体系（版本链 + 架构分模块）

本仓库同时通过两条互链、严格同步的规格路线来规范设计与演进：

| 轨道 | 目录 | 命名规范 | 职责 |
| --- | --- | --- | --- |
| **版本链规格** | `docs/specs/` | `<major>-<minor>-<patch>.md` | 记录“某一版本新增/变更了什么”，方便按版本评审、回溯与验收 |
| **架构分模块规格** | `openspec/specs/` | `<module>/spec.md` | 维护各系统模块当前最新全量契约，方便按域设计与实现对齐 |

**同步规则**：每次进入新版本开发前，先新增对应的 `docs/specs/<version>.md` 并同步更新受影响的 `openspec/specs/<module>/spec.md`；文档评审通过后再从 `dev` 拉分支实施。

## 版本索引

| 版本 | 文档 | 状态 | 核心范围 |
| --- | --- | --- | --- |
| **`v0.1.0`** | [0-1-0.md](./0-1-0.md) | 已发布（内测基线） | Docker 5 容器工作台、五大模型与 MusicXML 4.0 / 非重叠延音踏板、GPU 显存自适应、双旗舰主题、串行队列、预览与 ZIP 导出 |
| **`v0.2.0`** | [0-2-0.md](./0-2-0.md) | 已合入 `dev`（待验收） | 文档纯净规范、`pressly/goose` v3 迁移（MySQL + SQLite）、`zh-CN`/`en-US` 国际化、Wails v2 桌面打包与跨平台安装包（Win 自定义目录 / macOS & Linux 默认安装）、`services.sh` 双端同步规范 |
