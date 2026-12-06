# Mandato compartido — Auditoría documental de la Orange Pi Zero 3

Fecha: 2026-10-22. Vigente para ambas instancias (IA A y IA B).
Este archivo es la fuente autoritativa de la misión. Quien lo lea no asume
nada más: todo lo necesario está aquí o en los otros archivos de esta carpeta.

---

## 1. Misión

Auditar la documentación del proyecto (README.md, README-ESTABLE.md,
README-DEPLOY.md, comandos.txt y docs/00..06) contra el **estado real de la
Orange Pi Zero 3**, corregir lo que esté desactualizado con cambios mínimos,
y después actualizar y validar el grafo de Graphify.

Objetivo de calidad: que la documentación solo afirme como vigente lo que
está confirmado, que lo histórico quede claramente marcado como histórico, y
que no se pierda contexto útil.

## 2. Contexto del proyecto

- Orange Pi Zero 3 (Allwinner H616, 4 GiB RAM), Armbian, conectada a la laptop
  por un adaptador USB-TTL.
- Repetidor WiFi: la placa se asocia a la red raíz del router (uplink, cliente
  wpa_supplicant) y a la vez emite su propio punto de acceso (hostapd + dnsmasq
  + NAT) para clientes.
- La red raíz de casa es 2.4 GHz. El repetidor puede operar su AP a 5 GHz.
- Backend Go (`web/backend/`) que solo lee estado; frontend ES6 sin build
  (`web/frontend/`); mock de desarrollo con Node (`taller-web/`, no se despliega).
- Despliegue exclusivamente por `web/desplegar.sh` desde el repo. **Nunca se
  edita código ni configuración directamente en la placa.**
- Acceso a la placa desde esta laptop: daemon de serie `opi-serial.py` que posee
  `/dev/ttyUSB0` y clientes `opi-ctl.py` / `opi-expect.py` / `opi.sh`.
- Graphify: grafo de conocimiento en `graphify-out/` (graph.json, GRAPH_REPORT.md,
  graph.html). Guía de uso en `skills/graphify/SKILL.md`.

### 2.1 Hechos de hardware comunicados por el usuario (2026-10-22)

- El dongle USB **AIC8800D80** (interfaz `wlxc83a35ae2b24`) es el uplink **en
  servicio** hoy.
- El dongle **Ralink RT3070** (interfaz histórica `wlx000c43af05e7`) sigue
  **vivo y disponible como reserva**, pero no está conectado actualmente: se
  dejó de usar porque el AIC8800D80 es mejor. La documentación debe decir esto,
  no que el RT3070 fue "descartado" para siempre.

## 3. Criterios de clasificación de afirmaciones

Toda afirmación de la documentación queda con uno de estos sellos:

| Sello | Significado |
| --- | --- |
| VERIFICADA | Confirmada contra el dispositivo o contra el código con evidencia registrada en evidencias.md |
| DESACTUALIZADA | Fue cierta, ya no lo es; hay evidencia de lo actual |
| PARCIALMENTE VIGENTE | Parte cierta, parte no; se indica qué parte |
| NO VERIFICADA | No se pudo comprobar (sin acceso, sin dato); se marca y no se corrige a ciegas |
| CONTRADICTORIA | Dos fuentes del proyecto se contradicen; va a discrepancias.md |
| HISTÓRICA | Describe un estado pasado que se conserva a propósito como memoria |

## 4. Reglas de operación

1. **Cambios mínimos.** Se corrige lo falso o ambiguo; no se reescribe estilo.
2. **La placa es frágil.** Solo lectura por serie. Prohibido: reiniciar servicios,
   parar servicios, escribir configuración, instalar paquetes, borrar, o
   cualquier operación no solicitada por el usuario. Si hace falta una comprobación
   que altere estado, se escala al usuario, no se ejecuta.
3. **Secretos y credenciales.** Las claves del proyecto existen en la
   documentación y en la placa por diseño de este laboratorio. Regla estricta
   para esta auditoría: **no copiar credenciales a archivos de coordinación,
   informes, logs ni respuestas**; referirse a ellas como "la clave del
   proyecto". No ejecutar comandos que impriman secretos.
4. **Git es solo de observación.** Se puede leer estado y diffs. Prohibido
   descartar, resetear, reescribir o hacer commit. Hay trabajo sin commitear
   en el árbol de trabajo que no es nuestro: no se pisa ni se revierte.
5. **La serie es recurso exclusivo de la IA A.** La IA B no ejecuta comandos
   contra la placa. Si necesita una comprobación serie, la escribe como
   petición en tareas.md y la IA A la ejecuta.
6. **Sin inventar.** Dato no medible o no comprobado = se marca, no se rellena.
   Prohibido afirmar "verificado" sin evidencia registrada.
7. **Graphify primero.** Antes de grep o lectura masiva de código, usar
   `graphify query/path/explain` para ubicar. Después de modificar código:
   `graphify update .`.

## 5. Protocolo de coordinación por archivos

Los archivos de esta carpeta (`docs/auditoria-2026-10/`) son el único canal:

- `tareas.md` — asignaciones y estados. La IA A asigna; quien ejecuta pone el
  resultado y cambia el estado.
- `evidencias.md` — registro append-only de comandos/lecturas y sus resultados.
- `discrepancias.md` — contradicciones abiertas, con su resolución o su
  incertidumbre explícita.
- `inventario.md` — mapa de áreas y archivos auditados.
- `informe-final.md` — consolidado final, escrito por la IA A.

Estados válidos: `PENDIENTE`, `EN CURSO`, `BLOQUEADA`, `EN REVISIÓN`,
`COMPLETADA`, `INFORMACIÓN FALSA` (afirmación desmentida) e
`INFORMACION ACTUALIZADA` (corregida en los documentos).

Ningún archivo de esta carpeta se marca COMPLETADA solo por haberse ejecutado
un comando: hace falta resultado + validación.

Los archivos de esta carpeta se pueden leer y escribir por ambas instancias,
pero **cada archivo de producto (README*, docs/0*, scripts/, web/) tiene un solo
responsable de edición designado en tareas.md**. Antes de editar un archivo,
comprobar su fecha/tamaño; si cambió desde la última lectura, detenerse y
comparar versiones.

## 6. Responsabilidades

### IA A (coordinador y auditor principal)
- Inventario inicial y verificación serie contra la placa (única con acceso serie).
- Asignar tareas, resolver discrepancias con evidencia.
- Editar los documentos de producto y ejecutar/validar la actualización de Graphify.
- Revisión final e informe definitivo. La validación final no se delega.

### IA B (auditor independiente y revisor técnico)
- Revisar la documentación de forma independiente y cuestionar afirmaciones.
- Detectar inconsistencias internas entre README, docs, scripts, configs y código.
- Revisar las evidencias de la IA A y señalar lo no suficientemente justificado.
- Revisar después los cambios documentales de la IA A y el grafo de Graphify.
- Registrarse todo en tareas.md / evidencias.md / discrepancias.md.
- **Prohibido para la IA B**: ejecutar comandos contra la placa, editar
  archivos de producto, operar con git, borrar, o dar por buena una
  afirmación sin revisar la evidencia.

## 7. Estado de partida de la auditoría

Árbol de trabajo con cambios sin commitear (no tocar): refactor del backend a
`internal/`, frontend modular en `web/frontend/`, scripts de red adaptados con
detección de interfaz por candidatos, `scripts/aic-udev.rules`,
`scripts/systemd-network/`, y hallazgo 18 en `docs/05-hallazgos-y-problemas.md`.

Hallazgos iniciales de la IA A (detalle en discrepancias.md): versión de kernel,
versión de Armbian, adaptador de uplink y nombre de interfaz desactualizados en
varios documentos; nombre de interfaz antiguo hardcodeado en el backend Go;
residuo de una sesión en `comandos.txt`.
