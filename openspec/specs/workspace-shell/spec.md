# Spec: 全局导航壳与视觉排版（`workspace-shell`）

## Requirements

### 1. 可折叠侧边栏
- 包含 4 个顶级导航入口：**主页**（`/`）、**制作**（`/studio`）、**管理**（`/manage`）、**设置**（`/settings`）。
- 提供显式展开/收起按钮：
  - 展开宽度 `220px`：显示图标 + 中文文案。
  - 收起宽度 `64px`：**仅展示图标**，悬停显示 Tooltip。
- 折叠状态持久化至 `localStorage`。

### 2. 双旗舰硬件灵感主题（`nord-stage` / `yamaha-montage`）
- **`nord-stage`（浅色 · 灵感源自 Nord Stage 4，红 / 白 / 灰）**：
  - 底色 `#F5F5F4`、卡片 `#FFFFFF`、次级底 `#EBEBEB`、边框 `#D8D8DC`、正文 `#18181B`、次要文字 `#52525B`、主色 **Nord Red** `#C8102E`（悬停 `#A80D26`）、强调/LED `#E11D48` / `#D97706`。
- **`yamaha-montage`（深色 · 灵感源自 Yamaha Montage M8x，黑 / 蓝 / 白）**：
  - 底色 `#0B0D11`、卡片 `#131720`、次级底 `#1A202C`、边框 `#263042`、正文 `#F4F7FB`、次要文字 `#94A3B8`、主色 **Super Knob Blue** `#2998FF`（悬停 `#4DAEFF`）、强调 `#38BDF8`。
- 同时支持 `system`（跟随系统深浅自动映射为 `nord-stage` / `yamaha-montage`），兼容旧值 `light` → `nord-stage`、`dark` → `yamaha-montage`。
- 主题即时驱动 Naive UI `NConfigProvider` 与 CSS 自定义属性，并持久化。

### 3. 字体与中文排版（`LXGW WenKai` + `sivan/heti`）
- 全站主字体采用 **霞鹜文楷（`LXGW WenKai`）**，通过 `@fontsource/lxgw-wenkai` 本地打包，保证离线可用。
- 代码、路径、时间戳、BPM、端口等使用等宽字体。
- 引入 `sivan/heti`，将 `.heti` 类**仅作用域化**应用于中文说明段落、模型介绍、引导提示、报告预览与弹窗说明文本，避免破坏 Naive UI 控件对齐。

## Scenarios
- `WHEN` 用户点击侧边栏收起按钮 `THEN` 侧边栏平滑收缩至 64px 仅显示图标，主内容区自适应扩宽，刷新后保持收起。
- `WHEN` 用户在设置页或顶栏切换 `nord-stage` / `yamaha-montage` `THEN` 界面配色、Naive UI 组件、激活指示条与 `.heti` 正文颜色同步更新无闪烁。
