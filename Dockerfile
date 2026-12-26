FROM golang:1.27-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/api ./cmd/migrate

FROM alpine:3.22
RUN apk add --no-cache ca-certificates chromium font-noto-cjk tzdata \
    && adduser -D -H -u 10001 app

WORKDIR /app
COPY --from=build /out/ ./bin/
COPY migrations ./migrations

ENV PORT=8080 HOME=/tmp

USER app

HEALTHCHECK --interval=10s --timeout=3s --start-period=10s --retries=3 \
    CMD wget -qO /dev/null "http://127.0.0.1:${PORT}/healthz" || exit 1

CMD ["/app/bin/api"]
