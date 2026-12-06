# 07 — Protocolo de conexión y evidencias (informe científico)

**Fecha del informe:** 2026-12-03 (hora local `America/Mexico_City`).
**Método:** observación → hipótesis falsable → contraste con evidencia →
conclusión con **vigencia explícita**. Toda afirmación nueva en la documentación
debe llevar el formato `[E: comando o fuente | fecha/hora | vigencia]`.

---

## Regla de oro

**Para gestionar la Orange Pi, no te conectes por WiFi al repetidor; usa solo
la consola serie TTL** (`USB-TTL → /dev/ttyUSB0`, `115200 8N1`, atajo
`./opi-consola`). El WiFi del AP (`ARRIS-72F2_2`) es el servicio para los
clientes, **no** el canal de mando.

---

## Observaciones (evidencia)

| ID | Observación | Evidencia | Fecha / vigencia |
| --- | --- | --- | --- |
| O1 | El AP estaba arriba pero no había internet | Serie: `ip -br addr` → `wlxc… DOWN`, `wlan0 UP 10.42.0.1/24`, `default via … linkdown`; ping 100% pérdida (`/tmp/opencode/screen4-copy.txt:10-12`) | 2026-12-02 20:22 CST · histórico |
| O2 | AP/DHCP vivos, sin `wpa_supplicant`; watchdog en `esperar` | Serie: `systemctl is-active` → 4 activos; `pgrep -af` sin wpa; `/var/log/repetidor.log` con `accion=esperar` | 2026-12-02 20:22 · histórico |
| O3 | La reparación por serie restauró el internet sin tocar el WiFi | Serie: `conectar-wifi.sh` → `OK … asociado a ARRIS-72F2`; ping 8.8.8.8 0% pérdida / 41 ms (`screen6`) | 2026-12-02 20:23:40 · histórico |
| O4 | Directiva del usuario: "no te conectes a la Orange por WiFi, solo por serial"; al conectar por AP en sesiones previas, NetworkManager volvía al router y `10.42.0.1` dejaba de responder | Reporte del usuario + observaciones de `nmcli`/ping de la sesión | 2026-12-02 · regla vigente hasta nueva directiva |
| O5 | MAC del AP verificada por serie | `cat /sys/class/net/wlan0/address` → `94:23:72:0f:22:62` (sesión `opi`) | 2026-12-03 17:06:07 CST · vigente hasta cambio de placa. Cierra D-025 |
| O6 | Estado de red actual | `ip -br addr; ip route` → `wlxc83a35ae2b24 UP 192.168.0.4/24`, `wlan0 UP 10.42.0.1/24`, gateway `192.168.0.1` (serie) | 2026-12-03 17:06 CST · vigente hasta próximo DHCP |
| O7 | Historial de IP del uplink | `.19` (2026-10-22, docs/05:75), `.4` (2026-12-02 y 2026-12-03, O6) | DHCP: ningún valor es definitivo |
| O9 | Antes: dos supervisores relanzaban el uplink a la vez; 120 pings → 0 recibidos | `salud-uplink` + `netwatch` en `/var/log/repetidor.log`, 17:24-17:45 | 2026-12-03 · histórico |
| O10 | Después: un solo supervisor del uplink; 300 pings → 300 recibidos, 0% pérdida, RTT avg 342 ms | ping por serie + log `enlace OK tras reparacion` 18:03:09 | 2026-12-03 18:03 · vigente mientras no cambie la supervisión |
| O11 | Antes: el dongle asociaba al AP de la propia placa (`94:23:72:0f:22:62`, -19 dBm) porque `ARRIS-72F2_2` estaba en `redes.conf` sin BSSID | `iw dev wlxc… link` + `redes.conf`, 2026-12-03 20:40 | histórico |
| O12 | Después: BSSID del router `38:4C:90:D3:72:F0`, IP `192.168.0.4`, 300/300 pings 0% pérdida y contador P2P 28→28 | serie, 2026-12-03 20:53 | vigente mientras no se reagregue el SSID local |
| O13 | Línea base RF: 300 pings → 0 recibidos (100% pérdida), señal -64 dBm, crítico cada ~130 s | serie, 2026-12-04 15:29 | histórico |
| O14 | Tras mover placa/dongle y reboot: señal -71 dBm, 300 pings → 0 recibidos (100% pérdida), P2P=0 | serie, 2026-12-04 15:45-15:51 | vigente hasta nuevo A/B |
| O15 | Backup `20261204-063552` tenía los mismos checksums que los archivos activos (`7a53c…`/`2be38…`); tras restaurar, 10 pings → 0 recibidos | serie, 2026-12-04 16:09-16:11 | vigente |
| O16 | Rollback pre-watchdog: checksums = backup, sin unidades `salud-uplink`, 300 pings → 300 recibidos, 0% pérdida, RTT avg 47 ms | serie, 2026-12-04 16:24-16:31 | vigente mientras no se reintroduzca el watchdog |
| O17 | `dmesg` con `p2p dev addr` en 2954/3012/10108 s + `netwatch.sh` con rama wpa + `ARRIS-72F2_2` en `redes.conf` + Address fijas en networkd | backup `activos-postrollback-20261204-191206`, 2026-12-04 | histórico |
| O18 | Tras limpiar esas cuatro causas: `p2p_disabled=1`, 0 menciones de wpa en netwatch, 0 de AP propio en redes.conf, sin `Address=` en networkd, 20/20 pings | SSH, 2026-12-04 20:18 | vigente hasta nueva medición |
| O8 | Defectos documentales detectados | D-016 (IP fija), D-025 (MAC sin verificar → cerrada por O5), D-038 (ya corregida en el texto actual), `taller-web/README.md:333` "peroLlevó un", `docs/06:185` "hoy falla" (hallazgo 19 resuelto) | 2026-12-03 · vigente hasta nueva revisión |

## Hipótesis y contraste

| Hipótesis | Contraste | Conclusión |
| --- | --- | --- |
| H1: "La serie es el único canal de gestión fiable" | O1, O3, O4: con internet caído la serie funcionó; el WiFi del AP generó pérdida de acceso | **Aceptada.** Gestionar solo por serie. |
| H2: "La IP del uplink no puede fijarse como dato vigente" | O6, O7: cambia por DHCP | **Aceptada.** Los docs deben dar fecha y vigencia, o usar `<ip-uplink>`. |
| H3: "AP arriba implica internet" | O1: AP UP con uplink DOWN | **Refutada.** Son dos planos distintos. |
| H4: "Toda afirmación documental necesita prueba fechada" | O8 | **Aceptada.** Se aplica sello de evidencia en los READMEs. |
| H5: "Dos supervisores se quitan el `wpa_supplicant`" | O9 vs O10 | **Aceptada.** `netwatch` solo vigila hostapd/dnsmasq; el uplink lo gestiona `salud-uplink`. |
| H6: "El dongle elige el AP propio por señal y falta de anclaje" | O11 vs O12 | **Aceptada.** Quitar `ARRIS-72F2_2` de `redes.conf` + `p2p_disabled=1` restauró el uplink. |
| H7: "Acercar la placa al router mejora el enlace" | O13 vs O14 | **Rechazada.** Misma pérdida (100%) y señal peor (-71 dBm). |
| H8: "Restaurar el backup recupera el internet" | O15 | **Rechazada.** Ese backup era idéntico al estado activo y el enlace sigue caído. |
| H9: "El estado pre-watchdog aguanta el enlace" | O16 | **Aceptada en medición de 5 min**: 300/300 pings, 0% pérdida. |
| H10: "El deterioro continuo viene del keepalive P2P y la supervisión duplicada" | O17 vs O18 | **Aceptada en la medición**: 20/20 pings tras desactivarlos; mudanza a otra subred preparada pero no probada. |

---

## Qué NO hacer

| # | No hacer | Evidencia | Vigencia |
| --- | --- | --- | --- |
| 1 | No conectarse al repetidor por WiFi para gestionarlo; **solo serie** | O4, O1, O3 | Permanente hasta nueva directiva del usuario |
| 2 | No escribir la IP del uplink como "la de hoy" sin fecha | O6, O7 (D-016) | Hasta próximo DHCP |
| 3 | No dar por bueno "AP arriba = internet" | O1 | Permanente |
| 4 | No publicar una medición sin fecha ni fuente | O8 | Permanente |
| 5 | No afirmar una MAC sin medirla | O5 cierra D-025 | Hasta cambio de hardware |
| 6 | No reescribir frases ininteligibles sin recuperar el sentido (D-038) | O8: D-038 ya corregida el 2026-12-03 | Histórico |
| 7 | No repetir como vigente un hallazgo resuelto (hallazgo 19 en docs/06) | O8 | Hasta corrección documental |
| 8 | No dejar que `netwatch` y el watchdog gestionen el uplink a la vez | O9/O10 | Permanente mientras existan ambos timers |
| 9 | No poner el SSID del propio AP en `redes.conf`; anclar siempre el BSSID del router | O11/O12 | Permanente hasta cambio de diseño |
| 10 | No dar por buena una prueba A/B sin medir antes y después con la misma cantidad de paquetes | O13/O14 | Permanente |

---

## Procedimiento rápido (serie, sin IPs fijas)

```bash
OPI_SUDO_PASS='...' ./opi-consola start    # sesion nombrada 'opi' en /dev/ttyUSB0
OPI_SUDO_PASS='...' ./opi-consola login    # jose / josecri.24
OPI_SUDO_PASS='...' ./opi-consola diag     # estado + red + logs + watchdog
OPI_SUDO_PASS='...' ./opi-consola send "sudo -n /opt/orangepi-repeter/scripts/conectar-wifi.sh"
```

`diag` no contiene IPs fijas: usa `ip -br addr`, `ip route` y `8.8.8.8`
(generico). Ver `docs/02-herramientas.md`.

---

## Registro de cierre de discrepancias

- **D-016**: se reescriben las fuentes con "última medición fechada" o `<ip-uplink>`.
- **D-025**: cerrada por O5 (MAC medida por serie el 2026-12-03 17:06).
- **D-038**: verificada corregida en `README-DEPLOY.md` (texto leído el 2026-12-03).
- `docs/06`: se corrige el estado del hallazgo 19 (resuelto el 23-oct-2026).
