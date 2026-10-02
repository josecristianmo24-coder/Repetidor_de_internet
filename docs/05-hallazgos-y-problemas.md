# Hallazgos y problemas (registro de la sesión)

Este documento existe porque durante la puesta en marcha se perdieron bastante
tiempos en dos fallos que no eran obvios. Si algo vuelve a romperse, empezá por acá.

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

**Cómo verificar de verdad.** La asociación real se lee del kernel, no de la IP:

```bash
sudo iw dev wlx000c43af05e7 link     # debe decir "Connected to <bssid>"
ping -c2 8.8.8.8                     # y el ping tiene que salir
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

## 6. La placa no tiene RTC y el ISP bloquea NTP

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

Persistente con `regdom.service` (`Before=orangepi-repeter.service`, enabled),
porque `iw reg set` en runtime no sobrevive un reinicio.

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

Datos medidos, no supuestos:

| Radio | Interfaz | Rol | BSSID/MAC | Vel. | Señal vista desde la lap |
|---|---|---|---|---|---|
| Ralink RT3070 (USB, antena grande) | `wlx000c43af05e7` | **subida** 2.4 GHz | `00:0c:43:af:05:e7` | 65 Mbit/s | 100 |
| Unisoc UWE5622/AW859A (interno) | `wlan0` | **AP** 5 GHz | `94:23:72:0f:22:62` | 1170 Mbit/s | 100 |
| TP-Link RTL8192EU (USB) | `wlxccbabd6ea9e9` | libre / repuesto | `cc:ba:bd:6e:a9:e9` | 130 Mbit/s | 100 |

Router: `ARRIS-72F2`, BSSID `38:4C:90:D3:72:F0`, **solo 2.4 GHz**, canal 6.

**Por qué el RT3070 va de subida y no de AP:** es 1x1 y lento (65 Mbit/s), pero
su antena grande es la que mejor atraviesa un piso. La señal de la Orange Pi
subiendo al router es de las mejores disponibles, y la banda también importa: si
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

Resueltos en esta sesión: la zona horaria (`America/Mexico_City`) y el dominio
regulatorio (`MX`).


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
con `ssid=ARRIS-72F2 2DO PISO`. Hoy `modo.conf` se ve como
`modo="mismo_ssid"`, etc.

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

Resolvido en esta pasada: bug de DNS (`hallazgo 12`), notebook devuelta al
repetidor de 5 GHz (`hallazgo 13`), límite del roaming documentado (`14`),
Clientes con fuente real (`15`), el SSID con espacios que se perdía (`16`) y la
placa inalcanzable sin red raíz, resuelta con el arranque por niveles (`17`).
