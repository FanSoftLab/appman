# syntax=docker/dockerfile:1.4

# Global ARGs declared here but MUST NOT be used in the system stage.
ARG BUILD_TARGET=all
ARG GO_VERSION=1.23

# --- stable OS deps (no VERSION/TIME/COMMIT) ---
FROM golang:${GO_VERSION}-bookworm AS system
RUN --mount=type=cache,target=/var/cache/apt,sharing=locked \
    --mount=type=cache,target=/var/lib/apt,sharing=locked \
    rm -f /etc/apt/apt.conf.d/docker-clean && \
    apt-get update && apt-get install -y --no-install-recommends \
      build-essential git ca-certificates \
    && rm -rf /var/lib/apt/lists/*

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

# Copy source
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod tidy && go mod verify

# Tests
ARG RUN_TESTS=false
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    if [ "$RUN_TESTS" = "true" ]; then go test ./...; fi
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go vet ./...

# Build - cross-compile loop over platforms
ARG PLATFORMS="linux/amd64"
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    set -eu; \
    for platform in ${PLATFORMS}; do \
        GOOS="${platform%/*}"; \
        GOARCH="${platform#*/}"; \
        EXT=""; \
        [ "$GOOS" = "windows" ] && EXT=".exe"; \
        mkdir -p "/app/build/bin/${GOOS}_${GOARCH}"; \
        CGO_ENABLED=0 GOOS="$GOOS" GOARCH="$GOARCH" \
            go build -trimpath -ldflags="-s -w ${VERSION_LDFLAGS}" \
            -o "/app/build/bin/${GOOS}_${GOARCH}/appman${EXT}" .; \
    done

# Export stage for `docker build --output type=local`
FROM scratch AS exporter
COPY --from=builder /app/build/bin /build/bin