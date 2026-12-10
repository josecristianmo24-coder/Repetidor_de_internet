# 00 — Mapa de navegación de la Orange Pi

Cómo **ver** la Orange y dónde está cada pieza. Dos lados: el repo en la lap
(`/home/josecri-24/repetidor de internet`) y lo desplegado en la placa.

---

## Las 3 puertas de entrada

| Puerta | Cómo | Para qué |
| --- | --- | --- |
| **Serial (TTL)** | USB-TTL a la lap → `OPI_SUDO_PASS='...' ./opi-consola diag` (o el daemon + `./opi.sh`) | **Única vía de gestión** (no WiFi del AP); ver `docs/07-protocolo-serial-y-evidencias.md`. |
| **Web** | `http://<ip-uplink>:8080` (con subida; IP por DHCP — última medición `192.168.0.4` el 2026-12-03 por serie, vigente hasta próximo DHCP) o `http://10.42.0.1:8080` (desde el AP) | Todo: estado, modo/banda/canal, clientes, logs, consola de solo lectura, reiniciar. Clave: `josecri.24`. |
| **SSH** | `SSHPASS='<clave-del-proyecto>' sshpass -e ssh jose@<ip-uplink>` (IP por DHCP; ver medición fechada en la fila Web) | Comandos por red, cuando la subida anda. `jose` tiene sudo sin clave. Patrón `-e` como en `comandos.txt`: la clave no queda en argv ni en el historial. |

> La placa arranca sola por niveles (N1 boot → N2 subida → N3 AP → N4 web).
> No hace falta entrar a ningún lado para "prender el repetidor".

---

## Lado lap: el repo

```
repetidor de internet/
├── README.md                              <- índice general + arranque por niveles
├── comandos.txt                           <- notas rápidas / mapa de comandos
├── opi-serial.py                          <- daemon: posee el /dev/ttyUSB0 y graba todo
├── opi-ctl.py                             <- cliente del daemon (enviar, ver logs, estado)
├── opi-consola.sh                         <- atajo screen: send/diag/shot por serie (./opi-consola)
├── opi-expect.py                          <- manda un comando y espera su fin real
├── opi.sh                                 <- atajo: ./opi.sh "comando" [timeout]
├── opi-login.sh                           <- login por turnos por serial (jose/josecri.24)
├── scripts/                               <- espejo del deploy (verificado contra la placa)
│   ├── conectar-wifi.sh                     N2 subida (soft-fail)
│   └── iniciar-hotspot.sh                   N3 AP + DHCP/DNS (+ NAT si hay subida)
├── web/
│   ├── desplegar.sh                       <- compila + sube backend/frontend + reinicia
│   ├── backend/
│   │   ├── main.go                        <- fuente del backend web
│   │   ├── internal/                      <- auth, config, models, service, handlers
│   │   └── README-API.md                  <- contrato real de la API
│   └── frontend/
│       ├── index.html + styles.css        <- la web sin build
│       └── api, app, dial, network, redes, ui  <- módulos JS
└── docs/
    ├── 00-mapa-de-navegacion.md           <- este mapa
    ├── 01-placa-y-consola.md              <- hardware, serial, cómo entrar
    ├── 02-herramientas.md                 <- los scripts de la lap y sus bugs
    ├── 03-diagnostico.md                  <- qué se relevó y por qué el viejo fallaba
    ├── 04-repetidor.md                    <- topología, radios, modos, servicios
    ├── 05-hallazgos-y-problemas.md        <- hallazgos 1…19 (el registro de verdad)
    └── 06-mantenimiento-del-sistema.md    <- respaldos, upgrades, checklists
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
│   ├── redes.conf                        <- redes de subida: SSID|CLAVE|BSSID (tres: ARRIS-72F2, UNET-PARRA, Megacable-8B30)
│   ├── modo.conf                         <- modo actual (ssid_indep hoy), banda, canal, ap indep
│   ├── independiente.conf                <- valores guardados del modo independiente
│   ├── hostapd.conf                      <- GENERADO por iniciar-hotspot desde modo.conf
│   ├── dnsmasq.conf                      <- GENERADO (DHCP + DNS del AP)
│   └── webauth.conf                      <- hash SHA-256 de la clave de la web
└── webui/
    ├── backend/                          <- back end en Go
    │   ├── repeter                       <- binario arm64 que corre
    │   └── README-API.md                 <- contrato de la API
    └── frontend/
        └── index.html                    <- la web que sirve el back end
            (versión ya desplegada; en el repo fuente está partida en módulos,
             ver árbol de arriba)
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
caen los `AVISO`/`OK` de los scripts).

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
| Todo a mano (estado, modo, clientes, logs, consola) | Web `<ip-uplink>:8080` (IP por DHCP; o `10.42.0.1:8080` desde el AP) |
| Si hay subida, a qué SSID y con qué IP | `./opi.sh "sudo iw dev wlxc83a35ae2b24 link; ip -4 addr show wlxc83a35ae2b24"` |
| El AP: SSID, banda, canal | `./opi.sh "sudo iw dev wlan0 info"` |
| Servicios vivos | `./opi.sh "systemctl is-active orangepi-repeter orangepi-webui"` |
| Qué logueó el último arranque | `./opi.sh "journalctl -u orangepi-repeter -n 40 --no-pager"` |
| Modo actual y redes de subida | `sudo cat /opt/orangepi-repeter/configs/modo.conf; sudo cut -d'|' -f1 /opt/orangepi-repeter/configs/redes.conf` (solo SSIDs: redes.conf lleva claves) |
| Clientes conectados al AP | Web → ver tablero Clientes, o `./opi.sh "sudo iw dev wlan0 station dump"` (driver Unisoc no llena dump, ver hallazgo 15) |
| Drivers / interfaces wifi | `./opi.sh "/usr/sbin/iw phy; ls /sys/class/net"` — no existe `wl` en esta placa; ver `docs/04` estado real de adaptadores |