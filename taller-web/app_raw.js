<script>
const $=i=>document.getElementById(i);
let MODO=null, modoSel=null, bandaSel=null, reloj=null, aplicando=false;
let CMDS=[], MARCA=-1, HIST=[], HP=-1;

function esc(s){return String(s==null?'':s).replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]))}
function txt(i,v){$(i).textContent=(v===''||v===null||v===undefined)?'—':String(v)}
function av(el,m,t){const a=$(el);if(!m){a.className='aviso';a.textContent='';return}
  a.className='aviso on '+t;a.textContent=m}

async function api(p,o){
  const r=await fetch(p,Object.assign({headers:{'Content-Type':'application/json'}},o||{}));
  if(r.status===401){fuera();throw new Error('La sesión ha expirado. Vuelva a iniciar sesión.')}
  const j=await r.json().catch(()=>({}));
  if(!r.ok) throw new Error(j.error||('Error '+r.status));
  return j;
}
function fuera(){
  ['side','app','consola'].forEach(x=>$(x).classList.add('oculto'));
  $('login').style.display='grid';
  if(reloj){clearInterval(reloj);reloj=null} aplicando=false; ocultar();
}
function dentro(){
  $('login').style.display='none';
  ['side','app','consola'].forEach(x=>$(x).classList.remove('oculto'));
  modo(); estado(); cmds(); registro(); redes();
  if(!reloj) reloj=setInterval(estado,5000);
}

document.querySelectorAll('#side nav a').forEach(a=>a.onclick=()=>{
  document.querySelectorAll('#side nav a').forEach(x=>x.classList.remove('on'));
  document.querySelectorAll('.vist').forEach(x=>x.classList.remove('on'));
  a.classList.add('on'); $('v-'+a.dataset.v).classList.add('on');
  if(a.dataset.v==='registro') registro();
});
$('entrar').onclick=async()=>{
  av('pwErr',''); $('entrar').disabled=true;
  try{ await api('/api/login',{method:'POST',body:JSON.stringify({password:$('pw').value})});
    $('pw').value=''; dentro() }
  catch(e){ av('pwErr',e.message,'mal') }
  finally{ $('entrar').disabled=false }
};
$('pw').onkeydown=e=>{if(e.key==='Enter')$('entrar').click()};
$('salir').onclick=async()=>{try{await api('/api/logout',{method:'POST'})}catch(e){}fuera()};

/* ---------- internet ---------- */
// El dial se dibuja una vez y despues solo se mueve la aguja.
//
// Escala de 0 a 100 ms, no hasta 500. Con 500 el extremo derecho era inalcanzable
// en la practica: el repetidor mide 36 ms por 5 GHz y 114 ms por 2,4 GHz, asi que
// la aguja vivia en el primer tercio y no se apreciaba ninguna degradacion. A 100
// ms el rango util queda completo, y por encima la aguja se clava en el tope, que
// es justo lo que hay que ver. El rojo arranca en DIAL.corte.
//
// Avance en raiz cuadrada: reparte mejor los valores bajos, que son los del caso
// bueno. Los valores de cada marca estan escritos en el dial, asi que la escala
// no lineal queda a la vista y no hace falta explicarla.
const DIAL={cx:100,cy:100,r:66,abre:120,maxMs:100,corte:60};
const MARCAS=[0,20,40,60,80,100];
const posMs=v=>Math.sqrt(Math.min(Math.max(v,0),DIAL.maxMs)/DIAL.maxMs);
const angMs=v=>-DIAL.abre+2*DIAL.abre*posMs(v);
const pt=(r,a)=>[DIAL.cx+r*Math.cos((a-90)*Math.PI/180), DIAL.cy+r*Math.sin((a-90)*Math.PI/180)];
function arco(r,a0,a1){
  const[x0,y0]=pt(r,a0),[x1,y1]=pt(r,a1);
  return 'M'+x0.toFixed(2)+' '+y0.toFixed(2)+'A'+r+' '+r+' 0 '+(a1-a0>180?1:0)+' 1 '+x1.toFixed(2)+' '+y1.toFixed(2);
}
function linea(r0,r1,a){
  const[x0,y0]=pt(r0,a),[x1,y1]=pt(r1,a);
  return 'M'+x0.toFixed(2)+' '+y0.toFixed(2)+'L'+x1.toFixed(2)+' '+y1.toFixed(2);
}
/* El dial esta duplicado a proposito: uno en el heroe de Estado y otro en la
   tarjeta de Velocidad de Punto de acceso. Son dos lecturas del mismo numero,
   cada una con su propia aguja, y por eso las funciones llevan prefijo: con
   los ids fijos, pintar una movia la aguja de la otra. */
function initDial(p){
  const bien=$(p+'Bien'), mal=$(p+'Mal'), ticks=$(p+'Ticks'), labs=$(p+'Labs'), agujaEl=$(p+'Aguja');
  if(!bien||!mal||!ticks||!labs||!agujaEl){
    console.warn('initDial('+p+'): faltan elementos SVG');
    return;
  }
  try {
    bien.setAttribute('d', arco(DIAL.r, -DIAL.abre, angMs(DIAL.corte)));
    mal.setAttribute('d', arco(DIAL.r, angMs(DIAL.corte), DIAL.abre));
  } catch(e) {
    console.error('initDial('+p+'): error en arco', e);
    return;
  }
  let t='';
  for(let a=-DIAL.abre;a<=DIAL.abre;a+=15) t+='<path class="tick" d="'+linea(DIAL.r+6,DIAL.r+10,a)+'"/>';
  ticks.innerHTML=t;
  // Marcas mayores con números: 0, 20, 40, 60, 80, 100
  let l='';
  for(const v of MARCAS) {
    const a=angMs(v);
    const [x1,y1]=pt(DIAL.r+6,a), [x2,y2]=pt(DIAL.r+12,a);
    l+='<path class="tick-g" d="M'+x1.toFixed(2)+' '+y1.toFixed(2)+' L'+x2.toFixed(2)+' '+y2.toFixed(2)+'"/>';
    // Texto del número ligeramente más afuera
    const [xt,yt]=pt(DIAL.r+18,a);
    const strong = (v===0 || v===100) ? ' tick-label-strong' : '';
    l+='<text x="'+xt.toFixed(1)+'" y="'+(yt+4).toFixed(1)+'" class="tick-label'+strong+'" text-anchor="middle" dominant-baseline="middle">'+v+'</text>';
  }
  labs.innerHTML=l;
  aguja[p]={actual:angMs(0),meta:angMs(0),tween:null};
  dibujaAguja(p,aguja[p].actual);
}

// La aguja se mueve con un rAF que persigue el angulo destino. Se descarta la
// transicion de CSS: `transform-origin` en unidades de usuario depende de
// `transform-box` y del desplazamiento del viewBox, y aqui el pivote tiene que
// ser exactamente el centro. Con el atributo `rotate(a cx cy)` no hay ambiguedad.
const aguja={};
function dibujaAguja(p,a){ $(p+'Aguja').setAttribute('transform','rotate('+a.toFixed(2)+' '+DIAL.cx+' '+DIAL.cy+')') }
function mueveAguja(p,ms,ya){
  const e=aguja[p]; if(!e) return;
  e.meta=angMs(ms);
  if(ya){ e.actual=e.meta; dibujaAguja(p,e.actual); e.tween=null; return }
  if(!e.tween) e.tween=requestAnimationFrame(()=>pasoAguja(p));
}
function pasoAguja(p){
  const e=aguja[p], d=e.meta-e.actual;
  if(Math.abs(d)<0.04){ e.actual=e.meta; e.tween=null }
  else e.actual+=d*0.13;
  dibujaAguja(p,e.actual);
  if(e.tween) e.tween=requestAnimationFrame(()=>pasoAguja(p));
}

// El dial se detiene en 100 ms, asi que el texto tiene que decir por que la aguja
// esta clavada. Por encima del tope se distingue "muy elevada" de "clavada".
function nivelNet(s){
  if(!s.uplink)     return {ms:-1,medido:false,d:'No hay conexión con el router de origen.'};
  if(!s.internet)   return {ms:-1,medido:false,d:'La placa no alcanza el router de salida a Internet.'};
  if(s.dns===false) return {ms:DIAL.maxMs,medido:false,
    d:'Sin resolución de nombres: los sitios no cargan aunque el enlace y el NAT sean correctos. El dial marca el tope por convenio; no es una latencia medida.'};
  const l=s.latencia_ms;
  if(typeof l!=='number'||l<0) return {ms:null,medido:false,d:'Salida a Internet verificada. Latencia no medida por el backend.'};
  if(l<DIAL.corte) return {ms:l,medido:true,d:'La salida a Internet funciona correctamente.'};
  if(l<DIAL.maxMs) return {ms:l,medido:true,d:'La salida a Internet funciona, con retardo apreciable.'};
  return {ms:l,medido:true,d:'La salida a Internet presenta retardos muy elevados: la aguja está en el tope.'};
}
/* Cuando el reloj falla, la columna de detalle debe decir por que, no repetir
   la hora que ya se sabe que esta mal. Se compara contra el reloj del equipo
   que esta mirando la pagina, que es la unica referencia disponible: la placa no
   envia hora de referencia y no hay contra que verificarla. */
function detalleReloj(s){
  if(s.reloj_ok) return s.hora||'—';
  if(!s.hora) return 'Sin hora informada';
  // Sin uplink no hay contra que comparar: la placa no puede pedir una
  // referencia de hora a internet. Eso no es un reloj malo, es una comprobacion
  // que no se pudo hacer, asi que se dice eso y no se acusa a nadie.
  if(s.reloj_estado==='sin_referencia')
    return 'No se pudo comprobar sin conexión a Internet. La hora que ve aquí es la de la placa: '+s.hora;
  // El backend envia "YYYY-MM-DD HH:MM:SS CST". El sufijo de zona no es
  // reconocible para Date.parse, asi que se leen los campos sueltos.
  const m=s.hora.match(/^(\d{4})-(\d{2})-(\d{2})[ T](\d{2}):(\d{2}):(\d{2})/);
  if(!m) return 'Formato de hora no reconocido: '+s.hora;
  const t=new Date(+m[1],+m[2]-1,+m[3],+m[4],+m[5],+m[6]).getTime();
  const dif=Math.round(Math.abs(Date.now()-t)/60000);
  if(dif<1) return 'Sin sincronizar: la diferencia con este equipo es de menos de 1 min';
  if(dif<60) return 'Sin sincronizar: difiere '+dif+' min';
  if(dif<1440) return 'Sin sincronizar: difiere '+Math.round(dif/60)+' h';
  return 'Sin sincronizar: difiere '+Math.round(dif/1440)+' día'+(Math.round(dif/1440)>1?'s':'');
}

/* Las siete comprobaciones, en una sola fuente. La ficha de arriba, el panel
   lateral y la tabla de detalle leen de aqui, asi que no pueden contradecirse:
   antes cada uno armaba su propia cuenta y un fallo podia verse verde en un
   sitio y rojo en otro. */
function comprobaciones(s,u,a){
  return [
    {k:'Conexión al router',     ok:!!s.uplink,              t:u.ssid||'sin asociación'},
    {k:'Conectividad a Internet', ok:!!s.internet,            t:s.internet?'responde 8.8.8.8':'sin respuesta'},
    {k:'Punto de acceso',        ok:!!s.ap,                  t:s.ap?(a.ssid||'activo'):'hostapd detenido'},
    {k:'Servidor DHCP',          ok:!!s.dhcp,                t:s.dhcp?'entrega direcciones en '+(MODO.rango_dhcp||'—'):'sin escucha en el puerto 67'},
    {k:'Resolutor DNS',          ok:!!s.dns,                 t:s.dns?'responde en '+(MODO.ip_ap||'—'):'sin escucha en el puerto 53'},
    {k:'Servicio del repetidor', ok:s.servicio==='active',   t:s.servicio||'—'},
    // ok:null = no se pudo comprobar (no es un fallo). El badge lo distingue de
    // un rojo: antes, sin uplink, el reloj salia "Incorrecto" y metia ruido en
    // la pagina que sirve justamente para Averiguar la averia.
    {k:'Reloj del sistema',      ok:s.reloj_ok===null?null:!!s.reloj_ok, t:detalleReloj(s)},
  ];
}

/* Calidad de la senal del router. Es la causa numero uno de que un repetidor
   vaya lento, y dBm solo no dice nada sin un veredicto al lado: -62 parece un
   numero igual que -88. Los cortes son los habituales para un enlace de este
   tipo; por debajo de -80 el enlace ya no es confiable y conviene decirlo. */
const SENAL_NIV=[
  {max:-60,      v:'Buena',     c:'ok'},
  {max:-70,      v:'Aceptable', c:'ok'},
  {max:-80,      v:'Débil',     c:'warn'},
  {max:-Infinity, v:'Muy débil', c:'mal'},
];
function calidadSenal(db){
  if(db===null||db===undefined||isNaN(db)) return null;
  const n=SENAL_NIV.find(x=>db>=x.max);
  // Relleno = calidad: -90 dBm deja la barra vacia y -30 la llena. Al reves
  // que el dial, donde mas arco recorrido es mas retardo.
  const pct=Math.max(0,Math.min(100,(db+90)/60*100));
  return {txt:n.v, clase:n.c, pct:Math.round(pct)};
}

/* Lo que hay que atender, en orden de prioridad. Antes el panel lateral miraba
   solo las siete comprobaciones, asi que podia decir "Sin novedad" mientras el
   heroe mostraba 364 ms y -84 dBm: los dos veredictos que se pusieron arriba
   no participaban en la cuenta. Ahora los tres nacen de la misma lista. */
function incidencias(s,u,a,f,r){
  const out=[];
  if(r.ms<0) out.push({k:'Sin salida a Internet', t:r.d});
  else if(!r.medido&&r.ms!==null) out.push({k:'Latencia no utilizable', t:r.d});
  else if(r.medido&&r.ms>=DIAL.corte) out.push({k:'Latencia elevada', t:r.d});
  if(s.uplink&&u.senal!==''&&u.senal!=null){
    const db=parseFloat(u.senal), q=calidadSenal(db);
    if(q&&(q.clase==='warn'||q.clase==='mal'))
      out.push({k:'Señal del router '+db+' dBm', t:q.txt+': el enlace al router de origen es '+(q.clase==='mal'?'insuficiente para sostener el tráfico.':'débil y puede causar cortes.')});
  }
  // c.ok===null es "no se pudo comprobar", no un fallo: no va a la lista de
  // incidencias. Con !c.ok solo, un estado neutro aparecia como averia.
  f.filter(c=>c.ok===false).forEach(c=>out.push({k:c.k,t:c.t}));
  return out;
}

/* La seccion del punto de acceso. Los cuatro bloques salen de un solo objeto
   del backend, ap_calidad. Regla del dato ausente: "—" y no 0, para que no se
   lea como "no se esta usando nada" cuando en realidad no se pudo medir. Por
   eso el backend manda null y no un cero cuando no hay salida.
   Los cortes son los mismos criterios que ya usan el dial y las incidencias:
   por debajo de 60 ms, RSSI malo y jitter alto. */
const AP_CORTES = {
  // Umbrales realistas para WiFi 5/6 en repetidor casero
  bajada_mal: 30, bajada_warn: 60,      // Mbit/s: <30 mal, <60 aviso
  snr_mal: 15, snr_warn: 25,            // dB
  jitter_mal: 30, jitter_warn: 10,      // ms
  ocupacion_warn: 0.8,
};

function filaAp(k, v, id){
  return '<li><span>'+esc(k)+'</span><b'+(id?' id="'+id+'"':'')+'>'+esc(v)+'</b></li>';
}
function apNum(x, suf){
  return (x===null||x===undefined)?'\u2014':(x+suf);
}
function apColor(id, nivel){
  $(id).className='ap-c'+(nivel?' '+nivel:'');
}

function pintaApCalidad(d,s,u){
  const q=d.ap_calidad;
  const v=(q&&q.velocidad)||{}, e=(q&&q.estabilidad)||{},
        k=(q&&q.capacidad)||{};
  const r=nivelNet(s), db=parseFloat(u.senal), qs=calidadSenal(db);

  // 0 clientes es la firma del AP caido
  const caido=(k.clientes===0);

  /* Velocidad: la bajada es el titular, pero el dial es de latencia. La fila de
     latencia lleva id propio porque es de ahi de donde lee la aguja: si el
     dial y el numero se escribieran desde dos sitios, podrian contradecirse. */
  txt('apVelV', apNum(v.bajada,''));
  const lec=lecturaLatencia(r);
  const latTxt = lec.n===null ? lec.txt : lec.n+' ms';
  $('apVelL').innerHTML =
      filaAp('Subida',    apNum(v.subida,' Mbit/s')) +
      filaAp('Latencia',  latTxt, 'apLatV') +
      filaAp('Jitter',    apNum(v.jitter_ms,' ms')) +
      filaAp('Negociada', apNum(v.negociada,''));
  txt('apVelN', lec.nota);

  // el corte lo marca lo que este peor: la latencia es el corte duro y la
  // bajada el que avisa antes de que se note.
  let nv='';
  if (r.ms!==null && (r.ms<0 || r.ms>=DIAL.corte)) nv='mal';
  else if (v.bajada!==null&&v.bajada!==undefined&&v.bajada<AP_CORTES.bajada_mal) nv='mal';
  else if (v.bajada!==null&&v.bajada!==undefined&&v.bajada<AP_CORTES.bajada_warn) nv='warn';
  apColor('apVel', nv);

  // ---- estabilidad: manda el SNR, que es intensidad ya descontado el ruido
  txt('apEstV', apNum(e.snr,''));
  $('apEstL').innerHTML =
      filaAp('RSSI',        apNum(e.rssi,' dBm')) +
      filaAp('Jitter',      apNum(e.jitter_ms,' ms')) +
      filaAp('Paquetes perdidos', apNum(e.perdida_pct,' %'));
  let ne='';
  const jt=e.jitter_ms;
  if (jt!==null&&jt!==undefined&&jt>AP_CORTES.jitter_mal) ne='mal';
  else if (jt!==null&&jt!==undefined&&jt>AP_CORTES.jitter_warn) ne='warn';
  else if (e.snr!==null&&e.snr!==undefined){
    if (e.snr<AP_CORTES.snr_mal) ne='mal';
    else if (e.snr<AP_CORTES.snr_warn) ne='warn';
  }
  // el cono y la barra son de la senal del router, que es el mismo RSSI
  if (qs){
    txt('apEstN', qs.txt+' · '+(u.ssid||'sin SSID'));
    $('apEstBar').style.width=qs.pct+'%';
    if (!ne) ne=qs.clase;
  } else {
    txt('apEstN', s.uplink?'La API no trae el valor':'Sin asociación al router');
    $('apEstBar').style.width='0%';
    if (!ne) ne='mal';
  }
  apColor('apEst', ne);

  // ---- capacidad: llenado del AP y el reparto que le toca a cada equipo
  const oc = (k.clientes!==null&&k.clientes!==undefined&&k.max)
    ? k.clientes/k.max : null;
  txt('apCapV', (k.clientes===null||k.clientes===undefined)?'\u2014':(k.clientes+'/'+k.max));
  $('apCapL').innerHTML =
      filaAp('Por usuario', apNum(k.por_usuario_mbps,' Mbit/s')) +
      filaAp('Puestos',      String(k.max)) +
      filaAp('Controlador', apNum(k.ctrl,''));
  apColor('apCap', caido?'mal':((oc!==null&&oc>=AP_CORTES.ocupacion_warn)?'warn':''));
}

function pintaFichas(d,s,u,a,f){
  const r=nivelNet(s);

  /* Panel lateral: solo lo que hay que atender. Cuando no hay nada, lo dice y
     termina; no repite siete aciertos para llenar el hueco. */
  const cuerpo=$('latBody');
  const inc=incidencias(s,u,a,f,r);
  if(!inc.length){
    txt('latH','Sin novedad');
    // Las comprobaciones en estado neutro (ok===null) no cuentan como
    // correctas: no se comprobaron. El texto tiene que decirlo.
    const nc=f.filter(c=>c.ok===null).length;
    cuerpo.innerHTML='<div class="todo-ok"><span class="sello" aria-hidden="true">&#10003;</span>'+
      '<p>Sin incidencias. La conexión, la señal y las '+f.filter(c=>c.ok===true).length+
      ' comprobaciones están correctas'+(nc?('; '+nc+' no se pudo comprobar'):'')+'.</p></div>';
  }else{
    txt('latH',inc.length===1?'1 punto requiere atención':inc.length+' puntos requieren atención');
    cuerpo.innerHTML=inc.map(c=>
      '<div class="fila-falla"><div class="m"><b>'+esc(c.k)+'</b><span>'+esc(c.t)+
      '</span></div></div>').join('');
  }

}

/* El heroe se quedo sin dial y sin lectura: los dos viven ahora dentro de las
   fichas de arriba, junto al numero que explican. Aqui solo queda el texto que
   dice que significa ese numero. */
/* La lectura de la latencia se muestra en dos lugares, el heroe de Estado y la
   tarjeta de Velocidad de Punto de acceso, y tiene que decir lo mismo en los
   dos. Por eso vive aqui una sola vez: cuando las dos copiasiau cargo de
   calcularla, una mostraba 100 ms y la otra "—" en el mismo render. */
function lecturaLatencia(r){
  if (r.ms===null) return {n:null, txt:'sin medir', nota:r.d};
  if (r.ms<0)     return {n:null, txt:'—',        nota:r.d};
  if (!r.medido)  return {n:null, txt:'—',        nota:r.d};
  const n=Math.round(r.ms);
  return {n, txt:String(n), nota: r.ms<DIAL.corte
    ? ('Correcta, por debajo de '+DIAL.corte+' ms')
    : ('Alta: '+n+' ms de respuesta')};
}

function pintaNet(s,u){
  const r=nivelNet(s), lec=lecturaLatencia(r);
  $('netDetalle').textContent=r.d;
  txt('hLat', lec.n===null?'—':String(lec.n));

  // El heroe se pone rojo o ambar por lo que este peor entre la salida y la
  // senal del router, que es la misma cuenta que hace la tarjeta de Velocidad
  // en Punto de acceso. Se recalcula en los dos, no se copia el resultado.
  const db=parseFloat(u.senal), q=calidadSenal(db);
  txt('hSen', isNaN(db)?'—':String(Math.round(db)));
  txt('hSenTxt', q?q.txt:'Sin lectura');
  $('hCono').setAttribute('aria-label','Intensidad de la señal del router: '+
    (q?db+' dBm, '+q.txt.toLowerCase():'sin valor'));

  let cl='ok';
  if (r.ms!==null && (r.ms<0 || r.ms>=DIAL.corte)) cl='mal';
  else if (!s.uplink) cl='mal';
  else if (q && q.clase==='mal') cl='mal';
  else if (q && q.clase==='warn') cl='warn';
  $('panelNet').className='net '+cl;

  $('panelNet').setAttribute('aria-label','Conexión a Internet: '+
    (r.ms===null?'salida verificada, latencia no medida':r.ms<0?'sin salida':Math.round(r.ms)+' milisegundos')+
    (q?('; señal del router '+q.txt):''));
}

/* La aguja se lee del propio numero que muestra la ficha. No recibe el valor
   de la API: lee el texto de #apLatV. Asi el dial y el numero no pueden
   contradecirse, ni aunque otro fragmento escriba esa celda. Los dos casos sin
   numero se distinguen por el texto, porque no significan lo mismo: "sin medir"
   es un enlace verificado al que le falta la medida (aguja al origen, en
   blanco), y la raya larga es que no hay salida (aguja al tope, en rojo). */
let primeraCarga=true;
function agujaDesdeLectura(){
  // Cada dial lee el numero que tiene al lado: el heroe #hLat y la fila
  // #apLatV. Los dos muestran la misma latencia, asi que las dos agujas
  // terminan siempre en el mismo angulo, pero sin compartir celda: si una se
  // queda sin pintar, la otra sigue siendo la que dice la verdad.
  for(const p of ['d','h']){
    const t=$(p==='d'?'apLatV':'hLat').textContent.trim();
    if(t==='\u2014'){ mueveAguja(p,DIAL.maxMs,primeraCarga); continue }
    const n=parseFloat(t);
    mueveAguja(p,isNaN(n)?0:n,primeraCarga);
  }
  primeraCarga=false;
}

/* ---------- estado ---------- */
async function estado(){
  let d; try{ d=await api('/api/status') }catch(e){ return }
  const u=d.uplink,a=d.ap,s=d.salud,si=d.sistema;

  // f se calcula antes de usarse: antes iba despues de pintaFichas() y era un
  // ReferenceError por zona muerta temporal, no un detalle de estilo.
  const f=comprobaciones(s,u,a);

  const cs0=d.clientes||[];

  pintaNet(s,u);
  pintaFichas(d,s,u,a,f);
  // La aguja se deduce de lo que quedo escrito en #apLatV, que es una fila que
  // arma pintaApCalidad. Por eso va aca y no adentro de pintaFichas: leida
  // antes, la aguja usaba el dato del render anterior y en el primero no tinha
  // nada de donde sacarse.
  pintaApCalidad(d,s,u);
  agujaDesdeLectura();
  pintaRecuperacion(d);

  txt('e1',u.ssid); txt('e2',u.bssid);
  txt('e4',(u.canal?('canal '+u.canal):'')+(u.frecuencia?(' · '+u.frecuencia):''));
  txt('e5',u.ip); txt('e6',u.gateway);
  txt('a1',a.ssid);
  txt('a2',(a.banda?a.banda+' · ':'')+(a.canal?'canal '+a.canal:'')+(a.frecuencia?' · '+a.frecuencia:''));
  txt('a6',a.bssid);
  txt('a3',a.ip); txt('a4',MODO?MODO.subnet:''); txt('a5',MODO?MODO.rango_dhcp:''); txt('a7',s.nat);
  const mismoNombre=!!(a.ssid&&u.ssid&&a.ssid===u.ssid&&a.bssid&&u.bssid&&a.bssid!==u.bssid);
  $('notaMismo').classList.toggle('oculto',!mismoNombre);
  if(mismoNombre) txt('notaBssid',a.bssid);
  txt('s1',si.uptime); txt('s2',si.ram); txt('s3',si.temp); txt('s4',si.disco); txt('s5',si.kernel);

  $('salud').innerHTML=f.map(c=>
    `<tr><td>${esc(c.k)}</td><td><span class="fx ${c.ok===null?'nc':(c.ok?'ok':'no')}">${c.ok===null?'No comprobado':(c.ok?'Correcto':'Incorrecto')}</span></td><td class="mono">${esc(c.t)}</td></tr>`).join('');

  const mal=[];
  if(!s.uplink)mal.push('conexión al router');
  if(!s.internet)mal.push('conectividad');
  if(!s.ap)mal.push('punto de acceso');
  if(s.dhcp===false)mal.push('DHCP');
  if(s.dns===false)mal.push('DNS');
  if(s.servicio!=='active')mal.push('servicio');
  const cl=mal.length?'err':(s.reloj_ok===false?'warn':'ok');
  $('pt').className='punto '+cl;
  txt('ptTxt',mal.length?mal.join(' · '):'En servicio');
  $('pt2').innerHTML=`<span class="mono">${esc(s.hora)}</span>`;

  const st=(h)=>`<div>${h}</div>`;
  $('st').innerHTML=
    st('Router<b>'+esc(u.ssid||'—')+'</b>')+st('Señal<b>'+esc(u.senal||'—')+'</b>')+
    st('Punto de acceso<b>'+esc(a.ssid||'—')+'</b>')+st('Banda<b>'+esc((a.banda?a.banda:'—'))+'</b>')+
    st('Clientes<b>'+cs0.length+'</b>')+st('NAT<b>'+esc(s.nat)+'</b>');
  $('st2').innerHTML=st('Modo<b>'+esc(d.modo)+'</b>')+st('Banda<b>'+esc(d.banda==='5g'?'5 GHz':'2.4 GHz')+'</b>')+
    st('Subred<b>'+esc(d.subred_clientes)+'</b>')+st('DHCP<b>'+esc(MODO?MODO.rango_dhcp:'—')+'</b>');
  $('st3').innerHTML=st('Conectados<b>'+cs0.length+'</b>')+
    st('DHCP<b>'+esc(MODO?MODO.rango_dhcp:'—')+'</b>')+st('Banda<b>'+esc(a.banda||'—')+'</b>')+
    st('Canal<b>'+esc(a.canal||'—')+'</b>');

  clientes(cs0);
}
/* ---------- recuperacion ---------- */
/* El backend decide el motivo y los pasos (diagnostico() en main.go) porque es
   quien sabe el estado real de la placa. Aqui solo se pinta: duplicar esa logica
   en el navegador dejaria dos verdades que se contradicen en cuanto una cambia.
   Cuando algo falla, esto va arriba de todo: primero por donde entrar y que
   hacer, despues los numeros. */
function pintaRecuperacion(d){
  const g=d.diagnostico;
  const box=$('recup');
  if(!g){ box.hidden=true; return }
  // Con todo en verde el panel no se oculta: sigue diciendo por donde entrar, que
  // es justo lo que se busca cuando se abre la web para comprobar que todo bien.
  box.hidden=false;
  box.classList.toggle('ok',!!g.ok);
  txt('recupTitulo',g.titulo||'Estado');
  txt('recupDetalle',g.detalle||'');

  const ds=g.direcciones||[];
  $('recupDirs').hidden=!ds.length;
  $('recupDirLista').innerHTML=ds.map(x=>
    `<div class="dir"><a href="${esc(x.url)}">${esc(x.url)}</a><span>${esc(x.nota||'')}</span></div>`).join('');

  const ps=g.pasos||[];
  $('recupPasos').hidden=!ps.length;
  $('recupPasoLista').innerHTML=ps.map(p=>`<li>${esc(p)}</li>`).join('');
}

function clientes(cs){
  $('cliVacio').classList.toggle('oculto',cs.length>0);
  $('cliBody').innerHTML=cs.map(c=>`<tr>
    <td class="mono">${esc(c.mac)}</td><td class="mono">${esc(c.ip||'—')}</td>
    <td>${esc(c.host||'—')}</td><td class="mono">${esc(c.senal||'—')}</td>
    <td class="mono">${esc(c.rx||'—')}</td><td class="mono">${esc(c.tx||'—')}</td>
    <td class="mono">${esc(c.conectado||'—')}</td></tr>`).join('');
}

/* ---------- modo ---------- */
async function modo(){
  MODO=await api('/api/modo');
  modoSel=MODO.modo; bandaSel=MODO.banda;
  const D={mismo_ssid:'El punto de acceso repite el nombre y la clave del router. Los equipos seleccionan automáticamente la señal más intensa.',
           ssid_indep:'Red con nombre y clave propios. Es necesario seleccionar la red de forma explícita.'};
  $('opciones').innerHTML=MODO.modos.map(m=>
    `<label class="op ${m.id===modoSel?'on':''}" data-m="${m.id}">
      <input type="radio" name="mo" ${m.id===modoSel?'checked':''}>
      <span class="c"><span class="t">${esc(m.nombre)}<span class="tag">NAT</span></span>
      <span class="d">${esc(D[m.id]||'')}</span></span></label>`).join('');
  const B={'5g':['5 GHz','canal 36'],'24g':['2.4 GHz','canal 11']};
  $('bandas').innerHTML=MODO.bandas.map(b=>
    `<label class="op ${b.id===bandaSel?'on':''}" data-b="${b.id}">
      <input type="radio" name="ba" ${b.id===bandaSel?'checked':''}>
      <span class="c"><span class="t">${esc(B[b.id]?B[b.id][0]:b.nombre)}<span class="tag">${esc(B[b.id]?B[b.id][1]:'')}</span></span></span></label>`).join('');
  if(MODO.ssid_indep)$('iSsid').value=MODO.ssid_indep;
  if(MODO.pass_indep)$('iPass').value=MODO.pass_indep;
  $('cajaInd').classList.toggle('oculto',modoSel!=='ssid_indep');
  $('noPuente').textContent=MODO.aviso_puente||'';
  document.querySelectorAll('#opciones .op').forEach(e=>e.onclick=()=>{
    document.querySelectorAll('#opciones .op').forEach(x=>x.classList.remove('on'));
    e.classList.add('on'); modoSel=e.dataset.m;
    $('cajaInd').classList.toggle('oculto',modoSel!=='ssid_indep'); marcar();
  });
  document.querySelectorAll('#bandas .op').forEach(e=>e.onclick=()=>{
    document.querySelectorAll('#bandas .op').forEach(x=>x.classList.remove('on'));
    e.classList.add('on'); bandaSel=e.dataset.b; marcar();
  });
  marcar();
}
$('copiarAnclaje').onclick=async()=>{
  const b=$('a6').textContent, s=$('a1').textContent;
  if(!b||b==='—') return;
  const t=`nmcli dev wifi connect "${s}" password "<CLAVE>" bssid ${b}`;
  try{await navigator.clipboard.writeText(t);$('copiarAnclaje').textContent='Copiado'}
  catch(e){$('copiarAnclaje').textContent='No fue posible'}
  setTimeout(()=>$('copiarAnclaje').textContent='Copiar',1800);
};

$('verClave').onclick=()=>{
  const p=$('iPass');
  p.type = p.type==='password' ? 'text' : 'password';
  $('verClave').textContent = p.type==='password' ? 'Ver' : 'Ocultar';
};
function marcar(){
  const d=modoSel!==MODO.modo||bandaSel!==MODO.banda;
  $('aplicar').disabled=!d; $('notaCambio').textContent=d?'Cambios pendientes':'Configuración aplicada';
}
$('aplicar').onclick=async()=>{
  if(aplicando)return;
  if(modoSel==='ssid_indep'){
    const s=$('iSsid').value.trim(),p=$('iPass').value.trim();
    if(!s) return av('aviso2','No se ha indicado el nombre de la red.','mal');
    if(p.length<8) return av('aviso2','La clave debe contener al menos 8 caracteres.','mal');
  }
  aplicando=true; $('aplicar').disabled=true;
  try{
    if(modoSel==='ssid_indep')
      await api('/api/modo-indep',{method:'POST',body:JSON.stringify({ssid:$('iSsid').value.trim(),pass:$('iPass').value.trim()})});
    const r=await api('/api/modo',{method:'POST',body:JSON.stringify({modo:modoSel,banda:bandaSel})});
    if(r.status==='sin_cambios'){av('aviso2','La configuración ya era esa.','av');marcar()}
    else{av('aviso2','Aplicando la configuración. La red se interrumpirá entre 15 y 30 segundos; esta página permanecerá disponible.','av');esperar()}
  }catch(e){ av('aviso2',e.message,'mal') }
  finally{ setTimeout(()=>aplicando=false,2500) }
};
function esperar(){
  let n=0;
  const t=setInterval(async()=>{
    n++;
    try{
      const d=await api('/api/status');
      clearInterval(t);aplicando=false;
      await modo();estado();registro();
      av('aviso2','Cambio aplicado: '+d.modo+' en '+(d.banda==='5g'?'5 GHz':'2.4 GHz')+'.','ok');
      setTimeout(()=>av('aviso2',''),5000);
    }catch(e){ if(n>30){clearInterval(t);aplicando=false;av('aviso2','La placa no ha respondido. Consulte el registro.','mal')} }
  },3000);
}

/* ---------- consola ---------- */
async function cmds(){
  const d=await api('/api/comandos');
  CMDS=d.grupos.flatMap(g=>g.comandos);
  $('ayuda').textContent=CMDS.length+' comandos · solo lectura';
}
function filtrar(q){
  q=q.trim().toLowerCase();
  if(!q) return CMDS;
  return CMDS.filter(c=>(c.nombre+' '+c.desc+' '+c.grupo).toLowerCase().includes(q));
}
function pinta(q){
  const r=filtrar(q);
  if(!r.length){$('pista').innerHTML='<div class="vacio">Ningún comando coincide con el criterio indicado.</div>';$('pista').style.display='block';return}
  let h='',g='';
  r.forEach((c,i)=>{
    if(c.grupo!==g){g=c.grupo;h+='<div class="g">'+esc(g)+'</div>'}
    h+=`<div class="o ${i===MARCA?'mar':''}" data-i="${c.id}"><b>${esc(c.nombre)}</b><span>${esc(c.desc)}</span></div>`;
  });
  $('pista').innerHTML=h; $('pista').style.display='block';
  $('pista').querySelectorAll('.o').forEach(e=>e.onmousedown=ev=>{ev.preventDefault();correr(e.dataset.i)});
}
function ocultar(){$('pista').style.display='none';MARCA=-1}
function cerrarSalida(){$('salida').style.display='none';$('ver').style.display='none'}

$('entrada').addEventListener('focus',()=>pinta($('entrada').value));
$('entrada').addEventListener('input',()=>{MARCA=-1;pinta($('entrada').value)});
$('entrada').addEventListener('blur',()=>setTimeout(ocultar,150));
$('entrada').addEventListener('keydown',e=>{
  if(e.key==='Enter'){
    const v=$('entrada').value.trim();
    if(!v) return;
    const r=filtrar(v);
    if(r.length===1) correr(r[0].id);
    else if(r.length>1 && MARCA>=0) correr(r[MARCA].id);
    else { HIST.push(v);HP=HIST.length; $('entrada').value=''; ocultar();
      if(!r.length) mostrarError('No existe ningún comando con el nombre "'+v+'". Introduzca parte del nombre para consultar la lista.') }
  }
  else if(e.key==='ArrowDown'||e.key==='ArrowUp'){
    const r=filtrar($('entrada').value);
    if(!r.length) return;
    e.preventDefault();
    MARCA+=e.key==='ArrowDown'?1:-1;
    if(MARCA<0)MARCA=r.length-1; if(MARCA>=r.length)MARCA=0;
    pinta($('entrada').value);
  }
  else if(e.key==='Escape'){ ocultar();$('entrada').blur() }
  else if(e.key==='ArrowUp' && !$('entrada').value && HIST.length){
    e.preventDefault(); HP=Math.max(0,HP-1); $('entrada').value=HIST[HP]||'';
  }
});
document.addEventListener('click',e=>{
  if(!e.target.closest('#pista')&&!e.target.closest('#consola')) ocultar();
});

async function correr(id){
  let c=CMDS.find(x=>x.id===id);
  const v=$('entrada').value.trim();
  if(v){HIST.push(v);HP=HIST.length}
  $('entrada').value=''; ocultar();
  if(!c) return;
  try{
    const r=await api('/api/comando',{method:'POST',body:JSON.stringify({id})});
    $('salida').style.display='flex';
    $('salCmd').textContent='$ '+r.cmd;
    $('salMs').textContent=r.ms+' ms';
    $('salTxt').textContent=r.salida||'(sin salida)';
    $('ver').style.display='none';
    $('salida').scrollTop=0;
  }catch(e){ mostrarError(e.message) }
}
function mostrarError(t){
  $('salida').style.display='flex';
  $('salCmd').textContent='$ error'; $('salMs').textContent=''; $('salTxt').textContent=t;
  $('ver').style.display='none';
}
$('cerrarSal').onclick=cerrarSalida;
$('ver').onclick=()=>{$('salida').style.display='flex';$('ver').style.display='none'};
$('copiar').onclick=async()=>{
  try{await navigator.clipboard.writeText($('salCmd').textContent+'\n'+$('salTxt').textContent);
    $('salMs').textContent='copiado'}catch(e){$('salMs').textContent='no fue posible'}
};

/* ---------- resto ---------- */
async function registro(){
  try{const r=await api('/api/logs');$('reg').textContent=r.log||'(vacío)';
    $('reg').scrollTop=$('reg').scrollHeight}catch(e){}
}
$('recargar').onclick=registro;
/* ---------- redes del router ----------
   Agregar y quitar redes vive aqui y no en la seccion del punto de acceso
   porque son dos cosas distintas: ahi se configura la red que EMITE la placa,
   aqui las redes a las que la placa se CONECTA. Antes los pasos del
   diagnostico mandaban a la seccion equivocada por esa confusion.

   Las claves no se leen nunca: el backend devuelve "oculta" y al guardar se
   manda solo la de la red que se esta editando. Asi nadie que abra la pagina
   puede sacarle las contrasenas del router a la placa. */
async function bssidEnUso(){
  try{
    const s=await api('/api/status');
    return (s.uplink&&s.uplink.bssid||'').toLowerCase();
  }catch(e){ return '' }
}

async function redes(){
  try{const n=await api('/api/redes');
    $('redBody').innerHTML=n.length?n.map(x=>`<tr>
      <td>${esc(x.ssid)}${x.activa?' <span class="chip ok">en uso</span>':''}</td>
      <td class="mono">${esc(x.bssid||'no')}</td>
      <td style="text-align:right"><button class="p" data-borrar="${x.indice}">Quitar</button></td>
    </tr>`).join('')
    :'<tr><td colspan="3" style="color:var(--txt3)">No hay ninguna red guardada. La placa no podrá conectarse a ningún router.</td></tr>';
    $('redBody').querySelectorAll('[data-borrar]').forEach(b=>b.onclick=()=>borrarRed(+b.dataset.borrar));
  }catch(e){}
}

async function guardarRed(){
  const ssid=$('rSsid').value.trim(), clave=$('rClave').value, bssid=$('rBssid').value.trim();
  av('redAviso','');
  if(!ssid) return av('redAviso','Falta el nombre de la red.','mal');
  if(clave.length<8) return av('redAviso','La clave debe tener al menos 8 caracteres.','mal');
  $('rAdd').disabled=true;
  try{
    const r=await api('/api/redes',{method:'POST',body:JSON.stringify({ssid,clave,bssid})});
    $('rSsid').value=''; $('rClave').value=''; $('rBssid').value='';
    await redes();
    av('redAviso',(r.accion==='actualizada'?'Red actualizada: ':'Red guardada: ')+ssid+'. Buscando el router…','ok');
    setTimeout(esperar,3000);
  }catch(e){ av('redAviso',e.message,'mal') }
  finally{ $('rAdd').disabled=false }
}

async function borrarRed(i){
  let ssid='';
  try{ssid=(await api('/api/redes'))[i]?.ssid||''}catch(e){}
  if(!confirm('¿Quitar la red «'+(ssid||'#'+i)+'»?\n\nLa placa dejará de poder conectarse a ella. Si era la única, se quedará sin salida a Internet hasta que agregue otra.'))return;
  try{
    const r=await api('/api/redes/borrar?indice='+i,{method:'POST'});
    await redes();
    av('redAviso','Red quitada: '+r.ssid+'. Buscando otro router…','ok');
    setTimeout(esperar,3000);
  }catch(e){ av('redAviso',e.message,'mal') }
}

$('rAdd').onclick=guardarRed;
$('rScan').onclick=async()=>{
  $('rScan').disabled=true; av('redAviso','Escaneando redes…','av');
  try{
    const v=await api('/api/escanear');
    if(!v.length){ av('redAviso','No se ve ninguna red. Acérquese al router y vuelva a intentarlo.','mal'); return }
    const sel=$('rScanList');
    sel.hidden=false;
    // El "(en uso)" se marca con el BSSID que la placa tiene asociado ahora
    // mismo, no con el primero de la lista. El backend ya deja la red en uso
    // la primera, asi que ahi no bastaba con mirar la posicion.
    const enUso=await bssidEnUso();
    sel.innerHTML=v.map(x=>`<option value="${esc(x.BSSID)}|${esc(x.SSID)}">${esc(x.SSID||'(sin nombre)')} · canal ${esc(x.Canal||'?')} · ${esc(x.Senal)} dBm${x.BSSID&&x.BSSID===enUso?' · en uso':''}</option>`).join('');
    av('redAviso','Elija una red de la lista para copiar su nombre y su BSSID.','ok');
  }catch(e){ av('redAviso',e.message,'mal') }
  finally{ $('rScan').disabled=false }
};
$('rScanList').onchange=e=>{
  const [b,s]=e.target.value.split('|');
  $('rSsid').value=s||''; $('rBssid').value=b||'';
  $('rClave').focus();
  av('redAviso','Datos copiados. Escriba la clave del router y pulse Agregar.','av');
};
$('rOcultar').onclick=()=>{
  const c=$('rClave');
  c.type = c.type==='password'?'text':'password';
  $('rOcultar').textContent = c.type==='password'?'Ver':'Ocultar';
};

$('bSvc').onclick=async()=>{
  if(!confirm('¿Reiniciar el servicio del repetidor?\n\nLa red se interrumpirá entre 15 y 30 segundos. Esta página permanecerá disponible.'))return;
  try{await api('/api/reiniciar',{method:'POST'});av('aviso2','Reinicio del servicio en curso…','av');setTimeout(esperar,5000)}catch(e){av('aviso2',e.message,'mal')}
};
$('bReb').onclick=async()=>{
  if(!confirm('¿Apagar y encender la placa?\n\nLa placa volverá a funcionar en unos 40 segundos y esta página se interrumpirá.'))return;
  try{await api('/api/reiniciar?que=placa',{method:'POST'});av('aviso2','La placa se apagará. Volverá a funcionar en unos 40 segundos.','av')}catch(e){av('aviso2',e.message,'mal')}
};

// Inicializar dials de forma robusta: esperar a que existan los elementos SVG
function initDialsRobusto() {
  const requeridos = ['hBien','hMal','hTicks','hLabs','hAguja','dBien','dMal','dTicks','dLabs','dAguja'];
  const faltantes = requeridos.filter(id => !document.getElementById(id));
  if (faltantes.length > 0) {
    console.log('initDials: esperando elementos, faltan:', faltantes);
    setTimeout(initDialsRobusto, 50);
    return;
  }
  initDial('d');
  initDial('h');
}
if (document.readyState === 'loading') {
  document.addEventListener('DOMContentLoaded', initDialsRobusto);
} else {
  initDialsRobusto();
}

(async()=>{try{const s=await api('/api/session');if(s&&s.autenticado)dentro();else fuera()}catch(e){fuera()}})();
