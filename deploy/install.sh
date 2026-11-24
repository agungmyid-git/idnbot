#!/bin/sh
# install.sh — memasang IDNBot di VPS (Ubuntu 24.04).
# Penggunaan: sudo ./install.sh [path-biner]
#   path-biner default: ./idnbot (biner yang sudah di-build)
# Langkah: buat user idnbot, salin biner + deploy, pasang systemd unit.
# Setelah itu: isi /etc/idnbot/idnbot.env, lalu:
#   sudo systemctl enable --now idnbot
set -eu

BIN="${1:-./idnbot}"
if [ ! -f "$BIN" ]; then
  echo "biner tidak ditemukan: $BIN — build dulu: go build -o idnbot ./cmd/idnbot" >&2
  exit 1
fi
if [ "$(id -u)" -ne 0 ]; then
  echo "jalankan sebagai root: sudo $0" >&2
  exit 1
fi

id -u idnbot >/dev/null 2>&1 || useradd --system --home-dir /opt/idnbot --shell /usr/sbin/nologin idnbot
mkdir -p /opt/idnbot/backups /etc/idnbot
cp "$BIN" /opt/idnbot/idnbot
chmod 755 /opt/idnbot/idnbot
cp deploy/idnbot.service /etc/systemd/system/idnbot.service
if [ ! -f /etc/idnbot/idnbot.env ]; then
  cp deploy/idnbot.env.example /etc/idnbot/idnbot.env
  chmod 600 /etc/idnbot/idnbot.env
  echo "dibuat /etc/idnbot/idnbot.env — ISI NILAINYA sebelum start."
fi
chown -R idnbot:idnbot /opt/idnbot
chmod 750 /opt/idnbot
systemctl daemon-reload
echo "terpasang. Langkah berikut:"
echo "  1. sudo nano /etc/idnbot/idnbot.env   # isi token + kunci API"
echo "  2. sudo systemctl enable --now idnbot"
echo "  3. curl localhost:47200/healthz"
