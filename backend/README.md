# Backend · Score Maker Hub Go Kratos 后端

基于 **Go 1.25 + Kratos v2** 构建的核心业务与调度层。所有对外 API、串行队列、门控校验、文件树、ZIP 流式打包与数据库访问均收口在此层。

> 返回总览：[项目总 README](../README.md) · 架构边界：[docs/ARCHITECTURE.md](../docs/ARCHITECTURE.md) · 版本链规格：[docs/specs/README.md](../docs/specs/README.md)

## 目录结构

```text
backend/
├── cmd/
│   ├── server/main.go                    # 服务启动入口（含 Goose 启动自动迁移）
│   └── migrate/main.go                   # 数据库迁移 CLI（up / down / status / version）
├── configs/config.yaml                   # Kratos 基础配置（mysql / sqlite / memory）
├── migrations/
│   ├── embed.go                          # //go:embed 双数据库方言迁移
│   ├── mysql/                            # 00001_init.sql / 00002_add_locale_setting.sql
│   └── sqlite/                           # 00001_init.sql / 00002_add_locale_setting.sql
├── pkg/
│   ├── conf/conf.go                      # 环境变量与配置解析（含 SQLITE_PATH）
│   ├── data/
│   │   ├── repo.go                       # TaskRepo / SettingRepo 存储接口
│   │   ├── migrate.go / migrate_test.go  # pressly/goose v3 嵌入式迁移执行器
│   │   ├── mysql.go                      # MySQL 8.0 持久化实现
│   │   ├── sqlite.go / sqlite_test.go    # 纯 Go 零 CGO modernc.org/sqlite (WAL) 实现
│   │   └── memory.go                     # 内存实现（-Mock 本地开发模式）
│   ├── biz/
│   │   ├── task.go                       # Task 领域模型与状态定义
│   │   ├── models.go / models_test.go    # 五大模型注册表（含自带xml/适配转xml元数据）与门控判定
│   │   ├── setting.go / setting_test.go  # 主题、HF Token 脱敏与默认输出路径逻辑
│   │   ├── scheduler.go / scheduler_test.go # 全局严格串行调度器、拖拽排序、停止并接替与双次删除
│   │   ├── events.go / events_test.go    # 实时事件 Hub（SSE 历史回放 + 实时广播）
│   │   ├── weights_manager.go / _test.go # 权重下载、ModelScope/HF 鉴权转发与进度管理
│   │   └── artifacts.go / _test.go       # 产物文件树递归扫描、安全路径解析与流式 ZIP
│   ├── runner/
│   │   ├── client.go                     # Python /internal/health 与 /internal/capabilities 客户端
│   │   ├── cuda_host.go / _test.go       # 宿主机 nvidia-smi 探测
│   │   └── executor.go / _test.go        # 推理流式 NDJSON 分派、取消与 DuET 可选 PDF 渲染钩子
│   ├── server/http.go                    # Kratos HTTP Server、CORS 与超时配置
│   └── service/
│       ├── api.go                        # 路由注册、设置/能力/CUDA/权重接口
│       ├── tasks.go / tasks_test.go      # Dashboard 与任务 CRUD / start / stop / reorder 接口
│       ├── events.go / events_test.go    # SSE 实时事件流接口
│       ├── artifacts.go / _test.go       # 文件树 / 单文件 Range 下载 / ZIP 流式导出接口
│       ├── fs.go / fs_test.go            # 容器挂载目录安全浏览与新建接口
│       └── settings_test.go
├── Dockerfile                            # golang:1.25-alpine 编译 → alpine:3.21 运行
└── go.mod / go.sum
```

## 对外 API 一览（`/api/v1/*`）

| 分组 | 方法与路径 | 说明 |
| --- | --- | --- |
| **健康** | `GET /api/v1/health` | 后端、存储与双运行时连通性 |
| **设置与能力** | `GET /api/v1/settings`、`PUT /api/v1/settings` | 主题、语言（`locale`）、脱敏 `HF_TOKEN`、`HF_ENDPOINT`、默认输出路径 |
| | `GET /api/v1/system/capabilities` | 聚合 CUDA 联合结果、模型可用性、`自带xml`/`适配转xml` 与结构化 i18n key |
| | `POST /api/v1/system/cuda/probe` | 主动触发 `nvidia-smi` + PyTorch CUDA 联合探测 |
| **权重管理** | `GET /api/v1/models/weights` | 查询全部 7 个权重条目状态与磁盘体积 |
| | `POST /api/v1/models/weights/{id}/download` | 启动单个权重下载（支持 `hf-mirror` / `hf`） |
| | `POST /api/v1/models/weights/{id}/cancel` | 取消下载 |
| | `POST /api/v1/models/weights/download-all` | 一键下载全部可用权重 |
| **目录浏览** | `GET /api/v1/fs/dirs`、`POST /api/v1/fs/mkdir` | 防路径穿越的安全挂载目录浏览与新建 |
| **看板与任务** | `GET /api/v1/dashboard` | 看板 KPI 数量、各组最近条目与当前运行任务 |
| | `GET /api/v1/tasks?tab=all\|draft\|queue\|completed` | 分组查询任务列表 |
| | `POST /api/v1/tasks` | 上传音频（或 MIDI）创建草稿任务（自动去后缀命名） |
| | `GET/PUT/DELETE /api/v1/tasks/{id}` | 查询/更新配置/双次确认删除（支持 `?delete_files=true\|false`） |
| | `POST /api/v1/tasks/{id}/start` | 加入全局严格串行队列 |
| | `POST /api/v1/tasks/{id}/stop` | 停止并退回 `draft`（停止运行中时自动启动下一条） |
| | `PUT /api/v1/queue/reorder` | 持久化等待队列顺序 |
| **实时与特色** | `GET /api/v1/models/muscriptor/instruments` | 获取 MuScriptor 乐器约束分组 |
| | `GET /api/v1/tasks/{id}/events` | SSE 实时进度、节拍网格与音符块轨事件流 |
| **产物与导出** | `GET /api/v1/tasks/{id}/artifacts/tree` | 递归产物文件树 |
| | `GET /api/v1/tasks/{id}/artifacts/file?path=...` | 防穿越单文件读取（支持 HTTP Range / 下载） |
| | `GET /api/v1/tasks/{id}/artifacts/zip` | 流式打包导出成果 ZIP |

## 常用命令

```powershell
# 运行全部 Go 单元测试（当前 34 用例）
go test -v ./...

# 数据库迁移 CLI（MySQL / SQLite）
go run ./cmd/migrate -mode mysql status
go run ./cmd/migrate -mode sqlite up

# 本地内存 Mock 模式启动（无需 MySQL 容器）
$env:STORAGE_MODE = "memory"
$env:HTTP_ADDR = "127.0.0.1:24000"
go run ./cmd/server
```
