# 03 — Diagnóstico

> **Relevamiento histórico.** Sesión de diagnóstico previa al upgrade del
> 2026-10-02 (registrado en git desde ese día). En esa sesión la placa corría
> Armbian 26.5.1 / kernel 6.18.33 y la red estaba sin configurar. El estado
> actual (26.8.3 / 6.18.44, uplink y AP activos) está en `README.md` y
> `docs/04-repetidor.md`; los hallazgos abiertos, en `docs/05-hallazgos-y-problemas.md`.

Qué se encontró en la placa. Todo verificado con comandos en esa sesión, salvo
lo marcado.

---

## Sistema

| | |
| --- | --- |
| Distribución | Armbian 26.5.1 `bookworm` |
| Kernel | `6.18.33-current-sunxi64` aarch64 |
| U-Boot | `2024.01-armbian-2024.01` |
| DTB | `sun50i-h618-orangepi-zero3.dtb` |
| Board family | `sun50iw9` |
| Hostname | `orangepizero3` |
| Boot | microSD, `MMC1` |
| Consola | `/dev/ttyS0`, 115200 8N1, `console=both` |
| Getty | `serial-getty@ttyS0.service` activo |

La placa se anuncia como H618 (nombre comercial y DTB) pero el chip se
identifica como **H616** en U-Boot (`Detected Allwinner H616 SoC (1823)`,
`CPU: Allwinner H616 (SUN50I)`). No es un problema: es el mismo silicio con
distinto marcado de revisión.

---

## Estado de red en esa sesión: nada configurado

> Histórico (22-oct-2026; vigencia: solo contexto de esa sesión) la placa tenía uplink (`wlxc83a35ae2b24`) y AP
> (`wlan0`) activos — ver `docs/04-repetidor.md`.

```
$ ip -br a
lo               UNKNOWN   127.0.0.1/8
end0             DOWN
wlx000c43af05e7  DOWN
wlan0            DOWN
```

Cuatro interfaces, todas abajo. **Ninguna tiene IP y no hay rutas.** La placa
no tiene red en este momento.

`end0` está en `<NO-CARRIER>`: no hay cable de Ethernet enchufado.

## Radios WiFi

> Histórico: la lista es de esa sesión (22-oct-2026), sin el AIC8800D80 (que en esa medición estaba en el
> uplink). El estado actual de adaptadores está en `docs/01-placa-y-consola.md`.

| phy | Interfaz | Chip | Driver | Bandas | Modo AP |
| --- | --- | --- | --- | --- | --- |
| `phy#0` | `wlx000c43af05e7` | Ralink RT3070 | `rt2800usb` | 2.4 GHz | sí |
| `phy#1` | `wlan0` | Unisoc UWE5622 (AW859A) | `unisoc_wifi` | 2.4 + 5 GHz | sí |
| `phy#2` | `wlxccbabd6ea9e9` | TP-Link TL-WN823N (RTL8192EU) | `rtl8192eu` | 2.4 GHz | sí |

Los tres soportan modo AP, verificado con `iw phy <n> info`.

Módulos de firmware instalados: `uwe5621ds`, `uwe5622` (para el WiFi interno).
Los dongles USB no necesitan firmware aparte.

**Los dos dongles USB de esa sesión son solo 2.4 GHz.** Solo el WiFi interno
tenía 5 GHz. (Hoy se le agrega el AIC8800D80, con 2.4 y 5 GHz.)

## Herramientas

|Paquete | Estado |
| --- | --- |
| `hostapd` 2.10 | instalado |
| `dnsmasq` 2.90 | instalado |
| `bridge-utils` 1.7.1 | instalado |
| `iptables` | instalado |
| `wpa_supplicant` | instalado |
| `iw`, `sysctl` | instalados |
| `nft` | **no instalado** (no hace falta, `iptables` alcanza) |
| `rfkill` | **no instalado** |

> Ojo: como `jose` no está en el grupo `sudo`, su `PATH` no incluye
> `/usr/sbin` ni `/sbin`. `command -v hostapd` no lo encuentra aunque esté
> instalado. Usá rutas absolutas o `sudo`.

## Gestor de red

- `NetworkManager`: instalado pero **inactivo**
- `systemd-networkd`: **inactivo**
- `systemd-resolved`: **activo**
- `/etc/network/interfaces`: `end0` por DHCP (ifupdown)
- `/etc/netplan/10-dhcp-all-interfaces.yaml`: DHCP en toda interfaz `e*`
- `/etc/resolv.conf`: symlink al stub de `systemd-resolved` (`127.0.0.53`)

---

## Por qué el repetidor anterior no funcionaba

La configuración vieja estaba en `/etc/hostapd/hostapd.conf` y
`/etc/dnsmasq.conf`. Tenía cuatro problemas, todos verificados:

**1. Apuntaba al WiFi interno, que es el menos confiable.**
Las dos configs decían `interface=wlan0`, el UWE5622. Su driver (`sprdwl_ng`)
funciona, pero el modo AP de esa familia de chips es frágil y suele
depender de la versión de firmware.

**2. La clave nunca se cambió.**
`wpa_passphrase=TuPasswordSeguro` es un placeholder, no una clave real. Tal
como estaba, ningún cliente podía asociarse.

**3. Los servicios no arrancaban solos.**
`hostapd.service` y `dnsmasq.service` están **deshabilitados**. Aunque la
config hubiera sido correcta, al reiniciar la placa no levantaba nada.

**4. No había NAT.**
`iptables -t nat -L POSTROUTING` estaba vacío. Sin masquerade ni
`ip_forward`, los clientes del AP no podían salir a internet aunque se
asociaran.

Además, `/etc/dnsmasq.conf` definía un rango DHCP (`192.168.50.10-50`) sobre
`wlan0`, que sin IP asignada no habría servido de nada.

El plan nuevo evita los cuatro puntos: dongle con driver maduro para el AP,
clave real, units de systemd habilitadas y NAT explícito.

---

## Acceso

- Usuario `jose`, con `sudo` sin clave configurada en `/etc/sudoers.d`.
- Último login registrado: `10.42.0.20` en `pts/1`, el 27 de julio — o sea
  que antes se entraba por red, con la placa en la red `10.42.0.0/24`.
- La notebook está en `192.168.0.13/24`, gateway `192.168.0.1`, por `wlan0`.
