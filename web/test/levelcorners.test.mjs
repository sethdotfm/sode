// The outer corners of a block of level swatches (levelcorners.js).
import test from 'node:test';
import assert from 'node:assert/strict';
import { outerCorners } from '../levelcorners.js';

// The squares with a round corner, as { index: corners }.
const round = (n, cols, tall) => Object.fromEntries(outerCorners(n, cols, tall).flatMap((c, i) => (c ? [[i, c]] : [])));

test('one level has all four corners', () => assert.deepEqual(round(1, 1, true), { 0: 'tl tr bl br' }));
test('8 levels are two full rows of 4', () => assert.deepEqual(round(8, 4, false), { 0: 'tl', 3: 'tr', 4: 'bl', 7: 'br' }));
test('16 levels are two full rows of 8', () => assert.deepEqual(round(16, 8, false), { 0: 'tl', 7: 'tr', 8: 'bl', 15: 'br' }));
test('with an odd number the tall first square has both left corners', () => {
  assert.deepEqual(round(5, 3, true), { 0: 'tl bl', 2: 'tr', 4: 'br' });
  assert.deepEqual(round(17, 9, true), { 0: 'tl bl', 8: 'tr', 16: 'br' });
});
test('one row has two corners at each end', () => assert.deepEqual(round(5, 7, false), { 0: 'tl bl', 4: 'tr br' }));
test('a last row that is not full: the row over it ends in a corner too', () => {
  assert.deepEqual(round(17, 7, false), { 0: 'tl', 6: 'tr', 13: 'br', 14: 'bl', 16: 'br' });
  assert.deepEqual(round(9, 8, false), { 0: 'tl', 7: 'tr br', 8: 'bl br' });
});
