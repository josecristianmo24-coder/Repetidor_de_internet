/* ---------- api.js: llamadas a la API REST ---------- */

async function api(path, options = {}) {
  const resp = await fetch(path, Object.assign({
    headers: { 'Content-Type': 'application/json' }
  }, options));
  if (resp.status === 401) { fuera(); throw new Error('La sesión ha expirado. Vuelva a iniciar sesión.') }
  const data = await resp.json().catch(() => ({}));
  if (!resp.ok) throw new Error(data.error || ('Error ' + resp.status));
  return data;
}