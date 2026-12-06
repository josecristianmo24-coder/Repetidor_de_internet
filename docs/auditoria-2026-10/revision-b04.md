# Revision B-04 + B-05 · 23-oct-2026 · IA B

Alcance: (1) code-review de los 11 archivos de producto en su estado actual
tras aplicar C1-C4 y T1-T8 por la IA A; (2) revision del grafo Graphify
post-fix. No se repiten chequeos de B-01..B-03 salvo contradiccion nueva.

## B-04 · Revision de los cambios documentales de la IA A

### Verificacion de C1-C4 (correcciones estructurales)

| Hallazgo previo | Verificacion | Resultado |
| --- | --- | --- |
| C1 · tabla de resoluciones incompleta | `discrepancias.md` seccion "Actualizacion de resoluciones" ahora lista D-037, D-038, D-040..D-047 con texto de celda completo | RESUELTA |
| C2 · celda D-045 sin respaldo | Celda reescrita: chmod ejecutado y verificado en hostapd.conf + .bak, backups 644, wpa 600 (E-032); claves del repo fuera de alcance | RESUELTA |
| C3 · fecha E-032 | Encabezado `E-032 · 2026-10-23` | RESUELTA |
| C4 · "atrasaba 2 dias" en E-029 | Texto ahora "atrasaba ~1 dia" (coherente con solo un reinicio entre pruebas) | RESUELTA |

### Verificacion de T1-T8 (lenguaje)

| Hallazgo previo | Verificacion | Resultado |
| --- | --- | --- |
| T1 · README-DEPLOY:312-314 AIC presentado como probado en bridge | Texto corregido: Unisoc y RT3070 rechazan bridge; "el AIC8800D80 nunca se probó en bridge" | RESUELTA |
| T2 · residuo "associates" | Sin ocurrencias en producto | RESUELTA |
| T3 · "~0.7 s" obsoleto | README-API:75 y README-DEPLOY:190 ambos "~1.4 s (medido el 23-oct-2026 ...)" | RESUELTA |
| T4 · fechas de despliegue 22 vs 23-oct | docs/05:812,818 y README-DEPLOY:270 ahora "23-oct-2026". README.md:128 "se corrigieron el 22-oct-2026" es correcto (fecha del fix en repo, no del deploy) | RESUELTA |
| T5 · espacios faltantes tras cifras en docs/04 | Lineas :29, :63, :82-84, :187 corregidas | RESUELTA (ver NIT-01) |
| T6 · IDs de auditoria (D-xxx/E-xxx) en producto | Cero ocurrencias en los 11 archivos | RESUELTA |
| T7 · "hacer rollback" en README.md:77 | Reformulado; seccion "Rollback" de README.md:214 describe el respaldo manual de desplegar.sh, no un rollback automatico | RESUELTA |
| T8 · ejemplo JSON IP .8 | README-API:81 ahora `192.168.0.20/24` | RESUELTA |

### Verificacion de enlaces internos

Barrido automatico de todos los `[texto](ruta)` en README*.md, docs/0[0-6]*.md
y web/backend/README-API.md: cero enlaces a archivos inexistentes. Anclas a
docs/05 (#18, #19) verificadas previamente en B-03 y re-confirmadas vivas.

### Nuevos hallazgos (post-fix)

#### B-04-N1 · D-006 sigue ABIERTA pese al fix desplegado · ABIERTA

- Afirmacion: `discrepancias.md:48` y tabla :352 mantienen D-006 en
  "ABIERTA (bug confirmado)" y "Correccion de codigo pendiente de
  autorizacion del usuario".
- Evidencia: E-032 (23-oct) registra el deploy autorizado del fix; E-030
  confirma la API con deteccion por candidatos post-reinicio; la seccion
  "Actualizacion de resoluciones" ya cierra D-040 por el mismo deploy pero
  no arrastra D-006.
- Hecho vs inferencia: HECHO que el encabezado y la tabla quedaron
  desfasados respecto del deploy; la razon (se cerro D-040, no D-006) es
  inferencia plausible.
- Resolver con: pasar D-006 a RESUELTA (o "RESUELTA (desplegada)") en
  encabezado :48 y tabla :352, citando E-032, y borrar el bloque
  "Pendiente de comprobar (peticion a la IA A, serie)" del cuerpo :53-58
  (ya respondido por E-029..E-032).
- Estado: ABIERTA.

#### B-04-N2 · D-041: encabezado ABIERTA vs tabla RESUELTA · ABIERTA

- Afirmacion: encabezado :670 dice "ABIERTA"; tabla :835 y la seccion de
  resoluciones dicen "RESUELTA (inferencia corregida)".
- Evidencia: las dos lineas conviven en el mismo archivo tras los cambios
  de la IA A.
- Hecho vs inferencia: HECHO de lectura directa.
- Resolver con: alinear el encabezado :670 a RESUELTA (mismo criterio de
  texto que la tabla).
- Estado: ABIERTA.

#### B-04-NIT-01 · "hallazgo19" sin espacio en docs/04 · ABIERTA (nit)

- docs/04:88 y :92 escriben `hallazgo19` pegado; el resto del producto
  usa "hallazgo 19". Cosmetico; no altera sentido.
- Resolver con: un espacio en esas dos lineas.
- Estado: ABIERTA (nit).

### Verificado sin problemas (no rehacer)

- Contradicciones con E-030/E-032: IP de ejemplo .20, uplink
  wlxc83a35ae2b24, latencia ~1.4 s, `motivo: ok` — todos los textos de
  producto ya coinciden con el estado post-deploy.
- wlx000c43af05e7 aparece solo como reserva/historico en README.md:22,
  docs/01, docs/03, docs/04, docs/05 (incluye contadores NAT fechados);
  ningun texto lo presenta como uplink vigente.
- Rollback: ninguna afirmacion de rollback automatico en producto; el
  procedimiento manual de README.md:214-222 es correcto.
- "El AP no se cae": ya no hay afirmacion de ese tipo; textos correctos
  (~15-30 s de pkill) en README.md:127, README-DEPLOY:274, README-API:204.

## B-05 · Revision del grafo Graphify tras la actualizacion

Comando base: `graphify query` / `graphify explain` sobre
`graphify-out/graph.json` (615 nodos post-update de E-032).

### Relaciones post-fix del backend (esperado)

Confirmadas presentes y conectadas:

- `IfSubida()` (config.go:L56) ahora es **funcion**, no constante; el grafo
  la modela como tal y no existe nodo de constante hardcodeada
  `IfSubida = "wlx000c43af05e7"`. `explain IfSubida` muestra 13 conexiones
  calle-argumento reales: Estado(), SubidaInfo(), GetRedes(), GetEscanea(),
  BssidActual(), PostComando().
- `DetectarSubida()` (config.go:L32), `ExisteInterfaz()` (config.go:L45),
  `TestCandidatosSubidaOrden()` y `TestDetectarSubida()` (config_test.go)
  presentes y en la misma comunidad `service.go`.
- Consumidores en service.go, terminal.go y redes.go referenciados
  correctamente (GetRedes, GetEscanea, BssidActual, PostComando).

### Desconexion de nodos stale

- **Nodo stale "Uplink (wlx000c43af05e7)"** (concepto semantico de
  README.md, degree 4): el ID y la etiqueta siguen presentando ese dongle
  como concepto "Uplink" canonico. En el archivo actual (README.md:22) ya
  se describe como reserva. El update AST-only de E-032 (608→615 nodos)
  no re-extrae la capa semantica de docs; el nodo quedo de la corrida
  previa al fix. **Stale.**
- **Nodo stale "Rollback Automatico"** (concepto de README-DEPLOY.md):
  el texto origen ya no afirma rollback automatico (D-042 RESUELTA), pero
  el nodo semantico persiste. **Stale.**
- No se hallaron nodos de codigo del hardcodeo viejo ni del typo
  `orangepi-repiter` como hechos vigentes; D-006/D-041 aparecen como
  nodos de documentacion de auditoria (coherentes con el archivo, cuyo
  estatus es el hallazgo B-04-N1/N2).

### Nota de metodo

Solo corrio `graphify update .` (AST, sin costo de API) en E-032. Los
nodos semanticos de README/README-DEPLOY requieren una re-extraccion
completa del corpus de docs para que desaparezcan "Uplink
(wlx000c43af05e7)" y "Rollback Automatico". No es un bug de codigo del
grafo; es el costo esperado de actualizar solo la capa AST.

## Veredicto

**Requiere correcciones** (menores, de consistencia del paquete de
auditoria y del grafo; los 11 archivos de producto ya estan aptos).

Correcciones pendientes, por prioridad:

1. B-04-N1: cerrar D-006 como RESUELTA (encabezado + tabla + cuerpo) con
   cita a E-032.
2. B-04-N2: alinear encabezado de D-041 a RESUELTA.
3. B-05: re-extraccion semantica del grafo (o `graphify . --mode deep`
   completo) para eliminar los nodos stale "Uplink (wlx000c43af05e7)" y
   "Rollback Automatico".
4. B-04-NIT-01 (opcional): espacio en "hallazgo19" docs/04:88,:92.

Ninguna de estas correcciones toca texto de producto ya desplegado ni
contradice E-029..E-032; son ajustes del borde auditoria/grafos.
