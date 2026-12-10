/* ---------- network.js: estado de la red, diagnóstico, modo y banda ---------- */

import { $, esc, txt, av } from './ui.js';
import { api } from './api.js';
import { DIAL, agujaDesdeLectura } from './dial.js';

/* Configuración vigente: la trae modo() y la leen las comprobaciones
   (rango DHCP, IP del AP). Si aun no llego, se pintan rayas, no ceros. */
let MODO = null;
let aplicando = false;
let timerEspera = null;

/* Canales del AP por banda. Es el mismo conjunto que valida el backend
   (config.CanalesPorBanda): si /api/modo los trae, manda esa lista; esto es
   solo el respaldo para pintar antes de la primera respuesta.
   5 GHz: medidos en wlan0 con iw list el 2026-12-09, habilitados y sin DFS.
   2.4 GHz: los tres que no se solapan. */
const CANALES = {
  '5g': ['36', '40', '44', '48', '149', '153', '157', '161', '165'],
  '24g': ['1', '6', '11'],
};
const CANAL_DEFECTO = { '5g': '36', '24g': '11' };

/* Latencia → nivel de alerta */
function nivelNet(s) {
  if (!s.uplink)     return { ms: -1, medido: false, d: 'No hay conexión con el router de origen.' };
  if (!s.internet)   return { ms: -1, medido: false, d: 'La placa no alcanza el router de salida a Internet.' };
  if (s.dns === false) return { ms: DIAL.maxMs, medido: false, d: 'Sin resolución de nombres: los sitios no cargan aunque el enlace y el NAT sean correctos. El dial marca el tope por convención; no es una latencia medida.' };
  const l = s.latencia_ms;
  if (typeof l !== 'number' || l < 0) return { ms: null, medido: false, d: 'Salida a Internet verificada. Latencia no medida por el backend.' };
  if (l < DIAL.corte) return { ms: l, medido: true, d: 'La salida a Internet funciona correctamente.' };
  if (l < DIAL.maxMs) return { ms: l, medido: true, d: 'La salida a Internet funciona, con retardo apreciable.' };
  return { ms: l, medido: true, d: 'La salida a Internet presenta retardos muy elevados: la aguja está en el tope.' };
}

/* Cuando el reloj falla, la columna de detalle debe decir por que, no repetir
   la hora que ya se sabe que esta mal. Se compara contra el reloj del equipo
   que esta mirando la pagina, que es la unica referencia disponible: la placa no
   envia hora de referencia y no hay contra que verificarla. */
function detalleReloj(s) {
  if (s.reloj_ok) return s.hora || '\u2014';
  if (!s.hora) return 'Sin hora informada';
  // Sin uplink no hay contra que comparar: eso no es un reloj malo, es una
  // comprobacion que no se pudo hacer, asi que se dice eso y no se acusa a nadie.
  if (s.reloj_estado === 'sin_referencia')
    return 'No se pudo comprobar sin conexión a Internet. La hora que ve aquí es la de la placa: ' + s.hora;
  // El backend envia "YYYY-MM-DD HH:MM:SS CST". El sufijo de zona no es
  // reconocible para Date.parse, asi que se leen los campos sueltos.
  const m = s.hora.match(/^(\d{4})-(\d{2})-(\d{2})[ T](\d{2}):(\d{2}):(\d{2})/);
  if (!m) return 'Formato de hora no reconocido: ' + s.hora;
  const t = new Date(+m[1], +m[2] - 1, +m[3], +m[4], +m[5], +m[6]).getTime();
  const dif = Math.round(Math.abs(Date.now() - t) / 60000);
  if (dif < 1) return 'Sin sincronizar: la diferencia con este equipo es de menos de 1 min';
  if (dif < 60) return 'Sin sincronizar: difiere ' + dif + ' min';
  if (dif < 1440) return 'Sin sincronizar: difiere ' + Math.round(dif / 60) + ' h';
  return 'Sin sincronizar: difiere ' + Math.round(dif / 1440) + ' día' + (Math.round(dif / 1440) > 1 ? 's' : '');
}

/* systemctl is-active devuelve tokens (active, inactive, failed...). La tabla
   muestra una frase humana por estado, nunca el token tal cual: "inactive" en
   la fila no le dice a nadie nada. Los estados transitorios (arrancando,
   deteniéndose) no son avería; lo no comprobable tampoco. */
function estadoServicio(e) {
  switch (e) {
    case 'active':       return { ok: true,  t: 'en marcha' };
    case 'activating':   return { ok: true,  t: 'arrancando' };
    case 'deactivating': return { ok: true,  t: 'deteniéndose' };
    case 'inactive':     return { ok: false, t: 'detenido' };
    case 'failed':       return { ok: false, t: 'con error' };
    case 'not-found':    return { ok: false, t: 'no está instalado' };
    case null:
    case undefined:
    case '':             return { ok: null,  t: 'no se pudo comprobar' };
    default:             return { ok: null,  t: 'estado desconocido' };
  }
}

/* Las siete comprobaciones, en una sola fuente. La ficha de arriba, el panel
   lateral y la tabla de detalle leen de aqui, asi que no pueden contradecirse. */
function comprobaciones(s, u, a) {
  const rango = (MODO && MODO.rango_dhcp) || '\u2014';
  const ipAp = (MODO && MODO.ip_ap) || '\u2014';
  const sv = estadoServicio(s.servicio);
  return [
    { k: 'Conexión al router',      ok: !!s.uplink,              t: (u.ssid || 'sin conexión') + ' · ' +
        (u.medio === 'ethernet' ? 'Cable Ethernet (end0)' : 'USB Wi-Fi (' + (u.interfaz || '?') + ')') },
    { k: 'Conectividad a Internet', ok: !!s.internet,            t: s.internet ? 'responde 8.8.8.8' : 'sin respuesta' },
    { k: 'Punto de acceso',         ok: !!s.ap,                  t: s.ap ? (a.ssid || 'activo') : 'hostapd detenido' },
    { k: 'Servidor DHCP',           ok: !!s.dhcp,                t: s.dhcp ? 'entrega direcciones en ' + rango : 'sin escucha en el puerto 67' },
    { k: 'Resolutor DNS',           ok: !!s.dns,                 t: s.dns ? 'responde en ' + ipAp : 'sin escucha en el puerto 53' },
    { k: 'Servicio del repetidor',  ok: sv.ok,                   t: sv.t },
    // ok:null = no se pudo comprobar (no es un fallo). El badge lo distingue de
    // un rojo: sin uplink, el reloj no debe met ruido en la pagina que sirve
    // justamente para averiguar la averia.
    { k: 'Reloj del sistema',       ok: s.reloj_ok === null ? null : !!s.reloj_ok, t: detalleReloj(s) },
  ];
}

/* Calidad de la senal del router. Es la causa numero uno de que un repetidor
   vaya lento, y dBm solo no dice nada sin un veredicto al lado: -62 parece un
   numero igual que -88. */
const SENAL_NIV = [
  { max: -60,      v: 'Buena',     c: 'ok' },
  { max: -70,      v: 'Aceptable', c: 'ok' },
  { max: -80,      v: 'Débil',     c: 'warn' },
  { max: -Infinity, v: 'Muy débil', c: 'mal' },
];
function calidadSenal(db) {
  if (db === null || db === undefined || isNaN(db)) return null;
  const n = SENAL_NIV.find(x => db >= x.max);
  // Relleno = calidad: -90 dBm deja la barra vacia y -30 la llena. Al reves
  // que el dial, donde mas arco recorrido es mas retardo.
  const pct = Math.max(0, Math.min(100, (db + 90) / 60 * 100));
  return { txt: n.v, clase: n.c, pct: Math.round(pct) };
}

/* Lo que hay que atender, en orden de prioridad. El panel lateral, la ficha de
   Estado general y el heroe nacen todos de la misma cuenta. */
function incidencias(s, u, a, f, r) {
  const out = [];
  if (r.ms < 0) out.push({ k: 'Sin salida a Internet', t: r.d });
  else if (!r.medido && r.ms !== null) out.push({ k: 'Latencia no utilizable', t: r.d });
  else if (r.medido && r.ms >= DIAL.corte) out.push({ k: 'Latencia elevada', t: r.d });
  if (s.uplink && u.senal !== '' && u.senal != null) {
    const db = parseFloat(u.senal), q = calidadSenal(db);
    if (q && (q.clase === 'warn' || q.clase === 'mal'))
      out.push({ k: 'Señal del router ' + db + ' dBm', t: q.txt + ': el enlace al router de origen es ' + (q.clase === 'mal' ? 'insuficiente para sostener el tráfico.' : 'débil y puede causar cortes.') });
  }
  // c.ok===null es "no se pudo comprobar", no un fallo: no va a la lista de
  // incidencias.
  f.filter(c => c.ok === false).forEach(c => out.push({ k: c.k, t: c.t }));
  return out;
}

/* La seccion del punto de acceso. Los cuatro bloques salen de un solo objeto
   del backend, ap_calidad. Regla del dato ausente: "—" y no 0, para que no se
   lea como "no se esta usando nada" cuando en realidad no se pudo medir. */
const AP_CORTES = {
  // Umbrales realistas para WiFi 5/6 en repetidor casero
  bajada_mal: 30, bajada_warn: 60,      // Mbit/s: <30 mal, <60 aviso
  jitter_mal: 30, jitter_warn: 10,      // ms
  ocupacion_warn: 0.8,
};

function filaAp(k, v, id) {
  return '<li><span>' + esc(k) + '</span><b' + (id ? ' id="' + id + '"' : '') + '>' + esc(v) + '</b></li>';
}
function apNum(x, suf) {
  return (x === null || x === undefined) ? '\u2014' : (x + suf);
}
function apColor(id, nivel) {
  $(id).className = 'ap-c' + (nivel ? ' ' + nivel : '');
}

function pintaApCalidad(d, s, u) {
  const q = d.ap_calidad;
  const v = (q && q.velocidad) || {}, e = (q && q.estabilidad) || {},
        k = (q && q.capacidad) || {};
  const r = nivelNet(s), db = parseFloat(u.senal), qs = calidadSenal(db);

  // Velocidad: la latencia de la fila lleva id propio porque es de ahi de donde
  // lee la aguja del dial.
  txt('apVelV', apNum(v.bajada, ''));
  const lec = lecturaLatencia(r);
  const latTxt = lec.n === null ? lec.txt : lec.n + ' ms';
  $('apVelL').innerHTML =
      filaAp('Tasa negociada', apNum(v.negociada, '')) +
      filaAp('Subida',    apNum(v.subida, ' Mbit/s')) +
      filaAp('Bajada real (medida)', apNum(v.real_bajada, ' Mbit/s')) +
      filaAp('Subida real (medida)', apNum(v.real_subida, ' Mbit/s')) +
      filaAp('MB/hora',   apNum(v.mb_por_hora, ' MB')) +
      filaAp('Latencia',  latTxt, 'apLatV') +
      filaAp('Jitter',    apNum(v.jitter_ms, ' ms'));
  txt('apVelN', lec.nota);

  // El corte lo marca lo que este peor: la latencia es el corte duro y la
  // bajada el que avisa antes de que se note.
  let nv = '';
  if (r.ms !== null && (r.ms < 0 || r.ms >= DIAL.corte)) nv = 'mal';
  else if (v.bajada !== null && v.bajada !== undefined && v.bajada < AP_CORTES.bajada_mal) nv = 'mal';
  else if (v.bajada !== null && v.bajada !== undefined && v.bajada < AP_CORTES.bajada_warn) nv = 'warn';
  apColor('apVel', nv);

  // ---- estabilidad: la cifra grande es el RSSI, que siempre se puede medir
  // (iw del enlace de subida). El SNR exige conocer el ruido de fondo, que la
  // placa no mide: va como fila, y si viene null dice "No medible" — no un
  // cero ni un guion suelto.
  txt('apEstV', apNum(e.rssi, ''));
  $('apEstL').innerHTML =
      filaAp('Jitter',            apNum(e.jitter_ms, ' ms')) +
      filaAp('Paquetes perdidos', apNum(e.perdida_pct, ' %')) +
      filaAp('Señal/ruido (SNR)', (e.snr === null || e.snr === undefined) ? 'No medible' : e.snr + ' dB');
  let ne = '';
  const jt = e.jitter_ms;
  if (jt !== null && jt !== undefined && jt > AP_CORTES.jitter_mal) ne = 'mal';
  else if (jt !== null && jt !== undefined && jt > AP_CORTES.jitter_warn) ne = 'warn';
  // el cono y la barra son de la senal del router, que es el mismo RSSI
  if (qs) {
    txt('apEstN', qs.txt + ' · ' + (u.ssid || 'sin SSID'));
    $('apEstBar').style.width = qs.pct + '%';
    if (!ne) ne = qs.clase;
  } else {
    txt('apEstN', s.uplink ? 'La API no trae el valor' : 'Sin asociación al router');
    $('apEstBar').style.width = '0%';
    if (!ne) ne = 'mal';
  }
  apColor('apEst', ne);

  // ---- capacidad: llenado del AP y el reparto que le toca a cada equipo
  const caido = (k.clientes === 0);
  const oc = (k.clientes !== null && k.clientes !== undefined && k.max)
    ? k.clientes / k.max : null;
  txt('apCapV', (k.clientes === null || k.clientes === undefined) ? '\u2014' : (k.max == null ? String(k.clientes) : (k.clientes + '/' + k.max)));
  const cs = (d.clientes || []).map(c => {
    const nombre = c.host || 'sin nombre';
    const ip = c.ip || 'sin IP';
    return '<li><span>' + esc(nombre) + ' · ' + esc(ip) + '</span><span class="mono">' + esc(c.mac || '') + '</span></li>';
  }).join('');
  $('apCapL').innerHTML =
      filaAp('Por usuario', apNum(k.por_usuario_mbps, ' Mbit/s')) +
      filaAp('Puestos',      (k.max == null || k.max === undefined) ? 'Sin tope declarado' : String(k.max)) +
      filaAp('Controlador', apNum(k.ctrl, '')) +
      (cs ? '<li class="sep">Equipos conectados</li>' + cs : '<li class="sep">Sin equipos conectados</li>');
  apColor('apCap', caido ? 'mal' : ((oc !== null && oc >= AP_CORTES.ocupacion_warn) ? 'warn' : ''));
}

/* La lectura de la latencia se muestra en dos lugares, el heroe de Estado y la
   tarjeta de Velocidad de Punto de acceso, y tiene que decir lo mismo en los
   dos. Por eso vive aqui una sola vez. */
function lecturaLatencia(r) {
  if (r.ms === null) return { n: null, txt: 'sin medir', nota: r.d };
  if (r.ms < 0)     return { n: null, txt: '\u2014',        nota: r.d };
  if (!r.medido)  return { n: null, txt: '\u2014',        nota: r.d };
  const n = Math.round(r.ms);
  return { n, txt: String(n), nota: r.ms < DIAL.corte
    ? ('Correcta, por debajo de ' + DIAL.corte + ' ms')
    : ('Alta: ' + n + ' ms de respuesta') };
}

function pintaNet(s, u) {
  const r = nivelNet(s), lec = lecturaLatencia(r);
  $('netDetalle').textContent = r.d;
  const lat = lec.n === null ? '\u2014' : String(lec.n);
  txt('hLat', lat);
  // La ficha de Latencia se tiñe con el mismo criterio que el heroe.
  $('fichaLat').className = 'ficha' +
    ((r.ms !== null && (r.ms < 0 || r.ms >= DIAL.corte)) ? ' mal' : '');

  const db = parseFloat(u.senal), q = calidadSenal(db);
  const dbm = isNaN(db) ? '\u2014' : String(Math.round(db));
  txt('hSen', dbm);
  txt('fSen', dbm);
  txt('hSenTxt', q ? q.txt : 'Sin lectura');
  $('fichaSen').className = 'ficha' + (q && (q.clase === 'warn' || q.clase === 'mal') ? ' ' + q.clase : '');
  $('hCono').setAttribute('aria-label', 'Intensidad de la señal del router: ' +
    (q ? db + ' dBm, ' + q.txt.toLowerCase() : 'sin valor'));

  let cl = 'ok';
  if (r.ms !== null && (r.ms < 0 || r.ms >= DIAL.corte)) cl = 'mal';
  else if (!s.uplink) cl = 'mal';
  else if (q && q.clase === 'mal') cl = 'mal';
  else if (q && q.clase === 'warn') cl = 'warn';
  $('panelNet').className = 'net ' + cl;
  $('panelNet').setAttribute('aria-label', 'Conexión a Internet: ' +
    (r.ms === null ? 'salida verificada, latencia no medida' : r.ms < 0 ? 'sin salida' : Math.round(r.ms) + ' milisegundos') +
    (q ? ('; señal del router ' + q.txt) : ''));
}

/* Panel lateral: solo lo que hay que atender. Cuando no hay nada, lo dice y
   termina; no repite siete aciertos para llenar el hueco. */
function pintaFichas(d, s, u, a, f) {
  const r = nivelNet(s);
  const cuerpo = $('latBody');
  const inc = incidencias(s, u, a, f, r);
  if (!inc.length) {
    txt('latH', 'Sin novedad');
    // Las comprobaciones en estado neutro (ok===null) no cuentan como
    // correctas: no se comprobaron. El texto tiene que decirlo.
    const nc = f.filter(c => c.ok === null).length;
    cuerpo.innerHTML = '<div class="todo-ok"><span class="sello" aria-hidden="true">&#10003;</span>' +
      '<p>Sin incidencias. La conexión, la señal y las ' + f.filter(c => c.ok === true).length +
      ' comprobaciones están correctas' + (nc ? ('; ' + nc + ' no se pudo comprobar') : '') + '.</p></div>';
  } else {
    txt('latH', inc.length === 1 ? '1 punto requiere atención' : inc.length + ' puntos requieren atención');
    cuerpo.innerHTML = inc.map(c =>
      '<div class="fila-falla"><div class="m"><b>' + esc(c.k) + '</b><span>' + esc(c.t) +
      '</span></div></div>').join('');
  }
}

/* ---------- estado ---------- */
/* M4: sin solaparse (si /api/status tarda mas de 5 s no se disparan dos a la
   vez) y, si la llamada falla, se avisa que los numeros de la pantalla son la
   ultima lectura y no el estado actual. */
let estadoEnVuelo = false;
let estadoCargado = false;
async function estado() {
  if (estadoEnVuelo) return;
  estadoEnVuelo = true;
  let d;
  try { d = await api('/api/status') } catch (e) {
    if (estadoCargado) {
      txt('ptTxt', 'sin datos nuevos: se muestra la última lectura');
      $('fichaEst').className = 'ficha warn';
      txt('fEstado', 'Sin contacto con la API');
    }
    estadoEnVuelo = false;
    return;
  }
  estadoEnVuelo = false;
  estadoCargado = true;
  const u = d.uplink, a = d.ap, s = d.salud;

  // f se calcula antes de usarse: antes iba despues de pintaFichas() y era un
  // ReferenceError por zona muerta temporal.
  const f = comprobaciones(s, u, a);
  const cs0 = d.clientes || [];

  pintaNet(s, u);
  pintaFichas(d, s, u, a, f);
  // La aguja se deduce de lo que quedo escrito en #apLatV, que es una fila que
  // arma pintaApCalidad. Por eso va aca y no adentro de pintaFichas: leida
  // antes, la aguja usaba el dato del render anterior.
  pintaApCalidad(d, s, u);
  agujaDesdeLectura();
  pintaRecuperacion(d);

  txt('fCli', String(cs0.length));
  txt('canalActual', (a && a.canal) ? (a.canal + (a.banda ? ' · ' + a.banda : '')) : '\u2014');

  $('chkBody').innerHTML = f.map(c =>
    `<tr><td>${esc(c.k)}</td><td><span class="fx ${c.ok === null ? 'nc' : (c.ok ? 'ok' : 'no')}">${c.ok === null ? 'No comprobado' : (c.ok ? 'Correcto' : 'Incorrecto')}</span></td><td class="mono">${esc(c.t)}</td></tr>`).join('');

  const mal = [];
  if (!s.uplink) mal.push('conexión al router');
  if (!s.internet) mal.push('conectividad');
  if (!s.ap) mal.push('punto de acceso');
  if (s.dhcp === false) mal.push('DHCP');
  if (s.dns === false) mal.push('DNS');
  if (['inactive', 'failed', 'not-found'].includes(s.servicio)) mal.push('servicio');
  const cl = mal.length ? 'err' : (s.reloj_ok === false ? 'warn' : 'ok');
  $('pt').className = 'punto ' + cl;
  txt('ptTxt', mal.length ? mal.join(' · ') : 'En servicio');
  $('fichaEst').className = 'ficha' + (cl === 'err' ? ' mal' : cl === 'warn' ? ' warn' : '');
  txt('fEstado', mal.length
    ? (mal.length === 1 ? '1 avería' : mal.length + ' averías')
    : (s.reloj_ok === false ? 'Reloj sin sincronizar' : 'En servicio'));
}

/* ---------- recuperacion ---------- */
/* El backend decide el motivo y los pasos (diagnostico() en main.go) porque es
   quien sabe el estado real de la placa. Aqui solo se pinta: duplicar esa logica
   en el navegador dejaria dos verdades que se contradicen en cuanto una cambia.
   Cuando algo falla, esto va arriba de todo: primero por donde entrar y que
   hacer, despues los numeros. */
function pintaRecuperacion(d) {
  const g = d.diagnostico;
  const box = $('recup');
  if (!g) { box.hidden = true; return }
  // Con todo en verde el panel no se oculta: sigue diciendo por donde entrar,
  // que es justo lo que se busca cuando se abre la web para comprobar que todo
  // anda.
  box.hidden = false;
  box.classList.toggle('ok', !!g.ok);
  txt('recupTitulo', g.titulo || 'Estado');
  txt('recupDetalle', g.detalle || '');

  const ds = g.direcciones || [];
  $('recupDirs').hidden = !ds.length;
  $('recupUrls').innerHTML = ds.map(x =>
    `<div class="dir"><a href="${esc(x.url)}">${esc(x.url)}</a><span>${esc(x.nota || '')}</span></div>`).join('');

  const ps = g.pasos || [];
  $('recupPasos').hidden = !ps.length;
  $('recupSteps').innerHTML = ps.map(p => `<li>${esc(p)}</li>`).join('');
}

/* ---------- modo y banda ---------- */
async function modo() {
  try { MODO = await api('/api/modo') } catch (e) {
    MODO = { modo: 'mismo_ssid', banda: '5g' };
    av('avisoModo', 'No se pudo leer la configuración de modo: ' + e.message, 'mal');
    return;
  }
  // El markup trae los radios fijos (rediseño); aqui solo se marca el vigente.
  $('mMismo').checked = MODO.modo === 'mismo_ssid';
  $('mIndep').checked = MODO.modo === 'ssid_indep';
  $('b5g').checked = MODO.banda === '5g';
  $('b24g').checked = MODO.banda === '24g';
  $('uUsb').checked = MODO.uplink_tipo !== 'ethernet';
  $('uEth').checked = MODO.uplink_tipo === 'ethernet';
  $('sWifi').checked = !MODO.salida_ap || MODO.salida_ap === 'wifi';
  $('sWifiEth').checked = MODO.salida_ap === 'wifi_eth';
  $('sEth').checked = MODO.salida_ap === 'eth';
  const m = (MODO.modos || []).find(x => x.id === MODO.modo);
  txt('modoActual', m ? m.nombre : MODO.modo);
  const B = { '5g': '5 GHz', '24g': '2.4 GHz' };
  txt('bandaActual', B[MODO.banda] || MODO.banda || '\u2014');
  txt('bandaActual2', B[MODO.banda] || MODO.banda || '\u2014');
  if (MODO.ssid_indep) $('iSsid').value = MODO.ssid_indep;
  // R-06: la clave no viene ni se rellena; solo se avisa si ya hay una
  // guardada. Campo vacio al aplicar = mantener la clave actual.
  $('iPass').value = '';
  $('iPass').placeholder = MODO.pass_indep_cargada
    ? 'Clave guardada. Escriba una nueva solo si quiere cambiarla.'
    : 'Clave de la red (8 caracteres minimo).';
  txt('noPuente', MODO.aviso_puente || '\u2014');
  pintaCanales(MODO.canal);
  pintaUplink();
  pintaSel(); marcar();
}

function selModo() { return $('mMismo').checked ? 'mismo_ssid' : 'ssid_indep' }
function selBanda() { return $('b5g').checked ? '5g' : '24g' }
function selCanal() { return $('bCanal').value }
function canalesDe(banda) {
  return (MODO && MODO.canales && MODO.canales[banda]) || CANALES[banda] || [];
}

/* Repuebla #bCanal con los canales de la banda marcada. Si el canal pedido
   (el guardado o el que estaba elegido) no pertenece a esa banda, se elige el
   default de la banda. */
function pintaCanales(preferido) {
  const banda = selBanda();
  const lista = canalesDe(banda);
  if (!lista.length) { $('bCanal').innerHTML = ''; return }
  const elegido = lista.includes(preferido) ? preferido
    : (lista.includes(CANAL_DEFECTO[banda]) ? CANAL_DEFECTO[banda] : lista[0]);
  $('bCanal').innerHTML = lista.map(c =>
    `<option value="${esc(c)}">${esc(c)}${banda === '24g' && ['1', '6', '11'].includes(c) ? ' (sin solapamiento)' : ''}</option>`).join('');
  $('bCanal').value = elegido;
}

function selUplink() { return $('uEth').checked ? 'ethernet' : 'usb' }
function selSalida() {
  if ($('sEth').checked) return 'eth';
  if ($('sWifiEth').checked) return 'wifi_eth';
  return 'wifi';
}

/* Pinta la fuente de Internet y el rol del puerto Ethernet: dongles USB
   detectados, estado del cable y opciones que se deshabilitan solas. */
function pintaUplink() {
  const eth = selUplink() === 'ethernet';
  const adaptadores = ((MODO && MODO.usb_adaptadores) || []).map(a => a.interfaz).filter(Boolean);
  const lista = ['auto'].concat(adaptadores);
  const pref = (MODO && MODO.uplink_usb_if) || 'auto';
  $('uUsbIf').innerHTML = lista.map(n =>
    `<option value="${esc(n)}">${n === 'auto' ? 'Automático' : esc(n)}</option>`).join('');
  $('uUsbIf').value = lista.includes(pref) ? pref : 'auto';
  $('uUsbIf').disabled = eth;

  const e = (MODO && MODO.eth) || {};
  $('ethEstado').textContent = (e.carrier ? 'Cable conectado' : 'Sin cable') +
    (e.ip ? ' · ' + e.ip : '');

  $('sWifiEth').disabled = eth;
  $('sEth').disabled = eth;
  // Un solo puerto Ethernet: si end0 es la entrada, la salida queda en Wi-Fi.
  if (eth && selSalida() !== 'wifi') {
    $('sWifi').checked = true;
    $('sWifiEth').checked = false;
    $('sEth').checked = false;
  }
  $('notaUplink').textContent = eth
    ? 'Con el cable como entrada de Internet, end0 no puede ser ademas el AP: la salida queda solo por Wi-Fi.'
    : '';
  ['uUsb', 'uEth', 'sWifi', 'sWifiEth', 'sEth'].forEach(id =>
    $(id).parentElement.classList.toggle('on', $(id).checked));
}

function pintaSel() {
  $('mMismo').parentElement.classList.toggle('on', $('mMismo').checked);
  $('mIndep').parentElement.classList.toggle('on', $('mIndep').checked);
  $('b5g').parentElement.classList.toggle('on', $('b5g').checked);
  $('b24g').parentElement.classList.toggle('on', $('b24g').checked);
}
function marcar() {
  if (!MODO) return;
  const d = selModo() !== MODO.modo || selBanda() !== MODO.banda ||
    selCanal() !== (MODO.canal || '') ||
    selUplink() !== (MODO.uplink_tipo || 'usb') ||
    $('uUsbIf').value !== (MODO.uplink_usb_if || 'auto') ||
    selSalida() !== (MODO.salida_ap || 'wifi');
  $('aplicar').disabled = !d;
  txt('notaCambio', d ? 'Cambios pendientes' : 'Configuración aplicada');
}

['mMismo', 'mIndep', 'b5g', 'b24g'].forEach(id => {
  $(id).onchange = () => {
    if (id === 'b5g' || id === 'b24g') pintaCanales(selCanal());
    pintaSel(); marcar();
  };
});
$('bCanal').onchange = marcar;
['uUsb', 'uEth', 'sWifi', 'sWifiEth', 'sEth'].forEach(id => {
  $(id).onchange = () => { pintaUplink(); marcar() };
});
$('uUsbIf').onchange = marcar;

$('verClave').onclick = () => {
  const p = $('iPass');
  p.type = p.type === 'password' ? 'text' : 'password';
  $('verClave').textContent = p.type === 'password' ? 'Ver' : 'Ocultar';
};

$('aplicar').onclick = async () => {
  if (aplicando) return;
  const m = selModo(), b = selBanda(), c = selCanal();
  const ut = selUplink(), uif = $('uUsbIf').value, sap = selSalida();
  if (!c) return av('avisoModo', 'No se ha indicado el canal del punto de acceso.', 'mal');
  if (m === 'ssid_indep') {
    const s = $('iSsid').value.trim(), p = $('iPass').value.trim();
    if (!s) return av('avisoModo', 'No se ha indicado el nombre de la red.', 'mal');
    if (p.length > 0 && p.length < 8) return av('avisoModo', 'La clave debe contener al menos 8 caracteres.', 'mal');
    if (p.length === 0 && !MODO.pass_indep_cargada) return av('avisoModo', 'Falta la clave de la red.', 'mal');
  }
  aplicando = true; $('aplicar').disabled = true;
  try {
    if (m === 'ssid_indep')
      await api('/api/modo-indep', { method: 'POST', body: JSON.stringify({ ssid: $('iSsid').value.trim(), pass: $('iPass').value.trim() }) });
    const r = await api('/api/modo', {
      method: 'POST',
      body: JSON.stringify({ modo: m, banda: b, canal: c, uplink_tipo: ut, uplink_usb_if: uif, salida_ap: sap }),
    });
    if (r.status === 'sin_cambios') { av('avisoModo', 'La configuración ya era esa.', 'av'); marcar() }
    else { av('avisoModo', 'Aplicando la configuración. La red se interrumpirá entre 15 y 30 segundos; esta página permanecerá disponible.', 'av'); esperar('avisoModo') }
  } catch (e) { av('avisoModo', e.message, 'mal') }
  finally { setTimeout(() => aplicando = false, 2500) }
};

/* Espera a que la placa vuelva tras un cambio de configuración y avisa en el
   aviso que le pase la vista que lanzó la operación (modo, mantenimiento o
   redes). Cada 3 s consulta el estado; a la 31ª sin respuesta se rinde. */
function esperar(dest) {
  dest = dest || 'avisoModo';
  if (timerEspera) clearInterval(timerEspera);
  let n = 0;
  timerEspera = setInterval(async () => {
    n++;
    try {
      const d = await api('/api/status');
      clearInterval(timerEspera); timerEspera = null; aplicando = false;
      await modo(); estado();
      av(dest, 'Cambio aplicado: ' + d.modo + ' en ' + (d.banda === '5g' ? '5 GHz' : '2.4 GHz') +
        ', canal ' + ((d.ap && d.ap.canal) ? d.ap.canal : '?') + '.', 'ok');
      setTimeout(() => av(dest, ''), 5000);
    } catch (e) {
      if (n > 30) {
        clearInterval(timerEspera); timerEspera = null; aplicando = false;
        av(dest, 'La placa no ha respondido. Consulte el registro.', 'mal');
      }
    }
  }, 3000);
}

function cancelarEspera() {
  if (timerEspera) { clearInterval(timerEspera); timerEspera = null }
  aplicando = false;
}

export { estado, modo, esperar, cancelarEspera };
