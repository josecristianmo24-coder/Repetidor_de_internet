# Discrepancias

Formato: ID · afirmación cuestionada · fuente · evidencia contradictoria ·
hecho vs inferencia · comprobación que la resolvería · estado.
Estados: ABIERTA · RESUELTA · INCERTIDUMBRE CONSERVADA

## D-001 · Kernel 6.18.33 · ABIERTA
- Afirmación: "Sistema | Armbian 26.5.1 `bookworm`, kernel 6.18.33-current-sunxi64"
  (`README.md:29`).
- Evidencia: E-001 (`uname -r` = 6.18.44-current-sunxi64).
- Hecho: el kernel actual difiere del documentado.
- Resolver con: redacción actualizada en README.md (y mención histórica si aplica).

## D-002 · Versión de Armbian 26.5.1 · ABIERTA
- Afirmación: `README.md:29` "Armbian 26.5.1 bookworm".
- Evidencia: E-002 (`VERSION=26.8.3` en /etc/armbian-release).
- Hecho: la versión instalada es 26.8.3. Falta confirmar el codename de la
  distribución (bookworm/trixie) con `DISTRIBUTION_CODENAME`.
- Resolver con: comprobación serie adicional + corrección documental.

## D-003 · Adaptador de uplink y nombre de interfaz · ABIERTA
- Afirmación: `README.md:19-20` uplink `wlx000c43af05e7` (USB, RT2800USB);
  `docs/01-placa-y-consola.md:30`, `docs/04-repetidor.md:25,57,69`,
  `docs/03-diagnostico.md:34,47` describen el RT3070 como pieza vigente.
- Evidencia: E-003 (AIC8800D80 = interfaz `wlxc83a35ae2b24` en servicio;
  RT3070 no está en el bus USB). Usuario: RT3070 vivo, en reserva, no conectado.
- Hecho: el uplink en servicio es el AIC8800D80; el RT3070 queda como reserva.
- Inferencia a validar: si docs/03 y tramos de docs/04 corresponden a un
  diagnóstico histórico, deben marcarse como HISTÓRICAS y no corregirse.
- Resolver con: revisión de contexto por documento y corrección mínima.

## D-004 · IP del uplink 192.168.0.8 · ABIERTA
- Afirmación: `README.md:32`, `comandos.txt:7,26`, `README-DEPLOY.md:128,205`
  usan 192.168.0.8 como IP actual del uplink.
- Evidencia: E-002 (192.168.0.20/24 dynamic en este momento).
- Hecho: la IP cambió; los documentos sí advierten que es DHCP, pero la citan
  como "hoy".
- Resolver con: redacción que no fije la IP del DHCP como dato actual, o
  actualización con marca de fecha.

## D-005 · Residuo de sesión en comandos.txt · ABIERTA
- Afirmación: el archivo termina con una línea que no pertenece a su contenido
  (`comandos.txt:51`).
- Evidencia: E-004.
- Hecho: residuo de sesión de opencode.
- Resolver con: eliminación de la línea.

## D-006 · Interfaz hardcodeada en el backend Go · RESUELTA (desplegada)
- Afirmación: el backend define `IfSubida = "wlx000c43af05e7"` como constante.
- Evidencia: E-005; la interfaz real del uplink es `wlxc83a35ae2b24` (E-002/E-003).
- Hecho: el código del repo no coincide con el dispositivo.
- Resolución: hardcodeo confirmado en repo y placa (E-005, E-014); corregido
  con detección por candidatos (E-025) y desplegado con autorización del
  usuario el 23-oct-2026 (E-032), verificado en vivo (uplink arriba,
  `motivo: ok`). Documentado como hallazgo 19 en docs/05.
- Estado: RESUELTA (ver también D-040).

## D-007 · "Todo verificado contra la placa" · ABIERTA
- Afirmación: `README.md:87` "Todo lo que dice esta documentación está
  verificado contra la placa. Lo que no se pudo comprobar está marcado como tal."
- Evidencia: D-001 a D-006 muestran afirmaciones vigentes desactualizadas.
- Hecho: la promesa de verificación ya no se cumple en varias secciones.
- Resolver con: corrección de lo falso y ajuste de la frase a lo que la
  auditoría efectivamente cubra tras A-02/A-03.

## D-008 · Chip del WiFi interno "XR829" · ABIERTA
- Afirmación: `README.md:20` "wlan0 (integrada, XR829) → AP".
- Evidencia contradictoria: `docs/01-placa-y-consola.md:20,29`,
  `docs/03-diagnostico.md:48`, `docs/04-repetidor.md:58` y
  `docs/05-hallazgos-y-problemas.md:262` describen el WiFi interno como Unisoc
  UWE5622 / AW859A (driver `unisoc_wifi` / `sprdwl_ng`).
- Hecho vs inferencia: HECHO que los documentos se contradicen sobre el chip; el
  chip real no está en ninguna evidencia de evidencias.md.
- Comprobación serie (petición 2): `ethtool -i wlan0`, modalias de `wlan0` y
  `dmesg | grep -iE 'uwe5622|xr829|sprdwl'`.
- Resolver con: corrección mínima en README.md con el chip confirmado.
- Estado: ABIERTA.

## D-009 · Baud de la consola: 38400 vs 115200 · ABIERTA
- Afirmación: `README.md:30` "Consola /dev/ttyS0 a 38400 8N1 (kernel dice
  115200 pero getty va a 38400)" y `README.md:62` (`sudo screen /dev/ttyUSB0
  38400`); la misma cifra 38400 en `README-ESTABLE.md:24` y
  `comandos.txt:9,10,47`.
- Evidencia contradictoria: `docs/01-placa-y-consola.md:56,75,124`,
  `docs/03-diagnostico.md:18` y `docs/02-herramientas.md:41` dicen 115200;
  `opi-serial.py:23` usa 115200 por defecto; E-007 (la sesión activa corre a
  115200 y con ella se obtuvieron E-001..E-003).
- Hecho: la sesión real de hoy opera a 115200 y responde; la cifra 38400 no
  tiene ninguna evidencia registrada a su favor.
- Inferencia: el getty de la placa corre a 115200 (se deduce de que el login y
  los comandos funcionan por esa sesión); falta leerlo directamente.
- Comprobación serie (petición 1): `grep -E 'console' /proc/cmdline; grep -E
  '^console' /boot/armbianEnv.txt; stty -a < /dev/ttyS0 | sed -n '1p'`.
- Resolver con: dejar una sola cifra en README.md, README-ESTABLE.md y
  comandos.txt; si 38400 fue cierto en el pasado, marcarlo como histórico.
- Estado: ABIERTA.

## D-010 · Log del daemon documentado vs sesión activa · ABIERTA
- Afirmación: `README.md:51` (arranque del daemon con salida a
  `/tmp/opencode/opi-daemon.err`) y tabla `README.md:165-172`.
- Evidencia: E-010 — hoy no existe `opi-daemon.err`; la sesión activa escribe
  en `/tmp/opencode/opi-serial-daemon.log` y ningún archivo del repo menciona
  ese nombre.
- Hecho: el nombre de log documentado no corresponde a la sesión en curso.
- Inferencia: cómo se inició exactamente la sesión activa no está registrado.
- Comprobación: local en la laptop (`ls /tmp/opencode/`), no serie.
- Resolver con: corrección documental (documentar el nombre real o ambos).
- Estado: ABIERTA.

## D-011 · Tiempos operativos sin evidencia · ABIERTA
- Afirmación: `README.md:110` "a los ~40 s la repite con NAT normal";
  `README.md:122` "cada cambio reinicia la red 15–30 segundos".
- Evidencia: evidencias.md no registra medición de esos tiempos (E-001..E-011
  no los cubren).
- Hecho: son estimaciones presentadas como datos concretos.
- Inferencia: son plausibles (hallazgo 8 de docs/05 habla de esperas de hasta
  ~60 s en un reinicio del servicio), pero no están medidos aquí.
- Comprobación serie (petición 7): timestamps del journal de los niveles N2/N3
  (`journalctl -u orangepi-repeter -n 12 --no-pager -o short-precise`).
- Resolver con: medición o marca explícita de "aproximado".
- Estado: ABIERTA.

## D-012 · "33 comandos" correctos en el repo, dos rotos en el dispositivo · ABIERTA
- Afirmación: `README.md:123` "los 33 comandos de solo lectura en lista
  blanca".
- Evidencia: E-008 — el catálogo del repo tiene exactamente 33 entradas
  (`web/backend/internal/handlers/terminal.go:27-97`); pero `terminal.go:31,33`
  arma `subida_link` y `subida_info` con `config.IfSubida` = `wlx000c43af05e7`
  (D-006), interfaz que hoy no es el uplink (E-003).
- Hecho: la cifra 33 coincide con el repo; dos de esos comandos apuntan hoy a
  una interfaz inexistente y fallarían en la consola web.
- Inferencia: el binario desplegado tiene los mismos 33 comandos (no comprobado).
- Comprobación serie (petición 5): contar `ID: "` en la fuente desplegada y
  ejecutar `sudo iw dev wlx000c43af05e7 link` (esperado: interfaz inexistente).
- Resolver con: corrección de D-006 (interfaz por detección, como los scripts)
  o documentación de la falla.
- Estado: ABIERTA.

## D-013 · "Los tres drivers" sin incluir el AIC8800D80 · ABIERTA
- Afirmación: `README.md:229` "ninguno de los tres drivers de la placa deja
  crear un bridge L2" (misma cifra en `docs/01-placa-y-consola.md:36`,
  `docs/03-diagnostico.md:51`, `docs/04-repetidor.md:179-180`).
- Evidencia: mandato 2.1 y `docs/05-hallazgos-y-problemas.md:661-677` (hallazgo
  18): hay un cuarto radio en servicio, el dongle AIC8800D80
  (`wlxc83a35ae2b24`, driver `aic8800_fdrv`), jamás probado en bridge.
- Hecho: el conteo de radios de esos documentos está desactualizado respecto al
  hardware en servicio.
- Inferencia: que `aic8800_fdrv` también rechace el bridge como los otros tres
  (nunca se probó; probarlo altera estado → escalar al usuario).
- Comprobación serie (petición 4): `ip -br a; ls /sys/class/net; lsmod | grep
  -E 'aic8800|rt2800|rtl8192|unisoc|sprdwl'`.
- Resolver con: actualizar el conteo; la propiedad sobre el driver AIC queda
  NO VERIFICADA hasta que el usuario autorice una prueba.
- Estado: ABIERTA.

## D-014 · README declara cerrados pendientes que docs/05 mantiene abiertos · ABIERTA
- Afirmación: `README.md:130-142` ("lo que estaba abierto se cerró") y lista de
  pendientes que solo menciona la prueba de cobertura en el segundo piso.
- Evidencia: `docs/05-hallazgos-y-problemas.md:296-306` conserva tres
  pendientes sin estado: prueba end-to-end con teléfono, estados incorrectos de
  la web (`uplink.ssid` vacío, `uplink.ip` = IP del AP, `channel` vacío) y
  scripts duplicados en la raíz de `/opt/orangepi-repeter`.
- Hecho: los dos documentos se contradicen sobre qué está abierto.
- Inferencia: los bugs de docs/05 podrían estar resueltos ya (no hay evidencia
  ni a favor ni en contra).
- Comprobación serie (petición 6): con sesión habitual, extraer de
  `/api/status` los campos `uplink.ssid`, `uplink.ip`, `channel` y
  `diagnostico.motivo` (sin registrar credenciales).
- Resolver con: definir el estado real de cada pendiente y alinear README con
  docs/05.
- Estado: ABIERTA.

## D-015 · Enlace al hallazgo 17 roto en README · ABIERTA
- Afirmación: `README.md:113` enlaza
  `docs/05-hallazgos-y-problemas.md#17-sin-red-raíz-la-cadena-de-arranque-cortaba-y-la-placa-quedaba-inalcanzable`.
- Evidencia: el encabezado real es `docs/05-hallazgos-y-problemas.md:604`
  ("Sin red raíz, la cadena de arranque cortaba: la placa quedaba
  inalcanzable"), cuya ancla es `...cortaba-la-placa...`; `docs/04:120` usa el
  ancla correcta.
- Hecho: el ancla de README no coincide con el encabezado (no saltará).
- Inferencia: ninguna.
- Comprobación: verificación de anclas en el pase 2 de docs/05 (sin serie).
- Resolver con: corrección mínima del enlace en README.md.
- Estado: ABIERTA.

## D-016 · IP del uplink fijada como dato actual en varias fuentes · ABIERTA
- Afirmación: `README-ESTABLE.md:26-27` "hoy `192.168.0.8`".
- Evidencia: D-004 ya cubre `README.md:32`, `comandos.txt:7,26` y
  `README-DEPLOY.md:128,205`; aquí quedan las fuentes restantes:
  `docs/00-mapa-de-navegacion.md:13,14,108` fija `192.168.0.19` (que
  `README-DEPLOY.md:128` llama "antes"), `docs/04-repetidor.md:77,112` fija
  `.8`, y `web/desplegar.sh:16` la usa como HOST por defecto (E-011). E-002:
  hoy `192.168.0.20` (dynamic).
- Hecho: ninguna de las cifras publicadas es la de hoy; `.19` ya ni siquiera es
  la última conocida, y el script de despliegue apunta a `.8`.
- Inferencia: por DHCP la IP volverá a cambiar (por eso fijarla es incorrecto).
- Comprobación: E-002 ya la midió; petición 4 (`ip -br a`) la re-coteja al
  momento de corregir.
- Resolver con: redacción que no fije la IP del DHCP como dato actual (patrón ya
  usado en `README.md:110`) y dejar claro que `HOST` puede requerir override.
- Estado: ABIERTA.

## D-017 · "La clave no está guardada en ningún archivo de este repo" · ABIERTA
- Afirmación: `docs/01-placa-y-consola.md:100-101` "La clave **no** está
  guardada en ningún archivo de este repo a propósito".
- Evidencia: `README-ESTABLE.md:22-24,78-79`, `comandos.txt:6,9` y
  `docs/00-mapa-de-navegacion.md:13-14,31` contienen la clave del proyecto en
  claro (valores no reproducidos aquí); el mandato 4.3 admite que los secretos
  existen en la documentación por diseño de este laboratorio.
- Hecho: la afirmación de docs/01 es falsa tal como está escrita.
- Inferencia: riesgo de que quien confíe en docs/01 asuma que el repo no tiene
  secretos y descuide logs o copias.
- Comprobación: ninguna serie; contradicción documental pura.
- Resolver con: corregir docs/01 para que refleje la política real (claves en el
  repo por diseño; referirse a ellas como "la clave del proyecto"), o escalar al
  usuario si la política debe cambiar.
- Estado: ABIERTA.

## D-018 · Unidades systemd y rutas de log sin evidencia · ABIERTA
- Afirmación: `README-ESTABLE.md:95-99` (tipo `oneshot`, servicio web en
  `:8080`, rutas de log) y `docs/00-mapa-de-navegacion.md:79-85` (repeter/webui
  `enabled`, `orangepi-red` `disabled`, `orangepi-hotspot` `masked`,
  `/var/log/conectar-wifi.log`); `docs/04-repetidor.md:134-135` ("Están
  `enabled`... Confirmado sobreviviendo a un reinicio completo").
- Evidencia: E-002 solo cubre `is-active` de `orangepi-repeter` y
  `orangepi-webui`; no hay `is-enabled`, tipo de unidad, existencia de los logs
  ni estado de las units viejas.
- Hecho: NO VERIFICADA (sin evidencia registrada para esos detalles).
- Inferencia: ninguna.
- Comprobación serie (petición 9): `systemctl is-enabled` de las unidades citadas,
  `systemctl show orangepi-repeter -p Type`, `ls -l` de los dos logs.
- Resolver con: registrar lectura en evidencias.md y ajustar lo que no coincida.
- Estado: ABIERTA.

## D-019 · Interfaz de uplink en comandos.txt y otras fuentes (complementa D-003) · ABIERTA
- Afirmación: `comandos.txt:14-15` usa `wlx000c43af05e7` en los comandos de
  "ESTADO RÁPIDO" (`iw dev wlx000c43af05e7 link` e `ip -4 addr show ...`).
- Evidencia: E-003 (el uplink en servicio es `wlxc83a35ae2b24`; el RT3070 no
  está en el bus USB) y mandato 2.1 (RT3070 en reserva). Mismo hardcodeo en
  `docs/00-mapa-de-navegacion.md:109`, `docs/06-mantenimiento-del-sistema.md:52,184`,
  `README-DEPLOY.md:264`, `docs/05-hallazgos-y-problemas.md:82,261,522` y
  `docs/04-repetidor.md:203,217-218`. D-003 ya cubre `README.md:19-20`,
  `docs/01:30`, `docs/03:34,47` y `docs/04:25,57,69`.
- Hecho: hoy esos comandos fallarían con "no such device"; es la misma pieza
  desactualizada repartida en más documentos de los que D-003 registró.
- Inferencia: ninguna (E-003 lo confirma).
- Comprobación serie (petición 4): interfaces reales; opcionalmente ejecutar
  `comandos.txt:14` tal cual y registrar el fallo como evidencia del impacto.
- Resolver con: corrección mínima en cada fuente listada, o marca histórica
  donde el texto describa una medición pasada.
- Estado: ABIERTA.

## D-020 · `journalctl` sin sudo en comandos.txt: privilegios sin comprobar · ABIERTA
- Afirmación: `comandos.txt:16-17` corre `journalctl -u orangepi-repeter|-webui
  -n 40 --no-pager` sin `sudo`.
- Evidencia: E-006 (la sesión serie como `jose` no ve `iw` en el PATH) y
  `docs/01-placa-y-consola.md:104-110` (`jose` no está en el grupo `sudo`);
  no hay evidencia de que `jose` pueda leer el journal de estas unidades.
- Hecho: NO VERIFICADA (permisos de journal para `jose` sin comprobar).
- Inferencia: probablemente haga falta `sudo` o pertenecer a `adm`/`systemd-journal`.
- Comprobación serie (petición 10): `id jose` y el mismo `journalctl` sin sudo.
- Resolver con: ajustar comandos.txt si el comando falla sin privilegios.
- Estado: ABIERTA.

## D-021 · Modo, banda y SSID del AP: versiones incompatibles · ABIERTA
- Afirmación: `docs/04-repetidor.md:68` (AP 5 GHz canal 36, SSID `ARRIS-72F2`),
  `docs/04:75-78` ("hoy la placa opera en 2.4 GHz canal 11"), `docs/04:167-169`
  ("Por eso hoy se quedó `mismo_ssid`") y `docs/04:171-177` (bloque de ejemplo
  `modo=mismo_ssid` / `banda=5g`).
- Evidencia: E-002 (`modo="ssid_indep"`, `banda="5g"`, `ap_ssid_indep` = nombre
  del segundo piso) y `README.md:34,141` (también dice `ssid_indep` hoy, y
  coincide con E-002). Contraparte opuesta: `docs/05:285` (AP en 5 GHz canal 36)
  y `docs/05:599-600` ("hoy `modo.conf` se ve como `modo="mismo_ssid"`").
- Hecho: hay tres afirmaciones incompatibles sobre el modo actual; la única con
  evidencia (E-002) es `ssid_indep` + 5 GHz. La nota de fecha de `docs/04:75-78`
  también trae una IP ya superada (D-016).
- Inferencia: el canal exacto del AP en aire aún no está medido (5 GHz puede ser
  canal 36 u otro según `hostapd.conf`).
- Comprobación serie (petición 11): `sudo iw dev wlan0 info` y
  `grep -E '^(ssid|channel|hw_mode)' /opt/orangepi-repeter/configs/hostapd.conf`.
- Resolver con: fijar una única fuente de verdad (`modo.conf`), corregir lo
  falso y marcar como histórico lo que correspondía a otra fecha.
- Estado: ABIERTA.

## D-022 · `psk` de la red raíz publicado en docs/04 · ABIERTA
- Afirmación: `docs/04-repetidor.md:87-94` muestra el bloque de
  `wpa_supplicant` con el `psk` de la red raíz en claro (valor no reproducido
  aquí por el mandato 4.3).
- Evidencia: lectura directa del archivo; `docs/01-placa-y-consola.md:100-101`
  afirma lo contrario sobre las claves del repo (D-017).
- Hecho: un secreto de la red raíz está escrito en un archivo del repo.
- Inferencia: riesgo de que el bloque se copie a logs, evidencias o informes.
- Comprobación: ninguna serie.
- Resolver con: sustituir el valor por un marcador (`<clave-del-router>`)
  conservando la sintaxis (que es lo útil del ejemplo: `ssid`/`psk` entrecomillados,
  `bssid` sin comillas); escalar al usuario si debe seguir en claro.
- Estado: ABIERTA.

## D-023 · RT3070 como enlace vigente (complementa D-003) · ABIERTA
- Afirmación: `docs/04-repetidor.md:202-205` ("el tramo hacia el router es el
  dongle USB de 2.4 GHz") y `docs/04:216-218` ("El enlace al router es 2.4 GHz
  (RT3070 por USB)").
- Evidencia: E-003 (el uplink en servicio es el dongle AIC8800D80) y mandato
  2.1 (RT3070 vivo, en reserva, no conectado).
- Hecho: DESACTUALIZADA en esas líneas; la limitación de caudal por banda sí se
  mantiene (E-003: frecuencia 2437 MHz = 2.4 GHz), pero no por ese hardware.
- Inferencia: ninguna.
- Comprobación serie (petición 4): interfaces y drivers reales.
- Resolver con: corregir el hardware citado, conservando la limitación de banda
  y, si procede, marca de fecha.
- Estado: ABIERTA.

## D-024 · Dos redes guardadas en la subida, sin verificar · ABIERTA
- Afirmación: `docs/04-repetidor.md:80-81` ("dos redes guardadas en
  wpa_supplicant: la del router con bssid fijado y una de respaldo").
- Evidencia: ninguna en evidencias.md; E-002/E-003 no cubren `redes.conf` ni el
  config generado.
- Hecho: NO VERIFICADA.
- Inferencia: ninguna.
- Comprobación serie (petición 13): `cut -d'|' -f1
  /opt/orangepi-repeter/configs/redes.conf` (solo SSIDs, sin claves) y
  `grep -E 'ssid=|bssid='` del config generado de `wpa_supplicant`.
- Resolver con: registrar la lectura sin secretos y corregir si cambió.
- Estado: ABIERTA.

## D-025 · BSSID del repetidor y tabla de medición sin fecha · ABIERTA
- Afirmación: `docs/04-repetidor.md:159-160` (BSSID del repetidor
  `94:23:72:0F:22:62` como criterio de distinción) y tabla
  `docs/04:102-105` (BSSID/canal/señal de router y repetidor).
- Evidencia: no hay evidencia registrada de la MAC de `wlan0`; la tabla no
  tiene fecha de medición (a diferencia de `docs/04:65`, que sí la tiene).
- Hecho: NO VERIFICADA la MAC; la tabla es un dato puntual presentado como
  referencia vigente.
- Inferencia: la MAC probablemente sea la correcta (coincide con
  `docs/05:262,448`), pero ninguna evidencia la confirma hoy.
- Comprobación serie (petición 12): `cat /sys/class/net/wlan0/address`.
- Resolver con: confirmar y fechar la tabla, o marcarla como histórica.
- Estado: ABIERTA.

---

## Resoluciones de la IA A (2026-10-22, tras verificar por serie)

| ID | Estado | Resolución |
| --- | --- | --- |
| D-001 | RESUELTA | Kernel real 6.18.44 (E-001). README.md corregido. |
| D-002 | RESUELTA | Armbian26.8.3 bookworm (E-013). README.md corregido; codename bookworm se mantenía. |
| D-003 | RESUELTA | Uplink = AIC8800D80 `wlxc83a35ae2b24`; RT3070 vivo en reserva (E-003 + usuario). README.md, docs/01 y docs/04 corregidos. |
| D-004 / D-016 | RESUELTA | IP hoy `192.168.0.20` (E-002), DHCP. README.md, README-ESTABLE.md, comandos.txt, README-DEPLOY.md, docs/00 y docs/04 corregidos con marca de "hoy"; HOST de desplegar.sh documentado como posible desfase con override. |
| D-005 | RESUELTA | Residuo eliminado de comandos.txt. |
| D-006 | RESUELTA (desplegada) | Hardcodeo confirmado en repo y placa (E-005, E-014) con impacto funcional (E-015, E-022); corregido por detección por candidatos (E-025) y desplegado el 23-oct-2026 con verificación en vivo (E-032). Documentado como hallazgo 19 en docs/05. |
| D-007 | RESUELTA | README.md ya no promete "todo verificado"; describe la auditoría del22-oct-2026. |
| D-008 | RESUELTA | WiFi interno = Unisoc UWE5622 (E-017: modalias `platform:unisoc_wifi`). "XR829" corregido en README.md. |
| D-009 | RESUELTA | Consola a115200 (E-012: stty115200, cmdline `console=ttyS0,115200`). README.md, README-ESTABLE.md y comandos.txt corregidos; docs/01 ya estaba bien. |
| D-010 | RESUELTA | El arranque canónico del README redirige a `opi-daemon.err`; la sesión activa usó otro nombre de redirección (`opi-serial-daemon.log`). Sin impacto funcional; se documenta el nombre real en E-010. |
| D-011 | RESUELTA | Aproximaciones aceptadas: medición del arranque21-oct coherente (~40 s; N2→N3 ver E-023). Los textos ya usan "~" y rangos. |
| D-012 | RESUELTA (documentada) |33 comandos confirmados en repo y placa (E-008, E-020); los2 rotos por D-006 documentados en README.md y hallazgo19. |
| D-013 | RESUELTA | Conteo corregido a "tres drivers probados" + AIC sin probar en bridge (README.md, docs/01, docs/04). Propiedad del driver AIC queda NO VERIFICADA (prueba destructiva, requiere autorización). |
| D-014 | RESUELTA | No hay contradicción real: README.md lista3 bugs cerrados (12/13 y latencia); docs/05 lista otros3 pendientes distintos. E-015 confirma que los bugs de estado de la web siguen abiertos hoy. |
| D-015 | RESUELTA | Ancla del hallazgo17 corregida en README.md. |
| D-017 | RESUELTA | docs/01 corregido: la clave del proyecto sí está en el repo por diseño (README-ESTABLE, comandos.txt); docs/01 ya no afirma lo contrario. |
| D-018 | RESUELTA | Todo verificado (E-020, E-021): enabled/oneshot, logs existentes, regdom/clock enabled, orangepi-red disabled, orangepi-hotspot masked. |
| D-019 | RESUELTA | Interfaz corregida en comandos.txt, docs/00, docs/06 y README-DEPLOY.md. En docs/05 los comandos con la interfaz vieja pertenecen a registros históricos y se marcan como tales donde corresponde. |
| D-020 | RESUELTA | `jose` está en `systemd-journal`; journalctl sin sudo funciona (E-021). comandos.txt queda correcto. |
| D-021 | RESUELTA | Modo/banda/SSID fijados con `modo.conf` + iw en aire (E-002, E-019, E-022): hoy `ssid_indep`,5 GHz canal36, `ARRIS-72F2 2DO PISO`. docs/04 y docs/05 (verificación del hallazgo16) corregidos; bloque de ejemplo rotulado. |
| D-022 | RESUELTA (decisión del usuario) | El usuario decide mantener el `psk` en claro en docs/04: es la política de este laboratorio. Queda registrado como aceptación explícita, no como omisión. |
| D-023 | RESUELTA | Líneas de limitación de docs/04 corregidas al AIC8800D80, conservando la limitación de banda (E-003:2437 MHz). |
| D-024 | RESUELTA | Tres redes en `redes.conf`: `ARRIS-72F2` (ancla), `UNET-PARRA`, `Megacable-8B30` (solo SSIDs leídos). docs/04 corregido. |
| D-025 | RESUELTA | MAC de `wlan0` = `94:23:72:0f:22:62` confirmada (E-022). Tabla de docs/04 conservada como medición puntual. |

---

## Pase 2 — IA B (README-DEPLOY.md y docs/00,01,02,03,05,06 en estado actual)

## D-026 · Dominio regulatorio: docs/05 afirma MX persistente, el dispositivo reporta US · ABIERTA
- Afirmación: `docs/05-hallazgos-y-problemas.md:197-207` (6b) describe la
  resolución `sudo iw reg set MX` como "Persistente con `regdom.service`
  (enabled)", y `docs/05:308-309` lista "el dominio regulatorio (`MX`)" entre
  los resueltos.
- Evidencia: E-016 (`sudo iw reg get` → dominio global `country US`) y E-021
  (`regdom.service` enabled, o sea la unit corre y aun así el dominio es US).
  `README.md:40` y `README-ESTABLE.md:85` ya reconocen "`iw reg get` reporta
  `US`": docs/05 quedó como la única fuente que afirma MX vigente.
- Hecho: el dominio regulatorio global efectivo es US, no MX; la persistencia
  documentada no se cumple en el dispositivo.
- Inferencia (no afirmada): causas posibles (la unit falla en ejecución, otra
  pieza re-fija US después) — sin evidencia registrada.
- Comprobación serie (petición 14): `systemctl status regdom.service
  --no-pager -l; journalctl -u regdom.service -n 8 --no-pager; iw reg get`.
- Resolver con: registrar la salida de la unit, corregir docs/05 (6b y la lista
  de "Resueltos") al hecho, y determinar si MX es recuperable.
- Estado: ABIERTA.

## D-027 · comandos.txt:47 aún declara 38400 tras la corrección de D-009 · ABIERTA
- Afirmación: `comandos.txt:47` "si nada responde: cable TTL, 38400 — ver
  docs/01-placa-y-consola.md".
- Evidencia: E-012 (`stty` → `speed 115200 baud`, cmdline
  `console=ttyS0,115200`); contradice la propia línea `comandos.txt:9`
  (115200), `comandos.txt:10` y `docs/01-placa-y-consola.md:60`. La resolución
  de D-009 (tabla de resoluciones) declaró comandos.txt corregido.
- Hecho: la corrección de D-009 quedó incompleta; el residuo está justo en la
  línea de "EMERGENCIA", donde el baud equivocado hace fallar el acceso de
  último recurso.
- Inferencia: ninguna.
- Comprobación: E-012 ya resuelve el valor correcto; solo se necesita editar.
- Resolver con: cambiar 38400 → 115200 en `comandos.txt:47`.
- Estado: ABIERTA.

## D-028 · Residual de D-013: "tres drivers" sin la nota del AIC en README-ESTABLE y README-DEPLOY · ABIERTA
- Afirmación: `README-ESTABLE.md:58-59` ("Ninguno de los tres drivers de la
  placa permite bridge L2") y `README-DEPLOY.md:312-314` ("ninguno de los tres
  drivers de la placa deja crear un bridge L2").
- Evidencia: la resolución de D-013 corrigió `README.md:234`,
  `docs/01:39-40` y `docs/04:195-198`, que ya añaden "el driver del AIC8800D80
  nunca se probó en bridge"; E-017 (`aic8800_fdrv` cargado = cuarto driver en
  servicio). Esos dos documentos quedaron fuera de la corrección.
- Hecho: dos fuentes siguen presentando "tres drivers" como inventario completo,
  contradiciendo la versión corregida de README.md.
- Inferencia: ninguna.
- Comprobación: ninguna serie (contradicción documental).
- Resolver con: aplicar la misma redacción ya usada en `README.md:234`.
- Ampliación B-02 (2026-10-22): la misma afirmación de "tres drivers" aparece
  también en `README-API.md:207-209` y en los comentarios de
  `scripts/iniciar-hotspot.sh:13-17` y `:63-65` ("los tres drivers wifi de la
  placa"; el caso `misma_ip` del script también enumera solo rt2800usb, Unisoc
  y rtl8192eu). El código del AIC nunca se probó en puente (docs/04:195-198 lo
  admite). Verificado en B-02 que `README-DEPLOY.md:312` sigue intacto.
- Estado: ABIERTA.

## D-029 · docs/00: árbol del repo desactualizado (sin docs/06, sin internal/ ni módulos del frontend) · ABIERTA
- Afirmación: `docs/00-mapa-de-navegacion.md:40-47` (el árbol termina en
  docs/05 con "hallazgos 1…18"), `docs/00:37-39` (backend = `main.go` +
  README-API.md), `docs/00:68-73` (frontend = solo `index.html`).
- Evidencia: existe `docs/06-mantenimiento-del-sistema.md` (citado en
  `README.md:84` y en el índice de README-ESTABLE); `docs/05:774` ya es el
  hallazgo 19 (el conteo "1…18" está superado); `README.md:187-197` muestra
  `internal/` (auth, config, models, service, handlers) y
  `README-DEPLOY.md:16` lista `index.html`, `styles.css` y 6 módulos JS.
- Hecho: el mapa de navegación no muestra piezas que existen y fija un conteo
  de hallazgos superado.
- Inferencia: ninguna.
- Comprobación: ninguna serie.
- Resolver con: actualización mínima del árbol (docs/06, internal/, módulos del
  frontend, "hallazgos 1…19" o referencia sin conteo).
- Estado: ABIERTA.

## D-030 · docs/00:62 describe redes.conf con dos redes; hay tres · ABIERTA
- Afirmación: `docs/00-mapa-de-navegacion.md:62` "redes de subida:
  SSID|CLAVE|BSSID (ARRIS + UNET)".
- Evidencia: resolución de D-024 (tres redes: `ARRIS-72F2`, `UNET-PARRA`,
  `Megacable-8B30`, solo SSIDs leídos) y `docs/04-repetidor.md:92-93`, ya
  corregido con las tres.
- Hecho: docs/00 quedó fuera de la corrección de D-024 y omite la red de
  respaldo nueva.
- Inferencia: ninguna.
- Comprobación: D-024 ya la cubrió (petición 13).
- Resolver con: corregir la glosa a las tres redes.
- Estado: ABIERTA.

## D-031 · docs/00:113 recomienda un comando que imprime claves en claro · ABIERTA
- Afirmación: `docs/00-mapa-de-navegacion.md:113` en la tabla "Quiero ver la
  Orange": `sudo cat /opt/orangepi-repeter/configs/{modo.conf,redes.conf}`.
- Evidencia: `README-DEPLOY.md:25,238` (redes.conf contiene claves en claro,
  por eso está en 600); mandato 4 (los comandos de verificación no deben
  imprimir secretos); `docs/04:100-106` documenta que cada línea lleva el psk.
- Hecho: el comando tal cual vierte las claves de subida a la terminal (y de ahí
  a historial, scrollback o logs capturados).
- Inferencia: riesgo de exposición al copiar la salida — plausible, no medido.
- Comprobación: ninguna serie (el defecto es del comando documentado).
- Resolver con: sustituir por `cut -d'|' -f1 .../redes.conf` (solo SSIDs) y
  `cat modo.conf`, conservando la utilidad de la fila.
- Estado: ABIERTA.

## D-032 · docs/00:115 recomienda `wl -i`, herramienta sin verificar en esta placa · ABIERTA
- Afirmación: `docs/00-mapa-de-navegacion.md:115` "Drivers / interfaces wifi:
  `./opi.sh "wl -i; ls /sys/class/net"`".
- Evidencia: E-006 (en la sesión serie ni siquiera `iw` está en el PATH
  no-root) y E-017 (drivers de esta placa: unisoc, aic8800, rt2800usb,
  rtl8192eu — ninguno Broadcom); no hay evidencia de que el binario `wl` exista
  en la placa (`wl` es una utilidad de los drivers Broadcom/brcmfmac).
- Hecho: NO VERIFICADA la existencia de `wl`; si no existe, la fila falla y el
  usuario pierde tiempo en emergencia.
- Inferencia: es probable que no exista (ningún driver Broadcom en la placa),
  pero no está comprobado.
- Comprobación serie (petición 15): `command -v wl || echo sin-wl`.
- Resolver con: si `wl` no existe, reemplazar por `iw phy` / `ip -br a`.
- Estado: ABIERTA.

## D-033 · docs/00:14 usa `sshpass -p` con la clave en argv; comandos.txt usa `sshpass -e` · ABIERTA
- Afirmación: `docs/00-mapa-de-navegacion.md:14` recomienda
  `sshpass -p '<clave-del-proyecto>' ssh jose@<ip-uplink>` (valor no reproducido
  aquí).
- Evidencia: `comandos.txt:7` usa el patrón `sshpass -e` con `SSHPASS` en el
  entorno; la forma `-p` deja la clave en la línea de comandos, visible en `ps`
  y en el historial de shell de esta misma máquina.
- Hecho: los dos documentos prescriben prácticas incompatibles para el mismo
  acceso; `-p` expone la clave a cualquier proceso local durante la ejecución.
- Inferencia: riesgo acotado a la laptop (usuarios de la misma sesión); no se
  observó exposición real.
- Comprobación: ninguna serie.
- Resolver con: alinear docs/00 al patrón `-e` de comandos.txt (referido como
  "la clave del proyecto", sin reproducir el valor).
- Estado: ABIERTA.

## D-034 · docs/01: tabla de hardware con celdas sin respaldo en esta auditoría · ABIERTA
- Afirmación: `docs/01-placa-y-consola.md:5-6` ("Todo lo de esta página está
  verificado contra la placa, salvo lo marcado como no verificado") con la tabla
  de hardware: AIC8800D80 "2.4 + 5 GHz" (`docs/01:30`), RAM "lo confirma
  `DRAM: 4096 MiB`" (`docs/01:17`), "16 MB SPI flash" (`docs/01:18`),
  "Bluetooth 5.0" (`docs/01:21`), video (`docs/01:22`).
- Evidencia: E-003 solo asocia al AIC por 2437 MHz (2.4 GHz); no hay evidencia
  de su banda de 5 GHz ni de los modos que declara el phy. RAM/SPI/BT/video no
  aparecen en E-001..E-024. Verificado en cambio en esta auditoría: el adaptador
  de serie (E-024, CP210x 10c4:ea60) y los permisos del puerto.
- Hecho: NO VERIFICADAS esas celdas en esta auditoría (la promesa de docs/01
  parece apoyarse en sesiones anteriores no registradas aquí).
- Inferencia: 4 GiB y las especificaciones de video/BT son plausibles como datos
  de fabricante; no están medidas.
- Comprobación serie (petición 16): bandas y modos del phy del AIC
  (`iw phy` sobre el phy de `wlxc83a35ae2b24`) y `grep MemTotal /proc/meminfo`.
  SPI/BT/video pueden quedar como especificación de fabricante marcada como tal.
- Resolver con: completar la verificación o marcar las celdas pendientes con la
  convención "no verificado" que ya usa el propio documento (p. ej. UART5).
- Estado: ABIERTA.

## D-035 · `console=both` afirmado como verificado; E-012 solo registra `console=ttyS0,115200` · ABIERTA
- Afirmación: `docs/01-placa-y-consola.md:131-133` ("ya se verificó que
  `/boot/armbianEnv.txt` tiene `console=both` y que `serial-getty@ttyS0.service`
  está activo") y `docs/03-diagnostico.md:18` (Consola "`console=both`").
- Evidencia: E-012 confirma el getty serial activo y la cmdline
  `console=ttyS0,115200`; la lectura de `/boot/armbianEnv.txt` (que pedía la
  petición 1) no quedó registrada en evidencias.md. Con solo cmdline, la única
  consola visible es la serie — el síntoma esperable de `console=both` sería
  ver también la consola de video en la cmdline.
- Hecho: `serial-getty@ttyS0` VERIFICADO (E-012); la parte "`console=both`" NO
  VERIFICADA en esta auditoría.
- Inferencia: posible desfase entre armbianEnv y la cmdline real; no afirmado
  sin leer el archivo.
- Comprobación serie (petición 15): `grep -E '^console' /boot/armbianEnv.txt`.
- Resolver con: leer el archivo y alinear docs/01/docs/03 al valor real.
- Estado: ABIERTA.

## D-036 · docs/03 presentado como diagnóstico actual, sin fecha y con estados superados · ABIERTA
- Afirmación: `docs/03-diagnostico.md:3-4` ("Qué se encontró en la placa. Todo
  verificado con comandos") sin fecha: tabla de sistema con Armbian 26.5.1 /
  kernel 6.18.33 (`docs/03:11-12`), "Estado de red: nada configurado"
  (`docs/03:28-41`), tabla de radios con 3 phys y sin el AIC8800D80
  (`docs/03:45-56`), último login/estado de la notebook (`docs/03:119-122`).
- Evidencia: E-001 (6.18.44) y E-013 (26.8.3); E-002/E-017 (red configurada:
  uplink `wlxc83a35ae2b24` con IP, AP en `wlan0`); `docs/06:5` (el upgrade a
  26.8.3/6.18.44 ocurrió el 2026-10-02); docs/01:30 y docs/04:60 (AIC en
  servicio).
- Hecho: el contenido corresponde a la sesión inicial (previa al upgrade del
  2026-10-02 y al cambio de subida); sin fecha se lee como estado actual y
  contradice README.md y docs/04.
- Inferencia: D-003 ya preveía la marca de HISTÓRICA para este caso; aplica aquí.
- Comprobación: E-001/E-013/E-002 ya aportan el estado real.
- Resolver con: fecha de la sesión de diagnóstico + marca de "histórico" en la
  cabecera y en los bloques de estado, apuntando a docs/04 para el hoy.
- Estado: ABIERTA.

## D-037 · docs/05 conserva el RT3070 como subida (hallazgo 9) y un comando de verificación con la interfaz vieja (hallazgo 3) · ABIERTA
- Afirmación: `docs/05:261` (tabla del hallazgo 9: RT3070 con rol "**subida**"),
  `docs/05:267-271` ("Por qué el RT3070 va de subida…"), `docs/05:82`
  (`sudo iw dev wlx000c43af05e7 link` como "cómo verificar de verdad" la
  asociación de la subida) y los contadores NAT del hallazgo 12
  (`docs/05:330-332`) sobre esa misma interfaz.
- Evidencia: docs/04:60-61 (AIC8800D80 es la subida; RT3070 en reserva), E-003
  y E-017; E-022 (`sudo iw dev wlx000c43af05e7 link` → `No such device (-19)`).
  La resolución de D-019 marcó como históricos los comandos con la interfaz
  vieja "donde corresponde", pero estos tramos siguen en presente.
- Hecho: el rol del RT3070 y el comando de verificación del hallazgo 3 quedaron
  obsoletos; ejecutar hoy ese "cómo verificar" fallaría (E-022).
- Inferencia: los contadores NAT (330-332) son un registro de una sesión pasada
  y pueden conservarse si se fechan.
- Comprobación: E-022 ya documenta el fallo del comando.
- Resolver con: marca histórica en el hallazgo 9 (o tabla con columna de fecha)
  y actualización del comando de docs/05:82 al patrón de candidatos que ya usan
  los scripts y docs/06:52.
- Estado: ABIERTA.

## D-038 · README-DEPLOY: frases ilegibles en la sección de reglas de la UI · ABIERTA
- Afirmación: `README-DEPLOY.md:174` ("Mejor una tarjeta con tres números
  certaines que cuatro con uno inventado") y `README-DEPLOY.md:190-193` ("/api/
  status tarda ~0.7 s… Si eso lo sube mucho, el jitter y el consumo de Better
  Place el consumo en su propio endpoint, para que el tablero no espere…").
- Evidencia: lectura directa: "certaines" es una palabra ajena al texto y la
  frase de 192-193 está fusionada/truncada (mezcla dos ideas: mover el jitter y
  mover el consumo; "Better Place" no se define en ningún documento del repo).
  E-018 midió 2.87 s en /api/status, coherente con el "2.9 s medidos" que la
  misma línea ya incluye.
- Hecho: dos pasajes no transmiten un significado unívoco (defecto de redacción
  que deja una recomendación técnica inentendible).
- Inferencia: la recomendación original era probablemente "mover jitter y
  consumo a su propio endpoint"; no se reescribe sin entenderlo.
- Comprobación: ninguna serie.
- Resolver con: reescribir ambas frases con el sentido recuperado (solo
  redacción; los números ya tienen marca de fecha).
- Estado: ABIERTA.

## D-039 · Secretos del dispositivo en archivos con permisos 644 (E-019), sin cubrir por la política documentada · ABIERTA
- Afirmación: `README-DEPLOY.md:238` ("El archivo `redes.conf` queda en `600`
  (contiene claves en claro)") y `comandos.txt:39` ("permisos 600") — cierto
  para el archivo vigente, pero la documentación no menciona ningún otro archivo
  con secretos.
- Evidencia: E-019 (`ls -la .../configs/`): `redes.conf.bak` y
  `redes.conf.bak2` del 28-jul en 644 "con contenido que incluye claves", y
  `hostapd.conf` en 644 con la clave del AP en claro.
- Hecho: en el dispositivo hay archivos con secretos legibles por cualquier
  usuario (644), además del 600 documentado.
- Inferencia: riesgo local de lectura por otros usuarios de la placa; no se
  observó uso indebido.
- Comprobación: E-019 ya lo registró; petición 17 da el inventario completo
  (`stat -c '%a %n' .../configs/*`).
- Resolver con: escalar al usuario (cambiar permisos o borrar respaldos es
  alteración del dispositivo) y, en paralelo, dejar la política de permisos
  documentada completa.
- Estado: ABIERTA.

## D-026..D-039 · Resoluciones de la IA A (2026-10-22, peticiones 14-17)

| ID | Estado | Resolución |
| --- | --- | --- |
| D-026 | RESUELTA (hecho corregido en docs) | La unit corre `iw reg set MX` con exit0 en cada boot pero el dominio efectivo sigue siendo US (E-026). Causa de la re-fijacion a US no confirmable en solo lectura. Correccion de docs/05 (6b y lista "Resueltos") PENDIENTE hasta que la IA B cierre B-02 (docs/05 esta en su alcance). |
| D-027 | RESUELTA | 38400 → 115200 en comandos.txt:47 (E-012). |
| D-028 | RESUELTA PARCIAL | README-ESTABLE corregido con la redaccion de README.md:234; README-DEPLOY:312 pendiente de B-02. |
| D-029 | RESUELTA | Arbol de docs/00: internal/, modulos del frontend, docs/06 y "hallazgos 1…19"; nota en el arbol /opt/webui. |
| D-030 | RESUELTA | Glosa de redes.conf con las tres redes (E-028/D-024). |
| D-031 | RESUELTA | Fila de docs/00 ahora usa `cut -d'|' -f1` (solo SSIDs) + `cat modo.conf`. |
| D-032 | RESUELTA | `wl` NO existe en la placa (E-027: `sin-wl`); fila de docs/00 corregida a `/usr/sbin/iw phy; ls /sys/class/net`. |
| D-033 | RESUELTA | docs/00:14 alineado al patron `sshpass -e` con `SSHPASS`, sin reproducir el valor. |
| D-034 | RESUELTA PARCIAL | Verificado: bandas del AIC (2.4 + 5, E-028), MemTotal4013584 kB, bandas de wlan0. Marcados como *no verificado en esta auditoría*: SPI flash, Bluetooth, video. docs/01 actualizado. |
| D-035 | RESUELTA | `console=both` leido en /boot/armbianEnv.txt (E-027); docs/01:132 y docs/03:18 correctos. `opi-serial.service` no existe y docs/02 ya lo afirma. |
| D-036 | RESUELTA | docs/03 marcado como relevamiento historico (fecha de git: 2026-10-02, previo al upgrade) con notas en cabecera, estado de red y radios, apuntando a README/docs/04/docs/05. |
| D-037 | PENDIENTE (B-02) | Correccion en docs/05 (RT3070 como subida + comando con interfaz vieja) espera a que la IA B cierre B-02. |
| D-038 | PENDIENTE (B-02) | Frases ilegibles de README-DEPLOY quedan para el pase posterior a B-02 (archivo en su alcance). |
| D-039 | RESUELTA (documentada) | Inventario de permisos medido (E-028): secretos en 644 confirmados (hostapd.conf y backups antiguos). Queda como recomendacion al usuario hacer chmod644→600 en esos archivos (cambio en la placa, fuera del alcance de solo lectura). |

## D-040 · Fix del hallazgo 19 en el repo sin deploy; los documentos mezclan el estado de la placa con el del repo · ABIERTA
- Afirmación: docs/05:796-801 ("Solución pendiente... recompilar/reinstalar con
  web/desplegar.sh. Requiere autorización explícita para redeploy") y cierre
  docs/05:833-835 ("Hallazgo abierto... el backend y la web usan la interfaz
  antigua del uplink"); docs/04:87-90 ("el backend web todavía asume la interfaz
  antigua"); README.md:128 ("hoy los dos comandos de la subida... fallan");
  README-DEPLOY.md:268-269 ("hoy la web informa sin_asociacion todo el tiempo
  por el hallazgo 19"). En el sentido contrario, README-API.md:110-117 y
  README-API.md:132-134 y README-DEPLOY.md:137-138,213-215 ya describen el
  comportamiento posterior al fix (`servicio_detenido`, `not-found` como avería).
- Evidencia: E-025/A-07 (fix del hallazgo 19 autorizado "en repo, sin deploy",
  verificado con `go vet`, `go test`, `go build`); working tree con config.go,
  service.go, terminal.go y redes.go modificados y sin commitear (git status,
  mtimes 20:25-20:28 del 2026-10-22); las citas de docs/05:780-781 quedaron
  obsoletas tras el fix (config.go:18 hoy es IfAP, IfSubida ya no es constante
  sino función en config.go:56, service.go:16 hoy es LogRepetor); E-014/E-015 y
  E-022: la placa sigue con el binario y el fuente pre-fix; grep en los docs de
  producto no encuentra ninguna nota de "fix en repo sin desplegar".
- Hecho: el fix existe solo en el repo, los docs de producto no lo reflejan ni
  señalan el estado intermedio, y las citas de líneas del hallazgo 19 ya no
  corresponden al archivo actual.
- Inferencia: el comportamiento que README-API documenta aplica recién después
  de un deploy que sigue sin autorizar.
- Comprobación serie (petición 19): en la placa, `grep servicio_detenido` y
  `grep repiter` sobre el fuente desplegado, más `salud.servicio` de `/api/status`.
- Resolver con: nota explícita en docs/05/docs/04/README ("fix en repo sin
  desplegar (A-07); hasta el deploy la placa se comporta como..."), actualizar
  las citas de líneas, y que el usuario decida el deploy.
- Estado: ABIERTA.

## D-041 · Typo `orangepi-repiter` en `config.Servicio` (HEAD): el chequeo `salud.servicio` apuntaba a una unidad inexistente · RESUELTA (inferencia corregida)
- Afirmación: README-DEPLOY.md:213 espera `salud.servicio` = `active` en la
  placa; README-API.md:110-114 documenta `not-found` como uno de los estados y
  como avería.
- Evidencia: `git show HEAD:web/backend/internal/config/config.go` línea 17:
  `Servicio = "orangepi-repiter"`; HEAD service.go:324 ejecuta
  `systemctl is-active "+config.Servicio` con esa constante, o sea con el nombre
  malo (la constante local `Servicio = "orangepi-repeter"` de service.go:15
  estaba sin usar); web/frontend/network.js:300 trata `not-found` como avería y
  lo suma a las incidencias del panel; handlers.go:128 y redes.go:194 siempre
  usaron el literal correcto `orangepi-repeter` (el reinicio manda, el chequeo
  estaba mal); el typo está corregido en el working tree (diff HEAD: `-repiter`
  `+repeter`) pero E-025/A-07 no lo menciona.
- Hecho: en HEAD (2026-10-02 20:52) el chequeo de salud apuntaba a un nombre de
  unidad inexistente.
- Inferencia (respaldada por E-014: binario del 2026-10-02, posterior al
  commit): la placa hoy devuelve `not-found` para `salud.servicio` aunque el
  servicio esté activo, y el panel lo marcaría como avería; además nadie
  registró cuándo ni por qué se corrigió el typo.
- Comprobación serie (petición 19): `grep repiter` en el fuente desplegado,
  `systemctl is-active orangepi-repiter orangepi-repeter` y `salud.servicio` de
  `/api/status` con sesión.
- Resolver con: incluir el typo en el registro de E-025 y desplegar; verificar
  que el panel deje de marcar Servicio.
- Estado: ABIERTA.

## D-042 · Rollback automático documentado en tres archivos, sin implementación en ningún commit · ABIERTA
- Afirmación: README.md:127 ("Si la placa no vuelve, hace rollback solo");
  README-DEPLOY.md:271-275 ("si la placa no vuelve a estar sana en ~2 min el
  backend hace rollback solo... es la red de seguridad"); README-API.md:202-203
  (POST /api/modo aplica "con reinicio del servicio y rollback... restaura el
  modo anterior").
- Evidencia: grep `rollback|revert|deshacer|restaurar` en web/ = 0 resultados
  en el working tree y en HEAD; `git log -S rollback --all -- web/` solo toca
  READMEs (243f6b6 README-API.md, 6575d70 web/README.md), nunca código;
  web/frontend/network.js:402-417 `esperar()` reintenta 31 veces cada 3 s
  (~93 s) y termina en "La placa no ha respondido" sin restaurar nada;
  handlers.go PostModo solo reinicia el servicio y devuelve `"anterior"`, que
  nadie consume (grep en frontend).
- Hecho: no existe rollback en la historia del código; el único "mecanismo" es
  el respaldo manual de README-DEPLOY §6 (desplegar.sh sí crea
  backup-deploy-AAAAMMDD-HHMMSS, verificado en desplegar.sh:33-38).
- Comprobación serie: no requerida (hecho local).
- Resolver con: quitar la afirmación de los tres archivos o implementar el
  rollback y probarlo con el mock.
- Estado: ABIERTA.

## D-043 · `uplink_if` fijado a mano se borra en cada guardado desde la web; los scripts lo presentan como precedencia permanente · ABIERTA
- Afirmación: scripts/conectar-wifi.sh:32-37 y scripts/iniciar-hotspot.sh:39-42
  ("uplink_if en modo.conf lo fija; si no, auto-detecta") y config.go:29-31 lo
  presentan como la precedencia de la interfaz de subida; ningún documento de
  producto explica su ciclo de vida.
- Evidencia: config.go EscribirKV (líneas 124-142) reescribe modo.conf SOLO con
  las claves de OrdenModo (líneas 95-98), que no incluye `uplink_if`; PostModo
  llama a EscribirModo en cada guardado desde la web (handlers.go:116), así que
  un `uplink_if` escrito a mano desaparece y la interfaz vuelve a
  autodetectarse; el único aviso es la cabecera genérica del archivo
  (config.go:127: "Editar a mano se pierde en el próximo guardado").
- Hecho: el mecanismo documentado en los scripts es temporal y no está
  documentado como tal; el backend no tiene ninguna ruta que escriba
  `uplink_if`.
- Inferencia: alguien que fije la interfaz a mano tendrá un comportamiento
  distinto al esperado tras el próximo cambio de modo/redes desde la web.
- Comprobación serie: no requerida (hecho de código).
- Resolver con: incluir `uplink_if` en OrdenModo (y en el cuerpo de PostModo),
  o documentar que el pin solo dura hasta el próximo guardado desde la web.
- Estado: ABIERTA.

## D-044 · "El AP y la web no se caen al guardar" contradice iniciar-hotspot.sh (pkill de hostapd/dnsmasq en cada reinicio) · ABIERTA
- Afirmación: README-DEPLOY.md:240 ("La reasociación toca solo la interfaz de
  subida y su wpa_supplicant; el AP y la web no se caen"); README-API.md:269-271
  (misma razón: "conectar-wifi.sh solo toca la interfaz de subida... nunca wlan0
  ni hostapd"); redes.go:190 y redes.go:218 (nota que devuelve la API al
  usuario: "la red del punto de acceso no se cae"). Choca con README.md:127,
  README-DEPLOY.md:271 y web/frontend/app.js:81,252, que sí admiten "la red se
  interrumpe entre 15 y 30 segundos".
- Evidencia: guardar o borrar redes (redes.go:194) y cambiar de modo
  (handlers.go:128) ejecutan `systemctl restart orangepi-repeter`; la unit
  oneshot (E-020) corre conectar-wifi.sh y después iniciar-hotspot.sh, que hace
  `pkill` de hostapd y dnsmasq (líneas 123-124), regenera hostapd.conf,
  hace flush de la IP de wlan0 (línea 161), relanza hostapd con `sleep 2`
  (líneas 164-165) y desarma/rearma el NAT (líneas 131-136 y 213-226): en cada
  guardado el AP deja de emitir (los clientes se desconectan) y se corta también
  la salida a Internet de los clientes, además del corte de subida que
  README-API sí admite. La web (orangepi-webui) no se reinicia: esa parte de la
  afirmación sí es cierta.
- Hecho: el `pkill` y el relanzado están en el código del repo; la afirmación
  "no se caen" es falsa para el AP en la práctica.
- Inferencia: la duración exacta del corte no está medida.
- Comprobación serie (petición 18): `grep 'hostapd OK' en
  /var/log/repetidor.log` + `uptime -s`; más de un "hostapd OK" posterior al
  último arranque confirma el rebote con cada guardado.
- Resolver con: corregir los tres textos y las notas de redes.go, o hacer
  iniciar-hotspot.sh idempotente (no matar hostapd cuando hostapd.conf no
  cambió).
- Estado: ABIERTA.

## D-045 · Valores reales de la clave del proyecto commiteados en cuatro archivos del repo · ABIERTA
- Afirmación: docs/00:14 usa `<clave-del-proyecto>` y README-DEPLOY.md:38 usa
  `export SSHPASS='tu clave de ssh'` (patrón documentado: la clave no queda en
  argv ni en el historial); README-DEPLOY.md:60-64 solo lista `sshpass` como
  requisito.
- Evidencia (file:línea, sin reproducir el valor): web/desplegar.sh:18 lleva la
  clave del proyecto como valor por defecto de SSHPASS; comandos.txt:7 la
  imprime junto al patrón -e; scripts/iniciar-hotspot.sh:54 la usa como clave
  por defecto del AP en modo independiente; docs/00:31 la muestra en la fila de
  opi-login.sh (usuario/clave del login serial). README-DEPLOY.md:75 la publica
  a propósito para el mock local.
- Hecho: hay cuatro archivos del repositorio con el valor en claro (más el mock
  declarado local).
- Inferencia: riesgo si el repo se comparte o se publica; no se observó uso
  indebido.
- Comprobación serie: no aplica (es del repo). Complemento (petición 21):
  `stat -c '%a %n' /tmp/wpa_supplicant.conf` para los permisos del generado en
  la placa (solo modos y nombre).
- Resolver con: reemplazar los valores por placeholder/env obligatorio en los
  cuatro archivos y, si el repo es compartido, rotar la clave (decisión del
  usuario). El valor no se reproduce en esta auditoría a propósito.
- Estado: ABIERTA.

## D-046 · README-API.md: la IP "hoy" del uplink contradice a los demás documentos y dos erratas internas · ABIERTA
- Afirmación: README-API.md:124 dice que el uplink está "hoy 192.168.0.8, antes
  192.168.0.19"; README-DEPLOY.md:62-63, comandos.txt:7 y docs/00:14 dicen que
  hoy es 192.168.0.20 (y antes .8/.19). Además README-API.md:185 documenta el
  body de POST /api/modo como `"modo":"same_ssid|ssid_indep"` contra
  `"mismo_ssid"` en su propio ejemplo de línea 191 y en el código
  (config.go:82, handlers.go), y README-API.md:131 dice "con la placa
  associates al router" (errata).
- Evidencia: lectura de los cuatro archivos citados; la IP del uplink la asigna
  DHCP por host (documentado en README-DEPLOY.md:60-64).
- Hecho: contradicción interna de la IP "hoy" entre documentos de la misma
  entrega, y dos erratas en el contrato de la API.
- Inferencia: ninguna (contradicción textual directa).
- Comprobación serie: no requerida.
- Resolver con: alinear la IP de README-API.md (o eliminar la palabra "hoy") y
  corregir `same_ssid` → `mismo_ssid` y "associates" → "se asocia".
- Estado: ABIERTA.

## D-047 · "scripts/ espejo del deploy (verificado contra la placa)" sin respaldo tras la edición de hoy · ABIERTA
- Afirmación: docs/00:32 ("scripts/ <- espejo del deploy (verificado contra la
  placa)") y README.md:118 ("que en la placa están en
  /opt/orangepi-repeter/scripts/ y se reflejan en este repo").
- Evidencia: scripts/conectar-wifi.sh y scripts/iniciar-hotspot.sh están
  modificados en el working tree desde hoy 17:43-17:44 (git status: 19 y 13
  líneas distintas de HEAD, con la autodetección por candidatos y la espera de
  15 s), y web/desplegar.sh NO sincroniza scripts/ (solo frontend y backend
  bajo webui/, verificado en desplegar.sh:41-70); no hay ninguna evidencia de
  verificación md5 posterior a esa edición (E-005 y E-023 son anteriores o
  parciales).
- Hecho: la palabra "verificado" no está respaldada para el estado actual del
  repo; además el despliegue de scripts/ es por un canal que no es desplegar.sh.
- Inferencia: posible desfase repo-placa en scripts/ (no medido).
- Comprobación serie (petición 20): `md5sum /opt/orangepi-repeter/scripts/*.sh`
  en la placa, contra los md5 del repo en este momento:
  conectar-wifi.sh `7dfd5e413afdc69f628ee7f6aef8f62a`,
  iniciar-hotspot.sh `1ab024d2319bea5f5ce49c286814689d`.
- Resolver con: confirmar igualdad (y anexar los md5 a evidencias.md) o
  corregir la afirmación hasta que los scripts se sincronicen.
- Estado: ABIERTA.

## D-040..D-047 · Resoluciones de la IA A (2026-10-22, peticiones 18-21)

| ID | Estado | Resolución |
| --- | --- | --- |
| D-040 | EN CURSO | Confirmado en vivo (E-030): la placa sigue con el bug y los docs de producto aun no anotan el estado intermedio "fix en repo sin desplegar". Correccion de notas y citas de lineas asignada a A-03 (docs/05, docs/04, README.md, README-DEPLOY). El deploy queda a decision del usuario. |
| D-041 | RESUELTA (inferencia corregida) | E-029/E-030: la fuente desplegada NO tiene el typo y `salud.servicio` devuelve `active`. El typo vivio solo en el commit HEAD y ya esta corregido en el working tree. Se anota el typo y `esServicioDetenido` como parte del trabajo sin commitear previo (no de A-07). Impacto en placa: ninguno. |
| D-042 | ABIERTA (decision del usuario) | Evidencia de IA B solida: rollback no existe en ningun commit; solo respaldos manuales de desplegar.sh. Opciones: quitar la afirmacion de README.md/README-DEPLOY/README-API, o implementar el rollback. En espera del usuario. |
| D-043 | ABIERTA (decision del usuario) | Confirmado en codigo: EscribirKV+OrdenModo borran `uplink_if` en cada guardado web. Opciones: incluirlo en OrdenModo (codigo) o documentar que el pin dura hasta el proximo guardado. En espera del usuario. |
| D-044 | ABIERTA (decision del usuario) | Codigo: pkill de hostapd/dnsmasq en cada reinicio del servicio = el AP si se cae al guardar. Peticion 18 sin evento de guardado hoy (E-029): no hay evidencia empirica adicional; la web no se reinicia (parte cierta). Opciones: corregir los textos (README-DEPLOY:240, README-API:269-271, notas de redes.go) o hacer iniciar-hotspot.sh idempotente. En espera del usuario. |
| D-045 | RESUELTA (documentada) + decisiones aparte | E-031: `/tmp/wpa_supplicant.conf` en 644 en la placa. Claves en el repo (desplegar.sh, comandos.txt, iniciar-hotspot.sh, docs/00:31) por politica del usuario (misma linea de D-022). Recomendaciones: chmod 600 en placa (hostapd.conf, backups 644, wpa en /tmp) y, si el repo se publica, rotar la clave. |
| D-046 | RESUELTA | README-API: IP "hoy" alineada (o con la palabra "hoy" retirada), `same_ssid` → `mismo_ssid`, "associates" → "se asocia" (edicion A-03). |
| D-047 | RESUELTA | E-029: md5 de la placa == repo para los dos scripts (incluso con las ediciones de hoy). La afirmacion "espejo verificado" queda respaldada con fecha22-oct-2026. |

### Actualizacion de resoluciones tras las decisiones del usuario (22-oct-2026)

| ID | Estado | Resolución |
| --- | --- | --- |
| D-037 | RESUELTA | docs/05 actualizado: comando de verificación con `/usr/sbin/iw dev wlxc83a35ae2b24 link`, tabla del hallazgo 9 marcada como histórica, contadores NAT fechados. Verificado por B-03 en revision-b03.md. |
| D-038 | RESUELTA | README-DEPLOY:174 "certaines" → "ciertos"; :190-193 reescritos y alineados con la medición de ~1.4 s post-fix. Verificado por B-03. |
| D-040 | RESUELTA | Fix desplegado (E-032) y verificado en vivo: uplink arriba, motivo ok. Notas de producto actualizadas en docs/04, docs/05, README.md, README-DEPLOY y README-API. |
| D-041 | RESUELTA (inferencia corregida) | E-029/E-030: la fuente desplegada no tiene el typo y `salud.servicio` devuelve `active`. El typo vivió solo en el commit HEAD y ya está corregido en el working tree. Anotado también como parte del trabajo sin commitear previo (no de A-07). |
| D-042 | RESUELTA | Afirmacion de rollback automatico retirada de README.md, README-DEPLOY y README-API; queda el respaldo manual de desplegar.sh (§6) como proteccion real. |
| D-044 | RESUELTA | Textos corregidos en README-DEPLOY:240, README-API:269-271, README.md y notas de redes.go: al guardar, el AP si se cae ~15-30 s (pkill de hostapd); la web no se cae. |
| D-043 | RESUELTA (documentada) | Nota en docs/04: el pin `uplink_if` dura hasta el proximo guardado desde la web; la deteccion por candidatos es lo normal. |
| D-045 | RESUELTA (ejecutada) | chmod 600 aplicado y verificado en hostapd.conf + .bak, los backups 644 de redes.conf, modo.conf, independiente.conf y /tmp/wpa_supplicant.conf (E-032). Las claves en el repo quedan fuera de alcance de esta auditoría (el usuario autorizó el deploy y los chmod; no se tocó el repo más allá de los cambios ya registrados). |
| D-046 | RESUELTA | README-API: IP de ejemplo del uplink actualizada a `192.168.0.20/24`, "hoy" sustituido por la secuencia de IPs, `same_ssid` → `mismo_ssid`, "associates" → "se asocia"; residuo de "associates" en README-DEPLOY:134 corregido tras B-03. |
| D-047 | RESUELTA | E-029: md5 de la placa == repo para los dos scripts (incluso con las ediciones del 22-oct). La afirmacion "espejo verificado" queda respaldada con fecha. |
