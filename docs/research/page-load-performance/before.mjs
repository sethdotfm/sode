// EXPERIMENT. Loads a page with nobody signed in, so it also works on old builds (their sign-in differs).
//   node before.mjs <label> <baseUrl> <reps> [path...]
import { createRequire } from 'node:module';
const pw = createRequire('/opt/node22/lib/node_modules/')('playwright');
for (const k of Object.keys(process.env)) if (/^(https?|all)_proxy$/i.test(k)) delete process.env[k];
const [label, base, reps, ...paths] = process.argv.slice(2);
const b = await pw.chromium.launch({ args: ['--no-proxy-server', '--host-resolver-rules=MAP sode.lan 127.0.0.1', '--ignore-certificate-errors'] });
const p = await b.newPage({ viewport: { width: 1440, height: 900 }, ignoreHTTPSErrors: true });
await p.addInitScript(() => {
  performance.setResourceTimingBufferSize(3000);
  const R = (globalThis.__r = { ls: 0 });
  new PerformanceObserver((l) => { for (const e of l.getEntries()) R.ls += e.value; }).observe({ type: 'layout-shift', buffered: true });
  const W = WebSocket;
  globalThis.WebSocket = class extends W { constructor(...a) { super(...a); R.mods ||= performance.now(); this.addEventListener('message', () => { R.hello ||= performance.now(); }); } };
});
const med = (a) => { a.sort((x, y) => x - y); return `${Math.round(a[a.length >> 1])} (${Math.round(a[0])}-${Math.round(a.at(-1))})`; };
for (const path of paths) {
  const out = [];
  for (let i = -1; i < Number(reps); i++) {
    await p.goto(base + path);
    await p.waitForFunction(() => __r.hello, null, { timeout: 60000 });
    await p.waitForTimeout(500);
    const r = await p.evaluate(() => ({ ...__r, fcp: performance.getEntriesByName('first-contentful-paint')[0]?.startTime, n: performance.getEntriesByType('resource').length }));
    if (i >= 0) out.push(r);
  }
  console.log(`| ${label} | /${path} | ${out[0].n} | ${med(out.map((r) => r.fcp))} | ${med(out.map((r) => r.mods))} | ${med(out.map((r) => r.hello))} | ${out[0].ls.toFixed(3)} |`);
}
await b.close();
