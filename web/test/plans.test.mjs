import test from 'node:test';
import assert from 'node:assert/strict';

const node = () => new Proxy(function () {}, { get: (t, k) => (k === Symbol.toPrimitive ? () => '' : node()), apply: () => node(), set: () => true });
globalThis.document = node();
globalThis.localStorage = { getItem: () => null, setItem() {}, removeItem() {} };

const setup = async () => {
  const m = await import('./all.mjs');
  const { S, routerData } = m;
  S.cfg = { filterSets: [] };
  Object.assign((await import('./all.mjs')).routerData(''), { off: 1 });
  routerData('').srcBy = new Map([1, 2, 3].map((n) => [n, { n, num: n + 1, name: `SRC ${n + 1}`, label: `SRC ${n + 1}` }]));
  routerData('').dstBy = new Map([10, 11].map((n) => [n, { n, num: n + 1, name: `DST ${n + 1}`, label: `DST ${n + 1}` }]));
  return m;
};

test('gridPlan: one item for each destination, a breakaway as two groups', async () => {
  const { gridPlan, routerData } = await setup();
  const plan = gridPlan(
    [
      { src: 1, dst: 10, levels: [1] },
      { src: 2, dst: 10, levels: [2] },
      { src: 3, dst: 11, levels: [1, 2] },
    ],
    ['a warning'],
  );
  assert.equal(plan.verb, 'grid');
  assert.deepEqual(plan.warnings, ['a warning']);
  const item = (dst, groups) => ({ dst: routerData('').dstBy.get(dst), groups, skipped: [], untouched: [], undo: null, retry: null });
  assert.deepEqual(plan.items, [
    item(10, [
      { src: routerData('').srcBy.get(1), levels: [1] },
      { src: routerData('').srcBy.get(2), levels: [2] },
    ]),
    item(11, [{ src: routerData('').srcBy.get(3), levels: [1, 2] }]),
  ]);
});

test('gridPlan with the patch boxes route: a mixed plan whose groups say which are staged', async () => {
  const { gridPlan } = await setup();
  const plan = gridPlan(
    [
      { src: 1, dst: 10, levels: [1], box: false },
      { src: 2, dst: 10, levels: [2], box: true },
      { src: 2, dst: 11, levels: [2], box: true },
    ],
    [],
  );
  assert.equal(plan.mixed, true);
  assert.deepEqual(
    plan.items.map((i) => i.groups.map((g) => [g.src.n, g.staged])),
    [
      [
        [1, true],
        [2, false],
      ],
      [[2, false]],
    ],
  );
  assert.equal(gridPlan([{ src: 3, dst: 11, levels: [1] }], []).mixed, undefined, 'staged routes alone are not mixed');
});

// The server refuses each route with a held level whole (TestPartHeldRefusesTheWholeRoute), so the Confirm says the same.
test('one held level leaves out the whole route, with who holds it', async () => {
  const m = await setup();
  const { previewModel } = await import('../previewrules.js');
  const rt = m.routerData('');
  Object.assign(rt, { levels: [1, 2, 3].map((ui) => ({ ui, label: String(ui) })), link: 'up', tally: new Map() });
  rt.levelBy = new Map(rt.levels.map((l) => [l.ui, l]));
  Object.assign(m.S, { ws: {}, wsState: 'up' });
  const hold = (dst, level) => rt.prot.set(dst, new Map([[level, { dev: 77, kind: 1 }]]));
  const rows = (plan) => previewModel(m.takePreview(plan, m.planNow(plan))).rows.map((r) => [r.dst.n, r.state, r.levels, r.reason]);
  const why = 'Protected by another system (device 77)';
  hold(10, 2);

  const two = m.gridPlan(
    [
      { src: 1, dst: 10, levels: [1, 2, 3] },
      { src: 1, dst: 11, levels: [1, 2, 3] },
    ],
    [],
  );
  assert.deepEqual(rows(two), [
    [10, 'out', [1, 2, 3], why],
    [11, 'change', [1, 2, 3], undefined],
  ]);
  assert.equal(m.planStopped(two, m.planNow(two)), false);

  // A destination with two sources is two routes for the server: the route with no held level goes.
  const split = m.gridPlan(
    [
      { src: 1, dst: 10, levels: [1, 2] },
      { src: 2, dst: 10, levels: [3] },
    ],
    [],
  );
  assert.deepEqual(rows(split), [
    [10, 'out', [1, 2], why],
    [10, 'change', [3], undefined],
  ]);
  assert.equal(m.planStopped(split, m.planNow(split)), false);
  assert.equal(m.planBlocked(split).block, null);

  hold(11, 1);
  assert.equal(m.stopWords(two, m.planNow(two)), 'Nothing to take: each destination is protected.');
  assert.equal(m.planBlocked(two).block.title, 'Destinations protected');
  rt.prot.clear();
});
