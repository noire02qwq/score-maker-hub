# Spec: 数据库版本迁移（`db-migrations`，`v0.2.0`）

> 返回导航：[openspec/README.md](../../README.md) · 版本规格：[docs/specs/0-2-0.md](../../../docs/specs/0-2-0.md) · [版本链索引](../../../docs/specs/README.md)

## 1. 目标与选型

统一采用 **`github.com/pressly/goose/v3`** 管理全部数据库表结构变更与默认设置种子数据，覆盖：
- **Docker / 服务端模式**：MySQL 8.0（`storage.mode: mysql`）。
- **Wails v2 桌面单机模式**：嵌入式 SQLite（`storage.mode: sqlite`），采用纯 Go 零 CGO 驱动 **`modernc.org/sqlite`**。
- **Mock 开发模式**：内存仓储（`storage.mode: memory`），跳过 SQL 迁移。

## 2. 目录布局与嵌入策略

通过 Go `embed.FS` 在 `backend/migrations/embed.go` 中将双数据库方言 SQL 完整打入二进制，运行期不依赖外部 SQL 文件路径：

```text
backend/migrations/
├── embed.go                              # //go:embed mysql/*.sql sqlite/*.sql
├── mysql/
│   ├── 00001_init.sql                    # 初始 tasks / app_settings 表与默认设置
│   └── 00002_add_locale_setting.sql      # 插入默认 locale='zh-CN'
└── sqlite/
    ├── 00001_init.sql                    # SQLite 等价初始表结构与默认设置
    └── 00002_add_locale_setting.sql      # 插入默认 locale='zh-CN'
```

- 文件命名严格遵循 Goose 顺序规范：`<5位版本号>_<snake_case描述>.sql`。
- 每份迁移脚本**必须**同时包含 `-- +goose Up` 与 `-- +goose Down` 段落。

## 3. SQLite 驱动与 Goose 方言规范

- 驱动包：`modernc.org/sqlite`（无需 CGO，便于 Win / macOS / Linux 跨平台构建与 Wails 打包）。
- 打开连接：`sql.Open("sqlite", dsn)`，DSN/初始化 PRAGMA 必须启用：
  - `PRAGMA journal_mode=WAL;`
  - `PRAGMA busy_timeout=5000;`
  - `PRAGMA foreign_keys=ON;`
- Goose 方言参数：**必须**传入 **`"sqlite3"`**（Goose v3 内部注册的 SQLite 方言名），`SetBaseFS` 指向嵌入的 `migrations.SQLiteFS`（或对应子目录）。

## 4. MySQL `v0.1.0` 无损升级路径

- `backend/migrations/mysql/00001_init.sql` 必须保持完全幂等：
  - 建表使用 `CREATE TABLE IF NOT EXISTS`。
  - 默认设置插入使用 `INSERT IGNORE INTO app_settings ...`（SQLite 使用 `INSERT OR IGNORE INTO app_settings ...`）。
- 既有 `v0.1.0` MySQL 实例首次升级到 `v0.2.0` 启动时，Goose 自动创建 `goose_db_version` 并幂等应用 `00001` 与 `00002`，不破坏原有 `tasks` 与 `app_settings` 数据。
- 移除 `docker-compose.yml` 中 `mysql` 服务的 `./backend/migrations:/docker-entrypoint-initdb.d:ro` 挂载，迁移完全由 Go 后端在启动并确认数据库就绪后统一执行。

## 5. 运行时与 CLI 契约

- **启动自动迁移**：`backend/cmd/server/main.go` 与 Wails 桌面启动流程在连接 `mysql` / `sqlite` 后、`scheduler.Recover` 之前调用 `data.RunMigrations(db, dialect)` 执行 `goose.Up`。
- **迁移管理 CLI**（供开发与运维脚本调用）：支持子命令 `up`、`down`、`status`、`version`（例如 `go run ./cmd/migrate -mode mysql status` 或集成进 `scripts/services.{ps1,sh} migrate`）。
- 迁移失败必须直接记录错误并终止启动，严禁在表结构不一致的情况下静默继续运行。

## 6. 验证与测试标准

- 使用临时文件 SQLite 库编写 Go 单元测试，覆盖：`Up`（全新建库）→ `Status`（版本正确）→ `Down`（回滚生效）→ 再次 `Up`（幂等无报错）。
- 验证 `00002_add_locale_setting.sql` 幂等插入 `locale = 'zh-CN'` 且不覆盖用户已修改的值。
- 验证 `backend/migrations/mysql` 语法与幂等性，及 Docker 环境中移除 `initdb.d` 后从零启动与从 `v0.1.0` 升级均能正常读写。
