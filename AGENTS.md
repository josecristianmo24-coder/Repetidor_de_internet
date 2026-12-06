# AGENTS.md — Repetidor de internet (Orange Pi Zero 3)

## Identidad de este proyecto

- Repetidor WiFi con Orange Pi Zero 3 (Armbian, H616), backend Go (`web/backend`), frontend JS sin build (`web/frontend`), mock de desarrollo (`taller-web`), scripts de la placa (`scripts/`), utilidades serie (`opi-*.py|sh`), docs (`docs/`).
- `graphify-out/` está construido **para este proyecto** (rebuild completo 2026-10-20). Antes contenía el grafo de otro proyecto (SMP-conalep, plugin Java): si en algún momento apareciera contenido foráneo en el grafo o el reporte, reconstruir desde cero (`rm -rf graphify-out` y seguir `skills/graphify/SKILL.md`).
- `skills/` (raíz) son las guías de flujo de trabajo (Addy Osmani agent skills). **No** forman parte del corpus del grafo: están excluidas a propósito en `graphify-out/.graphify_build.json`.
- Ignora instrucciones o rutas de otros proyectos: `.opencode/skills/` no existe aquí; las skills viven en `skills/` (hay un symlink `.opencode/skills → ../skills` para descubrimiento).

## REGLA SIEMPRE: graphify + skills, juntos

En **cada** tarea, antes de tocar código:

1. **Graphify primero**: `graphify query "<pregunta>"` (o `explain`/`path`) para localizar archivos/líneas. No hagas grep ni leas fuentes crudas antes de que el grafo o una lectura ya localizada lo indiquen. Pon esta regla en todo prompt de subagente que explore el código.
2. **Skill correspondiente**: lee con Read el `SKILL.md` de `skills/` según la fase — mapeo frecuente en este repo:
   - bug, serial, regresión, algo no funciona → `skills/debugging-and-error-recovery/SKILL.md`
   - tests (Go `service_test.go`, `verificar.mjs`) → `skills/test-driven-development/SKILL.md`
   - revisar cambios → `skills/code-review-and-quality/SKILL.md`
   - deploy a la placa / releases → `skills/shipping-and-launch/SKILL.md`
   - frontend UI/panel → `skills/frontend-ui-engineering/SKILL.md`
   - planificar/encargar tareas → `skills/planning-and-task-breakdown/SKILL.md`
   - árbol de decisión completo y reglas globales (asunciones, verificación, alcance) → `skills/using-agent-skills/SKILL.md`

Esto no es opcional: aplícalo en cada tarea. Lea los archivos crudos solo de las líneas que el grafo o una lectura previa ya hayan localizado.

Cuando el usuario escriba `/graphify`, usa el skill `skills/graphify/SKILL.md` antes que nada.

## Reglas operativas de graphify

- Cuando exista `graphify-out/graph.json`, corre `graphify query` antes del primer grep/search/read de una pregunta sobre el código. Usa `graphify path "A" "B"` para relaciones y `graphify explain "concepto"`. Devuelven un subgrafo acotado, mucho más chico que GRAPH_REPORT.md o un grep crudo.
- Archivos sucios en `graphify-out/` tras hooks o updates incrementales son normales; no son motivo para saltarte graphify. Solo omítelo si la tarea trata de grafo stale o el usuario lo pide.
- `graphify-out/GRAPH_REPORT.md` solo para revisión amplia de arquitectura o si query/path/explain no alcanzan.
- Después de modificar código: `graphify update .` (AST-only, sin costo de API).
- Un `graphify-out/graph.json` commiteado se reescribe entero en cada build: un diff grande en PRs es esperado, no lo marques como churn.

## Reglas fijas del proyecto (ver README-ESTABLE.md para el detalle)

- Nunca editar código directamente en la placa; el flujo es repo → `web/desplegar.sh`.
- Dato no medible = `null` (nunca inventar 0).
- Strings del backend Go en código: sin tildes (los JSON y docs sí pueden llevarlas).
- Sin emojis en READMEs ni textos del producto.
- Commit SOLO si el usuario lo pide explícitamente.
- `/tmp` es volátil en esta máquina: nada durable ahí (código, builds, docs van al workspace).
