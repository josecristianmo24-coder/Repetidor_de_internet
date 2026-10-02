/* ---------- app.js: punto de entrada, inicialización ---------- */

import { api } from '/static/api.js';
import { esc, txt, av, fuera, dentro, ocultar, mostrarError } from '/static/ui.js';
import { initDialsRobusto } from '/static/dial.js';
import { pintaNet, pintaApCalidad, agujaDesdeLectura } from '/static/network.js';
import { redes, guardarRed, borrarRed } from '/static/redes.js';

// El script está al final del body, el DOM ya está listo
initDialsRobusto();

// Variables globales
let MODO = null, modoSel = null, bandaSel = null, reloj = null, aplicando = false;
let CMDS = [], MARCA = -1, HIST = [], HP = -1;

// Elementos DOM
const $ = i => document.getElementById(i);
const esc = s => String(s == null ? '' : s).replace(/[&<>"]/g, c => ({ '&': '&', '<': '<', '>': '>', '"': '"' }[c]));
function txt(id, v) { $(id).textContent = (v === '' || v === null || v === undefined) ? '\u2014' : String(v) }
function av(el, m, t) { const a = $(el); if (!m) { a.className = 'aviso'; a.textContent = ''; return } a.className = 'aviso on ' + t; a.textContent = m }
function av(el, m, t) { const a = $(el); if (!m) { a.className = 'aviso'; a.textContent = ''; return } a.className = 'aviso on ' + t; a.textContent = m }
function fuera() {
  ['side', 'app', 'consola'].forEach(x => $(x).classList.add('oculto'));
  $('login').style.display = 'grid';
  if (reloj) { clearInterval(reloj); reloj = null } aplicando = false; ocultar();
}
function dentro() {
  $('login').style.display = 'none';
  ['side', 'app', 'consola'].forEach(x => $(x).classList.remove('oculto'));
  modo(); estado(); cmds(); registro(); redes();
  if (!reloj) reloj = setInterval(estado, 5000);
}

// Inicialización
document.addEventListener('DOMContentLoaded', () => {
  // Navegación lateral
  document.querySelectorAll('#side nav a').forEach(a => a.onclick = () => {
    document.querySelectorAll('#side nav a').forEach(x => x.classList.remove('on'));
    document.querySelectorAll('.vist').forEach(x => x.classList.remove('on'));
    a.classList.add('on'); $(('v-' + a.dataset.v)).classList.add('on');
    if (a.dataset.v === 'registro') registro();
  });

  // Login
  $('entrar').onclick = async () => {
    av('pwErr', ''); $('entrar').disabled = true;
    try { await api('/api/login', { method: 'POST', body: JSON.stringify({ password: $('pw').value }) }); $('pw').value = ''; dentro() }
    catch (e) { av('pwErr', e.message, 'mal') }
    finally { $('entrar').disabled = false }
  };
  $('pw').onkeydown = e => { if (e.key === 'Enter') $('entrar').click() };
  $('salir').onclick = async () => { try { await api('/api/logout', { method: 'POST' }) } catch (e) {} fuera() };

  // Redes
  $('rAdd').onclick = guardarRed;
  $('rScan').onclick = async () => {
    $('rScan').disabled = true; av('redAviso', 'Escaneando redes…', 'av');
    try {
      const v = await api('/api/escanear');
      if (!v.length) { av('redAviso', 'No se ve ninguna red. Acérquese al router y vuelva a intentarlo.', 'mal'); return }
      const sel = $('rScanList');
      sel.hidden = false;
      sel.innerHTML = v.map(x => `<option value="${esc(x.BSSID)}|${esc(x.SSID)}">${esc(x.SSID || '(sin nombre)')} · canal ${esc(x.Canal || '?')} · ${esc(x.Senal)} dBm${x.BSSID === (await bssidEnUso()) ? ' · en uso' : ''}</option>`).join('');
      av('redAviso', 'Elija una red de la lista para copiar su nombre y su BSSID.', 'ok');
    } catch (e) { av('redAviso', e.message, 'mal') }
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

  // Mantenimiento
  $('bSvc').onclick = async () => {
    if (!confirm('¿Reiniciar el servicio del repetidor?\n\nLa red se interrumpirá entre 15 y 30 segundos. Esta página permanecerá disponible.')) return;
    try { await api('/api/reiniciar', { method: 'POST' }); av('aviso2', 'Reinicio del servicio en curso…', 'av'); setTimeout(esperar, 5000) } catch (e) { av('aviso2', e.message, 'mal') }
  };
  $('bReb').onclick = async () => {
    if (!confirm('¿Apagar y encender la placa?\n\nLa placa volverá a funcionar en unos 40 segundos y esta página se interrumpirá.')) return;
    try { await api('/api/reiniciar?que=placa', { method: 'POST' }); av('aviso2', 'La placa se apagará. Volverá a funcionar en unos 40 segundos.', 'av') } catch (e) { av('aviso2', e.message, 'mal') }
  };

  // Inicializar dials
  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', initDialsRobusto);
  } else {
    initDialsRobusto();
  }

  // Verificar sesión
  (async () => { try { const s = await api('/api/session'); if (s && s.autenticado) dentro(); else fuera() } catch (e) { fuera() } })();
});