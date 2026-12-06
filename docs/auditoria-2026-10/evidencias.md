# Evidencias

Registro append-only. Formato: ID · fecha · fuente · comando/lectura · resultado
relevante · conclusión. Las credenciales nunca se copian aquí.

## E-001 · 2026-10-22 · serie (opi.sh) · kernel y uptime
Comando: `./opi.sh "uname -r && uptime"`
Resultado: `6.18.44-current-sunxi64`; `up 1:20` en el momento de la medición.
Conclusión: el kernel en ejecución es 6.18.44. El README.md afirma 6.18.33.

## E-002 · 2026-10-22 · serie (opi.sh) · sistema, red y servicios
Comando: `grep VERSION /etc/armbian-release; ip -4 addr; systemctl is-active
orangepi-repeter orangepi-webui; cat .../modo.conf; timedatectl`
Resultado:
- Armbian `VERSION=26.8.3` (README.md dice 26.5.1).
- Interfaz uplink: `wlxc83a35ae2b24` con `192.168.0.20/24` (dynamic).
- AP: `wlan0` con `10.42.0.1/24`.
- Servicios: `orangepi-repeter` active, `orangepi-webui` active.
- modo.conf: `modo="ssid_indep"`, `banda="5g"`, `ap_ssid_indep="ARRIS-72F2 2DO PISO"`.
- Zona horaria: CST (coherente con America/Mexico_City).
Conclusión: servicios y modo coinciden con la documentación; kernel, versión de
Armbian, interfaz de uplink e IP no.

## E-003 · 2026-10-22 · serie (opi.sh) · hardware USB y asociación
Comando: `lsusb; sudo iw dev wlxc83a35ae2b24 link`
Resultado:
- `Bus 001 Device 004: ID 368b:8d8e AICSemi AIC 8800D80`. No hay ningún dongle
  Ralink presente en el bus USB en este momento.
- `Connected to 38:4c:90:d3:72:f0 (on wlxc83a35ae2b24)`, SSID `ARRIS-72F2`,
  freq 2437 (2.4 GHz), señal -61 dBm.
Conclusión: el uplink activo es el AIC8800D80. El RT3070 está vivo pero no
conectado (información del usuario, sección 2.1 del mandato).

## E-004 · 2026-10-22 · repo · residuo en comandos.txt
Lectura: `comandos.txt:51` contiene la línea ` opencode -s ses_f1b5998e6ffe...`
Conclusión: texto residual de una sesión previa, sin relación con el contenido
del archivo. Defecto de edición.

## E-005 · 2026-10-22 · repo · hardcodeo de la interfaz de uplink en el backend
Lectura: `web/backend/internal/config/config.go:18` y
`web/backend/internal/service/service.go:16` definen
`IfSubida = "wlx000c43af05e7"`; se usa en `service.go:264,287`,
`handlers/redes.go:123,126,225,292` y `handlers/terminal.go:31,33`.
Los scripts de red sí prueban ambos candidatos
(`scripts/conectar-wifi.sh:40,46`, `scripts/iniciar-hotspot.sh:44,48`).
Conclusión: el backend del repo asume una interfaz que hoy no es la del
uplink. Falta comprobar qué binario/fuente está desplegado en la placa.

## E-006 · 2026-10-22 · serie (opi.sh) · PATH sin iw para usuario normal
Comando: `iw dev` (sin sudo) → `orden no encontrada`; `sudo iw dev ... link` → ok.
Conclusión: `iw` no está en el PATH no root de la sesión serie. Los scripts
corren como root; afecta solo a ejemplos manuales en docs/comandos.

## E-007 · 2026-10-22 · laptop (local) · baud real de la sesión serie
Lectura: `/tmp/opencode/opi-serial-daemon.log` (sesión activa) contiene
`escuchando /dev/ttyUSB0 @ 115200 baud`; `opi-serial.py:9,23` declara default
`OPI_BAUD=115200`. No existe `/tmp/opencode/opi-daemon.err`.
Conclusión: la sesión real corre a 115200 y con ella se obtuvieron E-001..E-003.
Las fuentes que citan 38400 (README.md:30,62, README-ESTABLE.md:24,
comandos.txt:9,10,47) quedan desmentidas en la práctica. Ver D-008.

## E-008 · 2026-10-22 · repo (local) · cifras del backend y del frontend
Lectura: `web/backend/internal/handlers/terminal.go:27-97` contiene 33 entradas
de catálogo; `web/backend/internal/auth/auth.go:20` `sesionTTL = 12 * time.Hour`;
`auth.go:84,88` ventana de 10 minutos y tope de 6 intentos; SHA-256 implícito
(`len(h) != 64`).
Conclusión: README.md:123 y README.md:126 coinciden con el código del repo.
Pendiente: contar en el código/binario desplegado en la placa (petición 10, D-006).

## E-009 · 2026-10-22 · laptop (local) · pruebas del mock
Comando: `node taller-web/verificar.mjs`
Resultado: `TODO CORRECTO (81 comprobaciones)`.
Conclusión: README-DEPLOY.md:42 ("81 comprobaciones") coincide con la realidad.

## E-010 · 2026-10-22 · laptop (local) · archivos del puente serie
Lectura: en `/tmp/opencode/` existen `opi-serial.log`, `opi-serial.ts.log`,
`opi-serial.in` y `opi-serial-daemon.log`; no existen `opi-daemon.err` ni
`opi-credenciales.txt`.
Conclusión: docs/02-herramientas.md:137 ("ese archivo no existe") es correcto;
README.md:51,172, docs/00:49-50, docs/02:32,46 y comandos.txt:8 documentan un
log del daemon que hoy no es el de la sesión activa. Ver D-023.

## E-011 · 2026-10-22 · repo (local) · HOST del script de despliegue
Lectura: `web/desplegar.sh:16` `HOST="${HOST:-jose@192.168.0.8}"`.
Conclusión: coincide con README-DEPLOY.md:61 pero fija la IP del DHCP como valor
por defecto; con la IP de E-002 (192.168.0.20) un despliegue sin override falla.
Ver D-011.

## E-012 · 2026-10-22 · serie (opi.sh) · baud real de la consola
Comando: `sudo stty -F /dev/ttyS0 -a` y `cat /proc/cmdline`
Resultado: `speed 115200 baud`; `console=ttyS0,115200`; `serial-getty@ttyS0`
activo desde 2026-10-21.
Conclusión: la consola corre a 115200. Resuelve D-009: 38400 es falso hoy;
docs/01 ya decía 115200 (contradicción interna confirmada).

## E-013 · 2026-10-22 · serie (opi.sh) · distribución
Comando: `cat /etc/os-release`
Resultado: `PRETTY_NAME="Armbian 26.8.3 bookworm"`, Debian 12.
Conclusión: D-002 resuelta en parte: el codename bookworm sigue vigente; el
número de versión en README.md (26.5.1) está desactualizado.

## E-014 · 2026-10-22 · serie (opi.sh) · backend desplegado
Comando: `grep -Rn IfSubida /opt/orangepi-repeter/webui/backend/internal/` y
`ls -la .../backend/repeter`
Resultado: la fuente desplegada define `IfSubida = "wlx000c43af05e7"`
(config.go:18, service.go:16); binario fechado 2026-10-02 22:09.
Conclusión: D-006 afecta también a producción, no solo al repo.

## E-015 · 2026-10-22 · red (laptop) · API en vivo
Comando: login POST /api/login y GET /api/status contra http://192.168.0.20:8080
Resultado: uplink con `interfaz: wlx000c43af05e7`, `estado: "abajo"`,
`ssid: ""`, `ip: ""`, `mac: "(sin salida) exit status 1"`, `canal: 0`;
`diagnostico.motivo: "sin_asociacion"`, `direcciones: []`;
`salud.uplink: false` pero `salud.internet: true`, `latencia_ms: 41`,
`nat: "1"`; `salud.puente: "Device \"br0\" does not exist."`.
Conclusión: bug funcional hoy: el repetidor está asociado (E-003) e internet
funciona, pero la web informa lo contrario. Resuelve D-012/D-014 en su parte
funcional y confirma la causa de D-006. `salud.puente` expone un error crudo.

## E-016 · 2026-10-22 · serie (opi.sh) · regdom
Comando: `sudo iw reg get`
Resultado: dominio global `country US`.
Conclusión: la afirmación "regdom MX" (README.md:37, README-ESTABLE.md:84) no
se refleja en el dispositivo.

## E-017 · 2026-10-22 · serie (opi.sh) · drivers y radios
Comando: `cat /sys/class/net/wlan0/device/modalias`, `lsmod`, `ip -br a`
Resultado: modalias `platform:unisoc_wifi`; módulos `uwe5622_bsp_sdio`,
`sprdwl_ng`, `aic8800_fdrv`, `aic_load_fw` (rt2800usb y rtl8192eu NO cargados);
interfaces: `wlxc83a35ae2b24` (uplink), `wlan0` (AP), `end0` down.
Conclusión: D-008 resuelta: el WiFi interno es Unisoc UWE5622, no XR829.
D-013: el driver AIC está cargado pero su comportamiento en bridge sigue sin
probarse (requiere autorización).

## E-018 · 2026-10-22 · red (laptop) · autenticación en vivo
Comando: POST /api/login (la clave no se registra en ningún archivo)
Resultado: HTTP 200, cookie `repeter_sesion` con `HttpOnly`, `SameSite=Lax`,
`Max-Age=43200`.
Conclusión: las afirmaciones de README.md:126 sobre cookie y sesión de 12 h
están VERIFICADAS. Tiempo de /api/status hoy: 2.87 s (README-DEPLOY.md:189
cita ~0.7 s; puede variar con la carga de pings).

## E-019 · 2026-10-22 · serie (opi.sh) · AP y permisos de configs
Comando: `grep -E '^(ssid|hw_mode|channel)=' .../hostapd.conf` y
`ls -la /opt/orangepi-repeter/configs/`
Resultado: `ssid=ARRIS-72F2 2DO PISO`, `hw_mode=a`, `channel=36` (AP 5 GHz).
`redes.conf` en 600 (cumple); `redes.conf.bak` y `redes.conf.bak2` del 28-jul
quedaron en 644 con contenido que incluye claves; `hostapd.conf` en 644 con la
clave del AP en claro.
Conclusión: la nota de docs/04 (2026-10-02, "hoy 2.4 GHz canal 11") está
desactualizada. Observación de permisos débiles en respaldos antiguos.

## E-020 · 2026-10-22 · serie (opi.sh) · servicios y logs
Comando: `systemctl is-enabled`, `systemctl cat`, conteo de respaldos y leases
Resultado: ambos servicios `enabled`; `orangepi-repeter` oneshot con los dos
scripts; `orangepi-webui` simple, User=root, After=network.target (sin
Requires del repetidor); 41 respaldos `backup-deploy-*`; 2 leases DHCP;
`/var/log/repetidor.log` registra NAT por `wlxc83a35ae2b24 (192.168.0.20)` y
AP en canal 36; Go 1.27.1 en la placa.
Conclusión: VERIFICADAS las afirmaciones sobre servicios enabled, independencia
web/repetidor, respaldos y Go 1.27.

## E-021 · 2026-10-22 · serie (opi.sh) · unidades, logs y privilegios (peticiones9,10)
Comando: `systemctl is-enabled ...; systemctl show ... -p Type; ls -l /var/log/...;
id jose; journalctl sin sudo`
Resultado: `regdom.service` enabled, `clock-http.service` enabled;
`orangepi-red` disabled, `orangepi-hotspot` masked; `orangepi-repeter` Type=oneshot;
existen `/var/log/conectar-wifi.log` y `/var/log/repetidor.log` (644 root);
`jose` está en el grupo `systemd-journal` y `journalctl -u orangepi-repeter`
funciona sin sudo.
Conclusión: D-018 y D-020 RESUELTAS: lo que afirma docs/00 y README-ESTABLE
coincide con el dispositivo.

## E-022 · 2026-10-22 · serie (opi.sh) · AP en aire y fallo de la interfaz vieja (peticiones5,11,12)
Comando: `sudo iw dev wlx000c43af05e7 link`, `sudo iw dev wlan0 info`
Resultado: sobre la interfaz antigua → `command failed: No such device (-19)`.
AP: `wlan0`, `addr 94:23:72:0f:22:62`, `ssid ARRIS-72F2 2DO PISO`, `type AP`.
Conclusión: D-021 y D-025 RESUELTAS (AP5 GHz ch36 ssid_indep confirmado en aire;
MAC `94:23:72:0f:22:62` confirmada). El fallo "No such device" documenta el
impacto de D-006/D-012.

## E-023 · 2026-10-22 · serie (opi.sh) · arranque N2/N3 medido (petición7)
Comando: `journalctl -u orangepi-repeter -b -o short-precise` y
`/var/log/repetidor.log`
Resultado: el servicio arrancó21-oct17:21:47; `conectar-wifi.sh` detectó la
interfaz a17:22:02 (sleep15 previo); el NAT quedó armado17:22:14.
Conclusión: el orden N2→N3 y los ~40 s citados en README.md:110 son
consistentes con la medición real del arranque (D-011: aproximación aceptable;
los textos ya usan "~" y rangos).

## E-024 · 2026-10-22 · laptop (local) · adaptador serie, permisos y grupo
Comando: `lsusb | grep -iE '10c4|cp210'; ls -l /dev/ttyUSB0; getent group uucp`
Resultado: `Bus 001 Device 005: ID 10c4:ea60 Silicon Labs CP210x UART Bridge`;
`crw-rw---- 1 root uucp ... /dev/ttyUSB0`; grupo `uucp` existe e incluye al
usuario de la laptop.
Conclusión: VERIFICADOS localmente docs/01:64-72 (adaptador Silicon Labs
CP210x, `/dev/ttyUSB0` en `root:uucp` 660, grupo uucp existente). El puerto no
se abrió ni se envió nada: solo metadatos de la laptop. Nota: docs/01:64 dice
"CP2102" y el VID:PID 10c4:ea60 corresponde a la familia CP210x (compatible con
esa afirmación; el modelo exacto del chip no se puede distinguir por USB).

## E-025 · 2026-10-22 · repo (sin deploy) · fix del hallazgo 19 autorizado por el usuario
Decisión del usuario: "fix en repo, sin deploy". Cambios aplicados en
`web/backend` con TDD (test primero en rojo, luego implementación):
- `internal/config/config.go`: desaparece la constante hardcodeada
  `IfSubida`; ahora hay `CandidatosSubida` (orden de conectar-wifi.sh:
  AIC primero, RT3070 después), `DetectarSubida()`, `ExisteInterfaz()` y
  `IfSubida()` que lee `uplink_if` de modo.conf y auto-detecta en cada
  llamada (no al arrancar el proceso).
- `internal/service/service.go`: muere la copia muerta de las constantes
  (`IfSubida/IfAP/IfRespaldo` sin uso); `Estado()` y `SubidaInfo()` usan
  `config.IfSubida()`.
- `internal/handlers/terminal.go`: los comandos `subida_link`/`subida_info`
  se resuelven al ejecutar (campo `Subida`), no en el `init` del paquete.
- `internal/handlers/redes.go`:4 usos más de la interfaz vieja
  (`GetRedes`, `GetEscanea`, `BssidActual`) migrados a `config.IfSubida()`.
- `internal/config/config_test.go` (nuevo): `TestDetectarSubida` (5 casos)
  y `TestCandidatosSubidaOrden`. Reproducción confirmada: `go test` en rojo
  antes del fix (`undefined: DetectarSubida`), en verde después.
- `web/desplegar.sh`: solo el comentario de verificación de IP (sin cambiar
  el default de HOST; queda documentado con override en README-DEPLOY).
Verificación: `go vet ./... && go test ./... && go build` → OK.
NO se desplegó a la placa (decisión del usuario). El binario en la placa
(2026-10-02) sigue con el bug hasta que se autorice `web/desplegar.sh`.
taller-web/servidor.mjs conserva fixtures con la interfaz vieja: es el mock
de desarrollo, se anota en el informe como trabajo futuro.

## E-026 · 2026-10-22 · serie (opi.sh) · dominio regulatorio (peticion 14)
Comando: `systemctl status regdom.service; journalctl -u regdom.service -n 8;
sudo /usr/sbin/iw reg get`
Resultado: la unit existe, `enabled`, `active (exited)`, `ExecStart=/usr/sbin/iw
reg set MX` sale con status=0 en cada arranque (ultima:21-oct17:21:44). Pese a
eso, `iw reg get` reporta ahora `country US: DFS-FCC` (igual que E-016).
Nota: en la sesion serie `iw` no esta en el PATH de jose; hace falta
`/usr/sbin/iw` o `sudo`.
Conclusión: D-026 — MX se fija al arrancar pero no persiste: algo re-fija US
despues (causa probable: hint regulatorio del driver/AP; no confirmable con
solo lectura). El hecho medible: dominio efectivo US.

## E-027 · 2026-10-22 · serie (opi.sh) · wl, consola y unidad serie (peticion 15)
Comando: `command -v wl || echo sin-wl; grep -E '^console' /boot/armbianEnv.txt;
systemctl status opi-serial`
Resultado: `sin-wl` (el binario `wl` NO existe en la placa);
`/boot/armbianEnv.txt` → `console=both`; `Unit opi-serial.service could not be
found` (coincide con lo que ya afirma docs/02: "no hay unidad").
Conclusión: D-032 (wl no existe; docs/00 corregido) y D-035 (console=both
VERIFICADO; docs/01 y docs/03 quedan correctos).

## E-028 · 2026-10-22 · serie (opi.sh) · phy AIC, RAM y permisos (peticiones 16, 17)
Comando: `iw phy phy0/phy1 info | grep ...; grep MemTotal /proc/meminfo;
stat -c '%a %n' /opt/orangepi-repeter/configs/*`
Resultado: phy0 (AIC8800D80) con2 bandas — Band 1 (2412 MHz, 2.4) y Band 2
(5180 MHz [36], 5 GHz) — y modos managed/AP/AP-VLAN/monitor/mesh/P2P-client;
phy1 (interno) tambien2 bandas; `MemTotal: 4013584 kB` (clase 4 GiB).
Permisos: 600 → redes.conf (activo),3 backups nuevos (2026-10-01/02) y
webauth.conf; 644 → hostapd.conf, hostapd.conf.bak, independiente.conf,
modo.conf, redes.conf.bak, redes.conf.bak2, redes.conf.v1.20260928.
Conclusión: D-034 (bandas del AIC y RAM verificadas; SPI/BT/video quedan
marcados como no verificados en docs/01) y D-039 (secretos en 644 confirmado:
hostapd.conf con la clave del AP y dos backups antiguos de redes.conf con claves
del router).

## E-029 · 2026-10-22 · serie (opi.sh) · peticiones 18-20 (rebote, typo, espejo)

Comando: `grep 'hostapd OK' /var/log/repetidor.log | tail -8; uptime -s;
who -b; journalctl --list-boots | tail -3; grep repiter <config.go desplegado>;
grep -c servicio_detenido <service.go desplegado>; systemctl is-active
orangepi-repiter orangepi-repeter; md5sum /opt/orangepi-repeter/scripts/*.sh`
Resultado:
- Un solo `hostapd OK` desde el ultimo arranque (el del propio arranque); no
  hubo ningun evento de guardado hoy, asi que la peticion18 no confirma por log
  el rebote del AP (queda el respaldo de codigo: pkill en iniciar-hotspot.sh).
- Reboot real hoy `2026-10-22 17:47:50` (uptime/uptime -s). OJO: en ese
  arranque el reloj de la placa atrasaba ~1 dia (quien -b y journal estampan
  `2026-10-21 17:16-17:17`, y las lineas de log `21-oct 17:21-17:22` son de
  ese arranque); despues `clock-http.service` corrigio la fecha (date y
  `hora` de /api/status ya en 22-oct). El reinicio no fue de la auditoria
  (sus comandos son de solo lectura).
- Fuente desplegada: `grep repiter` en config.go → sin-typo;
  `servicio_detenido` presente (1) en service.go del desplegado.
- `is-active orangepi-repiter` → inactive (unidad inexistente);
  `orangepi-repeter` → active.
- md5 de scripts: placa == repo para conectar-wifi.sh
  (`7dfd5e413afdc69f628ee7f6aef8f62a`) e iniciar-hotspot.sh
  (`1ab024d2319bea5f5ce49c286814689d`).

## E-030 · 2026-10-22 · red (laptop) · API tras el reinicio (peticion 19)
Comando: POST /api/login {"password": ...} + GET /api/status
Resultado: `servicio: "active"` (el typo NO esta en la placa; D-041 no es
vigente en el desplegado), `uplink: false`, `motivo: sin_asociacion`,
`puente: "Device \"br0\" does not exist."`, `nat: "1"`, `internet: true`,
`hora: 2026-10-22 23:53:58 CST`, `latencia_ms: 70`; duracion del status
18019 ms (antes E-018 midio 2.87 s; hoy con pings de jitter el status tarda
~18 s).
Conclusión: D-040 confirmado en vivo (bug del hallazgo19 activo en la placa;
binario `2026-10-02 22:09:11` sin desplegar). D-041 corregida: el typo vivio
solo en HEAD, la placa esta bien; el fix de repo ya lo incluye.

## E-031 · 2026-10-22 · serie (opi.sh) · permisos del wpa_supplicant (peticion 21)
Comando: `stat -c '%a %n' /tmp/wpa_supplicant.conf`
Resultado: `644 /tmp/wpa_supplicant.conf` (existe y es legible por todos los
usuarios; contiene la clave de la red raiz).
Conclusión: complemento de D-045: ademas de los archivos del repo, el
generado en la placa esta en644. Recomendacion al usuario: `chmod600`
(tambien `hostapd.conf` y los backups antiguos de D-039); es un cambio en la
placa, no ejecutado por la auditoria.

## E-032 · 2026-10-23 · deploy autorizado + chmod + verificacion post-deploy
Decisiones del usuario (question tool, 22-oct): desplegar ahora (hallazgo19),
quitar la afirmacion de rollback (D-042), corregir los textos del rebote del
AP (D-044), documentar el pin uplink_if y autorizar los chmod (D-043/D-045).
- Deploy: `HOST=jose@192.168.0.20 ./web/desplegar.sh` → respaldo
  `backup-deploy-20261023-055219`, binario arm64 compilado en lap, servicio
  active.
- chmod (con sudo en la placa): hostapd.conf, hostapd.conf.bak, redes.conf.bak,
  redes.conf.bak2, redes.conf.v1.20260928, modo.conf, independiente.conf y
  /tmp/wpa_supplicant.conf pasaron de 644 a 600; verificado con stat
  (todas 600; redes.conf y webauth.conf ya eran 600; dnsmasq.conf queda 644
  sin secretos).
- Verificacion por API post-deploy: `uplink.interfaz = wlxc83a35ae2b24`,
  `estado = arriba`, ssid ARRIS-72F2, ip 192.168.0.20/24, senal -64 dBm,
  canal 6, `salud.uplink = true`, `motivo = ok`, `servicio = active`,
  `direcciones` con las dos redes (AP y router), `/api/status` en 1.375 s.
  El fix del hallazgo19 quedo confirmado en vivo (D-040 resuelta tambien en
  la placa).
- go vet / go test en verde tras editar las notas de redes.go; graphify
  update . → 608 nodos, 1064 aristas.
Nota de B-03: E-025 no registra el typo de servicio (`Servicio`/`repiter`),
`esServicioDetenido` ni las ediciones de web/frontend/* — ese trabajo sin
commitear es previo a la auditoria, no parte del fix A-07; el typo esta
corregido en el working tree y nunca llego a la placa (E-029/E-030).
