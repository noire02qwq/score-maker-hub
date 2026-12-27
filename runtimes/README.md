# Runtimes · Python 最小化无状态执行层

`runtimes/` 是本项目的 **Python 薄运行层**：无业务路由、无数据库、无队列状态，仅通过 **`uv`** 管理隔离虚拟环境并在独立子进程中执行模型推理（任务结束或停止时进程退出，OS 自动 100% 回收 GPU 显存）。

> 返回总览：[项目总 README](../README.md) · 架构边界：[docs/ARCHITECTURE.md](../docs/ARCHITECTURE.md) · 模型契约：[openspec/specs/model-adapters/spec.md](../openspec/specs/model-adapters/spec.md)

## 子模块导航

| 目录 | Python | 职责 | 文档 |
| --- | --- | --- | --- |
| `band/` | `3.12` | `runtime-band` 容器：MuScriptor 0.4.0 多乐器推理 + `--format sheets` / MuseScore 4 CLI 封装 | [band/README.md](./band/README.md) |
| `piano/` | `3.11` | `runtime-piano` 容器：3 个隔离 venv（`duet-transkun` / `bytedance` / `aria`），承载 4 个钢琴模型 | [piano/README.md](./piano/README.md) |
| `common/` | `3.11/3.12` | 零业务路由的共享工具库（显存自适应、CUDA 探测、MusicXML 嫁接制谱、兼容垫片与子进程管理） | [common/README.md](./common/README.md) |

## 内部契约（仅 `/internal/*`）

- `GET /internal/health`：存活与角色检查。
- `GET /internal/capabilities`：返回 `cuda_probe` 联合探测结果与可用 venv 列表。
- `POST /internal/execute`：拉起隔离 venv 子进程并流式输出 NDJSON 进度 / 实时音符事件。
- `POST /internal/cancel/{task_id}`：向子进程组发送终止信号以彻底释放显存。
- `POST /internal/engrave-pdf`（仅 `runtime-band`）：独立子进程调用 MuseScore 4 CLI 将 MusicXML 转为 PDF。

## 为什么拆分为 2 个容器？

1. `muscriptor==0.4.0` 使用 Python 3.12 与新版 PyTorch，且需要承载可选的外部 `MuseScore 4` CLI。
2. `bytedance/piano_transcription` 强约束 **`numpy<2.0`**，而 `duet` / `transkun` / `aria-amt` 可在 Python 3.11 下通过 `uv` 隔离 venv 共用同一基础镜像，兼顾零依赖冲突与最小镜像体积。

## 运行通用单元测试

```powershell
python -m unittest discover -s common -p "test_*.py" -v
```
