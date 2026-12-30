import test from 'node:test';
import assert from 'node:assert/strict';
import { blocksPress, PRESS_GUARD_MS } from '../pressguard.js';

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
