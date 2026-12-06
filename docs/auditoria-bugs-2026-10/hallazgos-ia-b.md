# Hallazgos IA B — Auditoría de bugs (Orange Pi Zero 3)

Fecha: 2026-10-23.
Estado del archivo: ENTREGA INICIAL (solo IA B escribe aquí).
Modo: solo lectura en la placa; sin tocar servicios, configs ni despliegues.

## Alcance cubierto

- Backend Go completo: web/backend/main.go, internal/auth/auth.go,
  internal/config/config.go (+ config_test.go), internal/service/service.go,
  internal/handlers/{handlers,redes,terminal,auth}.go, internal/models/models.go.
- Scripts: scripts/conectar-wifi.sh, scripts/iniciar-hotspot.sh,
  scripts/aic-udev.rules, scripts/systemd-network/*.network, web/desplegar.sh.
- Frontend: web/frontend/{app,api,ui,redes,network}.js (dial.js solo revisado
  de pasada).
- Unidades systemd: sin copias .service en el repo; semántica documentada
  (N1–N4, oneshot con dos ExecStart, oneshot webui) en docs/00, docs/04,
  docs/05 y E-018/E-030 de la auditoría previa.
- Seguridad: whitelist de la consola, hashing de clave, cookie, límite de
  login, exposición de secretos por API, rutas con/sin auth.

## Graphify usado

Antes de leer código crudo se corrieron graphify query sobre
graphify-out/graph.json (631 nodos) para localizar:

- arquitectura backend: main, rutas, auth, sesiones, cookie, EscribirKV,
  GuardarRedes, limpiarBackups, frontend esperar/guardarRed/api;
- escritura de configs: EscribirKV, EscribirModo, EscribirIndep, LeerKV;
- frontend: esperar(), estados de aplicando, manejo de errores de API;
- hipótesis dirigidas: PostIndep sin restart, EscribirKV 0644, InfoAP
  grep wpa, modo.conf sourced.

No se usó serie (opi.sh); eso queda para la IA A.

---

## IA-B-01 · ap.seguridad filtra wpa_passphrase del AP en /api/status · CRITICA · Confirmado

- Componente: web/backend/internal/service/service.go:243-245 (InfoAP).
- Evidencia (código):
  - iniciar-hotspot.sh:153-154 escribe en hostapd.conf `wpa=2` y
    `wpa_passphrase=$AP_PASS`.
  - service.go:243: `Run("cat .../hostapd.conf | grep wpa | cut -d= -f2", 5)`.
  - `grep wpa` matchea todas las lineas que contienen "wpa": `wpa=2`,
    `wpa_passphrase=<clave>`, `wpa_key_mgmt=WPA-PSK`, etc.
  - `cut -d= -f2` devuelve el valor de cada una, multi-linea; se concatena
    como `"WPA" + v + "/PSK"` y se sirve en `ap.seguridad` dentro del JSON
    de GET /api/status (protegido por sesion).
- Impacto: cualquier sesion autenticada (o XSS que robe la cookie) obtiene la
  clave WPA del punto de acceso en claro dentro de ap.seguridad. Tambien
  contamina el campo con basura multi-linea (la UI puede mostrar texto
  corrupto).
- Causa probable: el grep fue pensado para `wpa=` y no contemplo los
  prefijos `wpa_*` que hostapd tambien usa.
- Correccion recomendada (sin aplicar): extraer solo la linea exacta
  `^wpa=` (grep -E '^wpa=' ... | cut -d= -f2), o mejor aun leer el archivo
  con el parser KV del backend y devolver solo wpa/wpa_key_mgmt sin tocar
  wpa_passphrase.
- Comprobacion serie (IA A): con sesion, GET /api/status y mirar
  jq '.ap.seguridad' (o el objeto ap); confirmar si el valor contiene
  fragmentos de la passphrase o solo "WPA2/PSK".

## IA-B-02 · Command injection en modo.conf via source de bash al guardar red/indep · ALTA · Confirmado (vector de código; explotación no ejecutada)

- Componentes:
  - web/backend/internal/handlers/handlers.go:132-196 (PostIndep).
  - web/backend/internal/config/config.go:124-142 (EscribirKV).
  - scripts/conectar-wifi.sh:24 y scripts/iniciar-hotspot.sh:37:
    `. "$MODOCFG"` (source como shell root).
- Evidencia (codigo):
  - PostIndep valida in.Pass contra comillas, backslash, saltos de linea y
    tabulador (handlers.go:154) pero NO contra `$`, backticks, `;`, `&`, etc.
  - Escribe `ap_pass_indep="<valor>"` en modo.conf (handlers.go:194) y
    EscribirKV escribe valores entre comillas dobles (config.go:133).
  - En bash, `"$(comando)"` o `` "`comando`" `` SI se expande dentro de
    comillas dobles al hacer source del archivo.
  - conectar-wifi.sh e iniciar-hotspot.sh sourcean modo.conf al arrancar
    (cada reboot y cada systemctl restart orangepi-repeter).
- Impacto: un usuario autenticado puede guardar una clave o SSID con `$(...)`
  que, en el proximo arranque del servicio N2/N3, se ejecuta como root en la
  placa. Es RCE autenticado con persistencia en el archivo de configuracion.
- Causa probable: validacion de caracteres pensada para el formato key=value
  y hostapd, sin considerar que el mismo archivo es bash para los scripts de
  arranque.
- Correccion recomendada (sin aplicar):
  1. Sanitizar en PostIndep/PostModo con allowlist estricta (p. ej. solo
     [A-Za-z0-9 ._,-] para pass/ssid, o rechazar `$`, backticks, `;`, `&`,
     `|`, `(`, `)`, `<`, `>`, `!`, `{`, `}`).
  2. Dejar de sourcear modo.conf en los scripts: parsear solo las claves
     conocidas con un lector tipo KV en bash (sin eval/source), o migrar a
     un formato que no sea shell.
- Comprobacion serie (IA A): no probar la inyeccion en la placa (destructivo).
  Verificar solo que los scripts siguen confirmando el source
  (grep -n 'source' o lineas con `. "$MODOCFG"`), y pedir autorizacion
  explicita al usuario antes de cualquier prueba de inyeccion.

## IA-B-03 · EscribirKV reescribe modo.conf con permisos 0644 (mundo legible) · ALTA · Confirmado

- Componente: web/backend/internal/config/config.go:137-141.
- Evidencia (codigo):
  - os.WriteFile(tmp, ..., 0644) seguido de os.Rename.
  - modo.conf incluye ap_pass_indep (clave del AP en modo independiente).
  - E-032 de la auditoria previa aplico chmod 600 manualmente en la placa,
    pero cualquier guardado posterior desde la web vuelve a 0644 porque el
    backend no conserva el modo del archivo original.
  - PostIndep ademas escribe modo.conf con os.WriteFile(..., 0644) directo
    (handlers.go:194), saltandose EscribirKV.
- Impacto: regresion de permisos tras cada guardado; cualquier usuario local
  sin privilegios puede leer la clave del AP independiente y el resto de la
  configuracion.
- Causa probable: umask/permisos fijos al implementar la escritura atomica,
  sin copiar el modo del destino.
- Correccion recomendada (sin aplicar): en EscribirKV, tras crear el tmp,
  aplicar os.Chmod(tmp, 0600) (o leer el modo del archivo existente con
  os.Stat y reutilizarlo). Igual en el WriteFile directo de PostIndep, o
  eliminar ese WriteFile y usar siempre EscribirKV.
- Comprobacion serie (IA A): tras un guardado de modo desde la web (con
  autorizacion del usuario):
  `stat -c '%a %n' /opt/orangepi-repeter/configs/modo.conf` — debe ser 600,
  no 644.

## IA-B-04 · iniciar-hotspot.sh regenera hostapd.conf con permisos por defecto (0644) en cada arranque · ALTA · Confirmado

- Componente: scripts/iniciar-hotspot.sh:141-157.
- Evidencia (codigo): el bloque `{ echo ...; } > "$CONF/hostapd.conf"` no
  fija umask ni hace chmod posterior; el umask heredado del servicio
  (tipicamente 022) produce un archivo 0644 que contiene
  `wpa_passphrase=$AP_PASS`.
- Impacto: el chmod 600 hecho a mano (E-032) se pierde en cada
  `systemctl restart orangepi-repeter` o reboot; la clave del AP queda
  legible por todos los usuarios locales el resto del tiempo.
- Causa probable: misma clase de oversight que IA-B-03; el fix manual de la
  auditoria previa no se movio al script que regenera el archivo.
- Correccion recomendada (sin aplicar): umask 077 al inicio del script, o
  `chmod 600 "$CONF/hostapd.conf"` inmediatamente despues de escribirlo.
  Alternativa: generar a hostapd.conf.tmp con chmod y renombrar.
- Comprobacion serie (IA A): tras el proximo reinicio natural del servicio:
  `stat -c '%a %n' /opt/orangepi-repeter/configs/hostapd.conf` — debe ser
  600.

## IA-B-05 · /tmp/wpa_supplicant.conf se recrea con permisos por defecto en cada arranque · ALTA · Confirmado (en código; estado vivo ya medido en E-031)

- Componente: scripts/conectar-wifi.sh:62-77.
- Evidencia (codigo):
  - `echo "" > /tmp/wpa_supplicant.conf` y luego >> de bloques network= con
    `psk="<clave del router>"`.
  - No hay umask ni chmod en el script; el archivo nace con el umask del
    proceso (022 -> 0644) cada vez que /tmp se limpia o el script corre tras
    un reboot.
  - E-031 (auditoria previa) midio 600 en la placa, pero eso fue un estado
    puntual: el script no lo garantiza.
- Impacto: entre el arranque y cualquier chmod posterior manual, las claves
  PSK de las redes del router son legibles por usuarios locales.
- Causa probable: /tmp se considera temporal y no se le aplico la misma
  disciplina de permisos que a redes.conf.
- Correccion recomendada (sin aplicar): umask 077 antes de crear el archivo,
  o crear con `install -m 600 /dev/null /tmp/wpa_supplicant.conf` y luego
  escribir, o usar mktemp con modo explicito.
- Comprobacion serie (IA A): tras un reinicio del servicio con autorizacion:
  `stat -c '%a %n' /tmp/wpa_supplicant.conf` — ideal 600.

## IA-B-06 · PostIndep no reinicia el servicio; cambios de red independiente no se aplican hasta un reinicio manual · ALTA · Confirmado

- Componente: web/backend/internal/handlers/handlers.go:132-196 +
  web/frontend/network.js:382-398.
- Evidencia (codigo):
  - PostModo y PostRedes/DelRedes lanzan
    `go Run("systemctl restart orangepi-repeter", 180)` tras guardar.
  - PostIndep escribe independiente.conf y modo.conf y responde
    {"status":"guardado","aplicar":"hace falta aplicar..."} SIN reiniciar
    ningun servicio (handlers.go:181-196).
  - El frontend, al aplicar modo ssid_indep, primero llama POST /api/modo-indep
    y luego POST /api/modo (network.js:392-394). Si el modo y la banda ya
    eran ssid_indep/5g, PostModo responde sin_cambios (handlers.go:103-105)
    y TAMPOCO reinicia.
  - Resultado: el usuario guarda un nuevo SSID/clave de la red independiente,
    la UI muestra "Aplicando...", pero hostapd sigue con la configuracion
    vieja hasta que alguien pulse "Reiniciar servicio" o rebootee la placa.
- Impacto: el panel miente sobre el estado aplicado; los clientes no ven la
  red nueva y el usuario no tiene forma obvia de forzar la aplicacion desde
  el propio flujo de guardado.
- Causa probable: PostIndep se anadio como guardado de credenciales y se
  asumio que el flujo de PostModo cubriria el reinicio; no se contemplo el
  caso "mismo modo, solo cambian ssid/pass".
- Correccion recomendada (sin aplicar): que PostIndep lance el mismo
  `go Run("systemctl restart orangepi-repeter", 180)` que PostModo, o que
  el frontend, si POST /api/modo devuelve sin_cambios tras un modo-indep con
  cambios, llame a POST /api/reiniciar.
- Comprobacion serie (IA A): con autorizacion del usuario, cambiar solo el
  SSID de la red independiente y comprobar con iw dev wlan0 info /
  hostapd.conf si el SSID cambio sin reinicio a mano. Si no cambia, el bug
  queda confirmado en vivo.

## IA-B-07 · IfSubida() se inyecta en comandos shell sin sanitizar · MEDIA · Probable

- Componentes: config.go:56-58, service.go (InfoIf, Estaciones),
  handlers/redes.go:124-128,228,295, handlers/terminal.go:143.
- Evidencia (codigo):
  - DetectarSubida (config.go:32-42) devuelve uplinkIf tal cual si no esta
    vacio, sin validar caracteres ni existencia.
  - IfSubida() se usa concatenada en sh -c: InfoIf hace
    `ip -4 addr show dev %s`, `cat /sys/class/net/%s/address`,
    `iw dev %s link`, etc. GetRedes, GetEscanea, BssidActual y PostComando
    (subida_link/subida_info) hacen lo mismo.
  - uplink_if solo se puede escribir editando modo.conf a mano (la web no lo
    expone; OrdenModo no lo incluye), pero el backend corre como root y
    cualquier valor con metacaracteres llegaria al shell.
- Impacto: si modo.conf uplink_if contiene `;` o `$(...)`, multiples
  endpoints de la API ejecutan comandos arbitrarios como root. Requiere
  escritura previa a modo.conf (root o bug anterior tipo IA-B-02), por eso
  es "Probable" y no "Confirmado" como explotacion.
- Causa probable: DetectarSubida/IfSubida tratan el valor como nombre de
  interfaz seguro sin allowlist.
- Correccion recomendada (sin aplicar): validar en IfSubida/DetectarSubida
  que el nombre cumpla `^[A-Za-z0-9._-]{1,15}$` (o que este en
  CandidatosSubida + ExisteInterfaz) antes de devolverlo; rechazar lo demas
  y caer a la deteccion por candidatos.
- Comprobacion serie (IA A): `grep -n 'uplink_if' /opt/orangepi-repeter/configs/modo.conf`
  (solo presencia/ausencia, sin imprimir valor si es sensible) y
  `stat -c '%a %n'` del archivo. No inyectar valores maliciosos.

## IA-B-08 · Restarts concurrentes de orangepi-repeter sin lock ni debounce · MEDIA · Confirmado (codigo)

- Componentes: handlers.go:127-129 (PostModo), redes.go:194-196 y 222-224
  (PostRedes/DelRedes), terminal.go:193 (PostReiniciar).
- Evidencia (codigo): cada endpoint lanza un goroutine
  `systemctl restart orangepi-repeter` sin flock, sin debounce y sin
  cancelar reinicios previos. Clicks rapidos (o el doble click natural de
  "guardar red" + "esperar" + retry del usuario) generan N restarts
  encadenados; el servicio oneshot vuelve a correr N2+N3 cada vez, con
  pkill de hostapd/wpa entremedio.
- Impacto: el AP se cae repetidamente (15-30 s cada vez); wpa_supplicant y
  hostapd pelean por las interfaces; en el peor caso el cgroup queda en un
  estado transitorio prolongado. No es RCE, pero degrada disponibilidad.
- Causa probable: diseno "fire and forget" pensado para un unico click del
  usuario.
- Correccion recomendada (sin aplicar): un lock global (flock sobre un
  archivo en /run) + debounce (ignorar restart si hubo uno en los ultimos
  ~30 s), o serializar via un canal worker unico en el backend.
- Comprobacion serie (IA A): observar `journalctl -u orangepi-repeter -f`
  mientras la IA A (o el usuario) dispara dos guardados rapidos; contar
  cuantas veces arranca N2.

## IA-B-09 · /api/status no tiene timeout de lectura en el frontend; estado() silencia errores · MEDIA · Confirmado (codigo)

- Componentes: web/frontend/api.js:9-17, network.js:271-272, app.js:29.
- Evidencia (codigo):
  - fetch sin AbortController ni timeout; el backend puede tardar ~1.4 s en
    el caso bueno y mucho mas si iw/ping cuelgan (cada Run tiene su propio
    timeout de 5-10 s y Estado() lanza muchos en serie).
  - estado() hace `catch (e) { return }` sin pintar ningun aviso: si la
    llamada falla o cuelga, la UI se queda con el ultimo render y el usuario
    no sabe que el dato es viejo.
  - El sondeo cada 5 s (app.js:29) puede solaparse si una respuesta tarda
    mas de 5 s, disparando multiples Estado() concurrentes en el backend
    (cada uno con su bateria de comandos shell).
- Impacto: con la placa cargada, la pagina parece "congelada" mostrando
  estado antiguo; ademas se multiplica la carga de shell commands.
- Causa probable: fetch por defecto de browser + catch vacio por comodidad.
- Correccion recomendada (sin aplicar): AbortController con timeout de ~10 s
  en api(); en estado(), si falla, mostrar un aviso "sin conexion con la
  placa" en vez de return silencioso; evitar solapar sondeos (flag en
  vuelo).
- Comprobacion serie (IA A): no aplica directamente (es frontend); probar en
  el navegador con la red del AP saturada o mirando console si hay errores
  silenciados.

## IA-B-10 · limiter de login crece sin limite de IPs; memoria no acotada · BAJA · Confirmado (codigo)

- Componente: web/backend/internal/auth/auth.go:68-101.
- Evidencia (codigo): limiter.intentos es un map[ip][]time.Time; la limpieza
  de timestamps viejos solo ocurre cuando se vuelve a llamar permite() para
  esa misma IP. Una IP que hizo un intento y nunca vuelve deja su clave en
  el map para siempre. En una LAN del AP con muchos clientes (o un escaner
  de puertos curioso) el map crece de forma no acotada a lo largo de dias de
  uptime.
- Impacto: fuga de memoria lenta en un servicio que debe estar meses arriba.
  No es critico en la practica casera, pero si en un aparato dedicado.
- Causa probable: limpieza solo reactiva, sin barrido periodico.
- Correccion recomendada (sin aplicar): barrido periodico (p. ej. al fallar
  el rate limit, o un ticker cada 10 min) que elimine IPs sin intentos en
  la ventana; o limitar el map a las ultimas N IPs con actividad.
- Comprobacion serie (IA A): opcional; no es observable facilmente sin
  metricas. No priorizar.

## IA-B-11 · rand.Read sin chequeo de error al crear sesiones · BAJA · Confirmado (codigo)

- Componente: web/backend/internal/auth/auth.go:36-44.
- Evidencia (codigo): `rand.Read(b)` se ignora el error; si crypto/rand
  fallara (extremadamente raro en Linux), el token seria predecible o vacio.
- Impacto: practicamente nulo en la plataforma objetivo; es deuda de
  calidad, no un vector real actual.
- Causa probable: atajo comun en Go.
- Correccion recomendada (sin aplicar): si rand.Read devuelve error o no
  len(b), abortar la creacion de sesion (o reintentar) en vez de emitir el
  token igual.
- Comprobacion serie (IA A): no aplica.

## IA-B-12 · PostLogin no invalida sesiones previas ni regenera cookie con SameSite/Secure maximos · BAJA · Confirmado (codigo)

- Componente: web/backend/internal/auth/auth.go + handlers/auth.go:36-40.
- Evidencia (codigo):
  - Cookie con HttpOnly y SameSite=Lax, sin Secure (documentado a proposito
    porque la red del AP es HTTP; ver README-DEPLOY).
  - Cada login crea una sesion nueva sin borrar las anteriores del mismo
    cliente; el mapa de sesiones solo expira por TTL (12 h) o logout.
- Impacto: si la cookie se filtra (XSS, red local hostil), el atacante
  tiene 12 h de ventana; no hay rotacion de sesiones al re-login.
- Causa probable: simplificacion; el threat model es LAN casera.
- Correccion recomendada (sin aplicar): al hacer login, invalidar la sesion
  anterior del mismo cliente si se puede identificar; considerar TTL mas
  corto para un aparato fisico local. Secure no es viable sin HTTPS local.
- Comprobacion serie (IA A): no priorizar; es hardening, no bug activo.

## IA-B-13 · desplegar.sh sigue con HOST por defecto 192.168.0.8 (IP antigua) · MEDIA · Confirmado (repo)

- Componente: web/desplegar.sh:16.
- Evidencia (repo): `HOST="${HOST:-jose@192.168.0.8}"` — la IP vigente del
  uplink es 192.168.0.20 (E-002/E-030, D-004/D-016 de la auditoria previa);
  el README-DEPLOY ya documenta el desfase, pero el default del script no
  se actualizo.
- Impacto: un deploy sin HOST= explicito falla (o peor, si el router reasigna
  .8 a otro equipo, podria intentar subir archivos a una maquina equivocada
  con sshpass).
- Causa probable: se documento el cambio en README pero no se toco el
  default del script.
- Correccion recomendada (sin aplicar): poner HOST obligatorio (fallar si
  no esta definido) o default a la IP actual documentada, y en el error
  recordar como verificarla.
- Comprobacion serie (IA A): no requiere serie; es repo. Confirmar con el
  usuario si se quiere forzar HOST= en futuros deploys.

## IA-B-14 · Estaciones() no parsea 'Station ... (on wlan0)' moderno de iw · MEDIA · Probable

- Componente: web/backend/internal/service/service.go:127-154.
- Evidencia (codigo): el parse asume lineas que empiezan con "Station " y
  extrae la MAC como el segundo campo. Segun la version de iw, la linea es
  `Station aa:bb:cc:dd:ee:ff (on wlan0)` — la MAC sale bien — pero si
  alguna version pusiera el estado entre MAC y el resto, el parser no lo
  contempla. Mas concreto: no se valida que el "segundo campo" sea una MAC
  valida; cualquier residuo se usa como clave del mapa de clientes.
- Impacto: si el formato de iw cambia o hay una linea inesperada, la lista
  de clientes de /api/status puede contener entradas fantasma o perder
  senal/rx/tx reales. No rompe el AP.
- Causa probable: parser fragil tipico de salida de herramientas CLI.
- Correccion recomendada (sin aplicar): validar con regex
  `^([0-9a-fA-F]{2}:){5}[0-9a-fA-F]{2}$` antes de agregar al mapa; ignorar
  lineas que no matcheen.
- Comprobacion serie (IA A): `iw dev wlan0 station dump | head -5` y
  comparar con la lista de clientes que devuelve la API; si hay entradas
  raras, el bug queda confirmado en vivo.

## IA-B-15 · GetLogs y comandos de consola exponen salidas de journal que pueden contener claves · BAJA · Probable

- Componente: handlers/terminal.go:156-171, catalogo log_wifi (tail
  conectar-wifi.log), journal (journalctl -u orangepi-repeter).
- Evidencia (codigo): la whitelist de comandos es correcta (solo IDs
  fijos, sin shell del usuario), pero los logs de wpa_supplicant y del
  servicio pueden contener SSIDs, BSSIDs y a veces mensajes de error con
  fragmentos de configuracion. Cualquier sesion autenticada puede leerlos
  via /api/logs o /api/comando.
- Impacto: exposicion limitada de metadatos de red (no las claves PSK en
  claro en el caso tipico de wpa_supplicant.log, pero si topologia). Es un
  tradeoff de usabilidad del panel, no un bug nuevo de auth.
- Causa probable: diseno de "consola de diagnostico" para el administrador
  unico.
- Correccion recomendada (sin aplicar): filtrar lineas que matcheen
  `psk=|password|passphrase` antes de servirlas, o documentar explicitamente
  en la UI que los logs pueden contener datos sensibles de la red.
- Comprobacion serie (IA A): revisar (sin imprimir claves) si
  /var/log/conectar-wifi.log o journal contienen la frase `psk=` o
  `wpa_passphrase`; si si, escalar a ALTA.

## IA-B-16 · diagnósticoOK siempre dice "clientes conectados" aunque no los haya · BAJA · Confirmado (codigo)

- Componente: service.go:574-582.
- Evidencia (codigo): diagnosticoOK fija el detalle
  "La placa se conecta al router, tiene salida a Internet y emite su red
  wifi con clientes conectados." sin consultar el numero de clientes; el
  campo direcciones si depende de dirs, pero el texto es estatico.
- Impacto: mensaje enganoso cuando no hay nadie conectado; el usuario puede
  creer que hay clientes activos.
- Causa probable: copywriting fijo en la funcion de texto.
- Correccion recomendada (sin aplicar): parametrizar el detalle con
  len(clientes) o quitar la ultima clausula del texto.
- Comprobacion serie (IA A): no aplica (es texto backend); verificar con
  clientes=0 y ver que el diagnostico dice "con clientes conectados".

## IA-B-17 · APCalidad.max default 2007 sin fundamento; hostapd no define max_num_sta · BAJA · Confirmado (codigo)

- Componente: service.go:608-613.
- Evidencia (codigo): si hostapd.conf no trae max_num_sta, el backend usa
  2007 como max; iniciar-hotspot.sh nunca escribe max_num_sta en
  hostapd.conf. El valor 2007 parece un placeholder historico, no un limite
  real de hostapd.
- Impacto: el panel de "capacidad" muestra un maximo inventado; la ocupacion
  (clientes/max) nunca se acerca al 80 %, por lo que el umbral de aviso de
  ocupacion es inalcanzable en la practica.
- Causa probable: numero de relleno para no mostrar 0 (regla "dato no
  medible = null" de producto, pero aqui se uso un entero en vez de null).
- Correccion recomendada (sin aplicar): si no hay max_num_sta, devolver
  null en el JSON (como ya se hace con consumo) y que la UI muestre "—",
  o documentar 2007 como "sin limite configurado".
- Comprobacion serie (IA A): no aplica (es backend/UI).

---

## Comprobaciones serie que pido a la IA A (numeradas, copiables)

1. Con sesion en la web: `GET /api/status` y extraer solo
   `jq '.ap.seguridad'` — confirmar si contiene fragmentos de la passphrase
   (IA-B-01) o solo "WPA2/PSK". No imprimir el objeto ap completo si contiene
   la clave.
2. `stat -c '%a %n' /opt/orangepi-repeter/configs/modo.conf
   /opt/orangepi-repeter/configs/hostapd.conf /tmp/wpa_supplicant.conf` —
   comparar con 600 (IA-B-03/04/05). Ideal tras un reinicio natural del
   servicio, no forzar restart solo para esto sin autorizacion del usuario.
3. `grep -n 'wpa' /opt/orangepi-repeter/configs/hostapd.conf` — contar
   cuantas lineas contienen "wpa" (esperado: wpa, wpa_passphrase,
   wpa_key_mgmt, etc.) para reforzar IA-B-01 sin imprimir la passphrase
   (usar `grep -c` o `grep -o` de nombres de clave, no del valor).
4. Tras un guardado de modo desde la web (solo con autorizacion del
   usuario): volver a hacer el stat del punto 2 y ver si modo.conf volvio a
   644 (IA-B-03).
5. `journalctl -u orangepi-repeter -b --since '...` alrededor de un guardado
   de red independiente (IA-B-06): comprobar si hay un restart inmediatamente
   despues de POST /api/modo-indep o no. Si no lo hay, el bug queda
   confirmado en vivo.
6. `iw dev wlan0 station dump | head -3` y comparar el formato de las lineas
   "Station ..." con la lista de clientes que devuelve /api/status (IA-B-14).
7. `grep -c 'psk=\|wpa_passphrase\|password' /var/log/conectar-wifi.log
   journalctl -u orangepi-repeter -b -n 200 --no-pager` (solo conteo, sin
   imprimir lineas) para ver si los logs filtran material sensible (IA-B-15).
8. Confirmar que `/usr/bin/eject` existe en la placa (`command -v eject`)
   para las udev rules AIC; si no, la regla fallaria silenciosamente en el
   proximo plug del dongle (no es un hallazgo nuevo de IA B, pero es una
   dependencia no verificada en el repo).

## Areas que no pude cubrir (limitaciones de esta pasada)

- Estado vivo de la placa (procesos, logs recientes, journals, interfaces
  reales): exclusivo de la IA A por serie; no duplique ese trabajo.
- Compilacion y pruebas unitarias del backend en este entorno: no corri
  `go test` ni `go vet` (el mandato es solo lectura de bugs, no CI); los
  tests existentes (config_test.go) no cubren PostIndep ni InfoAP.
- Frontend dial.js: solo revisado de pasada; no hay evidencia de bugs de
  calculo de aguja, pero tampoco se audito a fondo.
- taller-web/servidor.mjs (mock de desarrollo): fuera de alcance de bugs de
  la placa; el mock no se despliega.
- Unidades .service reales en /etc/systemd/system de la placa: no hay copias
  en el repo; la semantica se inferio de docs y E-018. Si la IA A quiere,
  puede volcar `systemctl cat orangepi-repeter orangepi-webui` para cerrar
  esa laguna.
- Pruebas de inyeccion reales (IA-B-02/07): deliberadamente no ejecutadas
  por ser destructivas; quedan como vector de codigo confirmado pero no
  explotado en vivo.
- Seguridad de red del AP (WPA, aislamiento de clientes, NAT): fuera del
  alcance de esta pasada de codigo/config; seria otra mision si se desea.

