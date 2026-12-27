# OpenSpec · 分模块规格说明导航

本目录存放 **Score Maker Hub** 的 **OpenSpec 架构分模块规格**，与按版本演进的 **版本链规格** [docs/specs/README.md](../docs/specs/README.md) 构成双轨互链规范体系。

> 返回总览：[项目总 README](../README.md) · 整体文档：[docs/README.md](../docs/README.md)

## 规格索引

| 文件 | 覆盖范围 |
| --- | --- |
| [project.md](./project.md) | 项目总览、技术栈、Docker 与 Wails 双拓扑、跨平台与文档纯净约束、里程碑规划 |
| [specs/workspace-shell/spec.md](./specs/workspace-shell/spec.md) | 折叠侧边栏、页眉与页脚布局、双旗舰硬件主题、霞鹜文楷 + `sivan/heti`（中文限定）、全局过渡与 i18n/桌面壳联动 |
| [specs/dashboard/spec.md](./specs/dashboard/spec.md) | 主页看板 KPI、最近内容、骨架屏、环境条与使用说明入口 |
| [specs/studio/spec.md](./specs/studio/spec.md) | 制作工作台（配置 / 编写 / 预览、XML 标签置顶、双栏实时音符块轨、加载蒙版、目录选择器） |
| [specs/task-queue/spec.md](./specs/task-queue/spec.md) | 严格串行调度、管理页 4 Tab、拖拽排序、停止并接替、导出 ZIP 与双次删除弹窗 |
| [specs/settings-gate/spec.md](./specs/settings-gate/spec.md) | **语言切换（`v0.2.0`）**、主题切换、HF Token 分仓库许可、默认路径与桌面原生目录选择、CUDA 联合检测、**桌面环境诊断与修复（`v0.2.0`）**、权重下载管理与双语使用说明 |
| [specs/model-adapters/spec.md](./specs/model-adapters/spec.md) | 五大模型契约、隔离 venv、GPU 显存自适应、`自带xml` / `适配转xml` 与 `/internal/*` 接口 |
| [specs/db-migrations/spec.md](./specs/db-migrations/spec.md) | **`v0.2.0` 新增**：`pressly/goose` v3 双嵌入方言（MySQL + SQLite）迁移规范、`modernc.org/sqlite`、启动自迁移与 CLI |
| [specs/i18n/spec.md](./specs/i18n/spec.md) | **`v0.2.0` 新增**：`vue-i18n`（`zh-CN` / `en-US`）、Naive UI locale 联动、后端结构化文案键与双语持久化 |
| [specs/desktop-wails-installer/spec.md](./specs/desktop-wails-installer/spec.md) | **`v0.2.0` 新增**：Wails v2 桌面壳、共享 `smh-setup` 安装引导器、Win 自定义目录 NSIS / macOS `.pkg` / Linux `.deb` & `.rpm` 默认安装与非 CUDA 依赖补装矩阵 |
| [specs/ops-scripts/spec.md](./specs/ops-scripts/spec.md) | `scripts/services.ps1` 与 `services.sh` 双端同步规范、打包脚本规划、macOS Bash 3.2 兼容与交付文档清单 |
