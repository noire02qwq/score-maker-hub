# Docker 多容器部署与运维指南

## 1. 服务拓扑与端口

本项目使用固定 Compose 项目名 `score-maker-hub`，共包含 5 个容器：

| 容器服务 | 宿主机端口 | 容器端口 | 说明 |
| --- | --- | --- | --- |
| `frontend` | **`947`** | `80` | Nginx + Vue 3 / Naive UI 静态资源与 `/api` SSE 反代 |
| `backend` | `24000` | `8000` | Go Kratos v2 API / 队列调度 / 文件树 / ZIP |
| `mysql` | `127.0.0.1:24306` | `3306` | MySQL 8.0（仅本地监听） |
| `runtime-band` | `24201` | `8201` | Python 3.12 + `uv`（MuScriptor + MuseScore 4） |
| `runtime-piano` | `24202` | `8202` | Python 3.11 + `uv` 多隔离 venv（DuET / Transkun / ByteDance / Aria-AMT） |

> 默认端口已避开本机 Windows 排除端口 `12400–13334`、`muscriptor-gui`（8080 / 18000 / 8222）和 `duet-gui`（14080 / 19000 / 9222）。如需修改，请仅编辑 `.env`。

## 2. 一键起停命令

```powershell
# 初次准备
Copy-Item .env.example .env

# 检查本机与 Docker GPU
powershell -File scripts\services.ps1 cuda

# 构建镜像（默认 CPU；有 GPU 加 -Gpu）
powershell -File scripts\services.ps1 build -Gpu

# 启动全部 5 容器（GPU 模式）
powershell -File scripts\services.ps1 up -Mode docker -Gpu

# 查看状态与健康检查
powershell -File scripts\services.ps1 status

# 查看日志（可指定服务名并跟踪）
powershell -File scripts\services.ps1 logs backend -Follow

# 停止（仅停止 score-maker-hub，不影响其他项目容器）
powershell -File scripts\services.ps1 down
```

浏览器打开 **`http://localhost:947`**。

## 3. 自定义输出与模型路径

在 `.env` 中修改宿主机挂载根目录（支持 `E:\` 或 `D:\` 任意目录）：

```env
HOST_OUTPUT_ROOT=E:/my-scores/outputs
HOST_MODELS_ROOT=E:/my-scores/models
```

修改后执行 `powershell -File scripts\services.ps1 restart -Mode docker` 生效。

## 4. 常见故障排查

- **Docker 报 GPU 不可用**：确认已安装最新 NVIDIA 驱动、Docker Desktop 启用 WSL2 与 NVIDIA Container Toolkit；运行 `powershell -File scripts\services.ps1 cuda` 可同时验证 `nvidia-smi` 与 `docker run --rm --gpus all`。
- **Hugging Face 下载慢或超时**：在 `.env` 或设置页将 `HF_ENDPOINT` 设为 `https://hf-mirror.com`，或通过 `scripts\services.ps1 weights all` 预下载到 `data/models/`。
- **端口 `947` 被占用**：修改 `.env` 中的 `FRONTEND_PORT` 后重新 `up`。
- **8 GB 显存防 OOM**：工作台全局严格串行执行，每次任务结束或停止都会回收推理子进程显存。
