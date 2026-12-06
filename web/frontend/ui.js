/* ---------- ui.js: helpers de DOM, notificaciones, avisos ---------- */

const $ = i => document.getElementById(i);

/* esc() convierte a entidades: el resultado se mete en innerHTML, asi que &
   tiene que salir como &amp; y no como & suelto. */
function esc(s) {
  return String(s == null ? '' : s).replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));
}

/* Raya larga para dato ausente. Nunca 0: 0 es un valor medido y "—" es que no
   hay valor, que son dos mensajes distintos. */
function txt(id, v) {
  $(id).textContent = (v === '' || v === null || v === undefined) ? '\u2014' : String(v);
}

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

export { $, esc, txt, av, ocultar, mostrarError };
