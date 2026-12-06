# Taller web — el mock y sus pruebas

Acá vive el **servidor de desarrollo** de la interfaz: esta carpeta no se
despliega a la placa. El mock sirve `web/frontend/` directamente — la misma
fuente que corre en la placa, sin copias que se desincronicen — y responde la
misma API que el backend con datos simulados.

```
taller-web/
├── servidor.mjs   servidor de desarrollo: sirve web/frontend/ + API simulada
├── verificar.mjs  banco de pruebas del frontend contra el mock
└── README.md      este archivo
```

## Cómo se trabaja

```bash
node taller-web/servidor.mjs        # http://localhost:8090 (se edita web/frontend/)
node taller-web/verificar.mjs       # banco de pruebas: enlace ESM, ids y pintado
./web/desplegar.sh                  # recién cuando algo quedó bien
```

El mock reproduce el contrato de `web/backend/README-API.md` con datos
simulados. Sirve para iterar sin cable serie, sin SSH y sin reiniciar la red de
la placa.

| URL | Qué simula |
| --- | --- |
| `/?esc=ok` | Todo bien: subida + Internet + AP en 5 GHz |
| `/?esc=degradado` | Internet con retardo (320–380 ms): aguja en la zona roja |
| `/?esc=sin-subida` | Sin red raíz — el caso del hallazgo 17 |
| `/?esc=sin-dns` | El bug del hallazgo 12: DHCP y NAT bien, sin socket en `:53` |
| `/?esc=ap-caido` | hostapd detenido |
| `/?esc=sin-servicio` | El servicio del repetidor detenido con todo lo demás en verde: la tabla y el panel superior tienen que decir lo mismo |
| `/?esc=reloj` | Todo bien pero con el reloj corrido |
| `/?lat=1500` | Retarda cada respuesta, para ver estados de carga |

Clave del mock: `josecri.24`. El escenario se elige por URL y queda en cookie,
así el resto de la página lo hereda sin tocar el frontend.

## Cambios ya hechos

### Referencia visual: `orange_pi_zero_3_repeater_dashboard.html`

Ese archivo está en la raíz del repositorio y es un *mockup* de Tailwind con
FontAwesome, Google Fonts y datos inventados. Se usó como referencia de lenguaje
visual y **no se copió**. Se tomó:

- **Acento naranja de marca** (`#ff6600`). Es lo que más cambia el carácter de la
  página: era enteramente gris y se leía como una utilidad sin intención. Va en
  el cromo —botón primario, anillo de foco, elemento activo del menú, escudo de
  la marca— y en ningún otro lado.
- **Tarjetas con más aire**: radio de 6 a 12 px, un degradado muy leve de fondo
  y el borde que se aclara al pasar el cursor.
- **Escala visual del botón primario**, que era gris neutro.

**Lo que no se tomó, y por qué:**

| No se tomó | Por qué |
| --- | --- |
| `cdn.tailwindcss.com` | La web tiene que funcionar sin internet — es el escenario de recuperación del hallazgo 17. Un CDN la deja en blanco cuando la placa no tiene salida. |
| FontAwesome por CDN | Lo mismo. El icono del escudo es un SVG de 3 trazos, en línea. |
| Google Fonts (Inter) | Lo mismo, y además es una petición a un tercero en cada carga. |
| `setInterval` con `Math.random()` sobre CPU, RAM y temperatura | Es telemetría **falsa**. En una página de gestión de un equipo real, mostrar números inventados que se mueven es peor que no mostrar nada: se leen como measurements. |
| «¿Deseas continuar?», «Perderás la conexión», «¿Estás seguro?» | Voseo. El registro es formal, con «desea», «perderá», «está». |
| SSID, IP, firmware y «OpenWrt» inventados | Los datos vienen de la API. Un dashboard de gestión con datos de mentira es un dashboard incorrecto. |

### Acento de marca

Dos naranjas, no uno, y esto no es arbitrario:

| Variable | Valor | Uso | Contraste |
| --- | --- | --- | --- |
| `--brand` | `#ff6600` | Texto y bordes sobre el fondo oscuro | 6,69:1 |
| `--brand-btn` | `#c74a08` | Superficies rellenas con texto blanco | 4,76:1 |
| `--brand-btn-h` | `#b23d05` | Hover del botón | 5,89:1 |

Con `#ff6600` de fondo, el texto blanco daba **2,94:1** y el del botón no califica
como texto grande, así que necesita 4,5:1. De ahí el naranja aparte para los
rellenos. Medido con la fórmula de luminancia relativa de WCAG, no a ojo.

**El naranja no toca los indicadores de estado.** El cono y el velocímetro son
blanco o rojo a propósito, y es la única lectura que tienen: blanco = la latencia
está bien, rojo = hay que mirarlo. Pintar el cono de naranja lo vuelve decorativo.

### Tema oscuro

Reescritas las variables de `:root` en `index.html` y los literales de color que
estaban sueltos fuera de ellas (botones, inputs, hover del menú, cabecera de
tabla, sombras, `#ver` y `button.f`, que con el tema claro eran texto blanco
sobre fondo casi blanco).

El anillo de foco de los inputs era **verde** —`rgba(74,222,128,.10)`, un residuo
de la paleta clara— y ahora usa el tinte de marca.

`--bar:#fff` es el color de la zona buena del indicador de Internet y el de la
aguja cuando la latencia es aceptable.

### Registro formal

Se eliminó el voseo y la-coloquial del texto de la interfaz: «escribí y dale
Enter» → «introduzca el nombre y pulse Intro», `Revisá` → `Consulte`,
`Ya estabas así` → `La configuración ya era esa`, `bien`/`mal` →
`Correcto`/`Incorrecto`, y así sucesivamente.

**Aplicado al backend:** el texto formal ya está en `web/backend/main.go`
(`aviso_puente`, `desc` de modos y bandas, el error 400 del modo puente y la
nota de la reconfiguración).

### Indicador de Internet

En la parte superior de **Estado**: el cono de señal, el velocímetro chico al
lado, y el texto de *Conexión a Internet* a la derecha. En el celular el cono y
el velocímetro se quedan en fila y el texto pasa abajo.

**El cono** va a la izquierda y es el elemento grande —`clamp(120px,22vw,210px)`
de ancho— porque es lo que uno mira de reojo. Son **cuatro arcos y un punto**, en
SVG, y se pintan de blanco o de rojo con la misma regla que el dial. Es un
dibujo, no un icono de fuente: no depende de ninguna fuente ni de ningún archivo
externo. Los radios son 61, 45, 29 y 13 desde el ápice en (60, 90), todos a 45°
del centro.

**El velocímetro** va a la derecha del cono, chico —`clamp(112px,15vh,142px)` de
ancho— como dato de apoyo, con el número de milisegundos debajo. En una pantalla
de 800 px queda en 120 × 96 px.

**El orden no depende de ningún media query.** Cono y velocímetro viven en un
`.fila` con `flex:0 0 auto` y `flex-wrap` sin envolver, así que es
estructuralmente imposible que uno caiga encima del otro. El único elemento que
cede espacio es el texto, con `flex:1 1 260px`: en pantallas anchas se acomoda a
la derecha de la fila, y en angostas baja debajo. La primera versión resolvía
esto con `@media(max-width:680px)`, y por eso el cono se caía arriba de la aguja
en pantallas chicas — un arrangement que no debería depender del ancho.

Se hizo en SVG nativo, sin librería. La razón concreta: la web tiene que
funcionar en el modo sin red raíz del hallazgo 17, donde la placa no tiene
internet. Una dependencia de CDN dejaría el panel en blanco justo en el
escenario de recuperación.

**Escala de 0 a 100 ms, no hasta 500.** Con 500 el extremo derecho era
inalcanzable en la práctica: el repetidor mide 36 ms por 5 GHz y 114 ms por
2,4 GHz, así que la aguja vivía en el primer tercio y no se apreciaba ninguna
degradación. A 100 ms el rango útil queda completo, y por encima la aguja se
clava en el tope, que es justo lo que hay que ver. Marcas: 0, 20, 40, 60, 80,
100.

**Zonas:** el arco va blanco (`--bar`) hasta **60 ms** (`DIAL.corte`) y rojo
(`--err`) de ahí en adelante. La aguja toma el color de la zona en la que está, y
también el número de la lectura.

El avance es en raíz cuadrada, para repartir mejor los valores bajos, que son los
del caso bueno. Los valores de cada marca están escritos en el dial, así que la
escala no lineal queda a la vista y no hace falta explicarla.

**Aguja:** se mueve sola. Un `requestAnimationFrame` persigue el ángulo destino
con decaimiento (`angActual += (meta - actual) * 0.13`), así que se desliza y se
asienta como un velocímetro de carro. Al abrir la vista entra sin transición,
de una.

> Se descartó usar `transition` de CSS sobre el `transform`. `transform-origin`
> en unidades de usuario depende de `transform-box` y del desplazamiento del
> `viewBox`, y la aguja tiene que rotar alrededor del centro exacto. Con el
> atributo `rotate(a cx cy)` no hay ambigüedad.

**Sin latencia no se marca rojo.** Si el backend no manda `latencia_ms` el enlace
está verificado pero no medido, así que el cono y la aguja quedan en blanco y el
número dice «sin medir». Marcarlo en rojo sería mentir sobre un dato que no
tenemos.

Para cambiar el corte hay que tocar `DIAL.corte`; las etiquetas no se recalculan
solas, así que conviene elegir un valor que ya esté en `MARCAS`.

### Aclaración de nombres coincidentes

En el modo `mismo_ssid` el punto de acceso repite el nombre del router, así que
*Router* y *Punto de acceso* muestran la misma cadena. No es un error, pero
parecía uno. Se añadió una nota que lo explica y recuerda que la banda y el
BSSID son los datos que sí distinguen uno de otro.

---

# La API: qué faltaba y cómo quedó

El indicador de Internet necesita `salud.latencia_ms`, y las cuatro fichas de
Punto de acceso necesitan `ap_calidad`. **Los dos faltaban en el backend**; ya
están implementados en `web/backend/main.go` y desplegados en la placa.

## Latencia

`salud.latencia_ms` es la media de **tres** pings (200 ms de separación) al salto
que da salida a Internet. La muestra alimenta de una sola vez la latencia, el
jitter y el porcentaje de pérdida, así que no se suma un segundo ping al costo de
`/api/status`. Solo corre cuando `salud.internet` es `true`: sin salida no hay
nada que medir y no se alarga la respuesta.

```go
// -1 cuando no hay respuesta, para que el frontend muestre "—" y no un cero
// que se lee como "0 ms".
salud["latencia_ms"] = ms
```

Se implementó una muestra de tres paquetes en vez del ping único que se había
propuesto al principio, porque el jitter y la pérdida salen de ahí y las fichas
los piden.

## `ap_calidad`

Regla del dato no medible: `null` o lista vacía, **nunca** un cero, porque "0" se
lee como "no se está usando nada" cuando en realidad no se pudo medir.

| Campo | De dónde sale en la placa |
| --- | --- |
| `velocidad.bajada` / `subida` | `iw dev $ifSubida link` (`rx bitrate` / `tx bitrate`). Es la **tasa negociada** del enlace al router, no el caudal real que atraviesa el repetidor. |
| `velocidad.jitter_ms` / `estabilidad.jitter_ms` | `mdev` de la misma muestra de pings. |
| `estabilidad.rssi` | `signal:` de `iw dev $ifSubida link`. |
| `estabilidad.rssi` | `uplink` de `iw dev $ifSubida link`. Es el que se muestra como cifra grande de la tarjeta Estabilidad: siempre se puede medir. |
| `estabilidad.snr` | **`null`**: no hay contador de bytes ni de ruido con el que calcularlo. Va como fila con «No medible», no como guion suelto ni como cero. |
| `estabilidad.perdida_pct` | Línea de resumen de la misma muestra. |
| `capacidad.clientes` | `len(clientes)`. |
| `capacidad.max` | `max_num_sta` de `hostapd.conf`; 2007 si no está (el tope por defecto de hostapd). |
| `capacidad.por_usuario_mbps` | `bajada / clientes`. |
| `consumo.gb_h`, `actividad[]`, `dispositivos[]` | **Vacíos a propósito.** Ver abajo. |

### El consumo no se mide, y esa es la decisión

No hay contador de bytes por equipo en la placa. Un contador por IP (`iptables` /
`nftables` con `COUNT` en `FORWARD`) daría el total por dispositivo, pero exigiría
guardar el valor anterior con su timestamp para derivar GB/hora, y sobre todo
**no distinguiría qué es cada tráfico**: separar "Netflix HD" de "videollamada" o
"navegación" necesita inspección de paquetes (nDPI, QoS con categorías) que la
placa no tiene y que no se va a agregar.

Consecuencia asumida: las listas por tipo de actividad y por equipo salen
vacías y la tarjeta muestra "—" y "Sin datos". Preferible a cuatro números con
uno inventado. El mismo razonamiento aplica a `snr`: va en `null`, no en 0.

### Verificación en la placa

Con la sesión iniciada, `curl -b <cookie> http://<ip-uplink>:8080/api/status`
devuelve `ap_calidad` poblado y `salud.latencia_ms` con un número real. Además
se ejecutó el JS de producción (`web/frontend/index.html`) contra la API real de
la placa en un `vm` de Node: las cuatro fichas se pintan, la aguja del dial
coincide con el número escrito y el detalle de clientes cuadra con la API.

## `diagnostico`: la web como puerta de entrada

La avería de fondo: cuando la placa no logra asociarse al router, **pierde
la IP del uplink** (se la da el router por DHCP). La laptop, que está
en la red de casa, ya no la alcanza. Lo único que sigue respondiendo es la red
del punto de acceso, o sea que sin uplink la web se ve entrando por
`10.42.0.1:8080`. Por eso el panel tiene que decir por dónde entrar antes de
explicar nada más, y por eso la pantalla de acceso lleva una pista fija con esa
dirección: es lo primero que se ve, y es justo cuando no se sabe por dónde.

Lo decide el backend (`diagnostico()` en `main.go`), no el navegador. Si el JS
calculara el motivo habría dos verdades que se contradicen en cuanto una cambia.
El mock `taller-web/servidor.mjs` lo refleja con el mismo orden de casos, y en
el escenario `sin-subida` se ve el caso límite: **solo** aparece `10.42.0.1`,
porque es la única dirección por la que la web responde de verdad.

| `motivo` | Cuándo | Idea |
| --- | --- | --- |
| `ap_caido` | No hay proceso `hostapd` | No hay red propia: no hay forma de entrar. Se reinicia solo cada 15 s. |
| `sin_asociacion` | Sin SSID en la interfaz de subida | La placa está bien, el router no se ve. |
| `sin_internet` | Asociada, con IP, sin salida | Lo sospechoso es el cable del router, no la placa. |
| `servicio_detenido` | `systemctl is-active` dice `inactive`, `failed` o `not-found` | La web y el AP siguen, pero nadie reconecta el uplink si se cae. No entra con `activating`: eso es un reinicio en curso, no una avería. |
| `sin_dns` | Hay salida, sin socket en `:53` | El fallo del hallazgo 12: equipos con IP que no abren páginas. |
| `ok` | Todo en verde | Se dice igual por dónde entrar, que es lo que se busca al abrir la web. |

El orden importa: si no hay salida a Internet, da igual que el DNS también
falle, y al revés tampoco. `direcciones[]` solo lista direcciones por las que el
servidor responde **en ese instante**, por eso cambia con el estado del enlace.

Igual que en `ap_calidad`, si no se puede afirmar la causa se dice el síntoma y se
ofrecen las comprobaciones en orden, en vez de inventar un diagnóstico.

### Cómo se probó sin romper la sesión

`/tmp/opencode/tf-esc.mjs` corre el JS de producción en un `vm` de Node con un
`/api/status` interceptado. El bloque `diagnostico` **no se reescribe a mano en
el mock**: se genera con la función Go real (`go test -run TestDiagFixtures`) y
se inyecta, así que lo que se ve pintado es literalmente lo que pondría la placa.
Cubierto: `sin-subida`, `sin-internet`, `sin-dns`, `ap-caido` y `normal`.

El caso sin uplink **no** se probó en vivo cortando la wifi por SSH: eso deja sin
red la sesión que lo está cortando, que es justamente el problema que se quiere
diagnosticar. Para esa prueba hace falta el cable serie.

## Criterio del velocímetro

Implementado en `nivelNet()` del frontend. La aguja y el color dependen solo de
la latencia y de los booleanos de `salud`:

| Condición | Aguja | Color |
| --- | --- | --- |
| Sin conexión con el router | tope derecho, `—` | rojo |
| Sin salida a Internet | tope derecho, `—` | rojo |
| DNS caído (hallazgo 12) | tope, 100 ms | rojo |
| Latencia ≥ 100 ms | tope derecho | rojo |
| Latencia 60–99 ms | 66–100 % del arco | rojo |
| Latencia < 60 ms | 0–66 % del arco | blanco |
| El backend no manda `latencia_ms` | 0 ms, «sin medir» | blanco |

Las dos últimas filas son el comportamiento de respaldo: sin el campo de latencia
el panel no se rompe y avisa que la latencia no fue medida, en blanco y no en
rojo.

El texto distingue el tope real de un valor alto: por encima de 100 ms la aguja
está clavada y la descripción lo dice, para que «la aguja al tope» no se confunda
con «la aguja marca 100».

## Por qué el DNS pesa

El hallazgo 12 fue exactamente eso: enlace perfecto, NAT con contadores
contables, DHCP entregando direcciones, y **cero** salida útil porque
dnsmasq corría con `port=0`. La página se veía con el indicador en verde y no
cargaba nada.

Un indicador que solo mirara el ping habría dejado la aguja en la zona blanca en
ese escenario, que es la misma mentira que la web ya cometió una vez. Por eso el
DNS pesa: `salud.dns === false` clava la aguja en la zona roja aunque el ping
responda.

`salud.dns` ya consulta el socket (`ss -lun | grep ':53 '`) y no al proceso, así
que el dato es confiable.

## La misma mentira, otra vez: el reloj

La avería real se probó vaciando `redes.conf` y reiniciando el servicio, para
que la placa no tuviera a qué asociarse. Es la forma de reproducirla sin RSSI
bajo: no es que el router esté lejos, es que directamente no hay red a la que
unirse. El resultado fue el que se buscaba — la web respondió `HTTP 200` en
`10.42.0.1:8080` y `diagnostico.motivo = sin_asociacion` — pero llevó un
descubrimiento de paso.

El reloj del sistema salió **«Incorrecto — Sin sincronizar (difiere en menos de
1 min)»**. El reloj estaba perfecto. Lo que pasaba es que la comprobación pide
una cabecera `Date` a `http://1.1.1.1` para tener contra qué comparar, y sin
uplink no hay referencia, así que devolvía `false` a secas. Un aviso que se
contradecía solo, accusing al reloj de algo que no era culpa suya, y metido en
la lista de incidencias **justo en la página que sirve para averiguar la
avería**.

Es la misma trampa que el hallazgo 12, con otro disfraz: un indicador que no
distingue «está mal» de «no lo pude mirar». La corrección es la misma regla que
gobierna `ap_calidad` y `consumo`: no comprobable no es falso. Ahora
`salud.reloj_estado` es `ok` / `desfasado` / `sin_referencia` y `reloj_ok` es
`true` / `false` / `null`. El frontend pinta un badge neutro «No comprobado»,
explica que no se pudo comprobar sin Internet y no lo cuenta como incidencia.

Vale como regla general para este panel: **antes de declarar un fallo, preguntar
si la comprobación se pudo hacer**. Casi todos los indicadores de la web
dependen de algo que puede no estar disponible — el DNS, la latencia, la
referencia de hora — y cada vez que eso pasó, un null terminó rotulado a rojo.

## La estructura de Estado es la jerarquía de información

Este es el cambio de fondo, por encima del color. El orden en que se
presentan los datos **es** la decisión de diseño: en el arquetipo de referencia
la pantalla no es una lista de datos, es una jerarquía con una fila de resumen
arriba y el detalle debajo. Se aplicó lo mismo, pero con el orden elegido por
frecuencia de fallo real de un repetidor, no por lo que ocupa más espacio:

| # | Ficha | Por qué está en ese puesto |
| --- | --- | --- |
| 1 | **Latencia** a Internet | Es lo que el usuario quiere saber. |
| 2 | **Señal del router** (dBm) | Causa nº 1 de que un repetidor vaya lento. Un −62 solo no dice nada sin veredicto al lado. |
| 3 | **Clientes** conectados | Lo único que cambia de un minuto a otro. |
| 4 | **Estado general** | El contador de lo que hay que atender. |

Debajo, dos columnas: el héroe (cono + velocímetro) al 2fr y un panel
**«Requiere atención»** al 1fr. Y debajo de eso, ya sin prioridad, los datos
crudos: conexión al router, tabla completa de comprobaciones, AP, placa.

### Siete filas en verde son ruido

La tabla de comprobaciones era el tercer bloque de la página: siete filas, y en
el caso normal, siete «Correcto». Eso informa que todo está bien siete veces y
compite por la atención con la única fila que importa cuando algo falla. Ahora:

- El **panel lateral solo lista lo que falla**, con su detalle. Sin nada que
  mostrar, dice que no hay nada que atender y termina.
- La tabla completa queda como **«Detalle de comprobaciones»**, al final, para
  cuando hay que auditar.
- La cuarta ficha cuenta las incidencias en vez de decir `7/7`.

### Una sola fuente para las tres cosas

`comprobaciones()`, `incidencias()` y `pintaFichas()` salen de la misma lista.
Antes cada bloque armaba su propia cuenta, y el resultado era que el panel podía
decir «Sin novedad» mientras el velocímetro mostraba 364 ms y la señal −84 dBm:
los dos veredictos que se pusieron arriba no participaban en el total. Ahora la
cuarta ficha, el encabezado del panel y las filas del panel son literalmente la
misma lista, así que no pueden contradecirse.

## Los gráficos van dentro de la ficha que explican

El velocímetro y el cono de Internet no están en una tarjeta aparte debajo de
las fichas: están **dentro**, a la derecha del número al que corresponden.

```
┌─ Latencia ──────────┐  ┌─ Señal del router ────┐
│  40 ms              │  │  -62 dBm              │
│  Correcta, por      │  │  ▓▓▓▓▓▓░░░░           │
│  debajo de 60 ms    │  │  Aceptable · ARRIS-72F│
│           ╭───╮  ◀──┼─▶│            ) )   ◀───┼─▶ cono
│           ╰─┬─╯     │  │            (          │
│             ▼       │  │             •         │
│          0–100 ms   │  │                       │
└─────────────────────┘  └───────────────────────┘
```

Funciona porque el número exacto ya está escrito al lado: la aguja deja de ser
la única forma de leer el valor. Por eso el dial puede ser pequeño. Las cifras
de las marcas van a 15 unidades de vista (≈8 px reales con el dial a 104 px de
ancho), a un radio de `r+21` para que no se metan en los ticks: la primera
versión las tenía a 9 unidades y caían a 4,7 px, ilegibles. El rango completo
también está en el pie `0–100 ms`.

### La aguja se lee del número, no de la API

`agujaDesdeLectura()` no recibe el valor de la API: lee el texto de `#tLatV` y de
ahí deduce el ángulo, así que el dial y el número no pueden contradecirse. Los
dos casos sin número se distinguen por el texto porque no significan lo mismo:

| Texto en `#tLatV` | Agujas | Por qué |
| --- | --- | --- |
| `40` | al valor | Es una medida. |
| `sin medir` | al origen, en blanco | El enlace está verificado; falta la medida. No es un fallo. |
| `—` | al tope, en rojo | No hay salida a Internet. |

### El cono ahora mide la señal, no la conexión

Está en la ficha de señal, así que su color lo decide la señal: blanco si el
enlace aguanta, ámbar si está débil, rojo si no alcanza. Antes lo gobernaba
`#panelNet`, que ya no lo contiene.

### Anchos, calculados y no medidos a ojo

`sin medir` a 25 px ocupa 112 px. La columna de texto depende del viewport, así
que se calculó por rango y de ahí salieron los cortes:

| Rango | Columnas | Ancho del texto | Margen |
| --- | --- | --- | --- |
| < 640 px | 1 | 174–452 px | sobra |
| 640–1399 px | 2 | 142–384 px | sobra |
| ≥ 1400 px | 4 | 150–303 px | 38 px o más |

Con el corte de una columna en 560 px, a 560 exactos la columna quedaba en
104 px y `sin medir` se cortaba. Por eso 640.

## Dos bugs que aparecieron al probar

1. **`f` se usaba antes de su `const`.** En `estado()`, la llamada a
   `pintaFichas()` precedía a `const f=comprobaciones(...)`. En el navegador eso
   es un `ReferenceError` por zona muerta temporal: `estado()` abortaba en la
   primera llamada y la página se quedaba con guiones. El arnés no lo veía
   porque llamaba a las funciones de pintado directamente, sin pasar por
   `estado()`.
2. **`mueveAguja(ms, dentro)` pasaba una función como si fuera un booleano.**
   `dentro` es una declaración de función, siempre verdadera, así que la aguja
   siempre saltaba y el `requestAnimationFrame` era código muerto. El flag
   correcto es «primera carga»: en el primer pintado se coloca de golpe,
   después se desliza.

La lección del primero cambió el arnés: hay que probar **el punto de entrada**,
no solo las unidades. `tf2.mjs` ahora llama a `estado()` contra la API del mock,
con `requestAnimationFrame` encolado como en el navegador, y comprueba que el
ángulo de la aguja corresponde al número escrito.

## Verificación

Se ejecutó la lógica real del `index.html` en un `vm` de Node contra la API del
mock, escenario por escenario, leyendo el DOM resultante. No es una inspección
visual: se comprobó el texto y la clase de cada ficha.

Sobre el dial y el cono, no hay navegador en la máquina, así que la comprobación fue por geometría y por
muestreo de píxeles sobre el SVG renderizado con `rsvg-convert`, no a ojo.

**Geometría del dial** (extraída del `index.html` real y ejecutada en Node):

- 17 marcas menores, 6 grandes y 6 etiquetas — las esperadas.
- El fin de la zona blanca coincide exactamente con el arranque de la roja:
  `(160.25, 73.05)`. Se usa `stroke-linecap:butt` justamente para eso; con
  `round` el remate de cada zona se metía ~4,5 px en la otra y el corte de 60 ms
  quedaba desplazado.
- La zona blanca arranca en −120° y la roja termina en +120°: los 240° completos.
- El corte cae en `angMs(60) = 65.9°`, que es la posición de la etiqueta 60.
- Las 6 etiquetas y el arco completo (contando el trazo de 9 px) caen dentro
  del `viewBox` de 200 × 160.

**Píxeles** sobre el render del dial:

| Muestra | Color leído | Esperado |
| --- | --- | --- |
| Arco a −90°, 0° y +30° | blanco | blanco |
| Arco a +80° y a +115° | rojo | rojo |
| Aguja a 25 y a 45 del pivote, 36 ms | blanco | blanco |
| Aguja a 25 y a 45 del pivote, 334 ms | rojo | rojo |
| Pivote central | `#27272e` | oscuro |

A +120° exacto el muestreo da oscuro: es el extremo del arco, y con `butt` el
trazo termina ahí, así que el píxel cae en el borde. A 3 px hacia adentro ya sale
rojo.

**Píxeles** del cono: se escaneó la columna del centro del render y se vieron los
tramos de trazo, en vez de adivinar los puntos de muestreo.

| Tramo | Distancia al ápice | Correspondía a |
| --- | --- | --- |
| y 25,9–32,0 | 61,0 | raya 1 |
| y 41,9–48,0 | 45,0 | raya 2 |
| y 57,9–64,0 | 29,0 | raya 3 |
| y 73,9–80,0 | 13,0 | raya 4 |
| y 84,6–95,2 | 0,1 | punto |

Los cuatro radios pedidos, en orden, más el punto. En el color rojo se
comprobó el punto; el color lo fija `.net.mal .cono .cono-rayo`.

La primera versión tenía dos arcos y un punto, y con la comprobación por puntos
fijos se leían mal dos de los tres: se muestreaba la altura de la cuerda del
arco, no la del arco. El barrido de la columna es lo que dejó ver las cuatro.

**Recorrido de la aguja** con los valores reales medidos en la placa:

| Caso | ms | Ángulo | Zona |
| --- | --- | --- | --- |
| Repetidor 5 GHz | 36 | 24,0° | blanca |
| Último blanco | 59 | 64,3° | blanca |
| Primer rojo | 60 | 65,9° | roja |
| Repetidor 2,4 GHz | 114 | tope | roja |
| Muy malo | 334 | tope | roja |

Sobre la aguja, el cono y el dial dentro de las fichas, la comprobación fue por
muestreo de píxeles sobre el SVG renderizado con `rsvg-convert`: la punta de la
aguja cayó a −151,6° medidos contra los −150° esperados, y ningún gráfico toca
el borde de su `viewBox`.

Falta la comprobación visual en un navegador real: el peso de los números, el
hueco entre el dial y el texto de la ficha, y la curva de las rayas del cono a
110 px. Eso hay que mirarlo en el celular.

## Deuda conocida

**Resuelta — doble unidad de la frecuencia.** El frontend sumaba ` MHz` a una
frecuencia que el backend ya manda con unidad (`"2437 MHz"`), así que en la
placa renderizaba `canal 6 · 2437 MHz MHz`. Con el mock no se notaba porque ahí
la frecuencia llega sin unidad. Ahora la fila compone `canal X` y la frecuencia
tal cual la manda el backend, sin duplicar la unidad.

**Resuelta — `rango_dhcp` y `subnet` mal formados.** El backend mandaba
`subnet: "10.42.0.0.x"` y `rango_dhcp: "10 - 254"`, y el frontend les agregaba
`.0.x` encima, de modo que el detalle de comprobaciones llegaba a decir
«entrega direcciones en 10.42.0.0.x.0.x». Ahora el backend manda
`"10.42.0.0/24"` y `"10.42.0.10 - 10.42.0.254"`, y el frontend los muestra tal
cual. El mock se ajustó igual, para que siga siendo copia fiel.

---

### Redes del router (alta, baja y escaneo)

La versión de julio (`~/Descargas/Repetidor/main.go`) tenía esta funcionalidad:
`GET/POST /api/networks` y `DELETE /api/networks/{ssid}`. Se perdió en la reescritura
y quedó `/api/redes` de solo lectura, obligando a editar `redes.conf` a mano.

Lo que se recuperó y lo que **no** se recuperó:

| Lo que sí | Lo que no (y por qué) |
| --- | --- |
| `POST /api/redes` — agregar o reemplazar clave si el SSID ya estaba | Devolver la clave en el `GET`. La versión de julio la devolvía en claro sin autenticación. Aquí `clave: "oculta"` y el backend exige autenticación. |
| `POST /api/redes/borrar?indice=N` — borra exactamente la fila que se pulsó | Borrar por SSID. El archivo admite duplicados; por SSID borraría todas las que se llamen igual. |
| `GET /api/escanear` — lista redes visibles, canal y señal, con la en uso primera | Escanear desde la interfaz AP (`wlan0`). Está en modo AP y `iw scan` falla o rompe el AP. Se escanea desde la de subida (`wlx000c43af05e7`), que es la que está en modo estación. Puede dar un parpadeo en la conexión mientras escanea, por eso es opcional en la UI. |
| BSSID opcional, validado (`aa:bb:cc:dd:ee:ff`) | — |
| Respaldo `redes.conf.bak-<sello>` (5 últimos) y escritura atómica `.tmp` + `rename` | — |

**Validación estricta** (copiada del backend y replicada en el mock para no ensayar casos que la placa rechaza):

| Campo | Regla |
| --- | --- |
| SSID | 1–32 caracteres, sin `"` `\` `|` ni saltos de línea |
| Clave | 8–63, sin `"` `\` ni saltos (el `|` ya rompe el formato) |
| BSSID | opcional; solo `aa:bb:cc:dd:ee:ff` minúsculas |

El formato del archivo es `SSID|CLAVE|BSSID` (BSSID opcional). Se rechazan los caracteres que podrían romper `wpa_supplicant.conf`, donde la clave se escribe como `psk="CLAVE"`. Una comilla cerraría la cadena y un salto de línea inyectaría un bloque `network={}` falso, o sea que la placa se asociaría a una red que nadie pidió.

**Al guardar:** se reinicia `orangepi-repeter` en segundo plano y se responde `{"status":"aplicando"}`. El frontend sondea `/api/status`. El reinicio reasocia el uplink, así que **la salida a Internet se corta unos segundos**, pero el AP y la web no se caen: `conectar-wifi.sh` solo toca la interfaz de subida y su `wpa_supplicant`, nunca `wlan0` ni `hostapd`.

**Corrección de los pasos del diagnóstico (`sin_asociacion`):** antes apuntaban a "Modo y banda" y a "Punto de acceso", que solo configuran el AP, no las redes del router. Ahora apuntan a la sección **Sistema → Redes del router** y a **Sistema → Mantenimiento → Reiniciar**.
