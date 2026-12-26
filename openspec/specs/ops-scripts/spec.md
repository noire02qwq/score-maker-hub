# Spec: 一键运维脚本与文档（`ops-scripts`）

## 1. 统一入口：`scripts/services.ps1`

模块拆分为 `scripts/lib/{Common.ps1, Uv.ps1, Cuda.ps1, Docker.ps1, Weights.ps1}`。

| 命令 | 行为 |
| --- | --- |
| `deps` | 复用本机 Go/Node/Docker；缺失 `pnpm`/`uv` 自动装入 `D:\Tools`；缓存定向 `.cache/`；执行前端 `pnpm install`、后端 `go mod download`、运行时 `uv` 同步 |
| `cuda` | 输出本机 `nvidia-smi`、Docker GPU 探针结果与运行时 PyTorch CUDA 校验 |
| `build [-Gpu \| -CpuOnly]` | 构建 5 容器镜像（支持国内源加速） |
| `up [-Mode auto\|docker\|local] [-Gpu] [-Build] [-Mock]` | `-Gpu` 通过双校验才叠加 `docker-compose.gpu.yml`；启动后轮询就绪并打印 `http://localhost:947` |
| `down` | 使用固定项目名 `score-maker-hub`，仅停止本项目容器与本地进程 |
| `restart [-Mode ...] [-Gpu]` | `down` 后 `up` |
| `status` | 展示容器/进程状态与后端 `/api/v1/health` |
| `logs [service] [-Follow]` | 查看日志 |
| `weights [model\|all\|status] [-Source hf-mirror\|hf]` | 预下载、校验或查看 `data/models/` 下全部模型权重状态 |

## 2. 交付文档
- `README.md`
- `docs/DEPLOYMENT.md`
- `docs/MODELS.md`
- `docs/DEVELOPMENT.md`
- `THIRD_PARTY_NOTICES.md`
