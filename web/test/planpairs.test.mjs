// The page and the server each plan an Undo, a Redo, a Retry and a preset. A difference sends another route from a panel
// or the API than from the main page. plan_cases.json has the cases, and TestPlansMatchThePage reads the same file.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createState, plan, pressPreset } from '../panelmodel.js';
import { presetKey } from '../panelrules.js';
import { itemId, placeOf, routerN } from '../routerids.js';

const cases = JSON.parse(readFileSync(new URL('./plan_cases.json', import.meta.url), 'utf8'));

const node = () => new Proxy(function () {}, { get: (t, k) => (k === Symbol.toPrimitive ? () => '' : node()), apply: () => node(), set: () => true });
globalThis.document = node();
globalThis.localStorage = { getItem: () => null, setItem: () => {}, removeItem: () => {} };
const m = await import('./all.mjs');
const levels = Array.from({ length: cases.routers.A.levels }, (_, i) => ({ ui: i + 1 }));
Object.assign(m.routerData(''), { uid: 'A', levels, levelBy: new Map(levels.map((l) => [l.ui, l])) });

const up = (l) => [...l].sort((a, b) => a - b);
const routesOf = (item) => (item?.groups || []).map((g) => ({ src: g.src.n, levels: up(g.levels) })).sort((a, b) => a.src - b.src);

test('undoPlan gives the shared routes', () => {
  for (const c of cases.undo) {
    const [it] = m.undoPlan({ id: 7, src: 1, dst: 2, router: 'A', ...c.entry }).items;
    assert.equal(it.dst.n, 2, c.name);
    assert.deepEqual(
      { routes: routesOf(it), skipped: it.skipped, untouched: it.untouched },
      { routes: c.routes, skipped: c.skipped || [], untouched: c.untouched || [] },
      c.name,
    );
  }
});

test('againPlan gives the shared routes', () => {
  for (const c of cases.again) {
    const plan = m.againPlan({ e: { id: 7, dst: 2, router: 'A', ...c.entry } });
    assert.deepEqual(plan.items.flatMap(routesOf), c.routes, c.name);
    if (c.routes.length) assert.equal(!!plan.items[0].retry, !c.entry.ok, c.name);
  }
});

test('resolvePreset gives the shared routes', () => {
  const end = (t) => ({ router: t.split('.')[0], n: Number(t.split('.')[1]) });
  const { routers } = cases;
  const has = {
    src: (n, r) => !!routers[r]?.srcs.includes(n),
    dst: (n, r) => !!routers[r]?.dsts.includes(n),
    level: (u, r) => !!routers[r] && u <= routers[r].levels,
    tie: (id) => cases.ties.includes(id),
  };
  for (const c of cases.preset) {
    const items = c.items.map((i) => {
      const src = end(i.src);
      const at = end(i.dsts[0]).router;
      return {
        src: src.n,
        router: src.router,
        dsts: i.dsts.map((d) => end(d).n),
        levels: i.levels,
        ...(at === src.router ? {} : { dstRouter: at, ties: i.ties }),
      };
    });
    const got = m.resolvePreset({ items }, has, (r) => routers[r]?.defaults || []);
    const routes = got.routes.flatMap((r) =>
      r.groups.map((g) => ({ src: `${g.router}.${g.src}`, dst: `${r.dstRouter}.${r.dst}`, levels: up(g.levels), ...(g.ties ? { ties: g.ties } : {}) })),
    );
    assert.deepEqual(routes, c.routes, c.name);
    if (c.left) assert.equal(got.missing.length, c.left, c.name);
  }
});

// A panel refuses a preset with a part that is gone, and a row with no levels takes each level there. So it runs only
// the cases where each row has levels and nothing is gone.
test('a Preset press on a panel stages the shared routes, for each kind of Buttons panel', () => {
  const uids = Object.keys(cases.routers);
  const id = (t) => itemId(uids.indexOf(t.split('.')[0]), Number(t.split('.')[1]));
  const text = (n) => `${uids[placeOf(n)]}.${routerN(n)}`;
  const levelsOf = (uid) => Array.from({ length: cases.routers[uid].levels }, (_, i) => i + 1);
  const run = cases.preset.filter((c) => !c.left && c.items.every((i) => i.levels.length && uids.includes(i.src.split('.')[0])));
  assert.ok(run.length >= 5, `only ${run.length} cases`);
  for (const c of run) {
    const items = c.items.map((i) => ({ src: id(i.src), dsts: i.dsts.map(id), levels: i.levels, ties: i.ties }));
    const env = {
      levels: levelsOf('A'),
      places: uids.map((router) => ({ router, levels: levelsOf(router) })),
      tally: new Map(),
      protectedDsts: new Set(),
      ties: true,
      presets: new Map([[presetKey('everyone', 'Show'), items]]),
    };
    const dsts = [...new Set(items.flatMap((i) => i.dsts))];
    const kinds = { take: {}, instant: { mode: 'instant' }, ...(dsts.length === 1 ? { 'one destination': { multi: false } } : {}) };
    const states = Object.entries(kinds).map(([k, v]) => [k, createState(v)]);
    states.push(['Fixed destination', { ...createState(), fixed: dsts, view: { dst: dsts[0], levels: null } }]);
    for (const [kind, st] of states) {
      const got = pressPreset(st, { kind: 'preset', scope: 'everyone', name: 'Show' }, env, 1000);
      assert.equal(got.error, null, `${c.name}, ${kind}`);
      const routes = got.staged.map((x) => ({ src: text(x.src), dst: text(x.dst), levels: up(x.levels), ...(x.ties ? { ties: x.ties } : {}) }));
      assert.deepEqual(routes, c.routes, `${c.name}, ${kind}`);
      // The take reads the tie lines from the plan, to refuse other ones (storedClash).
      assert.deepEqual(
        plan(got).map((x) => x.ties),
        c.routes.map((r) => r.ties),
        `${c.name}, ${kind}: the plan`,
      );
    }
  }
});
