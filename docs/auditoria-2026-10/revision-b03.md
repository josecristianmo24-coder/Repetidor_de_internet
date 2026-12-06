# Revisión B-03 — Evidencias, decisiones y textos de producto

Fecha: 2026-10-23. Alcance: (1) coherencia de E-029..E-032 con D-040..D-047 y
con el bloque "Actualizacion de resoluciones" de discrepancias.md;
(2) revisión con el criterio de code-review-and-quality de los cambios de
texto de esta ronda (README.md, README-DEPLOY.md, README-API.md, docs/04,
docs/05 y la nota de `aplicando` en web/backend/internal/handlers/redes.go).
No se modifica nada más en el repo.

## 1. Coherencia E-029..E-032 vs D-040..D-047

Verificaciones hechas contra los archivos en su estado actual.

| D | Sostenida por | Estado verificado | Observaciones |
| --- | --- | --- | --- |
| D-040 | E-030 (bug activo en vivo pre-deploy) + E-032 (deploy y verificación en vivo: uplink arriba, motivo ok) | RESUELTA coherente | Textos actualizados comprobados: docs/05 seccion 19 en pasado y con "Solucion (E-025, desplegado...)", docs/04:87-91, README.md:128, README-DEPLOY:268-270. Salvedad de fecha: ver hallazgo T4. |
| D-041 | E-029 (fuente desplegada sin typo; `is-active orangepi-repiter` → inactive; `orangepi-repeter` → active) + E-030 (`servicio: "active"` en la API) | En la practica RESUELTA | La inferencia de la placa quedo desmentida: el typo solo vivio en HEAD y nunca llego a un binario. **Falta en la tabla de resoluciones** (ver hallazgo C1). |
| D-042 | E-032 (decision del usuario) | RESUELTA coherente | Verificado en archivos: "rollback" automatico retirado de README.md:127, README-DEPLOY:274 y README-API; el indice README.md:77 conserva "hacer rollback" refiriendo el respaldo manual del seccion 6 de README-DEPLOY (aceptable, ver T7). |
| D-043 | E-032 | RESUELTA (documentada) coherente | Nota en docs/04:93-97 verificada y correcta. Ver T6 por la cita "(D-043)" en producto. |
| D-044 | E-032 + codigo | RESUELTA coherente | Textos verificados: README-DEPLOY:241 describe con exactitud el pkill/relanzado; README.md:127 alineado; nota de redes.go (PostRedes/DelRedes) corregida y sin tildes, consistente con los README. E-029 es honesto: el log no confirmo el rebote (no hubo guardados ese dia); el cierre se apoya en el codigo, suficiente. |
| D-045 | E-032 (chmod ejecutado y verificado con stat) | RESUELTA (ejecutada) en su parte de placa | **Sin respaldo** la frase "Las claves en el repo siguen por politica del usuario (D-022)": E-032 lista cinco decisiones del usuario y ninguna trata las claves del repo; D-022 es otro tema (psk en docs/04). Ver hallazgo C2. |
| D-046 | Ninguna evidencia explicita | Parcialmente aplicado, no registrado | IP de README-API:124-125 corregida, `same_ssid` corregido, `associates` corregido en README-API; **residuo en README-DEPLOY:134** (ver T2). Falta en la tabla (C1). |
| D-047 | E-029 (md5 de la placa == repo para ambos scripts) | En la practica RESUELTA | El espejo quedo verificado con los md5 citados en el hallazgo. Falta en la tabla (C1). |

Ademas, fixes aplicados en producto sin aparecer en la tabla de resoluciones:
D-037 (docs/05:80-82 ahora usa `wlxc83a35ae2b24` con nota historica, y la
tabla del hallazgo 9 quedo marcada como "Tabla historica") y D-038
(README-DEPLOY:174 ahora "ciertos"; :190-193 reescritos y ademas alineados con
E-030, los ~18 s). Ambos verificados en archivos; su ausencia de la tabla esta
agrupado en C1.

Hallazgos de coherencia menores:

- **C1 (requerido): la tabla "Actualizacion de resoluciones" esta incompleta.**
  Cubre D-040, D-042, D-043, D-044 y D-045, pero omite D-041, D-046 y D-047
  (sostenidas por E-029/E-030) y tambien D-037 y D-038, que estan corregidos
  en los archivos. Un lector de la tabla creeria esos cinco hallazgos abiertos.
- **C2 (requerido): afirmacion sin respaldo en la resolucion de D-045.**
  "Las claves en el repo siguen por politica del usuario (D-022)" no aparece
  en las decisiones registradas en E-032 ni cubre D-022. Corregir la celda o
  registrar la decision real del usuario.
- **C3 (menor): inconsistencia de fechas de despliegue.** E-032 esta fechado
  "2026-10-22" pero su propio respaldo es `backup-deploy-20261023-055219`
  (23-oct 05:52), y los textos de producto dicen "desplegado el 22-oct-2026"
  (README-DEPLOY:269, docs/04:89, docs/05:813 y el cierre de docs/05). Unificar
  la fecha (ver T4).
- **C4 (menor): E-029 dice "el reloj atrasaba 2 dias"** pero las marcas citadas
  (journal 21-oct, arranque real 22-oct) muestran un dia de desfase. Corregir
  la palabra o precisar la medicion.

## 2. Hallazgos de la revision de textos (cambio de producto de esta ronda)

Se aplica el criterio de code-review-and-quality a las ediciones de texto y a
la nota de redes.go. Los anclas de docs/05 se verificaron: el enlace
`#18-dongle-wifi-usb-steren-aic8800d80-dos-parches-al-driver-dkms`
(docs/05:793) y el `#19-el-backend-web-sigue-hablando-con-la-interfaz-antigua-del-uplink`
(docs/04:91, README-DEPLOY:269) resuelven a los encabezados reales de
docs/05:679 y docs/05:791; no hay enlaces rotos.

- **T1 (requerido): README-DEPLOY:312-314 presenta el AIC8800D80 como driver
  que rechaza el bridge, pero nunca se probo.** La nueva redaccion ("en esta
  placa ningun driver wifi disponible deja crear un bridge L2 (el interno, el
  AIC8800D80 en dos bandas y el RT3070)") contradice a README.md:234,
  README-ESTABLE:58-61 y docs/04:201-204, que dicen textualmente que el driver
  del AIC "nunca se probo en bridge". El fix de D-028 introdujo aqui un
  exceso: el interno (Unisoc) y el RT3070 estan probados; el AIC no. Reponer la
  distincion.
- **T2 (requerido): residuo de lenguaje viejo en README-DEPLOY:134.**
  "Sin uplink solo aparece la del AP (10.42.0.1); associates al router,
  aparecen las dos." El mismo fraseo se corrigio en README-API:131 ("se
  asocia"); aqui quedo el ingles.
- **T3 (requerido): README-API:75 dice "De base ~0.7 s"** y contradice
  README-DEPLOY:190-192 ("~1.4 s, medido el 23-oct-2026; antes... ~18 s") y la
  medicion de E-032 (1.375 s). Actualizar la cifra de README-API (y si se
  quiere, anotar la variabilidad).
- **T4 (requerido): fecha del despliegue.** "22-oct-2026" en
  README-DEPLOY:269, docs/04:89, docs/05:813 y en el cierre de docs/05 choca
  con el respaldo `20261023-055219` de E-032. Unificar a la fecha real
  (23-oct) en textos y en el encabezado de E-032.
- **T5 (requerido): espacios faltantes tras cifras en docs/04**, efecto
  colateral de las ediciones. Ejemplos: docs/04:29 ("AP5 GHz canal36"),
  :63 ("en2.4 GHz"), :82-84 ("El28-sep-2026", "el02-oct-2026", "hoy22-oct-2026",
  "en5 GHz", "canal36", linea que empieza ">02-oct"), :187 ("hoy22-oct-2026").
  Ademas "hoy22-oct" ya quedo viejo al dia siguiente; preferir fechas cerradas
  ("el 22-oct-2026") o quitar el "hoy".
- **T6 (requerido, tono): IDs de la auditoria citados en documentos de
  producto.** docs/04:95 ("lo borra (D-043)"), docs/05:210 y :322 ("D-026"),
  docs/05:813 ("Solucion (E-025, ...)"). El resto del repo cita "hallazgo N";
  los IDs D-xxx/E-xxx solo tienen significado dentro de esta carpeta de
  auditoria. Reemplazar por prosa o por la numeracion de hallazgos.
- **T7 (nit): README.md:77** describe README-DEPLOY como el documento para
  "hacer rollback"; tras retirar el rollback automatico, esa fila se entiende
  como el respaldo manual del seccion 6. Sugerencia: "y restaurar respaldos".
  Sin accion obligatoria.
- **T8 (nit): README-API:81**, el ejemplo de `/api/status` conserva
  `"ip":"192.168.0.8/24"` en el uplink. La prosa (README-API:124-125) ya
  explica que la IP cambia y da la actual; el ejemplo solo confunde. Opcional:
  usar `192.168.0.20/24` o un marcador `<ip-uplink>`.

Verificado sin hallazgo en este pase:

- "El AP y la web no se caen" ya no aparece en ningun archivo de producto;
  README-DEPLOY:241 y la nota de redes.go describen el rebote del AP con
  exactitud (pkill de hostapd/dnsmasq, 15-30 s, la web es otro servicio).
- "Rollback automatico" retirado (README.md:127, README-DEPLOY:274,
  README-API); queda solo el respaldo manual, que existe de verdad
  (desplegar.sh:33-38).
- 192.168.0.8 solo aparece como valor historico o como default viejo de HOST
  con la advertencia de que puede estar desactualizado (README-DEPLOY:62-63);
  docs/04:83 lo marca como fecha del 02-oct. En el ejemplo de README-API:81
  ver T8.
- wlx000c43af05e7 solo aparece como reserva/historico/candidato (docs/04:76,
  docs/05:80-82 y tabla del hallazgo 9 marcada como historica). Ningun texto
  lo presenta como uplink actual.
- Estado real post-deploy (E-032: subida AIC, IP 192.168.0.20, motivo ok)
  consistente con docs/04:83-84, docs/05:262-264 y README-DEPLOY:62-64,129,
  salvo las fechas del hallazgo T4.
- Nota de redes.go: mismo contenido en PostRedes y DelRedes, sin tildes
  (regla de strings del backend), coherente con README-DEPLOY:241.
- Verificacion de E-032: `go vet`/`go test` en verde tras editar la nota y
  `graphify update` registrado; la historia de verificacion del cambio de
  texto esta cubierta.

## 3. Veredicto

**Requiere correcciones.** Los cierres de D-040, D-042, D-043 y D-044 estan
bien sustentados y bien aplicados en los textos, y el deploy quedo verificado
en vivo (E-032). Antes de dar B-03 por cerrado hacen falta, como minimo:

1. C1 y C2: completar la tabla de resoluciones (D-041, D-046, D-047, D-037,
   D-038) y arreglar la celda de D-045.
2. T1: corregir README-DEPLOY:312-314 (el AIC no esta probado en bridge).
3. T2, T3, T4 y T5: residuo "associates", cifra de latencia de README-API,
   fechas del despliegue y espacios faltantes de docs/04.
4. T6: sacar los IDs de la auditoria (D-xxx/E-xxx) de los documentos de
   producto.

Los nits T7 y T8 pueden quedar a discrecion de la IA A en el mismo pase.
