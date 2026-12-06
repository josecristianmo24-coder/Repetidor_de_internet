# 02 — Herramientas

Los scripts de este repo. Sirven para mandar comandos a la Orange Pi por el
puerto serie y ver qué responde, sin depender de que la placa tenga red.

---

## Cómo se relacionan

```
opi-serial.py  (daemon)                  posee /dev/ttyUSB0
     |                                    graba RX en un log
     |  lee de                            escribe TX al puerto
     v
/tmp/opencode/opi-serial.in  (FIFO)
     ^
     |  escribe
opi-ctl.py  -->  opi-expect.py  -->  opi.sh
```

El daemon es el único que abre el puerto serie. Los demás le hablan a través
de un FIFO. Por eso hay que mantenerlo corriendo para poder mandar nada, y por
eso `screen` y el daemon no pueden estar abiertos a la vez.

---

## `opi-serial.py` — el daemon

Abre `/dev/ttyUSB0`, graba todo lo que llega y manda lo que se le pide.

```bash
nohup python3 opi-serial.py >/tmp/opencode/opi-daemon.err 2>&1 &
python3 opi-ctl.py status
```

**Variables de entorno:**

| Variable | Default | Qué es |
| --- | --- | --- |
| `OPI_PORT` | `/dev/ttyUSB0` | puerto del adaptador |
| `OPI_BAUD` | `115200` | velocidad |
| `OPI_LOG` | `/tmp/opencode/opi-serial.log` | RX crudo |
| `OPI_TSLOG` | `/tmp/opencode/opi-serial.ts.log` | RX con hora |
| `OPI_FIFO` | `/tmp/opencode/opi-serial.in` | FIFO de TX |

El log de TX y los errores van a `stderr`, o sea a `opi-daemon.err` si lo
arrancás con `nohup` como arriba.

> No hay unidad de systemd para esto. Los README anteriores decían que sí y
> que se arrancaba con `systemctl restart opi-serial`; **eso no existe**, el
> servicio no está instalado. Se arranca a mano.

---

## `opi-ctl.py` — el cliente

```bash
python3 opi-ctl.py send "uname -a"     # manda una línea
python3 opi-ctl.py send ""             # solo Enter
python3 opi-ctl.py raw $'\x03'         # Ctrl-C, sin newline
python3 opi-ctl.py log -n 60           # últimas 60 líneas
python3 opi-ctl.py log -f              # seguir en vivo
python3 opi-ctl.py ts -f               # en vivo, con hora
python3 opi-ctl.py wait "login:" -t 90 # esperar un patrón
python3 opi-ctl.py mark "arrancando"   # separador en la salida
python3 opi-ctl.py clear               # vaciar los logs
python3 opi-ctl.py status              # puerto + stty + daemon
```

`clear` **trunca** los logs en vez de borrarlos, a propósito: el daemon los
tiene abiertos y borrarlos lo dejaría escribiendo a un inode muerto.

---

## `opi-consola.sh` — atajo para la consola serie (recomendado)

Envuelve `sudo screen /dev/ttyUSB0 115200` en una **sesión nombrada** (`opi`
por defecto) y permite mandar comandos y capturar la salida sin buscar PIDs:

```bash
OPI_SUDO_PASS='...' ./opi-consola start              # crea la sesion 'opi' y da Enter
OPI_SUDO_PASS='...' ./opi-consola login              # usuario jose + clave de la placa
OPI_SUDO_PASS='...' ./opi-consola send "uptime"      # ejecuta y muestra la salida
OPI_SUDO_PASS='...' ./opi-consola diag               # bloque de diagnostico
OPI_SUDO_PASS='...' ./opi-consola shot 40            # captura las ultimas 40 lineas
OPI_SUDO_PASS='...' ./opi-consola status             # sesion, puerto, daemon
OPI_SUDO_PASS='...' ./opi-consola stop               # cierra sesion y daemon
```

También existe el symlink `./opi-consola` (idéntico a `./opi-consola.sh`).

**Variables de entorno:**

| Variable | Default | Qué es |
| --- | --- | --- |
| `OPI_SUDO_PASS` | (ninguna) | clave sudo de la notebook; si ya corriste `sudo -v` no hace falta |
| `OPI_BOARD_PASS` | `josecri.24` | clave de login de la placa |
| `OPI_SESSION` | `opi` | nombre de la sesión screen; si ya hay una con otro nombre, poner ese número |
| `OPI_PORT` | `/dev/ttyUSB0` | puerto del adaptador CP210x |
| `OPI_WAIT` | `2` | segundos a esperar tras un `send` |

`diag` no tiene IPs fijas: muestra `ip -br addr`, `ip route` y hace ping a
`8.8.8.8` (genérico). Si te mudás, no hay que editar nada.

> [E: MAC `94:23:72:0f:22:62` e IP uplink `192.168.0.4/24` medidos por serie el 2026-12-03 17:06 | vigencia: IP hasta próximo DHCP]. Regla de gestión: solo serie, no WiFi del AP (`docs/07-protocolo-serial-y-evidencias.md`).

> Este atajo usa `screen`, **no** el daemon `opi-serial.py`: no pueden estar
> abiertos a la vez sobre el mismo puerto. Si el daemon está corriendo, `stop`
> lo mata antes de crear la sesión.

---

## `opi-expect.py` — mandar comandos y esperar el resultado

Acá está la lógica que hace que esto sea usable en scripts.

```bash
# correr un comando y capturar su salida
python3 opi-expect.py --cmd "ip -br a"

# login por pasos
python3 opi-expect.py --send "" --expect "login:" \
                      --send "jose" --expect "Contrase" \
                      --send "clave" --expect "jose@"

# teclas de control
python3 opi-expect.py --raw $'\x03'
```

| Opción | Qué hace |
| --- | --- |
| `--send TEXTO` | manda `TEXTO` + `\n` |
| `--raw TEXTO` | manda `TEXTO` tal cual |
| `--expect PATRÓN` | espera a que `PATRÓN` aparezca en lo nuevo |
| `--cmd COMANDO` | manda el comando y espera a que termine |
| `--timeout SEG` | timeout por paso (default 25) |
| `--quiet` | no imprime el exchange |

Acepta las dos formas: `--send TEXTO` y `--send=TEXTO`. Los pasos se ejecutan
en el orden en que aparecen en la línea de comandos.

### Cómo sabe que un comando terminó

Manda `COMANDO; echo "__OPI""END_<n>__"` y espera a ver el marcador. Dos
detalles hacen que funcione:

- **El marcador va al final.** Si fuera `echo MARCA; COMANDO`, la marca
  aparecería *antes* de la salida y al cortar por ella se tiraría la
  respuesta.
- **Va partido en dos literales.** El shell hace eco de lo que se escribe. Si
  el marcador fuera una palabra sola, el eco contendría el marcador y la
  espera terminaría antes de que el comando llegue a correr.

---

## `opi.sh` — el atajo

```bash
./opi.sh "ip -br a"          # default 25 s de timeout
./opi.sh "reboot" 60         # 60 s
```

Es una wrapper de `opi-expect.py --cmd` que ya viene sin códigos de escape. Es
lo que se usa en el resto de la documentación.

---

## `opi-login.sh` — login por turnos

```bash
./opi-login.sh [archivo-de-pares]
```

Itera líneas `usuario clave` de un archivo (default
`/tmp/opencode/opi-credenciales.txt`) hasta que uno entra. **Ese archivo no
existe** y no se usa en el flujo normal: se entra a mano con
`--send`/`--expect` o con `screen`. Se conserva porque sirve si el teclado se
traba con una contraseña y hay que probar varias.

---

## Bugs que se arreglaron

Documentados porque son fáciles de volver a introducir y difíciles de depurar.

### 1. El daemon perdía comandos

**Síntoma:** se mandaba un comando y no pasaba nada. El log del daemon no
registraba el `TX`.

**Causa:** el hilo lector abría el FIFO con `open(FIFO, "rb")` dentro de un
bucle. Cada vez que un cliente abría y cerraba, el `for` veía EOF y volvía a
abrir. En esa carrera los bytes del cliente se perdían.

**Arreglo:** el daemon abre el FIFO una sola vez con `O_RDWR` y lo mantiene
abierto, leyendo con un loop no bloqueante. Con un descriptor siempre abierto
no hay EOF ni carrera.

### 2. `opi-expect.py` no aceptaba la forma documentada

**Síntoma:** `--send "" --expect "login:"` imprimía la ayuda y salía con
código 2, sin hacer nada.

**Causa:** declaraba las opciones con `argparse` como `append`, pero después
ignoraba esos valores y reparseaba `sys.argv` buscando solo `--send=valor`.
La forma con espacio nunca llegaba a la lista de pasos.

**Arreglo:** se eliminó `argparse` y se hace un parseo manual en un paso, que
acepta las dos formas y conserva el orden.

### 3. `--cmd` matcheaba su propio eco

**Síntoma:** `--cmd "uname -r"` no devolvía nada, o devolvía la salida
truncada.

**Causa:** dos cosas. El marcador era una palabra sola, así que el eco del
shell lo contenía y la espera terminaba al instante. Y además estaba *antes*
del comando (`echo MARCA; COMANDO`), con lo cual la salida real quedaba
después del punto de corte.

**Arreglo:** se describe arriba.

### 4. `opi.sh` fallaba en silencio

**Síntoma:** `./opi.sh "ip -br a"` no mostraba nada, sin error.

**Causa:** el path del repo tiene espacio (`repetidor de internet`) y la
variable que lo contenía se usaba sin comillas, así que se partía en
`python3 /home/josecri-24/repetidor de internet/opi-ctl.py`. El error se
mandaba a `/dev/null` y no se veía.

**Arreglo:** se definieron funciones de shell en vez de interpolar paths.

---

## Si agregás un script

Dos reglas que evitan los problemas de arriba:

- **No abras `/dev/ttyUSB0` directamente.** Hablá con el daemon por el FIFO.
- **No uses `sleep` para esperar la salida de un comando.** Usá `--cmd`, que
  espera el marcador y sabe cuándo terminó de verdad.
