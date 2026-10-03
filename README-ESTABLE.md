# Lo fijo — coordenadas y reglas que no cambian

Este documento describe lo que **no depende de versiones ni de archivos**:
coordenadas, puertas de entrada, niveles de arranque y reglas de oro. Sirve de
referencia aun cuando el resto del repo cambie. Si algo de acá cambia de verdad
(un nivel, una regla, una puerta), cambió el proyecto entero.

---

## Qué es

Una Orange Pi Zero 3 funciona como repetidor WiFi de la casa: repite la red
`ARRIS-72F2` del router, con su propio punto de acceso, DHCP/NAT y una interfaz
web para gestionarla. Todo arranca solo al enchufarla.

---

## Las 3 puertas de entrada

| Puerta | Cómo | Cuándo se usa |
| --- | --- | --- |
| **Web** | `http://10.42.0.1:8080` (siempre, con o sin subida) o `http://<ip-del-uplink>:8080` (si hay subida) | Gestión normal: estado, modo, redes, logs, reinicio. Clave de la web: `josecri.24`. |
| **SSH** | `ssh jose@<ip-del-uplink>` con clave `josecri.24` | Solo con subida andando. `jose` tiene `sudo` sin contraseña. |
| **Serial (TTL)** | USB-TTL a la laptop, `38400 8N1`, login `jose` / `josecri.24` | Emergencia absoluta: si no hay red y la web no levanta. Es la última puerta y nunca depende de la red. |

**Las IP del uplink las asigna el router por DHCP y pueden cambiar** (hoy
`192.168.0.8`). La dirección `10.42.0.1` del punto de acceso es fija y es la
que hay que recordar: es la única que sirve cuando la placa perdió la subida.

---

## Arranque por niveles

Nadie tiene que entrar a ningún lado para "prender el repetidor". La secuencia
es siempre la misma:

```
N1  BOOT        systemd → multi-user
N2  SUBIDA      buscar red raíz en redes.conf (SSID|CLAVE|BSSID).
                Si no hay: aviso y SEGUIR (nunca corta el arranque)
N3  AP          hostapd + dnsmasq SIEMPRE. NAT solo si hay subida real
N4  WEB         panel en :8080 siempre arriba; no depende del AP ni de la subida
```

Corolario: **con o sin internet, la web y el AP salen siempre**. Si eso deja de
ser cierto, algo se rompió y hay que arreglarlo, no aceptarlo.

---

## Reglas de oro

1. **No editar nada directo en la placa.** Todo cambio entra por el repo y se
   despliega con `web/desplegar.sh`. Lo editado a mano se pierde en el siguiente
   despliegue.
2. **No exponer `:8080` fuera de la LAN.** La red del AP es HTTP y abierta a
   quien se conecte; la cookie no lleva `Secure` a propósito.
3. **No agregar modo puente.** Ninguno de los tres drivers de la placa permite
   bridge L2; simularlo cortaría la red de quien se conecte. No existe a propósito.
4. **No romper los niveles.** El backend no debe depender de la subida; un
   `Requires=orangepi-repeter` en el servicio web deja la placa inalcanzable.
5. **Sin CDN ni fuentes externas.** La web tiene que abrir cuando la placa no
   tiene internet, que es justo el escenario de recuperación.
6. **Dato no medible = `null`, nunca 0.** "0" se lee como "no se usa" cuando en
   realidad no se pudo medir. Antes de marcar un fallo, comprobar que la
   comprobación se pudo hacer (regla que ya salvó al reloj y al consumo de datos).
7. **La lista blanca de comandos es cerrada.** `/api/comando` solo ejecuta lo
   que está en `/api/comandos`; nunca texto libre.
8. **Todo comando de red pasa por los scripts.** Los scripts en
   `/opt/orangepi-repeter/scripts/` son la fuente de verdad de N2 y N3.

---

## Credenciales y datos de identidad

| Dato | Valor |
| --- | --- |
| Usuario SSH/serial | `jose` (sudo sin contraseña) |
| Clave SSH/serial | `josecri.24` |
| Clave de la web | `josecri.24` (guardada como hash SHA-256 en `configs/webauth.conf`) |
| SSID del punto de acceso | `ARRIS-72F2 2DO PISO` (modo independiente) o `ARRIS-72F2` (modo mismo-SSID) |
| Subred del AP | `10.42.0.1/24` (fija) |
| Red de clientes del AP | `10.42.0.10` – `10.42.0.254` |
| Router raíz | `ARRIS-72F2` (solo 2.4 GHz; el repetidor puede operar a 5 GHz) |
| Ubicación / zona horaria | Ajijic, Jalisco → `America/Mexico_City`, regdom `MX` |
| Usuario del repo (laptop) | `josecri-24`, ruta `/home/josecri-24/repetidor de internet` |

---

## Coordenadas de servicio

| Pieza | Dónde |
| --- | --- |
| Código y docs | repo de la laptop: `/home/josecri-24/repetidor de internet` |
| Desplegado | `/opt/orangepi-repeter/` en la placa |
| Servicio de red | `orangepi-repeter.service` (N2+N3, oneshot) |
| Servicio web | `orangepi-webui.service` (`:8080`) |
| Configuración | `/opt/orangepi-repeter/configs/` (`redes.conf`, `modo.conf`, `webauth.conf`) |
| Respaldos de despliegue | `/opt/orangepi-repeter/backup-deploy-<fecha>/` |
| Log del repetidor | `/var/log/repetidor.log` + `journalctl -u orangepi-repeter` |

---

## Índice mínimo

| Situación | Dónde mirar |
| --- | --- |
| Estoy perdido, no sé qué hay dónde | `docs/00-mapa-de-navegacion.md` |
| La web o la placa no responden | `docs/06-mantenimiento-del-sistema.md` y `docs/00` |
| Quiero desplegar un cambio | `README-DEPLOY.md` |
| Contrato de la API | `web/backend/README-API.md` |
| El repetidor anda raro | `docs/04-repetidor.md` y `docs/05-hallazgos-y-problemas.md` |
| Qué pasa si actualizo el sistema | `docs/06-mantenimiento-del-sistema.md` |
