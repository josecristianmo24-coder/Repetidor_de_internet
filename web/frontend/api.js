/* ---------- api.js: llamadas a la API REST ---------- */

/* Quien pierde la sesión y sabe pintar el login es app.js. Aquí solo se le
   avisa por este gancho, para que api.js no tenga que importar app.js y no
   quede un import circular. */
let alExpirar = () => {};
function en401(fn) { alExpirar = fn }

/* M4: toda llamada lleva timeout. Sin el, un fetch colgado dejaba el panel
   congelado con datos viejos y sin aviso. timeoutMs permite pedir mas tiempo
   a los comandos largos (escaneo, comando de diagnostico). */
async function api(path, options = {}) {
  const timeoutMs = options.timeoutMs || 25000;
  const opts = Object.assign({}, options);
  delete opts.timeoutMs;
  const ctrl = new AbortController();
  const reloj = setTimeout(() => ctrl.abort(), timeoutMs);
  try {
    const resp = await fetch(path, Object.assign({
      headers: { 'Content-Type': 'application/json' },
      signal: ctrl.signal
    }, opts));
    if (resp.status === 401) { alExpirar(); throw new Error('La sesión ha expirado. Vuelva a iniciar sesión.') }
    const data = await resp.json().catch(() => ({}));
    if (!resp.ok) throw new Error(data.error || ('Error ' + resp.status));
    return data;
  } catch (e) {
    if (e && e.name === 'AbortError') {
      throw new Error('El servidor no responde (timeout de ' + Math.round(timeoutMs / 1000) + ' s).');
    }
    throw e;
  } finally {
    clearTimeout(reloj);
  }
}

export { api, en401 };
