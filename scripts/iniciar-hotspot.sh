#!/bin/bash
# Levanta el punto de acceso segun el modo definido en configs/modo.conf
#
# NIVEL DE ARRANQUE 3 (AP): hostapd + DHCP + DNS + NAT.
# hostapd y dnsmasq se levantan SIEMPRE, haya o no red raiz. Sin red raiz el
# NAT no se arma y el AP queda en "modo configuracion": los clientes pueden
# abrir la web (10.42.0.1:8080) aunque no tengan internet. Cuando la subida
# aparece, el siguiente reinicio arma el NAT normal.
#
# modo=mismo_ssid   AP con el SSID del router + NAT sobre subred propia
# modo=ssid_indep   AP con SSID propio       + NAT sobre subred propia
#
# NO existe un modo con puente L2 (misma IP del router). Se intento y los tres
# drivers wifi de la placa lo rechazan:
#   rt2800usb  (uplink RT3070)  -> Device does not allow enslaving to a bridge.
#   driver Unisoc (AP wlan0)    -> Device does not allow enslaving to a bridge.
#   rtl8192eu   (TP-Link)       -> Device does not allow enslaving to a bridge.
# Ademas es peligroso: un AP repitiendo el SSID del router sin puente real es
# un senuelo que corta la salida a internet de quien se conecte por roaming. Por
# eso el modo se rechazo de forma explicita y no hay forma de activarlo.
#
# Es idempotente: se puede correr varias veces. Limpiar el estado del modo
# anterior es parte del trabajo, asi que cambiar de modo nunca deja restos.

AP_IF="wlan0"
BR_IF="br0"
DIR="/opt/orangepi-repeter"
CONF="$DIR/configs"
LOG="/var/log/repetidor.log"
MODOCFG="$CONF/modo.conf"

log() { echo "[$(date '+%F %T')] $*" | tee -a "$LOG"; }
aviso() { log "AVISO: $*"; }
die() { log "ERROR: $*"; exit 1; }

# Lee una clave de un key=value sin sourcear el archivo: modo.conf puede
# contener valores con metacaracteres y sourcearlo los ejecutaria como root
# (A1). Solo se extraen las claves conocidas.
kv() { sed -n "s/^[[:space:]]*$2=\"\{0,1\}\([^\"]*\)\"\{0,1\}[[:space:]]*$/\1/p" "$1" 2>/dev/null | head -n1; }
es_wlx() { [[ "$1" =~ ^wlx[0-9a-fA-F]{12}$ ]]; }

if [ -f "$MODOCFG" ]; then
  modo="$(kv "$MODOCFG" modo)"
  banda="$(kv "$MODOCFG" banda)"
  canal="$(kv "$MODOCFG" canal)"
  ap_ssid_indep="$(kv "$MODOCFG" ap_ssid_indep)"
  ap_pass_indep="$(kv "$MODOCFG" ap_pass_indep)"
  ap_subnet="$(kv "$MODOCFG" ap_subnet)"
  ap_rango_ini="$(kv "$MODOCFG" ap_rango_ini)"
  ap_rango_fin="$(kv "$MODOCFG" ap_rango_fin)"
  ap_ip="$(kv "$MODOCFG" ap_ip)"
  ap_lease="$(kv "$MODOCFG" ap_lease)"
  uplink_if="$(kv "$MODOCFG" uplink_if)"
else
  aviso "falta $MODOCFG; sigo con defaults (modo configuracion)"
fi

# Interfaz de subida: uplink_if en modo.conf lo fija (solo si el nombre es
# valido, M1); si no, auto-detecta (dongle Steren primero, luego el RT3070).
# Sin ninguna, queda el default RT3070: el chequeo de subida de mas abajo
# falla y el AP sigue en modo configuracion sin NAT. Ver docs/05, hallazgo 18.
if ! es_wlx "${uplink_if:-}"; then
  [ -n "${uplink_if:-}" ] && aviso "uplink_if '$uplink_if' no es un dongle wlx valido; auto-detecto."
  uplink_if=""
fi
if [ -z "${uplink_if:-}" ]; then
  for cand in wlxc83a35ae2b24 wlx000c43af05e7; do
    ip link show "$cand" >/dev/null 2>&1 && { uplink_if="$cand"; break; }
  done
fi
: "${uplink_if:=wlx000c43af05e7}"
UPLINK_IF="$uplink_if"

: "${modo:=mismo_ssid}"
: "${banda:=5g}"
: "${ap_ssid_indep:=Repeater}"
: "${ap_pass_indep:=josecri.24}"
: "${ap_subnet:=10.42.0}"
: "${ap_rango_ini:=10}"
: "${ap_rango_fin:=254}"
: "${ap_ip:=10.42.0.1}"
: "${ap_lease:=12h}"

NETRUN="/run/systemd/network/30-ap-wlan0.network"
mkdir -p /run/systemd/network
TMPNET="$NETRUN.tmp"
{
  echo "[Match]"
  echo "Name=$AP_IF"
  echo
  echo "[Network]"
  echo "Address=$ap_ip/24"
  echo "DHCP=no"
  echo "ConfigureWithoutCarrier=yes"
} > "$TMPNET"
chmod 0644 "$TMPNET"
if ! cmp -s "$TMPNET" "$NETRUN"; then
  mv "$TMPNET" "$NETRUN"
  networkctl reload 2>/dev/null
  networkctl reconfigure "$AP_IF" 2>/dev/null
else
  rm -f "$TMPNET"
fi

case "$modo" in
  mismo_ssid|ssid_indep) ;;
  misma_ip) aviso "el modo puente (misma IP del router) no es posible en esta placa:
        los drivers rt2800usb, Unisoc y rtl8192eu responden 'Device does not allow
        enslaving to a bridge'. Uso mismo_ssid para que el AP quede arriba."
        modo="mismo_ssid" ;;
  *) aviso "modo desconocido '$modo'; uso mismo_ssid." ; modo="mismo_ssid" ;;
esac
case "$banda" in
  5g|24g) ;;
  *) aviso "banda desconocida '$banda'; uso 5g."; banda="5g" ;;
esac

# Canal del AP: misma lista blanca que valida el backend (config.go).
# 5 GHz solo sin DFS: medidos en wlan0 con iw list el 2026-12-09.
# Si modo.conf no lo trae (instalacion vieja), es de otra banda o es DFS,
# se usa el default seguro y queda constancia en el log.
case "$banda:${canal:-}" in
  24g:1|24g:6|24g:11|5g:36|5g:40|5g:44|5g:48|5g:149|5g:153|5g:157|5g:161|5g:165) ;;
  *)
    case "$banda" in 24g) canal_def=11 ;; *) canal_def=36 ;; esac
    if [ -n "${canal:-}" ]; then
      aviso "canal '$canal' no valido para '$banda' (DFS o fuera de lista); uso $canal_def"
    else
      aviso "sin canal configurado en modo.conf; uso $canal_def"
    fi
    canal="$canal_def"
    ;;
esac

# ---------------------------------------------------------------- red de subida
# El modo mismo_ssid repite el SSID del router, asi que el AP tiene que saber
# cual es. Sale de la primera red de redes.conf.
UPLINK_SSID=$(grep -vE '^\s*(#|$)' "$CONF/redes.conf" 2>/dev/null | head -1 | cut -d'|' -f1 | tr -d '"')
UPLINK_PASS=$(grep -vE '^\s*(#|$)' "$CONF/redes.conf" 2>/dev/null | head -1 | cut -d'|' -f2 | tr -d '"')

case "$modo" in
  mismo_ssid)
    if [ -n "$UPLINK_SSID" ]; then
      AP_SSID="$UPLINK_SSID"
      AP_PASS="$UPLINK_PASS"
    else
      AP_SSID="$ap_ssid_indep"
      AP_PASS="$ap_pass_indep"
      aviso "no hay ninguna red en redes.conf; AP '$AP_SSID' en modo configuracion"
    fi
    ;;
  ssid_indep)
    AP_SSID="$ap_ssid_indep"
    AP_PASS="$ap_pass_indep"
    ;;
esac

[ ${#AP_PASS} -ge 8 ] || die "la clave del AP tiene menos de 8 caracteres"

if [ "$banda" = "5g" ]; then
  # Solo ieee80211ac. NO agregar vht_oper_chwidth=1 ni country_code: con el
  # driver Unisoc (reporta canales fantasma 0/2/6... en la lista) hostapd cae
  # en "DFS chan_idx seems wrong" / COUNTRY_UPDATE y la inicializacion falla.
  # El AP igual negocia 80 MHz sin esas lineas (medido en clientes reales).
  # Ver docs/05, hallazgo 20.
  HW_MODE="a"; EXTRA="ieee80211ac=1"
else
  HW_MODE="g"; EXTRA=""
fi
CHANNEL="$canal"

log "modo=$modo banda=$banda ap_ssid='$AP_SSID' uplink_ssid='$UPLINK_SSID'"

# ------------------------------------------------------- limpiar estado anterior
# El NAT se tira siempre antes de armar el modo nuevo: es lo que evita que un
# cambio de modo deje reglas colgadas o MASQUERADE duplicados.
#
# El bloque de br0 ya no crea puentes, pero se deja: si una version vieja del
# script llego a crear uno, o si algo lo dejo a mano, este es el unico lugar
# donde se limpia. Sin esto un br0 fantasma seguiria bloqueando el AP.
if [ -d /sys/class/net/$BR_IF ]; then
  log "quitando puente huerfano $BR_IF"
  ip link set "$BR_IF" down 2>/dev/null
  # desenlazar antes de borrar, si no el br0 se va con los puertos
  for p in "$UPLINK_IF" "$AP_IF"; do
    ip link set "$p" nomaster 2>/dev/null
  done
  ip link del "$BR_IF" 2>/dev/null
fi
pkill -f "hostapd .*$CONF/hostapd.conf" 2>/dev/null
pkill -x dnsmasq 2>/dev/null
sleep 1

# Esta placa es un aparato dedicado: todo lo que hay en POSTROUTING es NAT del
# repetidor. Se borran todas las reglas de MASQUERADE en vez de filtrar por
# interfaz, porque las versiones anteriores las creaban sin especificar la
# interfaz y el filtro por nombre no las alcanzaba, dejando duplicadas.
while read -r num; do
  [ -n "$num" ] && iptables -t nat -D POSTROUTING "$num" 2>/dev/null
done < <(iptables -t nat -L POSTROUTING -n --line-numbers | awk '/MASQUERADE/ {print $1}' | sort -rn)
while read -r num; do
  [ -n "$num" ] && iptables -D FORWARD "$num" 2>/dev/null
done < <(iptables -L FORWARD -n --line-numbers | grep -E "$AP_IF|$UPLINK_IF" | awk '{print $1}' | sort -rn)

# --------------------------------------------------------------- hostapd.conf
# Se genera siempre desde el modo, para que hostapd.conf nunca quede
# desincronizado de modo.conf. A3: umask 077 + chmod 600: el archivo lleva la
# wpa_passphrase del AP.
( umask 077
{
  echo "interface=$AP_IF"
  echo "driver=nl80211"
  echo "ssid=$AP_SSID"
  echo "hw_mode=$HW_MODE"
  echo "channel=$CHANNEL"
  # Ojo: NO poner country_code=MX aqui. En el driver Unisoc de wlan0 hostapd
  # se queda en COUNTRY_UPDATE y la inicializacion falla (AP nunca sube).
  # El regdomain MX igual queda fijado por "iw reg set MX" del nivel 2.
  [ -n "$EXTRA" ] && echo "$EXTRA"
  echo "wmm_enabled=1"
  echo "ieee80211n=1"
  # Permite hostapd_cli para monitorear el AP en vivo.
  echo "ctrl_interface=/var/run/hostapd"
  echo "macaddr_acl=0"
  echo "auth_algs=1"
  echo "ignore_broadcast_ssid=0"
  echo "wpa=2"
  echo "wpa_passphrase=$AP_PASS"
  echo "wpa_key_mgmt=WPA-PSK"
  echo "rsn_pairwise=CCMP"
} > "$CONF/hostapd.conf" )
chmod 600 "$CONF/hostapd.conf" 2>/dev/null
log "hostapd.conf generado ($HW_MODE canal $CHANNEL)"

# El AP lleva IP propia en los dos modos con NAT.
ip addr flush dev "$AP_IF" 2>/dev/null
ip addr add "$ap_ip/24" dev "$AP_IF" 2>/dev/null

hostapd -B "$CONF/hostapd.conf" >>"$LOG" 2>&1
sleep 2
pgrep -f "hostapd .*$CONF/hostapd.conf" >/dev/null || die "hostapd no arranco (ver $LOG)"
log "hostapd OK en $AP_IF"

ip link set "$AP_IF" up
# M7: clientes del AP con power_save suman latencia al trafico repetido.
sudo iw dev "$AP_IF" set power_save off 2>/dev/null

# dnsmasq hace las dos cosas: DHCP y resolutor.
#
# Antes decia "port=0" y al mismo tiempo "dhcp-option=6,$ap_ip". Eso apagaba
# el puerto 53 pero le anunciaba al cliente que use $ap_ip como DNS: el equipo
# associa, recibe IP, rutea bien, y cada consulta de nombre se pierde. Por eso
# se veía "con barras y sin internet".
#
# Ahora si escucha DNS en $ap_ip:53 y reenvia a los resolvers publicos. Con
# no-resolv evita depender de /etc/resolv.conf, que apunta al stub local de
# systemd-resolved (127.0.0.53) y no sirve para los clientes.
cat > "$CONF/dnsmasq.conf" <<EOF
interface=$AP_IF
bind-dynamic
port=53
no-resolv
server=8.8.8.8
server=1.1.1.1
cache-size=1000
dhcp-range=$ap_subnet.$ap_rango_ini,$ap_subnet.$ap_rango_fin,$ap_lease
dhcp-option=3,$ap_ip
dhcp-option=6,$ap_ip
EOF
dnsmasq -C "$CONF/dnsmasq.conf" >>"$LOG" 2>&1
sleep 1
pgrep -x dnsmasq >/dev/null || die "dnsmasq no arranco (ver $LOG)"

# El chequeo de vida no basta: hay que confirmar el socket de DNS, que es
# justamente lo que faltaba. Sin esto el fallo se repite igual.
ss -lun 2>/dev/null | grep -q ":53 " || die "dnsmasq no escucha DNS en $ap_ip:53 (ver $LOG)"
log "dnsmasq OK: DHCP $ap_subnet.$ap_rango_ini-$ap_subnet.$ap_rango_fin y DNS en $ap_ip:53"

# ================================================================= MODO NAT
# El NAT solo se arma si hay subida (wpa_supplicant vivo con IP). Sin red raiz,
# el AP queda arriba en modo configuracion sin salida a internet: es justo lo
# que permite entrar a la web y configurar la subida desde cualquier lugar.
# En el proximo reinicio con subida, el NAT se arma solo.
UPLINK_IP=""
if pgrep -f "wpa_supplicant.*-i $UPLINK_IF" >/dev/null \
   && sudo iw dev "$UPLINK_IF" link 2>/dev/null | grep -q '^Connected to'; then
  UPLINK_IP=$(ip -4 addr show "$UPLINK_IF" 2>/dev/null | grep -oP 'inet \K[0-9.]+')
fi

if [ -z "$UPLINK_IP" ]; then
  aviso "sin subida (wpa_supplicant ausente, sin asociacion o sin IP en $UPLINK_IF); NAT no armado, AP en modo configuracion"
else
  sysctl -w net.ipv4.ip_forward=1 >/dev/null 2>&1
  # -C antes de -A para que correr el script dos veces no duplique reglas.
  iptables -t nat -C POSTROUTING -o "$UPLINK_IF" -j MASQUERADE 2>/dev/null \
    || iptables -t nat -A POSTROUTING -o "$UPLINK_IF" -j MASQUERADE
  iptables -C FORWARD -i "$AP_IF" -o "$UPLINK_IF" -j ACCEPT 2>/dev/null \
    || iptables -A FORWARD -i "$AP_IF" -o "$UPLINK_IF" -j ACCEPT
  iptables -C FORWARD -i "$UPLINK_IF" -o "$AP_IF" -m state --state RELATED,ESTABLISHED -j ACCEPT 2>/dev/null \
    || iptables -A FORWARD -i "$UPLINK_IF" -o "$AP_IF" -m state --state RELATED,ESTABLISHED -j ACCEPT
  NATS=$(iptables -t nat -L POSTROUTING -n | grep -c MASQUERADE)
  log "NAT: $NATS regla(s) MASQUERADE por $UPLINK_IF ($UPLINK_IP)"
fi

log "listo: AP '$AP_SSID' en $HW_MODE canal $CHANNEL, clientes en $ap_subnet.0.x"
exit 0