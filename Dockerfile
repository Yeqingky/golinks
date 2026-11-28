FROM --platform=$BUILDPLATFORM node:24-alpine AS web

RUN npm install -g pnpm@12.14.0
WORKDIR /src
COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./web/
RUN pnpm --dir web install --frozen-lockfile
COPY web ./web
RUN pnpm --dir web build

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build

ARG TARGETOS
ARG TARGETARCH

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY embed.go ./
COPY cmd ./cmd
COPY internal ./internal
COPY --from=web /src/web/dist ./web/dist
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -buildvcs=false -trimpath -ldflags="-s -w" -o /out/golinks ./cmd/golinks

FROM alpine:3.22

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S -g 10001 golinks \
    && adduser -S -D -H -u 10001 -G golinks golinks \
    && mkdir -p /data/geoip \
    && chown 10001:10001 /data/geoip

WORKDIR /app
COPY --from=build /out/golinks /app/golinks
ENV GEOIP_DIR=/data/geoip

USER 10001:10001
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget -q -O /dev/null http://127.0.0.1:8080/healthz || exit 1
ENTRYPOINT ["/app/golinks"]
