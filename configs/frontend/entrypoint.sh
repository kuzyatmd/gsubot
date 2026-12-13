#!/usr/bin/env sh
# configs/frontend/entrypoint.sh
set -e

if [ "${APP_ENV:-dev}" = "dev" ]; then
    echo "[frontend] Запуск Vite dev-сервера..."
    cd /app/frontend
    npm install
    exec npm run dev -- --host 0.0.0.0 --port 5173
fi

echo "[frontend] Копирование собранной статики в /out..."
mkdir -p /out
rm -rf /out/*
cp -r /dist/. /out/
echo "[frontend] Статика успешно скопирована."
