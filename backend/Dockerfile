# Этап 1: Компиляция Go-бинарника
FROM golang:1.27-alpine AS builder
WORKDIR /app

COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /gsubot ./

# Этап 2: Финальный минимальный образ
FROM alpine:latest
WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /gsubot /usr/local/bin/gsubot
COPY configs/backend/entrypoint.sh /app/configs/backend/entrypoint.sh
COPY configs/backend/healthcheck.sh /app/configs/backend/healthcheck.sh

RUN chmod +x /app/configs/backend/entrypoint.sh /app/configs/backend/healthcheck.sh \
    && mkdir -p /app/storage/schedules /app/storage/input /app/storage/raw /app/storage/state

EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --retries=3 CMD ["/app/configs/backend/healthcheck.sh"]
ENTRYPOINT ["/app/configs/backend/entrypoint.sh"]
