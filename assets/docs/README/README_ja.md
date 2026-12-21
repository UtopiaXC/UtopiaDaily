# Utopia Daily

> A Modular Information Aggregation And Processing System With Push Tools

[简体中文](../../../README.md) | [English](README_en.md) | 日本語 | [한국어](README_ko.md) | [繁體中文](README_zh-TW.md)

完全モジュール化されたニュース収集・分析・配信プラットフォームです。拡張プラグインストアからの動的読み込み、定期タスクスケジューリング、管理ダッシュボード、シンプルな新聞風リーダーフロントエンドを備えています。

着想元：[TrendRadar](https://github.com/sansan0/TrendRadar)

## デモ

[UtopiaXC Daily](https://daily.utopiaxc.com/)  
法的リスクを回避するため、オンラインデモでは一部データソースの閲覧フロントエンドのみを公開しており、新規ユーザー登録は無効です。すべての機能を試す場合は、ローカル環境に Docker でデプロイしてください。

## ドキュメント

詳細は [Utopia Daily Doc](https://docs-ud.utopiaxc.com/) を参照してください。

## 免責事項

本プロジェクトは、個人の情報整理と閲覧効率を高めるための汎用データ処理・情報集約フレームワークです。現地の法令に違反する行為、著作権侵害、またはコンピュータシステムへの不正アクセスを行うプラグインやモジュールの開発には絶対に使用しないでください。

本リポジトリは、本フレームワークを基に開発されたサードパーティ製プラグインの適法性について一切の責任を負いません。利用に伴って発生するいかなる法的リスクや結果も利用者の責任となります。適法な技術研究および個人学習の目的にのみ使用してください。

## クイックスタート

### 方法 1：Docker（推奨）

リポジトリルートに [docker-compose.example.yml](../../../docker-compose.example.yml) を用意しています。コピーして必要に応じて編集すればすぐに起動できます。

```bash
cp docker-compose.example.yml docker-compose.yml
docker compose up -d
```

`docker run` で直接起動することも可能です。

```bash
docker run -d \
  --name utopia-daily \
  --restart unless-stopped \
  -p 5197:5197 \
  -v $(pwd)/data:/app/data \
  -e TZ=Asia/Tokyo \
  ghcr.io/utopiaxc/utopia_daily:latest
```

設定ファイル、データベース、ログ、モデル、プラグイン、テーマはすべて `./data` ディレクトリに保存されます。バックアップや移行はこのディレクトリを同期するだけで完了します。初回起動時にコンソールログと `data/config/config.yaml` に使い捨てのアクティベーショントークンが出力されるため、`http://localhost:5197` にアクセスして初期化を完了してください。

### 方法 2：直接実行

**ビルド済みバイナリ**

Releases ページからOS・アーキテクチャに対応するアーカイブをダウンロードして展開し、[config.example.yaml](../../../data/config/config.example.yaml) を参考に `data/config/config.yaml` を調整してから起動します。

```bash
# Linux / macOS
./utopia_daily

# Windows PowerShell
.\utopia_daily.exe
```

**ソースからビルド**

事前に Go、Node.js、npm をインストールしてください。Python または Node.js 製の外部プラグインを利用する場合は、それぞれのランタイム環境も用意してください。

```bash
cd web/dashboard && npm ci && npm run build
cd ../newspaper && npm ci && npm run build
cd ../..
go build -o utopia_daily ./cmd/utopia_daily
./utopia_daily
```

デフォルトでは `5197` ポートで待機します。`-config` オプションで任意の設定ファイルパスを指定できます。初回起動時は同じくターミナル出力または設定ファイルのトークンで初期化を行います。

### 環境変数

`data/config/config.yaml` の編集に加え、環境変数で実行パラメータを上書きできます。

- サーバー待受：`UDAILY_SERVER_HOST`、`UDAILY_SERVER_PORT`、`UDAILY_SERVER_MODE`
- 公開ベース URL：`UDAILY_BASE_URL`
- データベース：`UDAILY_DB_DRIVER`、`UDAILY_DB_DSN`
- セキュリティキー：`UDAILY_JWT_SECRET`
- ストレージ・ログ：`UDAILY_PLUGINS_DIR`、`UDAILY_CACHE_DIR`、`UDAILY_LOG_LEVEL`

## 外部プラグイン

オンラインプラグインストアを内蔵しており、収集プラグイン、通知プラグイン、フロントエンドテーマをそのままダウンロードできます。公式ストアでは法的リスクのないプラグインのみを提供しています。他のストアソースを追加して取得を行った場合、本リポジトリは一切関知しません。

ストアおよび拡張機能の開発ドキュメント：
- ストアプロトコル：[Store Protocol](https://docs-ud.utopiaxc.com/development/store-protocol)
- プラグイン開発仕様：[Plugin SPEC](https://docs-ud.utopiaxc.com/development/plugin-spec)
- テーマ開発仕様：[Theme SPEC](https://docs-ud.utopiaxc.com/development/theme-spec)

## MCP

MCP インターフェースを内蔵しており、OpenClaw などの AI Agent と連携してニュースデータや分類データなどを取得できます。詳細は [MCP ドキュメント](https://docs-ud.utopiaxc.com/integration/mcp) を参照してください。

## 寄付

いかなる経路・方法でも本プロジェクトへ金銭を支払わないでください。  
支援をご希望の場合は、慈善団体または Open Source Initiative（OSI）へご寄付いただけますと幸いです。
