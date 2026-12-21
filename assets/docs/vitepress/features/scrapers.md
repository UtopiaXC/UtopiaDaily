# 抓取引擎

Utopia Daily 的核心不包含任何特定站点爬虫。所有信息源均以独立抓取模块的形式存在于 `data/plugins/scrapers/<id>/`，通过扩展商店安装或手动放入目录后重载加载。

![抓取模块管理](../images/scraper-modules.png)

## 多运行时架构

抓取引擎支持三类外部脚本运行时，核心通过标准输入输出 JSON 协议调用插件子进程，无需修改核心代码即可接入任意生态库。

| 运行时 | `runtime` 字段 | 依赖文件 | 环境隔离方式 |
| --- | --- | --- | --- |
| Python 3 | `python` | `requirements.txt` 或 `pyproject.toml` | 优先使用 `uv` 或 `python -m venv` 创建独立 `.venv` |
| Node.js | `node` | `package.json` | 执行 `npm ci` 或 `npm install` 安装独立 `node_modules` |
| TypeScript | `typescript` | `package.json` | 通过本地 `tsx` 或 Node.js 22.6 及以上原生类型擦除运行 |

管理员在模块详情页点击准备环境后，后端会自动完成依赖安装及就绪检查。

## 模块管理操作

![抓取模块详情配置](../images/scraper-detail.png)

在 `抓取模块` 页面可对每个模块执行以下操作：

- 启用停用：停用后定时任务不再触发，但已抓取的历史文章继续保留。
- 准备环境：一键初始化 Python 虚拟环境或 Node.js 依赖目录。
- 模块配置：基于插件 `manifest.json` 动态渲染表单，支持文本、整数、布尔、下拉、多选、密码、标签数组、条件显示、关联子字段。
- 扩展槽位：支持插件声明自定义操作按钮、扫码登录弹窗、远程自动补全及沙箱 HTML 面板。
- 代理覆盖：可为单个抓取模块指定代理池节点，覆盖系统全局代理设置。
- 超时覆盖：可按模块单独设置任务超时秒数，避免慢站点阻塞或误杀。
- 连通性测试：以 `task_id: "test"` 调用插件验证参数及网络连通性。
- 手动执行任务：直接触发模块下声明的任意任务并立即查看入库结果。
- 角色访问控制：配置允许在个人推送及 MCP 接口中访问该模块文章的角色白名单。

## 官方商店抓取模块

官方商店目前收录 12 个抓取模块，覆盖科技资讯、开源生态、独立博客、社交频道、视频及番剧动态：

| 模块 ID | 名称 | 运行时 | 内置分类方案 | 简介 |
| --- | --- | --- | --- | --- |
| `bangumi_anime` | Bangumi 番组计划追番提醒 | `python` | 是 | 获取 Bangumi 每日放送新番及个人追番列表更新 |
| `bilibili_ranking_and_update` | 哔哩哔哩热榜与动态 | `python` | 是 | 抓取 B 站全站热门榜及指定 UP 主最新投稿 |
| `foreverblog` | 十年之约签约博客 | `typescript` | 是 | 聚合中文独立博客联盟签约站点最新文章 |
| `github_trending` | GitHub 开源项目推荐 | `python` | 否 | 通过 GitHub 官方搜索接口发现高星开源项目 |
| `hackernews` | Hacker News 科技热榜 | `node` | 否 | 通过 Hacker News 官方 API 拉取技术热点 |
| `ithome` | IT之家快讯 | `node` | 否 | 获取 IT之家官方 RSS 硬件、AI、软件快讯 |
| `oschina_news` | 开源中国资讯 | `python` | 否 | 拉取 OSCHINA 官方资讯 RSS |
| `rss_feed` | 通用 RSS 与 Atom 订阅 | `python` | 否 | 订阅任意公开 RSS 2.0、Atom 1.0、RDF 源 |
| `ruanyifeng_weekly` | 阮一峰科技爱好者周刊 | `python` | 是 | 获取阮一峰网络日志及每周五发布的科技周刊 |
| `sspai` | 少数派精选 | `typescript` | 是 | 订阅少数派官方 RSS 获取效率工具及评测文章 |
| `telegram_channel` | Telegram 公开频道 | `python` | 否 | 抓取公开 Telegram 频道网页版消息 |
| `v2ex_hot` | V2EX 技术社区热门 | `python` | 否 | 通过 V2EX 官方公开 JSON 接口获取热门话题 |

## 插件自带分类方案

部分垂直领域插件会在 `manifest.json` 中内置 `taxonomy` 定义。安装或同步插件时，系统会自动生成对应的三级标签方案并关联至该模块，减少手工维护标签规则的工作量。管理员仍可在分类模型页面自由调整或切换方案。
