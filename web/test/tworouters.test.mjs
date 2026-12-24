import test from 'node:test';
import assert from 'node:assert/strict';

// Two routers with the same numbers and other names. An item that loses its router would become the first router's.

const node = () => new Proxy(function () {}, { get: (t, k) => (k === Symbol.toPrimitive ? () => '' : node()), apply: () => node(), set: () => true });
const doc = node();
globalThis.document = new Proxy(doc, { get: (t, k) => (k === 'baseURI' ? 'http://sode.test/' : doc[k]) });
const store = new Map();
globalThis.localStorage = { getItem: (k) => store.get(k) ?? null, setItem: (k, v) => store.set(k, String(v)), removeItem: (k) => store.delete(k) };
let sock = null;
globalThis.WebSocket = class {
  static OPEN = 1;
  readyState = 1;
  constructor() {
    sock = this;
  }
  send() {}
  close() {}
};
globalThis.setInterval = () => 0;

const m = await import('./all.mjs');

const names = (word) => [1, 2, 3, 4, 5, 6].map((n) => [n, `${word}${n + 1}`]);
const router = (uid, prefix, levels) => ({
  uid,
  prefix,
  title: `Router ${prefix}`,
  numberOffset: 1,
  levels: Array.from({ length: levels }, (_, i) => ({ ui: i + 1, wire: i, label: String(i + 1) })),
  srcs: names(`CAM ${prefix}`),
  dsts: names(`MON ${prefix}`),
  tally: [],
  status: { router: 'up' },
});
m.connect();
sock.onopen();
sock.onmessage({
  data: JSON.stringify({ t: 'hello', version: '', cfg: { filterSets: [], presets: [] }, routers: [router('aaa', 'A', 2), router('bbb', 'B', 4)] }),
});

const START = Date.UTC(2026, 0, 1);
const entry = (id, uid, src, dst, before, o = {}) => ({
  id,
  time: new Date(START + id * 1000).toISOString(),
  router: uid,
  src,
  srcName: `CAM ${uid[0].toUpperCase()}${src + 1}`,
  dst,
  dstName: `MON ${uid[0].toUpperCase()}${dst + 1}`,
  levels: [1],
  prev: [[1, before]],
  ok: true,
  ...o,
});
const undoText = (row) => m.undoPlan(row.e).items.map((i) => `${i.groups.map((g) => g.src.label)} to ${i.dst.label}`);

test('changes to one destination number on two routers are two rows, each with its own Undo', () => {
  const list = [entry(4, 'bbb', 5, 5, 4), entry(3, 'aaa', 6, 5, 3), entry(2, 'bbb', 4, 5, 2), entry(1, 'aaa', 3, 5, 1)];
  const rows = m.histRows(list);
  assert.deepEqual(
    rows.map((r) => [r.e.id, r.e.router, r.e.merged]),
    [
      [4, 'bbb', 2],
      [3, 'aaa', 2],
    ],
  );
  assert.deepEqual(rows.flatMap(undoText), ['B.3 CAM B3 to B.6 MON B6', 'A.2 CAM A2 to A.6 MON A6']);
});

test('Undo all with its External follows puts back the destination of each router', () => {
  const a = entry(1, 'aaa', 1, 1, 0, { group: 'g', groupN: 2 });
  const b = entry(2, 'bbb', 1, 1, 0, { group: 'g', groupN: 2 });
  a.follows = [entry(3, 'aaa', 1, 5, 2, { ext: true, follow: 1 })];
  b.follows = [entry(4, 'bbb', 1, 5, 3, { ext: true, follow: 2 })];
  const { extra } = m.groupUndoPlan({ group: 'g', entries: [b, a] });
  assert.deepEqual(extra.items.map((i) => `${i.groups[0].src.label} to ${i.dst.label}`).sort(), ['A.3 CAM A3 to A.6 MON A6', 'B.4 CAM B4 to B.6 MON B6']);
});
