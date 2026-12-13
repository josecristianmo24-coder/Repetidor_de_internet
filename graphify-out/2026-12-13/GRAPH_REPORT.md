# Graph Report - repetidor de internet  (2026-12-10)

## Corpus Check
- 76 files · ~113,604 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 13 file(s) not represented in the graph (top: .service 4, (none) 2, .network 2)

## Summary
- 946 nodes · 1859 edges · 84 communities (51 shown, 33 thin omitted)
- Extraction: 91% EXTRACTED · 9% INFERRED · 0% AMBIGUOUS · INFERRED: 173 edges (avg confidence: 0.88)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `9b0efde3`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- GET /api/status
- network.js
- opi-expect.py
- README.md
- Tabla por hallazgo
- Mock servidor.mjs
- Banco de pruebas verificar.mjs
- Modelos de Datos del Backend
- handlers/terminal.go
- el
- Reglas del Frontend y Mockup
- Docs: Diagnostico y Radios
- Mockup y Vistas UI
- API: Seguridad y Motivos
- Gestion de Redes WiFi
- Despliegue y Backend Go
- Script conectar-wifi.sh
- Script iniciar-hotspot.sh
- Discrepancias
- Archivos de Configuracion
- Modos y Banda
- Regla Graphify y Skills
- Limite: Sin Puente L2
- Limite: Sin Roaming
- Script opi.sh
- Docs del Mock
- Salud del Reloj
- Consola de Solo Lectura
- Favicon WiFi
- Acceso a la Placa
- Gestores de Red
- Herramientas de Red
- Marcado H616 vs H618
- PATH del Sistema
- Sistema Armbian
- Banda y Canal del AP
- Direcciones IP del Sistema
- Hallazgo 5: band=5
- Hallazgo 2: bssid sin comillas
- Hallazgo 4: Type=oneshot
- Hallazgo 6b: Dominio Regulatorio
- Hallazgos Serie y opi.sh
- Actualizacion del Sistema con apt
- Concepto Repetidor
- Acento de Marca WCAG
- Bugs de Zona Muerta
- Deuda Resuelta
- Registro Formal de Interfaz
- Endpoints Logs y Hardware
- POST Reiniciar
- Frontend sin Build
- Evidencias
- Tareas de la IA A
- Mandato compartido — Auditoría documental de la Orange Pi Zero 3
- Revisión B-03 — Evidencias, decisiones y textos de producto
- D-040..D-047 · Resoluciones de la IA A (2026-10-22, peticiones 18-21)
- limiter
- Informe final de la auditoría
- B-04 · Revision de los cambios documentales de la IA A
- backend/service.go
- Hallazgos IA B — Auditoría de bugs (Orange Pi Zero 3)
- backend/config.go
- Evidencias — auditoría de bugs (IA A)
- Informe final — Auditoría de bugs (Orange Pi Zero 3)
- Inventario de la auditoría
- Mandato — Auditoría de bugs (Orange Pi Zero 3, repetidor de internet)
- service/service.go
- main.go
- Registro de tareas — auditoría de bugs
- scripts/netwatch.sh
- clock-http.sh
- auth
- testing.T
- ReiniciarRepeter
- net/http.ResponseWriter
- Revision independiente — Reparacion integral de bugs 2026-10 (IA B)
- Estaciones
- limiter
- C. Scripts de red
- 07 — Protocolo de conexión y evidencias (informe científico)
- opi-consola.sh
- scripts/salud-uplink.sh
- config/config.go
- actualizar-desde-github.sh

## God Nodes (most connected - your core abstractions)
1. `Discrepancias` - 52 edges
2. `Run()` - 33 edges
3. `Evidencias` - 33 edges
4. `Tabla por hallazgo` - 25 edges
5. `Hallazgos IA B — Auditoría de bugs (Orange Pi Zero 3)` - 22 edges
6. `JsonResp()` - 21 edges
7. `Estado()` - 19 edges
8. `LeerModo()` - 18 edges
9. `JsonResp()` - 18 edges
10. `IfSubida()` - 17 edges

## Surprising Connections (you probably didn't know these)
- `6. Siguientes pasos sugeridos (para la IA A, serie)` --references--> `ReiniciarRepeter()`  [INFERRED]
  docs/auditoria-bugs-2026-10/revision-reparaciones-ia-b.md → web/backend/internal/service/service.go
- `R-03 · BAJA · `ReiniciarRepeter` sin test y sin observabilidad` --references--> `ReiniciarRepeter()`  [INFERRED]
  docs/auditoria-bugs-2026-10/revision-reparaciones-ia-b.md → web/backend/internal/service/service.go
- `Observaciones (evidencia)` --references--> `esperar()`  [INFERRED]
  docs/07-protocolo-serial-y-evidencias.md → web/frontend/network.js
- `D-042 · Rollback automático documentado en tres archivos, sin implementación en ningún commit · ABIERTA` --references--> `esperar()`  [INFERRED]
  docs/auditoria-2026-10/discrepancias.md → web/frontend/network.js
- `Relaciones post-fix del backend (esperado)` --references--> `TestDetectarSubida()`  [INFERRED]
  docs/auditoria-2026-10/revision-b04.md → web/backend/internal/config/config_test.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Arranque por niveles N2–N4** — docs_04_repetidor_script_conectar_wifi, docs_04_repetidor_script_iniciar_hotspot, docs_04_repetidor_servicio_webui, docs_04_repetidor_arranque_por_niveles [EXTRACTED 1.00]
- **Arranque por Niveles N1–N4** — readme_arranque_por_niveles_concept, readme_orangepi_repeter_service_concept, readme_orangepi_webui_service_concept, readme_uplink_concept, readme_ap_concept [EXTRACTED 1.00]
- **Cadena del Puente Serie** — docs_02_opi_serial_concept, docs_02_opi_ctl_concept, opi_expect, docs_02_opi_sh_concept, docs_02_fifo_arquitectura_concept [EXTRACTED 1.00]
- **Contrato de /api/status** — web_backend_readme_api_endpoint_status, web_backend_readme_api_ap_calidad, web_backend_readme_api_reloj_estado, web_backend_readme_api_diagnostico, web_frontend_index_panel_estado [EXTRACTED 1.00]
- **diagnostico: la web como puerta de entrada** — web_backend_readme_api_diagnostico, taller_web_readme_diagnostico_motivos, web_frontend_index_panel_recuperacion, web_frontend_index_vista_login [EXTRACTED 1.00]
- **Gestión de redes del router** — web_backend_readme_api_endpoint_redes, web_frontend_index_redes_router_ui, taller_web_readme_redes_api_alta_baja [EXTRACTED 1.00]
- **Regla del dato no medible en frontend y backend** — taller_web_readme_regla_dato_no_medible, web_backend_readme_api_ap_calidad, web_backend_readme_api_reloj_estado, web_readme_reglas_frontend [EXTRACTED 1.00]
- **Conjunto de Reglas de Oro** — readme_reglas_de_oro_concept, readme_dato_no_medible_concept, readme_lista_blanca_concept, readme_deploy_independencia_concept [EXTRACTED 1.00]
- **Toolchain de Despliegue** — web_desplegar, readme_backend_go_concept, readme_deploy_estructura_placa_concept, readme_rollback_concept [EXTRACTED 1.00]
- **Las 3 Puertas de Entrada** — readme_puertas_de_entrada_concept, readme_web_ui_concept, docs_01_consola_serie_concept, comandos_entrar_placa_concept [EXTRACTED 1.00]
- **Decisión de referencia visual del mockup** — orange_pi_zero_3_repeater_dashboard_mockup, taller_web_readme_referencia_visual_mockup, web_readme_reglas_frontend [INFERRED 0.75]
- **Web como Puerta de Recuperación** — readme_web_ui_concept, readme_diagnostico_concept, readme_deploy_independencia_concept, readme_arranque_por_niveles_concept [INFERRED 0.85]
- **Salud DNS por socket tras el hallazgo 12** — docs_05_hallazgos_y_problemas_hallazgo_dnsmasq_port_0, web_backend_readme_api_endpoint_status, taller_web_readme_criterio_velocimetro [INFERRED 0.85]

## Communities (84 total, 33 thin omitted)

### Community 0 - "GET /api/status"
Cohesion: 0.10
Nodes (21): Arranque por niveles N2–N4, scripts/conectar-wifi.sh (nivel 2), scripts/iniciar-hotspot.sh (nivel 3), Hallazgo 17: sin red raíz la placa quedaba inalcanzable, Hallazgo 3: chequeo de éxito falso por IP vieja, Hallazgo 1: ctrl_interface rompe la asociación, Hallazgo 12: port=0 en dnsmasq sin DNS, Hallazgo 11: pendientes no resueltos (+13 more)

### Community 1 - "network.js"
Cohesion: 0.07
Nodes (71): E.1 `api.js` — AbortController, E.2 Timeouts por flujo, E.3 `estado()` sin solaparse (M4), E.4 `pintaApCalidad` con `max` null (B6), E.5 `modo()` con try/catch, E. Frontend, alExpirar(), api() (+63 more)

### Community 2 - "opi-expect.py"
Cohesion: 0.11
Nodes (17): do_send(), do_wait(), main(), read_file(), clean(), log_since(), log_size(), main() (+9 more)

### Community 3 - "README.md"
Cohesion: 0.09
Nodes (46): Comandos de Acceso Rápido, Lado Laptop (repo), Lado Placa (/opt/orangepi-repeter), docs/00 — Mapa de Navegación, Servicios Systemd, Consola Serie (TTL), Hardware Orange Pi Zero 3, docs/01 — Placa y Consola (+38 more)

### Community 4 - "Tabla por hallazgo"
Cohesion: 0.12
Nodes (24): Comprobaciones de arranque (tras reboot de validación), Estado de las reparaciones — auditoría de bugs 2026-10, Qué hizo cada IA, Tabla por hallazgo, 1. Build y tests, 2. Verificacion por correccion, R-02 · BAJA · `validaIndep` no rechaza `#` ni comillas simples, BorrarSesionesDeIP() (+16 more)

### Community 5 - "Mock servidor.mjs"
Cohesion: 0.09
Nodes (16): apCalidad(), base(), CANALES, CATALOGO, clientes(), CMD, diagnostico(), ESPERA_APLICANDO (+8 more)

### Community 6 - "Banco de pruebas verificar.mjs"
Cohesion: 0.09
Nodes (12): ce, cookies, cw, erroresConsola, fallos, idsHtml, memo, mock (+4 more)

### Community 7 - "Modelos de Datos del Backend"
Cohesion: 0.12
Nodes (25): R-05 · FYI · `models.Station` con tag `json:"signal"` sigue en el codigo, ActividadInfo, APConfig, APInfo, APQuality, BandaConfig, CapacidadInfo, ConsumoInfo (+17 more)

### Community 8 - "handlers/terminal.go"
Cohesion: 0.25
Nodes (5): Comando, Comando, Atoi(), Run(), RunOK()

### Community 9 - "el"
Cohesion: 0.29
Nodes (8): attrsDe(), avisos, claseDe(), el(), getElementById(), navs, textoInicial(), vistas

### Community 10 - "Reglas del Frontend y Mockup"
Cohesion: 0.20
Nodes (10): Datos inventados del mockup, Dependencias CDN del mockup, Telemetría simulada con Math.random, bloque ap_calidad, Regla del dato no medible, Verificación del SVG por muestreo de píxeles, verificar.mjs (banco de pruebas del frontend), bloque ap_calidad del backend (+2 more)

### Community 11 - "Docs: Diagnostico y Radios"
Cohesion: 0.29
Nodes (7): 03 — Diagnóstico (documento), Tres radios WiFi de la Orange Pi, Limitaciones conocidas, Reparto de radios (subida / AP / repuesto), Hallazgo 6: sin RTC y NTP bloqueado, Fallo DKMS: ARCH=aarch64 vs arm64, Fallo gcc: -fmin-function-alignment=8

### Community 12 - "Mockup y Vistas UI"
Cohesion: 0.33
Nodes (6): Mockup estático del dashboard (referencia visual), Pestañas del mockup (Estado, Red, Clientes, Diagnósticos), Referencia visual tomada del mockup, index.html (frontend real), Vistas del frontend (Estado, AP, Modo, Sistema, Registro, Consola), Responsive (cortes 720px y 480px)

### Community 13 - "API: Seguridad y Motivos"
Cohesion: 0.33
Nodes (6): diagnostico.motivo (tabla de motivos), Autenticación y sesiones, Bloque diagnostico de /api/status, Seguridad del backend, Bloque de recuperación (por dónde entrar / pasos), Vista de login con pista 10.42.0.1:8080

### Community 14 - "Gestion de Redes WiFi"
Cohesion: 0.40
Nodes (5): SSID único con BSSID pineado, Hallazgo 13: BSSID anclado en la notebook, Alta/baja/escaneo de redes (recuperado de julio), Endpoints de redes del router, UI de redes del router (Sistema)

### Community 15 - "Despliegue y Backend Go"
Cohesion: 0.40
Nodes (5): orangepi-webui.service (nivel 4), Toolchain de Go en la placa, Arquitectura del backend Go, desplegar.sh (lap / solo / placa), Estructura de la carpeta web

### Community 16 - "Script conectar-wifi.sh"
Cohesion: 0.50
Nodes (7): aviso(), es_end0(), es_wlx(), kv(), log(), conectar-wifi.sh script, wait_assoc()

### Community 17 - "Script iniciar-hotspot.sh"
Cohesion: 0.62
Nodes (6): aviso(), die(), es_wlx(), kv(), log(), iniciar-hotspot.sh script

### Community 18 - "Discrepancias"
Cohesion: 0.04
Nodes (51): D-001 · Kernel 6.18.33 · ABIERTA, D-002 · Versión de Armbian 26.5.1 · ABIERTA, D-003 · Adaptador de uplink y nombre de interfaz · ABIERTA, D-004 · IP del uplink 192.168.0.8 · ABIERTA, D-005 · Residuo de sesión en comandos.txt · ABIERTA, D-006 · Interfaz hardcodeada en el backend Go · RESUELTA (desplegada), D-007 · "Todo verificado contra la placa" · ABIERTA, D-008 · Chip del WiFi interno "XR829" · ABIERTA (+43 more)

### Community 19 - "Archivos de Configuracion"
Cohesion: 0.67
Nodes (3): Archivos de configuración, Hallazgo 16: valores con espacios en modo.conf, Archivos en disco del sistema

### Community 20 - "Modos y Banda"
Cohesion: 0.67
Nodes (3): Modos mismo_ssid y ssid_indep, Endpoints de modo y banda, UI de modo y banda (radios mismo_ssid/ssid_indep, 5g/24g)

### Community 51 - "Evidencias"
Cohesion: 0.06
Nodes (32): E-001 · 2026-10-22 · serie (opi.sh) · kernel y uptime, E-002 · 2026-10-22 · serie (opi.sh) · sistema, red y servicios, E-003 · 2026-10-22 · serie (opi.sh) · hardware USB y asociación, E-004 · 2026-10-22 · repo · residuo en comandos.txt, E-005 · 2026-10-22 · repo · hardcodeo de la interfaz de uplink en el backend, E-006 · 2026-10-22 · serie (opi.sh) · PATH sin iw para usuario normal, E-007 · 2026-10-22 · laptop (local) · baud real de la sesión serie, E-008 · 2026-10-22 · repo (local) · cifras del backend y del frontend (+24 more)

### Community 52 - "Tareas de la IA A"
Cohesion: 0.13
Nodes (14): A-01 · Inventario inicial del proyecto y del dispositivo · COMPLETADA, A-02 · Verificación serie de las afirmaciones de los README · COMPLETADA, A-03 · Corrección documental con cambios mínimos · COMPLETADA, A-04 · Actualización de Graphify y validación · COMPLETADA, A-05 · Revisión final y informe · COMPLETADA, A-07 · Fix en repo del hallazgo 19 · COMPLETADA (fix + deploy), B-01 · Revisión independiente de la documentación · COMPLETADA, B-02 · Revisión de consistencia código/docs · COMPLETADA (+6 more)

### Community 53 - "Mandato compartido — Auditoría documental de la Orange Pi Zero 3"
Cohesion: 0.17
Nodes (11): 1. Misión, 2.1 Hechos de hardware comunicados por el usuario (2026-10-22), 2. Contexto del proyecto, 3. Criterios de clasificación de afirmaciones, 4. Reglas de operación, 5. Protocolo de coordinación por archivos, 6. Responsabilidades, 7. Estado de partida de la auditoría (+3 more)

### Community 54 - "Revisión B-03 — Evidencias, decisiones y textos de producto"
Cohesion: 0.40
Nodes (4): 1. Coherencia E-029..E-032 vs D-040..D-047, 2. Hallazgos de la revision de textos (cambio de producto de esta ronda), 3. Veredicto, Revisión B-03 — Evidencias, decisiones y textos de producto

### Community 56 - "limiter"
Cohesion: 0.16
Nodes (8): limiter, sesion, sesiones, limiter, MarcaExito(), newLimiter(), PermiteIntento(), newSesiones()

### Community 57 - "Informe final de la auditoría"
Cohesion: 0.25
Nodes (7): 1. Alcance ejecutado, 2. Tareas por instancia, 3. Evidencias utilizadas, 4. Archivos modificados, 5. Discrepancias, 6. Limitaciones, Informe final de la auditoría

### Community 58 - "B-04 · Revision de los cambios documentales de la IA A"
Cohesion: 0.12
Nodes (15): B-04-N1 · D-006 sigue ABIERTA pese al fix desplegado · ABIERTA, B-04-N2 · D-041: encabezado ABIERTA vs tabla RESUELTA · ABIERTA, B-04-NIT-01 · "hallazgo19" sin espacio en docs/04 · ABIERTA (nit), B-04 · Revision de los cambios documentales de la IA A, B-05 · Revision del grafo Graphify tras la actualizacion, Desconexion de nodos stale, Nota de metodo, Nuevos hallazgos (post-fix) (+7 more)

### Community 59 - "backend/service.go"
Cohesion: 0.17
Nodes (27): APCalidad(), Atoi(), atoi(), BitrateMbps(), CanalAFrec(), Clientes(), Diagnostico(), diagnosticoAPCaido() (+19 more)

### Community 60 - "Hallazgos IA B — Auditoría de bugs (Orange Pi Zero 3)"
Cohesion: 0.09
Nodes (22): Alcance cubierto, Areas que no pude cubrir (limitaciones de esta pasada), Comprobaciones serie que pido a la IA A (numeradas, copiables), Graphify usado, Hallazgos IA B — Auditoría de bugs (Orange Pi Zero 3), IA-B-01 · ap.seguridad filtra wpa_passphrase del AP en /api/status · CRITICA · Confirmado, IA-B-02 · Command injection en modo.conf via source de bash al guardar red/indep · ALTA · Confirmado (vector de código; explotación no ejecutada), IA-B-03 · EscribirKV reescribe modo.conf con permisos 0644 (mundo legible) · ALTA · Confirmado (+14 more)

### Community 61 - "backend/config.go"
Cohesion: 0.26
Nodes (10): ModoConfig, DefaultModo(), DetectarSubida(), EscribirIndep(), EscribirKV(), EscribirModo(), IfSubida(), LeerKV() (+2 more)

### Community 62 - "Evidencias — auditoría de bugs (IA A)"
Cohesion: 0.15
Nodes (12): E-A01 · 2026-10-23 06:42 · serie · estado base tras el reinicio del usuario, E-A02 · 2026-10-23 · serie · reloj: clock-http falla, timesyncd salva, E-A03 · 2026-10-23 · serie · wait-online falla en cada activación, E-A04 · 2026-10-23 · serie · stack de red y supervisión de procesos, E-A05 · 2026-10-23 · serie · NAT y forwarding, E-A06 · 2026-10-23 · serie · servicios escuchando y SSH, E-A07 · 2026-10-23 · serie · configs dnsmasq/hostapd y cron, E-A08 · 2026-10-23 · serie · wpa_supplicant.conf se recrea en cada arranque (+4 more)

### Community 63 - "Informe final — Auditoría de bugs (Orange Pi Zero 3)"
Cohesion: 0.17
Nodes (11): 1. Qué revisó cada IA y qué se ejecutó realmente, 2. Bugs por gravedad, 3. Hallazgos exclusivos y colaboración, 4. Áreas no verificadas, 5. Riesgos prioritarios y siguientes pasos (decisión del usuario), 6. Trazabilidad, ALTA, BAJA (+3 more)

### Community 64 - "Inventario de la auditoría"
Cohesion: 0.25
Nodes (7): Inventario de la auditoría, Área 1 — Documentos de raíz, Área 2 — Documentos numerados, Área 3 — Código y scripts del repo (verificación de consistencia, no reescritura), Área 4 — Dispositivo (Orange Pi Zero 3), Área 5 — Graphify, Área fuera de alcance

### Community 65 - "Mandato — Auditoría de bugs (Orange Pi Zero 3, repetidor de internet)"
Cohesion: 0.29
Nodes (6): Contexto de la auditoría previa (docs/auditoria-2026-10/), Mandato — Auditoría de bugs (Orange Pi Zero 3, repetidor de internet), Misión, Reglas (del usuario), Reglas operativas serie (IA A exclusiva), Trabajo de las dos IA

### Community 66 - "service/service.go"
Cohesion: 0.17
Nodes (18): atoi(), CanalAFrec(), Diagnostico(), diagnosticoAPCaido(), diagnosticoOK(), diagnosticoServicioDetenido(), diagnosticoSinAsociacion(), diagnosticoSinDNS() (+10 more)

### Community 67 - "main.go"
Cohesion: 0.16
Nodes (7): CargarHash(), errorJSON(), RequiereAuth(), main(), porMetodo(), sinCache(), TestSinCachePoneNoStore()

### Community 68 - "Registro de tareas — auditoría de bugs"
Cohesion: 0.50
Nodes (3): IA A, IA B, Registro de tareas — auditoría de bugs

### Community 69 - "scripts/netwatch.sh"
Cohesion: 0.39
Nodes (8): kv(), log(), num(), PATH, sget(), netwatch.sh script, sset(), vigilar()

### Community 71 - "auth"
Cohesion: 0.40
Nodes (5): auth(), clampLatencia(), cookie(), ctx(), json()

### Community 72 - "testing.T"
Cohesion: 0.21
Nodes (13): TestCanalesPorBanda(), APActivo(), APCalidad(), BitrateMbps(), rendimientoDesdeContadores(), TestAPActivoPorSalida(), TestAPCalidadCapacidadConClientes(), TestAPCalidadCapacidadSinClientes() (+5 more)

### Community 73 - "ReiniciarRepeter"
Cohesion: 0.21
Nodes (12): A. Verificacion automatica, B. Re-check de R-01 / R-02 / R-03, D. `web/desplegar.sh` (M8), F.1 `netwatch.sh` + `netwatch.timer`, F.2 `clock-http.sh` + `clock-http.service`, F.3 `orangepi-repeter.service`, F. Units y scripts nuevos, G. Resumen de la segunda revision (+4 more)

### Community 74 - "net/http.ResponseWriter"
Cohesion: 0.07
Nodes (80): RedRouter, GetSession(), PostLogin(), PostLogout(), GetSession(), PostLogin(), PostLogout(), ErrorResponse() (+72 more)

### Community 75 - "Revision independiente — Reparacion integral de bugs 2026-10 (IA B)"
Cohesion: 0.22
Nodes (8): 4. Hallazgos de revision, 5. Resumen de confirmaciones, 6. Siguientes pasos sugeridos (para la IA A, serie), R-01 · MEDIA · limiter: el tope barre TODAS las IPs (incluida la atacante), R-03 · BAJA · `ReiniciarRepeter` sin test y sin observabilidad, R-04 · BAJA · doble restart en el flujo del frontend al guardar indep, R-06 · FYI · GetModo sigue exponiendo `pass_indep` en claro, Revision independiente — Reparacion integral de bugs 2026-10 (IA B)

### Community 76 - "Estaciones"
Cohesion: 0.33
Nodes (6): 3. Regresiones buscadas (ninguna critica), Estaciones(), ParseEstaciones(), ParseHostapdSta(), TestParseEstaciones(), TestParseHostapdSta()

### Community 77 - "limiter"
Cohesion: 0.15
Nodes (8): sesiones, BorrarSesion(), CrearSesion(), errorJSON(), newSesiones(), RequiereAuth(), SesionDe(), SesionValida()

### Community 78 - "C. Scripts de red"
Cohesion: 0.33
Nodes (6): C.1 `kv()` con sed (A1), C.2 `es_wlx` y uplink_if (M1), C.3 Permisos de secretos (A3/A4), C.4 power_save (M7), C.5 Quoting residual, C. Scripts de red

### Community 140 - "07 — Protocolo de conexión y evidencias (informe científico)"
Cohesion: 0.25
Nodes (7): 07 — Protocolo de conexión y evidencias (informe científico), Hipótesis y contraste, Observaciones (evidencia), Procedimiento rápido (serie, sin IPs fijas), Qué NO hacer, Registro de cierre de discrepancias, Regla de oro

### Community 141 - "opi-consola.sh"
Cohesion: 0.71
Nodes (6): key(), need_session(), PATH, opi-consola.sh script, shot(), sud()

### Community 142 - "scripts/salud-uplink.sh"
Cohesion: 0.43
Nodes (7): kv(), log(), num(), PATH, sget(), salud-uplink.sh script, sset()

### Community 147 - "config/config.go"
Cohesion: 0.13
Nodes (19): ModoConfig, E-025 · 2026-10-22 · repo (sin deploy) · fix del hallazgo 19 autorizado por el usuario, CanalDefecto(), CanalValido(), DefaultModo(), DetectarSubida(), EscribirIndep(), EscribirKV() (+11 more)

## Knowledge Gaps
- **73 isolated node(s):** `PATH`, `PATH`, `PATH`, `repetidor`, `scripts/iniciar-hotspot.sh (nivel 3)` (+68 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 365 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **33 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Tabla por hallazgo` connect `Tabla por hallazgo` to `testing.T`, `ReiniciarRepeter`, `Estaciones`, `network.js`?**
  _High betweenness centrality (0.121) - this node is a cross-community bridge._
- **What connects `PATH`, `PATH`, `PATH` to the rest of the system?**
  _73 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `GET /api/status` be split into smaller, more focused modules?**
  _Cohesion score 0.09523809523809523 - nodes in this community are weakly interconnected._
- **Why does `esperar()` connect `network.js` to `Discrepancias`, `07 — Protocolo de conexión y evidencias (informe científico)`?**
  _High betweenness centrality (0.068) - this node is a cross-community bridge._
- **Should `network.js` be split into smaller, more focused modules?**
  _Cohesion score 0.0710868079289132 - nodes in this community are weakly interconnected._
- **Why does `estado()` connect `network.js` to `Tabla por hallazgo`?**
  _High betweenness centrality (0.062) - this node is a cross-community bridge._
- **Should `opi-expect.py` be split into smaller, more focused modules?**
  _Cohesion score 0.1111111111111111 - nodes in this community are weakly interconnected._