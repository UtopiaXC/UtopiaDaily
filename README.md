# Utopia Daily

> A Modular Information Aggregation And Processing System With Push Tools

简体中文 | [English](assets/docs/README/README_en.md) | [日本語](assets/docs/README/README_ja.md) | [한국어](assets/docs/README/README_ko.md) | [繁體中文](assets/docs/README/README_zh-TW.md)

一个去旨在构建全模块化的新闻抓取、分析与分发的平台，支持可拓展插件商店加载、定时任务调度、可视化管理后台以及简洁的报纸阅读前端。

灵感来源：[TrendRadar](https://github.com/sansan0/TrendRadar)

## Demo
[UtopiaXC Daily](https://daily.utopiaxc.com/)  
为规避法律风险，目前在线Demo仅供查看部分数据源的展示前端，不开放新用户注册。如果希望完整体验，请在自主在本地使用Docker部署测试。  

## 完整文档
请访问 [Utopia Daily Doc](https://docs-ud.utopiaxc.com/) 获取更多详情。  

## 免责声明

本项目为通用数据处理与信息聚合框架，旨在提升个人资讯索引与阅读效率。严禁利用本框架开发任何违反当地法律法规、侵犯他人版权或非法获取计算机信息系统数据的插件或模块。

本仓库不对任何基于本框架开发的第三方插件的合法性负责。用户在使用过程中产生的任何法律风险与后果，概与本仓库贡献者无关。请仅用于合规的技术研究与个人学习。

## 快速开始
### 方法一：Docker （推荐）

仓库根目录提供了 [docker-compose.example.yml](docker-compose.example.yml)，复制并按需修改后即可一键启动：

```bash
cp docker-compose.example.yml docker-compose.yml
docker compose up -d
```

也可直接使用 `docker run` 启动：

```bash
docker run -d \
  --name utopia-daily \
  --restart unless-stopped \
  -p 5197:5197 \
  -v $(pwd)/data:/app/data \
  -e TZ=Asia/Shanghai \
  ghcr.io/utopiaxc/utopia_daily:latest
```

所有持久化配置、数据库、日志、模型与插件主题统一保存在 `./data` 目录中，迁移或备份仅需同步该目录。首次启动后，控制台日志与 `data/config/config.yaml` 会输出一次性激活令牌，访问 `http://localhost:5197` 即可完成初始化激活。

### 方法二：直接运行

**预编译二进制**

前往 Releases 页面下载对应系统与架构的压缩包并解压，可根据 [config.example.yaml](data/config/config.example.yaml) 调整 `data/config/config.yaml`，随后启动程序：

```bash
# Linux / macOS
./utopia_daily

# Windows PowerShell
.\utopia_daily.exe
```

**从源码构建运行**

需提前安装 Go、Node.js 与 npm；如需运行 Python 或 Node.js 外部插件，请同时准备 Python 与 Node.js 运行环境。

```bash
cd web/dashboard && npm ci && npm run build
cd ../newspaper && npm ci && npm run build
cd ../..
go build -o utopia_daily ./cmd/utopia_daily
./utopia_daily
```

服务默认监听 `5197` 端口，可通过 `-config` 参数指定自定义配置文件路径。首次启动后同样使用终端输出或配置文件中的激活令牌完成初始化。

### 环境变量

除编辑 `data/config/config.yaml` 外，还可通过环境变量覆盖运行参数：

- 服务监听：`UDAILY_SERVER_HOST`、`UDAILY_SERVER_PORT`、`UDAILY_SERVER_MODE`
- 公开基址：`UDAILY_BASE_URL`
- 数据库配置：`UDAILY_DB_DRIVER`、`UDAILY_DB_DSN`
- 安全密钥：`UDAILY_JWT_SECRET`
- 存储与日志：`UDAILY_PLUGINS_DIR`、`UDAILY_CACHE_DIR`、`UDAILY_LOG_LEVEL`

## 外部插件

系统内置了一个在线插件商店，安装后可以直接从插件商店下载对应的抓取或推送插件，或下载前端样式。官方商店只提供完全没有法律风险的插件，如果添加其他源进行抓取，一切概与本仓库无关。  

关于如何构建商店的文档：  
- 商店协议文档： [Store Protocol](https://docs-ud.utopiaxc.com/development/store-protocol)  
- 插件开发规范： [Plugin SPEC](https://docs-ud.utopiaxc.com/development/plugin-spec)
- 主题开发规范： [Theme SPEC](https://docs-ud.utopiaxc.com/development/theme-spec)

## MCP
本系统提供MCP接口支持，你可以将本系统集成其他AI Agent中，比如OpenClaw，其他Agent可以通过MCP获取系统中所有的新闻数据、分类数据等，详情请参考 [MCP文档](https://docs-ud.utopiaxc.com/integration/mcp)

## 捐助

请不要在任何渠道以任何方式为本项目付出金钱。  
如果您想捐助本项目，您可以向慈善组织或开放源代码促进会（开源组织，OSI）捐款，我们会感激不尽。
