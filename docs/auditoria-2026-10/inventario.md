# Inventario de la auditoría

Actualizado: 2026-10-22 por IA A. Responsable = quién edita; revisor = quién cuestiona.

## Área 1 — Documentos de raíz

| Archivo | Contenido | Responsable de edición | Revisor |
| --- | --- | --- | --- |
| `README.md` | Presentación, estado actual, niveles, web UI, estructura | IA A | IA B |
| `README-ESTABLE.md` | Coordenadas fijas, puertas de entrada, reglas de oro | IA A | IA B |
| `README-DEPLOY.md` | Procedimiento de despliegue y rollback | IA A | IA B |
| `comandos.txt` | Referencia rápida de comandos | IA A | IA B |

## Área 2 — Documentos numerados

| Archivo | Contenido | Responsable | Revisor |
| --- | --- | --- | --- |
| `docs/00-mapa-de-navegacion.md` | Mapa y puertas de entrada | IA A | IA B |
| `docs/01-placa-y-consola.md` | Hardware y cableado serie | IA A | IA B |
| `docs/02-herramientas.md` | Scripts opi-* y bugs corregidos | IA A | IA B |
| `docs/03-diagnostico.md` | Diagnóstico histórico del repeater viejo | IA A | IA B |
| `docs/04-repetidor.md` | Topología y estado de adaptadores | IA A | IA B |
| `docs/05-hallazgos-y-problemas.md` | Registro de hallazgos (incl. hallazgo 18: AIC8800D80) | IA A | IA B |
| `docs/06-mantenimiento-del-sistema.md` | Mantenimiento de sistema | IA A | IA B |

## Área 3 — Código y scripts del repo (verificación de consistencia, no reescritura)

| Componente | Nota de auditoría | Responsable |
| --- | --- | --- |
| `web/backend/internal/config/config.go` | `IfSubida` hardcodeado; verificar contra interfaz real | IA A |
| `web/backend/internal/service/service.go` | idem | IA A |
| `web/backend/internal/handlers/redes.go`, `terminal.go` | usan `config.IfSubida` en comandos `iw` | IA A |
| `scripts/conectar-wifi.sh`, `iniciar-hotspot.sh` | ya prueban candidatos `wlxc83a35ae2b24` y `wlx000c43af05e7` | solo lectura |
| `scripts/aic-udev.rules`, `scripts/systemd-network/` | material nuevo sin commitear; verificar documentación | solo lectura |
| `taller-web/` | mock; usa nombres de interfaz antiguos como datos inventados | solo lectura |
| `web/desplegar.sh` | HOST y rutas; verificar contra IP real | IA A |

## Área 4 — Dispositivo (Orange Pi Zero 3)

Solo la IA A accede por serie (`opi.sh` / daemon `opi-serial.py`). Piezas a verificar:

- `/etc/armbian-release` (versión), `uname -r` (kernel)
- `lsusb` + `iw dev` + `ip -4 addr` (adaptadores e interfaces)
- `systemctl is-active` / `is-enabled` de `orangepi-repeter` y `orangepi-webui`
- `/opt/orangepi-repeter/configs/` (`modo.conf`, `redes.conf` 600, `webauth.conf`)
- `/opt/orangepi-repeter/webui/backend/` (fuente y binario desplegados vs repo)
- `journalctl -u orangepi-repeter`, `/var/log/repetidor.log`
- zona horaria, regdom, hostapd.conf generado

## Área 5 — Graphify

| Pieza | Nota |
| --- | --- |
| `graphify-out/graph.json` | grafo actual (rebuild completo 2026-10-20, 473 nodos al consultar) |
| `graphify-out/GRAPH_REPORT.md` | reporte de auditoría del grafo |
| `graphify-out/.graphify_build.json` | exclusiones (skills/ excluido a propósito) |
| Actualización | `graphify update .` tras validar docs; luego revisión IA B |

## Área fuera de alcance

- `AGENTS.md`, `skills/`, `.opencode/`, esta carpeta de auditoría: se leen, no se
  auditan como producto.
- Trabajo sin commitear existente: se documenta, no se revierte.
