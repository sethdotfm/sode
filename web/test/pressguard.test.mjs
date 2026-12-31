import test from 'node:test';
import assert from 'node:assert/strict';
import { blocksPress, heldEnter, PRESS_GUARD_MS } from '../pressguard.js';

const mouse = { until: 1000 + PRESS_GUARD_MS, x: 50, y: 50, key: false };

test('a second click at the same place waits for the guard', () => {
  assert.equal(blocksPress(null, { detail: 1, x: 50, y: 50 }, 1000), false);
  assert.equal(blocksPress(mouse, { detail: 2, x: 52, y: 50 }, 1100), true);
  assert.equal(blocksPress(mouse, { detail: 1, x: 50, y: 50 }, 1000 + PRESS_GUARD_MS), false);
});

test('a click at another place passes', () => {
  assert.equal(blocksPress(mouse, { detail: 1, x: 120, y: 50 }, 1100), false);
});

test('a second click by key waits for the guard at each place', () => {
  const key = { until: 1400, x: 0, y: 0, key: true };
  assert.equal(blocksPress(key, { detail: 0, x: 0, y: 0 }, 1100), true);
  assert.equal(blocksPress(key, { detail: 1, x: 0, y: 0 }, 1100), false);
  assert.equal(blocksPress(key, { detail: 0, x: 0, y: 0 }, 1400), false);
});

test('after a change with no press, no press counts for a short time', () => {
  const all = { until: 1400, all: true };
  assert.equal(blocksPress(all, { detail: 1, x: 900, y: 5 }, 1100), true);
  assert.equal(blocksPress(all, { detail: 0, x: 0, y: 0 }, 1100), true);
  assert.equal(blocksPress(all, { detail: 1, x: 900, y: 5 }, 1400), false);
});

test('a held Enter is one press, but not in a field', () => {
  const button = { tagName: 'BUTTON' };
  assert.equal(heldEnter({ key: 'Enter', repeat: false, target: button }), false);
  assert.equal(heldEnter({ key: 'Enter', repeat: true, target: button }), true);
  assert.equal(heldEnter({ key: 'ArrowDown', repeat: true, target: button }), false);
  assert.equal(heldEnter({ key: 'Enter', repeat: true, target: { tagName: 'TEXTAREA' } }), false);
  assert.equal(heldEnter({ key: 'Enter', repeat: true, target: { tagName: 'INPUT', type: 'search' } }), false);
});
