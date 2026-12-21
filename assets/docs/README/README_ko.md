# Utopia Daily

> A Modular Information Aggregation And Processing System With Push Tools

[简体中文](../../../README.md) | [English](README_en.md) | [日本語](README_ja.md) | 한국어 | [繁體中文](README_zh-TW.md)

완전 모듈형 뉴스 수집, 분석, 배포 플랫폼입니다. 확장 플러그인 스토어 로딩, 예약 작업 스케줄링, 시각화 관리 대시보드, 간결한 신문형 리더 프론트엔드를 지원합니다.

영감 출처: [TrendRadar](https://github.com/sansan0/TrendRadar)

## 데모

[UtopiaXC Daily](https://daily.utopiaxc.com/)  
법적 위험을 피하기 위해 온라인 데모는 일부 데이터 소스의 읽기 화면만 제공하며 신규 회원가입을 허용하지 않습니다. 전체 기능을 체험하려면 로컬 환경에 Docker로 직접 배포해 보세요.

## 전체 문서

자세한 내용은 [Utopia Daily Doc](https://docs-ud.utopiaxc.com/)에서 확인할 수 있습니다.

## 면책 조항

본 프로젝트는 개인의 정보 색인 및 읽기 효율을 높이기 위한 범용 데이터 처리 및 정보 수집 프레임워크입니다. 현지 법규를 위반하거나 저작권을 침해하거나 컴퓨터 정보 시스템 데이터에 불법으로 접근하는 플러그인이나 모듈 개발에는 절대 사용할 수 없습니다.

본 저장소는 본 프레임워크를 기반으로 개발된 서드파티 플러그인의 적법성에 대해 책임지지 않습니다. 사용 과정에서 발생하는 모든 법적 위험과 결과는 사용자 본인에게 있습니다. 합법적인 기술 연구 및 개인 학습 용도로만 사용해 주세요.

## 빠른 시작

### 방법 1: Docker (권장)

저장소 루트에 [docker-compose.example.yml](../../../docker-compose.example.yml) 파일이 제공됩니다. 복사 후 필요에 맞게 수정하여 바로 실행할 수 있습니다.

```bash
cp docker-compose.example.yml docker-compose.yml
docker compose up -d
```

`docker run` 명령으로 직접 실행할 수도 있습니다.

```bash
docker run -d \
  --name utopia-daily \
  --restart unless-stopped \
  -p 5197:5197 \
  -v $(pwd)/data:/app/data \
  -e TZ=Asia/Seoul \
  ghcr.io/utopiaxc/utopia_daily:latest
```

모든 영구 설정, 데이터베이스, 로그, 모델, 플러그인, 테마는 `./data` 디렉터리에 통합 저장되므로 백업과 이전 시 해당 디렉터리만 동기화하면 됩니다. 최초 실행 시 콘솔 로그와 `data/config/config.yaml`에 일회용 활성화 토큰이 출력되며 `http://localhost:5197`에 접속해 초기화를 완료할 수 있습니다.

### 방법 2: 직접 실행

**사전 빌드 바이너리**

Releases 페이지에서 운영체제와 아키텍처에 맞는 압축 파일을 내려받아 압축을 풀고, [config.example.yaml](../../../data/config/config.example.yaml)을 참고해 `data/config/config.yaml`을 조정한 뒤 실행합니다.

```bash
# Linux / macOS
./utopia_daily

# Windows PowerShell
.\utopia_daily.exe
```

**소스 코드에서 빌드**

Go, Node.js, npm을 미리 설치해야 합니다. Python 또는 Node.js 외부 플러그인을 실행하려면 해당 런타임 환경도 함께 준비하세요.

```bash
cd web/dashboard && npm ci && npm run build
cd ../newspaper && npm ci && npm run build
cd ../..
go build -o utopia_daily ./cmd/utopia_daily
./utopia_daily
```

기본 포트는 `5197`이며 `-config` 인자로 사용자 지정 설정 파일 경로를 넘길 수 있습니다. 최초 실행 후 터미널 출력 또는 설정 파일의 활성화 토큰으로 초기화를 진행하세요.

### 환경 변수

`data/config/config.yaml` 수정 외에 환경 변수로 실행 파라미터를 덮어쓸 수 있습니다.

- 서버 리슨: `UDAILY_SERVER_HOST`, `UDAILY_SERVER_PORT`, `UDAILY_SERVER_MODE`
- 공개 기본 URL: `UDAILY_BASE_URL`
- 데이터베이스: `UDAILY_DB_DRIVER`, `UDAILY_DB_DSN`
- 보안 키: `UDAILY_JWT_SECRET`
- 저장소 및 로그: `UDAILY_PLUGINS_DIR`, `UDAILY_CACHE_DIR`, `UDAILY_LOG_LEVEL`

## 외부 플러그인

온라인 플러그인 스토어가 내장되어 있어 수집 플러그인, 푸시 플러그인, 프론트엔드 테마를 바로 다운로드할 수 있습니다. 공식 스토어는 법적 위험이 없는 플러그인만 제공합니다. 다른 스토어 소스를 추가해 수집하는 경우 본 저장소와는 무관합니다.

스토어 및 확장 개발 문서:
- 스토어 프로토콜: [Store Protocol](https://docs-ud.utopiaxc.com/development/store-protocol)
- 플러그인 개발 사양: [Plugin SPEC](https://docs-ud.utopiaxc.com/development/plugin-spec)
- 테마 개발 사양: [Theme SPEC](https://docs-ud.utopiaxc.com/development/theme-spec)

## MCP

MCP 인터페이스를 지원하므로 OpenClaw 등 AI Agent와 연동해 뉴스 데이터, 분류 데이터 등을 조회할 수 있습니다. 자세한 내용은 [MCP 문서](https://docs-ud.utopiaxc.com/integration/mcp)를 참고하세요.

## 후원

어떠한 채널이나 방식으로도 본 프로젝트에 금전을 지불하지 말아 주세요.  
후원을 원하신다면 자선 단체나 오픈 소스 이니셔티브(OSI)에 기부해 주시면 감사하겠습니다.
