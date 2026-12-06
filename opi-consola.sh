#!/bin/bash
# Atajo para la consola serie TTL de la Orange Pi: sesion screen nombrada,
# envio de comandos y captura de salida sin buscar PIDs ni pelear con sudo.
# Uso: ./opi-consola.sh start|login|send|shot|diag|status|stop
set -u
export PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
REPO="$(cd "$(dirname "$0")" && pwd)"
PASS="${OPI_SUDO_PASS:-}"
SES="${OPI_SESSION:-opi}"
PORT="${OPI_PORT:-/dev/ttyUSB0}"
SHOT="/tmp/opencode/opi-consola.txt"
USHOT="/tmp/opencode/opi-consola-user.txt"

sud() {
  if sudo -n true 2>/dev/null; then sudo -n "$@"; return; fi
  if [ -z "$PASS" ]; then echo "ERROR: define OPI_SUDO_PASS (o corre sudo -v)"; exit 1; fi
  printf '%s\n' "$PASS" | sudo -S "$@"
}

need_session() {
  if sud screen -ls 2>/dev/null | grep -qE "[[:space:]][0-9]+\.${SES}([[:space:]]|$)"; then return 0; fi
  if [ "$SES" != "opi" ]; then echo "ERROR: sesion screen '$SES' no existe"; exit 1; fi
  sud screen -S "$SES" -dm "$PORT" 115200
  sleep 2
  if ! sud screen -ls 2>/dev/null | grep -qE "[[:space:]][0-9]+\.opi([[:space:]]|$)"; then
    echo "ERROR: no se pudo crear la sesion 'opi' en $PORT"
    exit 1
  fi
  echo "sesion 'opi' creada en $PORT @ 115200"
}

key() { need_session; sud screen -S "$SES" -X stuff "$1"; }

shot() {
  need_session
  sud screen -S "$SES" -X hardcopy "$SHOT"
  sud cp "$SHOT" "$USHOT"
  sud chown "$(id -u):$(id -g)" "$USHOT" 2>/dev/null || true
  tail -n "${2:-40}" "$USHOT"
}

case "${1:-status}" in
  start)
    need_session
    key $'\r'
    sleep 1
    shot 15
    ;;
  login)
    need_session
    key $'jose\r'
    sleep 1
    key "${OPI_BOARD_PASS:-josecri.24}"$'\r'
    sleep 2
    shot 15
    ;;
  send)
    shift
    [ $# -gt 0 ] || { echo "Uso: $0 send '<comando>'"; exit 1; }
    CMD="$*"
    key "$CMD"$'\r'
    sleep "${OPI_WAIT:-2}"
    shot "${2:-12}"
    ;;
  shot)
    shot "${2:-40}"
    ;;
  diag)
    need_session
    key $'\r'
    sleep 1
    key $'uptime; date\r'
    sleep 1
    key $'ip -br addr; ip route\r'
    sleep 1
    key $'ping -c 5 -q 8.8.8.8\r'
    sleep 7
    key $'sudo -n systemctl is-active orangepi-repeter orangepi-webui salud-uplink.timer netwatch.timer\r'
    sleep 2
    key $'pgrep -af "hostapd -B|dnsmasq -C|wpa_supplicant -B -i"\r'
    sleep 2
    key $'sudo -n tail -12 /var/log/repetidor.log\r'
    sleep 2
    key $'sudo -n cat /opt/orangepi-repeter/estado/salud-uplink.state\r'
    sleep 2
    shot 90
    ;;
  status)
    echo "sesion: $SES | puerto: $PORT"
    ls -l "$PORT" 2>/dev/null || echo "puerto NO presente"
    sud screen -ls 2>/dev/null | grep -E "[[:space:]][0-9]+\.${SES}([[:space:]]|$)" || echo "sesion NO creada"
    pgrep -af '^python3 opi-serial.py$' || echo "daemon opi-serial.py NO corriendo"
    ;;
  stop)
    for p in $(pgrep -f '^python3 opi-serial.py$'); do kill "$p" && echo "kill $p"; done
    sud screen -S "$SES" -X quit 2>/dev/null && echo "sesion $SES cerrada" || true
    ;;
  *)
    echo "Uso: $0 start|login|send '<cmd>'|shot [N]|diag|status|stop"
    echo "Env: OPI_SUDO_PASS, OPI_BOARD_PASS, OPI_SESSION, OPI_PORT, OPI_WAIT"
    exit 1
    ;;
esac
