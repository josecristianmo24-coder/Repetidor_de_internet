#!/bin/bash
# Asocia la interfaz de subida a la red del router.
#
# NIVELES DE ARRANQUE - nivel 2 (subida):
#   Este script NO debe cortar el arranque si no hay red raiz a la vista.
#   Si no se encuentra la red raiz, se loguea un aviso y se sale con 0 para
#   que systemd siga con el nivel 3 (AP en modo configuracion + web arriba).
#   Mientras tanto wpa_supplicant queda corriendo en segundo plano, asi que
#   en cuanto la red raiz aparezca la placa se asocia sola.
#
# Formato de redes.conf, una red por linea:
#     SSID|CLAVE|BSSID
# El BSSID es opcional pero conviene ponerlo: el AP repite el mismo SSID que el
# router y, sin anclar, la placa terminaria conectandose a su propio AP.
# Ojo: el bssid va SIN comillas, a diferencia de ssid y psk.
IFACE="wlx000c43af05e7"
CONFIG="/opt/orangepi-repeter/configs/redes.conf"
MODOCFG="/opt/orangepi-repeter/configs/modo.conf"
LOG="/var/log/conectar-wifi.log"

log() { echo "[$(date '+%F %T')] $*"; }
aviso() { log "AVISO: $*"; }

modo="mismo_ssid"
[ -f "$MODOCFG" ] && . "$MODOCFG" 2>/dev/null
[ -n "${modo:-}" ] || modo="mismo_ssid"

case "$modo" in
  mismo_ssid|ssid_indep) ;;
  *) aviso "modo invalido '$modo'; uso mismo_ssid. (El AP igual va a quedar arriba.)"; modo="mismo_ssid" ;;
esac

pkill -f "wpa_supplicant -B -i $IFACE" 2>/dev/null
sleep 1
ip link set $IFACE down 2>/dev/null; ip link set $IFACE up 2>/dev/null
# Al bajar y subir la interfaz, una IP vieja de una asociacion anterior queda
# asignada y hace creer que hay subida cuando no la hay. Se limpia siempre.
ip addr flush dev $IFACE 2>/dev/null

# Config mal escrita o faltante no bloquea el boot: el AP de configuracion
# tiene que estar disponible aunque la subida no este definida.
[ -r "$CONFIG" ] || { aviso "no se puede leer redes.conf ($CONFIG); subida desactivada"; exit 0; }
[ -s "$CONFIG" ] || { aviso "redes.conf esta vacio ($CONFIG); subida desactivada"; exit 0; }

echo "" > /tmp/wpa_supplicant.conf
while IFS="|" read -r s p b; do
  s="${s#\"}"; s="${s%\"}"; p="${p#\"}"; p="${p%\"}"; b="${b#\"}"; b="${b%\"}"
  [[ "$s" =~ ^# || -z "$s" ]] && continue
  if [ -n "$b" ]; then
    printf "network={\n\tssid=\"%s\"\n\tpsk=\"%s\"\n\tbssid=%s\n\tkey_mgmt=WPA-PSK\n}\n" "$s" "$p" "$b" >> /tmp/wpa_supplicant.conf
  else
    printf "network={\n\tssid=\"%s\"\n\tpsk=\"%s\"\n\tkey_mgmt=WPA-PSK\n}\n" "$s" "$p" >> /tmp/wpa_supplicant.conf
  fi
done < "$CONFIG"

[ -s /tmp/wpa_supplicant.conf ] || { aviso "redes.conf no genero ningun bloque de red; subida desactivada"; exit 0; }
grep -q "^network={" /tmp/wpa_supplicant.conf \
  || { aviso "el config de wpa_supplicant quedo sin bloques network=; subida desactivada"; exit 0; }

wpa_supplicant -B -i $IFACE -c /tmp/wpa_supplicant.conf >>"$LOG" 2>&1
sleep 4
if ! pgrep -f "wpa_supplicant -B -i $IFACE" >/dev/null; then
  aviso "wpa_supplicant no arranco; ultimas lineas del log:"
  tail -5 "$LOG"
  exit 0
fi

# La asociacion se verifica leyendo el kernel, no la IP: una IP vieja de una
# asociacion anterior hace creer que todo sigue bien cuando en realidad la placa
# esta desconectada. Ver docs/05, hallazgo 3.
wait_assoc() {
  for i in $(seq 1 25); do
    if sudo iw dev $IFACE link 2>/dev/null | grep -q '^Connected to'; then
      return 0
    fi
    sleep 2
  done
  return 1
}

# Si no hay red raiz a la vista, dejamos wpa_supplicant corriendo (para que
# reconecte solo cuando aparezca) y pasamos al nivel 3 sin bloquear.
if ! wait_assoc; then
  aviso "no hay red raiz a la vista; subida desactivada. El AP queda en modo configuracion y la web sigue disponible."
  exit 0
fi

dhclient -v $IFACE 2>&1 | tail -1
IP=""
for i in $(seq 1 30); do
  IP=$(ip -4 addr show $IFACE 2>/dev/null | grep -oP "inet \K[0-9.]+")
  [ -n "$IP" ] && break
  sleep 2
done
SSID=$(sudo iw dev $IFACE link 2>/dev/null | awk -F': ' '/SSID:/{print $2}')

if [ -z "$IP" ]; then
  aviso "asociado a '$SSID' pero sin IP aun; sigo con el AP igual."
  exit 0
fi
log "OK: $IP en $IFACE, asociado a '$SSID'"
resolvectl dns $IFACE 8.8.8.8 1.1.1.1 2>/dev/null
resolvectl domain $IFACE "~." 2>/dev/null
resolvectl default-route $IFACE true 2>/dev/null
exit 0