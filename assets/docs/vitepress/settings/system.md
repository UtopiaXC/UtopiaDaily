# 系统配置

系统配置中心集中维护站点基础信息、语言时区、日志审计、全局代理池及 SMTP 邮件服务。

![系统配置](../images/system-config.png)

## 站点基础信息

| 配置项 | 默认值 | 说明 |
| --- | --- | --- |
| `system_version` | 只读 | 当前运行的核心版本号 |
| `server_name` | `Utopia Daily` | 站点名称，展示于侧边栏及邮件发件标题 |
| `site_description` | `Modular news aggregation platform` | 站点简介 |
| `base_url` | `http://localhost:5197` | 公开访问基址，用于生成邮件链接及 MCP 端点提示 |
| `default_locale` | `en_US` | 站点默认界面语言 |
| `timezone` | `UTC` | 调度器及时间显示使用的 IANA 时区，首次启动自动检测宿主时区 |

系统内置 12 种完整界面及分类语言包：`zh_CN`、`zh_TW`、`en_US`、`ja_JP`、`ko_KR`、`fr_FR`、`de_DE`、`ru_RU`、`it_IT`、`es_ES`、`pt_PT`、`pt_BR`。

## 日志及事件保留

| 配置项 | 默认值 | 说明 |
| --- | --- | --- |
| `log_level` | `info` | 运行时日志输出级别，可选 `debug`、`info`、`warn`、`error` |
| `log_permanent_level` | `error` | 永久归档日志级别，可选 `error`、`warn`、`none` |
| `event_max_count` | `1000` | 数据库保留的最大系统事件数量 |
| `event_max_days` | `30` | 系统事件最长保留天数 |

## 代理池管理

网络代理池支持统一维护多个代理节点，并在全局及单模块两个层级灵活指派。

支持协议：`http`、`https`、`socks5`。

每条代理配置包含：

- 节点名称：唯一标识，便于在模块配置中引用。
- 代理地址：如 `http://127.0.0.1:7890` 或 `socks5://127.0.0.1:1080`。
- 绕过列表 `no_proxy`：默认为 `localhost,127.0.0.1,::1`。
- 启用状态：停用后不会应用于网络请求。

配置时可点击连通性测试，后台会返回探测结果、HTTP 状态码及延迟毫秒数。

代理生效优先级如下：

1. 若抓取或推送模块单独指定了代理节点，优先使用模块级代理。
2. 若模块未指定覆盖，回退使用 `global_proxy_id` 对应的全局代理。
3. 若全局代理设为 `0`，则直接连接目标站点。

对于不支持原生 SOCKS5 的外部插件，运行时会自动启用本地 SOCKS 桥接器确保透明可用。

## 全局任务超时

`task_timeout_seconds` 控制外部抓取及推送子进程的全局默认超时秒数，默认为 `30`。单个模块仍可在自身配置页独立覆盖。

## 安全及访问策略

![系统安全与访问策略](../images/system-security.png)

在 `系统配置 -> 安全与访问` 分组中可调整自助注册、默认角色、PoW 难度、JWT 有效期、登录失败锁定、强制两步验证及个人推送配额。

## SMTP 邮件服务

![SMTP 邮件服务配置](../images/system-smtp.png)

系统 SMTP 用于账号注册激活邮件、密码重置邮件，同时作为内置 `smtp_pusher` 推送通道的默认发件服务器。

| 配置项 | 默认值 | 说明 |
| --- | --- | --- |
| `smtp_enabled` | `false` | 启用全局 SMTP 服务 |
| `smtp_host` | 空 | SMTP 服务器主机名 |
| `smtp_port` | `465` | 服务器端口 |
| `smtp_encryption` | `ssl` | 加密方式，可选 `ssl`、`tls`、`none` |
| `smtp_from` | 空 | 发件人邮箱地址 |
| `smtp_from_name` | `Utopia Daily` | 发件人显示名称 |
| `smtp_user` | 空 | SMTP 登录用户名 |
| `smtp_password` | 空 | SMTP 登录密码或授权码，加密掩码保存 |

保存前可点击测试发送，验证服务器连接、TLS 握手及凭证是否正确。
