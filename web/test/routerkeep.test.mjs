// Items, History entries, presets, filters and the names re-read each keep their own router when there are two or
// more. A router that the hello no longer lists gets nothing: no take goes to the first router in its place.
import test from 'node:test';
import assert from 'node:assert/strict';
const node = () => new Proxy(function () {}, { get: (t, k) => (k === Symbol.toPrimitive ? () => '' : node()), apply: () => node(), set: () => true });
const doc = node();
globalThis.document = new Proxy(doc, { get: (t, k) => (k === 'baseURI' ? 'http://sode.test/' : doc[k]) });
const store = new Map();
globalThis.localStorage = { getItem: (k) => store.get(k) ?? null, setItem: (k, v) => store.set(k, String(v)), removeItem: (k) => store.delete(k) };
let sock = null;
const sent = [];
globalThis.WebSocket = class {
  static OPEN = 1;
  readyState = 1;
  constructor() {
    sock = this;
  }
  send(m) {
    sent.push(JSON.parse(m));
  }
  close() {}
};
globalThis.setInterval = () => 0;
globalThis.matchMedia = () => ({ matches: false, addEventListener() {} });
// presets.js builds its scope menu on load.
globalThis.Option = class {};
const { connect, routerOfItem, srcItem, dstItem, routerData, S } = await import('../core.js');
const { canRedo, planBlocked, patchPlan, presetPlan, noteLast, lastTake, sendTakes } = await import('../plans.js');
const { sendProtect, protectPlan } = await import('../protects.js');
const { filterAllows, setFilter } = await import('../filterstore.js');
const { setSearch, histRows } = await import('../history.js');
const { rowFromItem, parseRow } = await import('../presetrow.js');
const { rereadNames } = await import('../rereadnames.js');
const { presetAdd } = await import('../presetadd.js');

const lv = (n, label = (ui) => String(ui)) => Array.from({ length: n }, (_, i) => ({ ui: i + 1, wire: i, label: label(i + 1) }));
const r = (uid, prefix, more = {}) => ({
  uid,
  prefix,
  levels: lv(1),
  srcs: [[0, 'CAM']],
  dsts: [[2, 'X']],
  tally: [],
  status: { router: 'up', addr: uid },
  ...more,
});
const send = (m) => sock.onmessage({ data: JSON.stringify(m) });
const cfg = { filterSets: [], presets: [] };
const hello = (...routers) => send({ t: 'hello', version: '', cfg, routers });
// A new page starts with no first router, so a hello that reorders the routers is read as after the reload.
const reload = () => (routerData('').prefix = '');

connect();
sock.onopen();

test('an item of a removed router keeps its UID, so the server refuses it', () => {
  hello(r('aaa', 'A'), r('bbb', 'B'));
  const d = dstItem(2, 'X', 'bbb');
  assert.equal(routerOfItem(d), 'bbb');
  hello(r('aaa', 'A'));
  assert.equal(routerOfItem(d), 'bbb');
  assert.equal(routerOfItem(dstItem(2, 'X', 'bbb')), 'bbb', 'an item made after the removal');
});

test('an item and Last of the first router stay on it after a reorder', () => {
  hello(r('aaa', 'A'), r('bbb', 'B'));
  const d = dstItem(2, 'X', 'aaa');
  assert.equal(routerOfItem(d), 'aaa', 'the default router sends its UID');
  assert.ok(noteLast(patchPlan(srcItem(0, '', 'aaa'), [d], [1])));
  reload();
  hello(r('bbb', 'B'), r('aaa', 'A'));
  assert.equal(routerOfItem(d), 'aaa');
  assert.equal(routerOfItem(lastTake().src), 'aaa');
  assert.equal(routerOfItem(lastTake().dsts[0]), 'aaa');
});

// The routers of the take and Protect messages that the page sent since sent was emptied.
const takeRouters = () => sent.filter((m) => m.t === 'take').flatMap((m) => m.items.map((i) => i.router));
const protectRouters = () => sent.filter((m) => m.t === 'protectSet').flatMap((m) => m.protect.dsts.map((d) => d.router));

test('a take and a Protect on the default router carry its UID', () => {
  reload();
  hello(r('aaa', 'A'), r('bbb', 'B'));
  sent.length = 0;
  assert.ok(sendTakes(patchPlan(srcItem(0), [dstItem(2)], [1])));
  assert.deepEqual(takeRouters(), ['aaa'], 'not a blank');
  assert.ok(sendProtect(protectPlan(dstItem(2), true)));
  assert.deepEqual(protectRouters(), ['aaa']);
});

test('after a hello with a new order, an item of the old default router still sends its UID', () => {
  reload();
  hello(r('aaa', 'A'), r('bbb', 'B'));
  const s = srcItem(0),
    d = dstItem(2, 'X');
  reload();
  hello(r('bbb', 'B'), r('aaa', 'A'));
  sent.length = 0;
  assert.ok(sendTakes(patchPlan(s, [d], [1])));
  assert.deepEqual(takeRouters(), ['aaa'], 'the take stays on router A, now the second router');
  assert.ok(sendProtect(protectPlan(d, true)));
  assert.deepEqual(protectRouters(), ['aaa']);
  sent.length = 0;
  assert.ok(sendTakes(patchPlan(srcItem(0), [dstItem(2)], [1])));
  assert.deepEqual(takeRouters(), ['bbb'], 'a new item of the default router sends the new default UID');
});

test('Redo, a take, a preset and a Protect on a removed router are refused on the page', () => {
  reload();
  hello(r('aaa', 'A'), r('bbb', 'B'));
  const entry = { id: 7, src: 0, dst: 2, levels: [1], router: 'bbb', ok: true };
  assert.equal(canRedo(entry), true);
  const d = dstItem(2, 'X', 'bbb');
  const preset = { id: 'p', name: 'On B', items: [{ src: 0, dsts: [2], levels: [1], router: 'bbb' }] };
  assert.equal(presetPlan(preset, [1]).items.length, 1);
  hello(r('aaa', 'A'));
  assert.equal(canRedo(entry), false);
  assert.equal(planBlocked(patchPlan(srcItem(0, '', 'bbb'), [d], [1])).block?.title, 'Router not in Sode');
  const p = presetPlan(preset, [1]);
  assert.deepEqual(p.items, []);
  assert.deepEqual(p.warnings, ['A route on a router that is not in Sode']);
  sent.length = 0;
  let said = '';
  assert.equal(
    sendProtect(protectPlan(d, true), null, null, (kind, title) => (said = title)),
    false,
  );
  assert.equal(said, 'Router not in Sode');
  assert.deepEqual(sent, []);
  // Add from Patch Boxes must not save the first router in place of B.
  const added = [];
  presetAdd.start({ add: (items) => (added.push(...items), { ok: true, rows: items.length, text: '' }), rows: () => added });
  assert.equal(presetAdd.addPatch({ src: srcItem(0, '', 'bbb'), dsts: [d], levels: [1] }).ok, false);
  presetAdd.done();
  assert.deepEqual(added, []);
});

test('a preset on a router that the server marks Broken gives no route', () => {
  hello(r('aaa', 'A'), r('bbb', 'B'));
  const preset = { id: 'p', name: 'On B', items: [{ src: 0, dsts: [2], levels: [1], router: 'bbb' }], broken: [{ kind: 'router', ref: { router: 'bbb' } }] };
  const p = presetPlan(preset, [1]);
  assert.deepEqual(p.items, []);
  assert.deepEqual(p.warnings, ['A route on a router that is Broken'], 'the preview lists it as left out');
});

// A counts from 1 with levels 1-4; B counts from 0 with levels 0-3.
const twoNumberings = () => {
  reload();
  hello(
    r('aaa', 'A', { numberOffset: 1, levelNumbering: '1', levels: lv(4), srcs: [[3, 'CAM']], dsts: [[4, 'MON']] }),
    r('bbb', 'B', { numberOffset: 0, levelNumbering: '0', levels: lv(4, (ui) => String(ui - 1)), srcs: [[3, 'CAM']], dsts: [[4, 'MON']] }),
  );
};
const onB = { id: 1, src: 3, dst: 4, levels: [1], router: 'bbb', ok: true, time: '2026-01-01T00:00:00Z' };

test('a filter judges each router by its own number offset', () => {
  twoNumberings();
  setFilter({ src: '', dst: '4', router: 'bbb' });
  assert.equal(filterAllows(onB), true, 'B.4 is destination 4 on B');
  setFilter({ src: '3', dst: '', router: 'bbb' });
  assert.equal(filterAllows(onB), true, 'B.3 is source 3 on B');
  setFilter({ src: '', dst: '5', router: 'aaa' });
  assert.equal(filterAllows({ ...onB, router: 'aaa' }), true, 'A.5 is destination 4 on A');
  setFilter({ src: '', dst: '' });
});

test('quick search finds each router by its own number offset', () => {
  twoNumberings();
  setSearch({ src: '', dst: '4' });
  assert.deepEqual(
    histRows([onB]).map((x) => x.e?.id),
    [1],
  );
  setSearch({ src: '', dst: '5' });
  assert.deepEqual(
    histRows([{ ...onB, id: 2, router: 'aaa' }]).map((x) => x.e?.id),
    [2],
  );
  setSearch({ src: '', dst: '' });
});

test('a preset row on a router that counts levels from 0 keeps its levels', () => {
  twoNumberings();
  const it = { src: 3, dsts: [4], levels: [1, 2], router: 'bbb' };
  const row = rowFromItem(it);
  assert.equal(row.levels, '0-1');
  assert.deepEqual(parseRow(row).item.levels, [1, 2]);
});

test('re-read names waits for every router', () => {
  reload();
  hello(r('aaa', 'A'), r('bbb', 'B'));
  rereadNames();
  send({ t: 'namesChecked', routerUid: 'bbb', at: '2026-01-01T00:00:00Z' });
  assert.equal(S.result?.title, 'Re-reading router names…', 'A has not answered');
  send({ t: 'namesChecked', routerUid: 'aaa', at: null });
  assert.equal(S.result?.title, 'Router A did not answer');
  rereadNames();
  send({
    t: 'names',
    routerUid: 'aaa',
    srcs: [
      [0, 'CAM'],
      [1, 'VT'],
    ],
    dsts: [[2, 'X']],
    at: '2026-01-01T00:00:01Z',
  });
  send({ t: 'namesChecked', routerUid: 'bbb', at: '2026-01-01T00:00:02Z' });
  assert.equal(S.result?.title, 'Router names updated');
});
