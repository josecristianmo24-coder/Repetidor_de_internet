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
CONFIG="/opt/orangepi-repeter/configs/redes.conf"
MODOCFG="/opt/orangepi-repeter/configs/modo.conf"
LOG="/var/log/conectar-wifi.log"

log() { echo "[$(date '+%F %T')] $*"; }
aviso() { log "AVISO: $*"; }

# Lee una clave de un key=value sin sourcear el archivo: modo.conf puede
# contener valores con metacaracteres y sourcearlo los ejecutaria como root
# (A1). Solo se extraen las claves conocidas.
kv() { sed -n "s/^[[:space:]]*$2=\"\{0,1\}\([^\"]*\)\"\{0,1\}[[:space:]]*$/\1/p" "$1" 2>/dev/null | head -n1; }
# uplink_if acepta un dongle wlx+12 hex o el puerto cableado end0 (M1).
es_wlx() { [[ "$1" =~ ^wlx[0-9a-fA-F]{12}$ ]]; }
es_end0() { [ "$1" = "end0" ]; }

modo="mismo_ssid"
uplink_tipo="usb"
uplink_usb_if="auto"
salida_ap="wifi"
if [ -f "$MODOCFG" ]; then
  modo="$(kv "$MODOCFG" modo)"
  uplink_tipo="$(kv "$MODOCFG" uplink_tipo)"
  uplink_usb_if="$(kv "$MODOCFG" uplink_usb_if)"
  salida_ap="$(kv "$MODOCFG" salida_ap)"
fi
[ -n "${modo:-}" ] || modo="mismo_ssid"
case "$uplink_tipo" in ethernet) ;; *) uplink_tipo="usb" ;; esac
es_wlx "${uplink_usb_if:-}" || uplink_usb_if="auto"
case "$salida_ap" in wifi|wifi_eth|eth) ;; *) salida_ap="wifi" ;; esac
# Un solo puerto Ethernet: si el cable es la entrada, no puede ser el AP.
[ "$uplink_tipo" = "ethernet" ] && salida_ap="wifi"

case "$modo" in
  mismo_ssid|ssid_indep) ;;
  *) aviso "modo invalido '$modo'; uso mismo_ssid. (El AP igual va a quedar arriba.)"; modo="mismo_ssid" ;;
esac

# Interfaz de subida segun uplink_tipo:
#   ethernet -> end0 (unico puerto cableado)
#   usb      -> uplink_usb_if fijo si existe; si no, uplink_if legacy wlx;
#               si no, autodeteccion de dongles. El dongle USB tarda en
#               enumerar al arrancar (MSC -> eject de udev -> modo WiFi),
#               asi que se espera hasta 15 s.
# Ver docs/05, hallazgos 18 y 21.
if [ "$uplink_tipo" = "ethernet" ]; then
  IFACE="end0"
else
  IFACE=""
  if es_wlx "${uplink_usb_if:-}"; then
    if ip link show "$uplink_usb_if" >/dev/null 2>&1; then
      IFACE="$uplink_usb_if"
    else
      aviso "uplink_usb_if '$uplink_usb_if' no existe; auto-detecto."
    fi
  fi
  legacy_up="$(kv "$MODOCFG" uplink_if)"
  if [ -z "$IFACE" ] && es_wlx "${legacy_up:-}" && ip link show "$legacy_up" >/dev/null 2>&1; then
    IFACE="$legacy_up"
  fi
  if [ -z "$IFACE" ]; then
    for _i in $(seq 1 15); do
      for cand in wlxc83a35ae2b24 wlx000c43af05e7; do
        ip link show "$cand" >/dev/null 2>&1 && { IFACE="$cand"; break 2; }
      done
      sleep 1
    done
  fi
  : "${IFACE:=wlx000c43af05e7}"
fi
log "interfaz de subida: $IFACE (uplink_tipo=$uplink_tipo salida_ap=$salida_ap)"

# NO fijar regdomain con "iw reg set" aqui. MX en la regdb de este kernel
# dejo el AP Unisoc a 17 dBm (US/default eran 23) y cualquier cambio de reg
# pone en riesgo los canales del AP. El default del arranque ya funcionaba.
# Ver docs/05, hallazgo 20.

if es_end0 "$IFACE"; then
  # Cable: no hay wpa_supplicant ni asociacion (20-wired.network tiene
  # DHCP=no). Se cortan las instancias WiFi y sus DHCP, y cualquier dhclient
  # duplicado en end0 antes de pedir IP al router que este conectado.
  pkill -f "wpa_supplicant -B -i wl" 2>/dev/null
  pkill -f "dhclient.*wlx" 2>/dev/null
  ip link set end0 up 2>/dev/null
  # Si end0 habia quedado como AP cableado, su IP estatica se va.
  ip addr del 10.42.1.1/24 dev end0 2>/dev/null
  pkill -f "dhclient.*end0" 2>/dev/null
  sleep 1
  ip addr flush dev end0 2>/dev/null
  # Sin cable no tiene sentido esperar 60 s a un DHCP que no va a responder:
  # el AP de configuracion debe subir de inmediato.
  if [ "$(cat /sys/class/net/end0/carrier 2>/dev/null)" != "1" ]; then
    aviso "end0 sin carrier (cable desconectado); no pido DHCP. El AP queda arriba."
    exit 0
  fi
  log "uplink por cable: solicitando DHCP en end0"
  dhclient -v end0 2>&1 | tail -1
  IP=""
  for i in $(seq 1 30); do
    IP=$(ip -4 addr show $IFACE 2>/dev/null | grep -oP "inet \K[0-9.]+")
    [ -n "$IP" ] && break
    sleep 2
  done
  if [ -z "$IP" ]; then
    aviso "cable con link pero sin IP DHCP; subida desactivada. El AP queda arriba."
    exit 0
  fi
  log "OK: $IP en $IFACE (cable, sin SSID)"
  resolvectl dns $IFACE 8.8.8.8 1.1.1.1 2>/dev/null
  resolvectl domain $IFACE "~." 2>/dev/null
  resolvectl default-route $IFACE true 2>/dev/null
  exit 0
fi

# Uplink USB: end0 no es la entrada. Se corta cualquier DHCP suyo; si va a
# ser AP cableado (salida_ap != wifi), iniciar-hotspot.sh le pone 10.42.1.1.
pkill -f "dhclient.*end0" 2>/dev/null
ip addr flush dev end0 2>/dev/null

pkill -f "wpa_supplicant -B -i $IFACE" 2>/dev/null
sleep 1
ip link set $IFACE down 2>/dev/null; ip link set $IFACE up 2>/dev/null
# M7: el ahorro de energia del dongle AIC suma latencia y jitter a la subida.
# Se apaga siempre que la interfaz se trae arriba.
sudo iw dev "$IFACE" set power_save off 2>/dev/null
# Al bajar y subir la interfaz, una IP vieja de una asociacion anterior queda
# asignada y hace creer que hay subida cuando no la hay. Se limpia siempre.
ip addr flush dev $IFACE 2>/dev/null

# Config mal escrita o faltante no bloquea el boot: el AP de configuracion
# tiene que estar disponible aunque la subida no este definida.
[ -r "$CONFIG" ] || { aviso "no se puede leer redes.conf ($CONFIG); subida desactivada"; exit 0; }
[ -s "$CONFIG" ] || { aviso "redes.conf esta vacio ($CONFIG); subida desactivada"; exit 0; }

# A4: el archivo lleva las claves WPA de todos los routers: umask 077 y
# chmod 600 para que nunca quede 644 en /tmp.
# A1/A6: socket de control para que salud-uplink.sh pueda consultar el enlace
# y hacer reassociate sin bajar la interfaz. wpa_cli esta en /usr/sbin.
( umask 077; printf 'ctrl_interface=DIR=/var/run/wpa_supplicant GROUP=root\np2p_disabled=1\n' > /tmp/wpa_supplicant.conf )
while IFS="|" read -r s p b; do
  s="${s#\"}"; s="${s%\"}"; p="${p#\"}"; p="${p%\"}"; b="${b#\"}"; b="${b%\"}"
  [[ "$s" =~ ^# || -z "$s" ]] && continue
  if [ -n "$b" ]; then
    printf "network={\n\tssid=\"%s\"\n\tpsk=\"%s\"\n\tbssid=%s\n\tkey_mgmt=WPA-PSK\n}\n" "$s" "$p" "$b" >> /tmp/wpa_supplicant.conf
  else
    printf "network={\n\tssid=\"%s\"\n\tpsk=\"%s\"\n\tkey_mgmt=WPA-PSK\n}\n" "$s" "$p" >> /tmp/wpa_supplicant.conf
  fi
done < "$CONFIG"
chmod 600 /tmp/wpa_supplicant.conf 2>/dev/null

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

# M7: reforzar power_save off tras asociarse (algunos firmwares lo reactivan).
sudo iw dev "$IFACE" set power_save off 2>/dev/null

pkill -f "dhclient -v $IFACE" 2>/dev/null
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

# SQM: el dongle AIC expone ~257 colas mq con pfifo_fast por default (hasta
# 1000 paquetes por cola y sin AQM). En los picos de subida eso se llenaba y
# la latencia se disparaba (medido: hasta 462 ms con un enlace real de ~1-5
# Mbps). La cola se pasa a cake via net.core.default_qdisc
# (/etc/sysctl.d/99-sqm.conf): mq crea cada cola con ese qdisc al registrar
# la interfaz. Ojo: en este kernel+driver tc no puede reemplazar los hijos mq
# por parent (da "Failed to find specified qdisc"), por eso no va por tc.
if /sbin/tc qdisc show dev "$IFACE" 2>/dev/null | grep -q cake; then
  log "SQM cake activo en $IFACE"
else
  aviso "las colas de $IFACE no son cake todavia (falta reboot); no critico"
fi
exit 0