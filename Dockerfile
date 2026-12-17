FROM --platform=$BUILDPLATFORM node:22-alpine AS frontend-builder

ARG APP_VERSION=0.2.2
ENV APP_VERSION=${APP_VERSION}

WORKDIR /src/web/dashboard
COPY web/dashboard/package.json web/dashboard/package-lock.json* ./
RUN npm ci
COPY web/dashboard .
RUN npm run build

WORKDIR /src/web/newspaper
COPY web/newspaper/package.json web/newspaper/package-lock.json* ./
RUN npm ci
COPY web/newspaper .
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.25-bookworm AS backend-builder

ENV GOTOOLCHAIN=auto
ARG TARGETOS
ARG TARGETARCH
ARG APP_VERSION=0.2.2

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
COPY web/embed.go ./web/embed.go
COPY --from=frontend-builder /src/web/dashboard/dist ./web/dashboard/dist
COPY --from=frontend-builder /src/web/newspaper/dist ./web/newspaper/dist

RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} go build \
    -trimpath \
    -ldflags="-s -w -X github.com/UtopiaXC/UtopiaDaily/internal/config.Version=${APP_VERSION} -X github.com/UtopiaXC/UtopiaDaily/internal/module.DefaultVersion=${APP_VERSION}" \
    -o /out/utopia_daily ./cmd/utopia_daily

FROM debian:bookworm-slim

ARG APP_VERSION=0.2.2

ENV DEBIAN_FRONTEND=noninteractive \
    PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1 \
    TZ=Asia/Shanghai \
    UDAILY_SERVER_HOST=0.0.0.0 \
    UDAILY_SERVER_PORT=5197 \
    UDAILY_SERVER_MODE=release

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    nodejs \
    npm \
    python3 \
    python3-pip \
    python3-venv \
    tini \
    tzdata \
    && rm -rf /var/lib/apt/lists/*

COPY --from=ghcr.io/astral-sh/uv:latest /uv /uvx /usr/local/bin/

WORKDIR /app

COPY --from=backend-builder /out/utopia_daily /app/utopia_daily
COPY data/config/config.example.yaml /app/data/config/config.example.yaml

RUN mkdir -p \
    /app/data/config \
    /app/data/db \
    /app/data/logs \
    /app/data/models/onnx \
    /app/data/plugins/scrapers \
    /app/data/plugins/push \
    /app/data/themes/newspaper \
    /app/data/themes/push \
    /app/cache/locales \
    /app/cache/onnx_runtime

VOLUME ["/app/data"]

EXPOSE 5197

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
  CMD ["python3", "-c", "import urllib.request; urllib.request.urlopen('http://127.0.0.1:5197/healthz', timeout=3)"]

ENTRYPOINT ["/usr/bin/tini", "--"]
CMD ["/app/utopia_daily"]
 