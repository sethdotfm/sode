// EXPERIMENT. Fills a Sode with test data: signs in as Ana (PIN 1234, the check's own user), makes the panels and a few
// routes for History. Prints { token, panels }. node seed.mjs http://127.0.0.1:8080
const base = process.argv[2];
const ws = new WebSocket(base.replace('http', 'ws') + '/ws');
const got = new Map();
const wait = (t) => new Promise((ok) => got.set(t, ok));
ws.onmessage = (e) => { const m = JSON.parse(e.data); if (process.env.V) console.error(m.t, JSON.stringify(m).slice(0, 200)); got.get(m.t)?.(m); };
const helloP = wait('hello');
await helloP;
ws.send(JSON.stringify({ t: 'hi', page: 'main' }));
const tok = wait('sessionToken');
const key = wait('sessionKeyResult');
await new Promise((r) => setTimeout(r, 200));
ws.send(JSON.stringify({ t: 'userSignIn', user: 'Ana', pin: '1234', id: 1 }));
await new Promise((r) => setTimeout(r, 1500));
ws.send(JSON.stringify({ t: 'sessionKey', id: 2 }));
const k = (await key).key;
const token = await Promise.race([tok, new Promise((r) => setTimeout(() => r(null), 500))]);
const api = async (method, path, body) => {
  const r = await fetch(`${base}/api/v1/${path}`, { method, headers: { Authorization: `Bearer ${k}`, 'Content-Type': 'application/json' }, body: body && JSON.stringify(body) });
  const t = await r.text();
  if (!r.ok) throw new Error(`${method} ${path} ${r.status} ${t}`);
  return JSON.parse(t || '{}');
};
const cells = [];
const icons = ['tv', 'camera', 'video', 'monitor'];
for (let c = 1; c <= 8; c++) {
  cells.push({ r: 1, c, kind: 'destination', n: c + 1, icon: icons[c % 4] });
  cells.push({ r: 2, c, kind: 'source', n: c + 9, icon: icons[c % 4] });
  cells.push({ r: 3, c, kind: 'source', n: c + 20 });
  if (c < 7) cells.push({ r: 4, c, kind: 'source', n: c + 40 });
}
cells.push({ r: 4, c: 7, kind: 'clear' }, { r: 4, c: 8, kind: 'take' });
const panels = {};
panels.buttons = (await api('POST', 'panels', { name: 'Studio buttons', rows: 4, cols: 8, cells, settings: { mode: 'take' } })).id;
panels.grid = (await api('POST', 'panels', { name: 'Studio grid', type: 'grid', settings: { mode: 'take', levels: [1, 2] } })).id;
for (let i = 1; i <= 8; i++) await api('POST', 'panels', { name: `Panel ${i}`, rows: 4, cols: 8, cells: cells.map((x) => ({ ...x })), settings: { mode: 'take' } });
for (let i = 1; i <= 12; i++) await api('POST', 'takes', { routes: [{ dst: i + 20, src: i + 3, levels: [1, 2] }] }).catch((e) => console.error(e.message));
console.log(JSON.stringify({ token: token?.token, panels, n: (await api('GET', 'panels')).panels.length }));
process.exit(0);
