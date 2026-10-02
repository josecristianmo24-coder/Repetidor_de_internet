#!/usr/bin/env python3
"""Cliente para controlar el daemon opi-serial.py.

  opi-ctl.py send "uname -a"      manda una linea al FIFO
  opi-ctl.py raw "texto"          manda texto sin newline extra
  opi-ctl.py sendfile ruta.txt    manda el contenido del archivo
  opi-ctl.py log [-n N] [-f]      muestra el log (raw)
  opi-ctl.py ts [-n N] [-f]       muestra el log con timestamps
  opi-ctl.py mark "texto"         escribe un separador en el log
  opi-ctl.py wait PATTERN [-t S]  espera a ver PATTERN en el log
  opi-ctl.py clear                borra los logs
  opi-ctl.py status               estado del daemon y puerto
"""
import argparse
import os
import sys
import time

LOG = os.environ.get("OPI_LOG", "/tmp/opencode/opi-serial.log")
TSLOG = os.environ.get("OPI_TSLOG", "/tmp/opencode/opi-serial.ts.log")
FIFO = os.environ.get("OPI_FIFO", "/tmp/opencode/opi-serial.in")
PORT = os.environ.get("OPI_PORT", "/dev/ttyUSB0")


def read_file(path):
    if not os.path.exists(path):
        return ""
    with open(path, "rb") as fh:
        return fh.read().decode("utf-8", "replace")


def do_send(text, add_newline=True):
    if not os.path.exists(FIFO):
        sys.exit("el daemon no esta corriendo (no existe %s)" % FIFO)
    data = text if text.endswith("\n") or not add_newline else text + "\n"
    with open(FIFO, "wb") as fh:
        fh.write(data.encode("utf-8"))
    print("TX: %r" % data)


def do_wait(pattern, timeout, since_bytes=0):
    deadline = time.time() + timeout
    while time.time() < deadline:
        hay = read_file(LOG)
        idx = hay.find(pattern, since_bytes)
        if idx != -1:
            print(hay[max(0, idx - 4000): idx + len(pattern) + 4000])
            return 0
        time.sleep(0.4)
    print("TIMEOUT esperando %r" % pattern, file=sys.stderr)
    return 1


def main():
    ap = argparse.ArgumentParser()
    sub = ap.add_subparsers(dest="cmd", required=True)

    p = sub.add_parser("send")
    p.add_argument("text")
    sub.add_parser("raw").add_argument("text")
    sub.add_parser("sendfile").add_argument("path")
    p = sub.add_parser("log")
    p.add_argument("-n", type=int, default=80)
    p.add_argument("-f", "--follow", action="store_true")
    p = sub.add_parser("ts")
    p.add_argument("-n", type=int, default=80)
    p.add_argument("-f", "--follow", action="store_true")
    sub.add_parser("mark").add_argument("text")
    p = sub.add_parser("wait")
    p.add_argument("pattern")
    p.add_argument("-t", "--timeout", type=float, default=60.0)
    sub.add_parser("clear")
    sub.add_parser("status")

    args = ap.parse_args()

    if args.cmd == "send":
        do_send(args.text)
    elif args.cmd == "raw":
        do_send(args.text, add_newline=False)
    elif args.cmd == "sendfile":
        with open(args.path, "r", encoding="utf-8") as fh:
            do_send(fh.read())
    elif args.cmd in ("log", "ts"):
        path = LOG if args.cmd == "log" else TSLOG
        text = read_file(path)
        if args.follow:
            sys.stdout.write(text)
            sys.stdout.flush()
            try:
                while True:
                    more = read_file(path)
                    if len(more) > len(text):
                        sys.stdout.write(more[len(text):])
                        sys.stdout.flush()
                        text = more
                    time.sleep(0.3)
            except KeyboardInterrupt:
                pass
        else:
            lines = text.splitlines()
            sys.stdout.write("\n".join(lines[-args.n:]) + "\n")
    elif args.cmd == "mark":
        sys.stdout.write("\n===== %s =====\n" % args.text)
        sys.stdout.flush()
    elif args.cmd == "wait":
        start = len(read_file(LOG))
        sys.exit(do_wait(args.pattern, args.timeout, start))
    elif args.cmd == "clear":
        # Truncar en vez de unlink: el daemon tiene los logs abiertos una sola
        # vez al arrancar, asi que borrarlos deja escribiendo a un inode morto.
        for path in (LOG, TSLOG):
            with open(path, "w"):
                pass
        print("logs truncados")
    elif args.cmd == "status":
        import subprocess
        print("puerto:", PORT, "existe" if os.path.exists(PORT) else "NO EXISTE")
        try:
            out = subprocess.run(
                ["timeout", "3", "stty", "-F", PORT, "-a"], capture_output=True, text=True
            )
            print("stty:", (out.stdout.strip() or out.stderr.strip() or "sin salida"))
        except Exception as exc:
            print("stty error:", exc)
        res = subprocess.run(["pgrep", "-af", "opi-serial.py"], capture_output=True, text=True)
        print("daemon:", res.stdout.strip() or "no corriendo")


if __name__ == "__main__":
    main()
