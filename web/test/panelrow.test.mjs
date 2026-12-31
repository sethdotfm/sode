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
const ctx = (st, cells, over = {}) => ({ st, cells, names, now: T0, places: { routers: [] }, down: new Set(), ...over });
const says = (...a) => {
  const { target, text } = rowSays(ctx(...a));
  return [target, text];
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

test('an Instant panel says so in the words of the editor, but not over the Instance name form', () => {
  assert.equal(INSTANT_LINE, modeChoices(false).find((c) => c.id === 'instant').hint);
  const st = state({}, { mode: 'instant' });
  assert.deepEqual(says(st, [{ kind: 'preset' }]), ['', INSTANT_LINE]);
  assert.deepEqual(says(st, [D(1)]), ['', '']);
  assert.deepEqual(says(st, [S], { formOpen: true }), ['', '']);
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
