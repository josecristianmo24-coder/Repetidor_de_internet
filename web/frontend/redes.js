/* ---------- redes.js: CRUD de redes del router ---------- */
/* Agregar y quitar redes vive aqui y no en la seccion del punto de acceso
   porque son dos cosas distintas: ahi se configura la red que EMITE la placa,
   aqui las redes a las que la placa se CONECTA.

   Las claves no se leen nunca: el backend devuelve "oculta" y al guardar se
   manda solo la de la red que se esta editando. Asi nadie que abra la pagina
   puede sacarle las contrasenas del router a la placa. */

import { $, esc, av } from './ui.js';
import { api } from './api.js';
import { esperar } from './network.js';

async function redes() {
  try {
    const n = await api('/api/redes');
    $('redBody').innerHTML = n.length ? n.map(x => `<tr>
      <td>${esc(x.ssid)}${x.activa ? ' <span class="chip ok">en uso</span>' : ''}</td>
      <td class="mono">${esc(x.bssid || 'no')}</td>
      <td style="text-align:right"><button class="p" data-borrar="${x.indice}">Quitar</button></td>
    </tr>`).join('')
      : '<tr><td colspan="3" style="color:var(--dim)">No hay ninguna red guardada. La placa no podrá conectarse a ningún router.</td></tr>';
    $('redBody').querySelectorAll('[data-borrar]').forEach(b => b.onclick = () => borrarRed(+b.dataset.borrar));
  } catch (e) {}
}

async function guardarRed() {
  const ssid = $('rSsid').value.trim(), clave = $('rClave').value, bssid = $('rBssid').value.trim();
  av('redAviso', '');
  if (!ssid) return av('redAviso', 'Falta el nombre de la red.', 'mal');
  if (clave.length < 8) return av('redAviso', 'La clave debe tener al menos 8 caracteres.', 'mal');
  $('rAdd').disabled = true;
  try {
    const r = await api('/api/redes', { method: 'POST', body: JSON.stringify({ ssid, clave, bssid }) });
    $('rSsid').value = ''; $('rClave').value = ''; $('rBssid').value = '';
    await redes();
    av('redAviso', (r.accion === 'actualizada' ? 'Red actualizada: ' : 'Red guardada: ') + ssid + '. Buscando el router…', 'ok');
    setTimeout(() => esperar('redAviso'), 3000);
  } catch (e) { av('redAviso', e.message, 'mal') }
  finally { $('rAdd').disabled = false }
}

async function borrarRed(i) {
  let ssid = '';
  try { ssid = (await api('/api/redes'))[i]?.ssid || '' } catch (e) {}
  if (!confirm('¿Quitar la red «' + (ssid || '#' + i) + '»?\n\nLa placa dejará de poder conectarse a ella. Si era la única, se quedará sin salida a Internet hasta que agregue otra.')) return;
  try {
    const r = await api('/api/redes/borrar?indice=' + i, { method: 'POST' });
    await redes();
    av('redAviso', 'Red quitada: ' + r.ssid + '. Buscando otro router…', 'ok');
    setTimeout(() => esperar('redAviso'), 3000);
  } catch (e) { av('redAviso', e.message, 'mal') }
}

async function bssidEnUso() {
  try {
    const s = await api('/api/status');
    return (s.uplink && s.uplink.bssid || '').toLowerCase();
  } catch (e) { return '' }
}

export { redes, guardarRed, borrarRed, bssidEnUso };
