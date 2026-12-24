import test from 'node:test';
import assert from 'node:assert/strict';
import { landedSource } from '../panelmodel.js';

const at = (dst, src, known = true) => ({ dst, src, known });

test('a change of the source on the viewed destination landed; a view change or a first tally did not', () => {
  assert.equal(landedSource(at(2, 5), at(2, 9)), 9);
  assert.equal(landedSource(at(2, -1), at(2, 9)), 9); // levels that differed before
  assert.equal(landedSource(at(2, 9), at(2, 9)), -1);
  assert.equal(landedSource(at(2, 5), at(3, 9)), -1);
  assert.equal(landedSource(at(2, -1, false), at(2, 9)), -1);
  assert.equal(landedSource(undefined, at(2, 9)), -1);
  assert.equal(landedSource(at(2, 5), at(2, -1)), -1);
});
