import test from 'node:test';
import assert from 'node:assert/strict';
import { createState, finishTake } from '../panelmodel.js';
import { namesFrom } from '../panelrules.js';
import { modeChoices } from '../sidebarrules.js';
import { rowSays, takeCount, INSTANT_LINE } from '../panelrow.js';

const list = (word) => [1, 2, 3, 4, 5].map((n) => ({ n, name: `${word} ${n}` }));
const names = namesFrom({ sources: list('CAM'), destinations: list('MON') });
const S = { kind: 'source', n: 1 };
const D = (n) => ({ kind: 'destination', n });
const T = { kind: 'take' };
const T0 = 1000;
const env = { levels: [1], tally: new Map(), protectedDsts: new Set() };
const state = (over = {}, settings = {}) => ({ ...createState(settings), ...over });
const ctx = (st, cells, over = {}) => ({ st, env, cells, names, panel: {}, now: T0, places: { routers: [] }, down: new Set(), ...over });
const says = (...a) => {
  const { lead, text } = rowSays(ctx(...a));
  return [lead, text];
};
const route = (dst) => ({ dst, src: 1, levels: [1] });
const views = (dst) => ({ view: { dst, levels: null } });
const failed = (dst, error = 'no confirmation: L1') => ({ [dst]: { result: 'failed', at: T0, error } });

test('a line on a plain panel says what to do next and names each destination that a press changes', () => {
  assert.deepEqual(says(state(), [S, D(1)]), ['Choose a destination.', '']);
  assert.deepEqual(says(state(), [{ kind: 'take' }]), ['Choose a destination.', ''], 'never empty');
  assert.deepEqual(says(state(), [{ kind: 'preset' }]), ['Choose a preset.', ''], 'a panel with no destinations');
  assert.deepEqual(says(state(views(1)), [S]), ['Choose a source for MON 1.', '']);
  assert.deepEqual(says(state(views(1)), [S, D(1)]), ['Choose a source for MON 1.', '']);
  const fixed = (n) => state({}, { fixedDests: [1, 2, 3, 4, 5].slice(0, n) });
  assert.deepEqual(says(fixed(2), [S]), ['Choose a source for MON 1, MON 2.', '']);
  assert.deepEqual(says(fixed(4), [S])[0], 'Choose a source for 4 destinations: MON 1, MON 2, MON 3, MON 4.');
  assert.deepEqual(says({ ...fixed(2), staged: [route(1), route(2)] }, [S, T]), ['Changing MON 1, MON 2.', '2 routes are staged. Press Take 2.']);
  const held = { env: { ...env, protectedDsts: new Set([1]) } };
  assert.deepEqual(says(state(views(1)), [S, D(1)], held), ['MON 1 is protected. Choose a different destination.', '']);
  assert.deepEqual(says(state(views(1), { mode: 'instant' }), [D(3)]), ['', '']);
});

test('the line says what Take sends, also for a route that this Page does not show', () => {
  const st = (over, ...dsts) => state({ staged: dsts.map(route), ...over });
  assert.deepEqual(says(st(views(1), 1), [S, D(1), T]), ['', 'CAM 1 is staged for MON 1. Press Take.']);
  assert.deepEqual(says(st({}, 1), [S, T]), ['', 'Staged: CAM 1 to MON 1. Press Take 1.']);
  assert.deepEqual(says(st({}, 1), [S]), ['', 'Staged: CAM 1 to MON 1.'], 'no Take on this Page');
  assert.deepEqual(says(st(views(2), 1), [S, T]), ['Choose a source for MON 2.', 'Staged: CAM 1 to MON 1. Press Take 1.']);
  assert.deepEqual(says(st(views(2), 1, 2, 3), [S, T]), ['Changing MON 2.', '3 routes are staged. Press Take 3.']);
  const held = { env: { ...env, protectedDsts: new Set([1]) } };
  assert.deepEqual(says(st({}, 1), [D(1), T], held), ['', 'CAM 1 is staged for MON 1. A staged destination is protected.'], 'Take is off');
  assert.deepEqual(says(st({ busy: true, sent: [route(1)] }, 1), [D(1), T]), ['', 'Sending: CAM 1 to MON 1.']);
  assert.deepEqual(says(st({}, 1), [S, T], { banner: true }), ['', 'Staged: CAM 1 to MON 1. Press Take 1.'], 'the banner does not hide it');
});

test('after a take the line says what is on, with no clock', () => {
  const st = finishTake(state({ sent: [route(1)], staged: [route(1)], busy: true }), { results: [{ dst: 1, src: 1, result: 'connected' }] }, T0);
  const on = (src) => ({ env: { ...env, tally: new Map([[1, new Map([[1, src]])]]) }, now: T0 + 1e6 });
  assert.deepEqual(says(st, [S, D(2)], on(1)), ['', 'CAM 1 is now in MON 1.']);
  assert.deepEqual(says({ ...st, ...views(2) }, [S], on(1)), ['Choose a source for MON 2.', 'CAM 1 is now in MON 1.']);
  assert.deepEqual(says(st, [S], on(4)), ['Choose a destination.', ''], 'another person changed it');
  assert.deepEqual(says({ ...st, taken: [route(1), route(2)] }, [S], on(4)), ['', '2 routes taken.']);
  assert.deepEqual(says({ ...st, error: { code: 'protected', dst: 1 } }, [S], on(1)), ['', 'MON 1 is protected']);
});

test('a down router keeps its line, and what Take sends stays beside it', () => {
  const down = new Set([0]);
  const places = { routers: [{ uid: 'a', name: 'A' }] };
  const [lead, text] = says(state({ staged: [route(1)] }), [S, T], { down, places });
  assert.match(lead, /^Staged: CAM 1 to MON 1\./);
  assert.match(text, / is down\. /);
});

test('a failure comes before a status, a status before the line, and the name of the destination stays with each', () => {
  const st = state({ ...views(1), undone: { routes: [{ src: 2, dst: 3 }], failed: [], at: T0 } }, { mode: 'instant' });
  assert.deepEqual(says({ ...st, undone: null }, [S]), ['Changing MON 1.', INSTANT_LINE]);
  assert.deepEqual(says(st, [S]), ['Changing MON 1.', 'Undone: MON 3 back to CAM 2']);
  assert.deepEqual(says(st, [S], { why: 'Off.' }), ['Changing MON 1.', 'Off.']);
  assert.deepEqual(says({ ...st, error: { code: 'protected', dst: 1 } }, [S], { why: 'Off.' }), ['Changing MON 1.', 'MON 1 is protected']);
  assert.deepEqual(says({ ...st, error: { code: 'protected', dst: 1 } }, [S], { ended: true }), ['', '']);
});

test('a failed Result with no cell on this Page is in the row, with no clock', () => {
  const st = state({ results: failed(2) });
  assert.deepEqual(says(st, [S], { now: T0 + 1e6 }), ['', 'Failed on MON 2: no confirmation']);
  assert.deepEqual(says(st, [S, D(2)]), ['Choose a destination.', ''], 'its own cell says it');
  assert.deepEqual(says(state({ results: { ...failed(2), ...failed(3) } }), [S]), ['', 'Failed on MON 2, MON 3']);
  const undone = { routes: [{ src: 2, dst: 2 }], failed: [2], at: T0 };
  assert.deepEqual(says({ ...st, undone }, [D(2)], { now: T0 + 1e6 }), ['', 'Undo failed on MON 2']);
  assert.deepEqual(says(state({ undone }), [D(2)]), ['Choose a destination.', ''], 'it ends with the failed Result');
});

test('an Instant panel says so in the words of the editor', () => {
  assert.equal(INSTANT_LINE, modeChoices(false).find((c) => c.id === 'instant').hint);
  const st = state({}, { mode: 'instant' });
  assert.deepEqual(says(st, [{ kind: 'preset' }]), ['', INSTANT_LINE]);
  assert.deepEqual(says(st, [D(1)]), ['', '']);
});

test('Take counts more than one route, or one that this Page does not name', () => {
  const at = (staged, view, cells) => takeCount({ st: state({ staged: staged.map(route), ...view }), cells });
  assert.equal(at([], {}, [S]), 0);
  assert.equal(at([1], views(1), [S, D(1)]), 0);
  assert.equal(at([1], views(1), [S]), 0, 'the row names it');
  assert.equal(at([1], views(2), [S]), 1);
  assert.equal(at([1], views(1), []), 1);
  assert.equal(at([1, 2], views(1), [S, D(1), D(2)]), 2);
  assert.equal(takeCount({ st: state({ staged: [route(1)] }, { mode: 'instant' }), cells: [] }), 0);
});

const pip = (n, caption) => ({ kind: 'destination', n, page: 'cams', caption });
const wall = [pip(1, 'Window 1'), pip(2), D(4)];
const cams = [S, { kind: 'backToMultiview' }, { kind: 'take' }];
const panel = {
  settings: { multiview: true },
  pages: [
    { id: 'wall', cells: wall },
    { id: 'cams', cells: cams },
    { id: 'other', cells: [S] },
  ],
};
const onWall = (over, set) => state({ page: 'wall', ...over }, set);
const onCams = (over, set) => state({ page: 'cams', ...over }, set);
const mv = (st, cells, over) => says(st, cells, { panel, ...over });

test('a Multiview Page and a Source Page say what to do, with the words of the window', () => {
  assert.deepEqual(mv(onWall(), wall), ['Choose a window to change.', '']);
  assert.deepEqual(mv(onCams(views(1)), cams), ['Choose a source for Window 1.', '']);
  assert.deepEqual(mv(onCams(views(2)), cams), ['Choose a source for MON 2.', '']);
  const held = { env: { ...env, protectedDsts: new Set([1]) } };
  assert.deepEqual(mv(onCams(views(1)), cams, held), ['Window 1 is protected. Choose a different window.', '']);
  assert.deepEqual(mv(onCams(), cams), ['Choose a window to change.', ''], 'no window is open');
  assert.deepEqual(mv(onWall(views(4)), [...wall, S]), ['Choose a source for MON 4.', ''], 'one Page for both');
  assert.deepEqual(mv(state({ page: 'other', ...views(1) }), [S]), ['Choose a source for Window 1.', ''], 'a Page that is neither');
  assert.deepEqual(says(onCams(views(2)), cams, { panel: { ...panel, settings: {} } }), ['Choose a source for MON 2.', ''], 'Multiview off');
});

test('a window that this Page does not show is in the line, before and after its take', () => {
  const st = onCams({ ...views(2), staged: [route(1)] });
  assert.deepEqual(mv(st, cams), ['Choose a source for MON 2.', 'Staged: CAM 1 to Window 1. Press Take 1.']);
  assert.deepEqual(mv(onWall({ ...views(2), staged: [route(1)] }), [...wall, T]), ['', 'CAM 1 is staged for Window 1. Press Take.']);
  assert.deepEqual(mv(onCams({ ...views(1), staged: [route(1)] }), cams), ['', 'CAM 1 is staged for Window 1. Press Take.']);
  const on = { env: { ...env, tally: new Map([[1, new Map([[1, 1]])]]) } };
  assert.deepEqual(mv(onCams({ ...views(1), taken: [route(1)] }), cams, on), ['', 'CAM 1 is now in Window 1.']);
  assert.deepEqual(mv(onWall({ taken: [route(1)] }), wall, on), ['', 'CAM 1 is now in Window 1.']);
});

test('a status and the update banner take the place of the line, and the name of the window stays', () => {
  const error = { code: 'protected', dst: 1 };
  assert.deepEqual(mv(onCams({ ...views(1), error }), cams), ['Changing Window 1.', 'Window 1 is protected']);
  assert.deepEqual(mv(onWall({ error }), wall), ['', 'Window 1 is protected']);
  assert.deepEqual(mv(onCams(views(1)), cams, { why: 'Off.' }), ['Changing Window 1.', 'Off.']);
  assert.deepEqual(mv(onCams(views(1)), cams, { banner: true }), ['Changing Window 1.', '']);
  assert.deepEqual(mv(onWall(), wall, { banner: true }), ['', '']);
  assert.deepEqual(mv(onWall(), wall, { ended: true }), ['', ''], 'the note of a run that ended has the row');
  const none = { error: { code: 'no-destination' } };
  assert.deepEqual(mv(onCams(none), cams), ['', 'Choose a window first.']);
  assert.deepEqual(mv(state({ page: 'other', ...none }), [S]), ['', 'Choose a destination first.']);
  const kind = (over) => rowSays(ctx(state(over), [S])).kind;
  assert.equal(kind(none), 'info', 'a wrong order is no failure');
  assert.equal(kind({ ...none, results: failed(2) }), 'error', 'a failure wins');
  assert.equal(kind({ error: { ...none.error, unsent: true } }), 'error', 'a press that was not sent is a failure');
});

test('in Instant mode the line also says what sends', () => {
  const instant = { mode: 'instant' };
  assert.deepEqual(mv(onCams(views(1), instant), cams), ['Choose a source for Window 1.', INSTANT_LINE]);
  assert.deepEqual(mv(onWall({}, instant), wall), ['Choose a window to change.', '']);
  const both = [...wall, { kind: 'undo' }, { kind: 'preset' }];
  assert.deepEqual(mv(onWall({}, instant), both), ['Choose a window to change.', 'A press on a preset or Undo sends the route at once.']);
});
