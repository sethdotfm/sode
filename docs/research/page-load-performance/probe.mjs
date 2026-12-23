// EXPERIMENT. Smaller questions. node probe.mjs <what> <base> <seed.json> [filmDir]
//   fresh: a first visit with nothing kept, with and without the service worker. back: does Back use the
//   back/forward cache. theme: a panel with its own dark theme on a light viewer. tls base for fresh.
import fs from 'node:fs';
import { createRequire } from 'node:module';
const pw = createRequire('/opt/node22/lib/node_modules/')('playwright');
for (const k of Object.keys(process.env)) if (/^(https?|all)_proxy$/i.test(k)) delete process.env[k];
const [what, base, seed, film] = process.argv.slice(2);
const { panels } = JSON.parse(fs.readFileSync(seed));
const b = await pw.chromium.launch({ args: ['--no-proxy-server', '--host-resolver-rules=MAP sode.lan 127.0.0.1', '--ignore-certificate-errors'], ignoreDefaultArgs: ['--disable-back-forward-cache'] });
const open = async (o = {}) => { const c = await b.newContext({ viewport: { width: 1440, height: 900 }, ignoreHTTPSErrors: true, ...o }); const p = await c.newPage(); await p.addInitScript(() => performance.setResourceTimingBufferSize(3000)); return [c, p]; };
const signIn = async (p) => {
  await p.goto(`${base}panels`);
  await p.waitForSelector('.sode-lock__key[data-key="1"]');
  await p.keyboard.type('Ana');
  await p.waitForTimeout(150);
  await p.evaluate(() => { for (const k of ['1', '2', '3', '4', 'enter']) document.querySelector(`.sode-lock__key[data-key="${k}"]`).click(); });
  await p.waitForSelector('.sode-ov__item');
  await p.waitForTimeout(500);
};
if (what === 'fresh')
  for (const sw of ['allow', 'block'])
    for (let i = 0; i < 3; i++) {
      const [c, p] = await open({ serviceWorkers: sw });
      const cdp = await c.newCDPSession(p);
      const t = Date.now();
      await p.goto(base, { waitUntil: 'commit' });
      await p.waitForSelector('.sode__conn-open[aria-label^="Router connected"]', { state: 'attached' });
      const ready = Date.now() - t;
      await p.evaluate(() => navigator.serviceWorker && Promise.race([navigator.serviceWorker.ready, new Promise((r) => setTimeout(r, 6000))])).catch(() => {});
      const active = Date.now() - t;
      const n = await p.evaluate(async () => { let n = 0, by = 0; for (const k of await (globalThis.caches?.keys() ?? [])) { const x = await caches.open(k); for (const q of await x.keys()) { n++; by += (await (await x.match(q)).clone().arrayBuffer()).byteLength; } } return [n, by]; }).catch(String);
      console.log('fresh', sw, 'ready', ready, sw === 'allow' ? `worker active ${active}, keeps ${n}` : '');
      await c.close();
    }
if (what === 'back') {
  const [c, p] = await open();
  await p.addInitScript(() => addEventListener('pageshow', (e) => (globalThis.__persisted = e.persisted)));
  await signIn(p);
  for (const [from, sel] of [['', 'header a[href="panels"]'], ['panels', '#panels-detail a[href^="panels/p"]']]) {
    await p.goto(base + from);
    await p.waitForSelector(sel);
    await p.waitForTimeout(1200);
    await Promise.all([p.waitForNavigation(), p.click(sel)]);
    await p.waitForTimeout(1500);
    await p.goBack();
    await p.waitForTimeout(1500);
    console.log(from || '/', p.url(), await p.evaluate(() => JSON.stringify({ persisted: globalThis.__persisted, type: performance.getEntriesByType('navigation')[0].type, why: performance.getEntriesByType('navigation')[0].notRestoredReasons?.reasons?.map((r) => r.reason) })));
  }
}
if (what === 'theme') {
  const [c, p] = await open();
  await signIn(p);
  const cdp = await c.newCDPSession(p);
  await p.addInitScript(() => { const f = document.startViewTransition; globalThis.__vt = []; Document.prototype.startViewTransition = function (cb) { globalThis.__vt.push(Math.round(performance.now())); return f.call(this, cb); }; });
  for (const id of [process.env.DARK, panels.buttons]) {
    const frames = [];
    const on = (f) => { frames.push([f.metadata.timestamp * 1000, f.data]); cdp.send('Page.screencastFrameAck', { sessionId: f.sessionId }).catch(() => {}); };
    await p.goto(`${base}panels/${id}`);
    await p.waitForTimeout(1000);
    await p.goto(`${base}panels`);
    await p.waitForTimeout(800);
    cdp.on('Page.screencastFrame', on);
    await cdp.send('Page.startScreencast', { format: 'jpeg', quality: 70 });
    await p.goto(`${base}panels/${id}`);
    await p.waitForTimeout(1300);
    await cdp.send('Page.stopScreencast');
    cdp.off('Page.screencastFrame', on);
    const o = await p.evaluate(() => [performance.timeOrigin, globalThis.__vt, document.documentElement.dataset.theme]);
    console.log('theme', id, 'view transitions at', o[1], 'theme now', o[2]);
    const dir = `${film}/theme-${id === panels.buttons ? 'auto' : 'dark'}`;
    fs.mkdirSync(dir, { recursive: true });
    for (const [t, d] of frames) fs.writeFileSync(`${dir}/${String(Math.round(t - o[0])).padStart(5, '0')}.jpg`, Buffer.from(d, 'base64'));
  }
}
await b.close();
