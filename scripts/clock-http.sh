#!/bin/bash
# Ajusta el reloj por HTTP como fallback: la placa no tiene RTC con bateria.
# En la practica systemd-timesyncd ya sincroniza (NTP no esta bloqueado hoy),
# pero este script queda como red de seguridad si el NTP vuelve a fallar.
# Reintenta hasta ~7.5 min: al arrancar puede no haber ruta todavia, y antes
# eso lo dejaba en failed (A7).
set -u
LOG="/var/log/repetidor.log"
# S-01: peor caso del bucle = 30 x (2 hosts x 4 s + 15 s) = 690 s, por
# debajo del TimeoutStartSec=900 de la unit: aunque HTTP se envenene
# (timeouts, no rechazo rapido) el servicio no lo mata systemd.
for intento in $(seq 1 30); do
  for host in 1.1.1.1 1.0.0.1; do
    hdr=$(curl -sI --max-time 4 "http://$host" 2>/dev/null | grep -i '^date:' | cut -d' ' -f2-)
    [ -n "$hdr" ] || continue
    ts=$(date -u -d "$hdr" +%s 2>/dev/null) || continue
    [ -n "$ts" ] || continue
    if date -s "@$ts" >/dev/null 2>&1; then
      echo "[$(date '+%F %T')] reloj ajustado por HTTP a $(date -u) (intento $intento)" | tee -a "$LOG"
      exit 0
    fi
  done
  sleep 15
done
echo "[$(date '+%F %T')] clock-http: sin fecha HTTP tras 30 intentos (NTP/timesyncd cubre si esta activo)" | tee -a "$LOG"
exit 0
