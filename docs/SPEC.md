# Score Maker Hub · 整体规格书（SPEC v0.1.0）

> 本文档是面向人类阅读的**整体规格书**，与分模块的 [`openspec/specs/`](../openspec/README.md) 保持同步，已与 `v0.1.0` 实际实现完全对齐。

---

## 1. 产品愿景与核心模型

**Score Maker Hub** 是一个聚合 5 种开源钢琴谱与乐队多乐器谱模型的桌面级 Web 工作台，下期规划使用 **Wails v2** 进行全依赖桌面打包安装。所有模型均保证至少输出一份可供 OSMD / MuseScore 阅读的 **`score.musicxml`**。

| 排序 | 模型 | MusicXML | 仓库 / 来源 | 定位 | 鉴权与硬件门控 | 核心产物 |
| --- | --- | --- | --- | --- | --- | --- |
| #1 | **DuET** | `自带xml` | `wei-zeng98/DuET` | 钢琴音频 / 演奏 MIDI → 可读五线谱 | 公开（CC BY-NC 4.0）；CPU/CUDA 均可 | `score.musicxml`, `score.mid`, `performance.mid`, `review.json`, `notes.json`, `score.npz`, `frames.csv`, `report.json`（可选 `score.pdf`） |
| #2 | **MuScriptor** | `自带xml` | `muscriptor/muscriptor` | 乐队/多乐器全曲实时扒谱（支持 `--format sheets`） | **强依赖 `HF_TOKEN`**（CC BY-NC 4.0 Gated）；`large` 自动半精度适配 8 GB+ CUDA | `score.musicxml`, `transcription.mid`, `score.mid`, `notes.json`, `beat_grid.json`, `report.json`（有 MuseScore 4 时额外输出 `full_score.pdf` 与分谱/六线谱 PDF） |
| #3 | **Transkun** | `适配转xml` | `Yujia-Yan/Transkun` | 高精度钢琴音频 → 演奏 MIDI | 公开（MIT）；CPU/CUDA 均可 | `score.musicxml`, `transcription.mid`, `notes.json`（有 CC64 时含 `pedals.json`）, `report.json` |
| #4 | **ByteDance Piano** | `适配转xml` | `bytedance/piano_transcription` | 高分辨率钢琴 + 踏板（CC64）转录 | 公开（CC BY 4.0）；独立 `numpy<2.0` venv | `score.musicxml`（含游标对齐延音踏板）, `transcription.mid`, `notes.json`, `pedals.json`, `report.json` |
| #5 | **Aria-AMT** | `适配转xml` | `EleutherAI/aria-amt` | Seq2Seq 鲁棒钢琴转录 | 公开；**刚需 CUDA**（`q8` 需 BF16） | `score.musicxml`, `transcription.mid`, `notes.json`（有 CC64 时含 `pedals.json`）, `aria.log`, `transcribe.log`, `report.json` |

---

## 2. 视觉主题与中文排版

### 2.1 双旗舰硬件灵感主题

| 主题 ID | 中文名称 | 灵感硬件 | 主色系 | 核心色板 Tokens |
| --- | --- | --- | --- | --- |
| **`nord-stage`**（默认） | Nord Stage 4（浅色） | Clavia Nord Stage 4 舞台电钢琴 | **红 / 白 / 灰** | 底色 `#D4D8E0` · 卡片 `#EAECEF` · 次级 `#DCE0E8` · 边框 `#BCC2CE` · 正文 `#181A1F` · 辅文 `#4B505C` · 主色 **Nord Red** `#C8102E` · 页眉红底白字渐变 `#B5122B → #D41936` · 侧边栏 `#BC122D → #9B0D23` |
| **`yamaha-montage`** | Yamaha Montage M8x（深色） | Yamaha Montage M8x 旗舰合成器 | **黑 / 蓝 / 白** | 底色 `#0B0D11` · 卡片 `#131720` · 次级 `#1A202C` · 边框 `#263042` · 正文 `#F4F7FB` · 辅文 `#94A3B8` · 主色 **Super Knob Blue** `#2998FF` · 页眉蓝调渐变 `#0B3B75 → #1D75CC` · 高亮 `#38BDF8` |

- 同时支持 `system`（跟随操作系统明暗自动映射），兼容历史值 `light` → `nord-stage`、`dark` → `yamaha-montage`。
- 品牌图标为定制 **Nord Lead 合成器 + 高音谱号** SVG（`frontend/public/favicon.svg`），用于 Favicon 与侧边栏左上角。

### 2.2 字体、排版与动效规范
- 全站主字体：**霞鹜文楷（`LXGW WenKai`）**，通过 `@fontsource/lxgw-wenkai` 本地打包，离线可用。
- 中文正文排版：**`sivan/heti`**，仅作用于 `.heti.smh-prose` 正文说明容器，严格隔离于 Naive UI 控件之外。
- 过渡动效：全局接入 `NLoadingBarProvider` 路由进度条、页面淡入（`smh-page-fade`）、制作 Tab 方向滑动（`smh-slide-left/right`）、表单/预览平滑切换（`smh-fade-fast`）及管理列表 `TransitionGroup`（`smh-list`），并兼容 `prefers-reduced-motion`。

---

## 3. 页面与功能规格

### 3.1 全局侧边栏导航壳与统一页眉
- **无双重标题**：取消独立全局顶栏，各页面使用居中的统一 `AppPageHeader`（浅色红底白字、深色蓝调渐变），承载本页 Tab 与右侧快捷按钮。
- **侧边栏**：导航项为 **主页 / 制作 / 管理 / 设置**；展开 `216px` / 收起 `64px`（仅图标），状态持久化。
- **侧边栏底部**：显示后端在线状态点与存储模式、当前主题名、明暗快捷切换按钮与**纯图标收起/展开按钮**。

### 3.2 主页看板（`/`，单屏自适应）
- **「开始制谱」大按钮**（视觉主焦点），点击新建草稿并跳转制作页「配置」Tab。
- 页眉与环境卡片提供**「使用说明」**入口，直达 `/settings#user-guide` 并平滑滚动定位。
- 3 张 KPI 统计卡片：**配置中**、**排队运行中**、**已完成**（点击直达管理页对应 Tab）。
- 最近内容区展示各状态最近条目（首次加载展示 Naive UI `<NSkeleton>`，1.5s 静默轮询无闪烁）。
- 环境就绪状态条：CUDA 联合状态、HF Token 状态、本地权重就绪数、默认前端端口 `947`。

### 3.3 制作工作台（`/studio`，单屏自适应）
页眉左侧固定 3 个 Tab：**配置 / 编写 / 预览**；右侧固定 **新建 / 回主页** 按钮。
- **工作区加载蒙版**：切换/打开运行中或已完成任务时立即清空旧任务并覆盖半透明毛玻璃蒙版（缩窄 `loading-animation.gif` + 循环逐字「正在加载工作区...」+ 旋转 `<NSpin>`），彻底杜绝旧任务闪现与竞态。
1. **配置**：5 大模型卡片（`DuET`、`MuScriptor` 置顶并标「`自带xml`」，其余标「`适配转xml`」；实时应用 Token / CUDA 门控与权重提示）；上传音频（DuET 额外支持 `.mid/.midi`），**任务名自动取文件名去后缀**；内置安全目录选择器（Docker/Web 模式禁用「打开系统资源管理器」）；运行中点击任意模型可直接新建下一条任务并排队。
2. **编写**：渲染对应模型专属参数表单（全部参数配备 `?` 悬停帮助提示）。**MuScriptor** 采用**左右双栏自适应布局**（左参数表单、右执行状态 + **单个** `ResizeObserver` 自适应实时音符块轨 Canvas）。点击「开始运行」加入全局串行队列，离开页面仍后台运行。
   - **API**：`GET /api/v1/models/muscriptor/instruments`、`GET /api/v1/tasks/{id}/events`（SSE + 历史回放）、`POST /internal/execute`、`POST /internal/cancel/{task_id}`、`POST /internal/engrave-pdf`。
3. **预览**：左侧递归**产物文件树**；顶部**导出成果 ZIP**；右侧按类型自适应预览：MIDI 音频播放 + `ResizeObserver` 钢琴卷帘（点击单音试听）、PDF 阅读器、OSMD 矢量五线谱（独立内部滚动）、原音频试听、JSON/CSV（`flex-height`）/文本预览。
   - **API**：`GET /api/v1/tasks/{id}/artifacts/tree`、`GET /api/v1/tasks/{id}/artifacts/file?path=...`（Range + 防路径穿越）、`GET /api/v1/tasks/{id}/artifacts/zip`。

### 3.4 任务管理（`/manage`）
页眉左侧固定 4 个 Tab：**全部 / 配置中 / 排队运行中 / 已完成**（带实时角标）。
- **严格全局串行调度**：任意时刻最多 1 条 `running`（保护 8 GB 显存）。
- **排队运行中**：`running` 锁定置顶不可拖动；`queued` 支持**拖拽排序**与上下移按钮并持久化（`TransitionGroup` 平移动画）。
- **停止任务**：停止 `queued` 退回配置中；停止 `running` 终止子进程彻底释放显存、退回配置中并**立即自动启动下一条**。
- **已完成操作**：提供「去预览」与**「导出 ZIP」**按钮。
- **删除条目（双次弹窗）**：第 1 步选择仅删记录或同时删除输出目录；第 2 步展示任务名、路径与警示，确认后执行。
- **API**：`GET /api/v1/dashboard`、`GET/POST /api/v1/tasks`、`GET/PUT/DELETE /api/v1/tasks/{id}`、`POST /api/v1/tasks/{id}/start`、`POST /api/v1/tasks/{id}/stop`、`PUT /api/v1/queue/reorder`。

### 3.5 设置页（`/settings`，全局滚动）
- **外观主题**：`nord-stage` / `yamaha-montage` / `system`，带色板预览条。
- **HF Token 与镜像源**：密文保存/清除、镜像源切换（`https://hf-mirror.com` / 官方）、获取 Token 与**分别同意 Small / Medium / Large 许可**外链。
- **默认输出路径**：内置安全目录选择器（`/api/v1/fs/dirs`、`/api/v1/fs/mkdir`）与 Docker 宿主机挂载根说明。
- **本机 CUDA 联合检测**：汇总 `nvidia-smi` + 运行时隔离 venv `torch.cuda.is_available()`，附驱动 / CUDA / Container Toolkit 下载链接。
- **模型权重下载管理**：7 个权重条目状态、进度（兼容 Zenodo chunked 传输估算）、本地路径与许可；MuScriptor 国内镜像使用 ModelScope CDN；支持单下/批量/取消。
- **详细使用说明（`#user-guide`）**：包含快速上手、五大模型对比与 MusicXML 支持表、GPU 显存自适应与串行队列机制、数据目录与常见问题排查。

---

## 4. 系统架构、运行时显存与数据层

- **5 容器编排（固定项目名 `score-maker-hub`）**：
  - `frontend`（Nginx + Vue 3 / Naive UI）：宿主机 **`947`** → `:80`
  - `backend`（Go 1.25 Kratos v2）：宿主机 `24000` → `:8000`
  - `mysql`（MySQL 8.0）：宿主机 `127.0.0.1:24306` → `:3306`
  - `runtime-band`（Python 3.12 + `uv` + MuScriptor + MuseScore 4 CLI，`shm_size: "2gb"`）：宿主机 `24201` → `:8201`
  - `runtime-piano`（Python 3.11 + `uv` 多隔离 venv，`shm_size: "2gb"`）：宿主机 `24202` → `:8202`
- **GPU 显存自适应**：两运行时默认注入 `PYTORCH_CUDA_ALLOC_CONF=expandable_segments:True`；`runtimes/common/gpu_memory.py` 支持低峰值加载（MuScriptor Large 实测 8 GB 显卡峰值 **2.55 GB**）、分段/批大小降档与 OOM 自动回退 CPU。
- **共享非推理制谱模块**：`runtimes/common/midi_to_musicxml.py` 嫁接自 DuET `readable`，提供完整 `score.musicxml` 兜底生成与**真实游标对齐的非重叠延音踏板记号**。
- **分层与边界**：详见 [docs/ARCHITECTURE.md](./ARCHITECTURE.md)。
- **核心数据库表**：`tasks`（含 `queue_order` 与 `model_config_json`）、`app_settings`。Go `pkg/data` 面向接口抽象，下期 Wails 桌面版无缝切换 SQLite。

---

## 5. 一键脚本与工程规范

- **统一脚本**：`scripts/services.ps1` 支持 `deps` / `cuda` / `build` / `up` / `down` / `restart` / `status` / `logs` / `weights`（前端 **`pnpm`**，后端 Go，Python `uv`）。
- **磁盘红线**：全程严禁向 C 盘安装全局依赖；缓存落入 `.cache/`；缺失工具装至 `D:\Tools`。
- **大文件忽略**：模型本体（`data/models/`）、上传音频、输出产物与缓存均被 `.gitignore` 忽略。
- **开发纪律**：TDD 红-绿-重构 + 原子提交 + 实时推送；Git 分支流 `master`（发版）/ `dev`（集成）/ `feat/*` & `fix/*`（开发）。
- **开源许可**：源代码 **Apache License 2.0**；MuScriptor 与 DuET 官方权重为 **CC BY-NC 4.0**（非商用），不随仓库分发。
