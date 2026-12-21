# 推送订阅

推送功能由两层构成：管理员维护的全局推送模块，以及用户自行配置的个人推送订阅任务。推送内容通过服务端 Go Template 主题引擎渲染为 HTML、Markdown 及纯文本三种格式，再投递至目标通道。

## 全局推送模块

![推送模块管理](../images/push-modules.png)

系统内置 `smtp_pusher` 邮件推送模块，默认复用系统 SMTP 配置，也可开启 `override_smtp` 为该模块指定独立的 SMTP 服务器、端口、加密方式及发件人。

管理员可在扩展商店额外安装 9 个官方推送通道：

| 模块 ID | 名称 | 运行时 | 投递方式 |
| --- | --- | --- | --- |
| `bark_pusher` | Bark iOS 推送 | `python` | 通过 Bark 官方或自托管服务发送 iOS APNs 原生通知 |
| `dingtalk_pusher` | 钉钉群机器人 | `python` | 通过钉钉自定义群机器人 Webhook 发送 Markdown 简报 |
| `discord_pusher` | Discord Webhook | `python` | 通过 Discord 官方频道 Webhook API 推送嵌入摘要 |
| `feishu_pusher` | 飞书群机器人 | `python` | 通过飞书群机器人 Webhook 发送交互卡片 |
| `gotify_pusher` | Gotify 自托管推送 | `python` | 通过自托管 Gotify 服务发送实时 Markdown 通知 |
| `qq_onebot_pusher` | QQ 机器人 OneBot v11 | `python` | 通过 NapCat、Lagrange 等 OneBot v11 HTTP 接口推送好友或群聊 |
| `telegram_pusher` | Telegram Bot 推送 | `python` | 通过 Telegram Bot API 向私聊、群组或频道投递 |
| `webhook_pusher` | 通用 Webhook 推送 | `python` | 通过 HTTP POST 将结构化载荷发送至任意自定义接口 |
| `wecom_pusher` | 企业微信群机器人 | `python` | 通过企业微信群机器人 Webhook 发送 Markdown 简报 |

每个推送模块均支持启用停用、准备运行时环境、配置代理覆盖、超时覆盖、连通性测试及发送日志查阅。

## 推送主题管理

![推送主题管理及实时预览](../images/push-themes.png)

在 `推送模块` 页面可同时管理推送简报主题：

- 内置 `push_classic` 经典报纸风格模板。
- 扩展商店提供 `push_modern` 现代卡片简报风格模板。
- 支持在线预览 HTML、Markdown、纯文本渲染效果，调整主题配色及页脚文案，并指定默认推送主题。

## 个人推送订阅

![个人推送配置](../images/user-push.png)

拥有 `user_push.settings` 权限的用户可在 `我的推送` 页面创建多个独立订阅任务。每个任务支持以下配置：

- 订阅名称及启用状态。
- 推送通道：支持同时勾选多个已启用的推送模块实现多渠道投递。
- 投递目标：填写接收邮箱、群组标识或对应通道所需目标地址。
- 推送主题：选择任意已启用的兼容推送模板。
- 推送计划：支持添加多个每日固定时间点或自定义 Cron 表达式，也支持随时手动触发及发送测试推送。
- 全局展示参数：配置简报标题、单次最大条目数 `max_items`、回溯小时数 `lookback_hours`、标签显示、摘要显示、作者显示、AI 标题、翻译标题、AI 摘要、翻译摘要、长文折叠、正文最大长度、最大图片数量。

## 按信息源精细覆盖

订阅任务勾选抓取模块后，仅会列出当前用户角色白名单内允许访问的模块。针对每个已选信息源，可单独开启覆盖开关 `override_global`，独立设置：

- `max_items_override`：该源单次最多推送条数。
- `lookback_hours_override`：该源时间回溯窗口。
- `summary_only`：仅推送摘要不附带正文。
- 展示开关：独立控制标签、摘要、作者、AI 标题及译文显示。
- 标签过滤：勾选关注标签并选择匹配模式，`any` 表示命中任意标签即入选，`all` 表示必须同时命中全部已选标签。

## 推送配额策略

管理员可在 `系统配置 -> 安全` 限制普通用户的个人推送资源占用：

| 配置项 | 默认值 | 说明 |
| --- | --- | --- |
| `user_push_max_tasks` | `5` | 单个用户最多可创建的订阅任务数 |
| `user_push_max_schedules` | `4` | 单个订阅任务最多可添加的定时触发规则数 |
| `user_push_min_interval_minutes` | `30` | 定时推送允许的最小间隔分钟数 |

## 推送日志

![推送投递日志](../images/push-logs.png)

在 `推送模块` 页面可查阅全站投递记录 `push_delivery_logs`，字段包含所属用户、推送通道、接收目标、投递状态、条目数量、错误码及详细报错信息，方便定位 Webhook 鉴权失败或 SMTP 拒收问题。
