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
MODO="${1:-check}"
MODO="${MODO#--}"
TS="$(date +%Y%m%d-%H%M%S)"

log() { echo "[$(date '+%F %T')] actualizar-github: $*" | tee -a "$LOG"; }

if [ ! -d "$SRC/.git" ]; then
  $GIT clone "$REPO_URL" "$SRC" >>"$LOG" 2>&1
fi
$GIT -C "$SRC" pull --ff-only >>"$LOG" 2>&1
VERSION="$($GIT -C "$SRC" rev-parse --short HEAD)"
if [ "$MODO" = "check" ]; then
  log "check version=$VERSION (sin aplicar; usa apply para desplegar)"
  exit 0
fi
if [ "$MODO" != "apply" ]; then
  echo "uso: $0 [check|apply]" >&2
  exit 2
fi

sudo mkdir -p "$DST/backups/actualiza-$TS"
sudo cp -a "$DST/scripts" "$DST/configs" "$DST/webui" "$DST/backups/actualiza-$TS/"
sudo rsync -a --delete --exclude '*.bak*' "$SRC/scripts/" "$DST/scripts/"
sudo bash -c "chmod 0755 $DST/scripts/*.sh"
sudo rsync -a --delete --exclude '*.bak*' "$SRC/web/frontend/" "$DST/webui/frontend/"
sudo rsync -a --exclude 'repeter' --exclude '*.bak*' "$SRC/web/backend/" "$DST/webui/backend/"
mkdir -p /root/.cache/go-build
(cd "$SRC/web/backend" && HOME=/root GOCACHE=/root/.cache/go-build go build -buildvcs=false -o /tmp/repeter-build .) >>"$LOG" 2>&1
sudo install -m 0755 /tmp/repeter-build "$DST/webui/backend/repeter"
sudo install -m 0644 /tmp/repeter-build "$DST/webui/frontend/repeter"
rm -f /tmp/repeter-build
sudo rsync -a --exclude '*.bak*' "$SRC/scripts/systemd-network/" /etc/systemd/network/
sudo systemctl daemon-reload
sudo systemctl reset-failed orangepi-repeter 2>/dev/null || true
sudo systemctl restart orangepi-repeter orangepi-webui
log "desplegado version=$VERSION backup=backups/actualiza-$TS"
