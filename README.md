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
- `wlx000c43af05e7` (USB, RT2800USB) → **uplink** (cliente del router)
- `wlan0` (integrada, XR829) → **AP** (punto de acceso local)

---

## Estado actual

| Componente | Estado |
|------------|--------|
| Placa | Orange Pi Zero 3, Allwinner H616, 4 GiB, aarch64 |
| Sistema | Armbian 26.5.1 `bookworm`, kernel 6.18.33-current-sunxi64 |
| Consola | `/dev/ttyS0` a 38400 8N1 (kernel dice 115200 pero getty va a 38400) |
| Acceso | usuario `jose`, con `sudo` sin clave |
| Red | Uplink en `192.168.0.8/24`, AP en `10.42.0.1/24` |
| Repetidor | Operativo (ver `docs/04-repetidor.md`) |
| Modos | `ssid_indep` hoy (AP `ARRIS-72F2 2DO PISO`); `mismo_ssid` disponible |
| Web UI | `http://192.168.0.19:8080` (LAN) / `http://10.42.0.1:8080` (AP), con clave |
| Arranque | Automático por niveles (ver sección Arranque por niveles) |
| Ubicación | Ajijic, Guadalajara, Jalisco → `America/Mexico_City`, regdom `MX` |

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

Si no estás logueado todavía, la entrada es `jose` + tu clave. Ver `docs/01-placa-y-consola.md`.

Para ver la consola en vivo, como `screen`:

```bash
sudo screen /dev/ttyUSB0 38400
```

**Ojo:** `screen` y el daemon no pueden usar el puerto a la vez. Si el daemon está corriendo, cerrá `screen` primero (o viceversa).

---

## Documentación

| Documento | Qué cubre |
|-----------|-----------|
| `docs/00-mapa-de-navegacion.md` | Mapa de navegación: dónde vive cada pieza, las 3 puertas de entrada y cómo ver la Orange |
| `docs/01-placa-y-consola.md` | Hardware, cableado del serial, cómo entrar y qué hacer si no entra |
| `docs/02-herramientas.md` | Los 4 scripts, cómo se relacionan y los bugs que se arreglaron |
| `docs/03-diagnostico.md` | Lo que se relevó en la placa y por qué el repetidor viejo no funcionaba |
| `docs/04-repetidor.md` | Topología, reparto y **estado final de los adaptadores**, los dos modos y el límite del roaming |
| `docs/05-hallazgos-y-problemas.md` | **Los problemas reales que aparecieron y cómo se resolvieron** |

El estado real de las piezas de la placa está en `docs/04-repetidor.md#servicio` y el contrato de la API en `/opt/orangepi-repeter/webui/backend/README-API.md`.

Todo lo que dice esta documentación está **verificado contra la placa**. Lo que no se pudo comprobar está marcado como tal.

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

- Si hay una red raíz alcanzable (la de casa, o cualquiera guardada en `redes.conf`), a los ~40 s la repite con NAT normal (web en `http://192.168.0.19:8080`).
- Si **no** hay ninguna, el AP de configuración sale igual (SSID del modo vigente, subred `10.42.0.1`), se entra a la web desde el AP (`http://10.42.0.1:8080`), se configura lo que haga falta, y al reiniciar con la subida presente queda todo armado. `wpa_supplicant` queda corriendo: si la red raíz aparece más tarde, la placa se asocia sola.

Los niveles los ejecutan los scripts `scripts/conectar-wifi.sh` (N2) y `scripts/iniciar-hotspot.sh` (N3), que en la placa están en `/opt/orangepi-repeter/scripts/` y se reflejan en este repo. Ver [hallazgo 17](docs/05-hallazgos-y-problemas.md#17-sin-red-raíz-la-cadena-de-arranque-cortaba-y-la-placa-quedaba-inalcanzable).

---

## Web UI

`http://192.168.0.19:8080` (y `http://10.42.0.1:8080` desde el AP, aunque no haya subida) — pide una clave antes de entrar. Backend en Go que solo lee estado y configuración; no ejecuta los scripts de red.

- **Estado**: tablero con comprobaciones reales (subida, internet, AP, DHCP, DNS, servicio, reloj), interfaces, señal y datos de la placa.
- **Modo y banda**: cambio entre `mismo_ssid` y `ssid_indep`, banda 5 GHz/2.4 GHz. Cada cambio reinicia la red 15–30 segundos. Si la placa no vuelve, hace rollback solo.
- **Consola**: barra fija abajo con los 33 comandos de **solo lectura** en lista blanca. Escribí parte del nombre y Enter; ↑↓ entre resultados; el historial anda con ↑. La salida es solo texto: no ejecuta nada arbitrario.
- **Clientes / Registro / Sistema**: tabla de asociados, log del servicio y mantenimiento (reiniciar servicio, apagar placa).

La autenticación es cookie `HttpOnly`/`SameSite`, sesión de 12 h en memoria, hash SHA-256 de la clave en `webauth.conf` y un limitador de 6 intentos por IP cada 10 minutos.

---

## Qué falta

Ya está probado el camino completo desde un **cliente real** (la notebook, y el lease del teléfono aparece en el AP), así que lo que estaba abierto se cerró:

- ✅ DNS desde el AP (bug de `port=0`, ver [hallazgo 12](docs/05-hallazgos-y-problemas.md#12-port0-en-dnsmasq-con-barras-y-sin-internet)).
- ✅ Notebook cambiando sola al repetidor de 5 GHz (se quitó el anclaje que la había dejado en el router, ver [hallazgo 13](docs/05-hallazgos-y-problemas.md#13-el-bssid-anclado-en-la-notebook-la-mandaba-a-la-red-lenta)).
- ✅ Latencia en 5 GHz: 34–38 ms contra el router en 114–281 ms.

Pendiente real, en orden:

1. **Prueba con un teléfono en el segundo piso.** La que da la última palabra sobre cobertura: si desde el segundo piso la 5 GHz llega, se queda; si no, se cambia a 2.4 GHz canal 11 desde la web. El AP en 5 GHz rinde más pero llega menos.
2. **Hoy está en `ssid_indep` (`ARRIS-72F2 2DO PISO`).** Se probó y se volvió varias veces de ida y vuelta con `mismo_ssid`: un nombre distinto obliga a escribir la clave **una vez por equipo** (un SSID nuevo no hereda el password guardado de otra red). Para "no digitar nada" y elegir por señal conviene una sola red (`mismo_ssid`); se sabe que se está en el repetidor cuando el equipo muestra **5 GHz** (el router es solo 2.4 GHz). La opción `ssid_indep` queda cargada y a un clic en la web por si se prefiere; el bug que perdió un SSID con espacios se corrigió ([hallazgo 16](docs/05-hallazgos-y-problemas.md#16-valores-con-espacios-en-modoconf-se-rompían-el-ap-salía-con-ssid-repeater)).
3. **Dejar todo el tiempo por niveles.** El [arranque por niveles](#arranque-por-niveles) ya está implementado y probado: con o sin red raíz, el AP y la web salen siempre. La prueba que falta es en el segundo piso (cobertura de la 5 GHz).

Por el arranque por niveles, **el cable TTL ya no es obligatorio para el día a día**: si la placa prende sin red raíz (por ejemplo, recién mudada a otro lugar), el AP de configuración sale igual y se arregla desde la web (`10.42.0.1:8080`). El serial queda como respaldo de emergencia si algo del hardware falla o si la web misma no levanta.

---

## Archivos

```
opi-serial.py    daemon: posee el puerto serie y graba todo lo que llega
opi-ctl.py       cliente del daemon (enviar, ver logs, estado)
opi-expect.py    Mandar comandos y esperar su resultado de verdad
opi.sh           atajo: ./opi.sh "uname -r"
opi-login.sh     login por turnos, probando usuario/clave
comandos.txt     notas personales
scripts/         espejo de conectar-wifi.sh e iniciar-hotspot.sh (deploy)
docs/            documentación
```

Los logs de la sesión viven en `/tmp/opencode/`:

| Archivo | Contenido |
|---------|-----------|
| `opi-serial.log` | todo lo recibido, crudo |
| `opi-serial.ts.log` | lo mismo, con hora por línea |
| `opi-serial.in` | FIFO de entrada (lo que se le manda a la placa) |
| `opi-daemon.err` | TX y errores del daemon |

---

## Refactor backend (actual)

El backend Go se ha modularizado en `internal/`:

```
web/backend/
├── main.go                    # Entry point (router + static files)
├── go.mod                     # module repetidor
├── internal/
│   ├── config/               # Lectura/escritura configs (KV, redes, modo)
│   ├── models/               # Estructuras de datos (JSON API)
│   ├── service/              # Lógica SO (iw, ip, systemctl, ping)
│   └── handlers/             # HTTP handlers modulares
│       ├── auth.go           # Login, sesión, rate-limit
│       ├── handlers.go       # Status, modo, modo-indep
│       ├── redes.go          # CRUD redes, escaneo
│       ├── terminal.go       # Terminal, comandos, logs, hardware
│       └── auth.go           # Sesiones, login, rate-limit
├── go.mod
└── repeter                    # Binario ARM64 compilado
```

Despliegue:
```bash
cd web
export SSHPASS='clave_ssh'
./desplegar.sh          # Compila ARM64 + sube + reinicia
./desplegar.sh solo     # Solo sube binario ya compilado
```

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
- **No agregar modo puente.** No existe a propósito: ninguno de los tres drivers de la placa deja crear un bridge L2, y simularlo sería un señuelo que corta la red de quien se conecte. Ver `docs/05-hallazgos-y-problemas.md`.
- **No romper la cadena de arranque por niveles.** El AP y la web tienen que salir siempre, haya o no red raíz. Un cambio en el backend que dependa de la subida rompe la red de configuración y deja la placa inalcanzable.