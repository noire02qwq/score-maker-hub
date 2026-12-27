# OpenSpec · 分模块规格说明导航

本目录存放 **Score Maker Hub** 的 OpenSpec 分模块规格说明，与面向人类阅读的整体规格书 [docs/SPEC.md](../docs/SPEC.md) 保持同步。

> 返回总览：[项目总 README](../README.md) · 整体文档：[docs/README.md](../docs/README.md)

## 规格索引

| 文件 | 覆盖范围 |
| --- | --- |
| [project.md](./project.md) | 项目总览、技术栈、5 容器端口表、环境红线、许可收窄与里程碑规划 |
| [specs/workspace-shell/spec.md](./specs/workspace-shell/spec.md) | 折叠侧边栏、页眉与页脚布局、双旗舰硬件主题、霞鹜文楷 + `sivan/heti`、全局过渡 |
| [specs/dashboard/spec.md](./specs/dashboard/spec.md) | 主页看板 KPI、最近内容、骨架屏、环境条与使用说明入口 |
| [specs/studio/spec.md](./specs/studio/spec.md) | 制作工作台（配置 / 编写 / 预览、XML 标签置顶、双栏实时音符块轨、加载蒙版、目录选择器） |
| [specs/task-queue/spec.md](./specs/task-queue/spec.md) | 严格串行调度、管理页 4 Tab、拖拽排序、停止并接替、导出 ZIP 与双次删除弹窗 |
| [specs/settings-gate/spec.md](./specs/settings-gate/spec.md) | 主题切换、HF Token 分仓库许可、默认路径、CUDA 联合检测、权重下载管理与使用说明 |
| [specs/model-adapters/spec.md](./specs/model-adapters/spec.md) | 五大模型契约、隔离 venv、GPU 显存自适应、`自带xml` / `适配转xml` 与 `/internal/*` 接口 |
| [specs/ops-scripts/spec.md](./specs/ops-scripts/spec.md) | `scripts/services.ps1` 一键脚本规格与交付文档清单 |
