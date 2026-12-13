#!/usr/bin/env sh
# configs/frontend/healthcheck.sh
set -e

if [ "${APP_ENV:-dev}" = "dev" ]; then
    wget -q --spider "http://127.0.0.1:5173" || exit 1
else
    test -f /out/index.html || exit 1
fi