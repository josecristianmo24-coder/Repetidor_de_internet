/* ---------- network.js: estado de red, diagnóstico, velocímetro ---------- */

// Latencia → nivel de alerta
function nivelNet(s) {
  if (!s.uplink)     return { ms: -1, medido: false, d: 'No hay conexión con el router de origen.' };
  if (!s.internet)   return { ms: -1, medido: false, d: 'La placa no alcanza el router de salida a Internet.' };
  if (s.dns === false) return { ms: DIAL.maxMs, medido: false, d: 'Sin resolución de nombres: los sitios no cargan aunque el enlace y el NAT sean correctos. El dial marca el tope por convenio; no es una latencia medida.' };
  const l = s.latencia_ms;
  if (typeof l !== 'number' || l < 0) return { ms: null, medido: false, d: 'Salida a Internet verificada. Latencia no medida por el backend.' };
  if (l < DIAL.corte) return { ms: l, medido: true, d: 'La salida a Internet funciona correctamente.' };
  if (l < DIAL.maxMs) return { ms: l, medido: true, d: 'La salida a Internet funciona, con retardo apreciable.' };
  return { ms: l, medido: true, d: 'La salida a Internet presenta retardos muy elevados: la aguja está en el tope.' };
}

function lecturaLatencia(r) {
  if (r.ms === null) return { n: null, txt: 'sin medir', nota: r.d };
  if (r.ms < 0)     return { n: null, txt: '\u2014',        nota: r.d };
  if (!r.medido)  return { n: null, txt: '\u2014',        nota: r.d };
  const n = Math.round(r.ms);
  return { n, txt: String(n), nota: r.ms < DIAL.corte
    ? ('Correcta, por debajo de ' + DIAL.corte + ' ms')
    : ('Alta: ' + n + ' ms de respuesta') };
}

const AP_CORTES = {
  bajada_mal: 30, bajada_warn: 60,
  snr_mal: 15, snr_warn: 25,
  jitter_mal: 30, jitter_warn: 10,
  ocupacion_warn: 0.8,
};

const SENAL_NIV = [
  { max: -60,      v: 'Buena',     c: 'ok' },
  { max: -70,      v: 'Aceptable', c: 'ok' },
  { max: -80,      v: 'Débil',     c: 'warn' },
  { max: -Infinity, v: 'Muy débil', c: 'mal' },
];

function calidadSenal(db) {
  if (isNaN(db)) return null;
  for (const n of SENAL_NIV) if (db >= n.max) return n;
  return SENAL_NIV[SENAL_NIV.length - 1];
}

function apNum(x, suf) { return (x === null || x === undefined) ? '\u2014' : (x + suf); }

function apColor(id, nivel) { $(id).className = 'ap-c' + (nivel ? ' ' + nivel : ''); }

function pintaNet(s, u) {
  const r = nivelNet(s), lec = lecturaLatencia(r);
  $('netDetalle').textContent = r.d;
  txt('hLat', lec.n === null ? '\u2014' : String(lec.n));

  const db = parseFloat(u.senal), q = calidadSenal(db);
  txt('hSen', isNaN(db) ? '\u2014' : String(Math.round(db)));
  txt('hSenTxt', q ? q.txt : 'Sin lectura');
  $('hCono').setAttribute('aria-label', 'Intensidad de la señal del router: ' + (q ? db + ' dBm, ' + q.txt.toLowerCase() : 'sin valor'));

  let cl = 'ok';
  if (r.ms !== null && (r.ms < 0 || r.ms >= DIAL.corte)) cl = 'mal';
  else if (!s.uplink) cl = 'mal';
  else if (q && q.c === 'mal') cl = 'mal';
  else if (q && q.c === 'warn') cl = 'warn';
  $('panelNet').className = 'net ' + cl;
  $('panelNet').setAttribute('aria-label', 'Conexión a Internet: ' +
    (r.ms === null ? 'salida verificada, latencia no medida' : r.ms < 0 ? 'sin salida' : Math.round(r.ms) + ' milisegundos') +
    (q ? ('; señal del router ' + q.v) : ''));
}

function apColor(id, nivel) { $(id).className = 'ap-c' + (nivel ? ' ' + nivel : ''); }

function filaAp(k, v, id) {
  return '<li><span>' + esc(k) + '</span><b' + (id ? ' id="' + id + '"' : '') + '>' + esc(v) + '</b></li>';
}

function pintaApCalidad(d, s, u) {
  const q = d.ap_calidad;
  const v = (q && q.velocidad) || {}, e = (q && q.estabilidad) || {}, k = (q && q.capacidad) || {};
  const r = nivelNet(s), db = parseFloat(u.senal), qs = calidadSenal(db);

  const caido = (k.clientes === 0);

  txt('apVelV', apNum(v.bajada, ''));
  const lec = lecturaLatencia(r);
  const latTxt = lec.n === null ? lec.txt : lec.n + ' ms';
  $('apVelL').innerHTML =
    filaAp('Subida',    apNum(v.subida, ' Mbit/s')) +
    filaAp('Latencia',  lec.txt, 'apLatV') +
    filaAp('Jitter',    apNum(v.jitter_ms, ' ms')) +
    filaAp('Negociada', apNum(v.negociada, ''));
  txt('apVelN', lec.nota);

  let nv = '';
  if (r.ms !== null && (r.ms < 0 || r.ms >= DIAL.corte)) nv = 'mal';
  else if (v.bajada !== null && v.bajada !== undefined && v.bajada < AP_CORTES.bajada_mal) nv = 'mal';
  else if (v.bajada !== null && v.bajada !== undefined && v.bajada < AP_CORTES.bajada_warn) nv = 'warn';
  apColor('apVel', nv);

  txt('apEstV', apNum((q && q.estabilidad && q.estabilidad.snr) || null, ''));
  $('apEstL').innerHTML =
    filaAp('RSSI', apNum(e.rssi, ' dBm')) +
    filaAp('Jitter', apNum(e.jitter_ms, ' ms')) +
    filaAp('Paquetes perdidos', apNum(e.perdida_pct, ' %'));
  let ne = '';
  const jt = e.jitter_ms;
  if (jt !== null && jt !== undefined && jt > AP_CORTES.jitter_mal) ne = 'mal';
  else if (jt !== null && jt !== undefined && jt > AP_CORTES.jitter_warn) ne = 'warn';
  else if (e.snr !== null && e.snr !== undefined) {
    if (e.snr < AP_CORTES.snr_mal) ne = 'mal';
    else if (e.snr < AP_CORTES.snr_warn) ne = 'warn';
  }
  if (qs) {
    txt('apEstN', qs.v + ' · ' + (u.ssid || 'sin SSID'));
    $('apEstBar').style.width = qs.pct + '%';
    if (!ne) ne = qs.c;
  } else {
    txt('apEstN', s.uplink ? 'La API no trae el valor' : 'Sin asociación al router');
    $('apEstBar').style.width = '0%';
    if (!ne) ne = 'mal';
  }
  apColor('apEst', ne);

  const oc = (k.clientes !== null && k.clientes !== undefined && k.max) ? k.clientes / k.max : null;
  txt('apCapV', (k.clientes === null || k.clientes === undefined) ? '\u2014' : (k.clientes + '/' + k.max));
  $('apCapL').innerHTML =
    filaAp('Por usuario', apNum(k.por_usuario_mbps, ' Mbit/s')) +
    filaAp('Puestos', String(k.max)) +
    filaAp('Controlador', apNum(k.ctrl, ''));
  apColor('apCap', (q && q.capacidad && q.capacidad.clientes === 0) ? 'mal' : ((oc !== null && oc >= AP_CORTES.ocupacion_warn) ? 'warn' : ''));
}

function calidadSenal(db) {
  if (isNaN(db)) return null;
  for (const n of SENAL_NIV) if (db >= n.max) return n;
  return SENAL_NIV[SENAL_NIV.length - 1];
}

function apNum(x, suf) { return (x === null || x === undefined) ? '\u2014' : (x + suf); }

function apColor(id, nivel) { $(id).className = 'ap-c' + (nivel ? ' ' + nivel : ''); }