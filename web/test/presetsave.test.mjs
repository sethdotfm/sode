// Save as preset (presetsave.js): the suggested name, and the routes each place would take as preset items. The plans
// come from plans.js as the main page's boxes, the Grid popup's staged routes and a History Group make them.
import test from 'node:test';
import assert from 'node:assert/strict';
const node = () => new Proxy(function () {}, { get: (t, k) => (k === Symbol.toPrimitive ? () => '' : node()), apply: () => node(), set: () => true });
const doc = node();
globalThis.document = new Proxy(doc, { get: (t, k) => (k === 'baseURI' ? 'http://sode.test/' : doc[k]) });
globalThis.localStorage = { getItem: () => null, setItem() {}, removeItem() {} };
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
const { connect, srcItem, dstItem, routerOfItem } = await import('../core.js');
const { patchPlan, gridPlan, againPlan } = await import('../plans.js');
const { planItems, suggestName, intoPreset } = await import('../presetsaverules.js');

const lv = (n) => Array.from({ length: n }, (_, i) => ({ ui: i + 1, wire: i, label: String(i + 1) }));
const router = (uid, prefix) => ({
  uid,
  prefix,
  levels: lv(4),
  srcs: [
    [0, 'CAM 1'],
    [1, 'CAM 2'],
  ],
  dsts: [
    [2, 'MON 1'],
    [3, 'MON 2'],
    [4, 'REC'],
  ],
  tally: [],
  status: { router: 'up', addr: uid },
});
connect();
sock.onopen();
sock.onmessage({ data: JSON.stringify({ t: 'hello', version: '', cfg: { filterSets: [], presets: [] }, routers: [router('aaa', 'A')] }) });

const items = (plan) => planItems(plan, routerOfItem);

test('planItems: the boxes give one row for the source, with its destinations and levels', () => {
  const plan = patchPlan(srcItem(0), [dstItem(2), dstItem(3)], [2, 1]);
  assert.deepEqual(items(plan), [{ src: 0, dsts: [2, 3], levels: [1, 2], router: 'aaa' }]);
});

test('planItems: staged routes with the boxes give one row for each source and level set', () => {
  // As gridpopup.js confirmRoutes gives them: the boxes' route has box set.
  const plan = gridPlan(
    [
      { src: 0, dst: 2, levels: [1, 2], box: true },
      { src: 1, dst: 3, levels: [1] },
      { src: 0, dst: 4, levels: [1, 2] },
      { src: 1, dst: 2, levels: [3] },
    ],
    [],
    { src: (n) => srcItem(n), dst: (n) => dstItem(n) },
  );
  assert.equal(plan.mixed, true);
  assert.deepEqual(items(plan), [
    { src: 0, dsts: [2, 4], levels: [1, 2], router: 'aaa' },
    { src: 1, dsts: [2], levels: [3], router: 'aaa' },
    { src: 1, dsts: [3], levels: [1], router: 'aaa' },
  ]);
});

test('planItems: a History Group gives the routes its Redo takes', () => {
  const e = (id, src, dst, levels) => ({ id, src, dst, levels, router: 'aaa', ok: true, group: 9 });
  const plan = againPlan({ f: { entries: [e(1, 0, 2, [1, 2]), e(2, 0, 3, [1, 2]), e(3, 1, 4, [4])] } });
  assert.equal(plan.verb, 'redo');
  assert.deepEqual(items(plan), [
    { src: 0, dsts: [2, 3], levels: [1, 2], router: 'aaa' },
    { src: 1, dsts: [4], levels: [4], router: 'aaa' },
  ]);
});

test('planItems: a route across routers keeps both routers and its tie lines', () => {
  const plan = {
    verb: 'redo',
    items: [{ dst: { n: 2, router: 'bbb' }, groups: [{ src: { n: 0, router: 'aaa' }, levels: [1], ties: ['t1'] }] }],
  };
  assert.deepEqual(items(plan), [{ src: 0, dsts: [2], levels: [1], router: 'aaa', dstRouter: 'bbb', ties: ['t1'] }]);
});

test('intoPreset: adds what the preset does not have, replaces its routes, and says why it cannot', () => {
  const row = (src, dsts, levels) => ({ src, dsts, levels, router: 'aaa' });
  const s = { id: 'p1', name: 'Studio', items: [row(0, [2], [1])] };
  assert.deepEqual(intoPreset(s, [row(0, [2], [1]), row(1, [3], [1])], false), { preset: { ...s, items: [row(0, [2], [1]), row(1, [3], [1])] }, err: '' });
  assert.deepEqual(intoPreset(s, [row(1, [2], [1])], true), { preset: { ...s, items: [row(1, [2], [1])] }, err: '' });
  assert.match(intoPreset(s, [row(0, [2], [1])], false).err, /already/);
  assert.match(intoPreset(s, [row(1, [2], [1])], false).err, /gets both source/);
});

const end = (name, n = 0, router = 'aaa') => ({ n, name, router, label: `${n + 1} ${name}` });
const planOf = (...routes) => ({ items: routes.map(([s, d]) => ({ dst: d, groups: [{ src: s, levels: [1] }] })) });

test('suggestName: names the source and the destination', () => {
  assert.equal(suggestName(planOf([end('CAM 1'), end('MON 1', 2)]), []), 'CAM 1 to MON 1');
  assert.equal(suggestName(planOf([end('CAM 1'), end('MON 1', 2)], [end('CAM 1'), end('MON 2', 3)]), []), 'CAM 1 to 2 destinations');
  assert.equal(suggestName(planOf([end('CAM 1'), end('MON 1', 2)], [end('CAM 2', 1), end('MON 2', 3)]), []), '2 sources to 2 destinations');
});

test('suggestName: an item with no name uses its label', () => {
  assert.equal(suggestName(planOf([{ n: 6, name: '', label: '7' }, end('MON 1', 2)]), []), '7 to MON 1');
});

test('suggestName: a name in use gets the next free number', () => {
  const p = planOf([end('CAM 1'), end('MON 1', 2)]);
  assert.equal(suggestName(p, ['cam 1 to mon 1']), 'CAM 1 to MON 1 2');
  assert.equal(suggestName(p, ['CAM 1 to MON 1', 'CAM 1 to MON 1 2']), 'CAM 1 to MON 1 3');
});

test('suggestName: at most 32 characters, also with the number', () => {
  const p = planOf([end('A VERY LONG SOURCE NAME'), end('A LONG DESTINATION', 2)]);
  const n = suggestName(p, []);
  assert.equal(n, 'A VERY LONG SOURCE NAME to A LON');
  assert.equal([...n].length, 32);
  assert.equal(suggestName(p, [n]), 'A VERY LONG SOURCE NAME to A L 2');
});
