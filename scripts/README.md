# Scripts · 一键依赖、构建、起停与权重管理

本目录提供 Windows PowerShell 统一运维入口 `services.ps1` 及其模块化辅助库 `scripts/lib/`。

> 返回总览：[项目总 README](../README.md) · 部署指南：[docs/DEPLOYMENT.md](../docs/DEPLOYMENT.md)

## 目录结构

```text
scripts/
├── services.ps1                  # 统一入口脚本（参数校验与命令编排）
└── lib/
    ├── Common.ps1                # 仓库根目录、.env 加载、.cache/ 环境变量隔离、端口与 HTTP 探活
    ├── Pnpm.ps1                  # 复用本机 pnpm 或自动安装至 D:\Tools\pnpm
    ├── Uv.ps1                    # 复用本机 uv 或自动安装至 D:\Tools\uv
    ├── Cuda.ps1                  # nvidia-smi 探测与 Docker GPU 透传校验
    ├── Docker.ps1                # 固定项目名 score-maker-hub 的 Compose 封装
    └── Weights.ps1               # 权重状态检测与一键预下载至 data/models/
```

## 常用命令速查

| 命令 | 说明 |
| --- | --- |
| `services.ps1 deps` | 安装前端 `pnpm` 依赖、后端 `go mod download` 与检查/准备 `uv`（缓存入 `.cache/`） |
| `services.ps1 cuda` | 检测本机 `nvidia-smi` 与 Docker 引擎状态 |
| `services.ps1 build [-Gpu \| -CpuOnly]` | 构建 5 容器镜像（省略参数时自动探测 GPU 并回退 CPU） |
| `services.ps1 up [-Mode auto\|docker\|local] [-Gpu] [-CpuOnly] [-Build] [-Mock]` | 一键启动多容器或本地开发进程 |
| `services.ps1 down` | 仅停止 `score-maker-hub`（不影响其他项目容器） |
| `services.ps1 restart [-Mode ...] [-Gpu]` | 先停后起 |
| `services.ps1 status` | 查看容器状态与前后端 HTTP 健康检查 |
| `services.ps1 logs [service] [-Follow]` | 查看并跟踪容器日志 |
| `services.ps1 weights [status\|all\|<id>] [-Source hf-mirror\|hf]` | 查看或预下载模型权重至 `data/models/` |

## 环境红线

- **严禁向 C 盘安装全局依赖**；缺失 CLI 统一装至 `D:\Tools`。
- 所有缓存（`pnpm-store`、`uv`、本地进程日志/PID）统一隔离在仓库 `.cache/` 内。
