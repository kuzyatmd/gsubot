#!/usr/bin/env bash
# scripts/_base.sh
set -e

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="$ROOT_DIR/configs/.env"

if [ ! -f "$ENV_FILE" ]; then
    echo "Error: no $ENV_FILE. Copy .env.example into .env"
    exit 1
fi

MODE="prod"
# Проверяем, передан ли флаг dev первым аргументом
if [ "${1:-}" = "dev" ]; then
    MODE="dev"
    shift # Убираем 'dev' из $@, чтобы оставшиеся аргументы (например, имя сервиса для logs) передались дальше
fi

COMPOSE_ARGS=(-f "$ROOT_DIR/configs/docker-compose.yml")
if [ "$MODE" = "dev" ]; then
    COMPOSE_ARGS+=(-f "$ROOT_DIR/configs/docker-compose.dev.yml")
fi
COMPOSE_ARGS+=(--env-file "$ENV_FILE")