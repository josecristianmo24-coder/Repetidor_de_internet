#!/bin/bash
# Vigilancia de salud del uplink: detecta degradacion y repara antes de que el
# usuario tenga que pulsar Reiniciar en la web. Ver docs/05, hallazgo 26.
set -u
export PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
DIR="/opt/orangepi-repeter"
EST="$DIR/estado/salud-uplink.state"
LOG="/var/log/repetidor.log"
LOCK="/run/salud-uplink.lock"
CTRL="/usr/sbin/wpa_cli"
REINTENTOS=3
COOL_UPLINK=300
COOL_FULL=600
COOL_CRITICO=600

mkdir -p "$DIR/estado" 2>/dev/null || exit 0
exec 9>"$LOCK" 2>/dev/null || exit 0
flock -n 9 || { echo "[$(date '+%F %T')] salud-uplink: lock ocupado; omito" >> "$LOG"; exit 0; }

log() { echo "[$(date '+%F %T')] salud-uplink: $*" >> "$LOG"; }
kv() { sed -n "s/^[[:space:]]*$2=\"\{0,1\}\([^\"]*\)\"\{0,1\}[[:space:]]*$/\1/p" "$1" 2>/dev/null | head -n1; }
sget() { sed -n "s/^$1=//p" "$EST" 2>/dev/null | head -n1; }
sset() {
  if grep -q "^$1=" "$EST" 2>/dev/null; then sed -i "s/^$1=.*/$1=$2/" "$EST"
  else printf '%s=%s\n' "$1" "$2" >> "$EST"; fi
}
num() { case "$1" in ''|*[!0-9]*) echo 0 ;; *) echo "$1" ;; esac; }

now=$(date +%s)
uplink=$(kv "$DIR/configs/modo.conf" uplink_if)
case "$uplink" in
  end0|wlx????????????) ;;
  *)
    uplink=""
    for c in end0 wlxc83a35ae2b24 wlx000c43af05e7; do
      ip link show "$c" >/dev/null 2>&1 || continue
      [ "$c" = "end0" ] && ! ip link show end0 2>/dev/null | grep -q LOWER_UP && continue
      uplink="$c"; break
    done ;;
esac
[ -n "$uplink" ] || exit 0

gw=$(ip route show default 2>/dev/null | awk '/default via/{print $3; exit}')
[ -n "$gw" ] || exit 0
pingtxt=$(ping -c 5 -W 2 "$gw" 2>/dev/null)
perd=$(printf '%s\n' "$pingtxt" | grep -oP '[0-9]+(?=% packet loss)' | head -n1)
avg=$(printf '%s\n' "$pingtxt" | awk -F'/' '/^rtt /{print $5; exit}' | tr -d ',')
perd=$(num "$perd")
printf '%s\n' "$pingtxt" | grep -q '^rtt ' || perd=100
[ -n "$avg" ] || avg=9999
rx=""
if [ "$uplink" != "end0" ]; then
  peor=99
  rxmb=""
  for muestra in 1 2 3; do
    rxline=$(sudo /usr/sbin/iw dev "$uplink" link 2>/dev/null | awk -F': ' '/rx bitrate/{print $2; exit}')
    [ -n "$rxline" ] || { peor=0; break; }
    mcs=$(printf '%s' "$rxline" | awk -F'MCS ' '/MCS/{print $2; exit}' | awk '{print $1}')
    if [ -n "$mcs" ]; then
      [ "$mcs" -lt "$peor" ] && peor="$mcs"
    else
      mbps=$(printf '%s' "$rxline" | awk '{print $1}')
      awk -v r="$mbps" 'BEGIN{exit !(r!="" && r<10)}' && peor=0
    fi
    rxmb="$rxline"
    [ "$muestra" -lt 3 ] && sleep 2
  done
  rx="$peor"
fi
# Etiqueta del muestreo: en cable no hay MCS que mostrar.
rx_txt="cable"; [ -n "$rx" ] && rx_txt="MCS$rx"
getent hosts www.google.com >/dev/null 2>&1 && dns=1 || dns=0
ip route show default 2>/dev/null | grep -q '^default' && ruta=1 || ruta=0

motivos=""
[ "$perd" -ge 20 ] && motivos="$motivos perdida=$perd%"
awk -v a="$avg" 'BEGIN{exit !(a>=150)}' && motivos="$motivos rtt=${avg}ms"
# MCS solo informativo (rx_txt en el log): el AIC reporta MCS0 transitorio
# aun con trafico OK, y usarlo como disparador realimentaba el bucle de
# reparaciones (docs/05, hallazgo 42).
# Cable: en vez de MCS se mira carrier e IPv4 (iw no aplica a end0).
if [ "$uplink" = "end0" ]; then
  [ "$(cat /sys/class/net/end0/carrier 2>/dev/null)" = "1" ] || motivos="$motivos carrier"
  [ -n "$(ip -4 addr show end0 2>/dev/null | grep -oP 'inet \K[0-9.]+')" ] || motivos="$motivos ip"
fi
[ "$dns" -eq 0 ] && motivos="$motivos dns"
[ "$ruta" -eq 0 ] && motivos="$motivos ruta"

if [ -z "$motivos" ]; then
  [ "$(sget malos)" != "0" ] && log "enlace OK tras reparacion (uplink=$uplink)"
  sset malos 0; sset paso 0
  exit 0
fi

iniciots=0
arranque=$(systemctl show orangepi-repeter -p ActiveEnterTimestamp --value 2>/dev/null)
[ -n "$arranque" ] && iniciots=$(date -d "$arranque" +%s 2>/dev/null || echo 0)
desde_arranque=$((now-iniciots))
if [ "$desde_arranque" -lt 120 ]; then
  sset malos 0
  log "salta chequeo: servicio reiniciado hace ${desde_arranque}s motivo=[$motivos]"
  exit 0
fi

critico=0
ip link show "$uplink" 2>/dev/null | grep -q 'state UP' || critico=1
if [ "$uplink" != "end0" ] && ! pgrep -f "wpa_supplicant -B -i $uplink" >/dev/null; then critico=1; fi
if [ "$critico" -eq 1 ]; then
  critico_ult=$(num "$(sget ultimo_critico)")
  if [ $((now-critico_ult)) -ge "$COOL_CRITICO" ] && ! pgrep -f "scripts/conectar-wifi.sh" >/dev/null; then
    log "CRITICO motivo=[$motivos] accion=uplink-inmediato"
    "$DIR/scripts/conectar-wifi.sh" >>/var/log/conectar-wifi.log 2>&1 9>&-
    sset ultimo_critico "$now"; sset ultimo_uplink "$now"; sset malos 0; sset paso 2
  fi
  exit 0
fi

malos=$(( $(num "$(sget malos)") + 1 ))
sset malos "$malos"
if [ "$malos" -lt "$REINTENTOS" ]; then
  log "lectura mala $malos/$REINTENTOS motivo=[$motivos] rx=$rx_txt dns=$dns ruta=$ruta"
  exit 0
fi

paso=$(num "$(sget paso)")
ultimo_uplink=$(num "$(sget ultimo_uplink)")
ultimo_full=$(num "$(sget ultimo_full)")
hora_full=$(num "$(sget hora_full)")
num_full=$(num "$(sget num_full)")
hora_actual=$(date +%Y%m%d%H)
[ "$hora_full" != "$hora_actual" ] && { num_full=0; hora_full="$hora_actual"; }

accion="esperar"
if [ "$paso" -le 0 ] && { [ "$dns" -eq 0 ] || [ "$ruta" -eq 0 ]; }; then
  accion="dns"
elif [ "$paso" -le 1 ] && [ "$uplink" != "end0" ] && [ -S "/var/run/wpa_supplicant/$uplink" ]; then
  accion="reassociate"
elif [ "$paso" -le 2 ] && [ $((now-ultimo_uplink)) -ge "$COOL_UPLINK" ]; then
  accion="uplink"
elif [ "$paso" -le 3 ] && [ $((now-ultimo_full)) -ge "$COOL_FULL" ] && [ "$desde_arranque" -ge "$COOL_FULL" ] && [ "$num_full" -lt 1 ]; then
  accion="servicio"
elif [ "$paso" -ge 3 ] && [ $((now-ultimo_uplink)) -ge "$COOL_UPLINK" ]; then
  accion="uplink"
fi

log "motivo=[$motivos] perdida=$perd% rtt=${avg}ms rx=$rx_txt dns=$dns ruta=$ruta paso=$paso accion=$accion"

case "$accion" in
  dns)
    resolvectl dns "$uplink" 8.8.8.8 1.1.1.1 9>&- 2>/dev/null
    resolvectl domain "$uplink" '~.' 9>&- 2>/dev/null
    resolvectl default-route "$uplink" true 9>&- 2>/dev/null
    sset paso 1 ;;
  reassociate)
    "$CTRL" -i "$uplink" reassociate >>"$LOG" 2>&1 9>&-
    sset paso 2 ;;
  uplink)
    if ! pgrep -f "scripts/conectar-wifi.sh" >/dev/null; then
      "$DIR/scripts/conectar-wifi.sh" >>/var/log/conectar-wifi.log 2>&1 9>&-
      sset ultimo_uplink "$now"; sset paso 3
    fi ;;
  servicio)
    if ! pgrep -f "scripts/conectar-wifi.sh" >/dev/null; then
      sudo systemctl restart orangepi-repeter 9>&-
      sset ultimo_full "$now"; sset num_full $((num_full+1)); sset hora_full "$hora_actual"; sset paso 3
    fi ;;
esac
[ "$accion" != "esperar" ] && sset malos 0
exit 0
