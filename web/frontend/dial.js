/* ---------- dial.js: velocímetro / dial de latencia ---------- */
// Escala 0–100 ms, avance en raíz cuadrada para repartir mejor valores bajos.
// Dos dials idénticos: 'd' (Punto de acceso) y 'h' (héroe de Estado).

const DIAL = { cx: 100, cy: 100, r: 66, abre: 120, maxMs: 100, corte: 60 };
const MARCAS = [0, 20, 40, 60, 80, 100];

const posMs = v => Math.sqrt(Math.min(Math.max(v, 0), DIAL.maxMs) / DIAL.maxMs);
const angMs = v => -DIAL.abre + 2 * DIAL.abre * posMs(v);
const pt = (r, a) => [
  DIAL.cx + r * Math.cos((a - 90) * Math.PI / 180),
  DIAL.cy + r * Math.sin((a - 90) * Math.PI / 180)
];

function arco(r, a0, a1) {
  const [x0, y0] = pt(r, a0), [x1, y1] = pt(r, a1);
  return `M${x0.toFixed(2)} ${y0.toFixed(2)}A${r} ${r} 0 ${a1 - a0 > 180 ? 1 : 0} 1 ${x1.toFixed(2)} ${y1.toFixed(2)}`;
}

function linea(r0, r1, a) {
  const [x0, y0] = pt(r0, a), [x1, y1] = pt(r1, a);
  return `M${x0.toFixed(2)} ${y0.toFixed(2)}L${x1.toFixed(2)} ${y1.toFixed(2)}`;
}

function initDial(p) {
  const bien = $(p + 'Bien'), mal = $(p + 'Mal'), ticks = $(p + 'Ticks'), labs = $(p + 'Labs'), agujaEl = $(p + 'Aguja');
  if (!bien || !mal || !ticks || !labs || !agujaEl) {
    console.warn('initDial(' + p + '): faltan elementos SVG');
    return;
  }
  try {
    bien.setAttribute('d', arco(DIAL.r, -DIAL.abre, angMs(DIAL.corte)));
    mal.setAttribute('d', arco(DIAL.r, angMs(DIAL.corte), DIAL.abre));
  } catch (e) {
    console.error('initDial(' + p + '): error en arco', e);
    return;
  }
  let t = '';
  for (let a = -DIAL.abre; a <= DIAL.abre; a += 15) t += '<path class="tick" d="' + linea(DIAL.r + 6, DIAL.r + 10, a) + '"/>';
  document.getElementById(p + 'Ticks').innerHTML = t;
  // Marcas mayores con números: 0, 20, 40, 60, 80, 100
  let l = '';
  for (const v of MARCAS) {
    const a = angMs(v);
    const [x1, y1] = pt(DIAL.r + 6, a), [x2, y2] = pt(DIAL.r + 12, a);
    let s = '<path class="tick-g" d="M' + x1.toFixed(2) + ' ' + y1.toFixed(2) + ' L' + x2.toFixed(2) + ' ' + y2.toFixed(2) + '"/>';
    const [xt, yt] = pt(DIAL.r + 18, a);
    const strong = (v === 0 || v === 100) ? ' tick-label-strong' : '';
    s += '<text x="' + xt.toFixed(1) + '" y="' + (yt + 4).toFixed(1) + '" class="tick-label' + strong + '" text-anchor="middle" dominant-baseline="middle">' + v + '</text>';
    l += s;
  }
  document.getElementById(p + 'Labs').innerHTML = l;
  aguja[p] = { actual: angMs(0), meta: angMs(0), tween: null };
  dibujaAguja(p, aguja[p].actual);
}

const aguja = {};

function dibujaAguja(p, a) {
  $(p + 'Aguja').setAttribute('transform', 'rotate(' + a.toFixed(2) + ' ' + DIAL.cx + ' ' + DIAL.cy + ')');
}

function mueveAguja(p, ms, ya) {
  const e = aguja[p];
  if (!e) return;
  e.meta = angMs(ms);
  if (ya) { e.actual = e.meta; dibujaAguja(p, e.actual); e.tween = null; return }
  if (!e.tween) e.tween = requestAnimationFrame(() => pasoAguja(p));
}

function pasoAguja(p) {
  const e = aguja[p], d = e.meta - e.actual;
  if (Math.abs(d) < 0.04) { e.actual = e.meta; e.tween = null }
  else e.actual += d * 0.13;
  dibujaAguja(p, e.actual);
  if (e.tween) e.tween = requestAnimationFrame(() => pasoAguja(p));
}

function agujaDesdeLectura() {
  for (const p of ['d', 'h']) {
    const t = $(p === 'd' ? 'apLatV' : 'hLat').textContent.trim();
    if (t === '\u2014') { mueveAguja(p, DIAL.maxMs, true); continue }
    const n = parseFloat(t);
    mueveAguja(p, isNaN(n) ? 0 : n, true);
  }
}

function initDialsRobusto() {
  const requeridos = ['hBien', 'hMal', 'hTicks', 'hLabs', 'hAguja', 'dBien', 'dMal', 'dTicks', 'dLabs', 'dAguja'];
  const faltantes = requeridos.filter(id => !document.getElementById(id));
  if (faltantes.length > 0) {
    setTimeout(initDialsRobusto, 50);
    return;
  }
  initDial('d');
  initDial('h');
}