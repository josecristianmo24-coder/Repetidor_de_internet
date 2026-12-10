#!/bin/bash
# A6: red de seguridad de procesos de red. Verifica cada 2 minutos y relanza
# solo lo que falte de forma persistente: dos lecturas seguidas y cooldown de
# 10 min por proceso. Evita las tormentas de relanzados de nov-1 y nov-17.
export PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
DIR="/opt/orangepi-repeter"
LOG="/var/log/repetidor.log"
EST="$DIR/estado/netwatch.state"
LOCK="/run/netwatch.lock"
mkdir -p "$DIR/estado" 2>/dev/null || exit 0
exec 9>"$LOCK" 2>/dev/null || exit 0
flock -n 9 || { echo "[$(date '+%F %T')] netwatch: lock ocupado; omito" >> "$LOG"; exit 0; }

now=$(date +%s)
log() { echo "[$(date '+%F %T')] netwatch: $*" >> "$LOG"; }
kv() { sed -n "s/^[[:space:]]*$2=\"\{0,1\}\([^\"]*\)\"\{0,1\}[[:space:]]*$/\1/p" "$1" 2>/dev/null | head -n1; }
sget() { sed -n "s/^$1=//p" "$EST" 2>/dev/null | head -n1; }
sset() {
  if grep -q "^$1=" "$EST" 2>/dev/null; then sed -i "s/^$1=.*/$1=$2/" "$EST"
  else printf '%s=%s\n' "$1" "$2" >> "$EST"; fi
}
num() { case "$1" in ''|*[!0-9]*) echo 0 ;; *) echo "$1" ;; esac; }

vigilar() {
  nombre="$1"; patron="$2"; logfile="$3"; shift 3
  if pgrep -f "$patron" >/dev/null; then sset "fallos_$nombre" 0; return; fi
  fallos=$(( $(num "$(sget "fallos_$nombre")") + 1 ))
  sset "fallos_$nombre" "$fallos"
  if [ "$fallos" -lt 2 ]; then log "$nombre ausente ($fallos/2)"; return; fi
  ultimo=$(num "$(sget "ultimo_$nombre")")
  if [ $((now-ultimo)) -lt 600 ]; then return; fi
  log "$nombre ausente; relanzando"
  "$@" >>"$logfile" 2>&1 9>&-
  sset "ultimo_$nombre" "$now"; sset "fallos_$nombre" 0
}

# En salida_ap=eth no hay hostapd a proposito: el AP es dnsmasq en end0.
# Relanzarlo aqui encenderia la Wi-Fi que el modo pide apagar.
salida_ap=$(kv "$DIR/configs/modo.conf" salida_ap)
if [ "$salida_ap" != "eth" ]; then
  vigilar hostapd "hostapd .*$DIR/configs/hostapd.conf" "$LOG" \
    hostapd -B "$DIR/configs/hostapd.conf"
fi
vigilar dnsmasq "dnsmasq -C $DIR/configs/dnsmasq.conf" "$LOG" \
  dnsmasq -C "$DIR/configs/dnsmasq.conf"

# El uplink (wpa_supplicant + DHCP) lo gestiona EN EXCLUSIVA salud-uplink.sh.
# Si netwatch tambien lo relanzara, los dos scripts se matarian el
# wpa_supplicant entre si y causarian cortes en cascada (hallazgo 29).
exit 0
