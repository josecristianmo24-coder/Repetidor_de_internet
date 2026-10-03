# Despliegue a Orange Pi Zero 3 (Producción)

Este README explica cómo llevar la web UI (`web/`) a la Orange Pi y cómo
adaptar el panel del taller (`taller-web/`) a producción.

> El panel del taller es un **mock de diseño**: sirve datos falsos de `/api/status`
> desde un servidor Node. Sirve para probar la UI sin tocar la placa. La
> producción es el backend Go de `web/backend/` contra la placa real.

---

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
está en `HOST` dentro del script (hoy `jose@192.168.0.8`, DHCP — si cambia,
sobreescribir con `HOST=jose@<ip-nueva> ./web/desplegar.sh`). Editar siempre en
el repo, **nunca directo en la placa**.

---

## 3. Probar sin desplegar

El mock corre en la laptop y sirve el mismo `index.html` con datos inventados:

```bash
cd "/home/josecri-24/repetidor de internet/taller-web"
node servidor.mjs
# http://10.42.0.20:8090   ·   login: password "josecri.24"
```

El escenario se elige con `?esc=degradado|sin-subida|sin-dns|ap-caido|reloj`,
que es como se prueba cada estado sin tener que romper la red de verdad. Es lo
único que sirve para tocar la UI: **no subas `taller-web/` a la placa.**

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
| `estabilidad.snr` | dB | **No se mide**: queda en `null` |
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
tiene la IP del uplink** — esa dirección se la asigna el router por DHCP (hoy
`192.168.0.8`, antes `192.168.0.19`). La única red
desde la que se sigue viendo la web es la del punto de acceso, así que el panel
tiene que decir por dónde entrar antes de explicar nada más.

- `direcciones[]`: direcciones por las que el servidor responde **en este
  instante**. Sin uplink solo aparece la del AP (`10.42.0.1`); associates al
  router, aparecen las dos.
- `motivo`: un solo valor, el del primer caso que se cumple, en orden
  `ap_caido` → `sin_asociacion` → `sin_internet` → `sin_dns` → `ok`. El orden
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
la tasa. Mejor una tarjeta con tres números certaines que cuatro con uno
inventado.

### Reglas para adaptar el HTML

- **No romper los `id`.** El JS se apoya en ellos por nombre; si cambia uno, se
  rompe en silencio. El chequeo de `taller-web/` (`/tmp/opencode/tf2.mjs`) es
  lo que detecta eso: recorre el JS, saca cada `id` que pide y verifica que
  exista en el marcado.
- **`ap_calidad` ausente no debe romper la página.** Conviene que
  `pintaApCalidad` trate `d.ap_calidad` como opcional (hoy ya usa `q && q.consumo`
  en cada campo, así que aguanta, pero conviene una prueba explícita).
- **Todo comando nuevo va en la lista blanca** de `/api/comandos`, nunca texto
  libre. Un contador de bytes que se corre cada 5 s no es motivo para abrir un
  endpoint que acepte cadenas.
- **`/api/status` tarda ~0.7 s** y ahora haría además los pings de jitter. Si eso
  lo sube mucho, el jitter y el consumo de Better Place el consumo en su propio
  endpoint, para que el tablero no espere por el dato que menos urge.

---

## 5. Comprobar el despliegue

```bash
# ¿vivo el servicio?
systemctl is-active orangepi-webui

# ¿qué dice si algo se rompió?
journalctl -u orangepi-webui -n 40 --no-pager

# API, con sesión (IP del uplink: la asigna DHCP; ver al inicio)
IP=192.168.0.8
curl -i -c /tmp/ck.txt -X POST http://$IP:8080/api/login \
  -H 'Content-Type: application/json' -d '{"password":"tu clave"}'
curl -b /tmp/ck.txt http://$IP:8080/api/status | head -c 400
```

En la placa, `salud.web` debería quedar `ok` y la web abrir en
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

**Al guardar o borrar:** se reinicia `orangepi-repeter` en segundo plano y se responde `{"status":"aplicando"}`. El frontend sondea `/api/status`. La reasociación toca solo la interfaz de subida y su `wpa_supplicant`; **el AP y la web no se caen**.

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
`iw dev wlx000c43af05e7 link` debería salir `Not connected` mientras la web
sigue respondiendo en `10.42.0.1:8080` con `diagnostico.motivo = sin_asociacion`.

Para probar desde un cliente real, cambiar de modo reinicia la red 15–30 s, y
si la placa no vuelve a estar sana en ~2 min el backend hace rollback solo. Ese
rollback es la red de seguridad: si una versión nueva rompe el arranque, la
placa se recovers sola y el problema queda reducido a "el binario anterior
funcionaba".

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
- **No agregar modo puente.** No existe a propósito: ninguno de los tres drivers
  de la placa deja crear un bridge L2, y simularlo sería un señuelo que corta la
  red de quien se conecte. Ver `docs/05-hallazgos-y-problemas.md`.
- **No romper la cadena de arranque por niveles.** El AP y la web tienen que
  salir siempre, haya o no red raíz. Un cambio en el backend que dependa de la
  subida rompe la red de configuración y deja la placa inalcanzable.
