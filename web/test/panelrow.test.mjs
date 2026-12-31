import test from 'node:test';
import assert from 'node:assert/strict';
import { createState } from '../panelmodel.js';
import { namesFrom } from '../panelrules.js';
import { modeChoices } from '../sidebarrules.js';
import { rowSays, takeCount, INSTANT_LINE } from '../panelrow.js';

const list = (word) => [1, 2, 3, 4, 5].map((n) => ({ n, name: `${word} ${n}` }));
const names = namesFrom({ sources: list('CAM'), destinations: list('MON') });
const S = { kind: 'source', n: 1 };
const D = (n) => ({ kind: 'destination', n });
const T0 = 1000;
const state = (over = {}, settings = {}) => ({ ...createState(settings), ...over });
const ctx = (st, cells, over = {}) => ({ st, cells, names, panel: {}, now: T0, places: { routers: [] }, down: new Set(), ...over });
const says = (...a) => {
  const { lead, text } = rowSays(ctx(...a));
  return [lead, text];
};
const route = (dst) => ({ dst, src: 1, levels: [1] });
const views = (dst) => ({ view: { dst, levels: null } });
const failed = (dst, error = 'no confirmation: L1') => ({ [dst]: { result: 'failed', at: T0, error } });

test('the row names the destination of a Source press only when this Page does not show it', () => {
  assert.deepEqual(says(state(views(1)), [S]), ['Changing MON 1.', '']);
  assert.deepEqual(says(state(views(1)), [S, D(1)]), ['', '']);
  assert.deepEqual(says(state(), [S]), ['', '']);
  assert.deepEqual(says(state(views(1)), [{ kind: 'take' }]), ['', ''], 'no press here changes it');
  const fixed = (n) => state({}, { fixedDests: [1, 2, 3, 4, 5].slice(0, n) });
  assert.deepEqual(says(fixed(2), [S]), ['Changing MON 1, MON 2.', '']);
  assert.deepEqual(says(fixed(4), [S])[0], 'Changing 4 destinations: MON 1, MON 2, MON 3, MON 4.');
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
  assert.deepEqual(says(st, [S, D(2)]), ['', ''], 'its own cell says it');
  assert.deepEqual(says(state({ results: { ...failed(2), ...failed(3) } }), [S]), ['', 'Failed on MON 2, MON 3']);
  const undone = { routes: [{ src: 2, dst: 2 }], failed: [2], at: T0 };
  assert.deepEqual(says({ ...st, undone }, [D(2)], { now: T0 + 1e6 }), ['', 'Undo failed on MON 2']);
  assert.deepEqual(says(state({ undone }), [D(2)]), ['', ''], 'it ends with the failed Result');
});

test('an Instant panel says so in the words of the editor', () => {
  assert.equal(INSTANT_LINE, modeChoices(false).find((c) => c.id === 'instant').hint);
  const st = state({}, { mode: 'instant' });
  assert.deepEqual(says(st, [{ kind: 'preset' }]), ['', INSTANT_LINE]);
  assert.deepEqual(says(st, [D(1)]), ['', '']);
  assert.deepEqual(says(state(), [S]), ['', '']);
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
  const held = { env: { protectedDsts: new Set([1]) } };
  assert.deepEqual(mv(onCams(views(1)), cams, held), ['Window 1 is protected. Choose a different window.', '']);
  assert.deepEqual(mv(onCams(), cams), ['Choose a window first.', ''], 'no window is open');
  assert.deepEqual(mv(onCams(views(2)), [{ kind: 'take' }]), ['', ''], 'no source to choose');
  assert.deepEqual(mv(onWall(views(4)), [...wall, S]), ['Choose a source for MON 4.', ''], 'one Page for both');
  assert.deepEqual(mv(state({ page: 'other', ...views(1) }), [S]), ['Changing Window 1.', ''], 'a Page that is neither');
  assert.deepEqual(says(onCams(views(2)), cams, { panel: { ...panel, settings: {} } }), ['Changing MON 2.', ''], 'Multiview off');
});

test('after a good take the line says what is in the window, for as long as the Result shows', () => {
  const done = (result) => ({ ...views(1), results: { 1: { result, src: 3, at: T0, error: '' } } });
  const on = (src) => ({ env: { levels: [1], tally: new Map([[1, new Map([[1, src]])]]), protectedDsts: new Set() } });
  assert.deepEqual(mv(onCams(done('connected')), cams, on(3)), ['CAM 3 is now in Window 1.', '']);
  assert.deepEqual(mv(onCams(done('already')), cams, on(3)), ['CAM 3 is now in Window 1.', '']);
  assert.deepEqual(mv(onCams(done('connected')), cams, on(4)), ['Choose a source for Window 1.', ''], 'another person changed it');
  assert.deepEqual(mv(onCams(done('connected')), cams, { ...on(3), now: T0 + 60000 }), ['Choose a source for Window 1.', '']);
  assert.deepEqual(mv(onCams({ ...done('connected'), staged: [route(1)] }), cams, on(3)), ['Choose a source for Window 1.', ''], 'the next one waits for Take');
  assert.deepEqual(mv(onCams({ ...done('connected'), ...views(2) }), cams, on(3)), ['Choose a source for MON 2.', ''], 'a different window');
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
  assert.deepEqual(mv(onCams(none), cams), ['', 'Choose a window first']);
  assert.deepEqual(mv(state({ page: 'other', ...none }), [S]), ['', 'Select a destination first']);
});

test('in Instant mode the line also says what sends', () => {
  const instant = { mode: 'instant' };
  assert.deepEqual(mv(onCams(views(1), instant), cams), ['Choose a source for Window 1.', INSTANT_LINE]);
  assert.deepEqual(mv(onWall({}, instant), wall), ['Choose a window to change.', '']);
  const both = [...wall, { kind: 'undo' }, { kind: 'preset' }];
  assert.deepEqual(mv(onWall({}, instant), both), ['Choose a window to change.', 'A press on a preset or Undo sends the route at once.']);
});
