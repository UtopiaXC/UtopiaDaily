# 角色权限

Utopia Daily 采用基于角色的访问控制模型 RBAC。每个用户必须归属一个角色，角色同时决定管理后台权限码、可访问的抓取模块白名单，以及 MCP 调用配额。

![用户与角色管理](../images/users-roles.png)

## 内置系统角色

数据库初始化时会自动创建三个系统角色。系统角色不可删除，其中 `admin` 固定拥有全部权限。

| 角色名 | 系统内置 | 默认 MCP 速率限制 | 默认 MCP 单次上限 | 默认权限特征 |
| --- | --- | --- | --- | --- |
| `admin` | 是 | `0`，表示不限制 | `1000` | 自动拥有全部 23 项权限及全部抓取模块访问权 |
| `user` | 是 | `5` 次每分钟 | `50` | 默认拥有 `user_push.settings`、`newspaper.view` |
| `guest` | 是 | `5` 次每分钟 | `50` | 默认仅拥有 `newspaper.view` |

管理员可在管理后台的 `用户管理 -> 角色` 页面创建自定义角色。若仍有用户归属某个自定义角色，系统会阻止删除该角色，需先转移对应用户。

## 权限码清单

系统内置 23 项细粒度权限码，按业务域划分如下：

| 分组 | 权限码 | 作用范围 |
| --- | --- | --- |
| `system` | `system.status.view` | 查看概览看板、系统事件日志、检查版本更新 |
| `system` | `system.config.view` | 查看系统设置及代理池列表 |
| `system` | `system.config.edit` | 修改系统配置、测试 SMTP、管理代理池 |
| `user_manager` | `user_manager.view` | 查看用户列表、角色列表、权限列表 |
| `user_manager` | `user_manager.edit` | 创建或编辑用户、重置密码、封禁解冻、维护角色 |
| `schedule` | `schedule.view` | 查看定时任务及执行历史 |
| `schedule` | `schedule.edit` | 更新 Cron 表达式、批量保存、手动触发任务 |
| `scraper` | `scraper.view` | 查看抓取模块列表、详情、访问控制 |
| `scraper` | `scraper.edit` | 启用停用抓取模块、准备运行时、修改配置代理超时、执行测试及任务 |
| `push_module` | `push_module.view` | 查看推送模块、推送日志、推送主题及预览 |
| `push_module` | `push_module.edit` | 启用停用推送模块、准备运行时、配置推送主题、执行测试 |
| `frontend` | `frontend.config.view` | 查看报纸前端设置、信息源展示规则、前端主题列表 |
| `frontend` | `frontend.config.edit` | 修改报纸前端配置、管理主题启用状态、设置默认主题 |
| `user_push` | `user_push.settings` | 管理个人推送订阅任务、发送测试推送 |
| `newspaper` | `newspaper.view` | 访问公开阅读前端资讯内容 |
| `data` | `data.view` | 浏览文章列表、文章详情、标签列表 |
| `data` | `data.edit` | 删除文章、手工增删标签、批量触发重新分类 |
| `classification` | `classification.view` | 查看分类引擎、标签方案、分类队列、LLM 模型配置 |
| `classification` | `classification.edit` | 管理 ONNX 模型、Ollama 拉取、LLM 配置、标签方案、队列控制 |
| `store` | `store.view` | 查看扩展商店源、目录、更新状态、已安装列表 |
| `store` | `store.manage` | 增删商店源、刷新索引、安装或卸载扩展 |
| `mcp` | `mcp.view` | 查看 MCP 服务状态及个人令牌列表 |
| `mcp` | `mcp.edit` | 修改 MCP 全局开关、创建或停用删除访问令牌 |

## 信息源白名单

除权限码外，系统通过 `role_module_access` 表实现角色级抓取模块白名单。

- `admin` 角色默认可访问全部已启用及历史抓取模块。
- 非 `admin` 角色在个人推送订阅及 MCP 接口中，只能获取管理员明确授权给该角色的抓取模块文章。
- 管理员可在 `抓取模块 -> 访问控制` 面板中为单个模块勾选允许访问的角色。
- 当非管理员尝试通过 MCP 请求未授权模块的文章 ID 时，系统直接返回未找到错误，避免信息泄露。

## MCP 配额字段

每个角色独立配置以下两项配额：

- `mcp_rate_limit_rpm`：每分钟允许的 MCP 请求次数。设为 `0` 表示不限速。超限后服务端返回 HTTP `429` 及 `Retry-After` 响应头。
- `mcp_max_results`：单次查询工具允许返回的最大条目数。若客户端传入的 `limit` 超过该值，服务端直接返回 HTTP `429`。
