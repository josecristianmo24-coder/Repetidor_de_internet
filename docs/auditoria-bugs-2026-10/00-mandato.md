# Mandato — Auditoría de bugs (Orange Pi Zero 3, repetidor de internet)

Fecha: 2026-10-23. Estado: EN CURSO.

## Misión
Encontrar bugs actuales y posibles fallos en la placa y todos sus servicios:
AP, uplink, Wi-Fi USB/drivers/firmware; DHCP/DNS/NAT/routing; systemd,
procesos, scripts, tareas programadas; backend Go, API, panel web, configs;
guardado/persistencia/recuperación; seguridad/permisos/credenciales/
recursos/estabilidad; conflictos entre servicios, errores en logs, fallos
tras reiniciar.

Descubrir qué componentes existen realmente: contrastar documentación,
código, configuraciones y estado real. No limitarse a leer README.

## Reglas (del usuario)
1. Solo lectura y diagnósticos seguros. NO reiniciar placa/servicios, NO
   alterar red, NO cambiar configs, NO instalar paquetes, NO desplegar.
2. Distinguir bugs confirmados / probables / pendientes de verificar.
3. Cada hallazgo con evidencia concreta (comando, log, archivo:línea).
4. Gravedad, impacto, causa probable, corrección recomendada (sin aplicar).
5. Servicio activo no es servicio que funciona.
6. Priorizar: clientes sin Internet, AP caído, secretos expuestos, estados
   incorrectos en la API.
7. Nada inventado; sin advertencias genéricas disfrazadas de bugs.

## Trabajo de las dos IA
- IA A (coordinadora): inspección en vivo por serie (control exclusivo de
  /dev/ttyUSB0), evidencias, informe central, evaluación de hallazgos de
  IA B, decisiones finales.
- IA B (independiente): código, servicios y configs; busca bugs que la IA A
  pueda pasar por alto; cuestiona conclusiones sin evidencia; informe
  independiente en `hallazgos-ia-b.md`. Comunicación por archivos
  compartidos en esta carpeta. Canal: servidor opencode serve:4199,
  sesión ses_e99b472b3ffeSTohU5y9Zlu0sf.
- Sin edición simultánea del mismo archivo: IA A posee evidencias.md e
  informe; IA B posee hallazgos-ia-b.md y sus propias notas.

## Contexto de la auditoría previa (docs/auditoria-2026-10/)
Auditoría documental cerrada el 23-oct-2026. Hallazgos de código ya
corregidos y desplegados: hallazgo 19 (detección de uplink por candidatos,
E-025/E-032). Placa reiniciada por el usuario el 22-oct ~17:47. Binario
desplegado: compilado 23-oct-2026 05:52 (backup-deploy-20261023-055219).
Estado verificado post-deploy: uplink wlxc83a35ae2b24 arriba, AP wlan0
ssid_indep "ARRIS-72F2 2DO PISO" 5 GHz canal 36, IP uplink 192.168.0.20/24.
Esta auditoría es DE BUGS, no documental: ir al código y al estado vivo.

## Reglas operativas serie (IA A exclusiva)
- `./opi.sh "comando" [timeout]` (daemon opi-serial.py). Nunca interferir
  con el daemon. Nunca imprimir credenciales. `iw` no está en PATH de jose:
  usar /usr/sbin/iw o sudo. `sudo` funciona sin clave.
