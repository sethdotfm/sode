import test from 'node:test';
import assert from 'node:assert/strict';
import { blocksPress, afterKey, pressOf, PRESS_GUARD_MS } from '../pressguard.js';

const mouse = { until: 1000 + PRESS_GUARD_MS, x: 50, y: 50, key: false, held: false };

test('a second click at the same place waits for the guard', () => {
  assert.equal(blocksPress(null, { detail: 1, x: 50, y: 50 }, 1000), false);
  assert.equal(blocksPress(mouse, { detail: 2, x: 52, y: 50 }, 1100), true);
  assert.equal(blocksPress(mouse, { detail: 1, x: 50, y: 50 }, 1000 + PRESS_GUARD_MS), false);
});

test('a click at another place passes', () => {
  assert.equal(blocksPress(mouse, { detail: 1, x: 120, y: 50 }, 1100), false);
});

test('a held key does nothing until it is up', () => {
  const key = { until: 1400, x: 0, y: 0, key: true, held: true };
  assert.equal(blocksPress(key, { detail: 0, x: 0, y: 0 }, 9000), true);
  assert.equal(blocksPress({ ...key, held: false }, { detail: 0, x: 0, y: 0 }, 1100), true);
  assert.equal(blocksPress({ ...key, held: false }, { detail: 0, x: 0, y: 0 }, 1400), false);
});

test('after a change with no press, no press counts for a short time', () => {
  const all = { until: 1400, all: true };
  assert.equal(blocksPress(all, { detail: 1, x: 900, y: 5 }, 1100), true);
  assert.equal(blocksPress(all, { detail: 0, x: 0, y: 0 }, 1100), true);
  assert.equal(blocksPress(all, { detail: 1, x: 900, y: 5 }, 1400), false);
});

const byKey = { detail: 0, x: 0, y: 0 };
const ev = (type, key, repeat = false) => ({ type, key, repeat });
const enterHeld = { until: 1400, x: 0, y: 0, key: true, held: true };

test('a press or a release of another key does not end a held Enter', () => {
  for (const key of ['Shift', ' ', 'a']) {
    const down = afterKey(enterHeld, ev('keydown', key));
    assert.equal(blocksPress(down, byKey, 9000), true, `${key} down`);
    assert.equal(blocksPress(afterKey(down, ev('keyup', key)), byKey, 9000), true, `${key} up`);
  }
  assert.equal(blocksPress(afterKey(enterHeld, ev('keydown', 'Enter', true)), byKey, 9000), true);
});

test('a held Enter ends when it goes up, or at a new press of it when its release was lost', () => {
  assert.equal(blocksPress(afterKey(enterHeld, ev('keyup', 'Enter')), byKey, 9000), false);
  assert.equal(blocksPress(afterKey(enterHeld, ev('keydown', 'Enter')), byKey, 9000), false);
});

test('Enter works after Space, once the guard time ends', () => {
  // Space is up before its click, so enterDown is false.
  const space = pressOf({ detail: 0, clientX: 0, clientY: 0 }, 1000, false);
  const enter = afterKey(space, ev('keydown', 'Enter'));
  assert.equal(blocksPress(enter, byKey, 1100), true);
  assert.equal(blocksPress(enter, byKey, 1400), false);
  assert.equal(blocksPress(space, byKey, 1400), false, 'Space again');
});

test('a press by a held Enter stays blocked past the guard time, and a mouse press does not', () => {
  assert.equal(blocksPress(pressOf({ detail: 0, clientX: 0, clientY: 0 }, 1000, true), byKey, 9000), true);
  assert.equal(pressOf({ detail: 1, clientX: 5, clientY: 5 }, 1000, true).held, false);
});
