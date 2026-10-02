#!/usr/bin/env python3
"""Daemon puente serial para Orange Pi.

Abre el puerto USB-TTL, graba todo lo que llega a un log y permite
mandar comandos escribiendo lineas en un FIFO.

Env vars:
  OPI_PORT  (default /dev/ttyUSB0)
  OPI_BAUD  (default 115200)
  OPI_LOG   (default /tmp/opencode/opi-serial.log)
  OPI_TSLOG (default /tmp/opencode/opi-serial.ts.log)
  OPI_FIFO  (default /tmp/opencode/opi-serial.in)
"""
import os
import signal
import sys
import threading
import time

import serial

PORT = os.environ.get("OPI_PORT", "/dev/ttyUSB0")
BAUD = int(os.environ.get("OPI_BAUD", "115200"))
LOG = os.environ.get("OPI_LOG", "/tmp/opencode/opi-serial.log")
TSLOG = os.environ.get("OPI_TSLOG", "/tmp/opencode/opi-serial.ts.log")
FIFO = os.environ.get("OPI_FIFO", "/tmp/opencode/opi-serial.in")

running = True


def log(msg):
    sys.stderr.write("[%.3f] %s\n" % (time.time(), msg))
    sys.stderr.flush()


def make_fifo():
    if os.path.exists(FIFO):
        os.unlink(FIFO)
    os.mkfifo(FIFO, 0o666)
    os.chmod(FIFO, 0o666)


def sender(port):
    """Lee lineas del FIFO y las escribe al puerto serial.

    El FIFO se abre en O_RDWR y se mantiene abierto, para no perder comandos
    por la carrera del open() bloqueante con clientes que abren y cierran.
    """
    try:
        fd = os.open(FIFO, os.O_RDWR | os.O_NONBLOCK)
    except OSError as exc:
        log("no pude abrir el fifo: %s" % exc)
        return
    buf = b""
    while running:
        try:
            chunk = os.read(fd, 4096)
        except BlockingIOError:
            time.sleep(0.05)
            continue
        except OSError as exc:
            log("fifo error: %s" % exc)
            time.sleep(0.3)
            continue
        if not chunk:
            time.sleep(0.05)
            continue
        buf += chunk
        while b"\n" in buf:
            raw, buf = buf.split(b"\n", 1)
            if not raw.endswith(b"\n"):
                raw += b"\n"
            try:
                port.write(raw)
                port.flush()
                log("TX %r" % raw)
            except OSError as exc:
                log("error de escritura: %s" % exc)
    os.close(fd)


def handler(signum, _frame):
    global running
    running = False


def main():
    signal.signal(signal.SIGTERM, handler)
    signal.signal(signal.SIGINT, handler)

    make_fifo()

    port = serial.Serial(
        PORT,
        BAUD,
        timeout=0.2,
        write_timeout=5,
        rtscts=False,
        dsrdtr=False,
        xonxoff=False,
    )
    # 8N1, sin flow control, sin eco/traduccion local
    port.reset_input_buffer()
    log("escuchando %s @ %d baud -> %s" % (PORT, BAUD, LOG))

    threading.Thread(target=sender, args=(port,), daemon=True).start()

    with open(LOG, "ab", buffering=0) as raw, open(TSLOG, "a", buffering=1) as ts:
        while running:
            try:
                chunk = port.read(4096)
            except serial.SerialException as exc:
                log("error de lectura: %s" % exc)
                break
            if chunk:
                raw.write(chunk)
                stamp = time.strftime("%H:%M:%S")
                for line in chunk.splitlines(keepends=True):
                    ts.write("%s | %s" % (stamp, line.decode("utf-8", "replace")))

    log("cerrando")
    try:
        port.close()
    except Exception:
        pass
    if os.path.exists(FIFO):
        os.unlink(FIFO)


if __name__ == "__main__":
    main()
