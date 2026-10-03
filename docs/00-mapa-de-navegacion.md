# 00 — Mapa de navegación de la Orange Pi

Cómo **ver** la Orange y dónde está cada pieza. Dos lados: el repo en la lap
(`/home/josecri-24/repetidor de internet`) y lo desplegado en la placa.

---

## Las 3 puertas de entrada

| Puerta | Cómo | Para qué |
| --- | --- | --- |
| **Serial (TTL)** | USB-TTL a la lap → `nohup python3 opi-serial.py ...` + `./opi.sh "cmd"` | Emergencia, cuando no hay red. Es respaldo: con arranque por niveles no hace falta para el día a día. |
| **Web** | `http://<ip-uplink>:8080` (con subida) o `http://10.42.0.1:8080` (desde el AP) | Todo: estado, modo/banda, redes del router, clientes, logs, consola de solo lectura, reiniciar. Clave: `josecri.24`. |
| **SSH** | `sshpass -p 'josecri.24' ssh jose@<ip-uplink>` | Comandos por red, cuando la subida anda. `jose` tiene sudo sin clave. |

> La IP del uplink la asigna el router por **DHCP y puede cambiar** (hoy
> `192.168.0.8`; antes fue `192.168.0.19`). Si no responde, verificar la IP
> real con `./opi.sh "ip -4 addr show wlx000c43af05e7"` o mirar la web desde
> el AP: Sistema → Direcciones. La dirección `10.42.0.1` del AP es fija.

> La placa arranca sola por niveles (N1 boot → N2 subida → N3 AP → N4 web).
> No hace falta entrar a ningún lado para "prender el repetidor".

---

## Lado lap: el repo

```
repetidor de internet/
├── README.md                              <- índice general + arranque por niveles
├── README-ESTABLE.md                      <- lo fijo: puertas, reglas, coordenadas
├── README-DEPLOY.md                       <- cómo llevar cambios a la placa
├── comandos.txt                           <- referencia rápida de comandos
├── opi-serial.py                          <- daemon: posee el /dev/ttyUSB0 y graba todo
├── opi-ctl.py                             <- cliente del daemon (enviar, ver logs, estado)
├── opi-expect.py                          <- manda un comando y espera su fin real
├── opi.sh                                 <- atajo: ./opi.sh "comando" [timeout]
├── opi-login.sh                           <- login por turnos por serial (jose/josecri.24)
├── scripts/                               <- espejo del deploy (verificado contra la placa)
│   ├── conectar-wifi.sh                     N2 subida (soft-fail)
│   └── iniciar-hotspot.sh                   N3 AP + DHCP/DNS (+ NAT si hay subida)
├── web/
│   ├── desplegar.sh                       <- compila (lap o placa) + sube + reinicia
│   ├── backend/
│   │   ├── main.go                        <- solo rutas y arranque
│   │   ├── go.mod                         <- module repetidor
│   │   ├── internal/
│   │   │   ├── auth/                        sesiones, hash, rate-limit, middleware
│   │   │   ├── config/                      lectura/escritura de configs
│   │   │   ├── handlers/                    HTTP (status, redes, terminal, auth)
│   │   │   ├── models/                      estructuras del contrato JSON
│   │   │   └── service/                     lógica de sistema (iw, ip, ping, ...)
│   │   └── README-API.md                  <- contrato real de la API
│   └── frontend/
│       ├── index.html                     <- la página (markup + ids)
│       ├── styles.css                     <- tema oscuro, responsive
│       ├── app.js                         <- punto de entrada ES6
│       └── api.js ui.js dial.js network.js redes.js   <- módulos
├── taller-web/                            <- mock de diseño (Node), no se despliega
├── orange_pi_zero_3_repeater_dashboard.html  <- mockup de referencia (no se usa)
└── docs/
    ├── 00-mapa-de-navegacion.md           <- este mapa
    ├── 01-placa-y-consola.md              <- hardware, serial, cómo entrar
    ├── 02-herramientas.md                 <- los scripts de la lap y sus bugs
    ├── 03-diagnostico.md                  <- qué se relevó y por qué el viejo fallaba
    ├── 04-repetidor.md                    <- topología, radios, modos, servicios
    ├── 05-hallazgos-y-problemas.md        <- hallazgos 1…17 (el registro de verdad)
    └── 06-mantenimiento-del-sistema.md    <- upgrades de apt/kernel y sus fallos DKMS
```

Logs de la sesión serial en `/tmp/opencode/` (`opi-serial.log`, `opi-serial.ts.log`,
`opi-daemon.err`, FIFO `opi-serial.in`). Ojo: `/tmp` se limpia al reiniciar la lap.

---

## Lado placa: lo desplegado en `/opt/orangepi-repeter`

```
/opt/orangepi-repeter/
├── scripts/                              <- acá viven los scripts (source of truth)
│   ├── conectar-wifi.sh                    N2 subida  (con un .v0.20260928 de respaldo)
│   └── iniciar-hotspot.sh                  N3 AP      (con un .v0.20260928 de respaldo)
├── configs/                              <- configuración que usa la web/scripts
│   ├── redes.conf                        <- redes de subida: SSID|CLAVE|BSSID (ARRIS + UNET)
│   ├── modo.conf                         <- modo actual (ssid_indep hoy), banda, ap indep
│   ├── independiente.conf                <- valores guardados del modo independiente
│   ├── hostapd.conf                      <- GENERADO por iniciar-hotspot desde modo.conf
│   ├── dnsmasq.conf                      <- GENERADO (DHCP + DNS del AP)
│   └── webauth.conf                      <- hash SHA-256 de la clave de la web
├── backup-deploy-<fecha>/                <- respaldo por cada despliegue
└── webui/
    ├── backend/                          <- back end en Go
    │   ├── repeter                       <- binario arm64 que corre
    │   ├── main.go go.mod internal/      <- fuente (para compilar en la placa)
    │   └── README-API.md                 <- contrato de la API
    └── frontend/
        ├── index.html styles.css app.js api.js ui.js dial.js network.js redes.js
        └── repeter                       <- copia del binario: /static/repeter es canal de recuperación
```

Servicios systemd (vivos):

```
/etc/systemd/system/orangepi-repeter.service   <- enabled  (N2+N3, oneshot)
/etc/systemd/system/orangepi-webui.service     <- enabled  (N4, :8080)
/etc/systemd/system/orangepi-red.service       <- disabled (viejo, no se usa)
/etc/systemd/system/orangepi-hotspot.service   <- masked   (viejo, no se usa)
```

Logs: `/var/log/conectar-wifi.log` (salida de wpa_supplicant), `/var/log/repetidor.log`
(aviso/OK del AP), y el journal del servicio `journalctl -u orangepi-repeter` (ahí
caen los `AVISO`/`OK` de los scripts). El de la web: `journalctl -u orangepi-webui`.

---

## Niveles de arranque (qué corre y en qué orden)

```
N1 BOOT        systemd → multi-user
N2 SUBIDA      orangepi-repeter.service → scripts/conectar-wifi.sh
               busca red en redes.conf; si no hay: AVISO y SIGUE (soft-fail)
N3 AP          scripts/iniciar-hotspot.sh → hostapd + dnsmasq SIEMPRE;
               NAT solo si la subida está asociada y con IP (modo configuración)
N4 WEB         orangepi-webui.service → :8080 siempre arriba
```

---

## Quiero ver la Orange (guiño rápido)

| Quiero ver… | Dónde |
| --- | --- |
| Todo a mano (estado, modo, clientes, logs, consola) | Web `<ip-uplink>:8080` (o `10.42.0.1:8080` desde el AP) |
| Si hay subida, a qué SSID y con qué IP | `./opi.sh "sudo iw dev wlx000c43af05e7 link; ip -4 addr show wlx000c43af05e7"` |
| El AP: SSID, banda, canal | `./opi.sh "sudo iw dev wlan0 info"` |
| Servicios vivos | `./opi.sh "systemctl is-active orangepi-repeter orangepi-webui"` |
| Qué logueó el último arranque | `./opi.sh "journalctl -u orangepi-repeter -n 40 --no-pager"` |
| Modo actual y redes de subida | `sudo cat /opt/orangepi-repeter/configs/{modo.conf,redes.conf}` |
| Clientes conectados al AP | Web → tablero Clientes, o `./opi.sh "sudo iw dev wlan0 station dump"` (driver Unisoc no llena dump, ver hallazgo 15) |
| Drivers / interfaces wifi | `./opi.sh "wl -i; ls /sys/class/net"` — ver `docs/04` estado real de adaptadores |
| Si el sistema está actualizado | `docs/06-mantenimiento-del-sistema.md` |
