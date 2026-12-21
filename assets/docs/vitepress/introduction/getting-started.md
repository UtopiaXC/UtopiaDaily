# 快速开始

Utopia Daily 默认监听 `5197` 端口，所有持久化配置、数据库、日志、模型、插件及主题均保存在 `data` 目录内，迁移或备份仅需同步该目录。

## Docker Compose 部署

推荐使用 Docker Compose。将以下内容保存为 `docker-compose.yml` 后执行 `docker compose up -d`：

```yaml
services:
  utopia-daily:
    image: ghcr.io/utopiaxc/utopia_daily:latest
    container_name: utopia-daily
    restart: unless-stopped
    ports:
      - "5197:5197"
    environment:
      TZ: Asia/Shanghai
      UDAILY_SERVER_HOST: 0.0.0.0
      UDAILY_SERVER_PORT: 5197
      UDAILY_SERVER_MODE: release
      UDAILY_BASE_URL: http://localhost:5197
      UDAILY_DB_DRIVER: sqlite
      UDAILY_DB_DSN: data/db/utopia_daily.db
    volumes:
      - ./data:/app/data
```

也可直接通过 `docker run` 启动：

```bash
docker run -d \
  --name utopia-daily \
  --restart unless-stopped \
  -p 5197:5197 \
  -v "$(pwd)/data:/app/data" \
  -e TZ=Asia/Shanghai \
  ghcr.io/utopiaxc/utopia_daily:latest
```

## 预编译二进制运行

前往 [GitHub Releases](https://github.com/UtopiaXC/UtopiaDaily/releases) 下载对应平台压缩包并解压，随后执行二进制文件：

```bash
# Linux 或 macOS
./utopia_daily

# 自定义配置文件路径
./utopia_daily -config /path/to/config.yaml
```

```powershell
# Windows PowerShell
.\utopia_daily.exe

# 自定义配置文件路径
.\utopia_daily.exe -config D:\utopia\config.yaml
```

若计划运行 Python、Node.js 或 TypeScript 外部插件，请确保宿主机已安装对应运行时环境。

## 从源码构建

构建前需要准备 Go、Node.js、npm。依次构建管理后台、阅读前端及 Go 服务端：

```bash
cd web/dashboard && npm ci && npm run build
cd ../newspaper && npm ci && npm run build
cd ../..
go build -o utopia_daily ./cmd/utopia_daily
./utopia_daily
```

后端通过 Go `embed` 将前端产物打包进单一可执行文件，运行时无需单独部署 Nginx。

## 首次启动初始化

首次启动时，程序会在终端日志及 `data/config/config.yaml` 的 `server.setup_token` 字段输出一次性激活令牌：

```text
========================================
SYSTEM ACTIVATION REQUIRED
Setup Token: 9b791a394e2dd861cfe02056c4192549
Config File: data/config/config.yaml
========================================
```

访问 `http://localhost:5197/dashboard`，按照向导依次完成站点设置、SMTP 邮件配置及管理员账号创建。

![初始化向导](../images/init.png)

## 完整配置文件示例

程序首次运行会自动生成 `data/config/config.yaml`，完整配置结构如下：

```yaml
site:
  name: Utopia Daily
  description: Modular news aggregation and distribution platform
  base_url: http://localhost:5197
  default_locale: en_US

server:
  host: 0.0.0.0
  port: 5197
  mode: release

database:
  driver: sqlite
  dsn: data/db/utopia_daily.db

storage:
  cache_dir: cache
  plugins_dir: data/plugins
  themes_dir: data/themes
  models_dir: data/models

security:
  jwt_secret: ""
  jwt_access_minutes: 120
  jwt_refresh_days: 30
  pow_difficulty: 50000
  max_login_attempts: 5
  lockout_minutes: 15
  allow_registration: false

smtp:
  enabled: false
  host: ""
  port: 465
  encryption: ssl
  from: ""
  from_name: Utopia Daily
  user: ""
  password: ""

logging:
  level: info
  dir: data/logs
  max_size_mb: 20
  max_backups: 10
  max_age_days: 30
  compress: true
  permanent_level: error
```

若 `security.jwt_secret` 留空、长度不足 16 位或为 `CHANGE_ME`，服务启动时会自动生成 32 字节随机十六进制密钥并回写配置文件。

## 数据库驱动

`database.driver` 支持以下三种引擎：

| 驱动值 | 后端 | DSN 示例 |
| --- | --- | --- |
| `sqlite` | SQLite WAL 模式 | `data/db/utopia_daily.db` |
| `postgres` | PostgreSQL | `host=127.0.0.1 user=utopia password=secret dbname=utopia_daily port=5432 sslmode=disable` |
| `mysql` | MySQL | `utopia:secret@tcp(127.0.0.1:3306)/utopia_daily?charset=utf8mb4&parseTime=True&loc=Local` |

SQLite 模式默认启用 `WAL`、`busy_timeout=5000`、`synchronous=NORMAL`、`foreign_keys=ON`，单机部署无需额外数据库服务。

## 环境变量覆盖

环境变量优先级高于 `config.yaml`，适合容器化部署：

| 环境变量 | 对应配置项 | 说明 |
| --- | --- | --- |
| `UDAILY_SERVER_HOST` | `server.host` | 服务监听地址 |
| `UDAILY_SERVER_PORT` | `server.port` | 服务监听端口 |
| `UDAILY_SERVER_MODE` | `server.mode` | 运行模式，可选 `release`、`debug` |
| `UDAILY_BASE_URL` | `site.base_url` | 站点公开访问基址 |
| `UDAILY_DB_DRIVER` | `database.driver` | 数据库驱动：`sqlite`、`postgres`、`mysql` |
| `UDAILY_DB_DSN` | `database.dsn` | 数据库连接字符串 |
| `UDAILY_JWT_SECRET` | `security.jwt_secret` | JWT 签名密钥，兼容 `JWT_SECRET` |
| `UDAILY_LOG_LEVEL` | `logging.level` | 日志等级 |
| `UDAILY_PLUGINS_DIR` | `storage.plugins_dir` | 外部插件目录 |
| `UDAILY_CACHE_DIR` | `storage.cache_dir` | 缓存目录 |
| `UDAILY_THEMES_DIR` | `storage.themes_dir` | 外部主题目录 |
| `UDAILY_MODELS_DIR` | `storage.models_dir` | ONNX 本地模型目录 |
| `UDAILY_LOG_DIR` | `logging.dir` | 日志输出目录 |
