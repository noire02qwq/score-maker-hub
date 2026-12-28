# OpenSpec：`score-maker-hub` 项目总览与架构约束

> 返回导航：[openspec/README.md](./README.md) · 返回总览：[项目总 README](../README.md) · 版本链规格：[docs/specs/README.md](../docs/specs/README.md)（[v0.1.0](../docs/specs/0-1-0.md) · [v0.2.0](../docs/specs/0-2-0.md)）

## 1. 项目目标

打造一个聚合 **5 种开源钢琴谱与乐队多乐器谱模型** 的桌面级 Web / 原生桌面工作台（已发布基线 **`v0.1.0` 内测版**；规划中 **`v0.2.0`**）。所有模型产物均保证至少包含一份可读的 `score.musicxml`：
- **DuET**（`wei-zeng98/DuET`，`自带xml`）：钢琴音频/演奏 MIDI → 可读五线谱 MusicXML + MIDI
- **MuScriptor**（`muscriptor/muscriptor`，`自带xml`）：多乐器/乐队全曲实时扒谱（SSE 音符块轨、乐器约束、small/medium/large、`--format sheets`）
- **Transkun**（`Yujia-Yan/Transkun`，`适配转xml`）：高精度钢琴音频 → MIDI + MusicXML
- **ByteDance Piano Transcription**（`bytedance/piano_transcription`，`适配转xml`）：高分辨率钢琴 + 延音踏板转录 + 含踏板 MusicXML
- **Aria-AMT**（`EleutherAI/aria-amt`，`适配转xml`）：鲁棒 Seq2Seq 钢琴转录 + MusicXML

**`v0.2.0` 核心演进目标**：
1. 全面落地 **`pressly/goose` v3** 数据库迁移（MySQL + SQLite 双嵌入方言）。
2. 新增前端 **`vue-i18n` 国际化**（`zh-CN` / `en-US`，设置页实时切换并持久化）。
3. 交付 **Wails v2 独立桌面应用与跨平台安装包**（Windows NSIS 支持自定义安装目录；macOS `.pkg` 与 Linux `.deb`/`.rpm` 走系统默认安装；自动检测并补装除 CUDA 外全部依赖）。
4. 建立 **PowerShell ↔ macOS/Linux Shell 运维脚本双端同步规范** 与 **文档纯净规范**。

## 2. 技术栈与职责边界

- **前端 (`frontend/`)**：Vite 6 + TypeScript 5.7 + Vue 3.5 + Naive UI 2.41 + Pinia 3.0 + Vue Router + `vue-i18n`（`v0.2.0`）（`pnpm`）；`nord-stage` / `yamaha-montage` 双主题；**霞鹜文楷** + **sivan/heti**（仅作用于 `zh-CN` 下 `.heti.smh-prose` 正文容器）。
- **后端 (`backend/`)**：Go 1.25 + **Kratos v2** + **`pressly/goose` v3**（`v0.2.0`）；负责**全部**对外 `/api/v1/*` 路由、任务状态机、严格串行调度、拖拽排序、停止/回退/显存回收协调、双次删除、安全目录浏览、产物文件树扫描、ZIP 流式打包、HF Token 与 CUDA 门控、模型权重目录与下载管理。
- **数据库**：
  - Docker 版：**MySQL 8.0**（Goose 自动迁移，替代静态 `initdb.d` 挂载）。
  - Wails 桌面版（`v0.2.0`）：嵌入式 **SQLite**（纯 Go 零 CGO `modernc.org/sqlite` + WAL + Goose `sqlite3` 方言）。
  - 本地开发：`-Mock` 模式内存仓储。
- **桌面壳与安装引导器（`v0.2.0`）**：
  - `desktop/`：**Wails v2**（内嵌 `frontend/dist` + 进程内 Go Kratos + 受管本地 Python 子进程）。
  - `installer/bootstrapper/`：共享 Go 引导器 **`smh-setup`**（Win NSIS 自定义目录 / macOS `.pkg` / Linux `.deb` & `.rpm` 系统默认安装）。
- **Python 运行时 (`runtimes/`)**：**`uv` 管理、最小化无状态薄执行器**，不含业务路由，只暴露 `/internal/*` 接口，独立子进程推理 + GPU 显存自适应。
- **运维脚本 (`scripts/`)**：Windows PowerShell (`*.ps1`) 与 macOS/Linux Bash (`*.sh`) 双端同步维护。

## 3. 双部署拓扑

### 3.1 Docker 5 容器拓扑（v0.1.0 已交付）

```mermaid
flowchart LR
    U[浏览器] --> FE[frontend<br/>Nginx + Vue3 + NaiveUI<br/>:947 -> :80]
    FE -->|/api & SSE| BE[backend<br/>Go Kratos v2 + Goose<br/>:24000 -> :8000]
    BE --> DB[(mysql<br/>MySQL 8.0<br/>127.0.0.1:24306 -> :3306)]
    BE --> W1[runtime-band<br/>Python 3.12 + uv + shm 2G<br/>MuScriptor + 可选 MuseScore 4<br/>:24201 -> :8201]
    BE --> W2[runtime-piano<br/>Python 3.11 + uv + shm 2G<br/>DuET / Transkun / ByteDance / Aria-AMT<br/>:24202 -> :8202]
```

### 3.2 Wails v2 独立桌面拓扑（v0.2.0 新增）

```mermaid
flowchart LR
    WV[Wails v2 原生 WebView<br/>内嵌 frontend/dist] -->|"127.0.0.1:<port> & 原生绑定"| BE[进程内 Go Kratos 后端<br/>Goose 自动迁移]
    BE --> SQ[(SQLite WAL<br/>modernc.org/sqlite<br/>data/score_maker_hub.db)]
    BE -->|"受管本地子进程"| RB[runtime-band<br/>SMH_VENVS_DIR/band]
    BE -->|"受管本地子进程"| RP[runtime-piano<br/>SMH_VENVS_DIR/piano-*]
```

## 4. 端口分配（Docker / 本地开发默认）

| 服务 | 宿主机端口 | 容器端口 | 说明 |
| --- | --- | --- | --- |
| `frontend` | **`947`** | `80` | 前端访问入口 `http://localhost:947` |
| `backend` | `24000` | `8000` | Go Kratos API |
| `runtime-band` | `24201` | `8201` | MuScriptor + MuseScore 4 渲染 |
| `runtime-piano` | `24202` | `8202` | DuET / Transkun / ByteDance / Aria-AMT |
| `mysql` | `24306` | `3306` | 仅绑定 `127.0.0.1` |
| Vite Dev | `5175` | — | 本地前端开发服务器 |

> 默认端口避开 Windows 常见排除端口段 `12400–13334` 与常见本地开发端口。桌面版运行期后端与两个本地运行时均仅绑定 `127.0.0.1` 动态/配置回环端口。

## 5. 环境红线、工程纪律与许可收窄

1. **已分区 Windows 开发机严禁向 C 盘安装任何全局依赖**（未分区 Windows 或 macOS / Linux 开发机不受此限）：复用本机 Go/Node/Docker/Conda；缓存落入 `.cache/`；已分区 Windows 缺失工具装入非系统盘（如 `D:\Tools`）。
2. **大文件忽略**：模型权重、上传音频、输出产物与缓存均由 `.gitignore` 忽略；模型权重不打入桌面安装包。
3. **开源许可收窄**：源码统一采用 **Apache License 2.0**。`MuseScore 4`（GPL-3.0）仅作为独立外部 CLI 子进程调用，不打入安装包。`MuScriptor`、`DuET` 官方权重为 **CC BY-NC 4.0**（非商用），不随仓库或安装包分发。
4. **跨平台运维脚本双端同步规范（强制）**：`scripts/` 下所有 PowerShell 脚本（`.ps1`）必须同步维护等价的 macOS/Linux Bash 脚本（`.sh`，兼容 macOS Bash 3.2 与 Debian/Fedora Bash 5.x），并在同一分支/提交集中同步变更。
5. **文档纯净规范（强制）**：本项目所有文档、注释、脚本与配置必须保持完全自包含，严禁提及任何已废弃的历史原型项目或硬编码本地原型路径。
6. **双轨规格文档规范（强制）**：本仓同时维护 **版本链规格**（`docs/specs/<major>-<minor>-<patch>.md`）与 **架构分模块规格**（`openspec/specs/<module>/spec.md`）。新版本开发前须先新增版本链文档并同步更新受影响的 OpenSpec 模块，双轨互链，并与 [docs/ARCHITECTURE.md](../docs/ARCHITECTURE.md) 及各层 `README.md` 随代码同步演进。
7. **TDD 红-绿-重构与分支工作流**：每步从 `dev` 拉出独立分支开发，先红后绿、原子提交并推送；测试跑完后合回 `dev`，最终在 `dev` 上验收。

## 6. 里程碑状态

| 阶段 | 状态 | 目标 |
| --- | --- | --- |
| **M0–M4** | 已合入 `dev` / `master` | 骨架、设置与门控、串行队列与看板、双运行时推理、产物预览与 ZIP 导出 |
| **`v0.1.0`（内测版）** | **已发布 Release** | GPU 显存自适应、全模型 MusicXML 4.0 与非重叠延音踏板、统一页眉/双主题/过渡优化、加载蒙版、使用说明与规范化文档 |
| **`v0.2.0`** | **已合入 `dev`（待验收）** | 文档纯净清理、`pressly/goose` v3 迁移（MySQL + SQLite）、`zh-CN`/`en-US` 国际化、`scripts/services.sh` 双端同步、Wails v2 桌面打包与跨平台安装包（Win 自定义目录 / macOS & Linux 默认安装） |
