# Revision independiente — Reparacion integral de bugs 2026-10 (IA B)

Fecha: 2026-10-23. Rol: IA B, revision ciega a la intencion de la IA A.
Alcance: solo el backend Go (`web/backend/internal/`) y su efecto sobre
frontend/scripts. No se toco la placa ni se edito codigo.

## 1. Build y tests

Ejecutado en el repo:

```
cd web/backend && go vet ./... && go test ./... && go build ./...
```

| Paso | Resultado |
|------|-----------|
| `go vet ./...` | OK (exit 0) |
| `go test ./...` | OK: `internal/auth`, `internal/config`, `internal/handlers`, `internal/service` |
| `go build ./...` | BUILD_OK |

Los tests nuevos de la IA A cubren C1 (`TestSeguridadAPNoFilaPassphrase`),
M3 (`TestParseEstaciones`, `TestArmarClientesSoloEstaciones`), M5/B5
(`TestDiagnosticoOKDetalle`), B6 (`TestAPCalidadMaxNoInventado`), B1/B2/B3
(auth_test.go) y M1 (config_test.go). No hay tests para `ReiniciarRepeter`
ni para `validaIndep`/`filtraSecretos` (ver hallazgos).

## 2. Verificacion por correccion

| Bug | Correccion esperada | Veredicto | Evidencia |
|-----|---------------------|-----------|-----------|
| C1 | `SeguridadAP` solo lee `conf["wpa"]` | CORRECTO | service.go:295-301; InfoAP ya no hace `grep wpa`; test cubre passphrase |
| A1 | `validaIndep` rechaza `$`;|&<>()` y comillas | CORRECTO (ver R-02) | handlers.go:133-154; scripts dejan de `sourcear` modo.conf (kv con sed) |
| A2 | `EscribirKV` escribe 0600 + chmod | CORRECTO | config.go:151-158 |
| A5 | `PostIndep` usa EscribirIndep/EscribirModo y reinicia | CORRECTO | handlers.go:177-196 |
| M1 | regex `^wlx[0-9a-fA-F]{12}$` en DetectarSubida | CORRECTO | config.go:34-52; scripts `es_wlx` identico |
| M2 | `ReiniciarRepeter` coalescido | CORRECTO (ver R-03) | service.go:20-56; 5 call sites actualizados, 0 `systemctl restart` sueltos en handlers |
| M3 | ParseEstaciones + ArmarClientes solo estaciones | CORRECTO | service.go:165-288; MAC con regex, sufijo `(on wlan0)` via `strings.Fields`; leases solo enriquecen |
| M5/B5 | `Diagnostico`/`diagnosticoOK` reciben `conec int` | CORRECTO | service.go:521, 654-660; unico call site `Estado()` actualizado (service.go:433) |
| B1 | limiter con sweep y tope 4096 | CORRECTO con reserva (R-04) | auth.go:88-153; test `TestLimiterAcotado` |
| B2 | `rand.Read` con chequeo de error | CORRECTO | auth.go:43-46; login devuelve 500 si no hay entropia (handlers/auth.go:39-41) |
| B3 | sesiones con IP; `borrarOtrosDe` al relogin | CORRECTO | auth.go:56-63; handlers/auth.go:37-38 |
| B4 | `filtraSecretos` en GetLogs | CORRECTO | terminal.go:158-181; cubre psk=/passphrase=/password=/wpa_passphrase |
| B6 | `APCalidad` max null sin max_num_sta | CORRECTO | service.go:696-701; frontend ya tolera `k.max == null` (network.js:198) |

## 3. Regresiones buscadas (ninguna critica)

- **senal vs signal / conectado vs connected**: sin regresion. Los mapas de
  clientes ya exponian `senal`/`conectado` al JSON (el rename es interno en
  `ParseEstaciones`). Uplink sigue en `senal`. El frontend solo usa
  `d.clientes.length` y `u.senal`; no consume los campos por estacion.
- **Firmas cambiadas**: `CrearSesion(ip)`, `Diagnostico(..., conec)` — todos
  los call sites del repo estan actualizados (vet+build en verde).
- **Deadlock en `ReiniciarRepeter`**: no hay. El mutex solo protege
  `activo`/`pendien`; `Run` (hasta 180 s) corre fuera del lock en la
  goroutine. Dos llamadas concurrentes funden en un restart extra, no se
  bloquean entre si.
- **`PostIndep` deja de forzar modo/banda**: el comportamiento viejo
  (`if modo != ssid_indep -> mismo_ssid`) vive ahora en `EscribirModo` via
  `SoloDosModos` (config.go:171-188). Sin cambio de semantica.
- **OrdenModo omite `uplink_if`**: preexistente (no es regresion de este
  fix); cualquier guardado de modo por la web ya lo borraba antes. FYI.

## 4. Hallazgos de revision

### R-01 · MEDIA · limiter: el tope barre TODAS las IPs (incluida la atacante)

- Archivo: `internal/auth/auth.go:124-126` y `:149-151`
- `sweepForzoso` hace `l.intentos = map[string][]time.Time{}` cuando
  `len > 4096`. Eso purga tambien el historial de la IP que estaba en
  lockout: un flood desde >4096 IPs distintas reinicia el limiter y un
  atacante recupera la ventana de 6 intentos de su propia IP.
- Correccion sugerida: no vaciar el mapa completo; descartar la entrada mas
  vieja, o dejar de registrar IPs nuevas al llegar al tope sin tocar las
  existentes.
- No bloquea el merge del resto de fixes, pero debilita B1.

### R-02 · BAJA · `validaIndep` no rechaza `#` ni comillas simples

- Archivo: `internal/handlers/handlers.go:133-154`
- `#` y `'` pasan la validacion. Con el parser actual (`kv` con sed y
  EscribirKV entre comillas dobles) no hay inyeccion: `#` dentro de
  `"..."` y `'` dentro de `"..."` son literales. Riesgo residual si alguien
  vuelve a `sourcear` el archivo o cambia el quoting de EscribirKV.
- Sugerencia: anyadir `#` y `'` a la denylist por defensa en profundidad
  (o documentar por que se permiten: SSIDs reales los usan).

### R-03 · BAJA · `ReiniciarRepeter` sin test y sin observabilidad

- Archivo: `internal/service/service.go:32-56`
- Logica de coalescing correcta a razon (mutex solo en flags) pero sin
  test unitario (se puede probar con un stub de `Run` inyectado o
  extrayendo la maquina de estados) ni log cuando funde restarts. Un
  deadlock futuro pasaria inadvertido hasta colgar un handler.
- Sugerencia: extraer la logica activo/pendien a una funcion testeable y
  loguear "restart coalesced".

### R-04 · BAJA · doble restart en el flujo del frontend al guardar indep

- Archivo: `internal/handlers/handlers.go:196` + `web/frontend/network.js:410-412`
- El frontend, al aplicar modo `ssid_indep`, llama `/api/modo-indep` (que
  ahora reinicia) y luego `/api/modo` (que reinicia de nuevo si cambio
  modo/banda). El coalescer de M2 fusiona ambos en la practica, pero si
  PostModo llega tras terminar el primer restart hay dos ciclos completos
  de reconfiguracion (doble corte de red 15-30 s cada uno).
- Sin regresion funcional; es un efecto colateral de combinar A5+M2 con el
  flujo actual del frontend. Opcion: que PostIndep no reinicie si el
  siguiente PostModo lo hara, o que el frontend haga un solo POST.

### R-05 · FYI · `models.Station` con tag `json:"signal"` sigue en el codigo

- Archivo: `internal/models/models.go:4-10`
- El struct no se usa en los handlers (Clientes devuelve
  `[]map[string]string`). Confuso tras el rename a `senal`. Candidato a
  dead code; no tocar sin confirmar uso en `taller-web`/mocks.

### R-06 · FYI · GetModo sigue exponiendo `pass_indep` en claro

- Archivo: `internal/handlers/handlers.go:65`
- Preexistente (no listado en el informe final como bug propio). Cualquier
  sesion autenticada lee la clave del AP indep por `/api/modo`. El frontend
  la usa para precargar `#iPass`. No es regresion; queda fuera del alcance
  de este lote pero conviene anotarlo.

## 5. Resumen de confirmaciones

- Los 13 bugs del encargo (C1, A1, A2, A5, M1-M3, M5, B1-B6) estan
  corregidos en codigo y sin regresiones de contrato JSON ni de firmas.
- El unico problema nuevo con impacto de seguridad es **R-04** (limiter
  reseteable por flood) — MEDIA, no bloquea el resto.
- Scripts `conectar-wifi.sh` e `iniciar-hotspot.sh` ya aplican A1 (kv sin
  source), A3/A4 (umask 077 + chmod 600) y M1 (`es_wlx`): coherentes con
  el backend.

## 6. Siguientes pasos sugeridos (para la IA A, serie)

1. Aplicar el fix de R-04 (no vaciar el limiter entero al tope).
2. Opcional: test de `ReiniciarRepeter` y denylist de `#`/`'` en validaIndep.
3. Verificar en placa tras desplegar: `ap.seguridad` sin passphrase,
   reinicio unico al guardar modo indep, permisos 600 en modo.conf y
   hostapd.conf tras un guardado web + reboot.

---

## Segunda revision: scripts, frontend y units

Fecha: 2026-10-23. Mismo rol (IA B), solo lectura. Nota de metodo: en
`docs/auditoria-bugs-2026-10/backups-pre-fix/` solo existen respaldos de
`backend/`; no hay copias de scripts ni frontend, asi que la revision de
esos archivos es sobre el contenido actual (no hay diff contra pre-fix
disponible en el repo).

### A. Verificacion automatica

| Comando | Resultado |
|---------|-----------|
| `bash -n` sobre `conectar-wifi.sh`, `iniciar-hotspot.sh`, `netwatch.sh`, `clock-http.sh`, `desplegar.sh` | sintaxis OK en todos |
| `node --check` sobre `api.js`, `app.js`, `network.js` | OK en los tres |
| `cd web/backend && go vet ./... && go test -count=1 ./...` | OK (auth, config, handlers, service) |

### B. Re-check de R-01 / R-02 / R-03

| Observacion anterior | Estado | Evidencia |
|----------------------|--------|-----------|
| R-01 limiter vaciaba el mapa al tope | RESUELTO | `auth.go:154-170`: bucle que expulsa una a una la IP con el intento mas viejo; el comentario de `sweepForzoso` (:124-126) ya no vacia el mapa. Un flood no devuelve la ventana de 6 intentos al atacante. |
| R-02 `#` no estaba en la denylist | RESUELTO | `handlers.go:146`: `prohibidos := "$`;|&<>()\n\r#"`. `'` sigue permitido (aceptable: SSIDs reales lo usan; con quoting actual no hay inyeccion). |
| R-03 coalescer sin test | RESUELTO | `service.go:24-54` extrae `type coalescer` con `pide()`/`fin()`; `service_test.go:160-177` (`TestCoalescer`) cubre el flujo pendiente. `ReiniciarRepeter` solo orquesta. |

R-04 (doble reinicio frontend indep) se dejo mitigado por el coalescer:
correcto, el segundo pedido funde en el restart en curso.

### C. Scripts de red

#### C.1 `kv()` con sed (A1)

Patron: `s/^[[:space:]]*$2=\"\{0,1\}\([^\"]*\)\"\{0,1\}[[:space:]]*$/\1/p`.
Probado en local con un modo.conf sintetico:

| Caso | Resultado |
|------|-----------|
| `modo="mismo_ssid"` | extrae `mismo_ssid` |
| `banda=5g` (sin comillas) | extrae `5g` |
| SSID con espacios entre comillas | extrae completo |
| Valor con `$` y espacio | extrae completo |
| Valor con `"` embebido | **vacio** (el `[^"]*` corta en la comilla) |
| Clave duplicada | se queda con la primera (`head -n1`) |
| Linea comentario `#...=...` | no matchea (exige clave al inicio) |

- El caso del `"` embebido no lo puede producir el backend web:
  `validaIndep` rechaza comillas; solo un modo.conf editado a mano podria
  contenerlo, y entonces `kv` devuelve vacio y caen los defaults del
  script (no inyeccion, solo valor perdido). Riesgo residual bajo.
- `$2` (nombre de clave) no se escapa en el patron, pero todas las
  llamadas pasan literales fijos (`modo`, `banda`,…). Seguro.
- Conclusion A1 en scripts: correcto; dejaron de `sourcear`.

#### C.2 `es_wlx` y uplink_if (M1)

Regex identica a la del backend (`^wlx[0-9a-fA-F]{12}$`). Nombre invalido
→ aviso + autodeteccion. Sin hallazgos.

#### C.3 Permisos de secretos (A3/A4)

- `iniciar-hotspot.sh:164-182`: `( umask 077 … ) > hostapd.conf` + `chmod 600`.
- `conectar-wifi.sh:80-90`: umask 077 al crear `/tmp/wpa_supplicant.conf` +
  `chmod 600` tras escribir. Correcto.

#### C.4 power_save (M7)

`iw set power_save off` en uplink tras subir la interfaz y otra vez tras
asociar; y en `wlan0` al levantar el AP. Correcto y acotado a las
interfaces del proyecto.

#### C.5 Quoting residual

`pkill -f "wpa_supplicant -B -i $IFACE"` e `ip link set $IFACE` van sin
comillas en algunos sitios, pero `IFACE` solo puede ser un nombre validado
por `es_wlx`. Sin riesgo practico.

### D. `web/desplegar.sh` (M8)

- Sin `HOST` en el entorno: mensaje de error claro y `exit 1` antes de
  tocar nada. El default viejo `.8` desaparecio. Correcto.
- `SSHPASS` sigue con default `josecri.24` (:25) — preexistente, no forma
  parte de M8, pero es un secreto por defecto en el repo (ya conocido).

### E. Frontend

#### E.1 `api.js` — AbortController

- Default 25 s; `timeoutMs` por llamada. El timer se limpia en `finally`;
  `AbortError` se traduce a mensaje humano. Correcto.
- El timeout corta tambien la lectura del body de `fetch`: si el backend
  responde headers y luego tarda en el body, el usuario ve timeout aunque
  el servidor este trabajando. Aceptable para este panel.

#### E.2 Timeouts por flujo

| Flujo | Timeout | Backend | Veredicto |
|-------|---------|---------|-----------|
| `/api/status` | 25 s | `Estado()` acumula varios `Run` (reloj 12 s, ping 10 s, estaciones 10 s, etc.) | Puede superar 25 s si varios comandos se cuelgan a su tope: el panel dira "no responde" mientras el backend sigue. No es incorrecto, pero en placa degradada el aviso de datos viejos sera frecuente. |
| `/api/escanear` | 45 s | scan ~20 s | holgado |
| `/api/comando` | 60 s | whitelist con timeouts propios | holgado |

#### E.3 `estado()` sin solaparse (M4)

`estadoEnVuelo` se pone en true al entrar y se limpia tanto en el catch
como en el exito antes de pintar. Sin race ni deadlock. Si falla tras
haber cargado antes, avisa "ultima lectura". Correcto.

#### E.4 `pintaApCalidad` con `max` null (B6)

`network.js:198-201`: con `k.max == null` muestra solo el numero de
clientes y "Sin tope declarado". Sin `NaN` ni `undefined/undefined`.
Correcto.

#### E.5 `modo()` con try/catch

`dentro()` en `app.js` llama `modo()` sin await; `modo()` en `network.js`
propaga rechazo de `api()` al promise no observado — en la practica el
unico fallo escesivo seria la sesion (que ya enruta `en401`). No es
regresion respecto al comportamiento anterior; un try/catch local seria
mas limpio pero no bloquea.

### F. Units y scripts nuevos

#### F.1 `netwatch.sh` + `netwatch.timer`

- Sin loop infinito dentro de una ejecuccion: cada proceso se relanza
  como mucho una vez por pasada.
- Timer `OnUnitActiveSec=120`: si hostapd muere al instante de arrancar,
  se reintenta cada 2 min — spam de log posible pero acotado, no es
  tight-loop de CPU.
- `pgrep -f "wpa_supplicant -B -i"` es algo amplio: si hubiera otra
  instancia `-B -i` en otra interfaz, no relanzaria la de subida. En
  esta placa solo hay una; riesgo bajo.
- `conectar-wifi.sh` relanzado puede tardar ~15 s de enumeracion + espera
  de asociacion; al ser oneshot, systemd no solapa pasadas. OK.

#### F.2 `clock-http.sh` + `clock-http.service`

- **Hallazgo S-01 · MEDIA · peor caso excede `TimeoutStartSec=600`.**
  Bucle: 30 intentos x (2 hosts x curl max 8 s + sleep 15 s) = hasta
  ~930 s si el trafico se **envenena** (timeout, no rechazo rapido).
  systemd mataria el oneshot y el servicio volvia a `failed`, que era
  justo el bug A7 que el script pretende cerrar. Con fallo "no hay
  ruta" (error inmediato) se queda en ~510 s y no se ve. Sugerencia:
  bajar `--max-time` a 4 s o reducir intentos, o subir
  `TimeoutStartSec=900`.
- `exit 0` siempre al final: no marca failed por "sin fecha"; bien.
- `After=network.target` (no `network-online`): arranca pronto y confia
  en los reintentos; coherente con el diseno.

#### F.3 `orangepi-repeter.service`

- `ExecStartPre=/bin/sleep 15`: todo restart (incluido el de la web)
  tarda 15 s antes de tocar scripts. Ya era el comportamiento del
  arranque; con `ReiniciarRepeter` ahora es visible en la UX (nota de
  15-30 s en la UI ya lo anticipa).
- **Hallazgo S-02 · BAJA · ExecStop con pkill amplio.**
  `pkill hostapd` y `pkill dnsmasq` matan **cualquier** instancia del
  sistema, sin `-x` ni ruta. En este aparato dedicado es aceptable y ya
  esta documentado; convendria `pkill -x` o rutas absolutas para no
  depender de esa premisa.
- `pkill` devuelve 1 si no hay proceso: en algunos systemd eso deja la
  unit en `failed` al pararla si los procesos ya no existian. No se
  pudo confirmar en placa (fuera de alcance); marcar para la serie.

### G. Resumen de la segunda revision

- **R-01, R-02 y R-03 verificadas como resueltas**; R-04 mitigada por el
  coalescer. `go vet`/`go test` en verde.
- Scripts y frontend: sin regresiones de sintaxis ni de contrato; A1/A3/A4/M1/M7
  y los timeouts M4 estan implementados como se describio.
- Hallazgos nuevos: **S-01 (MEDIA)** `clock-http` puede volver a `failed`
  si HTTP se envenena (peor caso > TimeoutStartSec); **S-02 (BAJA)**
  `ExecStop` con `pkill` sin `-x`. Nada bloquea el despliegue del lote
  revisado; S-01 conviene ajustarlo antes de dar por cerrado A7.
