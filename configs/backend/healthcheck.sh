#!/usr/bin/env sh
# configs/backend/healthcheck.sh
set -e

wget -q --spider "http://127.0.0.1:${PORT:-8080}/health" || exit 1