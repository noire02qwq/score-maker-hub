# Frontend · Score Maker Hub 前端工作台

基于 **Vite 6 + TypeScript 5.7 + Vue 3.5 + Naive UI 2.41 + Pinia 3.0 + Vue Router + `vue-i18n`** 构建的桌面级单页应用，包管理器统一使用 **`pnpm`**。

> 返回总览：[项目总 README](../README.md) · 版本链规格：[docs/specs/README.md](../docs/specs/README.md) · 架构边界：[docs/ARCHITECTURE.md](../docs/ARCHITECTURE.md)

## 目录结构

```text
frontend/
├── public/
│   └── favicon.svg                       # Nord Lead 合成器 + 高音谱号品牌图标
├── src/
│   ├── api/
│   │   └── client.ts                     # 统一 REST / SSE / Wails 桌面桥接（目录、文件管理器、诊断与修复）
│   ├── i18n/
│   │   ├── index.ts                      # vue-i18n 初始化、normalizeLocale 与 setAppLocale
│   │   ├── i18n.spec.ts                  # zh-CN / en-US 键集完整性单测
│   │   └── locales/                      # zh-CN.ts / en-US.ts 完整双语词条（含 #user-guide）
│   ├── assets/
│   │   └── loading-animation.gif         # 工作区加载蒙版动图
│   ├── components/
│   │   ├── common/
│   │   │   ├── DirectoryPickerInput.vue  # 路径输入框（Docker 用内置弹窗 / Wails 用原生弹窗）
│   │   │   ├── DirectoryPickerModal.vue  # 安全容器挂载目录浏览与新建弹窗
│   │   │   ├── FormLabelTip.vue          # 模型参数「?」悬停帮助提示
│   │   │   └── WorkspaceLoadingOverlay.vue # 毛玻璃加载蒙版 + 逐字循环动画 + 旋转加载条
│   │   ├── layout/
│   │   │   └── AppPageHeader.vue         # 居中标题页眉（承载制作/管理 Tab 与右侧操作）
│   │   ├── live/
│   │   │   └── LiveNoteTrack.vue         # MuScriptor 实时音符块轨 Canvas（ResizeObserver 自适应）
│   │   ├── model-forms/                  # 五大模型专属参数表单（含悬停解释）
│   │   │   ├── DuETForm.vue
│   │   │   ├── MuScriptorForm.vue
│   │   │   ├── TranskunForm.vue
│   │   │   ├── ByteDanceForm.vue
│   │   │   └── AriaForm.vue
│   │   └── preview/                      # 产物全格式预览器
│   │       ├── ArtifactPreviewPanel.vue  # 左侧递归文件树 + 右侧动态预览 + ZIP 导出
│   │       ├── MidiPreview.vue           # MIDI 音频播放 + ResizeObserver 钢琴卷帘（点击试听单音）
│   │       ├── MusicXmlPreview.vue       # OSMD 矢量五线谱（缩放 + 内部滚动）
│   │       ├── PdfPreview.vue            # PDF 乐谱内嵌阅读器
│   │       ├── AudioPreview.vue          # 原始音频试听
│   │       ├── DataPreview.vue           # JSON / CSV / 文本 / 二进制预览
│   │       ├── previewUtils.ts           # 文件分类与默认预览选择纯函数
│   │       └── previewUtils.spec.ts      # 预览工具单元测试
│   ├── layouts/
│   │   └── MainLayout.vue                # 可折叠侧边栏（底部状态/主题/纯图标收起）+ 路由过渡与顶栏进度条
│   ├── router/
│   │   └── index.ts                      # 四大页面路由（dashboard / studio / manage / settings）
│   ├── stores/                           # Pinia 状态层（含 Vitest 单测）
│   │   ├── theme.ts / theme.spec.ts
│   │   ├── settings.ts / settings.spec.ts
│   │   ├── tasks.ts / tasks.spec.ts
│   │   └── studio.ts / studio.spec.ts
│   ├── styles/
│   │   └── theme.css                     # 双主题 CSS 变量与全局过渡工具类
│   ├── views/
│   │   ├── DashboardView.vue             # 主页看板（KPI / 最近条目 / 骨架屏 / 使用说明入口）
│   │   ├── StudioView.vue                # 制作工作台（配置 / 编写 / 预览 + 双栏 MuScriptor）
│   │   ├── ManageView.vue                # 任务管理（4 Tab / 拖拽排期 / 导出 ZIP / 双次删除）
│   │   └── SettingsView.vue              # 系统设置（主题 / HF Token / 目录 / CUDA / 权重 / 使用说明）
│   ├── App.vue                           # NConfigProvider + NLoadingBarProvider + 消息/弹窗
│   └── main.ts                           # 霞鹜文楷字体、heti、theme.css 与 Pinia/Router 挂载
├── Dockerfile                            # node:22-alpine 构建 → nginx:1.27-alpine 运行
├── nginx.conf                            # 静态资源与 /api、SSE 反代配置
├── package.json / pnpm-lock.yaml         # pnpm 依赖锁定
├── tsconfig.json / vite.config.ts
└── vitest.config.ts / vitest.setup.ts
```

## 核心设计要点

- **双旗舰硬件主题**：
  - `nord-stage`（浅色默认）：Nord Stage 4 红白灰（`#C8102E` 主色 / 红底白字页眉 / 哑光灰底 `#D4D8E0` 与卡片 `#EAECEF`）。
  - `yamaha-montage`（深色）：Yamaha Montage M8x 黑蓝白（`#2998FF` 主色 / 蓝调渐变页眉 `#0B3B75 → #1D75CC` / 曜石黑底 `#0B0D11`）。
  - 同时支持 `system`（跟随系统）并兼容历史值 `light`/`dark`。
- **中文排版与国际化**：全站采用 `@fontsource/lxgw-wenkai` 本地打包的**霞鹜文楷**；`sivan/heti` 的 `.heti.smh-prose` 仅在 `zh-CN` 下作用于说明正文容器，`en-US` 自动降级为西文排版，绝不包裹 Naive UI 交互控件。`App.vue` 同步联动 Naive UI `locale` 与 `date-locale`。
- **自适应单屏与过渡**：除设置页全局下拉滚动外，其余页面均遵循桌面端单屏自适应（`flex: 1 1 0; min-height: 0`）；接入 `NLoadingBarProvider`、页面淡入、制作 Tab 方向滑动、文件切换淡入与管理列表 `TransitionGroup`。
- **防旧任务闪现**：`studio.loadTask(id)` 在请求发出前同步置位 `taskLoading = true` 并清理旧任务，配合 `loadSeq` 序号守卫与 `WorkspaceLoadingOverlay`。

## 常用命令

```powershell
# 安装依赖（使用项目隔离 pnpm store）
pnpm install --store-dir ..\.cache\pnpm-store

# 启动本地开发服务器（默认 http://localhost:5175）
pnpm run dev

# 运行 Vitest 单元测试（当前 6 文件 / 21 用例）
pnpm test

# 类型检查与生产构建
pnpm run build
```

> **提示**：在 Docker 环境中仅改动前端时，可执行 `docker compose -p score-maker-hub -f docker-compose.yml -f docker-compose.gpu.yml build frontend` 后 `up -d --no-deps frontend`，避免触发运行时镜像重建。
