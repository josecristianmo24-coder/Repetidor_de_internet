# Evidencias — auditoría de bugs (IA A)

## E-A01 · 2026-10-23 06:42 · serie · estado base tras el reinicio del usuario
Comando: `uptime; date; systemctl list-units --type=service --state=failed;
systemctl list-timers --all; df -h /; free -m; cat thermal_zone0/temp`
Resultado:
- up 12:55 (boot ~17:47 del 22-oct, reinicio del usuario), load 0.00.
- UNIDADES FAILED: clock-http.service y systemd-networkd-wait-online.service.
- Timers estándar de Debian (apt-daily, logrotate, fstrim, etc.); sin
  timers propios del proyecto.
- Disco 4% de 114G; RAM 3919 MB total, 221 en uso; temp 43.3 C.

## E-A02 · 2026-10-23 · serie · reloj: clock-http falla, timesyncd salva
- `systemctl status clock-http.service`: failed desde el arranque
  (21-oct17:23:56 estampado = arranque real 22-oct ~17:47 con reloj atrasado):
  `no se pudo ajustar el reloj` (curl a1.1.1.1/1.0.0.1 falló: sin uplink
  aún a los pocos segundos de arrancar). Unit: After=network-online.target
  (insuficiente: la asociación del uplink es asíncrona vía N2).
- `journalctl -u systemd-timesyncd -b`: a18:23:24 (36 min después del
  arranque) contactó 0.debian.pool.ntp.org y sincronizó. Conclusión: NTP
  UDP123 NO está bloqueado hoy (premisa del nombre de la unit obsoleta);
  el reloj lo arregla timesyncd, no clock-http. Ventana de reloj malo
  ~36 min tras cada arranque.

## E-A03 · 2026-10-23 · serie · wait-online falla en cada activación
- systemd-networkd-wait-online.service failed: arranque 21-oct17:23:41,
  reintentos 22-oct18:23:03 y 23-oct04:18:26 (algo re-entra
  network-online.target). networkd: online state "partial"; end0
  (sin cable) queda "configuring". /run/systemd/network/
  10-netplan-all-eth-interfaces.network (Name=e*, DHCP=yes) sombre
  /etc/systemd/network/20-wired.network (estática192.168.1.50) para end0.

## E-A04 · 2026-10-23 · serie · stack de red y supervisión de procesos
- wlan0: IP10.42.0.1 la pone networkd vía30-ap-wlan0.network
  (ConfigureWithoutCarrier=yes). wlx: unmanaged por networkd.
- Procesos de red crudos SIN unidad systemd: hostapd (PID1086),
  dnsmasq (1096), wpa_supplicant -B uplink (998), dhclient (1021).
  Solo orangepi-webui tiene Restart=always. Si alguno muere, no se
  relanza hasta reinicio manual/reboot.
- orangepi-repeter.service: oneshot + RemainAfterExit, ExecStartPre
  sleep15, sin Restart. ExecStop: `pkill wpa_supplicant` (mata también
  la instancia global de wpa_supplicant.service, no solo la del uplink).
- dhclient renueva OK (DHCPACK .20, renovaciones cada ~28 min).

## E-A05 · 2026-10-23 · serie · NAT y forwarding
- ip_forward=1; MASQUERADE -o wlx; FORWARD wlan0→wlx ACCEPT y
  RELATED,ESTABLISHED de vuelta; -P FORWARD ACCEPT (política abierta,
  reglas mínimas suficientes hoy).

## E-A06 · 2026-10-23 · serie · servicios escuchando y SSH
- Puertos: dnsmasq53 (10.42.0.1 + loopbacks), systemd-resolved
  127.0.0.53:53 y LLMNR5355, sshd *:22 (¡también en la red del AP!),
  repeter *:8080. /etc/resolv.conf apunta a DNS del ISP (200.53.250.1,
  8.8.8.8, 201.130.193.35), no a127.0.0.53: resolved activo pero
  esquivado por el resolv.conf del sistema; conectar-wifi.sh usa
  resolvectl por enlace. Doble pila DNS, funciona pero confusa.
- sshd_config: `PermitRootLogin yes`; passwd -S: root y jose con
  contraseña activa (P). fail2ban activo con jail sshd (0 baneos hasta
  ahora). Últimos lastb: entradas UNKNOWN en ttyS0 del2/7-oct, nada
  reciente ni por SSH.

## E-A07 · 2026-10-23 · serie · configs dnsmasq/hostapd y cron
- dnsmasq: port53, no-resolv, upstream8.8.8.8/1.1.1.1, dhcp-range
  10.42.0.10-254/12h, gw+DNS10.42.0.1. Sin dhcp-authoritative (menor).
- hostapd: nl80211, hw_mode=a ch36, ieee80211n=1, WPA2-PSK (passphrase =
  la clave compartida del proyecto, política ya decidida D-022/D-045;
  valor NO reproducido aquí; sin country= en hostapd, el regdom lo pone
  regdom.service con el tema US/MX abierto de la auditoría previa;
  canal36 permitido en ambos).
- Sin crontab de usuario/root del proyecto; /etc/cron.d solo stock
  Armbian. No hay watchdog periódico de salud de red.

## E-A08 · 2026-10-23 · serie · wpa_supplicant.conf se recrea en cada arranque
- /tmp/wpa_supplicant.conf: mtime21-oct17:22:03 (creado por N2 en el
  arranque), modo600 (por el chmod de la auditoría previa, E-032).
- scripts/conectar-wifi.sh:62-69 lo recrea con `echo "" >` + `printf >>`
  y SIN chmod: en el próximo arranque volverá a salir con el umask
  por defecto (644). El chmod quedará deshecho tras cada reboot.

## E-A09 · 2026-10-23 · serie · recursos y kernel
- Sin OOM; temp43 C; RAM221/3919 MB; disco4%. Errores de arranque
  Allwinner (spi/mmc "Error applying setting") y WCN_ERR bt_wake
  conocidos/benignos; bluetoothd con plugins vcp/mcp/bap fallando (BT
  no usado). Disconnects USB solo en enumeración de arranque.

## E-A10 · 2026-10-23 · laptop · API y superficie web
- /api/status sin sesión →401; /api/comandos sin sesión →401;
  login con clave falsa →401 "clave incorrecta" sin Set-Cookie;
  /api/session →{"autenticado":false}; / →200.
- Path traversal (/../configs/webauth.conf y ..%2f) →301 del
  servidor Go (redirección segura de net/http); /configs/webauth.conf
  →404. Sin headers Server/X-Powered-By. Login rate-limit NO probado en
  vivo (riesgo de bloquear la propia IP de auditoría); queda para
  verificar en código por la IA B.

## E-A11 · 2026-10-23 · laptop+serie · comprobaciones pedidas por IA B (1-8)
1. ap.seguridad (con sesion): len27, con salto de linea, CONTIENE la
   passphrase del AP (test booleano, valor no impreso). IA-B-01 confirmada
   en vivo.
2. stat ahora: modo.conf600, hostapd.conf600, /tmp/wpa_supplicant.conf600
   (chmod de E-032 vigente; regresan a644 en proximo boot/guardado segun
   IA-B-03/04/05).
3. hostapd.conf tiene exactamente3 claves wpa*: wpa=, wpa_passphrase=,
   wpa_key_mgmt= (grep -o ^[a-z_]+= | grep wpa). Mecanismo de IA-B-01
   confirmado en el origen.
6. iw dev wlan0 station dump vacio en el momento de la prueba mientras
   /api/status devolvia2 clientes (fe:d0:94:63:0e:7c, 28:16:a8:e2:ce:f0)
   con senal/rx/tx vacios. Mecanismo: Clientes() = union(Estaciones(),
   Leases()) con dhcp-range de12h — un dispositivo desasociado conserva su
   lease y aparece como "conectado". Fe:d0:94:63:0e:7c aparece ademas en el
   log de hostapd como disassociated. IA-B-14 refinada y confirmada.
7. Conteo de 'psk=|wpa_passphrase|password':0 en conectar-wifi.log,
   repetidor.log y300 lineas de journal del servicio. IA-B-15 se queda en
   BAJA (sin fuga viva).
8. /usr/bin/eject existe (reglas AIC OK).
