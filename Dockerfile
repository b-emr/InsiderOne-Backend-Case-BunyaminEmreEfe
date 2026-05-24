# syntax=docker/dockerfile:1

FROM golang:1.26.3-alpine AS builder

RUN apk add --no-cache ca-certificates git

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ cmd/
COPY internal/ internal/

ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_TIME=unknown
ARG TARGETOS=linux
ARG TARGETARCH

RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build \
    -trimpath \
    -ldflags "-s -w \
      -X 'github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/version.Version=${VERSION}' \
      -X 'github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/version.Commit=${COMMIT}' \
      -X 'github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/version.BuildTime=${BUILD_TIME}'" \
    -o /out/league-api \
    ./cmd/api

FROM alpine:3.21

RUN apk add --no-cache ca-certificates wget \
    && addgroup -S app \
    && adduser -S app -G app

WORKDIR /app

COPY --from=builder /out/league-api /app/league-api
COPY web/static/ /app/web/static/
COPY migrations/ /app/migrations/

USER app

EXPOSE 8080

ENV HTTP_ADDR=:8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/healthz >/dev/null || exit 1

ENTRYPOINT ["/app/league-api"]
