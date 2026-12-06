# Estado de las reparaciones — auditoría de bugs 2026-10

Fecha: 2026-10-23. Ejecutor: IA A (implementación, serie, despliegue) +
IA B (revisiones independientes: `revision-reparaciones-ia-b.md`).

Leyenda: **V** = corregido y verificado en la placa · **C** = corregido
solo en código (tests/sintaxis, sin prueba en placa) · **NR** = no
reproducido o no corregible por software · **P** = pendiente documentado.

Respaldos previos: `docs/auditoria-bugs-2026-10/backups-pre-fix/` (código)
y `/opt/orangepi-repeter/backup-bugs-20261023.tar.gz` +
`backup-units-20261023.tar.gz` (placa). No se hizo commit.

## Tabla por hallazgo

| ID | Hallazgo | Estado | Corrección | Pruebas / validación |
|----|----------|--------|------------|----------------------|
| C1 | `/api/status` filtraba `wpa_passphrase` en `ap.seguridad` | **V** | `service.go`: `SeguridadAP()` lee solo `conf["wpa"]` vía `LeerKV`; `InfoAP` sin `grep wpa` | `TestSeguridadAPNoFilaPassphrase` (RED→GREEN); en placa: `seguridad=WPA2/PSK`, sin secretos en todo el JSON |
| A1 | Inyección de comandos vía `modo.conf` (`$(...)`, backticks) | **V** | `handlers.go`: `validaIndep()` denylist `$`;&<>()# y comillas; `conectar-wifi.sh`/`iniciar-hotspot.sh` dejan de `sourcear` modo.conf (parser `kv` sed) | `TestValidaIndepRechazaMetacaracteres`; en placa: POST con `$(reboot)` y con backticks → HTTP 400 |
| A2 | `EscribirKV` escribía modo.conf/independiente.conf en 644 | **V** | `config.go`: escritura 0600 + `Chmod` | `TestEscribirKVPermisos600`; en placa: tras guardar por la web, modo.conf queda 600 |
| A3 | `iniciar-hotspot.sh` regeneraba hostapd.conf en 644 | **V** | umask 077 + chmod 600 en la generación | En placa tras reboot: hostapd.conf `-rw-------` |
| A4 | `conectar-wifi.sh` regeneraba /tmp/wpa_supplicant.conf sin chmod | **V** | umask 077 + chmod 600 | En placa tras reboot: 600 |
| A5 | `PostIndep` no aplicaba cambios (sin reinicio) | **V** | `PostIndep` usa `EscribirIndep`/`EscribirModo` y `ReiniciarRepeter()` | En placa: guardar SSID `Test-Reparacion-2026` → AP lo transmite; revertido a `mismo_ssid` |
| A6 | hostapd/dnsmasq/wpa sin watchdog; `ExecStop` con `pkill wpa_supplicant` global | **V** | `scripts/netwatch.sh` + `netwatch.timer` (2 min); unit `orangepi-repeter.service` con `pkill -f "wpa_supplicant -B -i"` (solo instancia de subida) | Timer active tras reboot; un hostapd/dnsmasq/wpa vivos; units en `scripts/systemd/` |
| A7 | `clock-http` fallaba en cada boot (sin ruta aún) | **V** | `clock-http.sh` reintenta 30×15 s; unit sin `network-online`, `TimeoutStartSec=600` | Tras reboot: `active (exited)` status=0; 0 unidades failed |
| M1 | `uplink_if` sin validar (inyección) | **V** | `ValidaInterfazSubida` regex `^wlx[0-9a-fA-F]{12}$` en Go y `es_wlx` en scripts | `TestDetectarSubidaValidaInterfaz`; script prueba bash |
| M2 | Reinicios concurrentes del oneshot | **V** | `ReiniciarRepeter()` coalescido (`coalescer` con test) | `TestCoalescer`; guardados web reales con reinicio único |
| M3 | Leases DHCP contaban como "clientes conectados" | **V** | `ParseEstaciones` (MAC válida, sin sufijo) + `ArmarClientes` solo estaciones; leases/vecinos solo enriquecen ip/host | `TestParseEstaciones`, `TestArmarClientesSoloEstaciones`; en placa: `clientes=0` honesto (sin estaciones) |
| M4 | Frontend sin timeout; datos viejos sin aviso | **C** | `api.js` AbortController 25 s (45/60 s largos); `estado()` sin solaparse + aviso de última lectura; `modo()` con try/catch | `node --check` ×3; sin prueba de navegador en esta pasada |
| M5 | `networkd-wait-online` fallaba en cada boot (netplan en /run) | **V** | `systemctl disable --now systemd-networkd-wait-online` | Tras reboot: 0 failed |
| M6 | `PermitRootLogin yes` en sshd | **V** | Drop-in `/etc/ssh/sshd_config.d/10-hardening.conf` (`PermitRootLogin no`) | `sshd -t` OK; sshd active tras reboot |
| M7 | power_save ON en dongle AIC | **V** | `iw set power_save off` en ambos scripts (alta y post-asociación) | Medición A/B intercalada: sin diferencia medible en latencia (32-53 ms avg, varianza de radio domina); tras reboot: `Power save: off` por el script |
| M8 | `HOST` default peligroso (.8) en desplegar.sh | **V** | HOST obligatorio con mensaje de uso | Sin HOST → exit 1; despliegues de esta sesión con `HOST=jose@192.168.0.20` |
| B1 | Limiter de login sin tope de IPs | **V** | Sweep periódico + tope 4096 con expulsión de la IP más vieja (fix R-01) | `TestLimiterAcotado`, `TestLimiterPurgaExpiradas` |
| B2 | `rand.Read` sin chequeo de error | **V** | Token vacío + log si no hay entropía; login responde 500 | `TestCrearSesionTokenUnico` |
| B3 | Sesiones previas válidas tras reautenticarse | **V** | Sesiones con IP; `BorrarSesionesDeIP` al login | `TestReauthInvalidaSesionesPrevias`; en placa: cookie vieja → `autenticado:false` tras relogin |
| B4 | Riesgo de secretos en logs del panel | **V** | `filtraSecretos()` en `GetLogs` (psk=/passphrase=/password=/wpa_passphrase) | En placa: `/api/logs` sin `psk=` |
| B5 | `diagnosticoOK` texto genérico | **V** | `Diagnostico(..., conec)`; detalle con conteo real | `TestDiagnosticoOKDetalle`; en placa: "sin clientes conectados por ahora" |
| B6 | `max=2007` inventado | **V** | `max` null sin `max_num_sta`; frontend "Sin tope declarado" | `TestAPCalidadMaxNoInventado`; en placa: `max: null` |
| B7 | Doble pila DNS (resolved activo sin usarse) | **V** | `systemctl disable --now systemd-resolved` (resolv.conf es estático hacia el ISP) | DNS del board OK tras disable y tras reboot |
| B9 | Región Wi-Fi MX no aplicada (quedaba US/world) | **NR** | No corregible por software: el firmware/driver AIC8800D80 fuerza el dominio (`iw reg set MX` → sigue `country 98 DFS-FCC`). `regdom.service` se mantiene por si otro adaptador lo respeta | `iw reg get` en serie |
| B10 | Errores de plugin Bluetooth en journal | **V** | `systemctl disable --now bluetooth` (hardware no usado) | Tras reboot: sin failed; wifi sin efectos |
| R-01 | (revisión IA B) limiter vaciaba el mapa entero al tope | **V** | Expulsión de la IP con el intento más viejo | `TestLimiterAcotado` |
| R-02 | (revisión IA B) `#` no rechazado en validaIndep | **V** | `#` en la denylist; `'` se permite a propósito (SSIDs legítimos) | `TestValidaIndepRechazaMetacaracteres` |
| R-03 | (revisión IA B) coalescer sin test | **V** | Struct `coalescer` + `TestCoalescer` | verde |
| R-04 | (revisión IA B) doble restart al guardar indep+modo | **P** | Aceptado: el coalescer funde los pedidos solapados; peor caso = dos cortes si llegan espaciados. Mitigación futura: un solo POST del frontend | documentado |
| R-05 | (revisión IA B) `models.Station*` dead code | **P** | No tocado: sin imports en el repo; candidato a borrado en otra tarea | documentado |
| R-06 | (revisión IA B) `pass_indep` en claro vía `/api/modo` | **V** | `GetModo` ya no envía la clave: solo `pass_indep_cargada` (bool). `POST /api/modo-indep` con `pass` vacío mantiene la clave actual (solo cambia SSID). Panel: campo sin precargar, placeholder "clave guardada…"; mock `taller-web` espejado; README-API actualizado | En placa (IP .3): GET sin `pass_indep` y con `pass_indep_cargada:true`; POST con pass vacío → `sin_cambios` (200) |
| S-03 | `desplegar.sh` con `SSHPASS` por defecto hardcodeado en el repo | **V** | SSHPASS obligatorio igual que HOST; sin él → exit 1 con instrucción de uso | Prueba local sin SSHPASS → error; despliegue con SSHPASS explícito |
| S-01 | (revisión IA B, 2.ª pasada) peor caso de clock-http (930 s) > TimeoutStartSec | **V** | `--max-time 4` + `TimeoutStartSec=900` (peor caso 690 s) | En placa: restart clock-http → active, status=0 |
| S-02 | (revisión IA B, 2.ª pasada) `ExecStop` con pkill amplio y sin ignorar "no process" | **V** | `pkill -x` + prefijo `-` en los tres ExecStop | En placa: restart de orangepi-repeter con Result=success, hostapd/dnsmasq relanzados |

## Comprobaciones de arranque (tras reboot de validación)

- `orangepi-repeter` active; hostapd + dnsmasq + wpa (AIC) vivos, uno cada uno.
- NAT MASQUERADE + FORWARD presentes; IP de subida 192.168.0.20.
- 0 unidades `failed` (antes: clock-http y wait-online fallaban siempre).
- hostapd.conf y /tmp/wpa_supplicant.conf en 600 tras regenerarse en el boot.
- power_save off (script); NTP synchronized; netwatch.timer programado.
- Consola serie restaurada (login jose tras el reboot).

## Qué hizo cada IA

- **IA A**: graphify, respaldos, implementación backend+scripts+frontend,
  unidades systemd nuevas, despliegue (`desplegar.sh`), operaciones en la
  placa (sshd, resolved, wait-online, bluetooth, chmod, regdom, reboot),
  medición M7, pruebas en vivo (C1/A1/A5/B3/B4/M3/B5/B6), esta tabla.
- **IA B**: revisión ciega del backend (13/13 confirmados, R-01..R-06) y
  segunda revisión de scripts/frontend/units (apéndice en
  `revision-reparaciones-ia-b.md`), `go vet`/`go test` independientes,
  `bash -n` y `node --check`.
