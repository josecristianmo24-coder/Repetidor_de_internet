#!/usr/bin/env bash
# login por expect con lista de combinaciones usuario/clave
# uso: opi-login.sh [archivo-con-pares]
CTL="/home/josecri-24/repetidor de internet/opi-ctl.py"
EXPECT="/home/josecri-24/repetidor de internet/opi-expect.py"
LOG=/tmp/opencode/opi-serial.log
LISTA="${1:-/tmp/opencode/opi-credenciales.txt}"

fallar() {
  # aborta la entrada de clave y vuelve al prompt de usuario
  python3 "$CTL" raw $'\x03' >/dev/null
  sleep 1
  python3 "$CTL" raw $'\x15' >/dev/null   # Ctrl-U limpia la linea
  sleep 0.5
}

while read -r user pass; do
  [ -z "$user" ] && continue
  case "$user" in \#*) continue ;; esac
  echo "--- probando $user / $pass"
  off=$(stat -c %s "$LOG")
  python3 "$CTL" send "$user" >/dev/null
  sleep 2
  if ! tail -c "+$off" "$LOG" | grep -q "Contraseña\|Password"; then
    echo "    (no llegó el prompt de clave)"; fallar; continue
  fi
  off=$(stat -c %s "$LOG")
  python3 "$CTL" send "$pass" >/dev/null
  sleep 4
  nuevo=$(tail -c "+$off" "$LOG")
  if grep -qi "incorrecta\|incorrecto\|Failed\|Login incorrect" <<<"$nuevo"; then
    echo "    fallo"; fallar; continue
  fi
  if grep -qE '[$#] ?$' <<<"$nuevo" || grep -qE 'root@|orangepizero3:~|# $' <<<"$nuevo"; then
    echo "=== LOGIN OK: $user / $pass ==="
    python3 "$CTL" log -n 8
    exit 0
  fi
  echo "    (respuesta ambigua)"; python3 "$CTL" log -n 6
  fallar
done < "$LISTA"
echo "=== sin coincidencias ==="
exit 1
