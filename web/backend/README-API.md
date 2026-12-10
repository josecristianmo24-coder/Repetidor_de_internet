# OpenCode Repetidor — API

Servidor web en Go que corre en `:8080` como `orangepi-webui.service`. Sirve la
web UI (`frontend/`) y una API REST para ver estado y aplicar configuración.

Compilado en el repo y subido con `web/desplegar.sh` (arm64):

```bash
cd web/backend && GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o repeter .
# o directamente en la placa:  ./web/desplegar.sh placa
```

Ejecutar: `systemctl restart orangepi-webui` (corre como root, porque ejecuta
`iw`, `iptables`, `systemctl`, etc.).

---

## Arquitectura

```
web/backend/
├── main.go              # Arranque: monta el mux, rutas y /static/; nada de lógica
├── go.mod               # module repetidor (go 1.21)
└── internal/
    ├── auth/            # Sesiones (cookie HttpOnly), hash SHA-256 de webauth.conf,
    │                    # rate-limit de login, middleware RequiereAuth
    ├── config/          # Lectura/escritura de modo.conf, redes.conf,
    │                    # independiente.conf (con respaldo y escritura atómica)
    ├── models/          # Structs del contrato JSON (referencia; el servicio hoy
    │                    # responde con mapas, verificar contra este archivo)
    ├── service/         # Lógica de sistema: iw/ip/systemctl/ping, Estado(),
    │                    # Diagnostico(), APCalidad(), Run() con timeout
    └── handlers/        # HTTP por tema:
        ├── handlers.go    #   /api/status, /api/modo, /api/modo-indep
        ├── redes.go       #   /api/redes (alta/baja), /api/escanear
        ├── terminal.go    #   /api/comandos, /api/comando, /api/logs,
        │                  #   /api/hardware, /api/reiniciar, índice /
        └── auth.go        #   /api/login, /api/logout, /api/session
```

Reglas del diseño:

- **`main.go` solo enruta.** Toda lógica vive en `internal/`; el middleware de
  autenticación se aplica ruta por ruta en `main.go`.
- **Método HTTP validado.** Las rutas con GET y POST usan `porMetodo(...)`;
  cualquier otro método responde `405`. `/api/comando` y `/api/reiniciar` son
  POST-only (un GET accidental no debe ejecutar nada).
- **El backend nunca ejecuta los scripts de red.** Solo lee estado, aplica
  configuraciones de archivo y reinicia servicios puntuales; N2/N3 son de los
  scripts en `/opt/orangepi-repeter/scripts/`.
- **Compilar en la placa es válido**: `desplegar.sh placa` sube el fuente
  (`main.go`, `go.mod`, `internal/`) y compila allí con Go 1.27
  (ver `docs/06-mantenimiento-del-sistema.md`).

---

## Autenticación

Todo endpoint salvo `/api/login`, `/api/logout`, `/api/session` y el HTML
devuelve `401` sin sesión activa.

| Método | Ruta | Descripción |
| --- | --- | --- |
| `POST` | `/api/login` | Body `{"password":"..."}`. Validado contra el SHA-256 de `configs/webauth.conf`. 6 intentos por IP en 10 minutos. |
| `POST` | `/api/logout` | Invalida la sesión. |
| `GET` | `/api/session` | `{"autenticado":true|false}`. Para decidir en el arranque del frontend. |

Sesión de 12 h en memoria (se pierde al reiniciar el proceso), cookie
`HttpOnly`, `SameSite=Lax`, sin `Secure` porque la red del AP es HTTP.

## Estado

| Método | Ruta | Descripción |
| --- | --- | --- |
| `GET` | `/api/status` | Todo lo del repetidor en un solo objeto. De base ~1.4 s (medido el 23-oct-2026; con el bug del hallazgo 19 llegaba a ~18 s); agrega los pings de latencia/jitter/pérdida cuando hay salida a Internet. |

`/api/status` devuelve:

```json
{
  "uplink":   {"ssid":"ARRIS-72F2","bssid":"38:4c:90:d3:72:f0","senal":"-65 dBm","canal":6,"frecuencia":"2437 MHz","ip":"192.168.0.20/24","gateway":"192.168.0.1"},
  "ap":       {"ssid":"ARRIS-72F2 2DO PISO","bssid":"94:23:72:0f:22:62","banda":"5 GHz","canal":36,"frecuencia":"5180 MHz","ip":"10.42.0.1/24","seguridad":"WPA2/PSK"},
  "modo":     "ssid_indep",
  "banda":    "5g",
  "subred_clientes": "10.42.0.0/24",
  "clientes": [{"mac":"c8:94:02:32:5f:a7","ip":"10.42.0.20","host":"...","senal":"-44","rx":"...","tx":"...","conectado":"..."}],
  "salud":    {"uplink":true,"internet":true,"ap":true,"dnsmasq":true,"dhcp":true,"dns":true,"nat":"1","servicio":"active","reloj_ok":true,"reloj_estado":"ok","hora":"...","puente":"...","latencia_ms":37,"web":"ok"},
  "ap_calidad": {
    "consumo":     {"gb_h":null,"actividad":[],"dispositivos":[]},
    "velocidad":   {"bajada":72.2,"subida":72.2,"jitter_ms":3,"negociada":"72.2 Mbit/s"},
    "estabilidad": {"snr":null,"rssi":-65,"jitter_ms":3,"perdida_pct":0},
    "capacidad":   {"clientes":3,"max":2007,"por_usuario_mbps":24.1,"ctrl":"airtime fairness"}
  },
  "diagnostico": {
    "ok": false,
    "motivo": "sin_asociacion",
    "titulo": "No hay señal del router",
    "detalle": "La placa está encendida y su red wifi funciona, pero no encuentra ninguna red del router a la que conectarse. Se intentará de nuevo cada 15 segundos.",
    "direcciones": [{"url":"http://10.42.0.1:8080","nota":"Desde la red del punto de acceso «ARRIS-72F2 2DO PISO»"}],
    "pasos": ["...","..."]
  },
  "sistema":  {"uptime":"...","cpu":"...","ram":"...","temp":"...","disco":"...","kernel":"...","uptime_s":"..."}
}
```

`salud.dns` y `salud.dhcp` preguntan a los sockets (`ss -lun | grep ':53 '`),
**no** solo si `dnsmasq` está vivo. Esto se agregó porque dnsmasq corría con
`port=0`: el proceso vivía y el DNS no existía.

`salud.servicio` es la salida de `systemctl is-active` sin interpretar:
`active`, `activating`, `deactivating`, `inactive`, `failed` o `not-found` (y
cadena vacía si el comando no respondió). El navegador la traduce a una frase
por estado —nunca muestra el token tal cual—; como avería solo cuentan
`inactive`, `failed` y `not-found`, que además hacen que
`diagnostico.motivo` sea `servicio_detenido`. Los estados transitorios
(`activating`, `deactivating`) no son avería: saltarían cada vez que se aplica
un cambio.

### `diagnostico`: la web como puerta de entrada

Bloque que se agregó para que la web sirva de diagnóstico cuando algo no anda,
que es el caso de uso real: la placa se avería, la laptop está en la red del
router, y sin uplink la placa **pierde la IP del uplink** (se la da el router
por DHCP; cambia en cada reinicio: el 22-oct-2026 era `192.168.0.20`,
antes `192.168.0.8` y `192.168.0.19`). La única red desde la que se
sigue viendo la web es la del
punto de acceso, así que el panel tiene que decir por dónde entrar antes de
explicar nada más.

- `direcciones[]` son las direcciones **por las que el servidor responde en este
  instante**, cada una con la red desde la que se llega. Sin uplink solo
  aparece la del AP; con la placa asociada al router aparecen las dos.
- `motivo` es un solo valor, el del primer caso que se cumple, en este orden:
  `ap_caido` → `sin_asociacion` → `sin_internet` → `servicio_detenido` →
  `sin_dns` → `ok`. El orden
  importa: si no hay salida a Internet da igual que el DNS también falle, y al
  revés tampoco.
- `pasos[]` van de lo más barato a lo que requiere desmontar. En `ap_caido` la
  lista se puede quedar sin direcciones: si no hay ninguna, la web no es
  alcanzable y el texto sirve para quien la tiene abierta por otra vía.
- Misma regla del dato no medible: si no se puede afirmar la causa, se dice el
  síntoma y se ofrecen las comprobaciones en orden, no un diagnóstico inventado.

### Regla de `ap_calidad`

Regla del dato no medible: `null` (o lista vacía), **nunca** un cero, porque
"0" se lee como "no se está usando nada" cuando en realidad no se pudo medir.

- `salud.latencia_ms` es la media de 3 pings (200 ms de separación) al salto de
  salida a Internet. Sin salida manda `-1`: el frontend muestra "—".
- `velocidad.bajada`/`subida` y `negociada` provienen de `iw dev $ifSubida link`
  (`rx bitrate`/`tx bitrate`). Es la **tasa negociada** del enlace al router,
  no el caudal real que atraviesa el repetidor. `jitter_ms` y
  `estabilidad.perdida_pct` salen de la misma micro-muestra de pings.
- `consumo` no se mide hoy: **no hay contador de bytes por equipo** en la placa
  y un muestreador de red no distingue qué es cada tráfico. Se manda vacío a
  propósito (las fichas muestran "—"/"Sin datos"), nunca una estimación.
- `capacidad.max` sale de `hostapd.conf max_num_sta`; si no está configurado es
  el tope por defecto de hostapd (2007). `por_usuario_mbps` reparte la tasa
  negociada de bajada entre los clientes conectados.

### `reloj_estado`: un reloj que no se pudo comprobar no es un reloj malo

`salud.reloj_estado` es `"ok"`, `"desfasado"` o `"sin_referencia"`, y
`reloj_ok` es `true`, `false` o **`null`** respectivamente.

La comparación del reloj necesita Internet: se pide una cabecera `Date` a
`http://1.1.1.1`. Sin uplink no hay referencia, y la comprobación antes devolvía
`false` a secas. El resultado en pantalla era "Reloj del sistema: Incorrecto —
Sin sincronizar (difiere en menos de 1 min)": un aviso que se contradice solo, y
que salía **en plena avería y con el reloj perfectamente en hora**, metiendo ruido
justo en la página que sirve para averiguar la avería.

Es la misma regla del dato no medible que en `ap_calidad`: no comprobable no es
falso. Con `sin_referencia` el frontend pinta el badge neutro "No comprobado",
explica que no se pudo comprobar sin Internet y **no** lo cuenta entre las
incidencias. `reloj_ok: null` es lo que permite distinguirlo, porque un `false`
no distinguiría "el reloj está mal" de "no pude mirarlo".

## Configuración de modo

| Método | Ruta | Descripción |
| --- | --- | --- |
| `GET` | `/api/modo` | Configuración y opciones posibles. |
| `POST` | `/api/modo-indep` | Cambia SSID/clave del modo independiente. Body `{"ssid":"...","pass":"..."}`. `pass` vacio mantiene la clave ya guardada (solo cambia el SSID). La clave no se expone nunca en `GET`. |
| `POST` | `/api/modo` | Aplica modo, banda, canal, uplink y salida AP. Body `{"modo":"mismo_ssid|ssid_indep","banda":"5g|24g","canal":"36","uplink_tipo":"usb|ethernet","uplink_usb_if":"auto|wlx...","salida_ap":"wifi|wifi_eth|eth"}`. `canal` vacío u omitido conserva el actual si sirve para la banda nueva; si no, usa el default de la banda. |

`GET /api/modo` devuelve:

```json
{
  "modo":"mismo_ssid","banda":"5g","canal":"36",
  "canales":{"5g":["36","40","44","48","149","153","157","161","165"],"24g":["1","6","11"]},
  "uplink_tipo":"usb","uplink_usb_if":"auto","salida_ap":"wifi",
  "eth":{"interfaz":"end0","carrier":false,"operstate":"down","ip":""},
  "usb_adaptadores":[{"interfaz":"wlxc83a35ae2b24","estado":"up","ip":"192.168.0.19/24"}],
  "modos":[{"id":"mismo_ssid","nombre":"...","desc":"..."},{"id":"ssid_indep","nombre":"...","desc":"..."}],
  "bandas":[{"id":"5g","nombre":"..."},{"id":"24g","nombre":"..."}],
  "ssid_indep":"Repeater","pass_indep_cargada":true,
  "subnet":"10.42.0.0/24","rango_dhcp":"10.42.0.10-10.42.0.254",
  "aviso_puente":"..."
}
```

Canales válidos (lista blanca de `config.CanalesPorBanda`, la misma que aplica
`iniciar-hotspot.sh`):

- `24g`: `1`, `6`, `11` (los tres que no se solapan; default `11`).
- `5g`: `36`, `40`, `44`, `48`, `149`, `153`, `157`, `161`, `165` (medidos en
  `wlan0` con `iw list` el 2026-12-09: habilitados y **sin** DFS; default `36`).
  Los canales DFS (`52–64`, `100–144`) se rechazan: hostapd falla con ellos en el
  driver Unisoc.

`POST /api/modo`:

- Aplica en segundo plano con reinicio del servicio: se caen la subida y el AP
  (~15–30 s); la web (otro servicio) sigue arriba. No hay rollback automático.
- Devuelve `{"status":"aplicando","modo":...,"banda":...,"canal":...}` con
  `anterior`, o `{"status":"sin_cambios"}` si modo, banda y canal ya eran esos.
- Rechaza modos que no existen (`misma_ip`, `bridge`, `puente`) con `400`.
  El modo puente **no existe a propósito**: en esta placa ningún driver wifi
  disponible permite crear un bridge L2 (`Device does not allow enslaving to a
  bridge.`), y simularlo sería un señuelo que corta la red de quien se conecte.
- Rechaza bandas inexistentes (`6g`) con `400`.
- Rechaza canales no numéricos, de otra banda, deshabilitados o DFS con `400`
  (el error incluye la lista válida de la banda).

Uplink y salida AP (`uplink_tipo`, `uplink_usb_if`, `salida_ap`):

- `uplink_tipo`: `usb` (default) o `ethernet`. Con `ethernet`, la subida es
  `end0` y `salida_ap` **debe** ser `wifi`: el único puerto Ethernet no puede
  ser entrada y AP a la vez (`400` en cualquier otra combinación).
- `uplink_usb_if`: `auto` (default) o un dongle `wlx` + 12 hex. Otro valor da
  `400`.
- `salida_ap`: `wifi` (default), `wifi_eth` (AP Wi-Fi en `wlan0` +
  AP cableado en `end0` con `10.42.1.1/24`) o `eth` (solo AP cableado, sin
  `hostapd`). Valor desconocido da `400`.
- `eth` y `usb_adaptadores` en el GET son lecturas en vivo: cable
  (`carrier`) e IPv4 de `end0`, y los dongles USB presentes. El AIC tarda en
  enumerar al arrancar, así que la lista puede venir vacía.
- En `/api/status`, `uplink.medio` es `usb` o `ethernet`; con cable,
  `salud.uplink` se decide por `carrier` + IPv4, no por SSID.

## Terminal de solo lectura

| Método | Ruta | Descripción |
| --- | --- | --- |
| `GET` | `/api/comandos` | Catálogo: `{"grupos":[{"grupo":"...","comandos":[{ID,nombre,desc,grupo}]}]}`. 33 comandos. |
| `POST` | `/api/comando` | Ejecuta un comando **de la lista blanca, nunca texto libre**. Body `{"id":"nat"}`. Devuelve `{ID,nombre,cmd,salida,ms}`. |

Ningún comando acepta argumentos del cliente y ninguno modifica configuración:
son diagnósticos (`iw`, `ss`, `nft`/iptables, `hostapd_cli`, lectura de logs,
etc.). Hay un endpoint aparte para mantenimiento:

| Método | Ruta | Descripción |
| --- | --- | --- |
| `POST` | `/api/reiniciar` | `?que=svc` reinicia `orangepi-repeter`; `?que=placa` ejecuta `shutdown -r`. |

## Redes del router

Estas rutas editan `configs/redes.conf`, que es la lista de redes a las que la
placa puede asociarse. Antes eran de solo lectura y había que editar el archivo a
mano; la versión de julio (`~/Descargas/Repetidor/main.go`) sí tenía alta y
baja, pero sin autenticación y devolviendo las claves en claro.

| Método | Ruta | Descripción |
| --- | --- | --- |
| `GET` | `/api/redes` | Lista las redes. Cada una trae `indice`, `ssid`, `bssid`, `activa` y `clave: "oculta"`. |
| `POST` | `/api/redes` | Agrega una red, o reemplaza la clave si el SSID ya estaba. Cuerpo: `{"ssid":"…","clave":"…","bssid":"…"}`. |
| `POST` | `/api/redes/borrar?indice=N` | Quita la red número `N`. |
| `GET` | `/api/escanear` | Redes que la placa ve a la vista, con canal y señal. La que está en uso va primera. |

### Formato del archivo

```
SSID|CLAVE|BSSID
```

El BSSID es opcional. Conviene ponerlo porque ancla la asociación: en modo
«Mismo SSID», el AP repite el nombre del router y sin anclar la placa acabaría
conectándose a su propio punto de acceso.

### Validación

`SSID` de 1 a 32 caracteres, `CLAVE` de 8 a 63, `BSSID` con forma
`aa:bb:cc:dd:ee:ff` (se guarda en minúsculas). Se rechazan las comillas dobles,
las barras invertidas, los saltos de línea y el símbolo `|`.

No es Stephenson: la clave acaba escrita como `psk="CLAVE"` en
`/tmp/wpa_supplicant.conf`. Una comilla cerraría la cadena y un salto de línea
inyectaría un bloque `network={}` falso, es decir, la placa se asociaría a una red
que nadie pidió. Por eso se valida antes de escribir.

### Al guardar

Se deja `redes.conf.bak-<sello>` (se conservan los 5 más recientes) y se escribe
vía `.tmp` + `rename`, para que un corte a mitad no deje el archivo corrupto.
Después se reinicia `orangepi-repeter` en segundo plano y se responde
`{"status":"aplicando"}`; quien llama sondea `/api/status`.

El reinicio reasocia el uplink con `wpa_supplicant` y además vuelve a lanzar
`hostapd`/`dnsmasq` (`iniciar-hotspot.sh` los mata antes de relanzarlos): la
subida se corta unos segundos, **el AP tarda 15–30 s en volver** y la web (otro
servicio) no se cae.

### Sobre las claves

`GET /api/redes` devuelve siempre `"oculta"` y no hay ninguna ruta que devuelva
una clave. Editar una clave obliga a volver a escribirla. Es deliberado: la red
del AP es abierta y sin `Secure`, así que filtrarla por la API la convertiría en
un problema de verdad.

## Otros

| Método | Ruta | Descripción |
| --- | --- | --- |
| `GET` | `/api/logs` | `{"log":"últimas N líneas del servicio"}` (texto plano, no JSON). |
| `GET` | `/api/hardware` | Datos de la placa (CPU, RAM, disco, kernel, uptime, temperatura). |

## Seguridad

- Los comandos del sistema se ejecutan con `sudo` por el propio binario; la web
  no ejecuta nada arbitrario (lista blanca).
- Contraseña de entrada: hash SHA-256 en `configs/webauth.conf`, permisos `600`.
- La red del AP es HTTP y abierta a quien se conecte; la cookie no lleva
  `Secure` a propósito y se recomienda no exponer `:8080` fuera de la LAN.
- `redes.conf` queda en `600` porque guarda las claves de los routers en claro.
  Solo lo lee `conectar-wifi.sh` desde el servicio, que corre como root.

## Archivos

| Archivo | Qué es |
| --- | --- |
| `/opt/orangepi-repeter/webui/backend/{main.go,go.mod,internal/}` | Fuente de la API (se sube con `desplegar.sh`; sirve para compilar en la placa) |
| `/opt/orangepi-repeter/webui/backend/repeter` | Binario aarch64 compilado |
| `/opt/orangepi-repeter/webui/frontend/` | `index.html`, `styles.css` y módulos ES6 servidos desde `/` y `/static/` |
| `/opt/orangepi-repeter/webui/frontend/repeter` | Copia del binario servida como `/static/repeter` (recuperación) |
| `/opt/orangepi-repeter/configs/webauth.conf` | Hash SHA-256 del login |
| `/opt/orangepi-repeter/configs/modo.conf` | Modo, banda y canal actuales (`modo=...`, `banda=...`, `canal=...`). Los valores con espacios se escriben entre comillas (ver hallazgo 16) |
| `/opt/orangepi-repeter/configs/redes.conf` | Redes del router (`SSID\|CLAVE\|BSSID`). La web la gestiona; los respaldos son `redes.conf.bak-<sello>` |
| `/opt/orangepi-repeter/configs/hostapd.conf` | Config del AP (generada por el script) |
| `/opt/orangepi-repeter/configs/dnsmasq.conf` | DHCP + DNS del AP (generada por el script) |