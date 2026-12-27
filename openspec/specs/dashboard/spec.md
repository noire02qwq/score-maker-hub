# Spec: 主页看板（`dashboard`）

> 返回导航：[openspec/README.md](../../README.md) · 版本链规格：[docs/specs/README.md](../../../docs/specs/README.md)

## Requirements
- 桌面端单屏自适应（`flex: 1 1 0; min-height: 0`），无外层全局滚动条。
- 顶部提供显著的 **「开始制谱」大按钮**，点击以 `?new=1` 跳转至「制作 → 配置」新建任务。
- 页眉右侧与环境状态卡片均提供**「使用说明」**入口，跳转 `/settings#user-guide` 并平滑滚动定位。
- KPI 统计看板展示三类任务实时数量：**配置中**、**排队运行中**、**已完成**（点击直达管理页对应 Tab）。
- 最近内容区展示三类状态的最近条目：首次加载展示 Naive UI `<NSkeleton>`，后台 1.5s 静默轮询不闪烁；点击进入对应工作页。
- 环境就绪状态条展示：CUDA 联合状态、HF Token 状态、本地模型权重就绪数、默认前端端口 `947`。
