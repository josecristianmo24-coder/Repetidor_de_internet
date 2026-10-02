#!/usr/bin/env python3
"""Script expect por turnos para la consola serial de la Orange Pi.

Alterna --send y --expect sobre el log del daemon, sin carreras: antes de cada
envío anota el tamaño del log y solo espera texto nuevo.

  python3 opi-expect.py --send "" --expect "login:" \
                        --send "jose" --expect "Contrase" \
                        --send "clave" --expect "\\$" --timeout 25

  # ejecutar un comando y capturar su salida (espera a que termine de verdad)
  python3 opi-expect.py --cmd "uname -a"

Opciones:
  --send   TEXTO     enviar TEXTO + \\n
  --raw    TEXTO     enviar TEXTO tal cual (teclas de control)
  --expect PATRON    esperar PATRON en lo nuevo que llega
  --cmd    COMANDO   envia COMANDO y espera su fin mediante un marcador
  --timeout SEG      timeout por paso (default 25)
  --quiet             no imprime el exchange, solo el resultado

Se aceptan las dos formas de cada opcion: "--send TEXTO" y "--send=TEXTO".
El orden de los pasos es el orden en la linea de comandos.
"""
import os
import re
import sys
import time

FIFO = os.environ.get("OPI_FIFO", "/tmp/opencode/opi-serial.in")
LOG = os.environ.get("OPI_LOG", "/tmp/opencode/opi-serial.log")

# opciones que toman un valor, en el orden en que se declaran
OPTS = ("--send", "--raw", "--expect", "--cmd", "--timeout")
FLAGS = ("--quiet",)


def log_size():
    try:
        return os.path.getsize(LOG)
    except OSError:
        return 0


def log_since(offset):
    try:
        with open(LOG, "rb") as fh:
            fh.seek(offset)
            return fh.read().decode("utf-8", "replace")
    except OSError:
        return ""


def tx(text, newline=True):
    """Escribe en el FIFO. El daemon lo tiene abierto en O_RDWR, asi que esto
    no deberia bloquear nunca; el O_NONBLOCK es solo para no quedar colgado si
    el daemon no esta corriendo."""
    data = (text + "\n") if newline else text
    try:
        fd = os.open(FIFO, os.O_WRONLY | os.O_NONBLOCK)
    except OSError as exc:
        sys.exit("no puedo escribir en %s: %s (esta corriendo opi-serial.py?)" % (FIFO, exc))
    try:
        os.write(fd, data.encode("utf-8"))
    finally:
        os.close(fd)


def wait_for(pattern, offset, timeout):
    deadline = time.time() + timeout
    rx = re.compile(pattern)
    while time.time() < deadline:
        chunk = log_since(offset)
        if rx.search(chunk):
            return chunk
        time.sleep(0.25)
    return None


def parse(argv):
    """Devuelve (pasos, timeout, quiet). Acepta --opt VALOR y --opt=VALOR.

    No se usa argparse porque hay que conservar el orden de los pasos, que es
    justamente lo que hace que un expect sea secuencial.
    """
    steps = []
    timeout = 25.0
    quiet = False
    i = 0
    while i < len(argv):
        arg = argv[i]
        if arg in FLAGS:
            quiet = True
            i += 1
            continue
        name, sep, inline = arg.partition("=")
        if name not in OPTS:
            sys.exit("opcion desconocida: %s" % arg)
        if sep:
            value = inline
            i += 1
        else:
            if i + 1 >= len(argv):
                sys.exit("falta el valor de %s" % name)
            value = argv[i + 1]
            i += 2
        if name == "--timeout":
            try:
                timeout = float(value)
            except ValueError:
                sys.exit("--timeout necesita un numero, no %r" % value)
            continue
        steps.append((name, value))
    return steps, timeout, quiet


ANSI = re.compile(r"\x1b\[[0-9;?]*[a-zA-Z]|\x1b[()][B0]")


def clean(text):
    """Saca los codigos de escape que mete el shell (colores, bracketed paste)."""
    return ANSI.sub("", text.replace("\r\n", "\n").replace("\r", ""))


def run_cmd(command, offset, timeout, quiet):
    """Envia un comando y espera a que termine usando un marcador unico.

    El marcador se escribe partido en dos literales ('cmd; echo "__OPI""END_1__"')
    porque si fuera una palabra sola el shell lo ecoaria al escribirlo y
    wait_for matchearia ese eco antes de que el comando llegue a correr.
    Va al final para que todo lo que precede sea la salida real.
    El id hace que no coincida con texto de una invocacion anterior.
    """
    head, tail_ = "__OPI", "END_%d__" % offset
    mark = head + tail_
    tx('%s; echo "%s""%s"' % (command, head, tail_))
    if not quiet:
        print("TX CMD %r" % command, flush=True)
    got = wait_for(re.escape(mark), offset, timeout)
    if got is None:
        sys.exit("[timeout esperando el fin de: %s]" % command)
    body = got.split(mark)[0]
    # saca la primera linea, que es el eco del comando con el que hizo eco el shell
    body = re.sub(r"^[^\n]*\n", "", body, count=1)
    sys.stdout.write(clean(body).lstrip("\n"))
    sys.stdout.flush()


def main():
    argv = sys.argv[1:]
    steps, timeout, quiet = parse(argv)

    if not steps:
        sys.exit(__doc__)

    for kind, value in steps:
        offset = log_size()
        if kind == "--send":
            tx(value, newline=True)
            if not quiet:
                print("TX SEND %r" % value, flush=True)
        elif kind == "--raw":
            tx(value, newline=False)
            if not quiet:
                print("TX RAW %r" % value, flush=True)
        elif kind == "--cmd":
            run_cmd(value, offset, timeout, quiet)
        else:  # --expect
            got = wait_for(value, offset, timeout)
            if got is None:
                sys.exit("[timeout esperando %r]" % value)
            if not quiet:
                sys.stdout.write(got)
                sys.stdout.flush()
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except KeyboardInterrupt:
        sys.exit(130)
