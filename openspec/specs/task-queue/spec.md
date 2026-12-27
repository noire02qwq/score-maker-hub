# Spec: 串行队列与管理页（`task-queue`）

> 返回导航：[openspec/README.md](../../README.md) · 版本链规格：[docs/specs/README.md](../../../docs/specs/README.md)

## Requirements

### 1. 管理页 4 Tab
- 统一页眉左侧 4 个 Tab：**全部 / 配置中 / 排队运行中 / 已完成**（带实时数量角标）。
- 列表首次加载展示 `<NSpin>`，后台 1.5s 静默轮询无闪烁；列表增删与排序采用 `<TransitionGroup name="smh-list">` 平移动画。
- 状态映射：`draft` → 配置中，`queued`/`running` → 排队运行中，`completed`/`failed` → 已完成。

### 2. 严格串行调度
- 全局任意时刻**最多 1 条** `running` 任务（保护 8 GB 显存）。
- 后端异常重启后残留 `running` 任务自动回退并记录原因，队列不死锁。

### 3. 排队排序、停止与导出
- **拖拽调整排队顺序**：`running` 锁定置顶不可拖动；其余 `queued` 支持拖拽或上下移按钮调整 `queue_order` 并持久化。
- **停止任务**：`queued` 移出队列退回 `draft`；`running` 终止推理子进程彻底释放显存、退回 `draft` 并**立即自动启动下一条**。
- **已完成操作**：提供「去预览」与**「导出 ZIP」**按钮。

### 4. 删除条目（双次弹窗）
- 第 1 次弹窗选择「仅删除记录」或「同时删除输出目录」。
- 第 2 次弹窗展示任务名、路径与风险警示，确认后执行。
