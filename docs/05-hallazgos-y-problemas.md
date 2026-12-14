# Hallazgos y problemas (registro de la sesión)

Este documento existe porque durante la puesta en marcha se perdieron bastante
tiempos en dos fallos que no eran obvios. Si algo vuelve a romperse, empezá por acá.

Convención de evidencia y regla de gestión "solo serie, no WiFi del AP": ver `07-protocolo-serial-y-evidencias.md`.

---

## 1. `ctrl_interface` rompe la asociación en esta placa

**Síntoma.** Después de agregar dos líneas globales al final del config de
`wpa_supplicant`, la subida dejó de asociar. El servicio quedaba `failed`,
`dhclient` no recibía oferta, y el ping al gateway daba 100% de pérdida.

**Diagnóstico.** El debug de `wpa_supplicant -d` mostraba el arranque normal
(config leída, interfaz inicializada en `STATION`, `Added interface`) y después
saltaba directo al apagado. Lo importante es lo que **no** aparecía: ni una sola
línea de escaneo. En modo normal wpa_supplicant escanea y se asocia en segundos.

Las dos líneas agregadas eran:

```
ctrl_interface=/var/run/wpa_supplicant
update_config=0
```

**Causa.** Se agregaron solo para poder usar `wpa_cli` al depurar. Rompen el
escaneo en esta configuración. No está documentado en ningún lado y el síntoma
(es un timeout silencioso) no las señala como responsables.

**Resolución.** Quitarlas. La versión mínima del script —solo soporte de BSSID,
sin esas líneas— funciona. **No volver a agregarlas.**

> Moraleja: agregar líneas de debug a un archivo de configuración puede romper
> la cosa que se está depurando. Es el mismo problema que cambiar el
> comportamiento que se intenta observar.

---

## 2. `bssid` va SIN comillas

**Síntoma.** Con `bssid="38:4C:90:D3:72:F0"`, `wpa_supplicant` no arrancaba.
El script lo ocultaba con `>/dev/null`, así que el servicio fallaba sin decir por qué.

**Causa.** En `wpa_supplicant` la MAC es un valor tipo blob, no una cadena.
Entrecomillarla rompe el parseo.

**Resolución.**

```bash
printf "network={\n\tssid=\"%s\"\n\tpsk=\"%s\"\n\tbssid=%s\n\tkey_mgmt=WPA-PSK\n}\n" "$s" "$p" "$b"
```

Nótese el contraste: `ssid` y `psk` **sí** van entrecomillados, `bssid` no.

---

## 3. El chequeo de éxito del script es falso

Este es el más peligroso de todos, porque hace creer que todo anda bien.

```bash
for i in $(seq 1 30); do
  IP=$(ip -4 addr show $IFACE | grep -oP "inet \K[0-9.]+")
  [ -n "$IP" ] && break
  sleep 2
done
[ -z "$IP" ] && echo "Fallo" && exit 1
```

**El problema.** `ip link set down` followed de `up` **no borra la dirección IP**.
Si la asociación falla pero la IP vieja sigue presente, el bucle sale en la
primera iteración, el script responde `OK` y systemd marca el servicio
`active` — con la placa sin conexión.

**Cómo se detectó.** El servicio decía `active` y la IP era `192.168.0.19`
(la correcta), pero `iw dev ... link` no mostraba nada y el ping a `1.1.1.1`
fallaba.

**Cómo verificar de verdad.** La asociación real se lee del kernel, no de la IP
(en la sesión original del hallazgo9 la subida era el RT3070; en medición por serie 2026-12-03 es el AIC8800D80,
ver hallazgo18):

```bash
sudo /usr/sbin/iw dev wlxc83a35ae2b24 link   # debe decir "Connected to <bssid>"
ping -c2 8.8.8.8                             # y el ping tiene que salir
```

Toda verificación de red en esta placa debe incluir el ping, no solo la IP.

---

## 4. `Type=oneshot` mata a `wpa_supplicant` cuando el script falla

Cuando `conectar-wifi.sh` sale con error, systemd limpia el cgroup del servicio
y se lleva por delante a `wpa_supplicant` y `dhclient`, que son hijos suyos.

**Consecuencia.** Después de un fallo, `wpa_cli` responde
`No such file or directory` y no queda ningún rastro del proceso. Da la
impresión de que nunca arrancó, cuando en realidad seassociate bien y después
lo mataron.

**Consecuencia práctica.** Hay que capturar la evidencia **mientras corre** el
servicio, o correr `wpa_supplicant` a mano en primer plano. Intentar
diagnosticar después del fallo no sirve: el estado ya se borró.

Por eso el script ahora manda su salida a `/var/log/conectar-wifi.log` en vez de
`/dev/null`.

---

## 5. `band=5` no existe en hostapd

**Síntoma.** Con el AP en 5 GHz, `hostapd` rechazaba la configuración con
`1 errors found`, y `wlan0` quedaba `DOWN`.

**Causa.** `band` no es un parámetro válido en la versión instalada.

**Resolución.** Sacarlo. `hw_mode=a` + `channel=36` ya define 5 GHz:

```
hw_mode=a
channel=36
```

**Para ver el error exacto**, hay que correr hostapd a mano, porque el script lo
silencia:

```bash
sudo hostapd -B /opt/orangepi-repeter/configs/hostapd.conf 2>&1 | head -8
```

Ahí sale `Line 6: unknown configuration item 'band'`.

---

## 6. La placa no tiene RTC y NTP no arrancaba (no era el ISP)

**Síntoma.** El reloj de la Orange Pi iba **59 días atrasado** (arrancaba en
julio, estamos en septiembre). Las 3 unidades de `systemd-timesyncd` contra
servicios NTP/latest.errors dan `Packet count: 0` y `Server: n/a`.

**Por qué importa.** Con el reloj corrido, **HTTPS deja de funcionar**: la
validación de certificados falla. Como la idea es administrar la placa por la
web UI sin serial, un reloj roto en cada reinicio deja la placa inmanejable.

**Resolución.** Sincronizar por HTTP, exploiting que el `Date:` de una
respuesta HTTP no usa NTP. Creado `/usr/local/sbin/clock-http.sh`, ejecutado por
`clock-http.service` (enabled, `After=network-online.target`).

```bash
date -s "@$(date -u -d "$(curl -sI --max-time 8 http://1.1.1.1 \
  | grep -i '^date:' | cut -d' ' -f2-)" +%s)"
```

**Zona horaria.** Estaba en `America/Mazatlan` (UTC-7), que no correspondía.
La ubicación es **Ajijic, Guadalajara, Jalisco** → `America/Mexico_City`
(UTC-6, sin horario de verano desde 2022). Corregido.

El síntoma era sutil: la hora **absoluta** ya era correcta (el script setea en
UTC), pero la hora local mostrada quedaba una hora corrida. Por eso el reloj
"parecía bien" en un chequeo y estaba mal en otro.

**Actualización 2026-10-22: `Packet count: 0` no lo causaba el ISP.** Prueba
directa en UDP/123 contra `pool.ntp.org` respondió sin problema, y
`systemd-timesyncd` sincroniza al instante al abrirle su gate de red. La causa
real: el daemon solo conecta si `network_is_online()` es true, y en esta placa
`systemd-networkd` reportaba `ONLINE_STATE=offline` porque su único link
gestionado era `end0` sin cable (`REQUIRED_FOR_ONLINE=yes`); los enlaces WiFi
quedaban `unmanaged` y no contaban para el agregado. El gate se abrió
gestionando el AP:

- `scripts/systemd-network/30-ap-wlan0.network` (instalado en
  `/etc/systemd/network/`): `[Match] Name=wlan0`, `Address=10.42.0.1/24`,
  `ConfigureWithoutCarrier=yes`. Es la misma address que ya pone
  `iniciar-hotspot.sh`, sin DHCP, así que no choca con nada.
- `scripts/systemd-network/20-wired.network`: se agregó
  `[Link] RequiredForOnline=no` a la config original de Armbian (end0 deja de
  ser obligatorio para el estado global).

Resultado verificado: `ONLINE_STATE=partial`, `System clock synchronized: yes`
contra `0.debian.pool.ntp.org`, poll cada ~64 s — **la hora se corrige sola en
cada arranque, apenas hay internet**. Antes del primer sync el arranque ya
restaura la última hora guardada en `/var/lib/systemd/clock` (por eso ya no
arranca en 1970). El workaround HTTP (`clock-http.sh`) sigue instalado como red
de seguridad, y el backend (`RelojEstado()` en `service.go`) sigue verificando
contra la cabecera `Date:` de HTTP. El RTC sigue muerto: sin NTP ni HTTP el
reloj queda corrido tras cada apagado.

---

## 6b. El dominio regulatorio estaba en `country=00`

**Síntoma.** El kernel operaba en `country=00` (mundo, sin país), donde las
bandas de 5 GHz aparecen marcadas **`(no IR)`**. Eso restringe la
operación: la banda `5170-5250` figuraba como `20 mBm (no IR)`.

**Causa.** Nadie fijó el país. En una placa en México corresponde `MX`.

**Resolución.**

```bash
sudo iw reg set MX     # el kernel muestra 98, que es el código interno de MX
```

Antes: `(5170 - 5250 @ 80), (N/A, 17), (N/A), AUTO-BW`
Después: `(5170 - 5250 @ 80), (6, 20), (N/A), AUTO-BW`

Persistencia con `regdom.service` (`Before=orangepi-repeter.service`, enabled),
porque `iw reg set` en runtime no sobrevive un reinicio. **Ojo (auditoría
del 22-oct-2026):** la unit corre en cada arranque (`systemctl status` OK,
journal con exit 0), pero al medir después el dominio efectivo reporta
`country US`. La causa no se pudo confirmar en solo lectura; el
`MX` manual sigue sirviendo para la sesión de trabajo.

**Nota:** `cfg80211` en este kernel **no expone** el parámetro de módulo
`regdom` (`modinfo cfg80211 | grep parm` vacío), así que la vía del módulo no
servía. Por eso se usó una unit.

**Importante:** cambiar el dominio regulatorio **no tira abajo el AP**. Se
verificó que `wlan0` siguió `UP` después del cambio.


---

## 7. Comandos largos por serial se corrompen

**Síntoma.** Un comando con un base64 de 1564 caracteres falló con un error
imposible: `tee: /opt/.../redes.conf: No existe el fichero o el directorio`,
en un directorio que sí existía y era escribible.

**Causa.** La línea de comando se corrompió al pasar por la PTY. El `tee`
recibió una ruta truncada.

**Resolución.** Mandar los payloads largos **por separado** del resto del
comando, y no encadenarlos con `;`. El base64 se aplicó bien cuando fue su
propio comando.

---

## 8. Timeouts de `opi.sh` que no son fallos

Varios comandos "dieron timeout" y sin embargo **funcionaron**. Causa: al
encadenar varios `./opi.sh` seguidos, los marcadores se desalinean y el que
espera el marcador equivocado expira.

Un caso concreto: el reinicio de `orangepi-repeter` tarda hasta ~60 s porque el
script espera ese tiempo por la IP. Con el timeout por defecto, `opi.sh` se
rendía antes, pero el servicio terminaba bien.

**Regla práctica.** Ante un timeout, **mirar el log crudo antes de asumir que
falló**:

```bash
tail -c 400 /tmp/opencode/opi-serial.log | cat -v
```

Si el marcador `__OPIEND_<n>__` aparece, el comando corrió.

---

## 9. Topología y BSSIDs reales

> **Tabla histórica.** Mide la sesión del hallazgo9, con el RT3070 como subida.
> Hoy (22-oct-2026) la subida es el dongle AIC8800D80 `wlxc83a35ae2b24`
> (hallazgo18) y el router ARRIS-72F2 reporta BSSID `38:4c:90:d3:72:f0`; el
> AP interno sigue en `wlan0` (`94:23:72:0f:22:62`). El RT3070 quedó de
> reserva vivo.

Datos medidos, no supuestos:

| Radio | Interfaz | Rol | BSSID/MAC | Vel. | Señal vista desde la lap |
|---|---|---|---|---|---|
| Ralink RT3070 (USB, antena grande) | `wlx000c43af05e7` | **subida** 2.4 GHz | `00:0c:43:af:05:e7` | 65 Mbit/s | 100 |
| Unisoc UWE5622/AW859A (interno) | `wlan0` | **AP** 5 GHz | `94:23:72:0f:22:62` | 1170 Mbit/s | 100 |
| TP-Link RTL8192EU (USB) | `wlxccbabd6ea9e9` | libre / repuesto | `cc:ba:bd:6e:a9:e9` | 130 Mbit/s | 100 |

Router: `ARRIS-72F2`, BSSID `38:4C:90:D3:72:F0`, **solo 2.4 GHz**, canal 6.

**Por qué el RT3070 iba de subida y no de AP (en esa medición):** es 1x1 y lento (65 Mbit/s), pero
su antena grande es la que mejor atraviesa un piso. La señal de la Orange Pi
subiendo al router era de las mejores disponibles, y la banda también importa: si
la Orange Pi usara el mismo radio 5 GHz para subir y para servir, la cobertura
se reduce.

El AP interno sí aguanta 5 GHz y rinde 1170 Mbit/s, así que se lo puso a
sirviendo clientes en 5 GHz, que es donde se consume el ancho de banda local.

**Riesgo de assignment inverso (por qué el pin importa):** la Orange Pi tiene
un AP 2.4 GHz con el mismo nombre de red que el router, y más señal. Sin `bssid`
en la config del cliente, la Orange Pi terminaría conectándose a **su propio AP**.
Sería un bucle, y la subida se caería. Ver hallazgo 2 para la sintaxis.

---

## 10. Estado del AP y por qué quedó en 5 GHz

El AP quedó en 5 GHz canal 36, no en 2.4 GHz. Razón: el objetivo es dar
velocidad a los dispositivos del segundo piso, que están cerca de la Orange Pi.
En 2.4 GHz el ambiente está saturado (la lap ve 14 redes en el mismo canal 6).

El tradeoff: 5 GHz tiene menos alcance. Si la Orange Pi queda lejos de los
dispositivos, conviene bajar el AP a 2.4 GHz canal 11, que no se pisa con el
canal 6 del router. Para eso alcanza con editar `hw_mode=g` y `channel=11` en
`configs/hostapd.conf` y reiniciar el servicio.

---

## 11. Pendientes que no se resolvieron

- **Prueba end-to-end**: falta asociar un teléfono al AP y comprobar que sale a
  internet. La placa tiene red, pero eso no prueba que el NAT funcione desde un
  cliente real.
- **Estados de la web UI incorrectos**: reporta `uplink.ssid` vacío,
  `uplink.ip` como `10.42.0.1` (que es la IP del AP, no de la subida) y
  `channel` vacío. Es un bug de la API, no de la red.
- **Los scripts duplicados en la raíz** (`/opt/orangepi-repeter/*.sh`) están
  obsoletos y no los usa nadie. El servicio usa `scripts/`. Deberían borrarse
  para que nadie los edite por error.

Resueltos en esta sesión: la zona horaria (`America/Mexico_City`) y el intento
de dominio regulatorio (`MX`; ver 6b: la unit existe pero el dominio efectivo
sigue reportando US al medir).


---

## 12. `port=0` en dnsmasq: "con barras y sin internet"

Este fue el fallo más difícil de encontrar, porque **todo lo demás daba bien**.

### Síntoma

El equipo se asociaba al repetidor, veía las barras llenas (el AP de 5 GHz tiene
muchísima más señal que el router de 2.4 GHz), y no tenía internet. Al apagar y
encender el repetidor a veces funcionaba, lo que sugería un problema de roaming
y no de configuración.

### Lo que se descartó primero

Todo el camino de datos estaba bien, y con contadores que lo demuestran:

```
-A FORWARD -i wlan0 -o wlx000c43af05e7 -j ACCEPT          3791 pkts 1470K
-A FORWARD -i wlx000c43af05e7 -o wlan0 -m state ... ACCEPT  10993 pkts   12M
-A POSTROUTING -o wlx000c43af05e7 -j MASQUERADE
-P FORWARD ACCEPT        net.ipv4.ip_forward = 1
```

(Contadores de la sesión original del hallazgo12, con el RT3070 como subida;
la forma del camino es la misma con el AIC8800D80, cambiando el nombre de la
interfaz.)

Es decir: 3791 paquetes salieron del AP hacia internet y 10993 volvieron. El
NAT funcionaba. También funcionaban `hostapd`, el DHCP y la asociación.

### La causa

El socket delata todo:

```
$ ss -lunp | grep -E ':(53|67) '
UNCONN 0 0  0.0.0.0%wlan0:67   users:(("dnsmasq",pid=7966,fd=4))
```

**Solo el puerto 67 (DHCP). No hay ningún socket en el 53.** El motivo estaba en
el propio `dnsmasq.conf`, y era una contradicción interna:

```
port=0                      <- dnsmasq NO sirve DNS
dhcp-option=6,10.42.0.1     <- pero le anuncia al cliente que use 10.42.0.1 como DNS
```

El equipo se asociaba, recibía una IP válida, ruteaba perfecto por el NAT… y
cada consulta de nombre se perdía. El sistema operativo marca esa situación como
"sin conexión" aunque el enlace funcione, y por eso parecía un problema de
roaming y no de configuración.

Un chequeo rápido que lo confirma, sin necesitar un cliente real:

```bash
ss -lun | grep ':53 ' || echo "no hay DNS: por eso no navega"
```

### La corrección

`iniciar-hotspot.sh` ahora genera una config coherente: dnsmasq **sí** escucha
DNS y reenvía a resolvers públicos.

```
port=53
no-resolv
server=8.8.8.8
server=1.1.1.1
cache-size=1000
```

`no-resolv` es importante: sin él, dnsmasq lee `/etc/resolv.conf`, que en esta
placa apunta al stub local de `systemd-resolved` (`127.0.0.53`). Para los
clientes de la red del AP ese stub no existe; para dnsmasq sí, pero conviene no
depender de él.

Y el script ahora **verifica el socket** después de arrancar, no solo el proceso:

```bash
ss -lun 2>/dev/null | grep -q ":53 " || die "dnsmasq no escucha DNS en $ap_ip:53"
```

### El chequeo de salud que mentía

La web reportaba `dnsmasq: OK` porque miraba el proceso:

```go
"dnsmasq": runOK("pgrep -x dnsmasq >/dev/null", 6),
```

`dnsmasq` estaba corriendo perfectamente y sirviendo **nada**. Se partió en dos
chequeos que sí preguntan al socket:

```go
"dhcp": runOK("ss -lun 2>/dev/null | grep -q ':67 '", 6),
"dns":  runOK("ss -lun 2>/dev/null | grep -q ':53 '", 6),
```

**Lección general: un chequeo de salud que pregunta "¿existe el proceso?" no
detecta un servicio que arrancó pero no está haciendo su trabajo.**

### Una bomba de tiempo residual: `/etc/dnsmasq.conf`

El paquete de la distro dejó un `/etc/dnsmasq.conf` con un rango de otra red:

```
interface=wlan0
bind-interfaces
dhcp-range=192.168.50.10,192.168.50.50,12h
```

No molesta hoy: `dnsmasq.service` está `disabled` y el script arranca el suyo
con `-C /opt/orangepi-repeter/configs/dnsmasq.conf`, que no lee el de `/etc`.
Pero si algún día alguien habilita el servicio del sistema, probaría de servir
DHCP en `192.168.50.x` y chocaría con el de la placa. Está pendiente neutralizarlo.

### Verificación

Consultas DNS reales contra el resolutor del AP, y navegación desde un cliente
conectado de verdad:

```
10.42.0.1   google.com       -> OK 42 ms  0.4.192.178
10.42.0.1   api.github.com   -> OK 85 ms  0.4.140.82
```

Desde la notebook conectada al AP: `google.com`, `github.com` y `youtube.com`
resolvieron, y `https://www.google.com` devolvió `200`.

---

## 13. El BSSID anclado en la notebook la mandaba a la red lenta

Al revisar el bug de DNS apareció lo segundo que reportaba el usuario: "si no
apago y prendo el repetidor, no se conecta".

Visto desde la notebook, las dos redes que emitían el mismo nombre:

```
94:23:72:0F:22:62  ARRIS-72F2  5180 MHz  señal 100  <- el repetidor, 5 GHz
38:4C:90:D3:72:F0  ARRIS-72F2  2437 MHz  señal  65  <- el router, 2.4 GHz
```

El repetidor es claramente el más fuerte, y sin embargo la notebook estaba
**anclada al router de 2.4 GHz** porque en las pruebas anteriores se le fijó el
BSSID a propósito, para poder distinguir siempre de qué radio venía cada paquete
durante el diagnóstico del modo puente.

O sea: el problema de "se conecta lento" lo había causado el anclaje que se
puso para diagnosticar. Se quitó el anclaje y la notebook pasó sola al
repetidor:

```
$ iw dev wlan0 link
Connected to 94:23:72:0f:22:62 (on wlan0)
	SSID: ARRIS-72F2
	freq: 5180.0
	signal: -44 dBm
```

Diferencia medida de latencia hacia `8.8.8.8`:

| Ruta | Banda | Latencia |
| --- | --- | --- |
| Router (con anclaje) | 2.4 GHz | 114 – 281 ms |
| Repetidor (sin anclaje) | 5 GHz | **34 – 38 ms** |

Ahora la web muestra el BSSID del AP y un botón que copia el comando `nmcli`
para anclar un equipo al repetidor a propósito, que es lo contrario de lo que
se había hecho.

---

## 14. No hay roaming inteligente, y no se puede hacer

El usuario preguntó si podía existir un modo en que el equipo, si ve que el
router le da poca señal, se pase solo al repetidor.

**No, y no por falta de intento: es una limitación real del estándar y del
hardware.**

- **Entre el router y el repetidor** haría falta 802.11k/r/v (vecinos, roaming
  rápido, transición de BSS). El lado que decide es el router ARRIS, que no
  expone esa configuración. No hay forma de coordinarse con él.
- **Dentro del repetidor** (elegir 5 GHz sobre 2.4 GHz) se podría con 802.11v
  o con dos BSS advertised por el mismo AP. Se probó y **el driver lo rechaza**:

```
$ iw dev wlan0 interface add wlan0.1 type __ap
command failed: Operation not permitted (-1)
```

El Unisoc UWE5622 no permite interfaces virtuales de AP, y solo hay una radio
interna. No hay segundo BSS que ofrecer.

### Lo que sí funciona, y es lo que hace el sistema

El equipo **ya elige la más fuerte** cuando ve dos AP con el mismo nombre. Por eso
el mismo SSID funciona: no hay que desconectarse de una red para conectarse a
la otra. El problema nunca fue la elección, fue que la ruta del repetidor estaba
rota por el bug de DNS (hallazgo 12) y la notebook estaba anclada al router
(hallazgo 13).

### La alternativa que sí da control

`ssid_indep` publica un nombre propio (`Repeater`). Con nombre distinto no hay
confusión posible: si el equipo está en `Repeater`, está en el repetidor, siempre
por la ruta de 5 GHz. Se pierde el traspaso automático al router, y se gana la
garantía.

### Limitación honesta del caudal

Aunque el equipo se conecte al repetidor por 5 GHz, **el tramo final hacia el
router es el dongle USB RT3070 de 2.4 GHz**. El ancho de banda total queda
topado por ese eslabón, no por el AP. Lo que mejora de verdad es la latencia y
la cobertura, no el pico de descarga. Entrar por Ethernet es lo único que quita
el cuello de botella.


---

## 15. El driver Unisoc no llena `station dump`: la web decía "Clientes: 0" con gente conectada

Con la notebook asociada de verdad al AP (5 GHz, `-44 dBm`, navegando), la lista
de clientes de la web salía vacía. El motivo:

```
$ iw dev wlan0 station dump
(no imprime nada)
```

El driver Unisoc en modo AP no reporta estaciones por `station dump`, aun cuando
`iw dev wlan0 link` y el ARP confirman la asociación:

```
$ ip neigh show dev wlan0
10.42.0.20 lladdr c8:94:02:32:5f:a7 REACHABLE   <- la notebook, conectada
10.42.0.211 lladdr fe:56:2f:37:2d:a8 DELAY
```

La corrección del backend junta tres fuentes: `station dump` (señal/rx/tx/tiempo,
cuando el driver lo da), ARP del AP (quién está vivo) y `leases` de `dnsmasq`
(para nombrar los equipos). Con eso la pestaña Clientes muestra lo que hay.

De paso se arregló un bug latente: el parseo de `dnsmasq.leases` guardaba los
campos corridos y la columna IP mostraba el timestamp de vencimiento en vez de
la dirección.

## 16. Valores con espacios en `modo.conf` se rompían: el AP salía con SSID "Repeater"

### Síntoma

Al aplicar una red independiente cuyo nombre tenía espacios
(`ARRIS-72F2 2DO PISO`), la web guardaba el nombre en `modo.conf`, pero el AP
arrancaba con **`ssid=Repeater`** (el valor por defecto). En `hostapd.conf`
aparecía `ssid=Repeater` y la clave correcta.

### Causa

Los archivos de configuración se escribían como `clave=valor` **sin comillas** y
el script del AP los lee con `source`. En bash, una línea como:

```
ap_ssid_indep=ARRIS-72F2 2DO PISO
```

no asigna la variable: `2DO PISO` se trata como un comando aparte, "2DO" no
existe, y el prefijo `ap_ssid_indep=...` muere con ese comando fallido. La
variable queda **vacía**, y el script cae al default `Repeater`:

```
$ bash -c '. /opt/orangepi-repeter/configs/modo.conf; echo "[$ap_ssid_indep]"'
modo.conf: línea 4: 2DO: orden no encontrada
ap_ssid_indep=[]
```

Con nombres de una sola palabra nunca apareció: un valor sin espacios no tiene
ese problema.

### La corrección

- El backend ahora escribe los valores **entre comillas dobles**, que `source`
  interpreta bien: `ap_ssid_indep="ARRIS-72F2 2DO PISO"`.
- `leerKV` quita esas comillas al leer, así la web muestra el nombre limpio.
- La validación ya rechaza comillas dentro del SSID y de la clave, así que el
  formato es seguro (nunca hay una `"` escapada de más).

### Verificación

Con el SSID con espacios, el `source` produce el valor correcto y el AP arranca
con `ssid=ARRIS-72F2 2DO PISO`. En la verificación de ese momento `modo.conf`
decía `modo="mismo_ssid"`; hoy (22-oct-2026) dice `modo="ssid_indep"` — el
archivo cambia con cada guardado desde la web.

---

## 17. Sin red raíz, la cadena de arranque cortaba: la placa quedaba inalcanzable

### Síntoma

Al enchufar la placa en un lugar donde **no hay red raíz**, el repetidor no
volvía: sin AP y sin web, no había manera de entrarle (el caso que disparó esta
pasada: se desconectó, se conectó en otra parte y quedó muda para siempre).

### Causa

`orangepi-repeter.service` es un `oneshot` que ejecuta dos `ExecStart` en
cadena:

```
ExecStart=/opt/orangepi-repeter/scripts/conectar-wifi.sh      # nivel 2
ExecStart=/opt/orangepi-repeter/scripts/iniciar-hotspot.sh     # nivel 3
```

Si el primero sale con código distinto de 0 (`die` ante cualquier problema de
la subida: red no encontrada, sin IP, no asociado), systemd **aborta el oneshot**
y el segundo nunca corre. Y `iniciar-hotspot.sh` además abortaba si no veía
`wpa_supplicant` o una IP en la subida. Resultado: sin red raíz no salía el AP
ni la web, y la placa quedaba inalcanzable — exactamente lo que el usuario
necesita evitar al mudarla de lugar.

Un segundo problema salió simulando la falla: en un **reinicio** del servicio,
la interfaz de subida conserva la IP vieja de una asociación anterior (nadie la
limpia) y `wpa_supplicant` sigue corriendo aunque esté desasociado. El chequeo
"NAT si hay IP" le tomaba la palabra y armaba NAT con una IP de mentira.

### La corrección (arranque por niveles)

- `conectar-wifi.sh` (nivel 2) ahora es **soft-fail**: si no hay red raíz,
  loguea `AVISO` y sale con 0 para que systemd siga con el nivel 3. Deja
  `wpa_supplicant` corriendo para que la placa se asocie sola cuando la red
  aparezca. También hace `ip addr flush` al bajar la interfaz, así una IP vieja
  nunca se queda aparentando subida.
- `iniciar-hotspot.sh` (nivel 3) levanta **siempre** hostapd + DHCP + DNS. El
  NAT solo se arma si la subida es real: `wpa_supplicant` vivo **y** asociado
  según el kernel (`iw dev link`) **y** con IP. Sin eso, queda "modo
  configuración" con la web disponible.
- Los casos de config rota (redes.conf vacío/faltante, modo/banda inválidos)
  caen a defaults con `AVISO` en vez de abortar, así el AP **siempre** sale.

### Verificación

Probado por serial en la placa, los dos caminos:

| Escenario | Resultado |
| --- | --- |
| Con red raíz (ARRIS) | asociado + IP `192.168.0.19` + NAT 1 + AP + web 200 |
| Sin red raíz (redes.conf vacío) | conectar `AVISO` y sigue; AP arriba; **NAT 0**; web `200` en `10.42.0.1` |

Y la placa volvió sola al estado normal al restaurar `redes.conf` y reiniciar.

---

## 18. Dongle WiFi USB Steren (AIC8800D80): dos parches al driver DKMS

Contexto: dongle WiFi6 USB de Steren con chipset AIC8800D80, driver de
terceros `aic8800-fdrv-dkms/6.4.3.0` (fork de ronnyf sobre el código de AIC
Semi), instalado en la placa en `/usr/src/aic8800-fdrv-dkms-6.4.3.0/`. Kernel
Armbian `6.18.44-current-sunxi64` (H616, Orange Pi Zero 3). Verificado contra
la placa el 2026-10-22. Hicieron falta dos parches: uno para que el módulo
cargara sin tirar el kernel, otro para que el driver conociera el ID USB final
del dongle.

### Cómo se presenta el dongle (secuencia de modos)

| Modo | ID USB | product | Qué pasa |
| --- | --- | --- | --- |
| Pendrive (MSC) | `a69c:572f` | trae `setup.exe` | Arranca como memoria; hay que `eject /dev/sda` |
| WiFi transitorio | `368b:8d80` | "AIC Wlan" | Cambia de modo tras el eject; el driver lo conocía |
| WiFi final | `368b:8d8e` | "AIC 8800D80" | El que usa el dongle en servicio → probe automático → interfaz `wlxc83a35ae2b24` |

### Parche 1: el módulo crasheaba el kernel al cargarlo

**Síntoma.** Un oops de kernel al hacer `modprobe aic8800_fdrv`:

```
BUG_ON(!page) en patch_map() (arch/arm64/kernel/patching.c, kernel v6.18)
  ftrace_init_nop → aarch64_insn_write_literal_u64 → vmalloc_to_page(...)
```

`vmalloc_to_page` recibía la dirección de una entrada ftrace desalineada y
devolvía NULL.

**Causa raíz.** La fuente del aic genera secciones `.text.unlikely` con
alineación 4 (por partial-inlining de GCC a causa de `cmd_dump.part.0`), que
caen en offset ≡ 4 (mod 8) dentro del módulo. El kernel se compiló con
`CONFIG_FUNCTION_ALIGNMENT=8` y sin `CONFIG_READABLE_ASM`, así que la build
externa **no** pasa `-fno-partial-inlining`. En el sitio de parcheo,
`ftrace_call_adjust` devuelve offset 0 ("Misaligned patch-site"), `rec->ip`
queda en 0, `ALIGN_DOWN(0-12, 8)` envuelve a ~0 → `vmalloc_to_page(NULL)` →
`BUG_ON(!page)`. Solo este driver lo provoca: ni `8192eu` ni los módulos
in-tree emiten `.text.unlikely` con el mismo toolchain.

**Fix.** Línea 1 añadida en los DOS Makefiles:

```
ccflags-y += -fno-reorder-blocks-and-partition -fno-partial-inlining
```

en:

- `/usr/src/aic8800-fdrv-dkms-6.4.3.0/aic8800_fdrv/Makefile`
- `/usr/src/aic8800-fdrv-dkms-6.4.3.0/aic_load_fw/Makefile`

Para reaplicar (idempotente, sirve tras reinstalar el .deb):

```bash
for m in aic8800_fdrv aic_load_fw; do
  f=/usr/src/aic8800-fdrv-dkms-6.4.3.0/$m/Makefile
  grep -q 'fno-partial-inlining' "$f" || \
    sed -i '1i ccflags-y += -fno-reorder-blocks-and-partition -fno-partial-inlining' "$f"
done
```

**Verificación.**

```bash
readelf -S aic8800_fdrv.ko | grep text.unlikely    # 0 resultados
sudo modprobe aic8800_fdrv                          # limpio: FWR-0/DRV-0 y
                                                    # "usbcore: registered new interface driver aic8800_fdrv"
```

### Parche 2: el driver no conocía el ID USB 368b:8d8e

**Síntoma.** Tras el `eject`, el dongle pasa a su modo WiFi final con ID
`368b:8d8e`, y el probe imprimía `aicwf_usb_probe ... unsupported` (el
`chipmatch` no tenía ese caso) y, al limpiar, un oops secundario en
`aicwf_usb_free_urb` (NULL). El driver solo conocía `a69c:8d80`, que es el ID
transitorio.

**Fix en 3 puntos** (todos en `/usr/src/aic8800-fdrv-dkms-6.4.3.0/aic8800_fdrv/`):

a) `aicwf_usb.h`: añadir en **los dos** bloques de defines (líneas ~35 y ~44;
   hay dos `#if` de plataforma):

```c
#define USB_PRODUCT_ID_AIC8800D8E 0x8d8e
```

b) `aicwf_usb.c`, función `aicwf_usb_chipmatch` (rama D81-family, línea
   ~2328): añadir `|| pid == USB_PRODUCT_ID_AIC8800D8E` al final de la
   condición que asigna `chipid = PRODUCT_ID_AIC8800D81` con rx_aggr.

c) `aicwf_usb.c`, `id_table` (~línea 2621):

```c
{USB_DEVICE(USB_VENDOR_ID_AIC_V2, USB_PRODUCT_ID_AIC8800D8E)},
```

`USB_VENDOR_ID_AIC_V2` es `0x368B` y ya estaba definido en `aicwf_usb.h`.

**Verificación.** Tras `sudo dkms install aic8800-fdrv-dkms/6.4.3.0`, `depmod`
regenera `modules.alias` con el alias nuevo, así que el driver se **auto-carga
al enchufar** el dongle y aparece la interfaz `wlxc83a35ae2b24`.

### Persistencia (ojo)

Los dos parches viven en `/usr/src`, así que **sobreviven reboots y
`dkms rebuild`** (un upgrade de kernel solo recompila; ver `docs/06` para los
fallo DKMS del upgrade). **Se pierden si se reinstala el .deb**: `dpkg -i`
reescribe `/usr/src` y los pisa. Tras reinstalar el .deb hay que reaplicar el
sed del parche 1, los 3 puntos del parche 2 y volver a correr `dkms install`.

---

## 19. El backend web sigue hablando con la interfaz antigua del uplink

**Contexto.** Con el [hallazgo 18](#18-dongle-wifi-usb-steren-aic8800d80-dos-parches-al-driver-dkms)
el uplink pasó del dongle Ralink RT3070 (`wlx000c43af05e7`) al AIC8800D80
(`wlxc83a35ae2b24`). Los scripts de red ya prueban ambos nombres como
candidatos, pero el backend Go no: definía `IfSubida = "wlx000c43af05e7"` como
constante, y esa constante alimentaba el estado del uplink, `/api/escanear`,
`/api/redes` y dos comandos de la consola (`subida_link`, `subida_info`).

**Síntoma (verificado por serie y por API el 2026-10-22, antes del fix).** Con
el repetidor funcionando —asociado al router, con internet (41 ms) y NAT
activa— la web del panel mostraba la subida "abajo", `diagnostico.motivo =
sin_asociacion` y `direcciones = []`. En `/api/status`, `uplink.interfaz`
decía `wlx000c43af05e7`, `uplink.mac` devolvía `(sin salida) exit status 1` y
ssid, ip, señal y canal salían vacíos o en 0. Es decir: el diagnóstico de la
web mentía justo en el caso que existe para describir.

**Qué NO está roto.** El AP, el DHCP, los clientes, el DNS, el reloj, el NAT y
`salud.internet` salen bien; la placa repite sin problemas. El bug era de
lectura, no de red.

**Solución (desplegado y verificado en vivo el 23-oct-2026).** Misma
idea que en los scripts: `config.go` ahora detecta la interfaz de subida por
candidatos (`wlxc83a35ae2b24`, `wlx000c43af05e7`, o la que exista con IP de la
red raíz) vía `CandidatosSubida`/`DetectarSubida`/`IfSubida` (con
`uplink_if` opcional en `modo.conf` para forzar una), `service.go` y
`terminal.go` usan esa detección, y hay tests con RED→GREEN. Desplegado con
`web/desplegar.sh` el 23-oct-2026 con autorización del usuario; verificado en
vivo: `uplink.interfaz = wlxc83a35ae2b24`, `estado = arriba`, `motivo = ok`,
`/api/status` en ~1.4 s (antes hasta 18 s con el bug). El RT3070 sigue vivo
como reserva, así que la detección por candidatos es la que cubre los dos
casos.

---

## 20. Internet "deplorable": power save del dongle, colas sin AQM y hostapd roto por dos lineas de mas

**Contexto.** El usuario reporto que abrir paginas con el repetidor era lento
comparado con conectarse directo al modem. Investigacion con mediciones (1-nov
2026): el AP 5 GHz daba 135 Mbps y ping de 2.9 ms al cliente (no era el
cuello de botella), pero el uplink 2.4 GHz oscilaba (MCS 1-4, senal -66 dBm)
y el ping de internet a traves del repetidor llegaba a 462 ms (avg 242, mdev
148) con solo 0.6-0.76 Mbps. Tres causas confirmadas: (1) el driver AIC8800
trae `ps_on=1` (power save de FIRMWARE; el `iw set power_save off` de los
scripts solo apaga el de mac80211), (2) las ~257 colas mq del dongle iban con
`pfifo_fast` (hasta 1000 paquetes por cola, sin AQM) = bufferbloat puro, y (3)
congestion real de 2.4 GHz (vecinos en canales adyacentes).

**Soluciones aplicadas (repo + placa, 1-nov-2026).**

- `/etc/modprobe.d/aic8800.conf`: `options aic8800_fdrv ps_on=0`.
- `/etc/sysctl.d/99-sqm.conf`: `net.core.default_qdisc=cake` (fuente en
  `scripts/sysctl.d/`). Ojo: en este kernel+driver `tc qdisc replace` sobre
  los hijos mq falla con "Failed to find specified qdisc", asi que el SQM NO
  va por tc sino por default_qdisc, que mq aplica al registrar cada cola.
- `conectar-wifi.sh` (N2): verificacion de cake al final ("SQM cake activo").
- `iniciar-hotspot.sh` (N3): hostapd con `ctrl_interface=/var/run/hostapd`.

**Dos lineas que rompieron el AP (no volver a agregarlas).** En la misma
pasada se probo agregar al generador de hostapd.conf:

1. `country_code=MX` -> hostapd moria en `COUNTRY_UPDATE` ("Interface
   initialization failed"); el servicio entero fallaba, el AP nunca subia y la
   placa parecia muerta (solo se veia el WiFi raiz).
2. `vht_oper_chwidth=1` -> con el driver Unisoc (reporta canales fantasma
   0/2/6/10... en la lista) hostapd cae en "DFS chan_idx seems wrong;
   vht-oper-width: 1" y la inicializacion falla. El AP negocia 80 MHz igual
   sin esa linea (medido).

Tambien se retiro `iw reg set MX` de N2: en la regdb de este kernel MX dejo
el AP a 17 dBm (default/US eran 23) sin ningun beneficio. El regdomain
default del arranque ya funcionaba.

**El susto del board "muerto" (1-nov).** Tras un reboot el AP no volvio y la
placa no respondia por SSH: en realidad el arranque de las 19:03 termino
bien (`Finished orangepi-repeter.service`); el cable serie (daemon
`opi-serial.py`) abierto mientras la placa booteaba metio basura en TX que
interumpio el autoboot de U-Boot (prompt `>` sin arrancar). Recuperado por
serie: `boot` con `\r\n` (U-Boot de este board no ejecuta con LF solo) y
despues login `jose`. Leccion: cerrar el daemon serie ANTES de reiniciar.

**Resultados (1-nov-2026, tras los fixes, mismo escenario).** Con el stack
completo (ps_on=0 + cake + boot limpio): ping a traves del repetidor avg 74
ms / mdev 7.5 / max 95 (antes 242/148/462) y curl 3.1 Mbps (antes 0.6-0.76).
`NTPSynchronized=yes` tras reboot (el fix del reloj del hallazgo 6 sobrevive
al reinicio). A las ~19:30 (hora pico) el aire 2.4 GHz se degrado otra vez
(ping al propio router 374 ms avg, RX en MCS 0, curl directo del board 1.6
kbps): no es el reenvio sino el enlace/ISP. Mapa de canales de esa hora:
ch6 (ARRIS, -55) apretado entre Familia ch4 (-52, se solapa) y ch7 (-72);
ch1 con INFINITUM -52 y Megacable -62; ch11 con Mega -56. Acciones que
quedan del informe y dependen de fisica/admin del router: mover el canal del
ARRIS a 1 o 11, y poner el dongle en cable USB de extension (objetivo -55
dBm o mejor). El dongle solo ve 2.4 GHz del ARRIS (sin 5 GHz a la vista), asi
que uplink en 5 GHz no es opcion sin tocar el modem.

### Canales medidos en wlan0 (2026-12-09)

`sudo iw list` por consola serie en la placa (`wlan0` = `phy#1`, driver
Unisoc) con `iw reg get` en `country US: DFS-FCC`:

- **2.4 GHz**: canales 1-11 habilitados (20 dBm); 12-14 `disabled`.
- **5 GHz sin DFS**: 36, 40, 44, 48, 149, 153, 157, 161, 165 (20 dBm).
- **5 GHz con DFS** (`radar detection`): 52-64 y 100-144.
- **Deshabilitados**: 34, 184, 188 y los canales "fantasma" (2, 6, 10...) que
  el driver reporta arriba de 5960 MHz.

El selector de canal de la web solo ofrece los dos primeros conjuntos y
`iniciar-hotspot.sh` rechaza cualquier otro valor. Los canales DFS siguen
bloqueados porque hostapd no inicializa con ellos en este driver
(`DFS chan_idx seems wrong`), y `country_code=MX` / `vht_oper_chwidth=1` siguen
prohibidos por la misma razón.

---

## 21. Uplink por cable: el script solo hablaba WiFi

**Sintoma (23-nov-2026):** al conectar un cable ethernet a la Orange Pi en otra red y
desconectar el dongle AIC, la placa NO repitio el internet.

**Causa:** `scripts/conectar-wifi.sh` solo aceptaba `wlx[0-9a-f]{12}` como
`uplink_if` y su autodeteccion solo miraba los dongles WiFi. Con el cable puesto,
la placa caia al default RT3070, `wpa_supplicant` fallaba y nunca se pedia IP por
`end0`. Ademas `systemd-networkd` le pone IP estatica 192.168.1.50/24 a `end0`
(`20-wired.network`), que solo sirve en el banco. El backend tampoco aceptaba
`end0` en `ValidaInterfazSubida()` (config.go).

**Fix desplegado 23-nov-2026:** `es_uplink()` acepta `wlx...` o `end0`;
autodeteccion con prioridad de cable SOLO si tiene link (`LOWER_UP`, asi una placa
sin cable sigue usando WiFi como antes); rama cable sin wpa_supplicant/iw, con
`ip addr flush` + `dhclient end0` y verificacion por IP (no por SSID);
`netwatch.sh` no relanza wpa_supplicant cuando el uplink es cable; el backend
acepta `end0` y hay tests nuevos (`go test ./...` OK). Respaldos en la placa:
`conectar-wifi.sh.bak-20261123-183446`, `netwatch.sh.bak-20261123-183446` y
`backup-deploy-20261123-183511`.

**Uso:** forzar con `uplink_if=end0` en `modo.conf` (atencion: un guardado desde
la web reescribe modo.conf y lo borra, ver docs/04), o dejar autodeteccion con
cable conectado. Ojo: cable con captive portal (hotel/cafe) no funciona sin
autenticar el MAC desde un navegador.

---

## 22. Latencia "fluvial" despues de dias arriba: es RF + ISP, no desgaste

**Sintoma (26-nov-2026):** el repetidor llevaba ~9 dias conectado y la latencia
subia y bajaba.

**Evidencia antes del reset (solo lectura):** uptime 8d23h, load 0.00, temp
42-43 C, cake activo, 0% de perdida. El numero del panel es `ping -c3 -i0.2
8.8.8.8` lanzado desde la placa (`service.go:510`), muestra corta y ruidosa.
Placa→gateway: 2-5 ms con rafagas de 45-104 ms (contencion del aire 2.4 GHz;
ARRIS en ch1 con Megacable en ch1 y Familia Pastor en ch4). Placa→8.8.8.8:
179 ms avg / 81 ms mdev / 292 ms max, sin perdida: el salto grande estaba
**despues del gateway** (bufferbloat en el modem/ISP). La laptop estaba en 2.4
GHz directo a -66 dBm / MCS0, no en el AP 5 GHz.

**Intervencion del usuario:** reset de fabrica del TG862A con clip (26-nov).

**Resultado post-reset:** el router paso de ch1 a **ch6**, donde INFINITUM0BB1
aparece con signal 79 (vecino fuerte): placa→gateway 41 ms avg / 131 ms mdev /
533 ms max (RF peor). Pero placa→8.8.8.8 bajo a **39 ms avg / 8 ms mdev / 67
ms max**: el reset si liquido el bufferbloat del ISP. Neto: latencia a internet
mucho mejor, jitter residual en el tramo WiFi.

**Acceso admin tras el reset:** NO se recupero. `login?arg=b64(admin:password)`
sigue dando 200 len=0; `/factory/*` y `tech_support_cgi` siguen 404;
`checkPassword` da false para password/admin/arris/technician; POTD de hoy
(XCA2Y1R7NJ, seed default) rechazado en la CLI SSH. La izzi reprovisiona el
movedor y el firmware 2019 no trae esos endpoints. Canal ch6 queda sin poder
cambiar por software; un cable al router no llega (descartado).

**Backup:** `/opt/orangepi-repeter/backup-manual-20261126-195952/` (configs,
scripts y binario repeter). Pendiente de decision: medicion estable del panel,
tope de ancho de banda en cake (probablemente inutil: los picos son de RF/ISP,
no de colas) y consola UART del modem (unica via fiable para fijar ch11).

## 23. En el celular no se podia salir de "Estado"

**Sintoma (26-nov-2026):** en el telefono, al tocar cualquier otro apartado del
menu seguia en Estado; no cambiaba ni el resaltado. En la compu si funcionaba.

**Causa:** en `@media(max-width:900px)` el menu `nav` era una fila con
`overflow-x:auto` (`styles.css:414`) y ademas conservaba el `overflow-y:auto`
del escritorio (`styles.css:72`): contenedor deslizable en dos ejes. Los enlaces
`<a data-v=...>` no tenian `href` (`index.html`), asi que el navegador movil no
los trataba como elementos tappables: el toque se consumia como gesto de scroll
y nunca disparaba el `onclick` de `app.js:33`. El panel SI funcionaba sin
internet; el problema era exclusivamente de navegacion tactil.

**Fix desplegado 26-nov-2026:**
- `index.html`: los 7 enlaces del menu llevan `href="#v-<vista>"`; agregado un
  atajo "Redes" que abre Sistema y enfoca `#rSsid` (el formulario de SSID/clave
  del router nuevo estaba escondido dentro de Sistema).
- `app.js`: el handler hace `e.preventDefault()` (el hash no recarga nada) y
  respeta `data-focus` con `scrollIntoView` + `focus`.
- `app.js`: si "Escanear redes" no ve redes o devuelve 503, enfoca el SSID y
  dice explicitamente que se escriba SSID y contraseña del modem nuevo y se
  pulse Agregar (sin uplink no se puede escanear: `redes.go:224-226`).
- `styles.css`: en movil `flex-wrap:wrap` en vez de scroll horizontal, sin
  `overflow-x/y`, pestañas de `min-height:44px` y `touch-action:manipulation`.

**Backups:** placa `/opt/orangepi-repeter/backup-nav-movil-20261126-205717/`
(mas `backup-deploy-20261126-205927` del propio despliegue) y
`backups/nav-movil-20261126-205717/` en el repo.

**Verificacion:** sintaxis JS OK (`node --check`), despliegue OK, servicio
activo, archivos servidos confirmados por HTTP, y los 7 enlaces del HTML
servido apuntan a vistas existentes con foco valido. Falta la prueba final en
el celular del usuario (un toque por pestaña y agregar una red sin uplink).

---

## 24. WPS descartado definitivamente + mapa de canales junto al router

**Escenario (26-nov-2026):** usuario junto al TG862A con la RT3070 en la laptop.
`wash` ve el BSS `38:4C:90:D3:72:F0` en ch6 a **-23 dBm**, WPS 2.0, `Lck=No`.
La RT3070 en monitor no soporta `iw scan` (-95), asi que el barrido se hizo con
la tarjeta de la laptop (modo managed).

**Mapa medido a un metro del router:** 2.4 GHz: ARRIS ch6 -25 dBm, Familia
Pastor ch3 -75, Mega_2.4G-E4B1_EXT ch11 -78, Charly ch6 -83, Megacable ch1
-83. INFINITUM0BB1 (el que en casa molesta a -50) **no aparece aqui**. 5 GHz:
Mega_2.4G-E4B1_5GEXT ch36 -82 dBm. Conclusion: ch1 y ch11 estan casi libres
desde el router; mover el ARRIS a cualquiera de los dos seria la solucion, pero
el admin sigue cerrado (ver hallazgo 22).

**Intento WPS final:** PixieDust ya habia fallado (firmware Ralink 2019 no
vulnerable). Esta vez se corrio reaver 1.6.6 en modo normal 5 minutos sin `-K`
ni `--dh-small`, con senal -23 dBm: **16 PIN intentados, 0 transacciones
completadas** (18 M1, 9 M2, ningun M3-M8), 15 `WPS transaction failed` y 28
timeouts. Sin lockout detectado. Even con senal optima el registrar del modem
no completa el intercambio: **WPS queda descartado como via**. El unico canal
de escape para fijar ch1/ch11 es la consola UART del modem (o cable ethernet).

**Evidencia:** `backups/wps-test-20261126/wps-test.txt` y `scan5-router.txt`.
RT3070 devuelta a modo managed al terminar.

**Complemento (27-nov-2026, PIN de la etiqueta 22045102):** con el PIN real se
hizo un enrolado WPS correcto con `wpa_supplicant 2.12` (`wps_pin <bssid>
22045102`) sobre `wlan1` en modo managed: tras ~95 s quedo en `SCANNING`, sin
SSID ni PSK (`get_network 0 psk` = FAIL). El registrar del TG862A no completa
ni con el PIN valido. Ademas se probaron como clave web admin, tras el reset,
la PSK de la etiqueta (`10D5FCD2BA68D178`) y el propio PIN: ambas dieron 200
len=0 (el PIN dio un 500 transitorio que al repetir volvio 200). Se agotaron
los 5 intentos/10 min: no se hacen mas logins por ahora.

---

## 25. Ataque web al SPA del TG862A: bypass del 403, sin credenciales

**Objetivo (27-nov-2026):** obtener el admin por la interfaz web del router,
sin tocar la consola UART ni a terceros.

**Superficie enumerada (`base_95x.js`):** `login`, `logout`, `checkAccount`,
`checkPassword`, `setPassword`, `checkMSOTakeCtrl`, `/factory/*`. El `encrypt()`
del JS cae a texto plano (b64 sin cifrar) cuando nohay session key, y
`/factory/getPublicKey` da 404 en todas las variantes de ruta — es decir, el
login manda `b64(usuario:clave)` tal como se probe: el rechazo es de clave, no
de cifrado. `setPassword` responde 401 sin sesion.

**Bypass encontrado:** en `192.168.100.1`, lighttpd bloquea `POST
/cgi-bin/adv_pwd_cgi` con 403, pero las formas no normalizadas
`POST /cgi-bin//adv_pwd_cgi`, `POST /cgi-bin/adv_pwd_cgi/` y
`POST /cgi-bin/%61dv_pwd_cgi` devuelven **200** y llegan a la CGI (cuerpo:
formulario con `INVALID PASSWORD`). Es un oraculo del POTD "avanzado".

**Probado sin exito:** POTD seed default de hoy y dias -2..+2; 63 seeds
candidatas generadas con pypotd (izzi, cablevision, ARRIS, TG862A, SN, MAC,
PSK, PIN, anios); 89+1000 candidatos de clave contra `checkPassword` (todos
false); enumeracion de usuarios con `checkAccount` (todos vacio);
`tech_support_cgi` con 5 variantes de ruta (404 real, no hay CGI). Sin
credenciales y sin lockout de login (no se gastaron intentos de login).

**Consecuencia:** el bypass es util como hallazgo, pero no abre la sesion; el
POTD de TS 9.1 usa seed DES del archivo de configuracion de izzi, que no se
filtra en status_cgi/vers_cgi/cm_state_cgi/event_cgi. La unica via fiable para
fijar ch1/ch11 sigue siendo la UART del modem propio.

---

## 26. Internet lento se curaba reiniciando: watchdog de salud del uplink

**Sintoma (29-nov-2026):** el usuario tenia que pulsar "Reiniciar" en la web
cada vez que el internet se ponia lento; al volver, funcionaba bien.

**Diagnostico (solo lectura):** no era RAM (498/3919 MB), temp (42 C),
conntrack (176/65536), cake (activo) ni DHCP (renovaciones normales). El
reinicio por web hace `systemctl restart orangepi-repeter` (`service.go:59`),
que baja/sube el dongle y reasocia: el log del watchdog nuevo capturo `mcs=1`
antes de una reparacion y `MCS2/5` despues, con ping al gateway de 2.7 ms.
O sea, **la tasa RX del dongle queda degradada (MCS1) y solo se recupera con una
reasociacion**; el reinicio tambien rehace DHCP/DNS/NAT. En nov 1 y nov 17
ademas hubo tormentas de `netwatch` relanzando todo cada 2 min.

**Fix desplegado 29-nov-2026:**
- `conectar-wifi.sh` genera `ctrl_interface=DIR=/var/run/wpa_supplicant`;
  `wpa_cli` ya estaba en `/usr/sbin` (no hizo falta instalar nada).
- Nuevo `scripts/salud-uplink.sh` + `salud-uplink.service/.timer` (chequeo
  cada 1 min): 3 lecturas malas seguidas (perdida>=20%, RTT>=150 ms, MCS<=1 o
  tasa legacy<10 Mbps, DNS/ruta ausente); escalada dns -> `reassociate` ->
  bajar/subir uplink (cooldown 20 min) -> reinicio del servicio (cooldown
  30 min, max 1/hora, respeta reinicios manuales). `flock`, state en
  `/opt/orangepi-repeter/estado/` y log estructurado en `/var/log/repetidor.log`.
- `netwatch.sh`: 2 fallos consecutivos + cooldown de 10 min por proceso; no
  compite con `conectar-wifi.sh`.

**Backups:** `/opt/orangepi-repeter/backups/20261129-215332/` (27 MB, con
MANIFEST.sha256) y `backups/autonomia-20261129-215355/` en el repo.

**Verificacion:** sintaxis OK, socket y `wpa_cli status=COMPLETED`, timers
activos, prueba inducida (uplink abajo) recuperada por el watchdog con el AP
arriba, state reiniciado a `malos=0/paso=0`. Pendiente: observacion 48-72 h.

---

## 27. MB que entrega el repetidor: watchdog muerto, tasa inestable y panel engañoso

**Sintoma (2-dic-2026):** la velocidad cambiaba "de repente" (no necesariamente
de la noche a la mañana); reiniciando mejoraba unos minutos.

**Causas encontradas:**
1. El watchdog del hallazgo 26 llevaba muerto desde el 29-nov: `exec 9>lock` y
   el `dhclient` que lanza heredaba el fd 9 al daemonizar, asi que `flock -n 9`
   fallaba y salia en silencio. Ademas habia 3 `dhclient` en la misma interfaz.
   Sin vigilancia, la tasa RX del dongle derivaba a 1-13 Mbit/s sin reparacion.
2. El dongle AIC8800 negocia RX entre 1.0 Mbit/s legacy y MCS0-2, mientras el AP
   5 GHz da 351/433 Mbit/s al cliente. Upstream real medido: 0.01-0.22 Mbit/s
   (5-100 MB/h). Cake tenia 0 drops/overlimits; descartado bufferbloat.
3. El panel mostraba como "bajada" la **tasa negociada** (`BitrateMbps` lee el
   primer numero del `rx bitrate`), no el ancho de banda real; `mb_h` era null.

**Cambios desplegados:**
- Paso 0: `9>&-` en todos los hijos de ambos scripts, `flock` fallido se
  loguea, y `conectar-wifi.sh` mata el `dhclient` previo antes de uno nuevo.
  Lock recuperado y watchdog escribiendo otra vez.
- Paso 1: `MedicionRendimiento()` con delta de `/proc/net/dev` (ventana 30 s,
  cacheada); `real_bajada`, `real_subida` y `mb_por_hora` en `/api/status`, con
  null si no medible; pruebas nuevas en `service_test.go`; filas "Bajada real",
  "Subida real" y "MB/hora" en el panel.
- Paso 3: watchdog toma 3 muestras del RX con 2 s entre ellas y usa la peor;
  corregido el parsing (`MCS 1 40MHz` daba "MCS140").
- Paso 2 **descartado**: el driver AIC8800 rechaza `iw set bitrates` tanto HT
  (`ht-mcs-2.4 4`) como legacy (`legacy-2.4 11`) con `-95`; no se puede fijar
  tasa. Queda la reparacion por `reassociate`/baje-sube del uplink.

**Backups:** `/opt/orangepi-repeter/backups/20261202-181642/` (manifest),
`backups/rendimiento-20261202-181642/` y `backups/rendimiento-final-20261202/`
en el repo, mas los `backup-deploy-*` del despliegue.

**Verificacion:** `go test ./...` y `go vet` OK, `bash -n` OK, checksums
repo=placa en 5 archivos, locks libres, watchdog logs activos con
`accion=reassociate`, API devolviendo valores reales. Pendiente: observacion
larga para confirmar que el panel ya no necesita reinicio manual.

---

## 28. Corte subito sin internet: watchdog atrapado en cooldown

**Sintoma (2-dic-2026, 20:20):** sin internet de repente. Por consola serie
(`sudo screen /dev/ttyUSB0 115200`, login jose) se vio:
`wlxc83a35ae2b24 DOWN`, ruta por defecto `linkdown`, ping 100% perdida, y
`pgrep` solo con hostapd/dnsmasq (sin wpa_supplicant de subida).

**Causa:** el watchdog llevaba `paso=3` y sus cooldowns eran 20 min para
reparar el uplink y 30 min para reiniciar el servicio. El log mostraba
`accion=esperar` cada minuto desde las 20:17 aunque la red estuviera caida:
el ultimo uplink era de las 20:11 y el ultimo reinicio de las 19:59. Con una
familia usando la conexion, esperar 20-30 min es inaceptable.

**Reparacion inmediata:** por serie, `/opt/orangepi-repeter/scripts/conectar-wifi.sh`
-> `OK: 192.168.0.4 ... asociado a 'ARRIS-72F2'`, ping a 8.8.8.8 0% perdida.

**Fix desplegado:** `COOL_UPLINK` 1200->300 s (5 min) y `COOL_FULL` 1800->600 s
(10 min); se reinicio el state del watchdog (`malos=0, paso=0`). Verificado:
el watchdog volvio a contar `1/3`, `2/3` en vez de `esperar`, enlace MCS4 y
ping 41 ms. Se mantienen 3 lecturas malas y tope de 1 reinicio completo/hora.

**Backups:** `/opt/orangepi-repeter/backups/20261202-202426/` y
`backups/cooldown-20261202-202426/` en el repo.

---

## 29. Cortes en cascada: dos supervisores peleando el mismo wpa_supplicant

**Método:** observación → hipótesis → contraste → conclusión con vigencia (ver
`07-protocolo-serial-y-evidencias.md`).

**Observación (antes):** entre 17:24 y 17:45 del 2026-12-03, `salud-uplink`
y `netwatch` relanzaban `conectar-wifi.sh` a la vez (`accion=uplink-inmediato`
y `netwatch: wpa ausente; relanzando`). Cada script hacia `pkill` del
`wpa_supplicant` del otro: 120 pings → **0 recibidos, 100% pérdida**.

**Hipótesis:** H5 "la competencia de supervisores causa los cortes".
**Contraste:** se quitó la rama wpa de `netwatch.sh` (solo vigila hostapd/dnsmasq)
y se mantuvo la ruta crítica del watchdog. Después: **300 pings transmitidos,
300 recibidos, 0% pérdida** en 299 s, con log `enlace OK tras reparacion` a las
18:03:09 y uplink UP. `dmesg` mostró `p2p dev addr` solo al recrear la interfaz
(efecto del reinicio, no causa); WMM y cambio de MAC no mejoraron.

**Conclusión (vigente mientras no cambie el diseño de supervisión):** un solo
dueño del uplink (salud-uplink); `netwatch` no toca wpa. Backups en
`backups/fix-critical-20261203-173225/` y `backups/solucion-*`.

---

## 30. "Se desconecta del router": la placa se conectaba a su propio AP

**Método:** observación → hipótesis → contraste → conclusión con vigencia (docs/07).

**Observación (antes):** por serie, `iw dev wlxc83a35ae2b24 link` mostraba
`Connected to 94:23:72:0f:22:62` (BSSID del AP de la propia Orange Pi, SSID
`ARRIS-72F2_2`, a -19 dBm, canal 36), mientras `redes.conf` contenía una cuarta
entrada `ARRIS-72F2_2` **sin BSSID**. El router real (`ARRIS-72F2`,
BSSID `38:4C:90:D3:72:F0`) sí estaba anclado. Al asociarse a su propio AP la
placa recibía IP `10.42.0.30` y no tenía salida: la web informaba
"sin conexión al router". El `dmesg` además mostraba recreaciones P2P del
driver (`p2p dev addr`, contador 28).

**Hipótesis:** H6 "el dongle elige el AP local por ser mucho más fuerte y no
tener BSSID que lo ancle; el keepalive P2P agrava la inestabilidad".
**Contraste:** se eliminó la línea `ARRIS-72F2_2` de `redes.conf` (backup en
`/opt/orangepi-repeter/backups/20261203-203646/redes.conf`) y se añadió
`p2p_disabled=1` al config generado por `conectar-wifi.sh`. Tras reasociar:
BSSID `38:4C:90:D3:72:F0`, IP `192.168.0.4`, y **300 pings → 300 recibidos,
0% pérdida** en 299 s con contador P2P inmovil en 28.

**Conclusión (vigente mientras no se reagregue el SSID local):** el SSID del
propio AP nunca debe figurar como red de subida; anclar siempre el BSSID del
router. Ver hallazgo 29 para el tema de los supervisores.

---

## 31. Reversión 60/30 y A/B de RF: mover la placa no mejoró

**Método:** observación → hipótesis → contraste → conclusión con vigencia (docs/07). Solicitud del usuario: volver a 120/60 y probar un cambio físico de RF.

**Acción:** se revirtieron `COOL_CRITICO` 60→120 s y `OnUnitActiveSec` 30→60 s por serie (checksums repo=placa: `7a53c…`, `2be38…`). Backup en `backups/revert-20261204-150835/` y `/opt/orangepi-repeter/backups/20261204-150835/`.

**Hipótesis H7:** "acercar la placa/dongle al router mejora la SNR y detiene las desasociaciones". **Predicción:** menos pérdida en 300 pings y mayor señal que la línea base.

**Contraste A/B (evidencia en `backups/ab-rf-20261204/`):**
- ANTES (15:29-15:35): señal -64 dBm, 300 pings → **0 recibidos, 100% pérdida**, crítico cada ~130 s.
- DESPUÉS (15:45-15:51, tras mover y reboot): señal **-71 dBm** (peor), 300 pings → **0 recibidos, 100% pérdida**, `Not connected.`, críticos a las 15:46/15:48/15:51. dmesg P2P = 0 en ambos.

**Conclusión (vigente hasta nuevo A/B):** H7 **rechazada**. El cambio físico no mejoró el enlace; el AIC8800 sigue perdiendo asociación ~50 s después de reparar. Quedan pendientes: probar otro dongle (RT3070/TP-Link) como uplink o cable ethernet. El usuario conserva los valores 120/60 que quería.

---

## 32. Restauración del backup elegido: era el estado actual

**Método:** observación → hipótesis → contraste → conclusión con vigencia (docs/07).

**Observación:** el usuario pidió volver al backup `20261204-063552`. Por serie se
compararon checksums: `salud-uplink.sh` = `7a53c233…` y `salud-uplink.timer` =
`2be386fd…` **tanto en los archivos activos como en el backup**, es decir, ya
estábamos en ese estado (la reversión anterior había dejado 120/60).

**Contraste:** se hizo el restore explícito desde el backup (`install` + `daemon-reload`
+ `restart`), con backup previo en `backups/prerestore-20261204-160923/` y
`/opt/orangepi-repeter/backups/20261204-160923/`. Después: checksums idénticos,
`COOL_CRITICO=120`, `OnUnitActiveSec=60`, timer activo. Pero `iw link` sigue sin
enlace, 10 pings → **0 recibidos, 100% pérdida** y `CRITICO … uplink-inmediato`
a las 16:01, 16:03, 16:06, 16:08 y 16:10.

**Hipótesis H8:** "restaurar el backup recupera el internet" → **rechazada**: el
backup no cambió ningún archivo y el fallo de RF/enlace persiste. Si se quiere
probar un estado realmente anterior, el candidato es el backup full
`20261202-181642`, que reintroduce el bug de los dos supervisores (hallazgo 29).

**Conclusión (vigente):** la configuración ya es la deseada (120/60, P2P desactivado,
sin AP propio en `redes.conf`); el problema no está en esos archivos sino en la
calidad del enlace 2.4 GHz del AIC8800 (hallazgos 30-31).

---

## 33. Rollback total al estado pre-watchdog: sí funcionó

**Método:** observación → hipótesis → contraste → conclusión con vigencia.

**Hipótesis H9:** "el watchdog y los cambios posteriores degradan el enlace; el
estado anterior al watchdog funciona". **Predicción:** 300 pings sin pérdida.

**Acción:** rollback full desde `/opt/orangepi-repeter/backups/20261129-215332/`
(con backup previo en `/opt/orangepi-repeter/backups/20261204-162219-pre-rollback/`).
Se desactivaron/borraron `salud-uplink.service/.timer`, se restauraron scripts,
configs, webui y unidades con `rsync -a --delete`, y se reiniciaron los servicios.

**Contraste:** checksums activos = backup (`a9192b58…` conectar-wifi, `4325871e…`
netwatch, `a43a2c07…` backend). Sin `salud-uplink.*`. `redes.conf` sin el AP propio.
**300 transmitidos, 300 recibidos, 0% pérdida en 299407 ms**, RTT avg 47 ms.
Evidencia cruda en `backups/rollback-prewatchdog-20261204/evidencia.md`.

**Conclusión (vigente mientras no se reintroduzca el watchdog o se mida lo contrario):**
H9 **aceptada en esta medición**. Ojo: el rollback también revirtió `p2p_disabled`,
la medición de MB reales y las mejoras del panel posteriores al 29-nov; los docs
actuales describen un estado más nuevo que el desplegado.

---

## 34. Deterioro continuo y mudanza a otra subred: causas en el código activo

**Método:** observación → hipótesis → contraste → conclusión con vigencia (docs/07).
Evidencia: archivos activos copiados en `backups/activos-postrollback-20261204-191206/`
(checksums idénticos a la placa) y `dmesg` del mismo momento.

**Observaciones:** el `dmesg` muestra `AICWFDBG(LOGERROR) p2p dev addr=…` en
tiempos ~2954 s, 3012 s y 10108 s: el driver AIC8800 crea/remueve su interfaz
P2P periódicamente y, con ella, se derriba la STA (`mcs=0`, desasociación). El
`netwatch.sh` activo además relanzaba `conectar-wifi.sh` cuando no veía wpa,
compitiendo con cualquier reparación. En `redes.conf` seguía `ARRIS-72F2_2` (el
AP de la propia placa, sin BSSID), que ya causó el hallazgo 30. En
`/etc/systemd/network/30-ap-wlan0.network` había `Address=10.42.0.1/24` fija y
en `20-wired.network` `Address=192.168.1.50/24`, que chocarían con otra subred.

**Contraste:** tras quitar `ARRIS-72F2_2` de `redes.conf`, añadir
`p2p_disabled=1` al config generado por `conectar-wifi.sh`, quitar la rama wpa
de `netwatch.sh` y borrar las Address fijas de los units de networkd: la placa
reasoció al BSSID anclado `38:4C:90:D3:72:F0` en ch11 (decisión del usuario),
`p2p_disabled=1` presente, `netwatch` sin rama wpa, y 20 pings → 20 recibidos,
0% pérdida (RTT avg 85 ms).

**Conclusión (vigente hasta nueva medición):** el deterioro venía del keepalive
P2P del AIC8800 más la supervisión duplicada; la mudanza a otra subred quedó
preparada al eliminar IPs fijas, pero **no se probó en otra red** (no hay segunda
red disponible). Backup en `backups/deterioro-20261204-201118/` y
`backups/deterioro-docs-20261204/`.

---

## 35. IP del AP gobernada por networkd desde modo.conf (en /run)

**Método:** observación → hipótesis → contraste → conclusión con vigencia (docs/07).

**Observación:** con `Address=` ausente en `/etc/systemd/network/30-ap-wlan0.network`,
la IP `10.42.0.1` la ponía `iniciar-hotspot.sh` con `ip addr add`. El journal mostró
`wlan0: Lost carrier / Gained carrier` a las 20:03 y 20:08: un flap del driver o un
reinicio de hostapd podía dejar la interfaz sin dirección hasta el siguiente nivel 3.

**Hipótesis:** H11 "si networkd es dueño de la IP y la dirección se genera desde
`modo.conf`, la IP sobrevive al flap y se puede mudar de subred sin editar /etc".

**Contraste:** se añadió a `iniciar-hotspot.sh` la generación atómica de
`/run/systemd/network/30-ap-wlan0.network` (RAM, mayor prioridad que `/etc`, con
`cmp -s` para no reescribir igual), seguida de `networkctl reload` +
`networkctl reconfigure wlan0`. Tras ejecutar: `State: routable (configured)`,
`Address: 10.42.0.1`, `NTPSynchronized=yes`, 10/10 pings. Luego se cambió
`modo.conf` a `ap_subnet=10.43.0`, `ap_ip=10.43.0.1`: el archivo `/run` pasó a
`Address=10.43.0.1/24`, networkd quedó `routable (configured)` con esa IP y
dnsmasq anunció `dhcp-range=10.43.0.10,10.43.0.254`. Se restauró `modo.conf`
desde el backup y se reaplicó: vuelta a `10.42.0.1/24`, `routable (configured)`.

**Conclusión (vigente hasta nuevo cambio):** H11 aceptada. `/etc` se deja sin
`Address` como respaldo; `/run` gobierna y se regenera desde `modo.conf`. Backup en
`backups/networkd-20261204-204119/`.

---

## 36. Panel: capacidad en 0 y Mbit/s mal interpretados

**Método:** observación → hipótesis → contraste → conclusión con vigencia (docs/07).

**Observación:** `/api/status` devolvía `clientes: []` y `capacidad.clientes: 0` con equipos conectados. `iw dev wlan0 station dump` estaba vacío (driver Unisoc), pero `hostapd_cli -i wlan0 all_sta` mostraba `aa:ef:3f:58:ce:c6` y dnsmasq tenía 2 leases. El código `Estaciones()` usaba solo `iw` (`service.go:235`) y `APCalidad()` fijaba `"clientes": 0` (`:831`). La cifra grande de "Velocidad" venía de `rx_bitrate` del uplink (tasa negociada del enlace WiFi al router: 13/20/26/39/58.5 Mbit/s), no del internet real.

**Contraste:** se añadió `ParseHostapdSta()` con regex de línea completa (evita contar las líneas `dot11RSNAStatsSTAAddress=...`), `Estaciones()` usa hostapd_cli con `iw` de respaldo, `capacidad.clientes = conec` conservando la guarda `conec > 0` (0 clientes → `por_usuario_mbps: null`, nunca +Inf/NaN), ticker de 30 s para `IniciarMedicionRendimiento()` en `main.go`, y el frontend rotula "Tasa negociada" y "Bajada real (medida)", con lista de equipos en Capacidad. Evidencia tras desplegar: `clientes: 2` (MACs `c8:94:02:32:5f:a7` laptop y `aa:ef:3f:58:ce:c6`), `capacidad.clientes: 2`, `por_usuario_mbps: 9.75`, `real_bajada: 0.0082 Mbit/s` sin abrir el panel. Tests nuevos y `go test ./...` OK. Backup en `backups/panel-clientes-20261205-125417/`.

**Conclusión (vigente):** la tasa negociada no es el internet entregado; el panel ahora distingue negociada vs medida y cuenta clientes por hostapd_cli. `hostapd_cli` funciona porque `orangepi-webui.service` corre como root y el socket `/var/run/hostapd/wlan0` es `root:root 770`.

---

## 37. Servicio caído tras actualizar desde GitHub: scripts sin permiso de ejecución

**Método:** observación → causa → corrección → verificación con vigencia.

**Observación (2026-12-05 19:40 CST):** `orangepi-repeter.service` en `failed`;
journal: `Failed to locate executable /opt/orangepi-repeter/scripts/conectar-wifi.sh:
Permission denied` y `status=203/EXEC`. El updater GitHub había hecho
`rsync -a` desde el clon, y en el repo los scripts estaban en modo `644`
(`-rw-r--r--`) porque se editaron con herramientas que no conservan el bit `+x`.

**Causa:** systemd no puede ejecutar un script sin `x`; no era red ni configuración.

**Corrección:** `chmod +x scripts/*.sh` en el repo (el modo viaja por Git),
el updater ahora ejecuta `chmod 0755` tras sincronizar y hace `reset-failed`
antes de reiniciar. También se separó en modos explícitos `check` y `apply`.

**Verificación:** tras `chmod` + `reset-failed` + `restart` en la placa:
`orangepi-repeter` y `orangepi-webui` `active`, enlace a `ARRIS-72F2` ch11
(-65 dBm, RX 1.0 Mbit/s, TX MCS7). Commit y push en el mismo flujo. A las 20:52, `apply` desde GitHub desplegó `c9c3bb9` (backup `actualiza-20261205-205157`): servicios `active`, scripts `755`, 10/10 pings, 0% pérdida.

## 38. Uplink seleccionable (USB/Ethernet) y rol del puerto Ethernet

**Método:** observación → causa → corrección → verificación con vigencia.

**Observación (2026-12-10).** El uplink por cable existía a medias: `conectar-wifi.sh` y `salud-uplink.sh` ya conocían `end0`, pero `config.IfSubida()` no lo autodetectaba, `salud.uplink` se decidía con `ssid != ""` (siempre falso por cable), `iniciar-hotspot.sh` rechazaba `end0` como subida, `netwatch` relanzaba `hostapd` aunque el modo lo apagara, y el watchdog medía MCS con `iw` en una interfaz cableada (siempre 0 → reparaciones falsas).

**Causa.** El modelo asumía que la subida era siempre Wi-Fi. La única interfaz cableada de la placa es `end0` (`ip -br link`), `systemd-networkd` tiene `DHCP=no` para ella (`20-wired.network`) y el cliente DHCP lo lanza `conectar-wifi.sh` con `dhclient`.

**Corrección.** Claves `uplink_tipo`, `uplink_usb_if` y `salida_ap` en `modo.conf`, incluidas en `OrdenModo` para que el guardado web no las borre. `IfSubida()` respeta `uplink_tipo`; `salud.uplink` se evalúa por medio (`UplinkOK`) y el AP por salida (`APActivo`). `iniciar-hotspot.sh` arma `wifi`, `wifi_eth` (10.42.0.1 + 10.42.1.1) o `eth` (sin `hostapd`), con `dnsmasq` por interfaz y NAT hacia la subida real. `netwatch` no vigila `hostapd` en `eth`. `salud-uplink.sh` omite MCS en `end0` y mira carrier/IP. Sin cable, `conectar-wifi.sh` ya no espera 60 s de DHCP y limpia la IP de AP residual.

**Verificación (placa en vivo, por serie/SSH).**
- `wifi_eth`: `end0 10.42.1.1/24`, `wlan0 10.42.0.1/24`, `dnsmasq.conf` con `interface=wlan0` y `interface=end0`, NAT por el dongle, sin `dhclient` en `end0`.
- `eth`: `hostapd` ausente, `dnsmasq` solo `interface=end0`, `end0 10.42.1.1/24`; dos pasadas manuales de `netwatch` **no** relanzaron `hostapd`.
- `ethernet`: `POST /api/modo` con `salida_ap=wifi_eth` devolvió **HTTP 400**; con `salida_ap=wifi` quedó `uplink.medio=ethernet` sobre `end0`.
- Final restaurado `usb + wifi`: `wlan0 10.42.0.1/24`, `hostapd` y `dnsmasq` arriba, NAT 1 por `wlxc83a35ae2b24`, `end0` sin IP.
- `go vet ./...`, `go test ./...`, `bash -n scripts/*.sh` y `node taller-web/verificar.mjs` (99 comprobaciones) OK.

**Vigencia (con cable conectado).** Con el cable puesto (`carrier=1`) la placa quedó en `uplink_tipo=ethernet` con `end0 192.168.0.14/24`, ruta por `end0`, `dhclient -v end0` y sin `wpa_supplicant` en el dongle; NAT con contadores sobre `end0`; ping a 8.8.8.8 0% pérdida (36 ms avg); `/api/status` con `uplink.medio=ethernet`, `salud.uplink/internet/ap=true` y `diagnostico=ok`. La traza de `salud-uplink.sh` con `bash -x` mostró **0 llamadas a `iw dev`** y dejó `malos=0`, `paso=0`. Queda solo observación prolongada del watchdog con cable.

---

## 39. Kernel 6.18.44 → 6.18.67: el DKMS del AIC8800 no se reconstruyó

**Método:** observación → causa → corrección → verificación con vigencia.

**Observación (2026-12-13).** El uplink Wi-Fi dejó de existir: `lsusb` mostraba el dongle en modo intermedio `a69c:8d80 AIC Wlan`, no aparecía `wlxc83a35ae2b24` y `lsmod` no tenía `aic8800_fdrv`. `uname -r` era `6.18.67-current-sunxi64` (antes 6.18.44) y `dkms status` salía vacío.

**Causa.** Una actualización de kernel cambió el ABI y el módulo DKMS del AIC8800 no se compiló para el kernel nuevo. Sin driver, el dongle no completa su cambio de modo al ID final `368b:8d8e`. Los parches del hallazgo 18 seguían en `/usr/src` (`fno-partial-inlining` en los dos Makefiles y `USB_PRODUCT_ID_AIC8800D8E`), así que no hubo que reaplicarlos.

**Corrección.** `sudo dkms install aic8800-fdrv-dkms/6.4.3.0` (compiló `aic_load_fw.ko` y `aic8800_fdrv.ko` contra 6.18.67), `sudo modprobe aic8800_fdrv` y `sudo systemctl restart orangepi-repeter`.

**Verificación.** `lsusb` → `368b:8d8e AIC 8800D80`; `wlxc83a35ae2b24 UP 192.168.0.5/24` asociado a ARRIS-72F2; ping a 8.8.8.8 0% pérdida / 34 ms; AP, dnsmasq y NAT arriba; servicios `active`.

**Prevención.** Tras cada upgrade de kernel: headers del kernel instalados, comprobar `dkms status` y correr `sudo dkms autoinstall` si falta el módulo. Vigente hasta el próximo upgrade.

---

## 40. Pocos Mbps al celular tras horas: colapso de tasa del uplink AIC y watchdog ausente por el rollback

**Método:** observación → hipótesis → contraste → conclusión con vigencia (ver `07-protocolo-serial-y-evidencias.md`).

**Observación (2026-12-13).** El celular recibe ~500 kbps tras un buen rato de operación. Medido en la placa: ping al router 1.7–84 ms (avg 18), ping a 8.8.8.8 257–500 ms (avg 315) 0% pérdida; bajada desde la placa con `curl` 791 KB/s (~6.3 Mbps); ping placa→celular 8/8 con avg 166 ms, máx 478, mdev 163; señal del uplink -55 a -59 dBm (buena).

**Contraste.** Muestreo del uplink cada 2 s durante 60 s: **11 de 30 muestras en legacy o MCS≤1** (rx entre 1.0 y 39 Mbit/s; tx estable en MCS6-7). No es distancia ni señal. `salud-uplink.timer` y `.service` **no existen** en la placa (`Unit could not be found`); las unidades están en el repo (`scripts/systemd/`) pero el rollback del 4-dic las borró. `netwatch.timer` solo vigila hostapd/dnsmasq, no el uplink.

**Causa.** El rate control del driver/firmware AIC8800 colapsa repetidamente la recepción; sin `salud-uplink` no hay reparación automática (reassociate / bajar-subir) y una tasa colapsada persiste hasta un reinicio manual, degradando a todos los clientes del AP. Agravantes medidos: subida en 2.4 GHz congestionada y bufferbloat del ISP (315 ms a Internet vs 18 ms al gateway). El rollback buscó estabilidad (la placa perdía al router) a costa de perder el watchdog y otras piezas.

**Límite.** El tramo AP 5 GHz→celular no se puede medir bien: el driver Unisoc devuelve `rx_rate_info=0`, `station dump` vacío y contadores inconsistentes en hostapd (`tx_bytes` de 33 GB). El 165 ms placa→celular mezcla enlace real y power save del teléfono.

**Opciones (para decidir, sin aplicar aún).** (a) Reinstalar `salud-uplink.service/.timer` del repo y observar; riesgo: revive el problema de "no encuentra al router" que motivó el rollback. (b) Uplink Ethernet permanente si hay cable: eliminó el dongle inestable en la prueba del 10-dic. (c) Reparación manual al notar lentitud: `sudo wpa_cli -i wlxc83a35ae2b24 reassociate` o reiniciar el servicio.

**Vigencia.** Diagnóstico medido el 2026-12-13; pendiente decidir la opción y comprobar con observación larga.

---

## 41. A/B controlado AIC8800D80 vs RT3070 como uplink: gana el AIC

**Fecha:** 2026-12-13.

**Método:** misma placa, misma ubicación y mismo router 2.4 GHz. Mismo protocolo por dongle: 60 s de `iw link` cada 2 s con tráfico ligero, 30 pings a 8.8.8.8 y descarga sostenida de 30 MB con `curl` (tope 25 s). Los dongles se intercambian en el mismo puerto USB, así que las pasadas son secuenciales, no simultáneas.

| Métrica | AIC8800D80 | RT3070 |
| --- | --- | --- |
| Señal | -54 a -64 dBm | -59 a -67 dBm |
| Muestras legacy/MCS≤1 | 6/30 | 30/30 (MCS1 fijo) |
| Ping 30 a 8.8.8.8 | 0% pérdida, avg 33.6 ms, mdev 3.2 | 0% pérdida, avg 55.1 ms, mdev 24.4 |
| Descarga sostenida | **1.64 MB/s (~13.1 Mbps)** | 0.33 MB/s (~2.7 Mbps) |

**Conclusión (vigente hasta nuevo A/B).** El AIC8800D80 es ~5x más rápido, con mejor señal, menor latencia y mucho menos jitter. El RT3070 es más plano (siempre MCS1) pero lento. Queda el AIC como uplink y el RT3070 de reserva.

**Watchdog (instalado el 2026-12-13).** Se reinstalaron y habilitaron `salud-uplink.service/.timer` desde `scripts/systemd/` (el script desplegado tiene el mismo sha256 que el repo). En la primera pasada detectó `mcs=0` del AIC y dejó `malos=1`: es una lectura real de la inestabilidad medida, no un falso positivo de cable.

---

## 42. El watchdog reinstalado entra en bucle de desasociación

**Fecha:** 2026-12-13.

**Observación (por TTL).** Tras habilitar `salud-uplink.timer` (hallazgo 41), el panel mostró «No hay señal del router». En `repetidor.log`: `mcs=0` a las 08:42-08:44 → `accion=uplink` a las 08:45 → `CRITICO ... accion=uplink-inmediato` cada ~2 min (08:46, 08:48, 08:50, 08:52). En `conectar-wifi.log`, cada una de esas ejecuciones terminó bien (`OK ... asociado a 'ARRIS-72F2'`, `SQM cake activo`). Al medir después: `iw link` = `Not connected`, interfaz DOWN con IP vieja y sin `wpa_supplicant -B`.

**Contraste.** `dmesg -T | grep -iE "aic|usb|wlx|deauth|disassoc"` no tiene eventos del AIC posteriores a las 08:31 (solo la enumeración del dongle): no hay evidencia de caída del driver ni del bus USB. Con el timer detenido y una sola ejecución de `conectar-wifi.sh`, el enlace se mantuvo 3+ minutos: `-55 dBm`, ping 10/10, 34 ms. `redes.conf` no contiene el SSID del propio AP.

**Conclusión (vigente hasta ajustar el watchdog).** El criterio `mcs < 2` (`salud-uplink.sh:78`) dispara con muestras transitorias de MCS0 aunque el enlace pase tráfico; cada reparación baja la interfaz, y la siguiente lectura ve 100% pérdida, escalando otra vez: el bucle se realimenta. Se dejó `salud-uplink.timer` **detenido** hasta ajustar los umbrales.

**Ajuste aplicado (2026-12-13).**
1. `rtt` se mide contra la **puerta de enlace** (`salud-uplink.sh`: `default via` + `ping "$gw"`), no contra Internet: el umbral queda en `rtt >= 150 ms`. Los 315 ms de bufferbloat del ISP medidos hacia 8.8.8.8 no cuentan aquí.
2. Se quitó `mcs` del disparador: queda solo como dato informativo (`rx=` en el log).
3. `COOL_CRITICO` 120 → 600 s; `REINTENTOS=3` se mantiene.

**Verificación del ajuste.** Dos pasadas completas del timer con `malos=0`, `paso=0` y sin reparaciones nuevas en `repetidor.log` (mtime del estado 09:15:50 → 09:17:58).

---

## 43. Tras un reinicio el AP no levanta: el WiFi interno quedó como wlan1

**Fecha:** 2026-12-13.

**Síntoma.** El punto de acceso desapareció y `orangepi-repeter` quedó en `failed`. En `repetidor.log`: `Could not read interface wlan0 flags: No such device` y `nl80211 driver initialization failed`.

**Evidencia.** `ip link` mostró `wlan1` con la MAC del chip interno (`94:23:72:0f:22:62`) y no existía `wlan0`. `dmesg`: `usb 1-1 wlxc83a35ae2b24: renamed from wlan0` junto a `unisoc_wifi ... wlan1`. Es una carrera de enumeración: el dongle AIC se registra primero como `wlan0` y udev después lo renombra a `wlx...`; el chip interno, que llega después, se queda con `wlan1`. `hostapd` busca `wlan0` y falla.

**Corrección inmediata (por TTL).** `ip link set wlan1 down; ip link set wlan1 name wlan0; systemctl restart orangepi-repeter`: AP arriba en `10.42.0.1`, `hostapd` y `dnsmasq` activos.

**Segunda evidencia (2026-12-13, tras desconectar y reconectar la placa).** Volvió a pasar: `wlan1` y `orangepi-repeter` en `failed`. `dmesg` de ese arranque:

```
[   14.697676] unisoc_wifi unisoc_wifi wlan1: mixed HW and IP checksum settings.
[   14.905427] usb 1-1 wlxc83a35ae2b24: renamed from wlan0
```

El `.link` `10-wlan0.link` (`Name=wlan0` por MAC) **no lo evitó**: udev procesa el evento del Unisoc a los 14.697, cuando `wlan0` todavía lo ocupa el AIC; el rename falla y udev no lo reintenta cuando a los 14.905 el AIC pasa a `wlx...`. Es una carrera, no una regla que falte.

**Corrección persistente (2026-12-13).** Se eliminó `10-wlan0.link` del repo y de la placa. `scripts/iniciar-hotspot.sh` ahora, al arrancar y con `udevadm settle --timeout=5`, busca en `/sys/class/net/*` la MAC `94:23:72:0f:22:62` y la renombra a `wlan0` si hace falta (antes verifica que `wlan0` no esté ocupada por otra MAC). En ese punto udev ya terminó, así que no compite con el rename del AIC.

**Verificación.** Reinicio real con el AIC conectado: ese arranque salió con la carrera a favor (`unisoc ... wlan0` a los 13.466 y `wlx... renamed from wlan1` a los 13.816), servicios `active`, AP en `10.42.0.1` y ping 37 ms. Como la carrera es intermitente, se forzó el caso malo: con el servicio detenido se renombró `wlan0`→`wlan1` y se arrancó; el log registró `interfaz AP renombrada: wlan1 -> wlan0` (19:38:09), `wlan0 UP 10.42.0.1`, `hostapd` arriba y uplink AIC con 0% pérdida / 35 ms.

**Vigencia.** Vigente hasta que cambie el mecanismo de nombres o se agregue otro radio que pueda reclamar `wlan0`.

---

## 44. Shaping de bajada: IFB imposible en este kernel y CAKE en wlan0 a 8 Mbit contraproducente

**Fecha:** 2026-12-13.

**Motivo por el que se descarta IFB en ingreso.** En el kernel 6.18.67 de la placa `modprobe ifb` falla (`Module ifb not found`) y `/boot/config-$(uname -r)` dice `# CONFIG_IFB is not set`: el driver no está compilado, no es un módulo que falte. Además `cake` no puede colgarse del ingreso: `tc qdisc add dev wlxc... parent ffff: cake ...` responde `Cannot add children to ingress/clsact qdisc.` Sin IFB ni hijos en ingress, la receta IFB+CAKE no se puede ejecutar en este hardware.

**Alternativa probada: CAKE en el egress de wlan0** (post-DNAT, `dual-dsthost`, con rollback armado y cancelado). Mediciones:

| Configuración | Descarga LAN wlan0→laptop | Descarga desde Internet | Ping 8.8.8.8 bajo carga | Ping en reposo |
|---|---|---|---|---|
| cake unlimited (base) | 15.8 MB/s (126 Mbps) | ~8.4 Mbps | ~1000–1300 ms | ~34 ms |
| cake 8 Mbit | 0.15–0.42 MB/s | 17–24 KB/s | 118 ms (placa) / 182 ms (laptop) | 190 ms |
| cake 50 Mbit | 5.49 MB/s (44 Mbps, 88%) | no medido | no medido | no medido |

**Lectura crítica.** El mecanismo de backpressure sí funciona en parte: el ping a Internet bajo carga bajó de ~1.1 s a ~120–180 ms. Pero el plan no cumple sus criterios: no baja de 80 ms y, a 8 Mbit, CAKE entrega solo una fracción de su tope (42% en LAN y una descarga de Internet inutilizable), con 190 ms en reposo. A 50 Mbit rinde 88%, así que el problema no es el driver Unisoc (aceptó la qdisc sin errores; en `dmesg` solo hay avisos previos de `sprdwl_tcp_ack_handle`), sino el régimen de 8 Mbit combinado con la pérdida de agregación Wi-Fi y un enlace WAN que varía entre ~6 y ~13 Mbps: un tope fijo no puede seguir a un cuello variable.

**Decisión.** No se integra nada y `wlan0` queda en su estado original (`cake unlimited`). Si se reintenta, probar 12–15 Mbit y medir el intercambio latencia/velocidad; la opción más sólida sigue siendo uplink Ethernet.

**Vigencia.** Hasta repetir la prueba con otro tope o cambiar de mecanismo.

---

Resolvido en esta pasada: bug de DNS (`hallazgo 12`), notebook devuelta al
repetidor de 5 GHz (`hallazgo 13`), límite del roaming documentado (`14`),
Clientes con fuente real (`15`), el SSID con espacios que se perdía (`16`) y la
placa inalcanzable sin red raíz, resuelta con el arranque por niveles (`17`).
En una pasada posterior: los dos parches del driver DKMS del dongle Steren
(`18`). Hallazgo de la auditoría del 2026-10-22, resuelto y desplegado el
23-oct-2026: el backend y la web usaban la interfaz antigua del uplink (`19`).
Pasada del 1-nov-2026: internet lento = power save de firmware del dongle +
colas sin AQM, mas dos lineas de hostapd que rompian el AP (`20`).
Pasada del 23-nov-2026: uplink por cable `end0` habilitado en el script y el
backend (`21`).
Pasada del 26-nov-2026: latencia fluvial diagnosticada como RF + ISP, no
desgaste; reset del modem mejoro el tramo ISP (`22`).
Pasada del 26-nov-2026: navegacion del panel arreglada para celular y atajo
directo al formulario de redes (`23`).
Pasada del 26-nov-2026: WPS descartado con prueba final y mapa junto al
router; ch1/ch11 libres solo son alcanzables por UART (`24`).
Pasada del 27-nov-2026: ataque web: bypass del 403 en adv_pwd_cgi pero sin
credenciales; la UART del modem sigue siendo la unica via (`25`).
Pasada del 29-nov-2026: watchdog de salud del uplink y netwatch con
histeresis, para no depender del reinicio manual (`26`).
Pasada del 2-dic-2026: watchdog resucitado, medicion de MB reales y tasa
inestable del dongle documentada (`27`).
Pasada del 2-dic-2026: cooldowns del watchdog bajados a 5/10 min tras un
corte reparado por consola serie (`28`).
Pasada del 3-dic-2026: cortes en cascada resueltos al dar el uplink a un solo
supervisor; 300/300 pings sin pérdida (`29`).
Pasada del 3-dic-2026: "desconectado del router" resuelto al quitar el AP propio
de redes.conf y desactivar P2P; 300/300 pings y sin recreaciones P2P (`30`).
Pasada del 4-dic-2026: revertido 60/30 a 120/60; A/B de RF sin mejoría (100%
de pérdida antes y después) (`31`).
Pasada del 4-dic-2026: restore del backup elegido resultó no-op (ya era el estado
actual); persiste el fallo de enlace (`32`).
Pasada del 4-dic-2026: rollback full al estado pre-watchdog: 300/300 pings sin
pérdida (`33`).
Pasada del 4-dic-2026: P2P desactivado, netwatch sin wpa y sin IPs fijas de red;\nch11 elegido por el usuario (`34`).
Pasada del 4-dic-2026: IP del AP generada en /run desde modo.conf; A/B de subred\n10.42→10.43→10.42 con networkd routable (`35`).\nPasada del 5-dic-2026: clientes reales por hostapd_cli y velocidad negociada vs\nmedida diferenciada en el panel (`36`).

Pasada del 5-dic-2026: updater GitHub con modos check/apply y scripts ejecutables;
servicio recuperado (`37`).
