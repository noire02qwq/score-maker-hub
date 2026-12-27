# Spec: 一键运维脚本与文档（`ops-scripts`）

> 返回导航：[openspec/README.md](../../README.md) · 部署指南：[docs/DEPLOYMENT.md](../../../docs/DEPLOYMENT.md)

## 1. 统一入口：`scripts/services.ps1`

模块拆分为 `scripts/lib/{Common.ps1, Pnpm.ps1, Uv.ps1, Cuda.ps1, Docker.ps1, Weights.ps1}`。

| 命令 | 行为 |
| --- | --- |
| `deps` | 复用本机 Go/Node/Docker；缺失 `pnpm`/`uv` 自动装入 `D:\Tools`；缓存定向 `.cache/`；执行前端 `pnpm install`、后端 `go mod download` |
| `cuda` | 输出本机 `nvidia-smi` 与 Docker 引擎状态 |
| `build [-Gpu \| -CpuOnly]` | 构建 5 容器镜像（省略参数自动探测 GPU 并回退 CPU） |
| `up [-Mode auto\|docker\|local] [-Gpu] [-CpuOnly] [-Build] [-Mock]` | 启动多容器或本地 Mock 开发进程并轮询就绪 |
| `down` | 仅停止 `score-maker-hub` 容器与本地进程 |
| `restart [-Mode ...] [-Gpu]` | `down` 后 `up` |
| `status` | 展示容器状态与前后端 HTTP 健康检查 |
| `logs [service] [-Follow]` | 查看容器日志 |
| `weights [model\|all\|status] [-Source hf-mirror\|hf]` | 预下载、校验或查看 `data/models/` 权重状态 |

## 2. 交付文档
- 总入口：`README.md`、`THIRD_PARTY_NOTICES.md`、`LICENSE`
- 各层 README：`frontend/README.md`、`backend/README.md`、`runtimes/README.md`、`runtimes/{band,piano,common}/README.md`、`scripts/README.md`、`docs/README.md`、`openspec/README.md`
- 整体与部署文档：`docs/{SPEC,ARCHITECTURE,DEPLOYMENT,MODELS,DEVELOPMENT}.md`
- 分模块规格：`openspec/project.md`、`openspec/specs/*/spec.md`
