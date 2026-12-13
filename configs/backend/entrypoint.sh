#!/usr/bin/env sh
# configs/backend/entrypoint.sh
set -e

if [ "${APP_ENV:-dev}" = "dev" ]; then
    echo "[backend] Запуск в режиме разработки (air)..."
    exec air -c /app/configs/backend/.air.toml
fi

echo "[backend] Запуск production-сервера..."
exec /usr/local/bin/gsubot