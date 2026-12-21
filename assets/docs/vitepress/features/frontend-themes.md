# 前端主题

Utopia Daily 提供面向读者的公开报纸前端 `/` 及面向推送渠道的服务端简报模板。两类主题均可独立启用、停用、配置参数及设为默认样式。

![公开报纸前端](../images/newspaper.png)

## 报纸前端全局配置

在管理后台的 `前端配置` 页面可控制阅读前端的展示行为：

![前端配置页面](../images/frontend-config.png)

| 配置项 | 默认值 | 说明 |
| --- | --- | --- |
| `newspaper_title` | `Utopia Daily` | 报头主标题 |
| `newspaper_subtitle` | `Daily News Digest` | 报头副标题 |
| `newspaper_lookback_days` | `3` | 展示最近多少天内的资讯 |
| `newspaper_max_items` | `100` | 单页最大展示文章数 |
| `newspaper_theme` | `classic` | 默认激活的报纸主题 ID |
| `newspaper_sort` | `newest` | 排序方式：`newest` 按时间倒序，`source` 按信息源分组 |
| `newspaper_show_tags` | `true` | 是否显示文章分类标签 |
| `newspaper_show_summary` | `false` | 是否显示文章摘要 |
| `newspaper_show_author` | `true` | 是否显示作者或子来源 |
| `newspaper_show_source_filter` | `true` | 是否显示顶部信息源筛选栏 |
| `newspaper_allow_theme_switch` | `true` | 是否允许访客在前端自行切换主题 |
| `newspaper_use_ai_title` | `false` | 优先使用 AI 优化标题 |
| `newspaper_use_translated_title` | `false` | 优先使用翻译标题 |
| `newspaper_use_ai_summary` | `false` | 优先使用 AI 摘要 |
| `newspaper_use_translated_summary` | `false` | 优先使用翻译摘要 |
| `newspaper_collapse_long_content` | `false` | 自动折叠超长正文 |
| `newspaper_max_content_length` | `200` | 触发折叠的字符阈值 |
| `newspaper_max_image_count` | `3` | 单篇文章默认最多展示的图片数量 |

除了全局默认值，管理员还可在模块展示配置中针对单个抓取模块覆盖回溯天数、最大条数、显示开关及可见标签范围。

## 报纸主题

报纸主题分为内置主题及外部沙箱主题：

| 主题 ID | 名称 | 来源 | 布局特点 |
| --- | --- | --- | --- |
| `classic` | 经典报纸 | 内置 | 经典多栏报刊排版，直接由主应用渲染 |
| `modern` | 现代简约 | 商店 | 极简瀑布流卡片布局 |
| `feed` | 信息流 | 商店 | 紧凑高效的时间线信息流布局 |

现代简约主题效果：

![现代简约主题](../images/newspaper-modern.png)

信息流主题效果：

![信息流主题](../images/newspaper-feed.png)

外部报纸主题安装于 `data/themes/newspaper/<id>/`，运行时被严格隔离在 `sandbox="allow-scripts allow-popups"` 的 `iframe` 中。主题无法直接读取登录令牌或 Cookie，全部文章数据及筛选切换动作均通过 `postMessage` 桥接完成。

主题作者可使用原生 HTML、CSS、JavaScript，也可将 Vue、React、Svelte 等框架构建为静态资源打包发布，详见 [主题开发规范](/development/theme-spec)。

## 推送简报主题

![推送简报主题预览](../images/push-themes.png)

推送主题安装于 `data/themes/push/<id>/`，由服务端使用 Go `html/template` 及 `text/template` 预渲染为 HTML、Markdown、纯文本三种格式后交给推送模块投递。

| 主题 ID | 名称 | 来源 | 说明 |
| --- | --- | --- | --- |
| `push_classic` | 经典简报 | 内置 | 经典报刊邮件排版，支持来源锚点导航 |
| `push_modern` | 现代卡片简报 | 商店 | 深色顶栏搭配轻量卡片的现代推送风格 |

管理员可在 `推送模块` 页面调整主题配色、摘要开关及页脚备注，并通过在线预览实时检查 HTML、Markdown 及纯文本输出。推送主题支持通过 `compatible_channels` 限定适用通道，留空则兼容全部推送模块。
