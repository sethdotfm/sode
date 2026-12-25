import test from 'node:test';
import assert from 'node:assert/strict';
import { planOf, currentlyOf, livePlan } from '../gridpanelplan.js';
import { namesFrom, envFrom } from '../panelrules.js';
import { namesReply } from './gridpanelfixture.mjs';

const names = namesFrom(namesReply());

test('one item per destination, with each source and its levels, in destination number order', () => {
  const plan = planOf(
    [
      { src: 0, dst: 1, levels: [1] },
      { src: 2, dst: 0, levels: [1, 2] },
      { src: 1, dst: 1, levels: [2] },
    ],
    names,
  );
  assert.deepEqual(plan, {
    verb: 'take',
    items: [
      {
        dst: 0,
        dstName: 'MON A',
        dstLabel: { num: '1', name: 'MON A' },
        groups: [{ src: 2, srcName: 'VT 1', srcLabel: { num: '3', name: 'VT 1' }, levels: [1, 2] }],
      },
      {
        dst: 1,
        dstName: 'MON B',
        dstLabel: { num: '2', name: 'MON B' },
        groups: [
          { src: 0, srcName: 'CAM 1', srcLabel: { num: '1', name: 'CAM 1' }, levels: [1] },
          { src: 1, srcName: 'CAM 2', srcLabel: { num: '2', name: 'CAM 2' }, levels: [2] },
        ],
      },
    ],
  });
});

test('a name the router has not given reads as the number shown', () => {
  const plan = planOf([{ src: 9, dst: 0, levels: [1] }], names);
  assert.equal(plan.items[0].groups[0].srcName, 'Source 10');
  assert.deepEqual(plan.items[0].groups[0].srcLabel, { num: '10', name: '' }, 'the confirm shows only the number');
});

test('with the tally, each item has Currently: what the destination has on the take levels, by source', () => {
  const tally = {
    routes: [
      { dst: 0, level: 1, src: 2 },
      { dst: 0, level: 2, src: 2 },
      { dst: 0, level: 3, src: -1 },
      { dst: 1, level: 1, src: 0 },
    ],
  };
  const plan = planOf(
    [
      { src: 1, dst: 0, levels: [1, 2, 3, 4] },
      { src: 1, dst: 1, levels: [2] },
    ],
    names,
    tally,
  );
  assert.deepEqual(plan.items[0].now, [
    { src: 2, srcName: 'VT 1', srcLabel: { num: '3', name: 'VT 1' }, levels: [1, 2] },
    { src: -1, srcName: 'nothing', levels: [3] },
    { src: null, srcName: 'unknown', levels: [4] },
  ]);
  assert.deepEqual(plan.items[1].now, [{ src: null, srcName: 'unknown', levels: [2] }]);
});

test('Currently covers the levels of every source the destination takes, once each', () => {
  const item = {
    dst: 0,
    groups: [
      { src: 1, levels: [2] },
      { src: 0, levels: [1] },
    ],
  };
  const tally = {
    routes: [
      { dst: 0, level: 1, src: 2 },
      { dst: 0, level: 2, src: 2 },
    ],
  };
  assert.deepEqual(currentlyOf(item, tally, names), [{ src: 2, srcName: 'VT 1', srcLabel: { num: '3', name: 'VT 1' }, levels: [1, 2] }]);
});

const liveWorld = (tally, prot = {}) => ({ env: envFrom(tally, prot), rights: null, names: namesReply() });
const liveTally = (src) => ({ router: 'aaa', levels: [{ level: 1 }], routes: [0, 1].map((dst) => ({ dst, level: 1, src })) });
const openPlan = (over = {}) => ({
  stage: { mode: 'take', staged: [0, 1].map((dst) => ({ src: 2, dst, level: 1 })) },
  was: [],
  items: [],
  ...over,
});

test('an open Confirm shows Currently and Protects of now, and sends only what it shows', () => {
  const plan = openPlan();
  livePlan(plan, liveWorld(liveTally(0)), names, liveTally(0));
  assert.deepEqual(
    plan.items.map((i) => i.now[0].src),
    [0, 0],
  );
  livePlan(plan, liveWorld(liveTally(1), { protected: [{ dst: 0 }] }), names, liveTally(1));
  assert.deepEqual(
    plan.items.map((i) => [i.dst, i.now[0].src]),
    [[1, 1]],
  );
  assert.deepEqual(
    plan.routes.map((r) => r.dst),
    [1],
  );
  assert.equal(plan.out[0].reason, 'VT 1: Protected');
  livePlan(plan, liveWorld(liveTally(1), { protected: [{ dst: 0 }, { dst: 1 }] }), names, liveTally(1));
  assert.deepEqual(plan.routes, []);
});

test('a left-out route says who protects the destination, over every level of it', () => {
  const plan = openPlan();
  const rows = [
    { dst: 0, level: 5, kind: 'protect', device: 126, sodeUser: 'Ana' },
    { dst: 0, level: 6, kind: 'routerLock', device: 9 },
    { dst: 1, level: 1, kind: 'protect', device: 77 },
    { dst: 1, level: 2, kind: 'protect', device: 77 },
  ];
  livePlan(plan, liveWorld(liveTally(1), { protected: rows }), names, liveTally(1));
  assert.deepEqual(
    plan.out.map((o) => o.reason),
    ['VT 1: Protected by Ana in Sode; Router lock by device 9', 'VT 1: Protected by device 77'],
  );
});

test('tie lines planned for other routes stop the take', () => {
  const plan = openPlan({ tie: {} });
  const first = openPlan();
  livePlan(first, liveWorld(liveTally(0)), names, liveTally(0));
  plan.tieFor = JSON.stringify(first.routes);
  livePlan(plan, liveWorld(liveTally(0)), names, liveTally(0));
  assert.equal(plan.moved, false);
  livePlan(plan, liveWorld(liveTally(0), { protected: [{ dst: 0 }] }), names, liveTally(0));
  assert.equal(plan.moved, true);
});

test('an open Undo keeps its routes', () => {
  const routes = [{ src: 2, dst: 0, levels: [1] }];
  const plan = { verb: 'undo', undoId: 4, routes, items: [] };
  livePlan(plan, liveWorld(liveTally(1), { protected: [{ dst: 0 }] }), names, liveTally(1));
  assert.equal(plan.routes, routes);
  assert.equal(plan.items[0].now[0].src, 1);
});
