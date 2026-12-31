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
globalThis.matchMedia = () => ({ matches: false, addEventListener() {} });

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
  data: JSON.stringify({
    t: 'hello',
    version: '',
    cfg: { filterSets: [], presets: [], tieLines: [{ id: 't1', name: 'TIE 1' }] },
    routers: [router('aaa', 'A', 2), router('bbb', 'B', 4)],
  }),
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

const picked = (list, keys) => m.pickedEntries(m.indexRows(m.histRows(list)), new Set(keys), false, m.canRedo);

test('Add from History keeps the router of each entry', () => {
  const list = [entry(3, 'bbb', 1, 5, 0), entry(2, 'aaa', 1, 4, 0), entry(1, 'bbb', 1, 4, 0)];
  const { items } = m.itemsFromEntries(picked(list, ['e1', 'e2', 'e3']));
  assert.deepEqual(items, [
    { src: 1, dsts: [4, 5], levels: [1], router: 'bbb' },
    { src: 1, dsts: [4], levels: [1], router: 'aaa' },
  ]);
  assert.deepEqual(
    m.saved({ name: 'Show', items }).items.map((it) => [it.src, it.dsts]),
    [
      [{ router: 'bbb', n: 1, name: 'CAM B2' }, [4, 5].map((n) => ({ router: 'bbb', n, name: `MON B${n + 1}` }))],
      [{ router: 'aaa', n: 1, name: 'CAM A2' }, [{ router: 'aaa', n: 4, name: 'MON A5' }]],
    ],
  );
});

const tieTake = (hop) => [
  entry(9, 'bbb', 2, 5, 0, { group: 't', groupN: 2, origin: { router: 'aaa', n: 1, name: 'CAM A2' }, hops: [{ router: 'aaa', ...hop, entry: 8 }] }),
  entry(8, 'aaa', 1, 3, 0, { group: 't', groupN: 2, tie: hop.tie }),
];

test('Add from History of a tie take adds the route from its typed source with its tie lines, and no hop', () => {
  const want = [{ src: 1, dsts: [5], levels: [1], router: 'aaa', dstRouter: 'bbb', ties: ['t1'] }];
  assert.deepEqual(m.itemsFromEntries(picked(tieTake({ tie: 't1', tieName: 'TIE 1' }), ['e9'])), { items: want, left: 0 });
  // A Group holds the hop entry too.
  const es = tieTake({ tie: 't1', tieName: 'TIE 1' });
  const index = m.indexRows([{ f: { group: 't', entries: es, shown: es } }]);
  assert.deepEqual(m.itemsFromEntries(m.pickedEntries(index, new Set(['ft']), false, m.canRedo)).items, want);
});

test('Add from History leaves out a tie take through a tie line that is not saved', () => {
  const list = [...tieTake({ tie: 'x', tieName: 'Other route A.4' }), entry(1, 'aaa', 1, 4, 0)];
  const got = m.itemsFromEntries(picked(list, ['e9', 'e1']));
  assert.deepEqual(got, { items: [{ src: 1, dsts: [4], levels: [1], router: 'aaa' }], left: 1 });
});

test('a preset error names each number as its router shows it', () => {
  const it = (src, router) => ({ src, dsts: [5], levels: [1], router });
  assert.equal(m.presetProblem({ items: [it(1, 'bbb'), it(2, 'bbb')] }), 'Destination B.6 gets both source B.2 and source B.3 on the same levels.');
  assert.equal(m.presetProblem({ items: [it(1, 'aaa'), it(2, 'bbb')] }), '');
});

const groupRoute = (es) => m.rowView({ f: { entries: es } }).route({ group: 'g', entries: es, shown: es, n: es.length });

test('a Group row names the destinations of their own router', () => {
  const r = groupRoute([entry(2, 'bbb', 1, 5, 0), entry(1, 'bbb', 1, 4, 0)]);
  assert.equal(r.src.label, 'B.2 CAM B2');
  assert.equal(r.dst, 'B.5 MON B5, B.6 MON B6');
  assert.deepEqual(
    r.many.map((d) => [d.label, d.router]),
    [
      ['B.6 MON B6', 'bbb'],
      ['B.5 MON B5', 'bbb'],
    ],
  );
  assert.equal(groupRoute([entry(1, 'bbb', 1, 4, 0)]).dst.label, 'B.5 MON B5');
});

test('a Group row counts one number on two routers as two', () => {
  const r = groupRoute([entry(2, 'bbb', 1, 5, 0), entry(1, 'aaa', 1, 5, 0)]);
  assert.equal(r.src, '2 sources');
  assert.equal(r.dst, 'B.6 MON B6, A.6 MON A6');
  assert.deepEqual(
    r.many.map((d) => d.label),
    ['B.6 MON B6', 'A.6 MON A6'],
  );
});

test('a folded Protect row does not say its actions when each had one destination, on any router', () => {
  const entries = [entry(2, 'bbb', -1, 5, 0, { protect: 'set' }), entry(1, 'aaa', -1, 5, 0, { protect: 'set' })];
  assert.equal(m.foldedNote({ folded: 2, entries }), '');
});

test('Copy this browser keeps the router of each preset end, tie line and filter set', async () => {
  const { copyDoc, copyRows } = await import('../browsercopyrules.js');
  const { browserValues } = await import('../exportcalls.js');
  const items = [
    { src: { router: 'bbb', n: 1, name: 'CAM B2' }, dsts: [{ router: 'bbb', n: 5, name: 'MON B6' }], levels: [1] },
    { src: { router: 'aaa', n: 1, name: 'CAM A2' }, dsts: [{ router: 'bbb', n: 5, name: 'MON B6' }], levels: [1], ties: ['t1'] },
  ];
  store.set('sode-presets', JSON.stringify([{ id: 'p1', name: 'News B', items }]));
  store.set('sode-filter-sets', JSON.stringify([{ id: 's1', name: 'B only', f: { router: 'bbb', src: '1-10' } }]));
  const rows = copyRows(copyDoc(browserValues()));
  assert.deepEqual(
    rows.map((r) => [r.kind, r.id, r.name]),
    [
      ['filter', 's1', 'B only'],
      ['preset', 'p1', 'News B'],
    ],
  );
  assert.deepEqual(rows[0].f, { router: 'bbb', src: '1-10', dst: '', sode: true, ext: true, hidden: false });
  assert.deepEqual(m.saved(rows[1]).items, items);
  store.delete('sode-presets');
  store.delete('sode-filter-sets');
});

test('a reference to a router that Sode does not have keeps its stored name', () => {
  const items = [{ src: { router: 'gone', n: 1, name: 'Old Cam' }, dsts: [{ router: 'gone', n: 5, name: 'Old Mon' }], levels: [] }];
  assert.deepEqual(m.saved(m.storedPreset({ name: 'Old', items })).items, items);
});

const sendSets = (sets) => sock.onmessage({ data: JSON.stringify({ t: 'filterSets', sets }) });

test('a filter set whose Router alone changed is edited, and a browser that did not edit it follows', () => {
  const set = (uid) => ({ id: 's1', name: 'Low', router: uid, src: '1-3', dst: '', sode: true, ext: true });
  sendSets([set('aaa')]);
  m.pickSet('global', 's1');
  m.setFilter({ ...m.filterState(), router: 'bbb' });
  assert.equal(m.activeSet().edited, true);
  m.setFilter({ ...m.filterState(), router: 'aaa' });
  assert.equal(m.activeSet().edited, false);
  sendSets([set('bbb')]);
  assert.equal(m.filterState().router, 'bbb');
  assert.equal(m.activeSet().edited, false);
  assert.equal(m.filterAllows(entry(1, 'bbb', 1, 5, 0)), true);
  assert.equal(m.filterAllows(entry(1, 'aaa', 1, 5, 0)), false);
  m.pickSet('all', 'All');
  sendSets([]);
});

const boxed = (o = {}) => ({ src: null, dsts: [], levels: [], ...o });

test('Last and Next compare and step on the router of each end', () => {
  // A take from router A to router B, as the Tie line picker keeps it.
  store.set('sode-last-take', JSON.stringify({ src: [1, 'CAM A2'], dsts: [[3, 'MON B4']], levels: [1], router: 'aaa', dstRouter: 'bbb' }));
  m.resetNext();
  const last = m.lastTake();
  assert.ok(m.lastChip(last, boxed({ src: m.srcItem(1, '', 'bbb') })).src, 'B.2 in the box is not A.2');
  assert.ok(m.lastChip(last, boxed({ dsts: [m.dstItem(3, '', 'aaa')] })).dst, 'A.4 in the box is not B.4');
  assert.equal(m.lastChip(last, boxed({ src: m.srcItem(1, '', 'aaa') })).src, false);
  assert.equal(m.lastChip(last, boxed({ dsts: [m.dstItem(3, '', 'bbb')] })).dst, false);

  const next = m.nextTake(boxed());
  assert.equal(next.src.label, 'A.3 CAM A3');
  assert.deepEqual(
    next.dsts.map((d) => d.label),
    ['B.5 MON B5'],
  );
  // The run goes on only from the same end.
  m.usedNext('src', next);
  m.usedNext('dst', next);
  assert.equal(m.nextTake(boxed({ src: m.srcItem(2, '', 'aaa') })).src.label, 'A.4 CAM A4');
  assert.equal(m.nextTake(boxed({ src: m.srcItem(2, '', 'bbb') })).src.label, 'A.3 CAM A3');
  assert.equal(m.nextTake(boxed({ dsts: [m.dstItem(4, '', 'aaa')] })).dsts[0].label, 'B.5 MON B5');
  m.resetNext();
  store.delete('sode-last-take');
});

test('the result of a take counts one number on two routers as two routes', () => {
  const plan = { verb: 'preset', items: ['aaa', 'bbb'].map((uid) => m.patchPlan(m.srcItem(1, '', uid), [m.dstItem(5, '', uid)], [1]).items[0]) };
  const sent = [];
  sock.send = (d) => sent.push(JSON.parse(d));
  assert.equal(m.sendTakes(plan), true);
  // The sources are A.2 and B.2, so the text names each route.
  assert.match(String(m.S.result.text), /A\.2 CAM A2.*B\.2 CAM B2/s);
  const ids = sent.find((x) => x.t === 'take').items.map((i) => i.id);
  for (const id of ids) sock.onmessage({ data: JSON.stringify({ t: 'takeResult', id, ok: true }) });
  assert.equal(m.S.result.title, '2 routes taken');
  delete sock.send;
});

// A document whose nodes keep their text and their listeners.
function withNodes(fn) {
  const was = globalThis.document;
  const make = () => {
    const e = {
      kids: [],
      on: {},
      textContent: '',
      dataset: {},
      style: { setProperty() {}, removeProperty() {} },
      setAttribute() {},
      hasAttribute: () => false,
      getAttribute: () => null,
      addEventListener: (t, f) => (e.on[t] = f),
      append: (...k) => e.kids.push(...k),
      classList: { add() {}, toggle() {} },
      querySelectorAll: () => [],
      get text() {
        return e.kids.map((k) => k?.text ?? String(k)).join('');
      },
      find: (f) => e.kids.flatMap((k) => (k?.find ? [...(f(k) ? [k] : []), ...k.find(f)] : [])),
    };
    return e;
  };
  globalThis.document = { createElement: make, createElementNS: make, createTextNode: (t) => t, createDocumentFragment: make, getElementById: () => null };
  try {
    return fn();
  } finally {
    globalThis.document = was;
  }
}

test('a source of a stacked row keeps the router of the row', async () => {
  const w = await import('../widgets.js');
  const e = { ...entry(2, 'bbb', 3, 5, 1), chain: [entry(2, 'bbb', 3, 5, 2), entry(1, 'bbb', 2, 5, 1)] };
  const pick = [];
  const on = (it) => pick.push(it.label);
  withNodes(() => {
    for (const n of [...w.stackFrom(e, on), ...w.stackSteps(e, { restore() {}, pickSrc: on })])
      for (const b of [n, ...(n.find?.(() => true) || [])]) if (b.on?.mousedown && b.on.click) b.on.click({ preventDefault() {}, stopPropagation() {} });
  });
  assert.deepEqual([...new Set(pick)].sort(), ['B.2 CAM B2', 'B.3 CAM B3', 'B.4 CAM B4']);
});

test('the question of an Undo names the source on its own router', () => {
  const ask = (plan) => withNodes(() => m.planSummary(plan)[0].text);
  const b = entry(2, 'bbb', 1, 5, 0);
  assert.equal(ask(m.undoPlan(b)), 'Undo the take of B.2 CAM B2 to Destination B.6 MON B6?');
  assert.equal(ask(m.groupUndoPlan({ entries: [b, entry(1, 'aaa', 1, 5, 0)] })), 'Undo the take of 2 sources to 2 destinations?');
  assert.match(ask(m.restorePlan(b, entry(1, 'bbb', 3, 5, 0))), /^Go back to B\.4 CAM B4 on Destination B\.6 MON B6/);
  // A tie take asked for its typed source, not for the end of the tie line.
  const tied = { ...b, origin: { router: 'aaa', n: 4, name: 'CAM A5' }, hops: [] };
  assert.equal(ask(m.undoPlan(tied)), 'Undo the take of A.5 CAM A5 to Destination B.6 MON B6?');
});

test('a pick of the History search finds the entries of its own router only', () => {
  const [a6, b6] = ['aaa', 'bbb'].map((uid) => m.dstItem(5, '', uid));
  m.S.hist = [entry(2, 'bbb', 1, 5, 0), entry(1, 'aaa', 1, 5, 0)];
  const ids = (q) => {
    m.setSearch(q);
    return m.histRows(m.S.hist).map((r) => r.e.id);
  };
  assert.deepEqual(ids({ dstPicks: [b6] }), [2]);
  assert.deepEqual(ids({ dstPicks: [a6] }), [1]);
  assert.deepEqual(ids({ dstPicks: [a6, b6] }), [2, 1]);
  assert.deepEqual(ids({ dst: '1-6' }), [2, 1], 'a typed number is on every router');
  assert.deepEqual(ids({ dst: '!"MON B6"', dstPicks: [a6, b6] }), [1]);
  assert.deepEqual(ids({}), [2, 1]);
  m.S.hist = [];
});

test('a preset needs only the names of the routers that its routes name', () => {
  const a = m.routerData('aaa');
  const was = a.srcBy;
  const p = (...items) => ({ items: items.map((it) => ({ src: 1, dsts: [2], levels: [1], ...it })) });
  a.srcBy = new Map();
  assert.equal(m.presetNamesRead(p({ router: 'bbb' })), true);
  assert.equal(m.presetNamesRead(p({ router: 'aaa' })), false);
  assert.equal(m.presetNamesRead(p({})), false, 'no router is the first router');
  assert.equal(m.presetNamesRead(p({ router: 'bbb', dstRouter: 'aaa' })), false);
  assert.equal(m.presetNamesRead(p({ router: 'bbb' }, { router: 'gone' })), true);
  a.srcBy = was;
  assert.equal(m.presetNamesRead(p({ router: 'aaa' })), true);
});

test('a Protect on a tie line stops its route in the Confirm of a mixed take', () => {
  const [tied] = m.patchPlan(m.srcItem(1, '', 'aaa'), [m.dstItem(5, '', 'bbb')], [1]).items;
  const [plain] = m.patchPlan(m.srcItem(2, '', 'bbb'), [m.dstItem(4, '', 'bbb')], [1]).items;
  const hop = (uid, n, sends = true) => ({ router: uid, dst: { router: uid, n }, sends });
  const planOf = (sends) => ({
    verb: 'patch',
    items: [{ ...tied, via: 'TIE 1', names: ['TIE 1'], path: { hops: [hop('aaa', 3, sends), hop('bbb', 5)] } }, plain],
  });
  const protect = (uid, n, kind) => sock.onmessage({ data: JSON.stringify({ t: 'protected', routerUid: uid, u: [[n, 2, 77, kind]] }) });
  const plan = planOf(true);
  assert.equal(m.planNow(plan).size, 0);
  protect('aaa', 3, 1);
  const prot = m.planNow(plan);
  assert.deepEqual([prot.size, prot.get(plan.items[0]).levels], [1, [1]]);
  assert.match(prot.get(plan.items[0]).text, /^TIE 1: Protected/);
  // A tie line that already carries the source is not switched, so its Protect does not count (refuseHeld, tietake.go).
  assert.equal(m.planNow(planOf(false)).size, 0);
});

test('a Group across routers has one levels bar for each router, in router order', () => {
  const e = (router, levels) => ({ router, levels });
  const bars = (...entries) => m.groupBars({ entries }).map((b) => `${b.router} ${b.levels}`);
  assert.deepEqual(bars(e('bbb', [3, 4]), e('aaa', [2]), e('aaa', [1])), ['aaa 1,2', 'bbb 3,4']);
  assert.deepEqual(bars(e('aaa', [1]), e('aaa', [2])), ['aaa 1,2']);
});
