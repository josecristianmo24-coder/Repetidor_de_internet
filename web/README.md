# web — frontend y despliegue

Esta carpeta es lo que corre en la placa: el backend Go (`backend/`), el
frontend (`frontend/`) y el script de despliegue (`desplegar.sh`).

> Para gestionar la placa usa solo consola serie TTL, no el WiFi del AP: ver `../docs/07-protocolo-serial-y-evidencias.md`.

```
web/
├── desplegar.sh          compila (lap o placa), respalda, sube y reinicia
├── backend/              API en Go — ver backend/README-API.md
└── frontend/             la interfaz (sin build, sin dependencias externas)
    ├── index.html          página completa: markup + ids de referencia
    ├── styles.css          tema oscuro, responsive (@720px y @480px)
    ├── app.js              punto de entrada: importa los módulos y arranca
    ├── api.js              fetch con cookie de sesión y manejo de 401
    ├── ui.js               helpers de DOM, formato y notificaciones
    ├── dial.js             velocímetro de latencia (SVG, requestAnimationFrame)
    ├── network.js          pintado de estado, calidad del AP y diagnóstico
    └── redes.js            tabla de redes del router, escaneo y validación
```

## Cómo se sirve

`main.go` monta `/static/` apuntando a `/opt/orangepi-repeter/webui/frontend/`.
`index.html` carga `app.js` como módulo ES6 (`type="module"`), y éste importa
el resto. Todo es plano: no hay bundler, npm ni paso de build — se sube el
archivo tal cual.

## Reglas para modificar el frontend

1. **No romper los `id`.** El JS referencia elementos por nombre
   (`document.getElementById`); si se renombra uno, algo deja de pintarse en
   silencio. Al agregar un bloque nuevo, usar ids nuevos y agregar el pintado
   en `network.js` o `redes.js`.
2. **Sin CDN ni fuentes externas.** La web tiene que abrir cuando la placa no
   tiene internet, que es justamente el escenario de recuperación. SVG e
   iconos inline, tipografía del sistema.
3. **Dato no medible: mostrar "—" o "No comprobado", nunca 0.** El backend
   manda `null` para lo que no pudo medir; el frontend lo pinta como sin dato
   y no lo cuenta como incidencia (regla que ya aplicó al reloj y al consumo).
4. **Los colores de estado no llevan marca.** Blanco/verde/ámbar/rojo son el
   lenguaje del cono y del dial; el naranja de marca es solo cromo
   (botones, foco, menú activo).
5. **Probar con el mock antes de desplegar:**

   ```bash
   node taller-web/servidor.mjs   # http://localhost:8090 — sirve este frontend
   # escenarios: ?esc=ok|degradado|sin-subida|sin-dns|ap-caido|sin-servicio|reloj
   node taller-web/verificar.mjs  # banco de pruebas: enlace ESM, ids y pintado
   ./web/desplegar.sh             # recién cuando quedó bien
   ```

   `taller-web/` solo contiene el mock y sus pruebas; **nunca se sube a la
   placa**.

## Responsive

Dos cortes: `@720px` (apilado) y `@480px` (tipografía e inputs compactos).
Inputs a 16px mínimo (Safari iOS hace zoom con menos). Cono y velocímetro van
en flex sin media query, así que no hay forma de que se pisen entre sí.

## Desplegar

```bash
./web/desplegar.sh          # compila backend arm64 en la lap y sube todo
./web/desplegar.sh solo     # solo sube frontend (binario ya compilado)
./web/desplegar.sh placa    # compila el backend en la propia placa
```

Detalles, rollback y comprobación: `README-DEPLOY.md`.
