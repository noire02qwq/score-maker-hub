# OpenSpec：`score-maker-hub` 项目总览与架构约束

## 1. 项目目标

打造一个聚合 **5 种开源钢琴谱与乐队多乐器谱模型** 的桌面级 Web 工作台，支持：
- **DuET**（`wei-zeng98/DuET`）：钢琴音频/演奏 MIDI → 可读五线谱 MusicXML + MIDI
- **MuScriptor**（`muscriptor/muscriptor`）：多乐器/乐队全曲实时扒谱（SSE 音符块轨、乐器约束、small/medium/large）
- **Transkun**（`Yujia-Yan/Transkun`）：高精度钢琴音频 → 演奏 MIDI
- **ByteDance Piano Transcription**（`bytedance/piano_transcription`）：高分辨率钢琴 + 延音踏板转录
- **Aria-AMT**（`EleutherAI/aria-amt`）：鲁棒 Seq2Seq 钢琴转录

下期规划使用 **Wails v2** 进行全依赖桌面打包安装。

## 2. 技术栈与职责边界

- **前端 (`frontend/`)**：Vite + TypeScript + Vue 3 + Naive UI + Pinia + Vue Router；明暗双主题；**霞鹜文楷**（`@fontsource/lxgw-wenkai`）+ **sivan/heti**（仅作用于 `.heti` 中文正文容器）。
- **后端 (`backend/`)**：Go 1.25 + **Kratos v2**；负责**全部**对外 REST/SSE 路由、任务状态机、严格串行调度、拖拽排序、停止/回退/显存回收协调、双次删除、产物文件树扫描、ZIP 流式打包、HF Token 与 CUDA 门控、模型权重目录与下载管理。
- **数据库**：Docker 版使用 **MySQL 8.0**（持久化任务、队列顺序与系统设置）。Go `backend/pkg/data` 面向仓储接口（`TaskRepo`, `SettingRepo`）抽象，下期 Wails 桌面版无缝切换纯 Go SQLite 驱动；本地 `-Mock` 模式支持内存仓储。
- **Python 运行时 (`runtimes/`)**：**`uv` 管理、最小化无状态薄执行器**，不含业务路由，只暴露内部 `/internal/*` 接口，并以子进程方式执行推理以确保任务结束/停止时 100% 释放显存。

## 3. Docker 5 容器拓扑

```mermaid
flowchart LR
    U[浏览器 / 下期 Wails] --> FE[frontend<br/>Nginx + Vue3 + NaiveUI<br/>:947 -> :80]
    FE -->|/api & SSE| BE[backend<br/>Go Kratos v2<br/>:24000 -> :8000]
    BE --> DB[(mysql<br/>MySQL 8.0<br/>127.0.0.1:24306 -> :3306)]
    BE --> W1[runtime-band<br/>Python 3.12 + uv + MuScriptor + MuseScore 4<br/>:24201 -> :8201]
    BE --> W2[runtime-piano<br/>Python 3.11 + uv 多隔离 venv<br/>DuET / Transkun / ByteDance / Aria-AMT<br/>:24202 -> :8202]
```

## 4. 端口分配（避开已知冲突）

| 服务 | 宿主机端口 | 容器端口 | 说明 |
| --- | --- | --- | --- |
| `frontend` | **`947`** | `80` | 用户指定前端访问入口 `http://localhost:947` |
| `backend` | `24000` | `8000` | Go Kratos API |
| `runtime-band` | `24201` | `8201` | MuScriptor + MuseScore 4 渲染 |
| `runtime-piano` | `24202` | `8202` | DuET / Transkun / ByteDance / Aria-AMT |
| `mysql` | `24306` | `3306` | 仅绑定 `127.0.0.1` |
| Vite Dev | `5175` | — | 本地前端开发服务器 |

> 避开 Windows 排除端口 `12400–13334`、`muscriptor-gui`（8080/18000/8222/5173）、`duet-gui`（14080/19000/9222/5174）。

## 5. 环境红线、工程纪律与许可收窄

1. **严禁向 C 盘安装任何全局依赖**：复用本机 Go（`D:\dev\go`）、Node/pnpm、Docker、Conda；项目缓存落入 `.cache/`，缺失的全局工具（如 `pnpm`、`uv`）统一装入 `D:\Tools`。
2. **大文件忽略**：模型权重、上传音频、输出产物与缓存均由 `.gitignore` 忽略，禁止入库。
3. **开源许可收窄**：源码统一采用 **Apache License 2.0**（对齐 `bytedance/piano_transcription`、`EleutherAI/aria-amt`）。`MuseScore 4`（GPL-3.0）仅作为外部 CLI 子进程调用。`MuScriptor`、`DuET` 官方权重为 **CC BY-NC 4.0**（非商用），不随仓库分发。
4. **整体规格同步**：除分模块 `openspec/specs/` 外，每阶段必须同步维护面向人类阅读的整体规格书 [docs/SPEC.md](../docs/SPEC.md) 与架构边界文档 [docs/ARCHITECTURE.md](../docs/ARCHITECTURE.md)。
5. **TDD 红-绿-重构与及时分批提交**：功能代码开发严格遵循 Red → Green → Refactor（先写失败测试确认变红，再实现代码使其变绿）；每个独立子任务完成后及时做语义化原子提交，避免巨型提交。

## 6. Git 分支协作规范

- `master`：规格文档与稳定里程碑版本。
- `dev`：开发集成分支（拍板 OpenSpec 后从 `master` 拉出）。
- `feat/<phase>` / `fix/<issue>`：每阶段从 `dev` 拉出新分支开发，验收通过后合回 `dev`。

## 7. 里程碑规划

| 阶段 | 分支 | 目标 |
| --- | --- | --- |
| **M0** | `feat/scaffold` | Monorepo 骨架、Go Kratos + MySQL/Memory、Vue3/NaiveUI/`heti`/霞鹜文楷、`uv` 运行时壳、5 容器 Compose、一键脚本与文档 |
| **M1** | `feat/shell-settings-gate` | 完整侧边栏与双主题、设置页（HF Token / 默认路径 / CUDA 联合检测 / 模型权重下载管理）、能力门控全链路 |
| **M2** | `feat/queue-manage-dashboard` | MySQL 持久化、严格串行调度器、管理页 4 Tab（拖拽排队、停止退回配置中并拉起下一条、双次删除弹窗）、主页看板 |
| **M3** | `feat/studio-runtimes` | `runtime-band`（MuScriptor + 实时音符块轨 SSE + MuseScore 4）与 `runtime-piano`（4 模型多 venv 子进程执行）接入制作页 |
| **M4** | `feat/preview-export-polish` | 产物文件树、MIDI 播放 + 钢琴卷帘、PDF/OSMD/音频/数据预览、一键导出 ZIP、全栈验收 |
