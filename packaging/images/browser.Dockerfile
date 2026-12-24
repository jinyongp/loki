# syntax=docker/dockerfile:1@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183

FROM --platform=$BUILDPLATFORM golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e AS build
ARG TARGETOS
ARG TARGETARCH
ARG LOKI_VERSION
ARG LOKI_REVISION
ARG LOKI_DATE
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY modules ./modules
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS="$TARGETOS" GOARCH="$TARGETARCH" \
    go build -trimpath \
      -ldflags="-s -w -X loki/internal/buildinfo.Version=$LOKI_VERSION -X loki/internal/buildinfo.Commit=$LOKI_REVISION -X loki/internal/buildinfo.Date=$LOKI_DATE" \
      -o /out/loki ./cmd/loki

FROM alpine:3.25.1@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e
ARG LOKI_VERSION
ARG LOKI_REVISION
ARG CHROMIUM_VERSION=159.0.8154.58-r0
LABEL org.opencontainers.image.title="Loki Browser" \
      org.opencontainers.image.source="https://github.com/jinyongp/loki" \
      org.opencontainers.image.licenses="Apache-2.0" \
      org.opencontainers.image.version="$LOKI_VERSION" \
      org.opencontainers.image.revision="$LOKI_REVISION" \
      io.loki.browser.name="chromium" \
      io.loki.browser.version="$CHROMIUM_VERSION"

RUN apk add --no-cache "chromium=$CHROMIUM_VERSION" font-opensans \
 && addgroup -g 10001 -S workspace \
 && addgroup -g 10003 -S browser \
 && adduser -S -D -H -u 10003 -G browser browser \
 && addgroup browser workspace \
 && install -d -o 10003 -g 10003 -m 0700 /var/lib/loki/browser /var/lib/loki/browser-downloads \
 && install -d -o 0 -g 10001 -m 0750 /run/loki \
 && install -d -m 0755 /opt/loki/bin

COPY --from=build /out/loki /opt/loki/bin/loki
COPY packaging/images/config/loki.toml /etc/loki/loki.toml
COPY packaging/images/config/execution-contract.json /usr/share/doc/loki/container-execution-contract.json

ENV PATH=/opt/loki/bin:/usr/bin:/bin \
    LANG=C.UTF-8 \
    LC_ALL=C.UTF-8
USER 10003:10003
WORKDIR /var/lib/loki/browser
ENTRYPOINT ["/opt/loki/bin/loki"]
CMD ["version"]
