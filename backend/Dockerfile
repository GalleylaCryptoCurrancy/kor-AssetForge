# syntax=docker/dockerfile:1.7
#
# Multi-stage build for the AssetForge API (#507).
#   builder  - full Go toolchain, module + build caches (never shipped)
#   runtime  - alpine + CA certs + tzdata + one static binary (~40-60MB)
#
# Alpine (not distroless) is kept for the runtime because the Kubernetes
# preStop hook and the production compose entrypoint rely on /bin/sh, and the
# compose healthcheck uses busybox wget. See docs/DOCKER.md.

ARG GO_VERSION=1.25
ARG ALPINE_VERSION=3.20

# ---------------------------------------------------------------------------
# Build stage
# ---------------------------------------------------------------------------
FROM golang:${GO_VERSION}-alpine AS builder

WORKDIR /src

# Dependencies first: this layer is reused until go.mod/go.sum change.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

# -trimpath + -s -w strip local paths, symbol table and DWARF (~30% smaller).
# Migrations and locales are go:embed'ed, so the binary is self-contained.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux \
    go build -trimpath -ldflags="-s -w" \
      -o /out/assetforge-api .

# ---------------------------------------------------------------------------
# Runtime stage
# ---------------------------------------------------------------------------
FROM alpine:${ALPINE_VERSION} AS runtime

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S -g 1000 app \
    && adduser -S -D -H -u 1000 -G app app

WORKDIR /app
COPY --from=builder --chown=app:app /out/assetforge-api /app/assetforge-api

USER 1000:1000
ENV GIN_MODE=release
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=30s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/health >/dev/null || exit 1

ENTRYPOINT ["/app/assetforge-api"]
