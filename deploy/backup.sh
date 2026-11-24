#!/bin/sh
# backup.sh — membuat backup database lewat API IDNBot.
# Penggunaan: ./backup.sh
# Membaca token dari /etc/idnbot/idnbot.env (IDNBOT_AUTH_TOKEN).
# Cocok dipanggil dari cron/systemd timer harian.
set -eu

ENV_FILE="${IDNBOT_ENV_FILE:-/etc/idnbot/idnbot.env}"
TOKEN=""
if [ -f "$ENV_FILE" ]; then
  TOKEN=$(grep '^IDNBOT_AUTH_TOKEN=' "$ENV_FILE" | cut -d= -f2- | tr -d '"'"'"'')
fi
PORT=$(grep '^IDNBOT_PORT=' "$ENV_FILE" 2>/dev/null | cut -d= -f2- || true)
PORT="${PORT:-47200}"

if [ -z "$TOKEN" ]; then
  echo "IDNBOT_AUTH_TOKEN kosong di $ENV_FILE" >&2
  exit 1
fi

curl -sf -X POST "http://127.0.0.1:${PORT}/api/v1/backup" \
  -H "Authorization: Bearer ${TOKEN}"
echo
