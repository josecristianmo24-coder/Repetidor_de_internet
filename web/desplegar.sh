#!/bin/bash
# Despliega lo editado en web/ (frontend + backend) a la Orange Pi y reinicia
# el servicio web. Respald lo actual en la placa antes de pisarlo.
#
# Uso:
#   ./web/desplegar.sh        compila el backend (arm64) en la lap y sube todo
#   ./web/desplegar.sh solo   NO recompila: sube el repeter que ya exista
#   ./web/desplegar.sh placa  compila EN la placa (usa el go de la placa)
#
# Requiere: go (para compilar), rsync y sshpass. Clave SSH en SSHPASS.
# La IP de la placa la asigna el router por DHCP; si cambia, verifícala con
#   ip -4 addr show | grep wlx
# o mirando la web desde el AP (http://10.42.0.1:8080 → Sistema → Direcciones).
set -euo pipefail
DIR="$(cd "$(dirname "$0")" && pwd)"
# M8: sin HOST no se despliega. La IP vieja (.8) ya no es la placa y un
# default equivocado podria escribirse en otro equipo de la red.
if [ -z "${HOST:-}" ]; then
  echo "ERROR: define HOST con la IP actual de la placa, p. ej.:" >&2
  echo "  HOST=jose@<ip-del-uplink> ./web/desplegar.sh" >&2
  echo "(la IP la asigna el router por DHCP; verificala con: ip -4 addr show | grep wlx)" >&2
  exit 1
fi
REMOTE=/opt/orangepi-repeter
# La clave SSH no se hardcodea: exige SSHPASS en el entorno (secreto fuera
# del repo, patrón -e de sshpass: no queda en argv ni en el historial).
if [ -z "${SSHPASS:-}" ]; then
  echo "ERROR: define SSHPASS con la clave SSH de la placa:" >&2
  echo "  SSHPASS='...' HOST=jose@<ip> ./web/desplegar.sh" >&2
  exit 1
fi
export SSHPASS
TS=$(date +%Y%m%d-%H%M%S)
SSH_CMD=(sshpass -e ssh -o StrictHostKeyChecking=no "$HOST")
SCP_CMD=(sshpass -e scp -o StrictHostKeyChecking=no)
RSYNC_RSH="sshpass -e ssh -o StrictHostKeyChecking=no"

cd "$DIR"

MODO="${1:-lap}"

if [ "$MODO" != "placa" ] && [ "$MODO" != "solo" ]; then
  echo "== compilando backend para arm64 (en la lap) =="
  ( cd backend && GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o repeter . )
fi

echo "== respaldando lo actual en la placa =="
"${SSH_CMD[@]}" \
  "sudo mkdir -p $REMOTE/backup-deploy-$TS && \
   sudo cp -a $REMOTE/webui/frontend $REMOTE/backup-deploy-$TS/frontend && \
   sudo cp -a $REMOTE/webui/backend $REMOTE/backup-deploy-$TS/backend && \
   echo respaldo-en-$TS"

echo "== subiendo archivos =="
rsync -a --delete --exclude repeter \
  -e "$RSYNC_RSH" frontend/ "$HOST:/tmp/frontend-src/"
rsync -a --delete --exclude repeter --exclude '*.bak*' \
  -e "$RSYNC_RSH" backend/ "$HOST:/tmp/backend-src/"
if [ "$MODO" != "placa" ]; then
  "${SCP_CMD[@]}" backend/repeter "$HOST:/tmp/repeter"
fi

echo "== instalando =="
if [ "$MODO" = "placa" ]; then
  echo "-- compilando en la placa --"
  "${SSH_CMD[@]}" \
    "set -e
     rm -rf /tmp/backend-build
     cp -r /tmp/backend-src /tmp/backend-build
     cd /tmp/backend-build
     go vet ./... && go build -o repeter .
     cp repeter /tmp/repeter
     echo build-ok"
fi
"${SSH_CMD[@]}" \
  "set -e
   sudo rsync -a --delete --exclude repeter /tmp/frontend-src/ $REMOTE/webui/frontend/
   sudo install -m 0644 /tmp/backend-src/main.go /tmp/backend-src/go.mod \
        $REMOTE/webui/backend/
   sudo rsync -a --delete /tmp/backend-src/internal/ $REMOTE/webui/backend/internal/
   sudo install -m 0644 /tmp/backend-src/README-API.md $REMOTE/webui/backend/
   sudo install -m 0755 /tmp/repeter $REMOTE/webui/backend/repeter
   sudo install -m 0644 /tmp/repeter $REMOTE/webui/frontend/repeter
   sudo systemctl restart orangepi-webui
   sleep 2
   echo \"servicio: \$(systemctl is-active orangepi-webui)\""
echo "== listo. Web en http://${HOST#*@}:8080 (o en la red del AP: http://10.42.0.1:8080) =="
