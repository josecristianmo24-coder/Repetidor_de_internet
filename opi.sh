#!/usr/bin/env bash
# Atajo: corre un comando en la Orange Pi y muestra solo su salida, sin ANSI.
# uso: opi.sh "uname -r" [timeout-en-segundos]
# delega en opi-expect.py, que espera a que el comando termine de verdad
# en vez de dormir un tiempo fijo.
set -u
DIR="/home/josecri-24/repetidor de internet"
exec python3 "$DIR/opi-expect.py" --cmd "$1" --timeout "${2:-25}" --quiet
