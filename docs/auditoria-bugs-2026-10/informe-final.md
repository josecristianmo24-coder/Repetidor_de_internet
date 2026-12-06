# Informe final — Auditoría de bugs (Orange Pi Zero 3)

Fecha: 2026-10-23. Estado: CERRADO (solo lectura; nada reparado, por mandato).

## 1. Qué revisó cada IA y qué se ejecutó realmente

**IA A (coordinadora, serie exclusiva):** estado vivo tras el reinicio del
usuario (E-A01); unidades failed (clock-http, wait-online), journals de
arranque (E-A02/E-A03); stack de red (networkd + .network files + dhclient
crudo) (E-A04); NAT/forwarding (E-A05); puertos, SSH, resolv.conf (E-A06);
configs dnsmasq/hostapd y cron (E-A07); regeneración de wpa_supplicant.conf
(E-A08); recursos/kernel (E-A09); superficie API y traversal (E-A10);
power_save, regdom, fail2ban, passwd -S; ejecutó las8 comprobaciones
pedidas por IA B (E-A11). Total comandos serie: ~20 tandas de solo lectura.

**IA B (independiente, código/configs sin serie):** backend Go completo
(main, auth, config+tests, service, handlers, models), scripts
(conectar-wifi.sh, iniciar-hotspot.sh, aic-udev.rules, systemd-network/,
desplegar.sh), frontend JS, semántica de units, seguridad (auth, whitelist,
cookies, secretos). Usó graphify query previo. Entregó17 hallazgos en
hallazgos-ia-b.md.

**No ejecutado (por mandato):** reinicios, guardados desde la web, pruebas
de inyección, deploys, cambios de configuración. Los hallazgos que
requerían un guardado/reinicio para confirmar en vivo quedan como
"confirmado en código".

## 2. Bugs por gravedad

### CRÍTICA

**C1 (= IA-B-01, confirmado en vivo) · /api/status filtra la clave WPA del AP
en `ap.seguridad`.**
- Componente: service.go:243-245 (InfoAP: `cat hostapd.conf | grep wpa |
  cut -d= -f2`) — el `grep wpa` atrapa también `wpa_passphrase`.
- Evidencia: hostapd.conf tiene wpa=, wpa_passphrase= y wpa_key_mgmt=;
  con sesión, ap.seguridad (len27, multi-línea) CONTIENE la passphrase
  (E-A11.1, booleano sin imprimirla).
- Impacto: cualquier sesión autenticada (o XSS que robe la cookie) obtiene
  la clave del AP; además el campo sale corrupto en la UI.
- Corrección recomendada: leer solo `^wpa=` (o parser KV) y nunca
  wpa_passphrase.

### ALTA

**A1 (= IA-B-02, confirmado en código) · Command injection en modo.conf
vía `source` de bash.** PostIndep no valida `$`, backticks, `;`, etc.
(handlers.go:154); EscribirKV envuelve en comillas dobles; los scripts
sourcean modo.conf como root en cada N2/N3 → RCE autenticado con
persistencia. Corrección: allowlist estricta + dejar de sourcear (parser
KV bash sin eval).

**A2 (= IA-B-03, código) · EscribirKV/PostIndep reescriben modo.conf en
0644.** Regresión de permisos tras cada guardado web (hoy600 por chmod de
E-032). Corrección: chmod0600 al tmp o copiar el modo previo; eliminar el
WriteFile directo de PostIndep.

**A3 (= IA-B-04, código) · iniciar-hotspot.sh regenera hostapd.conf sin
umask/chmod →644 con wpa_passphrase cada arranque/restart.** El chmod manual
se pierde. Corrección: umask077 o chmod tras escribir.

**A4 (= IA-B-05 = hallazgo propio IA A E-A08, código+vivo) ·
conectar-wifi.sh recrea /tmp/wpa_supplicant.conf sin chmod →644 con psk
del router en cada arranque.** Corrección: umask077 / install -m600.

**A5 (= IA-B-06, código) · PostIndep no reinicia el servicio: guardar
SSID/clave del modo independiente no se aplica (y si el modo no cambió,
PostModo responde sin_cambios y tampoco reinicia).** La UI muestra
"Aplicando..." mintiendo. Corrección: lanzar el mismo restart que PostModo
o forzar desde el frontend.

**A6 (propio IA A, E-A04) · hostapd, dnsmasq, wpa_supplicant del uplink y
dhclient corren como procesos crudos sin unidad ni watchdog.** Solo
orangepi-webui tiene Restart=always; orangepi-repeter es oneshot sin
Restart. Si cualquiera muere, la red degrada hasta reboot/manual. Además
orangepi-repeter: ExecStop usa `pkill wpa_supplicant` que mata también la
instancia global de wpa_supplicant.service (efecto colateral). Corrección:
units por proceso o un watchdog que verifique y relance (sin restart
completo del servicio).

**A7 (propio IA A, E-A02) · clock-http.service falla en cada arranque**
(curl sin uplink a los pocos s; After=network-online.target no espera la
asociación real). El reloj lo salva timesyncd36 min después (NTP UDP123
SÍ funciona: la premisa "ISP bloquea NTP" del nombre de la unit está
obsoleta). Ventana de reloj malo ~36 min por boot (logs con fecha corrida;
E-029 del auditoría previa era este síntoma). Corrección: deshabilitar la
unit o reintentar con backoff hasta que haya ruta por defecto.

### MEDIA

**M1 (= IA-B-07, probable) · IfSubida()/uplink_if inyectado en sh -c sin
validar.** Requiere escritura previa en modo.conf (root o A1). Corrección:
allowlist `^[A-Za-z0-9._-]{1,15}$`.

**M2 (= IA-B-08, código) · Restarts concurrentes de orangepi-repeter sin
flock ni debounce** (PostModo/PostRedes/DelRedes/PostReiniciar): AP cae
varias veces seguidas. Corrección: lock + debounce30 s.

**M3 (= IA-B-14 ref. IA-A E-A11.6, vivo) · "Clientes" de la API incluye
dispositivos con lease DHCP de12h aunque estén desasociados** (union de
station dump + dnsmasq.leases): vistos2 clientes fantasma con senal/rx/tx
vacíos y station dump vacío. Además el parser asume el formato viejo de
`Station MAC` sin validar. Corrección: mostrar asociados (station dump) y
leases por separado; regex de MAC.

**M4 (= IA-B-09, código) · Frontend: fetch de /api/status sin timeout;
estado() silencia errores; sondeos pueden solaparse.** UI congelada con
dato viejo sin aviso. Corrección: AbortController + aviso + flag en vuelo.

**M5 (propio IA A, E-A04) · systemd-networkd-wait-online falla en cada
activación** (online "partial": end0 sin cable queda configuring vía el
archivo netplan en /run `Name=e*` DHCP=yes que sombre
20-wired.network estática). Ruido en failed units + algo re-entra
network-online.target (reintentos18:23 y04:18). Corrección: RequiredForOnline
correcto en el .network efectivo o deshabilitar la unit si nada la usa.

**M6 (propio IA A, E-A06) · PermitRootLogin yes + contraseña root activa +
sshd escuchando en la red del AP.** fail2ban (jail sshd) mitiga. Corrección
recomendada: PermitRootLogin no / AllowUsers jose / restringir ssh al AP.

**M7 (propio IA A, E-A04) · power_save ON en el uplink AIC
(`iw dev wlx... get power_save` → on).** Clásico causante de latencia y
estancamientos en dongles; la latencia medida (~34-70 ms) puede mejorar
apagándolo. Corrección: `iw dev <if> set power_save off` en N2.

**M8 (= IA-B-13, repo+ya documentado) · desplegar.sh mantiene default
HOST=192.168.0.8.** Riesgo de deploy a máquina equivocada si el router
reasigna .8. Corrección: HOST obligatorio.

### BAJA

**B1 (= IA-B-10) · map del limiter de login crece sin tope por IPs.**
**B2 (= IA-B-11) · rand.Read sin chequeo de error en tokens.**
**B3 (= IA-B-12) · re-login no invalida sesiones previas (TTL12 h).**
**B4 (= IA-B-15, vivo sin fuga) · logs accesibles vía panel pueden contener
metadatos; hoy0 ocurrencias de psk=/passphrase.**
**B5 (= IA-B-16) · diagnósticoOK siempre dice "con clientes conectados".**
**B6 (= IA-B-17) · APCalidad.max=2007 inventado (hostapd sin max_num_sta).**
**B7 (propio IA A, E-A06) · doble pila DNS: resolved activo pero
/etc/resolv.conf apunta al ISP; conectar-wifi.sh además usa resolvectl.**
**B8 (propio IA A, E-A03) · archivo netplan en /run sombre la config
estática de end0 (20-wired.network).**
**B9 (propio IA A, carry-over) · regdom efectivo US pese a regdom.service
(D-026 de la auditoría previa; hoy benigno en canal36).**
**B10 (propio IA A, E-A09) · bluetoothd con plugins fallando y WCN_ERR
bt_wake (BT no usado).**

## 3. Hallazgos exclusivos y colaboración

- Exclusivos de IA B: C1, A1, A2, A3, A5, M1, M2, M4, M8, B1-B6.
- Exclusivos de IA A: A6, A7, M5, M6, M7, B7-B10 (y la confirmación en
  vivo de C1, A4 y M3).
- Colaborativos: A4 (IA B código + IA A E-A08 vivo), M3 (IA B hipótesis +
  IA A vivo+refinamiento del mecanismo leases/estaciones).
- Sin discrepancias de fondo: la IA A evalúa los17 hallazgos de IA B y los
  acepta con los matices de severidad ya aplicados arriba (M3 refinada;
  M8 ya estaba documentado en la auditoría previa).

## 4. Áreas no verificadas

- Explotación real de A1/M1 (destructiva; no autorizada).
- Comportamiento tras guardado web (A2/A5) y tras reinicio natural
  (A3/A4) — confirmados solo en código.
- Compilación/tests del backend en esta pasada (fuera del mandato);
  dial.js y el mock taller-web.
- Aislamiento de clientes del AP, seguridad del enlace WPA y firmware del
  dongle AIC (pruebas del driver DKMS quedan pendientes como en la
  auditoría previa).
- `ap.seguridad` se probó con la suposición clave-web==clave-AP (cierta
  hoy por política); si algún día se separan, repetir el test.

## 5. Riesgos prioritarios y siguientes pasos (decisión del usuario)

1. C1 (clave del AP filtrada por API) — fix de una línea en InfoAP.
2. A1 (inyección vía modo.conf) — sanitización + no sourcear.
3. A2-A4 (permisos que regresan a644) — umask/chmod en backend y scripts.
4. A6 (sin watchdog de procesos de red) y A7 (reloj).
5. M6 (SSH root en la red del AP) y M7 (power_save del uplink).

Siguientes pruebas recomendadas (con autorización): guardar SSID indep y
verificar A5+A2 en vivo; doble guardado rápido y contar N2 (M2); reinicio
natural y stat de permisos (A3/A4); `iw set power_save off` y medir
latencia (M7).

## 6. Trazabilidad

- Registro: docs/auditoria-bugs-2026-10/ (00-mandato.md, evidencias.md
  E-A01..E-A11, hallazgos-ia-b.md IA-B-01..17, este informe).
- Estado de la placa al cierre: sin cambios (solo lectura; el único efecto
  secundario fue un less accidental en la consola serie, liberado con
  Ctrl-C/q sin tocar servicios).
