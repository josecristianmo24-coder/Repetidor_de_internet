#!/bin/bash
# Despliega lo editado en web/ (frontend + backend) a la Orange Pi y reinicia
# el servicio web. Respald lo actual en la placa antes de pisarlo.
#
# Uso:
#   ./web/desplegar.sh        compila el backend (arm64) y sube todo
#   ./web/desplegar.sh solo   NO recompila: sube el repeter que ya exista
#
# Requiere: go (para compilar) y sshpass. Password de SSH de la placa en SSHPASS.
# La IP de la placa es la que le asigna el router por DHCP; si cambia,
# verifícala con:  ip -4 addr show wlx000c43af05e7   (sobre la placa, por serial)
set -euo pipefail
DIR="$(cd "$(dirname "$0")" && pwd)"
HOST="${HOST:-jose@192.168.0.8}"
REMOTE=/opt/orangepi-repeter
export SSHPASS="${SSHPASS:-josecri.24}"
TS=$(date +%Y%m%d-%H%M%S)

cd "$DIR"

if [ "${1:-}" != "solo" ]; then
  echo "== compilando backend para arm64 =="
  ( cd backend && GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o repeter . )
fi

echo "== respaldando lo actual en la placa =="
sshpass -e ssh -o StrictHostKeyChecking=no "$HOST" \
  "sudo mkdir -p $REMOTE/backup-deploy-$TS && \
   sudo cp -a $REMOTE/webui/frontend/index.html $REMOTE/webui/backend/main.go \
              $REMOTE/webui/backend/repeter $REMOTE/webui/backend/README-API.md \
              $REMOTE/backup-deploy-$TS/ 2>/dev/null; echo respaldo-en-$TS"

echo "== subiendo archivos =="
sshpass -e scp -o StrictHostKeyChecking=no frontend/index.html "$HOST:/tmp/w-index.html"
sshpass -e scp -o StrictHostKeyChecking=no frontend/styles.css "$HOST:/tmp/"
sshpass -e scp -o StrictHostKeyChecking=no frontend/app.js "$HOST:/tmp/"
sshpass -e scp -o StrictHostKeyChecking=no frontend/dial.js "$HOST:/tmp/"
sshpass -e scp -o StrictHostKeyChecking=no frontend/api.js "$HOST:/tmp/"
sshpass -e scp -o StrictHostKeyChecking=no frontend/ui.js "$HOST:/tmp/"
sshpass -e scp -o StrictHostKeyChecking=no frontend/network.js "$HOST:/tmp/"
sshpass -e scp -o StrictHostKeyChecking=no frontend/redes.js "$HOST:/tmp/"
sshpass -e scp -o StrictHostKeyChecking=no backend/main.go backend/README-API.md backend/repeter \
  "$HOST:/tmp/"

echo "== instalando =="
sshpass -e ssh -o StrictHostKeyChecking=no "$HOST" \
  "sudo install -m 0644 /tmp/w-index.html $REMOTE/webui/frontend/index.html && \
   sudo install -m 0644 /tmp/styles.css $REMOTE/webui/frontend/styles.css && \
   sudo install -m 0644 /tmp/app.js $REMOTE/webui/frontend/app.js && \
   sudo install -m 0644 /tmp/dial.js $REMOTE/webui/frontend/dial.js && \
   sudo install -m 0644 /tmp/api.js $REMOTE/webui/frontend/api.js && \
   sudo install -m 0644 /tmp/ui.js $REMOTE/webui/frontend/ui.js && \
   sudo install -m 0644 /tmp/network.js $REMOTE/webui/frontend/network.js && \
   sudo install -m 0644 /tmp/redes.js $REMOTE/webui/frontend/redes.js && \
   sudo install -m 0644 /tmp/main.go /tmp/README-API.md $REMOTE/webui/backend/ && \
   sudo install -m 0755 /tmp/repeter $REMOTE/webui/backend/repeter && \
   sudo install -m 0644 /tmp/repeter $REMOTE/webui/frontend/repeter && \
   sudo systemctl restart orangepi-webui && sleep 2 && \
   echo \"servicio: \$(systemctl is-active orangepi-webui)\""
echo "== listo. Web en http://${HOST#*@}:8080 (o en la red del AP: http://10.42.0.1:8080) =="
