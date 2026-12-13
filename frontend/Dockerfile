# Этап 1: Сборка фронтенда
FROM node:22-alpine AS builder
WORKDIR /app

COPY frontend/package*.json ./
RUN npm ci

COPY frontend/ ./
RUN npm run build

# Этап 2: Упаковка в лёгкий образ
FROM alpine:latest
WORKDIR /app

COPY --from=builder /app/dist /dist
COPY configs/frontend/entrypoint.sh /app/configs/frontend/entrypoint.sh
COPY configs/frontend/healthcheck.sh /app/configs/frontend/healthcheck.sh

RUN chmod +x /app/configs/frontend/entrypoint.sh /app/configs/frontend/healthcheck.sh

HEALTHCHECK --interval=10s --timeout=3s --retries=3 CMD ["/app/configs/frontend/healthcheck.sh"]
ENTRYPOINT ["/app/configs/frontend/entrypoint.sh"]