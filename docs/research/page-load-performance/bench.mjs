// EXPERIMENT (page-load investigation). Times the moves between Sode's pages in headless Chrome.
//   node bench.mjs --base http://127.0.0.1:8101 --seed <dir>/seed.json --label plain-0 --reps 5 [--mode warm|cold]
//        [--sw block] [--film dir] [--origin sode.lan] [--routes a,b] >> out.jsonl
// --origin sode.lan opens the page by that name (resolved to 127.0.0.1), so plain HTTP is not a secure origin and no
// service worker runs, as on a LAN address.
import fs from 'node:fs';
import { createRequire } from 'node:module';
const pw = createRequire('/opt/node22/lib/node_modules/')('playwright');
const arg = (k, d) => { const i = process.argv.indexOf(`--${k}`); return i < 0 ? d : process.argv[i + 1]; };
const reps = Number(arg('reps', 5)), label = arg('label', ''), mode = arg('mode', 'warm'), film = arg('film', '');
const { panels } = JSON.parse(fs.readFileSync(arg('seed')));
const u = new URL(arg('base'));
if (arg('origin')) u.hostname = arg('origin');
const base = u.href;
const READY = {
  home: () => document.querySelector('.sode__conn-open[aria-label^="Router connected"]') && document.querySelector('#hist tr td, .sode__history tbody td, [data-hist] td, main table tbody tr') && /Signed in as/.test(document.querySelector('header')?.textContent || ''),
  panels: () => document.querySelectorAll('.sode-ov__item').length > 5 && document.querySelector('#panels-detail a[href]'),
  buttons: () => document.querySelector('.sode-panel__cell--destination small')?.textContent?.trim() && [...document.querySelectorAll('.sode-panel__cell--source span')].some((n) => n.textContent.trim()),
  grid: () => document.querySelectorAll('#panel-grid .sode-gridpanel__xp, #panel-grid [data-src], #panel-grid button').length > 20 && !document.querySelector('#panel-grid').textContent.includes('No '),
};
const HOOK = `(() => {
  performance.setResourceTimingBufferSize(3000);
  const R = globalThis.__r = { ls: [], long: [], ws: [], ready: 0, mods: 0, lastDom: 0, doms: 0 };
  const kind = location.pathname === '/' ? 'home' : /panels\\/?$/.test(location.pathname) ? 'panels' : location.pathname.endsWith(${JSON.stringify(panels.grid)}) ? 'grid' : 'buttons';
  R.kind = kind;
  const ready = { ${Object.entries(READY).map(([k, f]) => `${k}: ${f}`).join(',')} }[kind];
  new PerformanceObserver((l) => { for (const e of l.getEntries()) R.ls.push([Math.round(e.startTime), +e.value.toFixed(4)]); }).observe({ type: 'layout-shift', buffered: true });
  new PerformanceObserver((l) => { for (const e of l.getEntries()) R.long.push([Math.round(e.startTime), Math.round(e.duration)]); }).observe({ type: 'longtask', buffered: true });
  const W = WebSocket;
  globalThis.WebSocket = class extends W {
    constructor(...a) { super(...a); R.mods ||= performance.now(); this.addEventListener('message', (e) => { if (R.ws.length < 40) R.ws.push([Math.round(performance.now()), (/"t":"(\\w+)"/.exec(e.data.slice(0, 200)) || [])[1], e.data.length]); }); }
  };
  new MutationObserver(() => { R.doms++; R.lastDom = performance.now(); if (!R.ready && ready()) requestAnimationFrame(() => setTimeout(() => (R.ready ||= performance.now()))); }).observe(document, { childList: true, subtree: true, attributes: true, characterData: true });
})()`;
for (const k of Object.keys(process.env)) if (/^(https?|all)_proxy$/i.test(k)) delete process.env[k];
const b = await pw.chromium.launch({ args: ['--no-proxy-server', '--host-resolver-rules=MAP sode.lan 127.0.0.1', '--ignore-certificate-errors'] });
const ctx = await b.newContext({ viewport: { width: 1440, height: 900 }, ignoreHTTPSErrors: true, serviceWorkers: arg('sw', 'allow') });
const p = await ctx.newPage();
await p.addInitScript(HOOK);
const cdp = await ctx.newCDPSession(p);
const settled = () => p.waitForFunction(() => globalThis.__r?.ready > 0, null, { timeout: 60000 });
await p.goto(`${base}panels`);
await p.waitForSelector('.sode-lock__key[data-key="1"]');
await p.keyboard.type('Ana');
await p.waitForTimeout(150);
await p.evaluate(async () => { for (const k of ['1', '2', '3', '4', 'enter']) document.querySelector(`.sode-lock__key[data-key="${k}"]`).click(); });
await settled();
await p.waitForTimeout(2500); // the service worker installs in this time
if (mode === 'warm') for (const x of ['', 'panels', `panels/${panels.buttons}`, `panels/${panels.grid}`]) { await p.goto(base + x); await settled(); await p.waitForTimeout(300); }
const go = {
  'home>panels': ['', () => document.querySelector('header a[href="panels"]').click()],
  'panels>home': ['panels', () => document.querySelector('header a[href="./"]').click()],
  'panels>buttons': ['panels', (id) => { document.querySelector(`.sode-ov__item[data-id="${id}"]`).click(); document.querySelector('#panels-detail a[href^="panels/p"]').click(); }, panels.buttons],
  'buttons>panels': [`panels/${panels.buttons}`, () => document.querySelector('a[href="panels"]').click()],
  'panels>grid': ['panels', (id) => { document.querySelector(`.sode-ov__item[data-id="${id}"]`).click(); document.querySelector('#panels-detail a[href^="panels/p"]').click(); }, panels.grid],
  'grid>panels': [`panels/${panels.grid}`, () => document.querySelector('a[href="panels"]').click()],
};
const only = arg('routes');
for (let i = 0; i < reps; i++)
  for (const [name, [from, click, id]] of Object.entries(go)) {
    if (only && !only.split(',').includes(name)) continue;
    if (p.url() !== base + from) await p.goto(base + from);
    await settled();
    await p.waitForTimeout(350);
    if (mode === 'cold') {
      await cdp.send('Network.enable');
      await cdp.send('Network.clearBrowserCache');
    }
    const frames = [];
    if (film && i === 0) {
      cdp.on('Page.screencastFrame', (f) => { frames.push([f.metadata.timestamp * 1000, f.data]); cdp.send('Page.screencastFrameAck', { sessionId: f.sessionId }).catch(() => {}); });
      await cdp.send('Page.startScreencast', { format: 'jpeg', quality: 70, everyNthFrame: 1 });
    }
    const clicked = Date.now();
    await Promise.all([p.waitForNavigation({ waitUntil: 'commit' }), p.evaluate(click, id)]);
    await settled();
    await p.waitForTimeout(film && i === 0 ? 1200 : 700);
    const r = await p.evaluate(() => {
      const n = performance.getEntriesByType('navigation')[0];
      const res = performance.getEntriesByType('resource').map((e) => ({ n: e.name.replace(location.origin + '/', '').split('?')[0], s: Math.round(e.startTime), q: Math.round(e.requestStart), e: Math.round(e.responseEnd), t: e.transferSize, st: e.responseStatus, sw: Math.round(e.workerStart), k: e.initiatorType }));
      return { ...globalThis.__r, origin: performance.timeOrigin, ttfb: n.responseStart, html: n.responseEnd, dcl: n.domContentLoadedEventEnd, load: n.loadEventEnd, proto: n.nextHopProtocol, fp: performance.getEntriesByName('first-paint')[0]?.startTime, fcp: performance.getEntriesByName('first-contentful-paint')[0]?.startTime, sw: !!navigator.serviceWorker?.controller, res };
    });
    if (frames.length) {
      await cdp.send('Page.stopScreencast');
      cdp.removeAllListeners('Page.screencastFrame');
      const dir = `${film}/${label}-${mode}-${name.replace('>', '_')}`;
      fs.mkdirSync(dir, { recursive: true });
      let last = '';
      for (const [t, d] of frames) if (d !== last && t >= r.origin - 50) { last = d; fs.writeFileSync(`${dir}/${String(Math.round(t - r.origin)).padStart(5, '0')}.jpg`, Buffer.from(d, 'base64')); }
    }
    const { res, ...rest } = r;
    const s = res.filter((x) => x.s < (r.ready || 1e9));
    console.log(JSON.stringify({ label, mode, route: name, i, wait: Math.round(r.origin - clicked), ...rest, reqs: s.length, js: s.filter((x) => x.n.endsWith('.js')).length, bytes: s.reduce((a, x) => a + x.t, 0), res: i === 0 || arg('full') ? res : undefined }));
  }
await b.close();
