// Pip, source and Back presses on a panel with Multiview on (panelmodel.js).
import test from 'node:test';
import assert from 'node:assert/strict';
import {
  createState,
  showPage,
  pressPip,
  pressBack,
  pressSource,
  pressPreset,
  pressUndo,
  clear,
  startTake,
  startInstant,
  finishTake,
  guardDown,
  carryView,
} from '../panelmodel.js';

const env = { levels: [1], tally: new Map([[4, new Map([[1, 1]])]]), protectedDsts: new Set() };
const pip = (n, page, more = {}) => ({ r: 1, c: n, rs: 1, cs: 1, kind: 'destination', n, page, ...more });
const src = (n) => ({ kind: 'source', n });
const panel = {
  rows: 2,
  cols: 8,
  settings: { multiview: true },
  pages: [
    { id: 'm1', enabled: true, cells: [pip(4, 'cams'), pip(5, 'cams')] },
    { id: 'm2', enabled: true, cells: [pip(6, 'cams'), pip(7, 'gone')] },
    { id: 'cams', enabled: true, cells: [{ r: 1, c: 1, rs: 1, cs: 1, kind: 'source', n: 2 }] },
  ],
};
const on = (page, settings = {}) => showPage(createState(settings), page);

test('a pip press views the pip with its levels and opens its Page', () => {
  const st = pressPip(on('m1'), pip(4, 'cams', { levels: [1] }), panel);
  assert.equal(st.page, 'cams');
  assert.deepEqual(st.view, { dst: 4, levels: [1] });
});

test('a press on a pip with a staged source opens its Page and keeps the source staged', () => {
  let st = pressSource(pressPip(on('m1'), pip(4, 'cams'), panel), src(2), env, 0);
  assert.equal(st.page, 'cams');
  st = pressBack(st, panel);
  for (let i = 0; i < 2; i++) st = pressBack(pressPip(st, pip(4, 'cams'), panel), panel);
  st = pressPip(st, pip(4, 'cams'), panel);
  assert.deepEqual([st.page, st.view.dst, st.staged], ['cams', 4, [{ dst: 4, src: 2, levels: [1] }]]);
  assert.ok(startTake(st, env));
});

test('a press on a pip keeps a staged undo and a waiting Instant route', () => {
  const undo = { ...on('m1'), view: { dst: 4, levels: null }, staged: [{ dst: 4, src: 2, levels: [1] }], undoId: 'u1' };
  const a = pressPip(undo, pip(4, 'cams'), panel);
  assert.deepEqual([a.undoId, a.staged.length], ['u1', 1]);
  const waits = { ...on('m1', { mode: 'instant' }), view: { dst: 4, levels: null }, busy: true, queue: [{ dst: 4, src: 2, levels: [1] }] };
  assert.equal(pressPip(waits, pip(4, 'cams'), panel).queue.length, 1);
});

test('a pip whose Page is deleted changes nothing', () => {
  const st = on('m2');
  assert.equal(pressPip(st, pip(7, 'gone'), panel), st);
});

test('in Instant mode a source press sends for the pip and the Page stays', () => {
  const st = pressSource(pressPip(on('m1', { mode: 'instant' }), pip(4, 'cams'), panel), src(2), env, 0);
  const go = startInstant(st, env);
  assert.deepEqual(go.routes, [{ src: 2, dst: 4, levels: [1] }]);
  const done = finishTake(go.state, { results: [{ dst: 4, src: 2, result: 'connected' }] }, 1);
  assert.deepEqual([done.page, done.view.dst], ['cams', 4]);
});

test('Back returns to the Page of the pip that was pressed, and keeps the view and the plan', () => {
  const from2 = pressBack(pressPip(on('m2'), pip(6, 'cams'), panel), panel);
  assert.deepEqual([from2.page, from2.view.dst], ['m2', 6]);
  assert.equal(pressBack(pressPip(on('m1'), pip(4, 'cams'), panel), panel).page, 'm1');
  assert.equal(pressBack(on('cams'), panel).page, 'm1');
  const off = on('cams');
  assert.equal(pressBack(off, { ...panel, settings: {} }), off);
});

test('a Page change by a pip or Back ends a half-done Take guard', () => {
  const armed = (page) => guardDown(on(page, { guard: 'double' }), 100).state;
  assert.equal(armed('m1').guardAt, 100);
  assert.equal(pressPip(armed('m1'), pip(4, 'cams'), panel).guardAt, 0);
  assert.equal(pressBack(armed('cams'), panel).guardAt, 0);
});

test('a live update keeps the Multiview Page that Back returns to, with a viewed pip or without', () => {
  const st = pressPip(on('m2'), pip(6, 'cams'), panel);
  for (const prev of [st, { ...st, view: null }]) {
    assert.equal(pressBack(showPage(carryView(createState(), prev, [pip(6, 'cams')]), 'cams'), panel).page, 'm2');
  }
});

// The Preset and the Undo each route 6 first, which is not the pip.
const look = { ...env, levels: [1, 2], presets: new Map([['everyone:Look', [{ src: 3, dsts: [6, 7], levels: [1] }]]]) };
const lastTake = { id: 'u1', allowed: true, routes: [{ dst: 6, src: 1, levels: [1] }] };
const presses = {
  Clear: (st, p) => clear(st, p),
  Preset: (st, p) => pressPreset(st, { kind: 'preset', scope: 'everyone', name: 'Look' }, look, 0, p),
  Undo: (st, p) => pressUndo(st, lastTake, look, 0, p),
};
const stagedFor = (st, dst) => st.staged.find((x) => x.dst === dst);

for (const [name, press] of Object.entries(presses)) {
  test(`${name} on a Source Page keeps the pip and its levels, and the next source press goes to it`, () => {
    const st = press(pressPip(on('m1'), pip(4, 'cams', { levels: [2] }), panel), panel);
    assert.equal(st.error, null);
    assert.deepEqual(st.view, { dst: 4, levels: [2] });
    assert.deepEqual(stagedFor(pressSource(st, src(2), look, 0), 4), { dst: 4, src: 2, levels: [2] });
  });

  test(`${name} on a Source Page with no pip chosen chooses none`, () => {
    assert.equal(press(on('cams'), panel).view, null);
  });

  test(`${name} away from a Source Page, or with Multiview off, views as on any Buttons panel`, () => {
    const want = name === 'Clear' ? null : { dst: 6, levels: null };
    const st = { ...on('m1'), view: { dst: 4, levels: null } };
    assert.deepEqual(press(st, panel).view, want);
    assert.deepEqual(press(showPage(st, 'cams'), { ...panel, settings: {} }).view, want);
  });
}

test('a Preset that waits for an Instant take keeps the pip', () => {
  const st = pressSource(pressPip(on('m1', { mode: 'instant' }), pip(4, 'cams'), panel), src(2), look, 0);
  const waits = presses.Preset(startInstant(st, look).state, panel);
  assert.deepEqual([waits.queue.map((x) => x.dst), waits.view.dst], [[6, 7], 4]);
});

test('one Take sends the pips staged from different Source Pages', () => {
  const two = { ...panel, pages: [...panel.pages, { id: 'gfx', enabled: true, cells: [] }] };
  two.pages[0] = { ...two.pages[0], cells: [pip(4, 'cams'), pip(5, 'gfx')] };
  let st = pressSource(pressPip(on('m1'), pip(4, 'cams'), two), src(2), env, 0);
  st = pressSource(pressPip(pressBack(st, two), pip(5, 'gfx'), two), src(3), env, 0);
  assert.equal(st.page, 'gfx');
  assert.deepEqual(startTake(pressBack(st, two), env).routes, [
    { src: 2, dst: 4, levels: [1] },
    { src: 3, dst: 5, levels: [1] },
  ]);
});
