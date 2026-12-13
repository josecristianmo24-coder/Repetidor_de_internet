# 01 — La placa y la consola serie

Cómo es la Orange Pi Zero 3 y cómo conectarse a ella por el puerto serie.

Todo lo de esta página está verificado contra la placa, salvo lo marcado
como *no verificado*.

---

## Hardware

| | |
| --- | --- |
| SoC | Allwinner **H616** (detectado por U-Boot como `1823`, `SUN50I`) |
| Nombre comercial | H618 — la placa se anuncia como H618 y el DTB es `sun50i-h618-orangepi-zero3.dtb`, pero el chip se identifica como H616 |
| CPU | 4x Cortex-A53 |
| RAM | 4 GiB LPDDR4 (lo confirma `DRAM: 4096 MiB` al bootear; `MemTotal: 4013584 kB` medido el 22-oct-2026) |
| Almacenamiento | microSD (bootea desde `MMC1`); 16 MB SPI flash *— no verificado en esta auditoría* |
| Ethernet | gigabit, interfaz `end0` |
| WiFi interno | Unisoc UWE5622 / AW859A, interfaz `wlan0`, 2.4 + 5 GHz |
| Bluetooth | 5.0 *— no verificado en esta auditoría* |
| Video | micro-HDMI, TV-OUT por header de 13 pines *— no verificado en esta auditoría* |

### Interfaces de red

| Interfaz | Qué es | Driver | Bandas |
| --- | --- | --- | --- |
| `end0` | Ethernet gigabit | `sunxi_gmac` | — |
| `wlan0` | WiFi interno AW859A (Unisoc UWE5622) | `unisoc_wifi` / `sprdwl_ng` | 2.4 + 5 GHz |
| `wlxc83a35ae2b24` | dongle USB AIC8800D80 (subida; A/B 2026-12-13: ~13 Mbps vs 2.7 del RT3070) | `aic8800_fdrv` | 2.4 + 5 GHz |
| `wlx000c43af05e7` | dongle USB Ralink RT3070 (reserva; A/B 2026-12-13: ~2.7 Mbps) | `rt2800usb` | 2.4 GHz |
| `wlxccbabd6ea9e9` | dongle USB TP-Link TL-WN823N (repuesto) | `rtl8192eu` | 2.4 GHz |

El nombre `wlx...` se deriva de la MAC de cada dongle. Los dongles Ralink y
TP-Link son plug-and-play: el kernel los reconoce al enchufarlos. El AIC8800D80
no: requiere el driver DKMS y las reglas udev de `scripts/aic-udev.rules`
(ver [hallazgo 18](05-hallazgos-y-problemas.md#18-dongle-wifi-usb-steren-aic8800d80-dos-parches-al-driver-dkms)).

Los radios probados en modo AP soportan AP (verificado con `iw phy <n> info`).
Del AIC8800D80 no se ha probado modo AP. Las bandas de `wlan0` (phy1) y del
AIC8800D80 (phy0: 2.4 y 5 GHz) se confirmaron con `iw phy` el 22-oct-2026.

---

## Consola serie

### Cableado

La placa tiene un header de 3 pines en una esquina, marcado en la PCB. Es
UART0 de debug, **3.3 V TTL**.

| Orange Pi | Adaptador USB-TTL |
| --- | --- |
| GND | GND |
| RX | TX |
| TX | RX |

- **Nunca 5 V**, y no alimente el pin 3V3/VCC del adaptador desde la placa.
- Si no sale nada, el problema casi siempre es TX/RX invertido o el GND flojo.

Parámetros: **115200 8N1**, sin control de flujo.

### En la notebook

El adaptador es un CP2102 y aparece como `/dev/ttyUSB0`:

```bash
ls /dev/ttyUSB0
sudo usermod -aG uucp $USER     # permiso sobre el puerto; hay que re-loguearse
```

`/dev/ttyUSB0` queda como `root:uucp 660`, así que si estás en el grupo `uucp`
no hace falta `sudo` para abrirlo.

### Dos formas de entrar

**Interactivo**, con `screen` (lo que se usaba antes):

```bash
sudo screen /dev/ttyUSB0 115200
```

**Escribiendo scripts**, que es lo que usa el resto de la documentación:

```bash
cd "/home/josecri-24/repetidor de internet"
nohup python3 opi-serial.py >/tmp/opencode/opi-daemon.err 2>&1 &
./opi.sh "uname -r"
```

> `screen` y el daemon **no pueden coexistir**: es el mismo puerto. Cerrá uno
> antes de abrir el otro.

> **La placa tiene que estar prendida.** Si está apagada, el puerto entrega
> bytes basura y no aparece nada. Este es el error más común: parece que el
> cable está mal cuando en realidad la placa está apagada.

### Iniciar sesión

```
orangepizero3 login: jose
Contraseña: <tu clave>
```

Host: `orangepizero3`. Usuario: `jose`. La clave del proyecto sí aparece en
otros documentos de este repo (`README-ESTABLE.md`, `comandos.txt`) por diseño
de este laboratorio; acá no se repite.

El usuario `jose` tiene `sudo` sin clave (regla en `/etc/sudoers.d`),
pero **no** está en el grupo `sudo`.

> **Ojo con esto:** como no está en el grupo `sudo`, su `PATH` no incluye
> `/usr/sbin` ni `/sbin`. `hostapd`, `dnsmasq`, `iptables`, `iw`,
> `wpa_supplicant` y `sysctl` están todos instalados pero `command -v` no los
> encuentra. Usá rutas absolutas (`/usr/sbin/hostapd`) o
> `sudo`, que sí los ve.

Antes de tocar la red es buena idea tener a mano un segundo cable, porque si
algo sale mal el serial es lo único que queda.

---

## Si no sale nada por el header de 3 pines

En orden de probabilidad:

1. **La placa está apagada.** Lo más común. Prendela con el cable ya
   conectado y mirá el log.
2. **TX/RX invertidos** o **GND flojo.** Es lo segundo más común.
3. **Baud distinto.** 115200 es el de la config, pero se puede probar
   921600 y 1500000.
4. **La imagen no manda la consola al serie.** Acá no aplica: ya se verificó
   que `/boot/armbianEnv.txt` tiene `console=both` y que
   `serial-getty@ttyS0.service` está activo.

### Alternativa: UART5

El header de 26 pines tiene UART5 en los pines 8/10 (PH2/PH3), que aparece
como `/dev/ttyS1`. Requiere el overlay `uart5` en el DTB.
*No verificado en esta sesión.*

---

## Referencia rápida

```bash
# estado del puente
python3 opi-ctl.py status

# seguir la consola en vivo
python3 opi-ctl.py log -f

# correr un comando
./opi.sh "ip -br a"

#mandar Ctrl-C / Ctrl-D (sin newline)
python3 opi-ctl.py raw $'\x03'
python3 opi-ctl.py raw $'\x04'
```
