# Utopia Daily

> A Modular Information Aggregation And Processing System With Push Tools

[简体中文](../../../README.md) | [English](README_en.md) | [日本語](README_ja.md) | [한국어](README_ko.md) | 繁體中文

一個旨在建構全模組化新聞擷取、分析與分發的平台，支援可擴充外掛商店載入、排程任務調度、視覺化管理後台以及簡潔的報紙閱讀前端。

靈感來源：[TrendRadar](https://github.com/sansan0/TrendRadar)

## Demo

[UtopiaXC Daily](https://daily.utopiaxc.com/)  
為規避法律風險，目前線上 Demo 僅供檢視部分資料來源的展示前端，不開放新使用者註冊。若希望完整體驗，請自行於本機使用 Docker 部署測試。

## 完整文件

請造訪 [Utopia Daily Doc](https://docs-ud.utopiaxc.com/) 取得更多詳情。

## 免責聲明

本專案為通用資料處理與資訊聚合框架，旨在提升個人資訊索引與閱讀效率。嚴禁利用本框架開發任何違反當地法律法規、侵犯他人著作權或非法取得電腦資訊系統資料的外掛或模組。

本儲存庫不對任何基於本框架開發的第三方外掛合法性負責。使用者在使用過程中產生的任何法律風險與後果，概與本儲存庫貢獻者無關。請僅用於合規的技術研究與個人學習。

## 快速開始

### 方法一：Docker（推薦）

儲存庫根目錄提供了 [docker-compose.example.yml](../../../docker-compose.example.yml)，複製並按需修改後即可一鍵啟動：

```bash
cp docker-compose.example.yml docker-compose.yml
docker compose up -d
```

也可直接使用 `docker run` 啟動：

```bash
docker run -d \
  --name utopia-daily \
  --restart unless-stopped \
  -p 5197:5197 \
  -v $(pwd)/data:/app/data \
  -e TZ=Asia/Taipei \
  ghcr.io/utopiaxc/utopia_daily:latest
```

所有持久化設定、資料庫、日誌、模型與外掛主題統一儲存在 `./data` 目錄中，遷移或備份僅需同步該目錄。首次啟動後，主控台日誌與 `data/config/config.yaml` 會輸出一次性啟用權杖，造訪 `http://localhost:5197` 即可完成初始化啟用。

### 方法二：直接執行

**預編譯二進位檔**

前往 Releases 頁面下載對應系統與架構的壓縮檔並解壓縮，可依 [config.example.yaml](../../../data/config/config.example.yaml) 調整 `data/config/config.yaml`，隨後啟動程式：

```bash
# Linux / macOS
./utopia_daily

# Windows PowerShell
.\utopia_daily.exe
```

**從原始碼建置執行**

需提前安裝 Go、Node.js 與 npm；如需執行 Python 或 Node.js 外部外掛，請同時準備 Python 與 Node.js 執行環境。

```bash
cd web/dashboard && npm ci && npm run build
cd ../newspaper && npm ci && npm run build
cd ../..
go build -o utopia_daily ./cmd/utopia_daily
./utopia_daily
```

服務預設監聽 `5197` 連接埠，可透過 `-config` 參數指定自訂設定檔路徑。首次啟動後同樣使用終端輸出或設定檔中的啟用權杖完成初始化。

### 環境變數

除編輯 `data/config/config.yaml` 外，還可透過環境變數覆寫執行參數：

- 服務監聽：`UDAILY_SERVER_HOST`、`UDAILY_SERVER_PORT`、`UDAILY_SERVER_MODE`
- 公開基址：`UDAILY_BASE_URL`
- 資料庫設定：`UDAILY_DB_DRIVER`、`UDAILY_DB_DSN`
- 安全金鑰：`UDAILY_JWT_SECRET`
- 儲存與日誌：`UDAILY_PLUGINS_DIR`、`UDAILY_CACHE_DIR`、`UDAILY_LOG_LEVEL`

## 外部外掛

系統內建線上外掛商店，安裝後可以直接從商店下載對應的擷取或推送外掛，或下載前端樣式。官方商店僅提供無法律風險的外掛，若加入其他來源進行擷取，一切概與本儲存庫無關。

關於如何建構商店與擴充元件的文件：
- 商店協定文件：[Store Protocol](https://docs-ud.utopiaxc.com/development/store-protocol)
- 外掛開發規範：[Plugin SPEC](https://docs-ud.utopiaxc.com/development/plugin-spec)
- 主題開發規範：[Theme SPEC](https://docs-ud.utopiaxc.com/development/theme-spec)

## MCP

本系統提供 MCP 介面支援，你可以將本系統整合至其他 AI Agent，例如 OpenClaw，其他 Agent 可透過 MCP 取得系統中所有新聞資料與分類資料等，詳情請參考 [MCP 文件](https://docs-ud.utopiaxc.com/integration/mcp)。

## 捐助

請不要在任何管道以任何方式為本專案付出金錢。  
如果您想捐助本專案，可以向慈善組織或開放原始碼促進會（OSI）捐款，我們會感激不盡。
