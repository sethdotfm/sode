// Pip, source and Back presses on a panel with Multiview on (panelmodel.js).
import test from 'node:test';
import assert from 'node:assert/strict';
import {
  createState,
  pressDestination,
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
  carryPage,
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

test('Back returns to the Page of the window that was pressed, keeps the plan and ends the change', () => {
  const from2 = pressBack(pressSource(pressPip(on('m2'), pip(6, 'cams'), panel), src(2), env, 0), panel);
  assert.deepEqual([from2.page, from2.view, from2.staged.map((x) => x.dst)], ['m2', null, [6]]);
  for (const mode of ['take', 'instant']) {
    const st = pressSource(showPage(pressBack(pressPip(on('m2', { mode }), pip(6, 'cams'), panel), panel), 'cams'), src(2), env, 0);
    assert.deepEqual([st.staged, st.error.code], [[], 'no-destination'], mode);
  }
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
    assert.equal(pressBack(showPage(carryView(createState(), prev, [{ id: 'm2', cells: [pip(6, 'cams')] }]), 'cams'), panel).page, 'm2');
  }
});

// The Preset and the Undo each route 6 first, which is not the pip.
const look = { ...env, levels: [1, 2], presets: new Map([['everyone:Look', [{ src: 3, dsts: [6, 7], levels: [1] }]]]) };
const lastTake = { id: 'u1', allowed: true, routes: [{ dst: 6, src: 1, levels: [1] }] };
const presses = {
  Clear: (st, p) => clear(st, p),
  Preset: (st, p) => pressPreset(st, { kind: 'preset', scope: 'everyone', name: 'Look' }, look, 0, p),
  Undo: (st, p) => pressUndo(st, lastTake, look, p),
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

// The panel page's live update: a fresh state, the carried view, then the Page.
const update = (prev, p) => {
  const next = carryView(createState(p.settings), prev, p.pages);
  return carryPage(next, prev, p);
};
const withPages = (fn) => ({ ...panel, pages: fn(panel.pages.map((p) => ({ ...p }))) });
const onCams = () => pressPip(on('m2'), pip(6, 'cams'), panel);

test('a live update that reorders or renames Pages keeps the Source Page, the pip and the way back', () => {
  const p = withPages(([m1, m2, cams]) => [{ ...cams, name: 'New' }, m1, { ...m2, name: 'Desk' }]);
  const st = update(onCams(), p);
  assert.deepEqual([st.page, st.view.dst, pressBack(st, p).page], ['cams', 6, 'm2']);
});

test('a live update that disables or deletes the recorded Multiview Page leaves a way back', () => {
  const disabled = withPages(([m1, m2, cams]) => [m1, { ...m2, enabled: false }, cams]);
  const st = update(onCams(), disabled);
  assert.deepEqual([st.page, st.view.dst, pressBack(st, disabled).page], ['cams', 6, 'm1']);
  // The pip went with its Page, so a source press on the Source Page would do nothing.
  const gone = update(
    onCams(),
    withPages(([m1, , cams]) => [cams, m1]),
  );
  assert.deepEqual([gone.page, gone.view], ['m1', null]);
});

test('a live update that takes only the pip away returns to its Multiview Page', () => {
  const p = withPages(([m1, m2, cams]) => [m1, { ...m2, cells: [pip(7, 'cams')] }, cams]);
  assert.equal(update(onCams(), p).page, 'm2');
});

test('a live update that takes the current Page away never lands on a Source Page', () => {
  const p = withPages(([m1, , cams]) => [cams, m1]);
  assert.equal(update(on('m2'), p).page, 'm1');
  const gfx = { id: 'gfx', enabled: true, cells: [] };
  const two = { ...panel, pages: [panel.pages[2], panel.pages[0], { ...panel.pages[1], cells: [pip(6, 'gfx')] }, { ...gfx, enabled: false }] };
  const st = update({ ...on('gfx'), view: { dst: 6, levels: null }, multiviewFrom: 'm2' }, two);
  assert.equal(st.page, 'm2');
});

test('a live update leaves a person who came to a Source Page with no pip there', () => {
  assert.equal(update(on('cams'), panel).page, 'cams');
});

test('a live update that takes the viewed destination away keeps a Page that has pips', () => {
  const both = withPages(([m1, m2, cams]) => [m1, m2, { ...cams, cells: [pip(8, 'm2')] }]);
  assert.equal(update({ ...onCams(), view: { dst: 99, levels: null } }, both).page, 'cams');
});

// Two walls share pip 6. The second one sends level 1 only.
const twoLevels = (first, second) => ({
  ...panel,
  pages: [{ id: 'm1', enabled: true, cells: first }, { id: 'm2', enabled: true, cells: second }, panel.pages[2]],
});
const narrow = { levels: [1] };
const levelsOf = (st) => st.view && [st.view.dst, st.view.levels];

test('a live update keeps the levels of the pip that was pressed, not of the same destination on another Page', () => {
  const p = twoLevels([pip(6, 'cams')], [pip(6, 'cams', narrow)]);
  let st = pressPip(on('m2'), pip(6, 'cams', narrow), p);
  st = update(update(st, p), p);
  assert.deepEqual(levelsOf(st), [6, [1]]);
  assert.deepEqual(pressSource(st, src(2), look, 0).staged, [{ dst: 6, src: 2, levels: [1] }]);
});

test('a live update that changes the levels of the pressed pip takes them, also when another Page has the old ones', () => {
  const p = twoLevels([pip(6, 'cams', narrow)], [pip(6, 'cams', { levels: [2] })]);
  assert.deepEqual(levelsOf(update(pressPip(on('m2'), pip(6, 'cams', narrow), p), p)), [6, [2]]);
});

test('a live update that moves the pressed pip keeps it, and a later one still knows it', () => {
  const moved = twoLevels([pip(6, 'cams')], [pip(9, 'cams', { c: 6 }), pip(6, 'cams', { ...narrow, c: 7 })]);
  const st = update(pressPip(on('m2'), pip(6, 'cams', narrow), moved), moved);
  assert.deepEqual(levelsOf(st), [6, [1]]);
  const wider = twoLevels([pip(6, 'cams')], [pip(6, 'cams', { levels: [2], c: 7 })]);
  assert.deepEqual(levelsOf(update(st, wider)), [6, [2]]);
});

test('a live update that takes the pressed pip away never takes other levels from a different pip', () => {
  const p = twoLevels([pip(6, 'cams')], [pip(7, 'cams')]);
  const st = update(pressPip(on('m2'), pip(6, 'cams', narrow), p), p);
  assert.deepEqual([st.view, st.page], [null, 'm2']);
});

test('a live update keeps the levels of a plain Destination cell that was pressed', () => {
  const plain = (n, more) => ({ ...pip(n, undefined, more) });
  const p = { ...twoLevels([plain(6)], [plain(6, narrow)]), settings: {} };
  assert.deepEqual(levelsOf(update(pressDestination(on('m2'), plain(6, narrow)), p)), [6, [1]]);
});

// a is the first Multiview Page and has nothing to do with the chain m1, m2, s.
const chain = {
  ...panel,
  pages: [
    { id: 'a', enabled: true, cells: [pip(4, 's')] },
    { id: 'm1', enabled: true, cells: [pip(5, 'm2')] },
    { id: 'm2', enabled: true, cells: [pip(6, 's'), pip(7, 'm1')] },
    { id: 's', enabled: true, cells: [] },
  ],
};
const onChain = () => pressPip(pressPip(on('m1'), pip(5, 'm2'), chain), pip(6, 's'), chain);
// The Pages that repeated presses on Back show, until it is greyed.
const backs = (st, p) => {
  const seen = [];
  for (let next; seen.length < 20 && (next = pressBack(st, p)) !== st; st = next) seen.push(next.page);
  return seen;
};

test('Back steps back over a chain of Multiview Pages, one Page for each pip press, and then ends', () => {
  assert.deepEqual(backs(onChain(), chain), ['m2', 'm1', 'a']);
  assert.deepEqual(backs(update(onChain(), chain), chain), ['m2', 'm1', 'a'], 'after a live update');
});

test('Back skips a Page of the chain that is gone or disabled', () => {
  const off = { ...chain, pages: chain.pages.map((p) => (p.id === 'm2' ? { ...p, enabled: false } : p)) };
  const gone = { ...chain, pages: chain.pages.filter((p) => p.id !== 'm2') };
  for (const p of [off, gone]) assert.deepEqual(backs(onChain(), p), ['m1', 'a']);
});

test('pips that open each other never make Back go around for good', () => {
  let st = on('m1');
  for (let i = 0; i < 30; i++) st = pressPip(st, st.page === 'm1' ? pip(5, 'm2') : pip(7, 'm1'), chain);
  assert.equal(st.page, 'm1');
  assert.deepEqual(backs(st, chain), ['m2', 'm1', 'a']);
});

test('Back with no pip press ends on the first Page that it can choose', () => {
  assert.deepEqual(backs(on('m2'), chain), ['a']);
  const none = { ...chain, pages: [{ id: 'x', enabled: true, cells: [] }, { ...chain.pages[0], enabled: false }, chain.pages[3]] };
  assert.deepEqual(backs(on('s'), none), ['x']);
});

const offNow = (settings = {}, fn = (p) => p) => ({ ...withPages(fn), settings });

test('a live update that turns Multiview off takes a producer off the Source Page of the pip, with no destination viewed', () => {
  const st = update(onCams(), offNow());
  assert.deepEqual([st.page, st.view], ['m2', null]);
  const noDesk = offNow({}, ([m1, m2, cams]) => [cams, m1, { ...m2, enabled: false }]);
  assert.equal(update(onCams(), noDesk).page, 'cams', 'the first enabled Page');
  assert.equal(update(onCams(), noDesk).view, null);
});

test('a live update that adds a Fixed destination does the same, and the view is the fixed one', () => {
  const st = update(onCams(), offNow({ multiview: true, fixedDests: [{ n: 9 }] }));
  assert.deepEqual([st.page, st.view.dst], ['m2', 9]);
});

test('a live update that turns Multiview off leaves everyone else on their Page', () => {
  assert.equal(update(on('cams'), offNow()).page, 'cams', 'came with no pip');
  const back = update(pressBack(onCams(), panel), offNow());
  assert.deepEqual([back.page, back.view], ['m2', null], 'on the Multiview Page again');
  const index = withPages((ps) => [...ps, { id: 'index', enabled: true, cells: [] }]);
  assert.equal(update(showPage(onCams(), 'index'), { ...index, settings: {} }).page, 'index', 'went on to an index');
  assert.equal(update(pressDestination(on('m1', {}), pip(4, undefined)), offNow()).page, 'm1', 'never had Multiview on');
});

test('after Multiview went off, a Go to Page to the old Source Page stays through the next live update', () => {
  const st = showPage(update(pressBack(onCams(), panel), offNow()), 'cams');
  assert.deepEqual([update(st, offNow()).page, update(st, offNow()).view], ['cams', null]);
});
