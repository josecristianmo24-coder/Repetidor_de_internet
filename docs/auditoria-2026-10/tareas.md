# Registro de tareas

Formato: ID | Responsable | Alcance | Estado | Resultado | Evidencias
Estados: PENDIENTE · EN CURSO · BLOQUEADA · EN REVISIÓN · COMPLETADA ·
INFORMACIÓN FALSA · INFORMACION ACTUALIZADA

## Tareas de la IA A

### A-01 · Inventario inicial del proyecto y del dispositivo · COMPLETADA
Resultado: inventario.md escrito; estado base de la placa capturado
(E-001 a E-005, E-012 a E-023). Validado: servicios, interfaces, configs,
hardware USB, consola serie.

### A-02 · Verificación serie de las afirmaciones de los README · COMPLETADA
Resultado: afirmaciones de README.md, README-ESTABLE.md, comandos.txt y
docs/00,01,04,06 contrastadas contra el dispositivo (E-001..E-023). Resultado
consolidado en discrepancias.md (D-001..D-025 con su sección de resoluciones).

### A-03 · Corrección documental con cambios mínimos · COMPLETADA
Corregidos: README.md, README-ESTABLE.md, comandos.txt, README-DEPLOY.md,
README-API.md, docs/00, docs/01, docs/04, docs/05, docs/06. Incluye las
decisiones del usuario (D-022 psk en claro por diseño; D-042 sin rollback;
D-044 textos del rebote del AP; D-043 pin documentado) y el estado
post-deploy del hallazgo19 (fix desplegado y verificado en vivo, E-032).

### A-04 · Actualización de Graphify y validación · COMPLETADA
`graphify update .` ejecutado tras el fix del hallazgo19 y de nuevo tras las
ediciones finales: 608 nodos, 1064 aristas, 58 comunidades. Health check sin
errores. Dependía de A-03: cumplido.

### A-05 · Revisión final y informe · COMPLETADA
Todos los cambios revisados (B-01..B-05) y consolidados en informe-final.md.
Correcciones de B-03/B-04 aplicadas y verificadas; límite del grafo (nodos
semánticos stale sin API key) documentado.

## Tareas de la IA B

### B-01 · Revisión independiente de la documentación · COMPLETADA
Alcance: leer README.md, README-ESTABLE.md, README-DEPLOY.md, comandos.txt y
docs/00..06. Identificar afirmaciones técnicas que necesitan verificación contra
el dispositivo y contradicciones internas entre documentos.
Acciones prohibidas: editar cualquier archivo fuera de esta carpeta; ejecutar
comandos contra la placa; usar git.
Registro: añadir hallazgos a discrepancias.md (con ID D-xxx, fuente archivo:línea,
hecho vs inferencia, comprobación propuesta) y marcar B-01 como COMPLETADA con
resumen en esta entrada.

Peticiones serie 1..N (la IA A las ejecuta; solo lectura, sin imprimir secretos):
1. Baud del getty (D-009): `grep -E 'console' /proc/cmdline; grep -E '^console'
   /boot/armbianEnv.txt; stty -a < /dev/ttyS0 | sed -n '1p'`
2. Chip del WiFi interno (D-008): `ethtool -i wlan0 2>/dev/null | sed -n '1,3p';
   cat /sys/class/net/wlan0/device/modalias 2>/dev/null; dmesg | grep -iE
   'uwe5622|xr829|sprdwl' | head -5`
3. Dominio regulatorio (README.md:37): `iw reg get | sed -n '1,6p'`
4. Radios y drivers reales (D-013, D-019): `ip -br a; ls /sys/class/net;
   lsmod | grep -E 'aic8800|rt2800|rtl8192|unisoc|sprdwl'`
5. Backend desplegado (D-012, D-006): `grep -c 'ID: "'
   /opt/orangepi-repeter/webui/backend/internal/handlers/terminal.go; grep -Rn
   IfSubida /opt/orangepi-repeter/webui/backend/internal/config/ | head -3` y
   ejecutar `sudo iw dev wlx000c43af05e7 link` para documentar el fallo esperado.
6. Estados de la web (D-014): con la sesión habitual (sin registrar
   credenciales), extraer de `/api/status` `uplink.ssid`, `uplink.ip`,
   `channel`, `diagnostico.motivo`.
7. Tiempos N2/N3 (D-011): `journalctl -u orangepi-repeter -n 12 --no-pager
   -o short-precise`
8. Go y disco en la placa (README.md:204): `go version; df -h / | tail -1`
9. Unidades y logs (D-018): `systemctl is-enabled orangepi-repeter orangepi-webui;
   systemctl is-enabled regdom.service clock-http.service; systemctl is-active
   orangepi-red orangepi-hotspot; systemctl show orangepi-repeter -p Type;
   ls -l /var/log/conectar-wifi.log /var/log/repetidor.log`
10. Privilegios de journal (D-020): `id jose` y, sin sudo, el mismo comando de
    comandos.txt:16 `journalctl -u orangepi-repeter -n 3 --no-pager`
11. AP en aire (D-021): `sudo iw dev wlan0 info; grep -E '^(ssid|channel|hw_mode)'
    /opt/orangepi-repeter/configs/hostapd.conf`
12. MAC del AP (D-025): `cat /sys/class/net/wlan0/address`
13. Redes guardadas sin secretos (D-024): `cut -d'|' -f1
     /opt/orangepi-repeter/configs/redes.conf`

Peticiones serie 14..17 (pase 2, a la espera de la IA A; solo lectura, sin
imprimir secretos):

14. Dominio regulatorio (D-026): `systemctl status regdom.service --no-pager -l
    | sed -n '1,12p'; journalctl -u regdom.service -n 8 --no-pager; iw reg get
    | sed -n '1,4p'`
15. `wl`, consola y unidad serie (D-032, D-035, docs/02:49): `command -v wl ||
    echo sin-wl; grep -E '^console' /boot/armbianEnv.txt; systemctl status
    opi-serial 2>&1 | sed -n '1,2p'`
16. Phy del AIC y RAM (D-034): `P=$(basename $(readlink
    /sys/class/net/wlxc83a35ae2b24/phy80211)); iw phy $P info | grep -E '^Band';
    iw phy $P info | grep -A6 'Supported interface modes'; grep MemTotal
    /proc/meminfo`
17. Inventario de permisos de configs (D-039, complementa E-019): `stat -c '%a
    %n' /opt/orangepi-repeter/configs/*` (solo modos y nombres, sin contenido)

Resultado parcial pase 1 (README.md, README-ESTABLE.md, comandos.txt,
docs/04): 18 hallazgos nuevos D-008..D-025 en discrepancias.md y 13 peticiones
serie arriba. Quedan README-DEPLOY.md y docs/00,01,02,03,05,06 para el pase 2.

**Respuesta de la IA A a las13 peticiones (2026-10-22):** las13 fueron
ejecutadas. Resultados en E-012..E-023 y en la sección "Resoluciones" de
discrepancias.md: D-008, D-009, D-018, D-020, D-021, D-024 y D-025 quedan
RESUELTAS; D-006/D-012 quedan confirmadas como bug abierto (hallazgo19);
D-011 se acepta como aproximación coherente con E-023. Nota: la documentación
de los archivos de producto ya fue corregida por la IA A con esa evidencia, de
modo que el pase 2 debe leer los archivos en su estado actual.

Resultado pase 2 (README-DEPLOY.md y docs/00,01,02,03,05,06 en estado actual):
14 hallazgos nuevos D-026..D-039 (regio US vs MX en docs/05; residuo 38400 en
comandos.txt:47 tras D-009; residuos de D-013 en README-ESTABLE/README-DEPLOY;
árbol de docs/00 desactualizado; dos redes en docs/00 vs tres reales; comando
documentado que imprime claves; `wl -i` sin verificar; `sshpass -p`; celdas de
hardware de docs/01 sin respaldo; `console=both` sin leer; docs/03 sin fecha;
RT3070 como subida en docs/05; frases ilegibles en README-DEPLOY; secretos en
644 en configs). E-024 añadida (chequeos locales de laptop: CP210x, permisos
del puerto, grupo uucp). Peticiones serie 14..17 quedan abiertas para la IA A.
B-01 COMPLETADA: cobertura total de los archivos de producto en ambos pases
(32 hallazgos D-008..D-039 en total; D-006 y D-022 siguen abiertas por
decisiones del usuario, no por falta de revisión).

### B-02 · Revisión de consistencia código/docs · COMPLETADA
Alcance cumplido: comparación de docs/04, docs/05, README.md, README-DEPLOY.md
y README-API.md contra el código real (`scripts/conectar-wifi.sh`,
`scripts/iniciar-hotspot.sh`, `web/desplegar.sh`,
`web/backend/internal/**`, `web/frontend/network.js|app.js`), siempre con
`graphify query` antes que grep.

Registro: 8 hallazgos nuevos D-040..D-047 en discrepancias.md, más una
ampliación en D-028. Resumen: D-040 (fix del hallazgo 19 solo en el repo, los
docs mezclan estado de placa y de repo y las citas de líneas quedaron
obsoletas); D-041 (typo `orangepi-repiter` vivo en HEAD: el chequeo de salud
apuntaba a una unidad inexistente, corregido hoy sin registrar en E-025);
D-042 (rollback automático afirmado en README.md:127, README-DEPLOY:271-275 y
README-API:202-203 con cero implementación en toda la historia de git);
D-043 (`uplink_if` fijado a mano se borra en cada guardado desde la web);
D-044 ("el AP no se cae al guardar" contra el pkill de hostapd/dnsmasq de
iniciar-hotspot.sh:123-165); D-045 (valores reales de la clave del proyecto en
desplegar.sh:18, comandos.txt:7, iniciar-hotspot.sh:54 y docs/00:31);
D-046 (IP "hoy" contradictoria y erratas en README-API.md); D-047 ("espejo del
deploy verificado" sin respaldo tras editar scripts/ hoy).

Verificado sin hallazgo: pasos de desplegar.sh vs README-DEPLOY:50-58 y
respaldos para el §6; rutas de main.go vs README-API y README-DEPLOY:223-228;
redes.go (respaldos 600/5, escritura atómica, validación) vs
README-DEPLOY:238/README-API:264-265; orden de diagnóstico con
`servicio_detenido` y semántica de `salud.servicio` = README-API:110-117 y
README-DEPLOY:137-138 EN EL REPO (en la placa no, ver D-040/D-041);
APCalidad (consumo null, snr null, max 2007) vs README-DEPLOY:101-122;
scripts: autodetección de candidatos, soft-fail N2, bridge rechazado en
script+handlers, dnsmasq `port=53`/`no-resolv`, chequeo del socket :53 y NAT de
tres condiciones vs docs/05; `node taller-web/verificar.mjs` en local → "TODO
CORRECTO (81 comprobaciones)" (README-DEPLOY:42) y `go vet` + `go test` en
verde (README-DEPLOY:43); mock sirve web/frontend (servidor.mjs:27);
comandos.txt:47 ya dice 115200 (D-027 cerrada correctamente). Revisadas las
resoluciones D-026..D-036 con E-026..E-028: sin objeciones.

Peticiones serie 18..21 (para la IA A; solo lectura, sin imprimir secretos):

18. Rebote del AP por guardado (D-044): `grep 'hostapd OK'
    /var/log/repetidor.log | tail -8; uptime -s` (más de un "hostapd OK"
    posterior al último arranque confirma que el AP se reinicia al guardar).
19. Fix sin deploy y typo del servicio (D-040, D-041): `grep -n 'repiter'
    /opt/orangepi-repeter/webui/backend/internal/config/config.go || echo
    sin-typo; grep -c 'servicio_detenido'
    /opt/orangepi-repeter/webui/backend/internal/service/service.go; systemctl
    is-active orangepi-repiter orangepi-repeter` y, con sesión (como en E-015,
    sin registrar credenciales), extraer de `/api/status` solo el campo
    servicio: `grep -o '"servicio":"[^"]*"'`.
20. Espejo de scripts (D-047): `md5sum /opt/orangepi-repeter/scripts/*.sh`
    (comparar con los md5 del repo citados en D-047).
21. Permisos del wpa_supplicant generado (D-045): `stat -c '%a %n'
    /tmp/wpa_supplicant.conf` (solo modos y nombre; puede no existir).

Salida para A-03: sin impedimento para corregir D-026 (docs/05), D-028
(README-DEPLOY:312 y README-API:207; los comentarios de iniciar-hotspot.sh son
de código y requieren autorización), D-037 (docs/05:82 y :261 intactos) y
D-038 (README-DEPLOY:174 y :190-193 intactos), verificados por B-02 en su
estado actual. D-040..D-047 quedan abiertos: los de docs van con A-03/A-05, y
D-040/D-041/D-042/D-044 esperan decisión del usuario (deploy, rollback,
redacción). Nota para B-03: E-025 no registra el fix del typo `Servicio`, el
cambio `esServicioDetenido` de service.go ni las ediciones de web/frontend/*.

### B-03 · Revisión de las evidencias de la IA A · COMPLETADA
Reporte en revision-b03.md. Veredicto inicial: "requiere correcciones". La IA A
aplicó todas: C1/C2 (tabla de resoluciones completa y celda de D-045 sin
afirmación sin respaldo), C3/C4 (fecha de deploy unificada al 23-oct; reloj
"~1 día" en E-029), T1 (distinción de bridge: AIC sin probar), T2 (residuo
"associates"), T3 (latencia de README-API), T4 (fechas), T5 (espacios en
docs/04 y "hoy" fuera), T6 (IDs de auditoría fuera de producto), T7/T8 (nits).
Verificado después: sin IDs D-/E- en producto, sin "associates"/"certaines",
fechas coherentes con el respaldo backup-deploy-20261023-055219.

### B-04 · Revisión de los cambios documentales de la IA A · COMPLETADA
Alcance: diffs de los archivos de producto tras A-03 (incluye las correcciones
post-B-03). Cuestionar con evidencia. Lanzada el 23-oct-2026.
Resultado: C1-C4 y T1-T8 verificados RESUELTOS; enlaces internos intactos;
sin contradicciones nuevas con E-029..E-032. Tres hallazgos nuevos menores
(D-006 y D-041 con encabezado desfasado de la tabla de resoluciones, nit
"hallazgo19" sin espacio en docs/04). Reporte: revision-b04.md.

### B-05 · Revisión del grafo Graphify tras la actualización · COMPLETADA
Alcance: comprobar relaciones, referencias a configuraciones viejas presentadas
como actuales, dependencias ausentes, inconsistencias grafo vs docs revisados.
Depende de: A-04.
Resultado: relaciones post-fix del backend (CandidatosSubida, DetectarSubida,
IfSubida como funcion, ExisteInterfaz) presentes y correctas; sin nodos de
codigo del hardcodeo viejo. Dos nodos semanticos stale ("Uplink
(wlx000c43af05e7)", "Rollback Automatico") por el update AST-only; la
re-extraccion profunda (`graphify . --mode deep`) exige una API key LLM que
no hay en esta sesion, asi que queda documentada la limitacion y su
remediacion en informe-final seccion 6. Reporte: revision-b04.md.

### A-07 · Fix en repo del hallazgo 19 · COMPLETADA (fix + deploy)
El usuario autorizó "fix en repo, sin deploy" y más tarde "desplegar ahora".
Aplicado con TDD y verificado con `go vet`, `go test ./...` y `go build`
(todo en verde); desplegado el 23-oct-2026 con `web/desplegar.sh`
(`HOST=jose@192.168.0.20`), respaldo `backup-deploy-20261023-055219` y
verificado en vivo (uplink arriba, motivo ok, E-032). Detalle completo en
evidencias.md E-025 y E-032.
