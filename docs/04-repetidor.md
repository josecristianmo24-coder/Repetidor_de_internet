# 04 — El repetidor

> **Estado: funcionando.** Verificado por serial y por red. El registro de los
> problemas encontrados está en
> [05 — Hallazgos y problemas](05-hallazgos-y-problemas.md).

---

## Topología

Se reutiliza la aplicación que ya estaba instalada en
`/opt/orangepi-repeter`, en vez de escribir una desde cero. Sus scripts se
encargan de todo; esta página describe cómo quedó configurado.

```
   router de tu casa
   ARRIS-72F2  38:4C:90:D3:72:F0
   2.4 GHz  canal 6
        │
        │  (STA, anclada al BSSID del router)
        ▼
   ┌──────────────────────────┐
   │   Orange Pi Zero 3       │
   │                          │
   │  wlxc83a35ae2b24  AIC8800D80 → subida2.4 GHz ──192.168.0.x/24 (DHCP)
   │        │                 │
   │        │  ip_forward + MASQUERADE
   │        │                 │
   │  wlan0        UWE5622   → AP 5 GHz canal 36 ──10.42.0.1/24
   │                          │
   │  wlx000c43af05e7  RT3070 → reserva (vivo, sin conectar)
   │  wlxccbabd6ea9e9  RTL8192EU → libre (repuesto)
   └──────────────────────────┘
        ▲
        │  misma red, mismo nombre
   tus dispositivos
```

**Un solo nombre de red.** Ese es el modo `mismo_ssid`: el AP repite
`ARRIS-72F2`, el mismo SSID del router, y los dispositivos eligen solos la
señal más fuerte. Hoy la placa opera en modo `ssid_indep`
(`ARRIS-72F2 2DO PISO`), que elimina la ambigüedad por completo; los dos modos
están explicados más abajo.

> **Ojo con el anclaje.** Ese mecanismo elige por señal, no por velocidad. Si un
> equipo tiene el BSSID del router fijado, se queda en el router aunque el
> repetidor tenga el doble de señal. Para pruebas se ancló a propósito y fue
> justo lo que hizo que la notebook quedara en 2.4 GHz. Ver
> [hallazgo 13](05-hallazgos-y-problemas.md#13-el-bssid-anclado-en-la-notebook-la-mandaba-a-la-red-lenta).
> La web muestra el comando para anclar al repetidor a propósito, que es lo
> contrario.

## Reparto de radios

Elegido a partir de pruebas reales de cada radio como AP y como cliente, no de
suposiciones:

| Radio | Interfaz | Driver | Rol | Teórico | Por qué |
| --- | --- | --- | --- | --- | --- |
| AIC Semi AIC8800D80 (USB, WiFi 6) | `wlxc83a35ae2b24` | `aic8800_fdrv` | **subida** | — | Ganó el A/B controlado del 2026-12-13: ~13.1 Mbps vs 2.7 del RT3070, mejor señal y menor latencia (ver hallazgos 18 y 41). |
| Ralink RT3070 (USB, antena grande) | `wlx000c43af05e7` | `rt2800usb` | reserva | 65 Mbit/s | Sigue vivo y funciona; quedó de respaldo: en el A/B dio ~2.7 Mbps con MCS1 fijo. |
| Unisoc UWE5622 (interno) | `wlan0` | `unisoc_wifi` | **AP 5 GHz** | 1170 Mbit/s | Probado como AP y funciona. Es donde se consume el ancho de banda local. |
| TP-Link TL-WN823N RTL8192EU (USB) | `wlxccbabd6ea9e9` | `rtl8192eu` | libre (apagado) | 130 Mbit/s | Sobra. Queda de repuesto o para un segundo AP en 2.4 GHz. |

El criterio original fue: **el radio con mejor señal hacia el router se dedica
a la subida**, porque es el tramo que tiene que cruzar el piso. El A/B
controlado del 2026-12-13 lo confirmó: el AIC8800D80 dio ~13.1 Mbps (~5x),
mejor señal, 33 ms de ping y 3 ms de jitter, frente a ~2.7 Mbps, -63 dBm,
55 ms y 24 ms del RT3070. El AIC es la subida.

### Estado real de los adaptadores (medido el 22-oct-2026; histórico)

```
wlan0             UP   AP5 GHz ch36 SSID ARRIS-72F2 2DO PISO 10.42.0.1/24 hostapd
wlxc83a35ae2b24   UP   subida2.4 GHz → ARRIS-72F2 (BSSID 38:4C:90:D3:72:F0)
                            192.168.0.20/24  wpa_supplicant + DHCP, NAT MASQUERADE
wlx000c43af05e7   DOWN reserva sin conectar (RT3070, sigue vivo)
wlxccbabd6ea9e9   DOWN libre / repuesto (TP-Link RTL8192EU)
end0              DOWN Ethernet sin uso
```

> La banda y el canal del AP **los decide `modo.conf`** y cambian desde la web.
> El 28-sep-2026 el AP estaba en 2.4 GHz canal 11 y la subida usaba el RT3070;
> el 02-oct-2026 la subida era `192.168.0.8`; desde el 22-oct-2026 el AP está
> en 5 GHz canal 36 (`ssid_indep`), la subida es el AIC8800D80 y la IP es
> `192.168.0.20`.
> La IP del uplink es DHCP: volverá a cambiar. Lo fijo es `10.42.0.1`. [E: serie 2026-12-03 17:06 → `wlxc83a35ae2b24 UP 192.168.0.4/24`, `wlan0 UP 10.42.0.1/24`, gateway `192.168.0.1` | vigente hasta próximo DHCP].

> **Nota (hallazgo 19, resuelto):** el backend web asumía la interfaz antigua
> `wlx000c43af05e7`, así que la web mostraba la subida "abajo" aunque la placa
> esté repitiendo bien. Se corrigió con detección por candidatos y se desplegó
> el 23-oct-2026: la web ahora informa la subida real (`wlxc83a35ae2b24`).
> Ver [hallazgo 19](05-hallazgos-y-problemas.md#19-el-backend-web-sigue-hablando-con-la-interfaz-antigua-del-uplink).

> **Ojo (`uplink_if`):** `modo.conf` admite un `uplink_if` opcional para forzar
> la interfaz de subida (dongle `wlx...` o `end0` para cable, hallazgo 21), pero
> cada guardado desde la web reescribe `modo.conf` y lo borra. El pin solo
> sobrevive hasta el próximo guardado; la detección por candidatos (cable con
> link primero, luego dongles) es lo que se usa normalmente.

La subida guarda tres redes en `redes.conf`: `ARRIS-72F2` (con `bssid`
fijado al router), `UNET-PARRA` y `Megacable-8B30` de respaldo. [E: 2026-12-03 20:43 por serie | vigente hasta nuevo guardado desde la web]. **Nunca agregar `ARRIS-72F2_2`**: es el AP de la propia placa y el dongle se conecta a él por señal (hallazgo 30).

## El detalle que hace funcionar el SSID único

Pinear el BSSID del router en la configuración de subida:

```
network={
	ssid="ARRIS-72F2"
	psk="10D5FCD2BA68D178"
	bssid=38:4C:90:D3:72:F0
	key_mgmt=WPA-PSK
}
```

Sin `bssid`, la Orange Pi termina conectándose a **su propio AP** (mismo SSID y
más señal), lo que es un bucle y tumba la subida. El `bssid` va **sin
comillas**; `ssid` y `psk` sí.

Resultado, visto desde la notebook (medición 22-oct-2026; histórica):

| BSSID | SSID | Canal | Banda | Señal |
| --- | --- | --- | --- | --- |
| `38:4C:90:D3:72:F0` | ARRIS-72F2 | 6 | 2.4 GHz | 62 (router) |
| `94:23:72:0F:22:62` | ARRIS-72F2 | 36 | 5 GHz | 100 (Orange Pi) |

> [E: MAC de `wlan0` `94:23:72:0f:22:62` medida por serie el 2026-12-03 17:06:07 | vigente hasta cambio de placa]. Con esto se cierra D-025.

## Direcciones

| | |
| --- | --- |
| Red de origen | `192.168.0.0/24`, gateway `192.168.0.1` |
| Orange Pi en la red de origen | `192.168.0.20` (medición 22-oct-2026, histórica; última 2026-12-03: `192.168.0.4`, DHCP) |
| Red del AP | `10.42.0.0/24` |
| Orange Pi en la red del AP | `10.42.0.1` |
| DHCP para clientes | `10.42.0.10` – `10.42.0.254` |
| Web UI | `http://<ip-uplink>:8080` y `http://10.42.0.1:8080` |

> [E: serie 2026-12-03 17:06 | direcciones y gateway vigentes hasta próximo DHCP; la IP del uplink nunca es definitiva].

## Servicio

Arranque por niveles (ver [hallazgo 17](05-hallazgos-y-problemas.md#17-sin-red-raíz-la-cadena-de-arranque-cortaba-la-placa-quedaba-inalcanzable)):

1. **N2 — `scripts/conectar-wifi.sh`** — STA: levanta `wpa_supplicant`, espera
   asociación y pide IP por DHCP. Si no hay red raíz loguea `AVISO` y sale con 0
   **sin cortar** (soft-fail): `wpa_supplicant` queda corriendo para
   reconectar solo.
2. **N3 — `scripts/iniciar-hotspot.sh`** — AP: `hostapd`, IP del AP, `dnsmasq`,
   IP forwarding y `MASQUERADE`. hostapd y dnsmasq salen **siempre**; el NAT solo
   si la subida está asociada y con IP. Sin subida queda "modo configuración"
   (web utilizable, sin internet).
3. **N4 — `orangepi-webui.service`** — la interfaz web en Go (`:8080`), siempre
   arriba y accesible desde `10.42.0.1:8080` (clientes del AP) o con la IP de la
   subida. **Solo edita configuración y muestra estado**: no ejecuta los scripts.

Están `enabled`, así que arrancan solos. Confirmado sobreviviendo a un reinicio
completo, con y sin red raíz.

**N5 — `salud-uplink.timer` + `netwatch.timer`** (ver hallazgo 26): cada minuto
el primero mide pérdida/RTT al gateway, tasa RX del dongle, DNS y ruta, y
repara con escalada (reassociate → bajar/subir uplink → reinicio del servicio,
con cooldowns de 5/10 min (hallazgo 28), ruta crítica inmediata si la interfaz está DOWN o falta wpa (hallazgo 29) y respeto al reinicio manual). El segundo vigila
solo hostapd/dnsmasq con 2 fallos consecutivos y cooldown de 10 min; el uplink lo gestiona en exclusiva el watchdog (hallazgo 29). Ambos dejan
constancia en `/var/log/repetidor.log`.

El panel distingue la tasa **negociada** del uplink del ancho de banda
**real** (delta de contadores, hallazgo 27). El dongle AIC8800 no permite
fijar una tasa (`iw set bitrates` da `-95`): solo se puede reasociar.

## Archivos de configuración

| Archivo | Qué controla |
| --- | --- |
| `configs/redes.conf` | redes a las que puede conectarse la STA, una por línea: `SSID\|CLAVE\|BSSID` (BSSID opcional) |
| `configs/hostapd.conf` | el AP: SSID, banda, canal, clave |
| `configs/dnsmasq.conf` | DHCP **y DNS** de la red del AP — si el 53 no escucha no hay internet, ver [hallazgo 12](05-hallazgos-y-problemas.md#12-port0-en-dnsmasq-con-barras-y-sin-internet) |
| `scripts/conectar-wifi.sh` | genera el config de `wpa_supplicant` desde `redes.conf` |
| `scripts/iniciar-hotspot.sh` | arma el lado del AP |

## Los dos modos

La web y los scripts manejan dos modos, y en los dos la red del AP es siempre una
subred propia con NAT. Lo único que cambia es el nombre que se emite.

| Modo | SSID emitido | Clave | Cuándo |
| --- | --- | --- | --- |
| `mismo_ssid` | `ARRIS-72F2` (el del router) | la del router | Una sola red visible. Los equipos cambian solos de radio. |
| `ssid_indep` | `ARRIS-72F2 2DO PISO` (configurable) | la del router (configurable) | Nombre propio: el equipo está en el repetidor, sin ambigüedad. |

> **Cómo saber a cuál de las dos estás (en `mismo_ssid`):** como el router solo
> emite en 2.4 GHz, si tu teléfono muestra la red en **5 GHz** estás en el
> repetidor; en **2.4 GHz** estás en el router. También por BSSID:
> `94:23:72:0F:22:62` = repetidor, `38:4C:90:D3:72:F0` = router.

> **Sobre `ssid_indep` y las contraseñas:** se probó con el nombre
> `ARRIS-72F2 2DO PISO` usando la misma clave del router, con dos resultados a
> tener en cuenta. El primero es que un nombre distinto **no hereda** el password
> guardado de otra red: cada equipo tiene que escribir la clave **una vez** cuando
> se conecte por primera vez (después la recuerda). El segundo es el bug del
> `hallazgo 16`, que ya está corregido. Hubo un tramo en que la placa operó en
> `mismo_ssid` (opción "sin digitar nada", donde el 5 GHz delata al repetidor);
> desde el 22-oct-2026 opera en `ssid_indep` con el nombre `ARRIS-72F2 2DO PISO`
> (confirmado en `modo.conf`). Cualquiera de los dos se cambia desde la web.

La banda y el canal se eligen aparte, desde la web:

- **2.4 GHz**: `1`, `6` u `11` (los tres que no se solapan; default `11`).
  Conviene usar uno distinto al del router principal: si el router está en 6,
  usar 1 u 11.
- **5 GHz**: `36`, `40`, `44`, `48`, `149`, `153`, `157`, `161`, `165`
  (default `36`). Son los que `wlan0` reporta habilitados y sin DFS en
  `iw list` (medido el 2026-12-09); los canales DFS (`52–64`, `100–144`) fallan
  con el driver Unisoc ([hallazgo 20](05-hallazgos-y-problemas.md#20-internet-deplorable-power-save-del-dongle-colas-sin-aqm-y-hostapd-roto-por-dos-lineas-de-mas)).

El valor se guarda en `configs/modo.conf` como `canal=36` (junto a `modo=` y
`banda=`). `scripts/iniciar-hotspot.sh` lo lee con `kv()`, comprueba que
pertenezca a la banda activa y, si está vacío, es de otra banda o es DFS, cae al
default seguro (`36` en 5 GHz, `11` en 2.4 GHz) dejando un `AVISO` en
`/var/log/repetidor.log`; después escribe `channel=$CHANNEL` en `hostapd.conf`.
No agregar `country_code` ni `vht_oper_chwidth`: el driver Unisoc rompe el AP
con esas líneas.

Ejemplo de `modo.conf` (no es el valor vigente):

```
modo=mismo_ssid
banda=5g
canal=36
```

**No existe un tercer modo con puente L2.** Se intentó y los tres drivers
probados (rt2800usb, Unisoc y rtl8192eu) lo rechazan con
`Device does not allow enslaving to a bridge.` El driver del AIC8800D80, [medido 2026-12-03] en
servicio, nunca se probó en bridge. Además el modo puente es peligroso: un AP
repitiendo el SSID del router sin puente real es un señuelo que corta la salida
a internet de quien se conecte por roaming. El rechazo está en el script, en la
API y en los dos modos, así que no se puede activar por error.
Ver [hallazgo 14](05-hallazgos-y-problemas.md#14-no-hay-roaming-inteligente-y-no-se-puede-hacer).

## Uplink y rol del puerto Ethernet

La fuente de Internet y el uso de `end0` se configuran desde Modo y banda:

| `uplink_tipo` | `salida_ap` | Subida (WAN) | AP Wi-Fi (`wlan0`) | AP Ethernet (`end0`) |
| --- | --- | --- | --- | --- |
| `usb` (default) | `wifi` (default) | dongle `wlx...` | 10.42.0.1/24 | sin uso |
| `usb` | `wifi_eth` | dongle `wlx...` | 10.42.0.1/24 | 10.42.1.1/24 |
| `usb` | `eth` | dongle `wlx...` | apagado (`hostapd` detenido) | 10.42.1.1/24 |
| `ethernet` | `wifi` (única válida) | `end0` por DHCP | 10.42.0.1/24 | es la subida |

Se guardan en `configs/modo.conf` (`uplink_tipo=`, `uplink_usb_if=`, `salida_ap=`)
y los aplican `scripts/conectar-wifi.sh` (subida: `dhclient` o
`wpa_supplicant`) y `scripts/iniciar-hotspot.sh` (salidas, `dnsmasq` y NAT).
`systemd-networkd` tiene `DHCP=no` en `end0`: el cliente DHCP lo lanza el
script. La web responde en `:8080` por las dos redes (10.42.0.1 y 10.42.1.1).
No se usa `br0` en ningún caso. La combinación `ethernet` + `wifi_eth`/`eth` se
rechaza porque hay un solo puerto Ethernet.

## Lo que decide cuál radio usás

No hay roaming inteligente, y no es por falta de intento: coordinar el router
con el repetidor exigiría 802.11k/r/v del lado del ARRIS, que no se puede
configurar, y el driver interno de la placa **rechaza las interfaces virtuales
de AP**, así que tampoco se puede ofrecer un segundo BSS. Los dos intentos
documentados en el
[hallazgo 14](05-hallazgos-y-problemas.md#14-no-hay-roaming-inteligente-y-no-se-puede-hacer).

Lo que sí hay:

- **Elección por señal.** Con el mismo SSID, el equipo se va a la más fuerte.
- **Anclaje explícito.** La web muestra el BSSID del AP y copia el comando
  `nmcli` para forzar a un equipo al repetidor.
- **Nombre propio.** `ssid_indep` elimina la ambigüedad por completo.

Y una limitación que conviene tener clara: **el tramo hacia el router es un
dongle USB asociado por 2.4 GHz** (desde el 22-oct-2026 el AIC8800D80, en
2437 MHz), así que aunque tu equipo se conecte al AP por 5 GHz, el caudal
total queda topado ahí. Lo que mejora de verdad es la latencia (de 114–281 ms
a 34–38 ms en la prueba histórica; 41 ms medidos el 22-oct-2026) y la
cobertura.

## Limitaciones conocidas

- **Doble salto de radio.** Tus dispositivos hablan con el AP, y el AP habla con
  el router. Se usa el doble de aire. Es inherente a repetir por vía aérea; la
  alternativa es entrar por Ethernet.
- **Mismo nombre, distinta red.** Los clientes del AP reciben `10.42.0.x` y los
  del router `192.168.0.x`. Para el usuario es una sola red, pero técnicamente
  son dos subredes con NAT. Una sesión ya abierta puede cortarse al cambiar de
  radio; el dispositivo se reconnecta solo.
- **Sin failover.** Si la STA se cae, el AP sigue emitiendo pero sin salida.
- **Caudal topado por la subida.** El enlace al router es el dongle USB por
  2.4 GHz (AIC8800D80 según medición 2026-12-03). El AP de 5 GHz mejora latencia y cobertura, no el
  pico de descarga.
- **El reloj depende de la red.** El RTC está muerto. `systemd-timesyncd`
  corrige la hora apenas hay internet (NTP se abrió al gestionar `wlan0`, ver
  [hallazgo 6](05-hallazgos-y-problemas.md#6-la-placa-no-tiene-rtc-y-ntp-no-arrancaba-no-era-el-isp));
  de respaldo sigue `clock-http.sh` por HTTP. Sin ninguna vía el reloj queda
  corrido y HTTPS deja de funcionar.
