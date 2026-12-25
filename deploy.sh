#!/usr/bin/env bash
# VPS deploy: ./deploy.sh [start|stop|logs]
set -euo pipefail
cd "$(dirname "$0")"
NAME=filestore-bot
SUDO=""
[ "$(id -u)" -ne 0 ] && SUDO="sudo"

case "${1:-start}" in
  start)
    if [ ! -f .env ]; then
      cp .env.example .env
      echo "Created .env. Fill it in, then run ./deploy.sh again."
      exit 1
    fi
    if ! command -v docker >/dev/null; then
      $SUDO apt-get update
      $SUDO apt-get install -y docker.io
      $SUDO systemctl enable --now docker
    fi
    $SUDO docker build -t "$NAME" .
    $SUDO docker rm -f "$NAME" >/dev/null 2>&1 || true
    $SUDO docker run -d --name "$NAME" --restart unless-stopped \
      --network host --env-file .env "$NAME"
    echo "Started. Logs: ./deploy.sh logs"
    ;;
  stop) $SUDO docker rm -f "$NAME" ;;
  logs) $SUDO docker logs -f --tail 100 "$NAME" ;;
  *) echo "Usage: $0 [start|stop|logs]"; exit 1 ;;
esac
