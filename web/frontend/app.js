/* ---------- app.js: punto de entrada, sesión, navegación y consola ---------- */

import { $, esc, av, ocultar, mostrarError } from './ui.js';
import { api, en401 } from './api.js';
import { initDialsRobusto } from './dial.js';
import { estado, modo, esperar, cancelarEspera } from './network.js';
import { redes, guardarRed, borrarRed, bssidEnUso } from './redes.js';

// Variables globales de la sesion y de la consola
let reloj = null;
let CMDS = [];

// Al vencer la sesión, el que sabe pintar el login es esta capa
en401(fuera);

function fuera() {
  ['side', 'app'].forEach(x => $(x).classList.add('oculto'));
  $('login').style.display = 'grid';
  if (reloj) { clearInterval(reloj); reloj = null }
  cancelarEspera();
  av('avisoSvc', '');
  $('salida').style.display = 'none'; $('ver').style.display = 'none';
  ocultar();
}

function dentro() {
  $('login').style.display = 'none';
  ['side', 'app'].forEach(x => $(x).classList.remove('oculto'));
  modo(); estado(); cmds(); registro(); redes();
  if (!reloj) reloj = setInterval(estado, 5000);
}

/* ---------- navegación lateral ---------- */
document.querySelectorAll('#side nav a').forEach(a => a.onclick = (e) => {
  e.preventDefault();
  document.querySelectorAll('#side nav a').forEach(x => x.classList.remove('on'));
  document.querySelectorAll('.vist').forEach(x => x.classList.remove('on'));
  a.classList.add('on'); $('v-' + a.dataset.v).classList.add('on');
  if (a.dataset.v === 'registro') registro();
  if (a.dataset.focus) setTimeout(() => {
    const f = $(a.dataset.focus);
    if (f) { f.scrollIntoView({ block: 'center' }); f.focus() }
  }, 50);
});

/* ---------- acceso ---------- */
$('entrar').onclick = async () => {
  av('pwErr', ''); $('entrar').disabled = true;
  try { await api('/api/login', { method: 'POST', body: JSON.stringify({ password: $('pw').value }) }); $('pw').value = ''; dentro() }
  catch (e) { av('pwErr', e.message, 'mal') }
  finally { $('entrar').disabled = false }
};
$('pw').onkeydown = e => { if (e.key === 'Enter') $('entrar').click() };
$('salir').onclick = async () => { try { await api('/api/logout', { method: 'POST' }) } catch (e) {} fuera() };

/* ---------- redes del router ---------- */
$('rAdd').onclick = guardarRed;
$('rScan').onclick = async () => {
  $('rScan').disabled = true; av('redAviso', 'Escaneando redes…', 'av');
  try {
    const v = await api('/api/escanear', { timeoutMs: 45000 });
    if (!v.length) { av('redAviso', 'No se ve ninguna red. Escriba el SSID y la contraseña del módem nuevo y pulse Agregar.', 'mal'); $('rSsid').focus(); return }
    const sel = $('rScanList');
    sel.hidden = false;
    // El "(en uso)" se marca con el BSSID que la placa tiene asociado ahora
    // mismo, no con el primero de la lista.
    const enUso = await bssidEnUso();
    sel.innerHTML = v.map(x => `<option value="${esc(x.BSSID)}|${esc(x.SSID)}">${esc(x.SSID || '(sin nombre)')} · canal ${esc(x.Canal || '?')} · ${esc(x.Senal)} dBm${x.BSSID && x.BSSID === enUso ? ' · en uso' : ''}</option>`).join('');
    av('redAviso', 'Elija una red de la lista para copiar su nombre y su BSSID.', 'ok');
  } catch (e) {
    av('redAviso', e.message + ' Escriba el SSID y la contraseña del módem nuevo y pulse Agregar.', 'mal');
    $('rSsid').focus();
  }
  finally { $('rScan').disabled = false }
};
$('rScanList').onchange = e => {
  const [b, s] = e.target.value.split('|');
  $('rSsid').value = s || ''; $('rBssid').value = b || '';
  $('rClave').focus();
  av('redAviso', 'Datos copiados. Escriba la clave del router y pulse Agregar.', 'av');
};
$('rOcultar').onclick = () => {
  const c = $('rClave');
  c.type = c.type === 'password' ? 'text' : 'password';
  $('rOcultar').textContent = c.type === 'password' ? 'Ver' : 'Ocultar';
};

/* ---------- mantenimiento ---------- */
$('bSvc').onclick = async () => {
  if (!confirm('¿Reiniciar el servicio del repetidor?\n\nLa red se interrumpirá entre 15 y 30 segundos. Esta página permanecerá disponible.')) return;
  try { await api('/api/reiniciar', { method: 'POST' }); av('avisoSvc', 'Reinicio del servicio en curso…', 'av'); setTimeout(() => esperar('avisoSvc'), 5000) } catch (e) { av('avisoSvc', e.message, 'mal') }
};
$('bReb').onclick = async () => {
  if (!confirm('¿Apagar y encender la placa?\n\nLa placa volverá a funcionar en unos 40 segundos y esta página se interrumpirá.')) return;
  try { await api('/api/reiniciar?que=placa', { method: 'POST' }); av('avisoSvc', 'La placa se apagará. Volverá a funcionar en unos 40 segundos.', 'av') } catch (e) { av('avisoSvc', e.message, 'mal') }
};

/* ---------- consola de comandos ---------- */
/* La consola nueva es una tabla: el comando se lanza con un clic en su fila.
   No hay línea de escritura ni historial: la lista es la ayuda, y el filtro de
   arriba ocupa el lugar de la autocompletación vieja. */
async function cmds() {
  try {
    const d = await api('/api/comandos');
    CMDS = d.grupos.flatMap(g => g.comandos);
    $('ayuda').textContent = CMDS.length + ' comandos · solo lectura';
    pintaCmds($('cmdFiltro').value);
  } catch (e) {}
}

function filtrar(q) {
  q = (q || '').trim().toLowerCase();
  if (!q) return CMDS;
  return CMDS.filter(c => (c.nombre + ' ' + c.desc + ' ' + c.grupo).toLowerCase().includes(q));
}

function pintaCmds(q) {
  const r = filtrar(q);
  $('cmdBody').innerHTML = r.length
    ? r.map(c => `<tr data-id="${esc(c.id)}"><td>${esc(c.grupo)}</td><td class="mono">${esc(c.nombre)}</td><td>${esc(c.desc)}</td></tr>`).join('')
    : '<tr><td colspan="3" class="vac">Ningún comando coincide con el criterio indicado.</td></tr>';
  $('cmdBody').querySelectorAll('tr[data-id]').forEach(tr => { tr.onclick = () => correr(tr.dataset.id) });
}
$('cmdFiltro').oninput = e => pintaCmds(e.target.value);

async function correr(id) {
  const c = CMDS.find(x => String(x.id) === String(id));
  if (!c) return;
  try {
    const r = await api('/api/comando', { method: 'POST', body: JSON.stringify({ id: c.id }), timeoutMs: 60000 });
    $('salida').style.display = 'flex';
    $('salCmd').textContent = '$ ' + r.cmd;
    $('salMs').textContent = r.ms + ' ms';
    $('salTxt').textContent = r.salida || '(sin salida)';
    $('ver').style.display = 'none';
    $('salida').scrollTop = 0;
  } catch (e) { mostrarError(e.message) }
}

$('cerrarSal').onclick = () => { $('salida').style.display = 'none'; $('ver').style.display = 'block' };
$('ver').onclick = () => { $('salida').style.display = 'flex'; $('ver').style.display = 'none' };
$('copiar').onclick = async () => {
  try {
    await navigator.clipboard.writeText($('salCmd').textContent + '\n' + $('salTxt').textContent);
    $('salMs').textContent = 'copiado';
  } catch (e) { $('salMs').textContent = 'no fue posible' }
};

/* ---------- registro ---------- */
async function registro() {
  try {
    const r = await api('/api/logs');
    $('reg').textContent = r.log || '(vacío)';
    $('reg').scrollTop = $('reg').scrollHeight;
  } catch (e) {}
}
$('recargar').onclick = registro;

/* ---------- inicialización ---------- */
// Los dials esperan a que existan los elementos SVG (initDialsRobusto reintenta)
if (document.readyState === 'loading') {
  document.addEventListener('DOMContentLoaded', initDialsRobusto);
} else {
  initDialsRobusto();
}

// Sesión existente: si la hay, directo al panel; si no, al login
(async () => { try { const s = await api('/api/session'); if (s && s.autenticado) dentro(); else fuera() } catch (e) { fuera() } })();
