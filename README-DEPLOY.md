# Despliegue a Orange Pi Zero 3 (Producción)

Este README explica cómo llevar la web UI (`web/`) a la Orange Pi y cómo
adaptar el panel del taller (`taller-web/`) a producción.

> El panel del taller es un **mock de diseño**: sirve datos falsos de `/api/status`
> desde un servidor Node. Sirve para probar la UI sin tocar la placa. La
> producción es el backend Go de `web/backend/` contra la placa real.

---

> Convención de evidencia y regla de gestión "solo serie, no WiFi del AP": ver `docs/07-protocolo-serial-y-evidencias.md`.

> El uplink lo gestiona solo `salud-uplink.sh`; `netwatch` no relanza wpa (hallazgo 29). [E: 300/300 pings, 0% pérdida, 2026-12-03 18:03 | vigente mientras no cambie la supervisión]

> `redes.conf` no debe contener el SSID del AP propio: el dongle lo elegiría por señal y se "desconectaría del router" (hallazgo 30). [E: 2026-12-03 20:53 | vigente]

> Cooldowns del watchdog: 120 s crítico / 60 s de chequeo (revertidos el 2026-12-04). [E: checksums `7a53c…`/`2be38…`, serie | vigente hasta nuevo cambio]

## 1. Estructura en la placa

| Ruta en la placa | Qué es |
| --- | --- |
| `/opt/orangepi-repeter/webui/frontend/` | Todo el frontend: `index.html`, `styles.css` y los módulos `app.js api.js ui.js dial.js network.js redes.js`, servidos desde `/static/` |
| `/opt/orangepi-repeter/webui/frontend/repeter` | Copia del binario: se sirve como `/static/repeter` (canal de recuperación si backend y SSH no responden) |
| `/opt/orangepi-repeter/webui/backend/repeter` | Binario aarch64 que corre (servicio `orangepi-webui`) |
| `/opt/orangepi-repeter/webui/backend/{main.go,go.mod,internal/}` | Fuente de la API (permite compilar en la propia placa) |
| `/opt/orangepi-repeter/webui/backend/README-API.md` | Contrato de la API |
| `/opt/orangepi-repeter/configs/webauth.conf` | Hash SHA-256 de la clave (permisos `600`) |
| `/opt/orangepi-repeter/configs/modo.conf` | Modo y banda actuales |
| `/opt/orangepi-repeter/configs/hostapd.conf` | Config del AP (la genera el script) |
| `/opt/orangepi-repeter/configs/dnsmasq.conf` | DHCP + DNS del AP (la genera el script) |
| `/opt/orangepi-repeter/configs/redes.conf` | Redes del router (`SSID|CLAVE|BSSID`). La web la gestiona; los respaldos son `redes.conf.bak-<sello>` |

El servicio es `orangepi-webui.service` y escucha en `:8080`. Corre como root
porque ejecuta `iw`, `iptables`, `systemctl` y compañía.

---

## 2. Desplegar

`web/desplegar.sh` compila el backend, respalda lo que hay en la placa, sube
los archivos (con `rsync`) y reinicia el servicio.

```bash
export SSHPASS='tu clave de ssh'      # si no la tenés en el entorno
cd "/home/josecri-24/repetidor de internet"

# antes de desplegar, si se tocó el frontend o el backend:
node taller-web/verificar.mjs                     # 81 comprobaciones contra el mock
(cd web/backend && go vet ./... && go test ./...)  # backend

./web/desplegar.sh                    # compila en la lap (arm64) y sube todo
./web/desplegar.sh solo               # sube sin recompilar (usa backend/repeter ya compilado)
./web/desplegar.sh placa              # compila EN la placa con su propio Go
```

Qué hace, en orden:

1. Compila `backend/` con `GOOS=linux GOARCH=arm64 CGO_ENABLED=0` (o usa Go de
   la placa en el modo `placa`, que además corre `go vet` allí).
2. Crea `/opt/orangepi-repeter/backup-deploy-AAAAMMDD-HHMMSS/` con copia
   completa de `frontend/` y `backend/` tal como están en ese momento.
3. Sube frontend y backend (fuente incluida) a `/tmp/` con `rsync --delete`.
4. Instala con permisos, copia el binario a `backend/repeter` **y** a
   `frontend/repeter`, y corre `systemctl restart orangepi-webui`.

Requisitos: `go` (salvo en modo `solo`), `rsync` y `sshpass`. La IP de la placa
está en `HOST` dentro del script; el valor por defecto del script
(`jose@192.168.0.8`) puede estar desactualizado porque la IP es DHCP [E: `ip -br addr` por serie, 2026-12-03 17:06 → `192.168.0.4` | vigente hasta próximo DHCP]: verificar y sobreescribir con `HOST=jose@<ip-nueva> ./web/desplegar.sh`. Editar siempre en el repo, **nunca directo en la placa**.

---

## 3. Probar sin desplegar

El mock corre en la laptop, sirve `web/frontend/` (el mismo frontend que va a
la placa) y responde la API con datos inventados:

```bash
node taller-web/servidor.mjs
# http://localhost:8090   ·   login: password "josecri.24"
```

El escenario se elige con `?esc=degradado|sin-subida|sin-dns|ap-caido|sin-servicio|reloj`,
que es como se prueba cada estado sin tener que romper la red de verdad. Es lo
único que sirve para tocar la UI: **no subas `taller-web/` a la placa** (no hay
nada que subir: solo están el mock y sus pruebas).

---

## 4. Llevar el diseño del taller a producción

El `index.html` del taller ya habla con la API real: los mismos nombres de
endpoint, los mismos `id` y el mismo `/api/status`. Los datos que faltaban ya
están resueltos en `main.go`; lo que sigue es la referencia de qué campo sale de
dónde y qué se decidió no medir.

### `ap_calidad` y `diagnostico`: resueltos

`/api/status` ya devuelve `ap_calidad` y `diagnostico`, ambos poblados en la
placa. `pintaApCalidad` y `pintaRecuperacion` los tratan como opcionales, así que
un backend viejo no rompe la página. La tabla siguiente queda como referencia de
procedencia, no como trabajo pendiente:

| Campo | Unidad | De dónde sale realmente |
| --- | --- | --- |
| `consumo.gb_h` | GB/hora | **No existe.** Requiere contador de bytes. Ver más abajo. |
| `consumo.gb_total` | GB | idem |
| `consumo.horas` | h | idem |
| `consumo.actividad[]` | GB/hora por tipo | idem |
| `consumo.dispositivos[]` | GB total + GB/hora por equipo | idem |
| `velocidad.bajada` | Mbit/s | `iw dev $ifSubida link` (`rx bitrate`, es la tasa negociada, no el throughput real) |
| `velocidad.subida` | Mbit/s | igual (`tx bitrate`) |
| `velocidad.latencia_ms` | ms | Ya existe: `salud.latencia_ms` |
| `velocidad.jitter_ms` | ms | misma micro-muestra de pings que `salud.latencia_ms` |
| `velocidad.negociada` | texto | `iw dev $ifSubida link` |
| `estabilidad.rssi` | dBm | `uplink.senal` |
| `estabilidad.snr` | dB | **No se mide**: queda en `null`; por eso la tarjeta de Estabilidad usa el RSSI como cifra grande y el SNR va como fila «No medible» |
| `estabilidad.jitter_ms` | ms | misma muestra que arriba |
| `estabilidad.perdida_pct` | % | porcentaje de loss de la misma muestra de pings |
| `capacidad.clientes` | n | `len(clientes)` |
| `capacidad.max` | n | `hostapd.conf max_num_sta`; si no está, el tope por defecto (2007) |
| `capacidad.por_usuario_mbps` | Mbit/s | `bajada / clientes` |
| `capacidad.ctrl` | texto | fijo: `airtime fairness` |

Regla del dato no medible, igual que en el resto del panel: `null` o lista
vacía, **nunca** un cero, porque "0" se lee como "no se está usando nada" cuando
en realidad no se pudo medir. Por eso `consumo` y `snr` salen vacíos a propósito.

### `diagnostico`: la web como puerta de entrada

Es lo que hace que la web sirva de algo cuando algo no anda. El caso real: la
placa se avería, la laptop está en la red del router, y **sin uplink la placa no
tiene la IP del uplink** — esa dirección se la asigna el router por DHCP [E: `ip -br addr` por serie, 2026-12-03 17:06 → `192.168.0.4` | vigente hasta próximo DHCP]; históricas `.8`, `.19`, `.20`. La única red
desde la que se sigue viendo la web es la del punto de acceso, así que el panel
tiene que decir por dónde entrar antes de explicar nada más.

- `direcciones[]`: direcciones por las que el servidor responde **en este
  instante**. Sin uplink solo aparece la del AP (`10.42.0.1`); con la placa
  asociada al router, aparecen las dos.
- `motivo`: un solo valor, el del primer caso que se cumple, en orden
  `ap_caido` → `sin_asociacion` → `sin_internet` → `servicio_detenido` →
  `sin_dns` → `ok`. El orden
  importa: si no hay salida a Internet, da igual que el DNS también falle.
- `pasos[]`: de lo más barato a lo que requiere desmontar.

Todo esto vive en el backend, no en el navegador. Si el JS decidiera el motivo,
habría dos verdades que se contradicen en cuanto una cambia.

Los cortes de color están en el frontend (`AP_CORTES` en `index.html`), no en
el backend. El backend solo manda el número; el umbral es cosa de la UI.

### El consumo de datos es el problema difícil

No hay ningún contador de bytes en la placa hoy. Las opciones, de menos a más
fiable:

1. **`nftables`/`iptables` con contadores por IP.** Es lo más directo: una
   regla `COUNT` en la cadena `FORWARD` con una marca por IP cliente, y se leen
   los bytes de la regla. Se integra con el NAT que ya existe, no agrega otro
   mecanismo. Hay que convertir bytes acumulados en GB/hora, así que hace
   falta guardar el valor anterior con su timestamp y derivar la tasa.
2. **`tc` con un filtro por IP.** Más fino (permite separar subida y bajada),
   pero más invasivo.
3. **Contadores de la interfaz.** `ip -s link show wlan0` da el total de la
   placa, **no por equipo**, así que no alcanza para la lista por dispositivo.
4. **`nethogs`.** Es lo más directo de leer, pero es un muestreador: promedia el uso
   durante una ventana y no guarda histórico, así que no sirve para calcular GB.

La verdad de fondo: **distinguir "Netflix HD" de "Videollamada HD" o
"Navegación" es imposible con contadores de bytes.** Eso requiere inspección de
tráfico (nDPI, QoS con categorías) que la placa no tiene. Si el backend solo
puede contar bytes por IP, la lista por tipo de actividad tiene que desaparecer
o quedar como una estimación declarada como tal, porque un contador por IP
sabe cuánto pasó, no qué era.

Consecuencia para la UI: si `consumo.actividad` no se puede llenar con verdad,
conviene sacar esa lista de la tarjeta y dejar solo el total, el por equipo y
la tasa. Mejor una tarjeta con tres números ciertos que cuatro con uno
inventado.

> [E: revisión directa del texto 2026-12-03 | D-038 cerrada: ya no aparece "certaines" ni la frase fusionada]

### Reglas para adaptar el HTML

- **No romper los `id`.** El JS se apoya en ellos por nombre; si cambia uno, se
  rompe en silencio. `node taller-web/verificar.mjs` es lo que detecta eso:
  importa los módulos contra un DOM simulado y falla si el JS pide un `id` que
  no está en el marcado; además recorre el flujo completo (login, pintado,
  navegación, consola y redes) contra el mock.
- **`ap_calidad` ausente no debe romper la página.** Conviene que
  `pintaApCalidad` trate `d.ap_calidad` como opcional (ya usa `q && q.consumo` según revisión 2026-12-03
  en cada campo, así que aguanta, pero conviene una prueba explícita).
- **Todo comando nuevo va en la lista blanca** de `/api/comandos`, nunca texto
  libre. Un contador de bytes que se corre cada 5 s no es motivo para abrir un
  endpoint que acepte cadenas.
- **`/api/status` tarda ~1.4 s** (medido el 23-oct-2026 tras el fix del
  [hallazgo 19](docs/05-hallazgos-y-problemas.md); antes de corregir la
  interfaz de subida llegaba a ~18 s). Si eso sube mucho, mover los pings de
  jitter y el consumo a endpoints propios, para que el tablero no espere por
  el dato que menos urge.

---

## 5. Comprobar el despliegue

```bash
# ¿vivo el servicio?
systemctl is-active orangepi-webui

# ¿qué dice si algo se rompió?
journalctl -u orangepi-webui -n 40 --no-pager

# API, con sesión (IP del uplink: la asigna DHCP; ver al inicio)
IP=<ip-uplink>   # última medición 192.168.0.4 (2026-12-03, serie)
curl -i -c /tmp/ck.txt -X POST http://$IP:8080/api/login \
  -H 'Content-Type: application/json' -d '{"password":"tu clave"}'
curl -b /tmp/ck.txt http://$IP:8080/api/status | head -c 400
```

En la placa, `salud.web` debería quedar `ok` y `salud.servicio` `active` (si
no, el panel de arriba ya no dice «Todo correcto»: pasa a
`servicio_detenido` con sus pasos). La web abre en
`http://<ip-uplink>:8080`, o en `http://10.42.0.1:8080` desde el AP cuando no
hay subida.

### Redes del router: nueva UI

El despliegue añade tres rutas a la API y una tabla completa en **Sistema → Redes del router**:

| Método | Ruta | Qué hace |
| --- | --- | --- |
| `GET` | `/api/redes` | Lista con `indice`, `ssid`, `bssid`, `activa`, `clave: "oculta"` |
| `POST` | `/api/redes` | Agrega una red, o reemplaza la clave si el SSID ya existía |
| `POST` | `/api/redes/borrar?indice=N` | Quita la fila `N` |
| `GET` | `/api/escanear` | Redes visibles, orden: en uso → de más señal a menos |

Validación (replicada en el mock para no ensayar casos que la placa rechaza):

| Campo | Regla |
| --- | --- |
| SSID | 1–32, sin `"` `\` `|` ni saltos |
| Clave | 8–63, sin `"` `\` ni saltos |
| BSSID | opcional; solo `aa:bb:cc:dd:ee:ff` |

El archivo `redes.conf` queda en `600` (contiene claves en claro). Antes de escribir se deja `redes.conf.bak-<sello>` y se conservan los 5 más recientes. La escritura es atómica (`.tmp` + `rename`).

**Al guardar o borrar:** se reinicia `orangepi-repeter` en segundo plano y se responde `{"status":"aplicando"}`. El frontend sondea `/api/status`. El reinicio reasocia el uplink con `wpa_supplicant` y además vuelve a lanzar `hostapd`/`dnsmasq` (`iniciar-hotspot.sh` los mata antes de relanzarlos): **el AP se cae 15–30 segundos; la web (que es otro servicio) no se cae**.

### Comprobar que la web es la primera puerta

La web tiene que servir aunque el repetidor esté caído, porque es la única forma
de enterarse. Los dos servicios son independientes, así que esto se comprueba sin
tirar nada:

```bash
# El backend no debe depender del repetidor: nada de Requires=orangepi-repeter
systemctl show orangepi-webui -p After -p Requires
# esperado: After=network.target...  y Requires=system.slice sysinit.target -.mount

# Los dos tienen que estar habilitados, o después de un reinicio no hay web
systemctl is-enabled orangepi-webui orangepi-repeter

# Con el servicio del repetidor parado, la web sigue respondiendo
sudo systemctl stop orangepi-repeter
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/
sudo systemctl start orangepi-repeter
```

Para probar el caso sin uplink de verdad (asociación caída) hay que reiniciar el
servicio del repetidor **desde el cable serie**: cortar la wifi de la placa por
SSH deja sin red la sesión que la está cortando, que es el mismo problema que se
quiere diagnosticar. Con `/dev/ttyUSB0` presente se puede, y una vez adentro
`iw dev wlxc83a35ae2b24 link` debería decir `Connected to ...` mientras la web
sigue respondiendo en `10.42.0.1:8080`. Con el fix del
[hallazgo 19](docs/05-hallazgos-y-problemas.md#19-el-backend-web-sigue-hablando-con-la-interfaz-antigua-del-uplink)
(desplegado el 23-oct-2026) la web informa bien: si la asociación cae de
verdad, `diagnostico.motivo` pasa a `sin_asociacion`.

Para probar desde un cliente real, cambiar de modo reinicia el servicio de red
15–30 s (se caen subida y AP, la web sigue arriba). **No hay rollback
automático**: lo que protege son los respaldos manuales de `desplegar.sh`
(ver §6).

---

## 6. Rollback

`desplegar.sh` deja un respaldo completo (`frontend/` y `backend/`) por
despliegue. Para volver atrás:

```bash
B=/opt/orangepi-repeter/backup-deploy-AAAAMMDD-HHMMSS   # el que quieras
sudo rsync -a --delete $B/frontend/ /opt/orangepi-repeter/webui/frontend/
sudo rsync -a --delete $B/backend/  /opt/orangepi-repeter/webui/backend/
sudo systemctl restart orangepi-webui
```

Si el binario nuevo ni siquiera arranca, hay un último canal: la copia
`frontend/repeter` se sirve como `http://<ip>:8080/static/repeter`, así que el
binario anterior se puede bajar desde la web y reinstalar sin SSH:

```bash
# desde la red del AP (la única que responde si el backend cayó con la subida):
curl -o repeter http://10.42.0.1:8080/static/repeter
```

Si ni el backend ni el cable serial responden, el cable TTL es el acceso de
emergencia. Ver `docs/00-mapa-de-navegacion.md`.

---

## 7. Lo que no hay que tocar

- **No editar en la placa.** Todo cambio entra por el repo y `desplegar.sh`.
  Editar arriba se pierde en el siguiente despliegue, porque el respaldo se
  hace de la versión que ya tenés (incluido el edit).
- **No exponer `:8080` fuera de la LAN.** La red del AP es HTTP y abierta a
  quien se conecte, y la cookie no lleva `Secure` a propósito.
- **No agregar modo puente.** No existe a propósito: el WiFi interno (Unisoc)
  y el RT3070 rechazan crear un bridge L2 (`Device does not allow enslaving
  to a bridge.`); el AIC8800D80 nunca se probó en bridge, y simularlo sería
  un señuelo que corta la red de quien se conecte. Ver
  `docs/05-hallazgos-y-problemas.md`.
- **No romper la cadena de arranque por niveles.** El AP y la web tienen que
  salir siempre, haya o no red raíz. Un cambio en el backend que dependa de la
  subida rompe la red de configuración y deja la placa inalcanzable.

---

## 8. Flujo GitHub → placa

El repo es la fuente de verdad. Se edita en la laptop o en GitHub, se hace
commit/push, y la placa aplica **solo cuando se decide**:

```bash
# en la laptop
git add -A && git commit -m "..." && git push

# en la placa (por serie o SSH)
sudo /opt/orangepi-repeter/scripts/actualizar-desde-github.sh check
sudo /opt/orangepi-repeter/scripts/actualizar-desde-github.sh apply
```

- Clon en la placa: `/home/jose/Repetidor_de_internet`.
- Credenciales de Git en la placa: `/home/jose/.git-credentials` (modo 600,
  **fuera del repo**).
- `check` solo hace `git pull` y reporta la versión; no toca servicios.
- `apply` respalda `/opt/orangepi-repeter` en `backups/actualiza-<fecha>/`,
  sincroniza `scripts/` y `webui/`, compila el backend en la placa y reinicia
  `orangepi-repeter` y `orangepi-webui`. **No toca `configs/`** (redes,
  modo, hostapd, webauth).
