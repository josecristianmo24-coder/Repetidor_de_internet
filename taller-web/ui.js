/* ---------- ui.js: helpers de UI, notificaciones, diálogos ---------- */

const $ = i => document.getElementById(i);

function esc(s) { return String(s == null ? '' : s).replace(/[&<>"]/g, c => ({ '&': '&', '<': '<', '>': '>', '"': '"' }[c])) }

function txt(id, v) { $(id).textContent = (v === '' || v === null || v === undefined) ? '\u2014' : String(v) }

function av(el, msg, tipo) {
  const a = $(el);
  if (!msg) { a.className = 'aviso'; a.textContent = ''; return }
  a.className = 'aviso on ' + tipo; a.textContent = msg;
}

function ocultar() {
  document.querySelectorAll('.aviso').forEach(a => { a.className = 'aviso'; a.textContent = '' });
}

function mostrarError(t) {
  $('salida').style.display = 'flex';
  $('salCmd').textContent = '$ error'; $('salMs').textContent = ''; $('salTxt').textContent = t;
  $('ver').style.display = 'none';
}