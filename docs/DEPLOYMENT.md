# Docker 多容器部署与运维指南

> 返回总览：[项目总 README](../README.md) · 脚本说明：[scripts/README.md](../scripts/README.md) · 权重指南：[MODELS.md](./MODELS.md)

## 1. 服务拓扑与端口

本项目使用固定 Compose 项目名 `score-maker-hub`，共包含 5 个容器：

| 容器服务 | 宿主机端口 | 容器端口 | 关键配置 | 说明 |
| --- | --- | --- | --- | --- |
| `frontend` | **`947`** | `80` | Nginx 反代 `/api` 与 SSE | Vue 3 / Naive UI 静态资源入口 |
| `backend` | `24000` | `8000` | 健康检查 `/api/v1/health` | Go Kratos v2 API / 队列调度 / 文件树 / ZIP |
| `mysql` | `127.0.0.1:24306` | `3306` | 仅本地监听 | MySQL 8.0 |
| `runtime-band` | `24201` | `8201` | `shm_size: "2gb"`、`expandable_segments:True` | Python 3.12 + `uv`（MuScriptor + 可选 MuseScore 4） |
| `runtime-piano` | `24202` | `8202` | `shm_size: "2gb"`、`expandable_segments:True` | Python 3.11 + `uv` 多隔离 venv（DuET / Transkun / ByteDance / Aria-AMT） |

> 默认端口已避开 Windows 排除端口段 `12400–13334` 与常见本地开发端口。如需修改，请仅编辑 `.env`。

## 2. 一键起停命令（Docker 多容器本地服务）

**Windows PowerShell：**

```powershell
# 初次准备（按需填写 HF_TOKEN、自定义输出根等）
Copy-Item .env.example .env

# 检查本机 NVIDIA 驱动与 Docker GPU 透传
powershell -File scripts\services.ps1 cuda

# 构建镜像（省略参数自动探测 GPU/CPU；也可显式指定 -Gpu 或 -CpuOnly）
powershell -File scripts\services.ps1 build

# 一键启动全部 5 容器（启动后后端自动执行 Goose MySQL 迁移）
powershell -File scripts\services.ps1 up -Mode docker

# 强制纯 CPU 或 GPU 启动
powershell -File scripts\services.ps1 up -Mode docker -CpuOnly
powershell -File scripts\services.ps1 up -Mode docker -Gpu

# 查看状态 / 日志 / 迁移版本
powershell -File scripts\services.ps1 status
powershell -File scripts\services.ps1 logs backend -Follow
powershell -File scripts\services.ps1 migrate status -Mode mysql

# 停止（仅停止 score-maker-hub，不影响其他项目容器）
powershell -File scripts\services.ps1 down
```

**macOS / Linux Bash：**

```bash
cp -n .env.example .env
./scripts/services.sh cuda
./scripts/services.sh build
./scripts/services.sh up --mode docker
./scripts/services.sh status
./scripts/services.sh logs backend -f
./scripts/services.sh migrate status --mode mysql
./scripts/services.sh down
```

浏览器打开 **`http://localhost:947`**。

## 2.1 Wails v2 桌面端与跨平台原生安装包

```powershell
# Windows 本地打包 NSIS 安装器（支持自定义安装目录）
powershell -File scripts\package\build-installer.ps1 -Version 0.2.0
```

```bash
# macOS（.pkg） / Linux（.deb + .rpm，需 nfpm）本地打包（走系统默认安装路径）
./scripts/package/build-installer.sh --version 0.2.0
```

自动跨平台发包工作流见 [.github/workflows/release-desktop.yml](../.github/workflows/release-desktop.yml)。共享引导器 `smh-setup` 会在安装或设置页「环境诊断与修复」中检测并补装除 CUDA 外的必要依赖。

## 3. 单服务快速重建（避免重复构建大型运行时镜像）

日常仅修改前端或后端代码时，建议单独构建并使用 `--no-deps` 重启，避免触发 `runtime-band` / `runtime-piano` 重建：

```powershell
# 仅重建并重启 frontend
docker compose -p score-maker-hub -f docker-compose.yml -f docker-compose.gpu.yml build frontend
docker compose -p score-maker-hub -f docker-compose.yml -f docker-compose.gpu.yml up -d --no-deps frontend

# 仅重建并重启 backend
docker compose -p score-maker-hub -f docker-compose.yml -f docker-compose.gpu.yml build backend
docker compose -p score-maker-hub -f docker-compose.yml -f docker-compose.gpu.yml up -d --no-deps backend
```

## 4. 自定义输出与模型路径

在 `.env` 中修改宿主机挂载根目录（支持 `E:\` 或 `D:\` 任意目录）：

```env
HOST_OUTPUT_ROOT=E:/my-scores/outputs
HOST_MODELS_ROOT=E:/my-scores/models
```

修改后执行 `powershell -File scripts\services.ps1 restart -Mode docker` 生效。

## 5. 常见故障排查

- **Docker 报 GPU 不可用**：确认已安装最新 NVIDIA 驱动、Docker Desktop 启用 WSL2 与 NVIDIA Container Toolkit；无 GPU 的电脑可直接使用 `-CpuOnly`（或不加参数自动回退 CPU）。
- **8 GB 显存跑 MuScriptor Large / Aria-AMT**：工作台已默认启用 `PYTORCH_CUDA_ALLOC_CONF=expandable_segments:True`、`shm_size: "2gb"` 与低峰值 `bfloat16`/`float16` 加载；`muscriptor-large` 实测峰值显存约 **2.55 GB**。同时全局严格串行执行，杜绝多任务并发抢占显存。
- **MuScriptor 权重下载报 HTTP 403**：`small`、`medium`、`large` 是三个独立的受限仓库，请确认已分别登录 Hugging Face 同意对应许可，且 Token 具备只读权限。
- **Docker 模式下「打开系统资源管理器」按钮为禁用状态**：容器 Web 环境无法直接唤起宿主机资源管理器，请使用内置安全目录选择器浏览挂载路径；Wails 桌面版已原生启用系统目录选择与资源管理器打开。
- **端口 `947` 被占用**：修改 `.env` 中的 `FRONTEND_PORT` 后重新 `up`。
