# 项目结构

Utopia Daily 采用单一 Go 服务工程内嵌双 Vue 3 前端应用的架构，官方插件商店内容独立维护在 `store/` 目录。

## 顶层目录

```text
UtopiaDaily/
├── cmd/
│   └── utopia_daily/       # 程序入口、依赖装配
├── internal/
│   ├── classification/     # ONNX 本地分类、LLM 分类、翻译引擎
│   ├── common/             # 通用错误码、响应封装
│   ├── config/             # YAML 配置加载、环境变量覆盖、时区、参数注册表
│   ├── database/           # 数据库连接、自动迁移、权限码、默认数据初始化
│   ├── event/              # 事件总线、数据库审计记录器
│   ├── i18n/               # 12 种语言界面包、默认分类字典
│   ├── logger/             # 结构化日志、永久日志轮转
│   ├── mcp/                # Streamable HTTP MCP 服务端实现
│   ├── model/              # GORM 数据模型定义
│   ├── module/             # 插件契约、外部多运行时适配器、内置 SMTP 推送器
│   ├── pkg/                # 邮件发送、代理桥接、子进程执行、i18n 组装工具
│   ├── repository/         # 数据访问层
│   ├── runtime/            # Python、Node.js 环境探测
│   ├── scheduler/          # Cron 定时任务调度器
│   ├── security/           # PoW 验证码、JWT、TOTP、WebAuthn 会话存储、中间件
│   ├── service/            # 业务逻辑服务层
│   ├── theme/              # 主题注册表、内置推送模板、Go Template 渲染器
│   └── transport/http/     # Gin 路由、HTTP 控制器
├── web/
│   ├── dashboard/          # Vue 3 管理后台前端
│   ├── newspaper/          # Vue 3 公开报纸阅读前端
│   └── embed.go            # Go embed 静态资源打包入口
├── store/                  # 官方扩展商店源、插件源码、打包产物、store.json
├── data/                   # 运行时持久化目录、配置示例
├── assets/                 # 协议文档、版本发布说明、VitePress 官方文档
│   └── docs/vitepress/     # VitePress 文档站点
├── Dockerfile
└── docker-compose.example.yml
```

## 后端分层说明

- `transport/http`：处理路由注册、鉴权中间件、参数校验、响应序列化，路由定义位于 `internal/transport/http/router.go`。
- `service`：承载业务规则、事务编排、角色白名单过滤、商店安装回滚、分类队列调度。
- `repository`：封装 GORM 查询细节，隔离 SQLite、MySQL、PostgreSQL 差异。
- `module`：定义抓取模块、推送模块统一接口，`external` 子包通过 Stdio JSON 协议管理外部脚本及隔离虚拟环境。

## 本地开发流程

1. 构建管理后台：

```bash
cd web/dashboard
npm ci
npm run build
```

2. 构建报纸阅读前端：

```bash
cd web/newspaper
npm ci
npm run build
```

3. 运行测试、启动 Go 后端服务：

```bash
go test ./...
go run ./cmd/utopia_daily
```

4. 本地预览文档站点：

```bash
cd assets/docs/vitepress
npm install
npm run docs:dev
```
