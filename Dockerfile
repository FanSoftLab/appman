# syntax=docker/dockerfile:1.4

ARG GO_VERSION=1.27
ARG BUILD_TARGET=all

# --- stable OS deps (no VERSION/TIME/COMMIT) ---
FROM golang:${GO_VERSION}-bookworm AS system
RUN --mount=type=cache,target=/var/cache/apt,sharing=locked \
    --mount=type=cache,target=/var/lib/apt,sharing=locked \
    rm -f /etc/apt/apt.conf.d/docker-clean && \
    apt-get update && apt-get install -y --no-install-recommends \
      git ca-certificates build-essential

FROM system AS builder
ARG BUILD_TARGET
ARG APP_VERSION=dev
ARG BUILD_TIME=unknown
ARG BUILD_COMMIT=unknown
ARG VERSION_LDFLAGS="-X main.BuildVersion=${APP_VERSION} -X main.BuildTime=${BUILD_TIME} -X main.BuildSource=${BUILD_COMMIT}"
WORKDIR /app

# Go modules — invalidate only when go.mod/go.sum change
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download

COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod tidy && go mod verify

# Build for a single target (controlled by build.sh --platform)
ARG TARGETOS=linux
ARG TARGETARCH=amd64
ARG CGO_ENABLED=1
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=${CGO_ENABLED} GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w ${VERSION_LDFLAGS}" \
    -o /app/build/bin/appman${EXT} .

# Export stage for `docker build --output type=local`
FROM scratch AS exporter
COPY --from=builder /app/build/bin /build/bin