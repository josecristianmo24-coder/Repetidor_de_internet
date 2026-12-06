# Informe final de la auditoría

Estado: BORRADOR — se consolida al cierre (tarea A-05).

## 1. Alcance ejecutado

- Auditoría documental del repo contra el estado real de la Orange Pi Zero 3
  por serie (solo lectura).
- Corrección de documentos con cambios mínimos (decisiones del usuario
  aplicadas: D-022 psk en claro por diseño; D-042 sin rollback; D-044 textos
  del rebote del AP; D-043 pin documentado; chmod de permisos autorizado y
  ejecutado).
- Actualización y validación de Graphify.
- Revisión independiente por la IA B.
- Fix del hallazgo 19 (autorizado y desplegado; E-025/E-032).

## 2. Tareas por instancia

| Instancia | Tareas | Estado |
| --- | --- | --- |
| IA A | A-01 inventario | COMPLETADA |
| IA A | A-02 verificación serie de README/docs | COMPLETADA |
| IA A | A-03 corrección documental | COMPLETADA |
| IA A | A-04 graphify update + health check | COMPLETADA (608 nodos / 1064 aristas) |
| IA A | A-05 informe final | COMPLETADA (cierre tras B-03/B-04/B-05) |
| IA A | A-07 fix repo hallazgo 19 | COMPLETADA (fix + deploy + verificación en vivo) |
| IA B | B-01 revisión documental (2 pasos) | COMPLETADA (32 hallazgos D-008..D-039, E-024) |
| IA B | B-02 consistencia código/docs | COMPLETADA (8 hallazgos D-040..D-047) |
| IA B | B-03 revisión de evidencias y ediciones | COMPLETADA (revision-b03.md; correcciones aplicadas) |
| IA B | B-04 revisión final de ediciones | COMPLETADA (revision-b04.md; producto apto) |
| IA B | B-05 revisión del grafo | COMPLETADA (revision-b04.md; 2 nodos semánticos stale, ver §6) |

## 3. Evidencias utilizadas

Ver `evidencias.md` (E-001..E-028). Resumen por bloque:

- E-001..E-006: estado base de la placa (kernel, versiones, interfaces,
  servicios, hardcodeo del backend).
- E-007..E-011: peticiones de la IA B, primer pase.
- E-012..E-023: verificaciones serie de la IA A (consola, drivers, unidades,
  logs, privilegios, AP en aire, arranque N2/N3, permisos, hardware).
- E-024: chequeos locales de laptop (adaptador serie CP210x, permisos de
  puerto, grupo) — IA B.
- E-025: fix en repo del hallazgo 19 con TDD — IA A.
- E-026..E-028: peticiones serie 14-17 de la IA B (dominio regulatorio, wl,
  consola, phy AIC, RAM, permisos de configs).
- E-029..E-031: peticiones serie 18-21 de la IA B (rebote del AP por guardado,
  typo del servicio en el desplegado, espejo de scripts por md5, permisos de
  /tmp/wpa_supplicant.conf) y observación del reinicio/reloj de la placa.
- E-032: deploy autorizado del hallazgo 19, chmod de permisos y verificación
  post-deploy por API (uplink arriba, motivo ok).

## 4. Archivos modificados

Archivos de producto (raíz y docs):

- `README.md`: IPs reales de la placa, estado del hallazgo19 corregido
  (comandos de la consola ya usan la interfaz detectada), sin rollback.
- `README-ESTABLE.md`: redacción del puente, residuos de drivers limpiados.
- `README-DEPLOY.md`: IP de la placa, `~1.4 s` medido en `/api/status`,
  `HOST` con override documentado, `wlxc83a35ae2b24`, "ciertos" (errata),
  frases ilegibles reparadas, sin rollback, "el AP se cae 15-30 s" en vez de
  "el AP y la web no se caen", bridge reescrito, estado post-fix del
  hallazgo19.
- `comandos.txt`: 115200 en la línea del baud, IP `.20`, `cut -d'|' -f1`
  para redes.conf, residuos.
- `docs/00-mapa-de-navegacion.md`: IPs, árbol con internal/+frontend+docs/06,
  tres radios, `sshpass -e`, `/usr/sbin/iw phy` en vez de `wl -i`, nota /opt.
- `docs/01-placa-y-consola.md`: tabla de interfaces AIC, RAM con MemTotal,
  celdas de hardware marcadas no verificadas, nota de bandas del AIC.
- `docs/03-diagnostico.md`: cabecera "Relevamiento histórico" + marcas.
- `docs/04-repetidor.md`: AIC como subida, IP `.20`, tres radios, hallazgo19
  (estado corregido y desplegado) y nota del pin `uplink_if` (D-043).
- `docs/05-hallazgos-y-problemas.md`: 6b (dominio US pese a la unit), tabla
  del hallazgo9 marcada histórica, contador NAT fechado, comando de
  verificación con `/usr/sbin/iw` y la interfaz actual, "Resueltos"
  corregido, hallazgo19 con solución y deploy.
- `docs/06-mantenimiento-del-sistema.md`: hallazgo19 y verificación del
  hallazgo16 con fecha.

Archivos de código (fix del hallazgo19, E-025/E-032):

- `web/backend/internal/config/config.go`: `CandidatosSubida`,
  `DetectarSubida()`, `IfSubida()` con `uplink_if` opcional.
- `web/backend/internal/config/config_test.go`: tests RED→GREEN.
- `web/backend/internal/service/service.go`: sin constantes muertas; estado y
  `SubidaInfo()` con la detección.
- `web/backend/internal/handlers/terminal.go`: campo `Subida` con la
  resolución en ejecución.
- `web/backend/internal/handlers/redes.go`: cuatro usos migrados + nota de
  "aplicando" corregida (el AP sí se cae).
- `web/desplegar.sh`: comentario de verificación de IP corregido (el default
  HOST queda intacto; override documentado en README-DEPLOY).

Registro de la auditoría:

- `docs/auditoria-2026-10/`: mandato, inventario, tareas, evidencias
  (E-001..E-032), discrepancias (D-001..D-047 con tablas de resoluciones),
  revision-b03.md (IA B), informe-final.md (este).

## 5. Discrepancias

Ver `discrepancias.md` (D-001..D-047, con las tablas de resoluciones de la
IA A). Síntesis:

- Resueltas y corregidas en los documentos: D-001..D-005, D-007..D-011,
  D-013, D-015..D-021, D-023..D-025, D-026, D-027, D-028, D-029..D-038,
  D-040, D-042..D-047.
- Bug de código confirmado, corregido y desplegado: D-006/D-012/D-040
  (hallazgo 19; fix E-025, deploy E-032, verificado en vivo).
- Corrección de inferencia: D-041 (el typo del servicio vivió solo en HEAD;
  la placa reporta `active`).
- Incertidumbre conservada / fuera de alcance de solo lectura:
  D-011 (aproximación de tiempos de arranque, declarada como "~"),
  D-013 (propiedad del driver AIC sin probar en bridge: prueba destructiva),
  D-026 (causa de la re-fijación US pese a la unit MX: no determinable en
  solo lectura).
- Decisiones explícitas del usuario (2026-10-22): D-022 — el `psk` de la red
  raíz se mantiene en claro en docs/04 por diseño del laboratorio;
  D-042 — se quita la afirmación de rollback (no existe);
  D-044 — se corrigen los textos (el AP sí se cae al guardar);
  D-043 — se documenta que el pin `uplink_if` dura hasta el próximo guardado;
  D-045 — se ejecuta el chmod de permisos en la placa.

## 6. Limitaciones

- Acceso principal por serie; sin monitor ni red garantizada (hubo una
  ventana sin ruta a la IP del uplink y una lectura de `/api/status` que
  tardó ~18 s con el bug, E-030).
- Ninguna operación destructiva ejecutada; los cambios en la placa se
  limitaron a lo autorizado (deploy del backend y chmod de permisos).
- Trabajo sin commitear ajeno a la auditoría preservado intacto.
- Causa raíz del dominio regulatorio US pese a `regdom.service` en MX: no
  determinable con solo lectura (E-026).
- Reinicio no esperado de la placa el 22-oct-2026 ~17:47 (con el reloj
  atrasado un día al arrancar; E-029). No fue de la auditoría; queda como
  observación abierta para el usuario.
- Grafo Graphify: la capa de código está al día con el fix (B-05), pero
  quedan dos nodos semánticos stale ("Uplink (wlx000c43af05e7)" y "Rollback
  Automático") de la última re-extracción completa pre-fix. `graphify update .`
  (AST) no los toca; `graphify . --mode deep` sí, pero exige una API key LLM
  (GEMINI_API_KEY/ANTHROPIC_API_KEY/etc.) que no hay en esta sesión. Si se
  pasa la key, un `graphify . --mode deep` los elimina.
