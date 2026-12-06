#!/bin/bash
set -euo pipefail
if [ "$(id -u)" -eq 0 ]; then
  exec sudo -u jose env HOME=/home/jose PATH=/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin bash "$0" "$@"
fi
REPO_URL="https://github.com/josecristianmo24-coder/Repetidor_de_internet.git"
SRC="/home/jose/Repetidor_de_internet"
DST="/opt/orangepi-repeter"
LOG="/var/log/repetidor.log"
TS="$(date +%Y%m%d-%H%M%S)"

log() { echo "[$(date '+%F %T')] actualizar-github: $*" | tee -a "$LOG"; }

if [ ! -d "$SRC/.git" ]; then
  git clone "$REPO_URL" "$SRC" >>"$LOG" 2>&1
fi
git -C "$SRC" pull --ff-only >>"$LOG" 2>&1
VERSION="$(git -C "$SRC" rev-parse --short HEAD)"

sudo mkdir -p "$DST/backups/actualiza-$TS"
sudo cp -a "$DST/scripts" "$DST/configs" "$DST/webui" "$DST/backups/actualiza-$TS/"
sudo rsync -a --delete --exclude '*.bak*' "$SRC/scripts/" "$DST/scripts/"
sudo rsync -a --delete --exclude '*.bak*' "$SRC/web/frontend/" "$DST/webui/frontend/"
sudo rsync -a --exclude 'repeter' --exclude '*.bak*' "$SRC/web/backend/" "$DST/webui/backend/"
(cd "$SRC/web/backend" && go build -o "$SRC/web/backend/repeter" .) >>"$LOG" 2>&1
sudo install -m 0755 "$SRC/web/backend/repeter" "$DST/webui/backend/repeter"
sudo install -m 0644 "$SRC/web/backend/repeter" "$DST/webui/frontend/repeter"
sudo rsync -a --exclude '*.bak*' "$SRC/scripts/systemd-network/" /etc/systemd/network/
sudo systemctl daemon-reload
sudo systemctl restart orangepi-repeter orangepi-webui
log "desplegado version=$VERSION backup=backups/actualiza-$TS"
