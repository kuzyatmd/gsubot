#!/usr/bin/env sh
# configs/backend/entrypoint.sh
set -e

if [ "${APP_ENV:-prod}" = "dev" ]; then
    AIR_BIN="${GOPATH:-/go}/bin/air"
    if [ ! -x "$AIR_BIN" ]; then
        echo "[backend] Установка air для hot-reload..."
        go install github.com/air-verse/air@latest
    fi
    echo "[backend] Запуск в режиме разработки (air)..."
    exec "$AIR_BIN" -c /app/configs/backend/.air.toml
else
    echo "[backend] Запуск production-сервера..."
    exec /usr/local/bin/gsubot
fi

echo "[backend] Запуск production-сервера..."
exec /usr/local/bin/gsubot