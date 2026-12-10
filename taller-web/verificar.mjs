// Banco de pruebas del frontend (web/frontend) contra el mock taller-web/servidor.mjs.
//
//   node taller-web/verificar.mjs
//
// Copia el frontend a un directorio temporal con package.json {"type":"module"}
// (Node trata los .js como CommonJS por defecto) y ahí importa app.js, que
// arrastra a los demás módulos.
//
// Qué valida:
//   1. Enlace ESM completo: todos los import/export de los 6 módulos resuelven.
//   2. Contrato JS <-> HTML: todo id que el JS toca EXISTE en index.html
//      (getElementById lanza si el id no está; los ids que crea innerHTML
//      deben aparecer en el HTML pintado).
//   3. Flujo real: sesión -> login -> dentro() -> pintado de estado/comprobaciones/
//      fichas/consola/redes/modo, navegación de vistas, filtros, comandos, avisos.
//   4. Sin rechazos de promesa, sin console.error/warn.

import { readFile, copyFile, writeFile, mkdtemp, rm } from 'node:fs/promises';
import { spawn } from 'node:child_process';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const PUERTO = 8091;
const BASE = `http://localhost:${PUERTO}`;
const SERVIDOR = fileURLToPath(new URL('./servidor.mjs', import.meta.url));

async function preparar() {
  const fe = fileURLToPath(new URL('../web/frontend/', import.meta.url));
  const tmp = await mkdtemp(join(tmpdir(), 'repeter-verify-')) + '/';
  for (const f of ['index.html', 'app.js', 'ui.js', 'api.js', 'dial.js', 'network.js', 'redes.js']) {
    await copyFile(join(fe, f), join(tmp, f));
  }
  await writeFile(join(tmp, 'package.json'), '{"type":"module"}');
  return tmp;
}
const DIR = await preparar();

const fallos = [];
const notas = [];
function ok(cond, msg) { if (cond) notas.push('  ok  ' + msg); else fallos.push('FALLO: ' + msg) }

// ---------------------------------------------------------------- DOM simulado
const html = await readFile(DIR + 'index.html', 'utf8');
const idsHtml = new Set([...html.matchAll(/id="([^"]+)"/g)].map(m => m[1]));

function attrsDe(id) {
  for (const m of html.matchAll(/<([a-z0-9]+)((?:[^>"]|"[^"]*")*)>/g)) {
    if (new RegExp(`id="${id}"`).test(m[2])) return m[2];
  }
  return '';
}
function claseDe(attrs) {
  const m = attrs.match(/class="([^"]*)"/);
  return m ? m[1] : '';
}

const memo = new Map();
function textoInicial(id) {
  const m = html.match(new RegExp(`<[^>]*id="${id}"[^>]*>([^<]*)<`));
  return m ? m[1].trim() : '';
}
function el(id, cls) {
  if (memo.has(id)) return memo.get(id);
  const set = new Set((cls !== undefined ? cls : claseDe(attrsDe(id))).split(/\s+/).filter(Boolean));
  const e = {
    id, style: {}, dataset: {}, value: '', type: 'password', hidden: false, disabled: false, checked: false,
    textContent: textoInicial(id), _html: '', scrollTop: 0, scrollHeight: 500, parentElement: null,
    get innerHTML() { return this._html },
    set innerHTML(v) { this._html = String(v) },
    get className() { return [...set].join(' ') },
    set className(v) { set.clear(); String(v).split(/\s+/).filter(Boolean).forEach(c => set.add(c)) },
    classList: {
      add: (...c) => c.forEach(x => set.add(x)),
      remove: (...c) => c.forEach(x => set.delete(x)),
      toggle: (c, f) => { const on = f === undefined ? !set.has(c) : !!f; on ? set.add(c) : set.delete(c); return on },
      contains: c => set.has(c),
    },
    setAttribute(k, v) { this['_a_' + k] = String(v) },
    getAttribute(k) { return this['_a_' + k] ?? null },
    addEventListener() {}, focus() {}, blur() {}, closest() { return null },
    getBoundingClientRect: () => ({ width: 100, height: 100, top: 0, left: 0 }),
    querySelectorAll(sel) {
      const attr = sel.includes('data-borrar') ? 'data-borrar' : 'data-id';
      const clave = sel + '\u0000' + this._html;
      if (this._qsc && this._qsc.clave === clave) return this._qsc.filas;
      const filas = [...this._html.matchAll(new RegExp(`${attr}="([^"]*)"`, 'g'))].map(m => {
        const r = { dataset: {}, onclick: null };
        r.dataset[attr === 'data-borrar' ? 'borrar' : 'id'] = m[1];
        return r;
      });
      this._qsc = { clave, filas };
      return filas;
    },
    querySelector() { return null },
  };
  memo.set(id, e);
  return e;
}
// radios: parentElement es la etiqueta <label>
['mMismo', 'mIndep', 'b5g', 'b24g', 'uUsb', 'uEth', 'sWifi', 'sWifiEth', 'sEth'].forEach(id => { el(id).parentElement = el(id + '_label', '') });

const navs = [...html.matchAll(/<a data-v="(\w+)"([^>]*)>/g)].map(m => {
  const a = el('nav_' + m[1], claseDe(m[2]));
  a.dataset.v = m[1];
  return a;
});
const vistas = [...new Set(
  [...html.matchAll(/class="vist[^"]*"\s+id="(v-\w+)"/g)].map(m => m[1])
    .concat([...html.matchAll(/id="(v-\w+)"[^>]*class="vist/g)].map(m => m[1]))
)].map(id => el(id));
const avisos = ['pwErr', 'redAviso', 'avisoModo', 'avisoSvc'].map(id => el(id));

let idsTocados = 0;
globalThis.document = {
  readyState: 'complete',
  getElementById(id) {
    if (!idsHtml.has(id)) {
      // IDs creados dinámicamente por innerHTML (p. ej. apLatV): válidos si
      // algún elemento pintado ya los contiene.
      const dinamico = [...memo.values()].some(e => e._html.includes(`id="${id}"`));
      if (!dinamico) throw new Error('ID INEXISTENTE EN index.html: #' + id);
    }
    idsTocados++;
    return el(id);
  },
  querySelectorAll(sel) {
    if (sel === '#side nav a') return navs;
    if (sel === '.vist') return vistas;
    if (sel === '.aviso') return avisos;
    return [];
  },
  querySelector() { return null },
  addEventListener() {},
};

globalThis.requestAnimationFrame = cb => setTimeout(() => cb(Date.now()), 0);
globalThis.confirm = () => false;
Object.defineProperty(globalThis, 'navigator', { value: { clipboard: { writeText: async () => {} } }, configurable: true });
const erroresConsola = [];
const ce = console.error.bind(console), cw = console.warn.bind(console);
console.error = (...a) => { erroresConsola.push(a.join(' ')); ce(...a) };
console.warn = (...a) => { erroresConsola.push(a.join(' ')); cw(...a) };
const rechazos = [];
process.on('unhandledRejection', e => rechazos.push(e));

// ------------------------------------------------- fetch con cookies de sesión
// Tarro de cookies: el mock manda por separado la sesión y la del escenario, y
// si solo se conservara la última se perdería la sesión (401 en el resto).
const cookies = new Map();
const peticiones = [];
const fetchReal = globalThis.fetch;
function cabeceraCookies() {
  return [...cookies].map(([k, v]) => `${k}=${v}`).join('; ');
}
globalThis.fetch = async (url, opts = {}) => {
  const h = new Headers(opts.headers || {});
  const c = cabeceraCookies();
  if (c) h.set('Cookie', c);
  if (String(url).includes('/api/modo') && (opts.method || 'GET') === 'POST') {
    peticiones.push({ url: String(url), cuerpo: String(opts.body || '') });
  }
  const r = await fetchReal(new URL(url, BASE), { ...opts, headers: h });
  const sc = (r.headers.getSetCookie && r.headers.getSetCookie()) || [];
  for (const raw of sc) {
    const [par] = raw.split(';');
    const i = par.indexOf('=');
    const k = par.slice(0, i).trim(), v = decodeURIComponent(par.slice(i + 1).trim());
    if (v === '' || /Max-Age=-\d/.test(raw)) cookies.delete(k); else cookies.set(k, v);
  }
  return r;
};

// ---------------------------------------------------------------- mock server
const mock = spawn('node', [SERVIDOR, String(PUERTO)], { stdio: 'ignore' });
for (let i = 0; i < 50; i++) {
  try { await fetchReal(BASE + '/api/session'); break } catch { await new Promise(r => setTimeout(r, 100)) }
}
const espera = ms => new Promise(r => setTimeout(r, ms));

try {
  // ---------------------------------------------------------- fase A: arranque
  await import(pathToFileURL(join(DIR, 'app.js')).href);
  await espera(400);
  ok(el('login').style.display === 'grid', 'arranque sin sesión: login visible');
  ok(el('side').classList.contains('oculto'), 'arranque sin sesión: lateral oculto');
  ok(el('app').classList.contains('oculto'), 'arranque sin sesión: panel oculto');
  ok(el('hTicks').innerHTML.includes('tick'), 'dials inicializados (marcas dibujadas)');
  ok((html.match(/cono-rayo/g) || []).length === 8, 'los dos conos tienen sus 4 rayos (8 en total)');
  ok(html.includes('A45 45 0 0 1'), 'cono con el arco de radio 45');

  // ---------------------------------------------------------- fase B: login
  el('pw').value = 'josecri.24';
  await el('entrar').onclick();
  await espera(900);
  ok(el('login').style.display === 'none', 'login correcto: pantalla de acceso fuera');
  ok(!el('side').classList.contains('oculto'), 'login correcto: lateral visible');
  ok(!el('app').classList.contains('oculto'), 'login correcto: panel visible');

  const chk = el('chkBody').innerHTML;
  ok(chk.includes('Conexión al router') && chk.includes('Reloj del sistema'), 'tabla de comprobaciones pintada');
  ok(chk.includes('Servicio del repetidor') && chk.includes('en marcha') && !chk.includes('active'),
    'servicio en frase humana, sin el token crudo de la API');
  ok(/fx (ok|err|no|warn|nc)/.test(chk), 'badges de estado presentes');
  ok(el('hLat').textContent !== '', 'ficha de latencia con lectura');
  ok(el('hSen').textContent === el('fSen').textContent && el('hSen').textContent !== '', 'dBm del héroe y de la ficha coinciden');
  ok(/^\d+$/.test(el('fCli').textContent), 'ficha de clientes con número: ' + el('fCli').textContent);
  ok(el('fEstado').textContent !== '', 'ficha de estado general: ' + el('fEstado').textContent);
  ok(/^punto (ok|err|warn)$/.test(el('pt').className), 'punto del pie: ' + el('pt').className);
  ok(el('ptTxt').textContent !== '', 'texto del pie: ' + el('ptTxt').textContent);
  ok(el('latBody').innerHTML.length > 20, 'panel lateral de incidencias pintado');
  ok(el('netDetalle').textContent !== '—', 'detalle del héroe: ' + el('netDetalle').textContent);
  ok(/^net (ok|mal|warn)$/.test(el('panelNet').className), 'clase del héroe: ' + el('panelNet').className);
  ok((el('hAguja').getAttribute('transform') || '').startsWith('rotate'), 'aguja del héroe colocada');
  ok((el('dAguja').getAttribute('transform') || '').startsWith('rotate'), 'aguja del dial de AP colocada');
  ok(el('apVelL').innerHTML.includes('id="apLatV"'), 'fila de latencia del AP con id apLatV');
  ok(el('apVelV').textContent !== '', 'velocidad del AP: ' + el('apVelV').textContent);
  ok(el('apEstBar').style.width !== undefined && el('apEstBar').style.width !== '', 'barra de señal con ancho');
  ok(/^-?\d+$/.test(el('apEstV').textContent), 'estabilidad con RSSI numérico (no guion): ' + el('apEstV').textContent);
  ok(el('apEstL').innerHTML.includes('Señal/ruido (SNR)'), 'estabilidad con la fila de SNR');
  ok(el('cmdBody').innerHTML.includes('data-id'), 'consola: filas de comandos pintadas');
  ok(el('ayuda').textContent.includes('comandos'), 'consola: contador: ' + el('ayuda').textContent);
  ok(el('redBody').innerHTML !== '', 'redes: tabla pintada');
  ok(el('modoActual').textContent !== '—', 'modo actual: ' + el('modoActual').textContent);
  ok(el('bandaActual').textContent !== '—', 'banda actual: ' + el('bandaActual').textContent);
  ok(el('bandaActual2').textContent !== '—', 'banda actual 2: ' + el('bandaActual2').textContent);
  ok(el('noPuente').textContent !== '—', 'aviso de puente presente');
  ok(el('reg').textContent.length > 5, 'registro pintado (' + el('reg').textContent.length + ' caracteres)');
  ok(el('mMismo').checked || el('mIndep').checked, 'radio de modo marcado');
  ok(el('b5g').checked || el('b24g').checked, 'radio de banda marcado');
  ok(el('uUsb').checked && !el('uEth').checked, 'uplink por defecto: Adaptador USB');
  ok(el('sWifi').checked, 'salida por defecto: solo Wi-Fi AP');
  ok(el('uUsbIf').innerHTML.includes('value="auto"') && el('uUsbIf').innerHTML.includes('wlxc83a35ae2b24'),
    'selector de dongle con auto y los USB detectados');
  ok(el('ethEstado').textContent.includes('Sin cable'), 'estado del cable pintado: ' + el('ethEstado').textContent);
  ok(el('mMismo').checked ? el('mMismo').parentElement.classList.contains('on') : el('mIndep').parentElement.classList.contains('on'), 'etiqueta de modo resaltada');
  ok(el('aplicar').disabled === true, 'Aplicar deshabilitado sin cambios');
  ok(el('notaCambio').textContent === 'Configuración aplicada', 'nota: ' + el('notaCambio').textContent);
  ok(typeof el('recup').hidden === 'boolean', 'panel de recuperación gestionado sin error');
  notas.push('  --  panel recuperación: hidden=' + el('recup').hidden + ' título="' + el('recupTitulo').textContent + '"');

  // ---------------------------------------------------------- fase C: navegación
  for (const a of navs) {
    a.onclick({ preventDefault() {} });
    const vista = el('v-' + a.dataset.v);
    const encendidas = vistas.filter(v => v.classList.contains('on'));
    ok(encendidas.length === 1 && encendidas[0] === vista, 'navegación a "' + a.dataset.v + '" enciende solo su vista');
  }

  // ---------------------------------------------------------- fase D: consola
  const totalFilas = [...el('cmdBody').innerHTML.matchAll(/data-id=/g)].length;
  el('cmdFiltro').oninput({ target: { value: 'zzzz' } });
  ok(el('cmdBody').innerHTML.includes('Ningún comando coincide'), 'filtro sin resultados muestra aviso');
  el('cmdFiltro').oninput({ target: { value: '' } });
  const filasTras = [...el('cmdBody').innerHTML.matchAll(/data-id=/g)].length;
  ok(filasTras === totalFilas && totalFilas > 0, 'filtro vacío restaura las ' + totalFilas + ' filas');

  const primera = el('cmdBody').querySelectorAll('tr[data-id]')[0];
  ok(typeof primera.onclick === 'function', 'consola: filas con manejador de clic');
  await primera.onclick();
  await espera(300);
  ok(el('salida').style.display === 'flex', 'comando: panel de salida abierto');
  ok(el('salCmd').textContent.startsWith('$'), 'comando: cabecera ' + el('salCmd').textContent);
  ok(el('salTxt').textContent.length > 0, 'comando: salida con texto');
  ok(el('ver').style.display === 'none', 'comando: botón Ver oculto durante la salida');
  el('cerrarSal').onclick();
  ok(el('salida').style.display === 'none' && el('ver').style.display === 'block', 'cerrar salida reabre el botón Ver');
  el('ver').onclick();
  ok(el('salida').style.display === 'flex', 'Ver salida vuelve a abrir el panel');
  el('cerrarSal').onclick();

  // ---------------------------------------------------------- fase E: modo y banda
  // En el navegador, marcar un radio desmarca a los demás (mismo name); aquí hay
  // que simularlo para que selBanda()/selModo() vean el estado real.
  const marcaRadio = id => {
    const grupo = ['mMismo', 'mIndep'].includes(id) ? ['mMismo', 'mIndep'] : ['b5g', 'b24g'];
    grupo.forEach(x => { el(x).checked = (x === id) });
    el(id).onchange();
  };
  const actual = el('bandaActual').textContent.includes('2.4') ? '24g' : '5g';
  const otro = actual === '5g' ? 'b24g' : 'b5g';
  marcaRadio(otro);
  ok(el('aplicar').disabled === false, 'cambiar la banda habilita Aplicar');
  ok(el('notaCambio').textContent === 'Cambios pendientes', 'nota de cambio pendiente');
  marcaRadio(actual === '5g' ? 'b5g' : 'b24g');
  ok(el('aplicar').disabled === true, 'volver al valor vigente deshabilita Aplicar');

  // ---- canal: la lista depende de la banda y arma cambios pendientes
  const canalVigente = el('bCanal').value;
  ok(canalVigente !== '', 'canal vigente pintado: ' + canalVigente);
  marcaRadio(otro);
  const opciones = el('bCanal').innerHTML;
  const canalesEsperados = otro === 'b24g'
    ? ['1', '6', '11']
    : ['36', '40', '44', '48', '149', '153', '157', '161', '165'];
  ok(canalesEsperados.every(c => opciones.includes('value="' + c + '"')),
    'canales de ' + otro + ' en el selector');
  ok(!opciones.includes('value="52"'), 'el selector no ofrece canales DFS');
  el('bCanal').value = otro === 'b24g' ? '6' : '44';
  el('bCanal').onchange();
  ok(el('aplicar').disabled === false, 'cambiar solo el canal habilita Aplicar');
  marcaRadio(actual === '5g' ? 'b5g' : 'b24g');
  el('bCanal').value = canalVigente;
  el('bCanal').onchange();
  ok(el('aplicar').disabled === true, 'volver al canal vigente deshabilita Aplicar');

  // ---- uplink y rol del puerto Ethernet: combinaciones incompatibles
  el('uEth').checked = true; el('uUsb').checked = false; el('uEth').onchange();
  ok(el('sWifiEth').disabled && el('sEth').disabled,
    'con uplink Ethernet se deshabilitan las salidas cableadas');
  ok(el('sWifi').checked, 'con uplink Ethernet la salida queda en Wi-Fi');
  ok(el('uUsbIf').disabled, 'con uplink Ethernet el selector de dongle se deshabilita');
  el('uUsb').checked = true; el('uEth').checked = false; el('uUsb').onchange();
  ok(!el('sWifiEth').disabled && !el('sEth').disabled,
    'con uplink USB se habilitan las salidas cableadas');
  el('sWifiEth').checked = true; el('sWifi').checked = false; el('sEth').checked = false;
  el('sWifiEth').onchange();
  ok(el('aplicar').disabled === false, 'cambiar el rol Ethernet habilita Aplicar');
  el('sWifi').checked = true; el('sWifiEth').checked = false; el('sWifi').onchange();
  ok(el('aplicar').disabled === true, 'volver a la salida vigente deshabilita Aplicar');

  el('verClave').onclick();
  ok(el('iPass').type === 'text' && el('verClave').textContent === 'Ocultar', 'verClave muestra la clave');
  el('verClave').onclick();
  ok(el('iPass').type === 'password' && el('verClave').textContent === 'Ver', 'verClave vuelve a ocultar');

  // validación de Aplicar sin red independiente activa (no llega al servidor)
  marcaRadio('mIndep');
  el('iSsid').value = ''; el('iPass').value = '';
  await el('aplicar').onclick();
  ok(el('avisoModo').textContent.includes('nombre de la red'), 'Aplicar valida el SSID: ' + el('avisoModo').textContent);
  marcaRadio('mMismo');
  el('avisoModo').className = 'aviso'; el('avisoModo').textContent = '';

  // ---------------------------------------------------------- fase F: redes
  el('rOcultar').onclick();
  ok(el('rClave').type === 'text', 'rOcultar muestra la clave');
  el('rOcultar').onclick();
  ok(el('rClave').type === 'password', 'rOcultar vuelve a ocultar');

  await el('rScan').onclick();
  await espera(400);
  ok(el('rScanList').hidden === false, 'escanear despliega la lista');
  ok(el('rScanList').innerHTML.includes('<option'), 'escanear rellena opciones');
  el('rScanList').onchange({ target: { value: 'aa:bb:cc:dd:ee:ff|MiRed' } });
  ok(el('rSsid').value === 'MiRed' && el('rBssid').value === 'aa:bb:cc:dd:ee:ff', 'selección copia SSID y BSSID');
  ok(el('redAviso').textContent.includes('Datos copiados'), 'aviso de copia');

  el('rSsid').value = '';
  await el('rAdd').onclick();
  ok(el('redAviso').textContent.includes('Falta el nombre'), 'guardar valida el SSID vacío');

  // mantenimiento: confirm()=false no debe llegar al servidor ni lanzar
  await el('bSvc').onclick();
  await el('bReb').onclick();
  ok(el('avisoSvc').textContent === '', 'mantenimiento cancelado sin efectos');

  await el('recargar').onclick();
  ok(el('reg').textContent.length > 5, 'recargar registro OK');

  // -------------------------------------- fase G: servicio detenido, de punta a punta
  // El reloj de 5 s repinta solo; se cambia el escenario del mock y se espera
  // un ciclo para comprobar que la tabla y el panel de arriba dicen lo mismo.
  await fetch(BASE + '/?esc=sin-servicio');
  await espera(6500);
  const chk2 = el('chkBody').innerHTML;
  ok(chk2.includes('Servicio del repetidor') && chk2.includes('detenido'),
    'tabla: servicio en frase humana con el escenario caído');
  ok(chk2.includes('fx no'), 'tabla: fila de servicio con badge Incorrecto');
  ok(el('recupTitulo').textContent.includes('detenido'),
    'panel superior con su propio mensaje: ' + el('recupTitulo').textContent);
  ok(el('recupTitulo').textContent !== 'Todo correcto', 'el panel superior ya no dice Todo correcto');
  ok(!chk2.includes('>inactive<'), 'la tabla nunca muestra el token inactive');

  // ---------------------------------------------------------- fase H: POST con canal
  // Va al final a proposito: el POST deja ESPERA_APLICANDO armado en el mock y
  // un temporizador de espera() pendiente; el proceso termina justo despues.
  el('bCanal').value = '40';
  el('bCanal').onchange();
  el('sWifiEth').checked = true; el('sWifi').checked = false; el('sEth').checked = false;
  el('sWifiEth').onchange();
  await el('aplicar').onclick();
  await espera(200);
  const envio = peticiones.filter(p => p.url.includes('/api/modo')).pop();
  ok(!!envio, 'POST /api/modo enviado al aplicar el canal');
  ok(envio && envio.cuerpo.includes('"canal":"40"'),
    'el POST incluye el canal elegido: ' + (envio && envio.cuerpo));
  ok(envio && envio.cuerpo.includes('"uplink_tipo":"usb"') && envio.cuerpo.includes('"salida_ap":"wifi_eth"'),
    'el POST incluye uplink y salida AP: ' + (envio && envio.cuerpo));

  // ---------------------------------------------------------- informe
  ok(rechazos.length === 0, 'sin promesas rechazadas' + (rechazos.length ? ': ' + rechazos.map(e => e && e.message).join(' | ') : ''));
  ok(erroresConsola.length === 0, 'sin console.error/warn' + (erroresConsola.length ? ': ' + erroresConsola.join(' | ') : ''));
  notas.push('  --  ids del HTML tocados por el JS: ' + idsTocados);
} catch (e) {
  fallos.push('EXCEPCIÓN: ' + (e && e.stack || e));
} finally {
  mock.kill();
  await rm(DIR, { recursive: true, force: true });
}

for (const n of notas) console.log(n);
console.log('');
if (fallos.length) {
  for (const f of fallos) console.log(f);
  console.log(`\n${fallos.length} fallo(s).`);
  process.exit(1);
}
console.log(`TODO CORRECTO (${notas.length} comprobaciones).`);
process.exit(0);
