#!/bin/bash
set -euo pipefail
REPO_URL="https://github.com/josecristianmo24-coder/Repetidor_de_internet.git"
GIT="git"
if [ "$(id -u)" -eq 0 ]; then
  GIT="sudo -u jose env HOME=/home/jose git"
fi
SRC="/home/jose/Repetidor_de_internet"
DST="/opt/orangepi-repeter"
LOG="/var/log/repetidor.log"
TS="$(date +%Y%m%d-%H%M%S)"

log() { echo "[$(date '+%F %T')] actualizar-github: $*" | tee -a "$LOG"; }

if [ ! -d "$SRC/.git" ]; then
  $GIT clone "$REPO_URL" "$SRC" >>"$LOG" 2>&1
fi
$GIT -C "$SRC" pull --ff-only >>"$LOG" 2>&1
VERSION="$($GIT -C "$SRC" rev-parse --short HEAD)"

sudo mkdir -p "$DST/backups/actualiza-$TS"
sudo cp -a "$DST/scripts" "$DST/configs" "$DST/webui" "$DST/backups/actualiza-$TS/"
sudo rsync -a --delete --exclude '*.bak*' "$SRC/scripts/" "$DST/scripts/"
sudo rsync -a --delete --exclude '*.bak*' "$SRC/web/frontend/" "$DST/webui/frontend/"
sudo rsync -a --exclude 'repeter' --exclude '*.bak*' "$SRC/web/backend/" "$DST/webui/backend/"
(cd "$SRC/web/backend" && go build -o /tmp/repeter-build .) >>"$LOG" 2>&1
sudo install -m 0755 /tmp/repeter-build "$DST/webui/backend/repeter"
sudo install -m 0644 /tmp/repeter-build "$DST/webui/frontend/repeter"
rm -f /tmp/repeter-build
sudo rsync -a --exclude '*.bak*' "$SRC/scripts/systemd-network/" /etc/systemd/network/
sudo systemctl daemon-reload
sudo systemctl restart orangepi-repeter orangepi-webui
log "desplegado version=$VERSION backup=backups/actualiza-$TS"
