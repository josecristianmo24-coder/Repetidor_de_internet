# Orange Pi Zero 3 — Repetidor WiFi

Convierte una Orange Pi Zero 3 (Allwinner H616, 4 GiB) en un repetidor WiFi completo con interfaz web de gestión, configuración por niveles de arranque y diagnóstico integrado.

---

## Descripción

Este proyecto convierte una Orange Pi Zero 3 (Allwinner H616, 4 GiB) en un repetidor WiFi completo con:

- **Punto de acceso** (hostapd) con DHCP/DNS (dnsmasq) y NAT
- **Cliente WiFi** (wpa_supplicant) que se asocia a redes guardadas
- **Interfaz web** (Go + ES6 modules) para gestión y diagnóstico
- **Arranque por niveles**: el AP siempre arranca, con o sin red raíz
- **Consola serie** como acceso de emergencia (TTL-USB)
- **Gestión de redes** del router (CRUD + escaneo + BSSID)

Arquitectura: La placa tiene dos interfaces WiFi:
- `wlxc83a35ae2b24` (USB, AIC8800D80) → **uplink** (cliente del router)
- `wlan0` (integrada, Unisoc UWE5622) → **AP** (punto de acceso local)

El dongle Ralink RT3070 (`wlx000c43af05e7`) sigue vivo y queda **como reserva**,
sin conectar: el AIC8800D80 dio mejor señal y reemplazó al RT3070 como subida.

---

## Estado actual

| Componente | Estado |
|------------|--------|
| Placa | Orange Pi Zero 3, Allwinner H616, 4 GiB, aarch64 |
| Sistema | Armbian 26.8.3 `bookworm`, kernel 6.18.44-current-sunxi64 |
| Consola | `/dev/ttyS0` a 115200 8N1 |
| Acceso | usuario `jose`, con `sudo` sin clave |
| Red | Uplink DHCP — última medición `192.168.0.4/24` (2026-12-03 17:06, serie; vigente hasta próximo DHCP), AP `10.42.0.1/24` (fijo) |
| Repetidor | Operativo (ver `docs/04-repetidor.md`) |
| Autosanación | Un solo supervisor del uplink (hallazgo 29) y **el AP propio jamás como red de subida** (hallazgo 30): [E: 300/300 pings, 0% pérdida, 2026-12-03 20:53, serie | vigente mientras no se reagregue el SSID local]. Cooldowns 120/60 s (revertidos el 4-dic, hallazgo 31; backup `20261204-063552` restaurado el 4-dic, hallazgo 32). |
| Modos | SSID `ARRIS-72F2 2DO PISO` observado por serie 2026-12-03; modo vigente: ver `modo.conf`; `mismo_ssid` disponible |
| Web UI | `http://<ip-uplink>:8080` (LAN) / `http://10.42.0.1:8080` (AP), con clave |
| Arranque | Automático por niveles (ver sección Arranque por niveles) |
| Ubicación | Ajijic, Guadalajara, Jalisco → `America/Mexico_City` (verificada); `iw reg get` reporta `US` |

Probado de punta a punta desde un cliente real: la notebook conectada al AP resuelve DNS, navega y baja la latencia de 114–281 ms (router 2.4 GHz) a 34–38 ms (repetidor 5 GHz).

---

## Inicio rápido

Con el adaptador USB-TTL enchufado a la laptop y la placa prendida:

```bash
cd "/home/josecri-24/repetidor de internet"

# 1. Puente serie (daemon persistente)
nohup python3 opi-serial.py >/tmp/opencode/opi-daemon.err 2>&1 &

# 2. Probar conexión
./opi.sh "uname -r"
```

Atajo recomendado (sesión `screen` nombrada): `OPI_SUDO_PASS='...' ./opi-consola diag`. Ver `docs/02-herramientas.md`.

> Estado desplegado (2026-12-04): rollback full al backup **pre-watchdog** (`20261129-215332`). [E: 300/300 pings, 0% pérdida, serie, 16:31 | vigente hasta nueva medición]. El panel/webui quedó en la versión del 29-nov; estos docs describen mejoras posteriores no desplegadas.

Si no estás logueado todavía, la entrada es `jose` + tu clave. Ver `docs/01-placa-y-consola.md`.

Para ver la consola en vivo, como `screen`:

```bash
sudo screen /dev/ttyUSB0 115200
```

**Ojo:** `screen` y el daemon no pueden usar el puerto a la vez. Si el daemon está corriendo, cerrá `screen` primero (o viceversa).

---

## Documentación

| Documento | Qué cubre |
|-----------|-----------|
| `README-ESTABLE.md` | **Lo fijo**: puertas de entrada, niveles de arranque, reglas de oro y coordenadas que no cambian |
| `README-DEPLOY.md` | Cómo llevar cambios a la placa, comprobarlos y restaurar respaldos |
| `docs/00-mapa-de-navegacion.md` | Mapa de navegación: dónde vive cada pieza, las 3 puertas de entrada y cómo ver la Orange |
| `docs/01-placa-y-consola.md` | Hardware, cableado del serial, cómo entrar y qué hacer si no entra |
| `docs/02-herramientas.md` | Los 4 scripts, cómo se relacionan y los bugs que se arreglaron |
| `docs/03-diagnostico.md` | Lo que se relevó en la placa y por qué el repetidor viejo no funcionaba |
| `docs/04-repetidor.md` | Topología, reparto y **estado final de los adaptadores**, los dos modos y el límite del roaming |
| `docs/05-hallazgos-y-problemas.md` | **Los problemas reales que aparecieron y cómo se resolvieron** |
| `docs/06-mantenimiento-del-sistema.md` | Actualizaciones de apt/kernel: procedimiento y los dos fallos DKMS conocidos |
| `web/backend/README-API.md` | Contrato de la API y arquitectura del backend |
| `web/README.md` | Frontend modular: cómo modificarlo sin romperlo |

El estado real de las piezas de la placa está en `docs/04-repetidor.md#servicio` y el contrato de la API en `/opt/orangepi-repeter/webui/backend/README-API.md`.

La documentación se contrastó contra la placa por serie el 2026-10-22. Lo que
describe un estado pasado se marca como histórico; lo que no se pudo comprobar
queda dicho explícitamente.

---

## Arranque por niveles

Todo arranca solo al enchufar la placa; no hace falta entrar por SSH ni correr ningún comando. Como no hay monitor y el acceso SSH depende de la red de otro ruteante, la secuencia está pensada para que **la placa nunca quede inalcanzable**:

```
N1  BOOT del sistema             systemd levanta multi-user
N2  SUBIDA  conectar-wifi.sh     busca la red raíz (SSID|CLAVE|BSSID en
                                  redes.conf). Si no hay, AVISO y SIGUE:
                                  nunca corta el arranque (soft-fail)
N3  AP      iniciar-hotspot.sh   hostapd + DHCP + DNS SIEMPRE arriba.
                                  El NAT solo se arma si hay subida REAL
                                  (asociado + con IP). Sin subida queda
                                  "modo configuración"
N4  WEB     orangepi-webui       panel de configuración siempre arriba,
                                  no depende del AP ni de la subida
```

Con eso, en un lugar nuevo:

- Si hay una red raíz alcanzable (la de casa, o cualquiera guardada en `redes.conf`), a los ~40 s la repite con NAT normal (web en `http://<ip-uplink>:8080`; la IP la asigna el router por DHCP y puede cambiar).
- Si **no** hay ninguna, el AP de configuración sale igual (SSID del modo vigente, subred `10.42.0.1`), se entra a la web desde el AP (`http://10.42.0.1:8080`), se configura lo que haga falta, y al reiniciar con la subida presente queda todo armado. `wpa_supplicant` queda corriendo: si la red raíz aparece más tarde, la placa se asocia sola.

Los niveles los ejecutan los scripts `scripts/conectar-wifi.sh` (N2) y `scripts/iniciar-hotspot.sh` (N3), que en la placa están en `/opt/orangepi-repeter/scripts/` y se reflejan en este repo. Ver [hallazgo 17](docs/05-hallazgos-y-problemas.md#17-sin-red-raíz-la-cadena-de-arranque-cortaba-la-placa-quedaba-inalcanzable).

---

## Web UI

`http://<ip-uplink>:8080` (y `http://10.42.0.1:8080` desde el AP, aunque no haya subida) — pide una clave antes de entrar. Backend en Go que solo lee estado y configuración; no ejecuta los scripts de red.

- **Estado**: tablero con comprobaciones reales (subida, internet, AP, DHCP, DNS, servicio, reloj), interfaces, señal y datos de la placa.
- **Modo y banda**: cambio entre `mismo_ssid` y `ssid_indep`, banda 5 GHz/2.4 GHz. Cada cambio reinicia el servicio de red: se caen la subida y el AP (15–30 segundos) y la web sigue arriba. No hay rollback automático: lo que protege son los respaldos de `web/desplegar.sh`.
- **Consola**: barra fija abajo con los 33 comandos de **solo lectura** en lista blanca. Escribí parte del nombre y Enter; ↑↓ entre resultados; el historial anda con ↑. La salida es solo texto: no ejecuta nada arbitrario. Los comandos de la subida (`subida_link` y `subida_info`) fallaban por el [hallazgo 19](docs/05-hallazgos-y-problemas.md); se corrigieron el 22-oct-2026 para que usen la interfaz detectada.
- **Clientes / Registro / Sistema**: tabla de asociados, log del servicio y mantenimiento (reiniciar servicio, apagar placa).

La autenticación es cookie `HttpOnly`/`SameSite`, sesión de 12 h en memoria, hash SHA-256 de la clave en `webauth.conf` y un limitador de 6 intentos por IP cada 10 minutos.

---

## Qué falta

Ya está probado el camino completo desde un **cliente real** (la notebook, y el lease del teléfono aparece en el AP), así que lo que estaba abierto se cerró:

- DNS desde el AP (bug de `port=0`, ver [hallazgo 12](docs/05-hallazgos-y-problemas.md#12-port0-en-dnsmasq-con-barras-y-sin-internet)).
- Notebook cambiando sola al repetidor de 5 GHz (se quitó el anclaje que la había dejado en el router, ver [hallazgo 13](docs/05-hallazgos-y-problemas.md#13-el-bssid-anclado-en-la-notebook-la-mandaba-a-la-red-lenta)).
- Latencia en 5 GHz: 34–38 ms contra el router en 114–281 ms.

Pendiente real, en orden:

1. **Prueba con un teléfono en el segundo piso.** La que da la última palabra sobre cobertura: si desde el segundo piso la 5 GHz llega, se queda; si no, se cambia a 2.4 GHz canal 11 desde la web. El AP en 5 GHz rinde más pero llega menos.
2. **[SSID observado 2026-12-03 por serie] Está en `ssid_indep` (`ARRIS-72F2 2DO PISO`).** Se probó y se volvió varias veces de ida y vuelta con `mismo_ssid`: un nombre distinto obliga a escribir la clave **una vez por equipo** (un SSID nuevo no hereda el password guardado de otra red). Para "no digitar nada" y elegir por señal conviene una sola red (`mismo_ssid`); se sabe que se está en el repetidor cuando el equipo muestra **5 GHz** (el router es solo 2.4 GHz). La opción `ssid_indep` queda cargada y a un clic en la web por si se prefiere; el bug que perdió un SSID con espacios se corrigió ([hallazgo 16](docs/05-hallazgos-y-problemas.md#16-valores-con-espacios-en-modoconf-se-rompían-el-ap-salía-con-ssid-repeater)).
3. **Dejar todo el tiempo por niveles.** El [arranque por niveles](#arranque-por-niveles) ya está implementado y probado: con o sin red raíz, el AP y la web salen siempre. La prueba que falta es en el segundo piso (cobertura de la 5 GHz).

Para **gestionar la placa usa solo la consola serie TTL** (`./opi-consola`), no el WiFi del AP: al entrar por el AP en sesiones previas la laptop volvió al router y se perdió `10.42.0.1` [E: nmcli/ping, 2026-12-02 | vigente hasta nueva directiva]. El AP es el servicio para los clientes y el arranque por niveles lo mantiene arriba sin red raíz; la web solo muestra/configura estado. Ver `docs/07-protocolo-serial-y-evidencias.md`.

---

## Archivos

```
README-ESTABLE.md   lo fijo: puertas, reglas y coordenadas que no cambian
README-DEPLOY.md    cómo llevar cambios a la placa, comprobarlos y revertir
comandos.txt        referencia rápida de comandos
opi-serial.py       daemon: posee el puerto serie y graba todo lo que llega
opi-ctl.py          cliente del daemon (enviar, ver logs, estado)
opi-consola.sh      atajo: sesion screen nombrada, send/diag/shot (symlink: ./opi-consola)
opi-expect.py       mandar comandos y esperar su resultado de verdad
opi.sh              atajo: ./opi.sh "uname -r"
opi-login.sh        login por turnos, probando usuario/clave
scripts/            espejo de conectar-wifi.sh e iniciar-hotspot.sh (deploy)
web/                backend Go (internal/) + frontend ES6 + desplegar.sh
taller-web/         mock y pruebas del frontend con Node (no se despliega a la placa)
docs/               documentación (00 mapa … 06 mantenimiento)
```

Los logs de la sesión viven en `/tmp/opencode/`:

| Archivo | Contenido |
|---------|-----------|
| `opi-serial.log` | todo lo recibido, crudo |
| `opi-serial.ts.log` | lo mismo, con hora por línea |
| `opi-serial.in` | FIFO de entrada (lo que se le manda a la placa) |
| `opi-daemon.err` | TX y errores del daemon |

---

## Backend Go (estructura actual)

```
web/backend/
├── main.go                 # Arranque: rutas del mux, middleware y archivos estáticos
├── go.mod                  # module repetidor (go 1.21)
├── internal/
│   ├── auth/               # Sesiones, hash SHA-256, rate-limit, middleware RequiereAuth
│   ├── config/             # Lectura/escritura de modo.conf, redes.conf, independiente.conf
│   ├── models/             # Estructuras del contrato JSON (referencia del API)
│   ├── service/            # Lógica de sistema: iw, ip, ping, diagnóstico, calidad del AP
│   └── handlers/           # HTTP:
│       ├── handlers.go       #   /api/status, /api/modo, /api/modo-indep
│       ├── redes.go          #   /api/redes (CRUD) y /api/escanear
│       ├── terminal.go       #   comandos de lista blanca, logs, hardware, índice
│       └── auth.go           #   /api/login, /api/logout, /api/session
├── README-API.md           # Contrato de la API
└── repeter                 # Binario ARM64 compilado
```

Compilar y desplegar (ver `README-DEPLOY.md`):

```bash
./web/desplegar.sh          # compila en la lap (arm64) y sube todo
./web/desplegar.sh solo     # solo sube el binario ya compilado
./web/desplegar.sh placa    # compila en la propia placa (usa el go de la placa)
```

También hay Go 1.27 instalado en la placa (ver `docs/06-mantenimiento-del-sistema.md`),
así que el backend se puede recompilar sin la laptop.

---

## Rollback

`desplegar.sh` deja un respaldo por despliegue. Para volver atrás:

```bash
B=/opt/orangepi-repeter/backup-deploy-AAAAMMDD-HHMMSS
sudo install -m 0644 $B/index.html /opt/orangepi-repeter/webui/frontend/index.html
sudo install -m 0644 $B/main.go $B/README-API.md /opt/orangepi-repeter/webui/backend/
sudo install -m 0755 $B/repeter /opt/orangepi-repeter/webui/backend/repeter
sudo systemctl restart orangepi-webui
```

Si ni el backend ni el cable serial responden, el cable TTL es el acceso de emergencia. Ver `docs/00-mapa-de-navegacion.md`.

---

## Lo que no hay que tocar

- **No editar en la placa.** Todo cambio entra por el repo y `desplegar.sh`. Editar arriba se pierde en el siguiente despliegue.
- **No exponer `:8080` fuera de la LAN.** La red del AP es HTTP y abierta a quien se conecte, y la cookie no lleva `Secure` a propósito.
- **No agregar modo puente.** No existe a propósito: los tres drivers probados (rt2800usb, Unisoc y rtl8192eu) no dejan crear un bridge L2, y simularlo sería un señuelo que corta la red de quien se conecte. El driver del AIC8800D80 (en servicio según serie 2026-12-03 17:06) nunca se probó en bridge. Ver `docs/05-hallazgos-y-problemas.md`.
- **No romper la cadena de arranque por niveles.** El AP y la web tienen que salir siempre, haya o no red raíz. Un cambio en el backend que dependa de la subida rompe la red de configuración y deja la placa inalcanzable.