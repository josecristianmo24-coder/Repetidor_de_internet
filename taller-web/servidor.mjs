// Servidor de desarrollo del frontend del repetidor.
//
//   node taller-web/servidor.mjs [puerto]
//   http://localhost:8090
//
// Sirve web/frontend/ (la MISMA fuente que se despliega a la placa: no hay copias
// que se desincronicen) y responde la misma API que el backend Go de la
// placa (ver web/backend/README-API.md) con datos simulados, para poder iterar
// la interfaz sin cable serie, sin SSH y sin reiniciar la red.
//
// El escenario se elige en la URL y se guarda en cookie, asi el resto de la
// pagina lo hereda sin tocar el frontend:
//
//   ?esc=ok           todo bien (subida + internet + AP en 5 GHz)
//   ?esc=sin-subida   sin red raiz: AP y web arriba, NAT 0, sin internet
//   ?esc=sin-dns      el bug del hallazgo 12: DHCP y NAT bien, sin socket en :53
//   ?esc=ap-caido     hostapd muerto
//   ?esc=sin-servicio el servicio del repetidor detenido con todo lo demas en verde
//   ?esc=reloj        todo bien pero el reloj corrido
//   ?lat=1500         retarda cada respuesta, para ver los estados de carga

import { createServer } from 'node:http';
import { readFile } from 'node:fs/promises';
import { extname, join, normalize } from 'node:path';
import { fileURLToPath } from 'node:url';

const FRONTEND = fileURLToPath(new URL('../web/frontend/', import.meta.url));
const PUERTO = Number(process.argv[2]) || 8090;

const MIME = {
  '.html': 'text/html; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.ico': 'image/x-icon',
  '.webmanifest': 'application/manifest+json',
};

const ESPERA_APLICANDO = { hasta: 0 };
const sesiones = new Set();

// ------------------------------------------------------------------ datos base

const SSID = 'ARRIS-72F2';
const BSSID_ROUTER = '38:4c:90:d3:72:f0';
const BSSID_AP = '94:23:72:0f:22:62';

// Misma lista blanca que config.CanalesPorBanda del backend.
const CANALES = {
  '5g': ['36', '40', '44', '48', '149', '153', '157', '161', '165'],
  '24g': ['1', '6', '11'],
};

function base() {
  return {
    modo: 'mismo_ssid',
    banda: '5g',
    canal: '36',
    uplink_tipo: 'usb',
    uplink_usb_if: 'auto',
    salida_ap: 'wifi',
    eth: { interfaz: 'end0', carrier: false, operstate: 'down', ip: '' },
    usb_adaptadores: [{ interfaz: 'wlxc83a35ae2b24', estado: 'up', ip: '192.168.0.19/24' }],
    modoCfg: {
      modo: 'mismo_ssid',
      banda: '5g',
      ap_ssid_indep: 'ARRIS-72F2 2DO PISO',
      ap_subnet: '10.42.0',
      ap_rango_ini: '10',
      ap_rango_fin: '254',
      ap_ip: '10.42.0.1',
      ap_lease: '12h',
    },
    indep: { ssid: 'ARRIS-72F2 2DO PISO', pass: '10D5FCD2BA68D178' },
  };
}

// eslint-disable-next-line complexity
function status(esc) {
  const b = base();
  const sub5g = { canal: 36, frecuencia: '5180 MHz', banda: '5 GHz' };
  const sub24g = { canal: 11, frecuencia: '2462 MHz', banda: '2.4 GHz' };
  const apBanda = b.banda === '24g' ? sub24g : sub5g;

  const s = {
    uplink: {
      medio: 'usb',
      interfaz: 'wlx000c43af05e7', ip: '192.168.0.19/24', subnet: '24', mac: '00:0c:43:af:05:e7',
      estado: 'arriba', ssid: SSID, bssid: BSSID_ROUTER, senal: '-62', canal: 6,
      frecuencia: '2437 MHz', tx_bitrate: '54.0 Mbit/s', rx_bitrate: '54.0 Mbit/s',
      modo_wifi: 'estacion', gateway: '192.168.0.1',
    },
    ap: {
      interfaz: 'wlan0', ip: '10.42.0.1/24', subnet: '24', mac: BSSID_AP, estado: 'arriba',
      modo_wifi: 'AP', ssid: SSID, bssid: BSSID_AP, canal: apBanda.canal,
      frecuencia: apBanda.frecuencia, banda: apBanda.banda, seguridad: 'WPA2/PSK',
    },
    modo: b.modo,
    banda: b.banda,
    subred_clientes: '10.42.0.0/24',
    clientes: clientes(esc),
    salud: {
      uplink: true, internet: true, ap: true, dnsmasq: true, dhcp: true, dns: true,
      nat: '1', servicio: 'active', reloj_ok: true, reloj_estado: 'ok', hora: '2026-09-28 14:22:07 CST',
      puente: 'Device "br0" does not exist.', web: 'ok',
      latencia_ms: 34 + Math.round(Math.random() * 8),
    },
    sistema: {
      uptime: '3 days, 7 hours', cpu: '2.1% user, 0.7% sys', ram: '612 MB de 4022 MB',
      temp: '48 °C', disco: '9.4G de 28G (36%)', kernel: '6.18.33-current-sunxi64',
      uptime_s: '279000',
    },
  };

  if (esc === 'sin-subida') {
    s.uplink = {
      ...s.uplink, ip: '', estado: 'abajo', ssid: '', bssid: '', senal: '',
      canal: 0, frecuencia: '', gateway: '', modo_wifi: 'estacion',
    };
    s.salud.uplink = false;
    s.salud.internet = false;
    s.salud.nat = '0';
    // Sin uplink no se puede pedir una referencia de hora a internet. No es un
    // reloj malo: es una comprobacion que no se pudo hacer.
    s.salud.reloj_ok = null;
    s.salud.reloj_estado = 'sin_referencia';
    s.salud.latencia_ms = -1;
    s.clientes = clientes(esc, 0);
  }
  if (esc === 'sin-dns') s.salud.dns = false;
  if (esc === 'degradado') {
    s.salud.latencia_ms = 320 + Math.round(Math.random() * 60);
    s.uplink.senal = '-84';
  }
  if (esc === 'ap-caido') {
    s.ap = { ...s.ap, estado: 'abajo' };
    s.salud.ap = false;
  }
  if (esc === 'reloj') {
    s.salud.reloj_ok = false;
    s.salud.reloj_estado = 'desfasado';
    s.salud.hora = '2026-08-01 09:14:52 CST';
  }
  if (esc === 'sin-servicio') s.salud.servicio = 'inactive';

  // Lo que el AP le puede decir del trafico que atraviesa. Va al final y no
  // dentro del literal porque tiene que leer s ya armado, con los recortes de
  // escenario puestos: sin salida no hay nada que medir. Los GB/hora por
  // actividad son los de referencia, 1 en SD y 3 en HD de Netflix. La
  // latencia es la misma que ya va al dial, no un segundo numero.
  s.ap_calidad = apCalidad(esc, s);
  s.diagnostico = diagnostico(s);
  return s;
}

/* Espejo de diagnostico() en el backend. Va en el mock y no en el HTML porque es
   el backend quien sabe el estado real de la placa; el navegador solo pinta. El
   orden de los casos es el mismo (AP caido, sin router, sin internet, sin DNS)
   y el primero que se cumple es el que aparece, porque si no hay salida a
   Internet da igual que el DNS tambien falle. */
function diagnostico(s) {
  const sal = s.salud;
  const sinCorte = (ip) => (ip || '').split('/')[0];

  const dirs = [];
  if (sal.ap === true && s.ap.ip) {
    dirs.push({ url: `http://${sinCorte(s.ap.ip)}:8080`, nota: `Desde la red del punto de acceso «${s.ap.ssid}»` });
  }
  if (s.uplink.ip) {
    dirs.push({ url: `http://${sinCorte(s.uplink.ip)}:8080`, nota: `Desde la red del router «${s.uplink.ssid}»` });
  }

  const d = { ok: sal.uplink === true && sal.internet === true, direcciones: dirs, pasos: [] };

  if (sal.ap !== true) {
    d.motivo = 'ap_caido';
    d.titulo = 'El punto de acceso está detenido';
    d.detalle = 'La placa no está emitiendo su red wifi, así que no hay forma de conectarse a ella para mirarla. El servicio del repetidor se reinicia solo cada 15 segundos; si sigue así, hay que reiniciarlo a mano.';
    d.pasos = [
      'Espere unos segundos: el servicio del repetidor se reinicia solo y levanta la red.',
      'Pulse «Reiniciar» en la sección Sistema de esta misma página (apartado Mantenimiento).',
      'Si continúa, reinicie la placa. Con ella apagada, espere 15 segundos antes de volver a encenderla.',
      'Con la placa encendida pero sin la tarjeta USB del router, esto es lo esperado: la web funciona igual y aparece aquí mismo.',
    ];
  } else if (sal.uplink !== true) {
    d.motivo = 'sin_asociacion';
    d.titulo = 'No hay señal del router';
    d.detalle = 'La placa está encendida y su red wifi funciona, pero no logra conectarse con el router «ARRIS-72F2». Se intentará de nuevo cada 15 segundos.';
    d.pasos = [
      'Compruebe que el router está encendido y que su luz de Internet no está en rojo.',
      'Acerque la placa al router o compruebe que no hay paredes de hormigón o metal en medio.',
      'Compruebe en la sección Sistema, apartado «Redes del router», que la red de este router está anotada. Si no está, agréguela con «Escanear redes» o escríbala a mano: ese apartado es el que guarda las redes a las que la placa puede conectarse.',
      'Pulse «Reiniciar» en la sección Sistema (apartado Mantenimiento) para forzar un intento inmediato.',
      'Mientras tanto puede seguir usando la red del punto de acceso: transmite, aunque no tenga salida a Internet.',
    ];
  } else if (sal.internet !== true) {
    d.motivo = 'sin_internet';
    d.titulo = 'La placa se conecta al router pero no sale a Internet';
    d.detalle = 'La placa ve el router y tiene dirección propia, pero no consigue salir. Lo más probable es que el equipo esté bloqueado por el cable del router, no por la placa.';
    d.pasos = [
      'Cualquier equipo de la red del punto de acceso tiene internet y la placa no: la avería está en el cable o en el router, no en el repetidor.',
      'Revise el cable de red del router y reinicie el router.',
      'Pulse «Reiniciar» en la sección Sistema (apartado Mantenimiento): vuelve a armar la traducción de direcciones.',
      'Revise el detalle de comprobaciones al final de esta misma página, que señala qué comprobación concreta falla.',
    ];
  } else if (['inactive', 'failed', 'not-found'].includes(sal.servicio)) {
    d.motivo = 'servicio_detenido';
    d.titulo = 'El servicio del repetidor está detenido';
    d.detalle = 'La red del punto de acceso y esta página siguen funcionando, pero el servicio que mantiene la conexión con el router está detenido. Mientras la placa no se reinicie el enlace sigue, pero si se cae no se reconectará sola.';
    d.pasos = [
      'Pulse «Reiniciar» en la sección Sistema de esta misma página (apartado Mantenimiento).',
      'Compruebe en el detalle de comprobaciones, al final de la página, que la fila «Servicio del repetidor» pasa a Correcto.',
      'Si vuelve a detenerse, reinicie la placa: al encender, el servicio arranca solo.',
    ];
  } else if (sal.dns === false) {
    d.motivo = 'sin_dns';
    d.titulo = 'Hay enlace, pero los sitios no cargan';
    d.detalle = 'La placa se conecta al router y tiene salida, pero el resolvedor de nombres no responde. Los equipos obtienen dirección pero no pueden abrir páginas: es el fallo del hallazgo 12, y no se ve en la prueba de conexión.';
    d.pasos = [
      'Pulse «Reiniciar» en la sección Sistema (apartado Mantenimiento): es lo que resuelve este fallo.',
      'Revise que el apartado «Detalle de comprobaciones» marca «Resolutor DNS» en rojo.',
      'Este equipo se ve afectado, pero el resto de la red del router no. No es cosa del router.',
    ];
  } else {
    d.motivo = 'ok';
    d.titulo = 'Todo correcto';
    d.detalle = 'La placa se conecta al router, tiene salida a Internet y emite su red wifi con clientes conectados.';
  }
  return d;
}

/* Consumo, velocidad, estabilidad y capacidad del punto de acceso. Los
   cortes por debajo de 60 ms, el RSSI malo y el jitter alto ya tienen su
   regla en el dial y en las incidencias; aca solo se resumen. Devuelve nulls
   cuando no hay salida, para que la web pueda decir "sin medir" y no un 0. */
/* Reparte un total entre items con pesos. El ultimo se ajusta para que la suma
   sea exactamente el total: si no, las listas "por tipo" y "por equipo" dan
   un numero distinto del titular y el tablero se contradice solo. */
function reparte(total, items) {
  const suma = items.reduce((a, i) => a + i.w, 0);
  return items.map((i, k) => {
    const v = k === items.length - 1
      ? +(total - items.slice(0, -1).reduce((a, x) => a + +(total * x.w / suma).toFixed(2), 0)).toFixed(2)
      : +(total * i.w / suma).toFixed(2);
    return { ...i, v };
  });
}

function apCalidad(esc, s) {
  if (esc === 'sin-subida' || s.salud.uplink === false) {
    return {
      consumo: { gb_h: null, gb_total: null, horas: null, actividad: null, dispositivos: null },
      velocidad: { bajada: null, subida: null, latencia_ms: null, jitter_ms: null, negociada: null },
      estabilidad: { rssi: null, snr: null, jitter_ms: null, perdida_pct: null },
      capacidad: { clientes: null, max: 32, por_usuario_mbps: null, ctrl: 'airtime fairness' },
    };
  }

  const mala = esc === 'degradado';
  const caido = esc === 'ap-caido';
  const clientes = caido ? 0 : s.clientes.length;
  // Tasa por hora y antiguedad del contador. El titular es la tasa de ahora;
  // gb_total es el acumulado desde que arranco el contador, asi que el promedio
  // del periodo no tiene por que coincidir con la tasa de este momento.
  const gb_h = caido ? 0 : (mala ? 0.8 : 1.2);
  const horas = caido ? 0 : (mala ? 7.2 : 10.5);
  const bajada = mala ? 4.2 : 87.4;
  const subida = mala ? 0.6 : 12.1;
  const rssi = mala ? -84 : -62;
  const snr = mala ? 11 : 38;
  const jitter = mala ? 47.5 : 4.2;

  return {
    consumo: {
      gb_h,
      gb_total: +(gb_h * horas).toFixed(1),
      horas,
      actividad: caido ? [] : reparte(gb_h, mala ? [
        { n: 'Videollamada SD', w: 0.45 },
        { n: 'Sincr. archivos', w: 0.35 },
        { n: 'Navegacion', w: 0.20 },
      ] : [
        { n: 'Streaming 1080p', w: 0.40 },
        { n: 'Videollamada HD', w: 0.28 },
        { n: 'Descargas', w: 0.19 },
        { n: 'Navegacion', w: 0.13 },
      ]).map(a => ({ n: a.n, gb_h: a.v })),
      dispositivos: caido ? [] : reparte(gb_h, mala ? [
        { n: 'movil', w: 0.6 }, { n: 'tablet', w: 0.4 },
      ] : [
        { n: 'smart-tv', w: 0.5 }, { n: 'notebook', w: 0.32 }, { n: 'movil', w: 0.18 },
      ]).map(d => ({ n: d.n, gb_h: d.v, gb: +(d.v * horas * 0.85).toFixed(1) })),
    },
    velocidad: {
      bajada: bajada, subida: subida,
      latencia_ms: s.salud.latencia_ms, jitter_ms: jitter,
      negociada: mala ? '72.2 Mbit/s' : '866.0 Mbit/s',
    },
    estabilidad: { rssi: rssi, snr: snr, jitter_ms: jitter, perdida_pct: mala ? 3.4 : 0.0 },
    capacidad: {
      clientes: clientes, max: 32,
      por_usuario_mbps: clientes ? +(bajada / clientes).toFixed(1) : null,
      ctrl: 'airtime fairness',
    },
  };
}

function clientes(esc, cuantos) {
  const baseClientes = [
    { mac: 'c8:94:02:32:5f:a7', ip: '10.42.0.20', host: 'notebook-cri', senal: '-44', rx: '482.1 MiB', tx: '61.7 MiB', conectado: '01:14:32' },
    { mac: 'a4:5e:60:1c:2f:90', ip: '10.42.0.37', host: 'iphone-jose', senal: '-71', rx: '1204 MiB', tx: '212 MiB', conectado: '06:41:09' },
    { mac: 'd0:5d:8c:44:11:b3', ip: '10.42.0.48', host: 'smart-tv', senal: '-83', rx: '9.7 GiB', tx: '1.2 GiB', conectado: '2 days, 03:11:58' },
  ];
  if (esc === 'sin-subida') return [];
  return baseClientes.slice(0, cuantos ?? baseClientes.length);
}

// ------------------------------------------------------------------- comandos

const CATALOGO = [
  { id: 'iw_dev', grupo: 'Interfaz wifi', nombre: 'Ver las interfaces', desc: 'Lista las placas wifi y su modo.' },
  { id: 'subida_link', grupo: 'Interfaz wifi', nombre: 'Detalle de la subida', desc: 'A que router esta unida, con que senal, canal y velocidad.' },
  { id: 'subida_info', grupo: 'Interfaz wifi', nombre: 'Modo de la placa de subida', desc: 'Datos de la interfaz que se asocia al router.' },
  { id: 'ap_info', grupo: 'Interfaz wifi', nombre: 'Modo del punto de acceso', desc: 'Datos de la interfaz que emite la red.' },
  { id: 'ap_scan', grupo: 'Interfaz wifi', nombre: 'Escanear redes', desc: 'Que redes se ven desde la placa y con que senal.' },
  { id: 'reg', grupo: 'Interfaz wifi', nombre: 'Dominio regulatorio', desc: 'El limite legal de potencia y canales por pais.' },
  { id: 'cap', grupo: 'Interfaz wifi', nombre: 'Capacidades de la placa', desc: 'Bandas y canales que soporta el hardware.' },
  { id: 'respaldo_info', grupo: 'Interfaz wifi', nombre: 'Placa wifi de respaldo', desc: 'Estado del segundo dongle USB.' },
  { id: 'link', grupo: 'Red', nombre: 'Interfaces de red', desc: 'Estado arriba/abajo de cada interfaz.' },
  { id: 'addr', grupo: 'Red', nombre: 'Direcciones IP', desc: 'Que IP tiene cada interfaz.' },
  { id: 'ruta', grupo: 'Red', nombre: 'Tabla de rutas', desc: 'A donde sale cada trafico.' },
  { id: 'dns', grupo: 'Red', nombre: 'Resolutor de nombres', desc: 'Que servidores DNS estan configurados.' },
  { id: 'sockets', grupo: 'Red', nombre: 'Conexiones abiertas', desc: 'Que procesos tienen puertos abiertos.' },
  { id: 'nat', grupo: 'Red', nombre: 'Reglas de NAT', desc: 'Las reglas que comparten la salida a internet.' },
  { id: 'forward', grupo: 'Red', nombre: 'Reglas de reenvio', desc: 'Que trafico se permite pasar del AP al router.' },
  { id: 'ping_google', grupo: 'Red', nombre: 'Prueba a Internet (8.8.8.8)', desc: 'Mide si hay salida a internet y cuanto tarda.' },
  { id: 'ping_cloud', grupo: 'Red', nombre: 'Prueba a Internet (1.1.1.1)', desc: 'Igual, pero contra otro servidor, por si alguno de los dos filtra el tráfico.' },
  { id: 'traceroute', grupo: 'Red', nombre: 'Ruta hacia Internet', desc: 'Por que/what saltos da hasta el destino.' },
  { id: 'dns_test', grupo: 'Red', nombre: 'Resolver un nombre', desc: 'Comprueba si el DNS responde.' },
  { id: 'svc_rep', grupo: 'Servicio', nombre: 'Estado del repetidor', desc: 'Si el servicio esta activo y que hizo en el ultimo arranque.' },
  { id: 'svc_web', grupo: 'Servicio', nombre: 'Estado de esta web', desc: 'Estado del backend que estas viendo.' },
  { id: 'log_rep', grupo: 'Servicio', nombre: 'Registro del punto de acceso', desc: 'Ultimas decisiones del script que levanta el AP.' },
  { id: 'log_wifi', grupo: 'Servicio', nombre: 'Registro de la asociacion', desc: 'Con que red se asocio la placa de subida.' },
  { id: 'journal', grupo: 'Servicio', nombre: 'Registro del sistema', desc: 'Mensajes del servicio con detalle.' },
  { id: 'leases', grupo: 'Servicio', nombre: 'Clientes que pidieron IP', desc: 'Direcciones entregadas por el DHCP del AP.' },
  { id: 'estaciones', grupo: 'Servicio', nombre: 'Estadisticas de los conectados', desc: 'Trafico y tiempo de cada equipo asociado.' },
  { id: 'lsusb', grupo: 'Hardware', nombre: 'Dispositivos USB', desc: 'Modems, dongles y hubs conectados.' },
  { id: 'lsmod_wifi', grupo: 'Hardware', nombre: 'Modulos wifi cargados', desc: 'Que driver maneja cada placa wifi.' },
  { id: 'mem', grupo: 'Hardware', nombre: 'Memoria', desc: 'Cuanta RAM se esta usando.' },
  { id: 'disco', grupo: 'Hardware', nombre: 'Disco', desc: 'Espacio usado en la microSD.' },
  { id: 'temp', grupo: 'Hardware', nombre: 'Temperatura', desc: 'Temperatura de la placa; si pasa de 80 C hay que ventilar.' },
  { id: 'uptime', grupo: 'Hardware', nombre: 'Tiempo encendido', desc: 'Cuanto lleva la placa funcionando y cuanta carga tiene.' },
  { id: 'dmesg', grupo: 'Hardware', nombre: 'Mensajes del kernel', desc: 'Errores recientes del sistema.' },
];

const SALIDAS = {
  iw_dev: 'phy#1\tInterface wlan0\n\tifindex 3\twdev 0x100000001\n\taddr 94:23:72:0f:22:62\n\twdev\t 0x1\nphy#0\tInterface wlx000c43af05e7\n\tifindex 4\twdev 0x200000002\n\taddr 00:0c:43:af:05:e7',
  subida_link: 'Connected to 38:4c:90:d3:72:f0 (on wlx000c43af05e7)\n\tSSID: ARRIS-72F2\n\tfreq: 2437.0\n\tsignal: -62 dBm\n\ttx bitrate: 54.0 MBit/s\n\trx bitrate: 54.0 MBit/s',
  nat: 'Chain POSTROUTING (policy ACCEPT)\ntarget     prot opt source               destination\nMASQUERADE  all  --  anywhere             anywhere             1843921 1180 MiB     402113 261 MiB',
  ping_google: '--- 8.8.8.8 ping statistics ---\n4 packets transmitted, 4 received, 0% packet loss, time 3011ms\nrtt min/avg/max/mdev = 34.102/35.844/37.912/0.981 ms',
  leases: '1798520527  c8:94:02:32:5f:a7  10.42.0.20  notebook-cri  *\n1798520730  a4:5e:60:1c:2f:90  10.42.0.37  iphone-jose   *',
  log_rep: '2026-09-28 08:00:11 INFO  subred AP 10.42.0.1/24\n2026-09-28 08:00:11 INFO  banda 5 GHz canal 36\n2026-09-28 08:00:12 OK    hostapd arriba (pid 4821)\n2026-09-28 08:00:12 OK    dnsmasq escucha DNS en 10.42.0.1:53 y DHCP en :67\n2026-09-28 08:00:13 OK    NAT armado sobre wlx000c43af05e7',
};

const CMD = {
  iw_dev: 'iw dev', subida_link: 'iw dev wlx000c43af05e7 link',
  subida_info: 'iw dev wlx000c43af05e7 info', ap_info: 'iw dev wlan0 info',
  ap_scan: "iw dev wlan0 scan | grep -E '^BSSID|SSID:|signal:|freq:'", reg: 'iw reg get',
  cap: 'iw list | head -40', respaldo_info: 'iw dev wlxccbabd6ea9e9 info 2>&1 | head -6',
  link: 'ip -br link', addr: 'ip -br -4 addr', ruta: 'ip route', dns: 'cat /etc/resolv.conf',
  sockets: 'ss -tunap | head -30', nat: 'iptables -t nat -L POSTROUTING -n -v',
  forward: 'iptables -L FORWARD -n -v', ping_google: 'ping -c 4 -W 3 8.8.8.8',
  ping_cloud: 'ping -c 4 -W 3 1.1.1.1', traceroute: 'traceroute -n -w 1 -q 1 -m 8 8.8.8.8 2>&1 | head -12',
  dns_test: 'getent hosts github.com; getent hosts one.one.one.one',
  svc_rep: 'systemctl status orangepi-repeter --no-pager -l | head -25',
  svc_web: 'systemctl status orangepi-webui --no-pager -l | head -20',
  log_rep: 'tail -n 50 /var/log/repetidor.log', log_wifi: 'tail -n 30 /var/log/conectar-wifi.log',
  journal: 'journalctl -u orangepi-repeter -n 40 --no-pager',
  leases: 'cat /var/lib/misc/dnsmasq.leases', estaciones: 'iw dev wlan0 station dump',
  lsusb: 'lsusb', lsmod_wifi: "lsmod | grep -E 'rt2|rtl8|cfg80211|mac80211|8189|8873|unisoc'",
  mem: 'free -h', disco: 'df -h /',
  temp: "v=$(cat /sys/class/thermal/thermal_zone0/temp 2>/dev/null); [ -n \"$v\" ] && echo \"$((v/1000)) C\" || echo 'sin sensor'",
  uptime: 'uptime', dmesg: 'dmesg | tail -n 30',
};

const LOG = `== punto de acceso ==
2026-09-28 08:00:09 INFO  modo mismo_ssid, banda 5g
2026-09-28 08:00:10 AVISO sin interfaz AP wlan0 todavia, esperando 10s
2026-09-28 08:00:11 INFO  subred AP 10.42.0.1/24
2026-09-28 08:00:11 INFO  banda 5 GHz canal 36
2026-09-28 08:00:12 OK    hostapd arriba (pid 4821)
2026-09-28 08:00:12 OK    dnsmasq escucha DNS en 10.42.0.1:53 y DHCP en :67
2026-09-28 08:00:13 OK    ip_forward=1
2026-09-28 08:00:13 OK    NAT armado sobre wlx000c43af05e7

== asociacion al router ==
Successfully initialized wpa_supplicant
wlx000c43af05e7: Associated with 38:4c:90:d3:72:f0
wpa_supplicant: CTRL-EVENT-CONNECTED - Connection to 38:4c:90:d3:72:f0 completed [id=0 id_str=ARRIS-72F2]`;

// Estado de redes del router en memoria. El mock guarda la clave de verdad
// (como haria el backend en el archivo) pero nunca la devuelve: el GET la
// sustituye por "oculta", igual que la version real. Si se filtra una clave
// aqui, el mock estaria mintiendo sobre lo que hace la placa.
const REDES = [
  { indice: 0, ssid: 'ARRIS-72F2', clave: 'demo-clave-1', bssid: '38:4c:90:d3:72:f0', activa: true },
  { indice: 1, ssid: 'UNET-PARRA', clave: 'demo-clave-2', bssid: '', activa: false },
];

// Lo que devuelve el escaneo: mismo formato que iw, ya parseado.
const VISTAS = [
  { bssid: '38:4c:90:d3:72:f0', ssid: 'ARRIS-72F2', senal: '-52', freq: '2437', canal: '6' },
  { bssid: 'a4:2b:b0:11:22:33', ssid: 'ARRIS-5G', senal: '-61', freq: '5180', canal: '36' },
  { bssid: 'c8:3a:35:9d:44:e1', ssid: 'VECINO-2G', senal: '-78', freq: '2462', canal: '11' },
  { bssid: 'e0:63:da:7c:55:90', ssid: 'CAFETERIA', senal: '-85', freq: '2412', canal: '1' },
];

// Mismas reglas que validaRed() en el backend. Duplicarlas aqui es a proposito:
// si el mock aceptara algo que la placa rechaza, se podiuma ensayar un caso
// que en la placa real falla, que es justo lo que este taller debe evitar.
function validaRed(ssid, clave, bssid) {
  if (ssid.length < 1 || ssid.length > 32) return 'el nombre de la red debe tener entre 1 y 32 caracteres';
  if (/["\\\n\r\t|]/.test(ssid)) return 'el nombre de la red no puede contener comillas, barras invertidas ni el símbolo |';
  if (clave.length < 8 || clave.length > 63) return 'la clave debe tener entre 8 y 63 caracteres';
  if (/["\\\n\r\t]/.test(clave)) return 'la clave no puede contener comillas, barras invertidas ni saltos de línea';
  if (bssid) {
    if (bssid.length !== 17 || !/^([0-9a-f]{2}:){5}[0-9a-f]{2}$/.test(bssid))
      return 'el BSSID debe tener el formato aa:bb:cc:dd:ee:ff';
  }
  return '';
}

// --------------------------------------------------------------------- helpers

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const clampLatencia = (ms) => Math.max(0, Math.min(Number(ms) || 0, 10000));

function cookie(req, nombre) {
  const c = req.headers.cookie || '';
  for (const p of c.split(';')) {
    const [k, ...v] = p.trim().split('=');
    if (k === nombre) return decodeURIComponent(v.join('='));
  }
  return '';
}

function ctx(req, url) {
  return {
    esc: cookie(req, 'esc') || url.searchParams.get('esc') || 'ok',
    lat: clampLatencia(cookie(req, 'lat') || url.searchParams.get('lat')),
  };
}

async function cuerpo(req) {
  const trozos = [];
  for await (const t of req) trozos.push(t);
  if (!trozos.length) return {};
  try { return JSON.parse(Buffer.concat(trozos).toString('utf8')); } catch { return {}; }
}

function json(res, v, code = 200) {
  const s = JSON.stringify(v);
  res.writeHead(code, { 'Content-Type': 'application/json; charset=utf-8', 'Cache-Control': 'no-store' });
  res.end(s);
}

function texto(res, v) {
  res.writeHead(200, { 'Content-Type': 'text/plain; charset=utf-8', 'Cache-Control': 'no-store' });
  res.end(v);
}

const auth = (req, res) => {
  if (sesiones.has(cookie(req, 'repeter_sesion'))) return true;
  json(res, { error: 'sesion no valida o vencida' }, 401);
  return false;
};

async function servirEstatico(req, res, url) {
  let ruta = decodeURIComponent(url.pathname);
  if (ruta === '/' || ruta === '') ruta = '/index.html';
  // El backend Go monta web/frontend/ bajo /static/: el mock hace lo mismo
  if (ruta.startsWith('/static/')) ruta = ruta.slice('/static/'.length);
  const destino = join(FRONTEND, normalize(ruta).replace(/^(\.\.[/\\])+/, ''));
  if (!destino.startsWith(FRONTEND)) { res.writeHead(403).end('fuera del frontend'); return; }
  try {
    const b = await readFile(destino);
    res.writeHead(200, {
      'Content-Type': MIME[extname(destino)] || 'application/octet-stream',
      'Cache-Control': 'no-store',
    });
    res.end(b);
  } catch {
    res.writeHead(404, { 'Content-Type': 'text/plain; charset=utf-8' }).end('no existe: ' + ruta);
  }
}

// ----------------------------------------------------------------------- server

createServer(async (req, res) => {
  const url = new URL(req.url, `http://${req.headers.host || 'localhost'}`);
  const p = url.pathname;
  const c = ctx(req, url);
  if (c.lat) await sleep(c.lat);

  if (!p.startsWith('/api/')) {
    if (url.searchParams.get('esc') || url.searchParams.get('lat')) {
      const partes = [`esc=${encodeURIComponent(c.esc)}`, `lat=${c.lat}`];
      res.setHeader('Set-Cookie', partes.join('; ') + '; Path=/; SameSite=Lax; Max-Age=86400');
    }
    await servirEstatico(req, res, url);
    return;
  }

  const post = async () => { await cuerpo(req); return c; };

  if (p === '/api/session' && req.method === 'GET') {
    return json(res, { autenticado: sesiones.has(cookie(req, 'repeter_sesion')) });
  }
  if (p === '/api/login' && req.method === 'POST') {
    const ent = await cuerpo(req);
    if (!ent.password) return json(res, { error: 'No se ha recibido la clave' }, 400);
    if (ent.password !== 'josecri.24') return json(res, { error: 'clave incorrecta' }, 401);
    sesiones.add('dev-' + Math.random().toString(36).slice(2));
    res.setHeader('Set-Cookie', `repeter_sesion=${[...sesiones].pop()}; Path=/; HttpOnly; SameSite=Lax; Max-Age=43200`);
    return json(res, { status: 'ok' });
  }
  if (p === '/api/logout' && req.method === 'POST') {
    sesiones.delete(cookie(req, 'repeter_sesion'));
    res.setHeader('Set-Cookie', 'repeter_sesion=; Path=/; HttpOnly; Max-Age=-1');
    return json(res, { status: 'ok' });
  }
  if (!auth(req, res)) return;

  if (p === '/api/status' && req.method === 'GET') {
    const s = status(c.esc);
    if (Date.now() < ESPERA_APLICANDO.hasta) s.salud.servicio = 'activating';
    return json(res, s);
  }
  if (p === '/api/modo' && req.method === 'GET') {
    const b = base();
    return json(res, {
      modos: [
        { id: 'mismo_ssid', nombre: 'Mismo SSID del router', desc: 'El punto de acceso repite el nombre y la clave del router. Los equipos seleccionan automáticamente la señal más intensa y no es necesario cambiar de red. Cada equipo recibe una dirección propia (10.42.0.x) y accede a Internet a través del repetidor.' },
        { id: 'ssid_indep', nombre: 'Red independiente', desc: 'El repetidor utiliza un nombre de red y una clave propios. Permite separar el tráfico, aislar invitados o dar soporte a equipos antiguos. Es necesario seleccionar la red de forma explícita.' },
      ],
      bandas: [
        { id: '5g', nombre: '5 GHz', desc: 'Mayor velocidad y menor alcance. Recomendado si se encuentra cerca de la placa.' },
        { id: '24g', nombre: '2.4 GHz', desc: 'Mayor alcance y menor velocidad. Recomendado para cubrir otra habitación o el patio.' },
      ],
      aviso_puente: 'El modo «misma IP del router» no es compatible con esta placa: los tres controladores wifi (rt2800usb, Unisoc y rtl8192eu) responden «Device does not allow enslaving to a bridge». Además, un punto de acceso que repite el nombre del router sin un puente real actúa como señuelo e interrumpe la conexión a Internet de los equipos que se asocien, por lo que ha sido descartado por seguridad.',
      modo: b.modoCfg.modo, banda: b.modoCfg.banda, canal: b.canal, canales: CANALES,
      uplink_tipo: b.uplink_tipo, uplink_usb_if: b.uplink_usb_if, salida_ap: b.salida_ap,
      eth: b.eth, usb_adaptadores: b.usb_adaptadores,
      ssid_indep: b.indep.ssid, pass_indep_cargada: !!b.indep.pass,
      subnet: '10.42.0.0/24', rango_dhcp: '10.42.0.10 - 10.42.0.254', lease: '12h', ip_ap: '10.42.0.1',
    });
  }
  if (p === '/api/modo-indep' && req.method === 'POST') {
    const ent = await post();
    const ssid = String(ent.ssid ?? '').trim();
    let pass = String(ent.pass ?? '').trim();
    // R-06 (espejo del backend): clave vacia = mantener la actual.
    if (pass === '') {
      if (!b.indep.pass) return json(res, { error: 'falta la clave de la red independiente' }, 400);
      pass = b.indep.pass;
    }
    if (ssid.length < 1 || ssid.length > 32) return json(res, { error: 'el nombre de red debe tener entre 1 y 32 caracteres' }, 400);
    if (/["\\\n\r\t]/.test(ssid)) return json(res, { error: 'el nombre de red tiene caracteres no permitidos' }, 400);
    if (pass.length < 8 || pass.length > 63) return json(res, { error: 'la clave debe tener entre 8 y 63 caracteres' }, 400);
    if (/["\\\n\r\t$`;|&<>()#]/.test(pass)) return json(res, { error: 'la clave tiene caracteres no permitidos' }, 400);
    b.indep.ssid = ssid; b.indep.pass = pass;
    return json(res, { status: 'aplicando', nota: 'La red se corta unos segundos mientras se reconfigura.' });
  }
  if (p === '/api/modo' && req.method === 'POST') {
    const ent = await post();
    const modo = String(ent.modo ?? '').trim();
    const banda = String(ent.banda ?? '').trim();
    if (['misma_ip', 'bridge', 'puente', ''].includes(modo)) {
      return json(res, { error: 'El modo puente no es compatible con esta placa: los controladores wifi no admiten la incorporación a un puente. Utilice «Mismo SSID» o «Red independiente».' }, 400);
    }
    if (!['mismo_ssid', 'ssid_indep'].includes(modo)) return json(res, { error: 'modo desconocido: ' + modo }, 400);
    if (!['5g', '24g'].includes(banda)) return json(res, { error: 'banda desconocida: ' + banda + ' (use 5g o 24g)' }, 400);
    const canal = String(ent.canal ?? '').trim();
    if (canal && !CANALES[banda].includes(canal)) {
      return json(res, { error: 'canal no valido para ' + banda + ': use ' + CANALES[banda].join(', ') }, 400);
    }
    const canalFinal = canal || CANALES[banda][0];
    const uplinkTipo = String(ent.uplink_tipo ?? 'usb').trim();
    const uplinkUsbIf = String(ent.uplink_usb_if ?? 'auto').trim();
    const salidaAp = String(ent.salida_ap ?? 'wifi').trim();
    if (!['usb', 'ethernet'].includes(uplinkTipo)) return json(res, { error: 'uplink_tipo desconocido: ' + uplinkTipo }, 400);
    if (uplinkUsbIf !== 'auto' && !/^wlx[0-9a-fA-F]{12}$/.test(uplinkUsbIf)) return json(res, { error: 'uplink_usb_if invalido: use auto o wlx + 12 hex' }, 400);
    if (!['wifi', 'wifi_eth', 'eth'].includes(salidaAp)) return json(res, { error: 'salida_ap desconocida: ' + salidaAp }, 400);
    if (uplinkTipo === 'ethernet' && salidaAp !== 'wifi') return json(res, { error: 'con uplink_tipo=ethernet, end0 es la entrada: salida_ap debe ser wifi' }, 400);
    ESPERA_APLICANDO.hasta = Date.now() + 22000;
    return json(res, {
      status: 'aplicando', modo, banda, canal: canalFinal,
      uplink_tipo: uplinkTipo, uplink_usb_if: uplinkUsbIf, salida_ap: salidaAp,
      anterior: { modo: 'mismo_ssid', banda: '5g', canal: '36', uplink_tipo: 'usb', uplink_usb_if: 'auto', salida_ap: 'wifi' },
      nota: 'La red se corta unos segundos mientras se reconfigura. No te desconectes.',
    });
  }
  if (p === '/api/comandos' && req.method === 'GET') {
    const grupos = [...new Set(CATALOGO.map((x) => x.grupo))].sort().map((g) => ({ grupo: g, comandos: CATALOGO.filter((x) => x.grupo === g) }));
    return json(res, { grupos, total: CATALOGO.length });
  }
  if (p === '/api/comando' && req.method === 'POST') {
    const ent = await post();
    const c2 = CATALOGO.find((x) => x.id === ent.id);
    if (!c2) return json(res, { error: 'Ese comando no figura en la lista' }, 400);
    const salida = SALIDAS[c2.id] ?? `(salida simulada de ${CMD[c2.id]})`;
    return json(res, { id: c2.id, nombre: c2.nombre, cmd: CMD[c2.id], salida, ms: 40 + Math.round(Math.random() * 260) });
  }
  if (p === '/api/logs' && req.method === 'GET') return json(res, { log: LOG });
  if (p === '/api/redes' && req.method === 'GET') {
    // El indice se recalcula en cada GET porque puede haberse borrado algo, y
    // el boton "Quitar" manda ese indice: si se quedara pegado, el segundo
    // borrado en el mock borraria la fila equivocada.
    REDES.forEach((r, i) => (r.indice = i));
    return json(res, REDES.map((r) => ({ ...r, clave: 'oculta' })));
  }
  if (p === '/api/redes' && req.method === 'POST') {
    const { ssid = '', clave = '', bssid = '' } = await cuerpo(req);
    const s = String(ssid).trim(), c = String(clave).trim(), b = String(bssid).trim().toLowerCase();
    const err = validaRed(s, c, b);
    if (err) return json(res, { error: err }, 400);
    const i = REDES.findIndex((r) => r.ssid === s);
    const accion = i >= 0 ? 'actualizada' : 'agregada';
    if (i >= 0) { REDES[i].clave = c; REDES[i].bssid = b; }
    else REDES.push({ indice: REDES.length, ssid: s, clave: c, bssid: b, activa: false });
    ESPERA_APLICANDO.hasta = Date.now() + 30000;
    return json(res, {
      status: 'aplicando', accion, ssid: s, indice: i,
      nota: 'Se reintenta la asociación con el router. La salida a Internet se corta unos segundos y vuelve sola; la red del punto de acceso no se cae.',
    });
  }
  if (p === '/api/redes/borrar' && req.method === 'POST') {
    const crudo = url.searchParams.get('indice');
    // Sin esto, Number(null) es 0 y una peticion sin ?indice= borraba la PRIMERA
    // red. El backend real lo rechaza con Sscanf, asi que aqui tambien.
    if (crudo === null || !/^\d+$/.test(crudo)) return json(res, { error: 'hace falta un índice de red válido' }, 400);
    const i = Number(crudo);
    if (i >= REDES.length) return json(res, { error: 'esa red ya no existe' }, 404);
    const [fuera] = REDES.splice(i, 1);
    ESPERA_APLICANDO.hasta = Date.now() + 30000;
    return json(res, {
      status: 'aplicando', accion: 'eliminada', ssid: fuera.ssid,
      nota: 'Se reintenta la asociación con el router. La salida a Internet se corta unos segundos y vuelve sola; la red del punto de acceso no se cae.',
    });
  }
  if (p === '/api/escanear' && req.method === 'GET') {
    const enUso = REDES.find((r) => r.activa)?.bssid || '';
    return json(res, [...VISTAS].sort((a, b) =>
      a.bssid === enUso ? -1 : b.bssid === enUso ? 1 : Number(b.senal) - Number(a.senal)));
  }
  if (p === '/api/hardware' && req.method === 'GET') return json(res, { usb: 'Bus 001 Device 002: ID 10c4:ea60 Silicon Labs CP210x UART bridge\nBus 001 Device 001: ID 1d6b:0002 Linux Foundation 2.0 root hub', modulos: 'cfg80211\nmac80211\nrt2800usb\nrtl8192eu' });
  if (p === '/api/reiniciar' && req.method === 'POST') {
    ESPERA_APLICANDO.hasta = Date.now() + 30000;
    return json(res, url.searchParams.get('que') === 'placa'
      ? { status: 'reiniciando', nota: 'La placa se apaga y vuelve a encenderse sola en unos 40 segundos.' }
      : { status: 'reiniciando', servicio: 'orangepi-repeter' });
  }

  json(res, { error: 'ruta no implementada en el mock: ' + p }, 404);
}).listen(PUERTO, () => {
  const base = `http://localhost:${PUERTO}`;
  console.log('frontend del repetidor (mock, no toca la placa)');
  console.log('  ' + base);
  console.log('  clave: josecri.24');
  console.log('  escenarios: ' + ['ok', 'degradado', 'sin-subida', 'sin-dns', 'ap-caido', 'sin-servicio', 'reloj'].map((e) => `${base}/?esc=${e}`).join('  '));
  console.log('  lento:   ' + base + '/?lat=1500');
});
