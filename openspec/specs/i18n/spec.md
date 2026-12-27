# Spec: 国际化 `i18n`（`zh-CN` / `en-US`，`v0.2.0`）

> 返回导航：[openspec/README.md](../../README.md) · 版本规格：[docs/specs/0-2-0.md](../../../docs/specs/0-2-0.md) · [版本链索引](../../../docs/specs/README.md)

## 1. 技术选型与文件结构

- 前端采用 **`vue-i18n`**（Composition API 模式，`legacy: false`，`globalInjection: false`）。
- 语言代码标准：**`zh-CN`**（默认，简体中文）与 **`en-US`**（English）。
- 目录结构：

```text
frontend/src/i18n/
├── index.ts                # createI18n 实例、SUPPORTED_LOCALES、normalizeLocale、persistLocale
└── locales/
    ├── zh-CN.ts            # 简体中文完整词条（含 #user-guide）
    └── en-US.ts            # English 完整词条（含 #user-guide）
```

## 2. Naive UI 与文档元信息联动

- `frontend/src/App.vue` 通过 `<NConfigProvider :locale="naiveLocale" :date-locale="naiveDateLocale">` 绑定：
  - `zh-CN` → `zhCN`, `dateZhCN`
  - `en-US` → `enUS`, `dateEnUS`
- 切换语言时同步更新：
  - `document.documentElement.lang`（`zh-CN` 或 `en-US`）；
  - `document.title`（本地化应用标题）；
  - 正文排版模式：`.heti.smh-prose` 仅在 `zh-CN` 下启用中文排印规则，`en-US` 使用简洁西文行高与字距。

## 3. 设置页切换与双端持久化

- `/settings` 顶部提供显眼的 **语言 / Language** 切换控件（选项：`简体中文` / `English`）。
- 切换后**即时全局生效，无需刷新页面**。
- 持久化策略：
  1. 前端写入 `localStorage['smh-locale']`，确保首屏零闪烁；
  2. 调用 `PUT /api/v1/settings` 将 `{ locale: 'zh-CN' | 'en-US' }` 写入后端 `app_settings` 表（键名 `locale`，由 Goose `00002_add_locale_setting.sql` 预设默认值 `'zh-CN'`）；
  3. 应用启动拉取 `GET /api/v1/settings` 后，若后端返回合法 `locale` 且与本地不同，以用户已保存设置同步更新。

## 4. 全量翻译覆盖范围

- 全局导航壳：侧边栏导航项、折叠提示、主题名、在线状态点、页脚操作、统一页眉按钮。
- 主页看板（`/`）：CTA「开始制谱 / Start Transcribing」、3 张 KPI 卡片、最近条目空态、环境就绪条、使用说明入口。
- 制作工作台（`/studio`）：配置/编写/预览 3 Tab、加载蒙版逐字文案、5 大模型卡片、上传区、目录选择器、**全部 5 个模型表单与所有 `?` 悬停帮助提示**、实时音符块轨状态文案、全部预览面板与 ZIP 导出。
- 任务管理（`/manage`）：4 个 Tab 与角标、队列锁定/拖动/上下移提示、停止/预览/导出按钮、**双次删除弹窗**完整文案。
- 设置页（`/settings`）：语言、主题、HF Token 与镜像/许可外链说明、默认输出路径、CUDA 联合检测、桌面环境诊断与修复、权重下载状态、**`#user-guide` 完整中英双语使用说明**。

## 5. 后端结构化 i18n Key 规范

对于由后端返回的展示型字段（模型描述、XML 徽章标签、门控禁用原因、默认阶段文案），后端**保留现有中文默认字段兼容**的同时，新增对应结构化键/码（如 `description_key`、`musicxml_label_key`、`disabled_reason_key`、`stage_key` 及可选参数）。前端优先按 key 查表翻译；若遇未知 key 或自定义错误原文，优雅回退展示后端原字符串。

## 6. 验证与测试标准

- Vitest 单元测试：
  - 验证 `zh-CN.ts` 与 `en-US.ts` **键集合完全一致**（无漏翻键、无空字符串值）。
  - 验证 `normalizeLocale` 容错、语言切换即时更新 `i18n.global.locale.value` 与 `localStorage`。
  - 验证 `settings` store 与 `theme`/`tasks` 相关文案在双语下正确渲染。
- Go 后端单元测试：验证 `GET/PUT /api/v1/settings` 支持 `locale` 读写与非法值归一化为 `zh-CN`。
