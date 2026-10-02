# Orange Pi Zero 3 como repetidor de WiFi

Volver a convertir una Orange Pi Zero 3 en un repetidor de internet, esta vez
con la consola serie como vía de administración y con la configuración
documentada.

La placa no tiene monitor ni teclado. Con el arranque por niveles el AP y la web
salen siempre (con o sin red raíz), pero si el hardware mismo falla el acceso de
emergencia es **siempre** el cable serial. Todo lo que hay que saber para
entrar y navegar está al inicio en [`docs/00-mapa-de-navegacion.md`](docs/00-mapa-de-navegacion.md).

---

## Estado actual

| | |
| --- | --- |
| Placa | Orange Pi Zero 3, Allwinner H616, 4 GiB, aarch64 |
| Sistema | Armbian 26.5.1 `bookworm`, kernel 6.18.33-current-sunxi64 |
| Consola | `/dev/ttyS0` a 115200 8N1, `console=both` |
| Acceso | usuario `jose`, con `sudo` sin clave |
| Red | **funcionando**: subida en `192.168.0.19/24`, AP en `10.42.0.1/24` |
| Repetidor | **operativo** (ver [`docs/04-repetidor.md`](docs/04-repetidor.md)) |
| Modos | `ssid_indep` hoy (AP `ARRIS-72F2 2DO PISO`); `mismo_ssid` a un clic en la web; banda 5 GHz o 2.4 GHz (ver [`docs/04-repetidor.md`](docs/04-repetidor.md#los-dos-modos)) |
| Web UI | `http://192.168.0.19:8080`, protegida con clave, consola de terminal integrada |
| Arranque | automático por niveles (ver [Arranque por niveles](#arranque-por-niveles)) |
| Ubicación | Ajijic, Guadalajara, Jalisco → `America/Mexico_City`, regdom `MX` |

Probado de punta a punta desde un cliente real: la notebook conectada al AP
resuelve DNS, navega y baja la latencia de 114–281 ms (router 2.4 GHz) a 34–38 ms
(repetidor 5 GHz). Ver [Qué falta](#qué-falta).

---

## Inicio rápido

Con el adaptador USB-TTL enchufado a la lap y la placa prendida:

```bash
cd "/home/josecri-24/repetidor de internet"

nohup python3 opi-serial.py >/tmp/opencode/opi-daemon.err 2>&1 &   # 1. puente
./opi.sh "uname -r"                                                # 2. probar
```

Si no estás logueado todavía, la entrada es `jose` + tu clave. Ver
[`docs/01-placa-y-consola.md`](docs/01-placa-y-consola.md).

Para ver la consola en vivo, como `screen`:

```bash
sudo screen /dev/ttyUSB0 115200
```

**Ojo:** `screen` y el daemon no pueden usar el puerto a la vez. Si el daemon
está corriendo, cerrá `screen` primero (o viceversa).

---

## Documentación

| Documento | Qué cubre |
| --- | --- |
| [`docs/00-mapa-de-navegacion.md`](docs/00-mapa-de-navegacion.md) | **Mapa de navegación**: dónde vive cada pieza, las 3 puertas de entrada y cómo ver la Orange |
| [`docs/01-placa-y-consola.md`](docs/01-placa-y-consola.md) | Hardware, cableado del serial, cómo entrar y qué hacer si no entra |
| [`docs/02-herramientas.md`](docs/02-herramientas.md) | Los 4 scripts, cómo se relacionan y los bugs que se arreglaron |
| [`docs/03-diagnostico.md`](docs/03-diagnostico.md) | Lo que se relevó en la placa y por qué el repetidor viejo no funcionaba |
| [`docs/04-repetidor.md`](docs/04-repetidor.md) | Topología, reparto y **estado final de los adaptadores**, los dos modos y el límite del roaming |
| [`docs/05-hallazgos-y-problemas.md`](docs/05-hallazgos-y-problemas.md) | **Los problemas reales que aparecieron y cómo se resolvieron** |

El estado real de las piezas de la placa está en `docs/04-repetidor.md#servicio`
y el contrato de la API en `/opt/orangepi-repeter/webui/backend/README-API.md`.

Todo lo que dice esta documentación está **verificado contra la placa**. Lo que
no se pudo comprobar está marcado como tal.

---

## Arranque por niveles

Todo arranca solo al enchufar la placa; no hace falta entrar por SSH ni correr
ningún comando. Como no hay monitor y el acceso SSH depende de la red de otro
ruteante, la secuencia está pensada para que **la placa nunca quede inalcanzable**:

```
N1  BOOT del sistema             systemd levanta multi-user
N2  SUBIDA  conectar-wifi.sh     busca la red raiz (SSID|CLAVE|BSSID en
                                 redes.conf). Si no hay, AVISO y SIGUE:
                                 nunca corta el arranque (soft-fail)
N3  AP      iniciar-hotspot.sh   hostapd + DHCP + DNS SIEMPRE arriba.
                                 El NAT solo se arma si hay subida REAL
                                 (asociado + con IP). Sin subida queda
                                 "modo configuracion"
N4  WEB     orangepi-webui       panel de configuracion siempre arriba,
                                 no depende del AP ni de la subida
```

Con eso, en un lugar nuevo:

- Si hay una red raíz alcanzable (la de casa, o cualquiera guardada en
  `redes.conf`), a los ~40 s la repite con NAT normal (web en
  `http://192.168.0.19:8080`).
- Si **no** hay ninguna, el AP de configuración sale igual (SSID del modo
  vigente, subred `10.42.0.1`), se entra a la web desde el AP
  (`http://10.42.0.1:8080`), se configura lo que haga falta, y al reiniciar con
  la subida presente queda todo armado. `wpa_supplicant` queda corriendo: si la
  red raíz aparece más tarde, la placa se asocia sola.

Los niveles los ejecutan los scripts `scripts/conectar-wifi.sh` (N2) y
`scripts/iniciar-hotspot.sh` (N3), que en la placa están en
`/opt/orangepi-repeter/scripts/` y se reflejan en este repo. Ver
[hallazgo 17](docs/05-hallazgos-y-problemas.md#17-sin-red-raíz-la-cadena-de-arranque-cortaba-y-la-placa-quedaba-inalcanzable).

---

## Web UI

`http://192.168.0.19:8080` (y `http://10.42.0.1:8080` desde el AP, aunque no haya
subida) — pide una clave (`josecri.24`) antes de entrar. Backend en Go que solo
lee estado y configuración; no ejecuta los scripts de red.

- **Estado**: tablero con comprobaciones reales (subida, internet, AP, DHCP,
  DNS, servicio, reloj), interfaces, señal y datos de la placa.
- **Modo y banda**: cambio entre `mismo_ssid` y `ssid_indep`, banda 5 GHz/2.4 GHz.
  Cada cambio reinicia la red 15–30 segundos. Si la placa no vuelve, hace
  rollback solo.
- **Consola**: barra fija abajo con los 33 comandos de **solo lectura** en lista
  blanca. Escribí parte del nombre y Enter; ↑↓ entre resultados; el historial
  anda con ↑. La salida es solo texto: no ejecuta nada arbitrario.
- **Clientes / Registro / Sistema**: tabla de asociados, log del servicio y
  mantenimiento (reiniciar servicio, apagar placa).

La autenticación es cookie `HttpOnly`/`SameSite`, sesión de 12 h en memoria,
hash SHA-256 de la clave en `webauth.conf` y un limitador de 6 intentos por IP
cada 10 minutos.

---

## Qué falta

Ya está probado el camino completo desde un **cliente real** (la notebook, y el
lease del teléfono aparece en el AP), así que lo que estaba abierto se cerró:

- ✅ DNS desde el AP (bug de `port=0`, ver
  [hallazgo 12](docs/05-hallazgos-y-problemas.md#12-port0-en-dnsmasq-con-barras-y-sin-internet)).
- ✅ Notebook cambiando sola al repetidor de 5 GHz (se quitó el anclaje que la
  había dejado en el router, ver
  [hallazgo 13](docs/05-hallazgos-y-problemas.md#13-el-bssid-anclado-en-la-notebook-la-mandaba-a-la-red-lenta)).
- ✅ Latencia en 5 GHz: 34–38 ms contra el router en 114–281 ms.

Pendiente real, en orden:

1. **Prueba con un teléfono en el segundo piso.** La que da la última palabra
   sobre cobertura: si desde el segundo piso la 5 GHz llega, se queda; si no,
   se cambia a 2.4 GHz canal 11 desde la web. El AP en 5 GHz rinde más pero
   llega menos.
2. **Hoy está en `ssid_indep` (`ARRIS-72F2 2DO PISO`).** Se probó y se volvió
   varias veces de ida y vuelta con `mismo_ssid`: un nombre distinto obliga a
   escribir la clave **una vez por equipo** (un SSID nuevo no hereda el password
   guardado de otra red). Para "no digitar nada" y elegir por señal conviene una
   sola red (`mismo_ssid`); se sabe que se está en el repetidor cuando el equipo
   muestra **5 GHz** (el router es solo 2.4 GHz). La opción `ssid_indep` queda
   cargada y a un clic en la web por si se prefiere; el bug que perdió un SSID
   con espacios se corrigió ([hallazgo 16](docs/05-hallazgos-y-problemas.md#16-valores-con-espacios-en-modoconf-se-rompían-el-ap-salía-con-ssid-repeater)).
3. **Dejar todo el tiempo por niveles.** El [arranque por niveles](#arranque-por-niveles)
   ya está implementado y probado: con o sin red raíz, el AP y la web salen
   siempre. La prueba que falta es en el segundo piso (cobertura de la 5 GHz).

Por el arranque por niveles, **el cable TTL ya no es obligatorio para el día a
día**: si la placa prende sin red raíz (por ejemplo, recién mudada a otro lugar),
el AP de configuración sale igual y se arregla desde la web
(`10.42.0.1:8080`). El serial queda como respaldo de emergencia si algo del
hardware falla o si la web misma no levanta.

---

## Archivos

```
opi-serial.py    daemon: posee el puerto serie y graba todo lo que llega
opi-ctl.py       cliente del daemon (enviar, ver logs, estado)
opi-expect.py    Mandar comandos y esperar su resultado de verdad
opi.sh           atajo: ./opi.sh "uname -r"
opi-login.sh     login por turnos, probando usuario/clave
comandos.txt     notas personales
scripts/         espejo de conectar-wifi.sh e iniciar-hotspot.sh (deploy)
docs/            documentación
```

Los logs de la sesión viven en `/tmp/opencode/`:

| Archivo | Contenido |
| --- | --- |
| `opi-serial.log` | todo lo recibido, crudo |
| `opi-serial.ts.log` | lo mismo, con hora por línea |
| `opi-serial.in` | FIFO de entrada (lo que se le manda a la placa) |
| `opi-daemon.err` | TX y errores del daemon |
