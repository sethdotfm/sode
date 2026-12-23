// EXPERIMENT. Medians of bench.mjs output: node sum.mjs out.jsonl...
import fs from 'node:fs';
const rows = process.argv.slice(2).flatMap((f) => fs.readFileSync(f, 'utf8').trim().split('\n').map((l) => JSON.parse(l)));
const by = Map.groupBy(rows, (r) => `${r.label} | ${r.mode} | ${r.route}`);
const q = (a, p) => { const s = [...a].sort((x, y) => x - y); return s[Math.min(s.length - 1, Math.max(0, Math.round((s.length - 1) * p)))]; };
const m = (l, f) => { const a = l.map(f).filter((x) => x !== undefined && !Number.isNaN(x)); return a.length ? `${Math.round(q(a, 0.5))} (${Math.round(Math.min(...a))}-${Math.round(Math.max(...a))})` : '-'; };
console.log('| Setup | Cache | Move | n | First paint | Modules run | Hello | Usable | Requests | KB | Layout shift | Long tasks ms |\n|---|---|---|---|---|---|---|---|---|---|---|---|');
for (const [k, l] of by) {
  const cls = q(l.map((r) => r.ls.reduce((a, x) => a + x[1], 0)), 0.5).toFixed(3);
  console.log(`| ${k} | ${l.length} | ${m(l, (r) => r.fcp)} | ${m(l, (r) => r.mods)} | ${m(l, (r) => r.ws.find((w) => w[1] === 'hello')?.[0])} | ${m(l, (r) => r.ready)} | ${q(l.map((r) => r.reqs), 0.5)} | ${Math.round(q(l.map((r) => r.bytes), 0.5) / 1024)} | ${cls} | ${q(l.map((r) => r.long.reduce((a, x) => a + x[1], 0)), 0.5)} |`);
}
