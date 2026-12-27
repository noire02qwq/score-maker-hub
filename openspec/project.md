# OpenSpec：`score-maker-hub` 项目总览与架构约束

> 返回导航：[openspec/README.md](./README.md) · 返回总览：[项目总 README](../README.md) · 整体规格：[docs/SPEC.md](../docs/SPEC.md)

## 1. 项目目标

打造一个聚合 **5 种开源钢琴谱与乐队多乐器谱模型** 的桌面级 Web 工作台（当前版本 **`v0.1.0` 内测版**），所有模型产物均保证至少包含一份可读的 `score.musicxml`：
- **DuET**（`wei-zeng98/DuET`，`自带xml`）：钢琴音频/演奏 MIDI → 可读五线谱 MusicXML + MIDI
- **MuScriptor**（`muscriptor/muscriptor`，`自带xml`）：多乐器/乐队全曲实时扒谱（SSE 音符块轨、乐器约束、small/medium/large、`--format sheets`）
- **Transkun**（`Yujia-Yan/Transkun`，`适配转xml`）：高精度钢琴音频 → MIDI + MusicXML
- **ByteDance Piano Transcription**（`bytedance/piano_transcription`，`适配转xml`）：高分辨率钢琴 + 延音踏板转录 + 含踏板 MusicXML
- **Aria-AMT**（`EleutherAI/aria-amt`，`适配转xml`）：鲁棒 Seq2Seq 钢琴转录 + MusicXML

下期规划使用 **Wails v2** 进行全依赖桌面打包安装。

## 2. 技术栈与职责边界

- **前端 (`frontend/`)**：Vite 6 + TypeScript 5.7 + Vue 3.5 + Naive UI 2.41 + Pinia 3.0 + Vue Router（`pnpm`）；`nord-stage` / `yamaha-montage` 双主题；**霞鹜文楷** + **sivan/heti**（仅作用于 `.heti.smh-prose` 正文容器）。
- **后端 (`backend/`)**：Go 1.25 + **Kratos v2**；负责**全部**对外 `/api/v1/*` 路由、任务状态机、严格串行调度、拖拽排序、停止/回退/显存回收协调、双次删除、安全目录浏览、产物文件树扫描、ZIP 流式打包、HF Token 与 CUDA 门控、模型权重目录与下载管理。
- **数据库**：Docker 版使用 **MySQL 8.0**（`TaskRepo`, `SettingRepo` 接口抽象，下期 Wails 无缝切换 SQLite；本地 `-Mock` 模式支持内存仓储）。
- **Python 运行时 (`runtimes/`)**：**`uv` 管理、最小化无状态薄执行器**，不含业务路由，只暴露 `/internal/*` 接口，独立子进程推理 + GPU 显存自适应。

## 3. Docker 5 容器拓扑

```mermaid
flowchart LR
    U[浏览器 / 下期 Wails] --> FE[frontend<br/>Nginx + Vue3 + NaiveUI<br/>:947 -> :80]
    FE -->|/api & SSE| BE[backend<br/>Go Kratos v2<br/>:24000 -> :8000]
    BE --> DB[(mysql<br/>MySQL 8.0<br/>127.0.0.1:24306 -> :3306)]
    BE --> W1[runtime-band<br/>Python 3.12 + uv + shm 2G<br/>MuScriptor + 可选 MuseScore 4<br/>:24201 -> :8201]
    BE --> W2[runtime-piano<br/>Python 3.11 + uv + shm 2G<br/>DuET / Transkun / ByteDance / Aria-AMT<br/>:24202 -> :8202]
```

## 4. 端口分配（避开已知冲突）

| 服务 | 宿主机端口 | 容器端口 | 说明 |
| --- | --- | --- | --- |
| `frontend` | **`947`** | `80` | 前端访问入口 `http://localhost:947` |
| `backend` | `24000` | `8000` | Go Kratos API |
| `runtime-band` | `24201` | `8201` | MuScriptor + MuseScore 4 渲染 |
| `runtime-piano` | `24202` | `8202` | DuET / Transkun / ByteDance / Aria-AMT |
| `mysql` | `24306` | `3306` | 仅绑定 `127.0.0.1` |
| Vite Dev | `5175` | — | 本地前端开发服务器 |

> 避开 Windows 排除端口 `12400–13334`、`muscriptor-gui`（8080/18000/8222/5173）、`duet-gui`（14080/19000/9222/5174）。

## 5. 环境红线、工程纪律与许可收窄

1. **严禁向 C 盘安装任何全局依赖**：复用本机 Go/Node/Docker/Conda；缓存落入 `.cache/`；缺失工具装入 `D:\Tools`。
2. **大文件忽略**：模型权重、上传音频、输出产物与缓存均由 `.gitignore` 忽略。
3. **开源许可收窄**：源码统一采用 **Apache License 2.0**。`MuseScore 4`（GPL-3.0）仅作为独立外部 CLI 子进程调用。`MuScriptor`、`DuET` 官方权重为 **CC BY-NC 4.0**（非商用），不随仓库分发。
4. **文档同步**：整体规格书 [docs/SPEC.md](../docs/SPEC.md)、架构边界 [docs/ARCHITECTURE.md](../docs/ARCHITECTURE.md) 与各层 `README.md` 随代码变更同步更新。
5. **TDD 红-绿-重构与原子提交**：先红后绿、及时分批提交并实时推送远端。

## 6. 里程碑状态

| 阶段 | 状态 | 目标 |
| --- | --- | --- |
| **M0–M4** | 已合入 `dev` / `master` | 骨架、设置与门控、串行队列与看板、双运行时推理、产物预览与 ZIP 导出 |
| **`v0.1.0`（内测版）** | **已发布 Release** | GPU 显存自适应、全模型 MusicXML 4.0 与非重叠延音踏板、统一页眉/双主题/过渡优化、加载蒙版、使用说明与规范化文档 |
