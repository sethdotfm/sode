import test from 'node:test';
import assert from 'node:assert/strict';
import { changesSince } from '../confirmchange.js';

const words = (levels) => `Levels ${levels.join()}`;
const row = (dst, ...now) => ({ key: dst, dst, now: now.map(([src, text, ...levels]) => ({ src, text, levels })) });
const step = (seen, ...rows) => changesSince(seen, rows, words);

test('the first look says nothing, and a change says what it was and what it is now', () => {
  const seen = new Map();
  assert.deepEqual(step(seen, row('DSM1', [1, 'CAM 1', 1, 2])), []);
  assert.deepEqual(step(seen, row('DSM1', [2, 'CAM 2', 1, 2])), ['The current route changed on DSM1: it was CAM 1, now it is CAM 2.']);
  // A third source: the first one is still what the person read when the Confirm opened.
  assert.deepEqual(step(seen, row('DSM1', [3, 'CAM 3', 1, 2])), ['The current route changed on DSM1: it was CAM 1, now it is CAM 3.']);
  assert.deepEqual(step(seen, row('DSM1', [1, 'CAM 1', 1, 2])), []);
});

test('a change on some levels names them, and only their sources', () => {
  const seen = new Map();
  step(seen, row('DSM1', [1, 'CAM 1', 1, 2, 3]));
  assert.deepEqual(step(seen, row('DSM1', [1, 'CAM 1', 1], [2, 'CAM 2', 2], [-1, 'nothing', 3])), [
    'The current route changed on DSM1, Levels 2,3: it was CAM 1, now it is CAM 2 and nothing.',
  ]);
});

test('many sources are a count', () => {
  const seen = new Map();
  step(seen, row('DSM1', [1, 'CAM 1', 1, 2, 3, 4]));
  assert.deepEqual(step(seen, row('DSM1', [5, 'A', 1], [6, 'B', 2], [7, 'C', 3], [8, 'D', 4])), [
    'The current route changed on DSM1: it was CAM 1, now it is 4 sources.',
  ]);
});

test('a new name, a route that comes in and one that is not known are no change', () => {
  const seen = new Map();
  step(seen, row('DSM1', [1, 'CAM 1', 1]), row('DSM2', [null, 'unknown', 1]));
  assert.deepEqual(step(seen, row('DSM1', [1, 'VTR', 1]), row('DSM2', [4, 'CAM 4', 1]), row('DSM3', [5, 'CAM 5', 1])), []);
  assert.deepEqual(step(seen, row('DSM1', [null, 'unknown', 1])), []);
  assert.equal(step(seen, row('DSM1', [2, 'CAM 2', 1]), row('DSM2', [5, 'CAM 5', 1])).length, 2);
});

test('a change from many sources to as many others does not say the same words twice', () => {
  const seen = new Map();
  const many = (n) => row('DSM1', ...[1, 2, 3, 4].map((l) => [n + l, `CAM ${n + l}`, l]));
  step(seen, many(0));
  assert.deepEqual(step(seen, many(4)), ['The current route changed on DSM1: Currently shows the new sources.']);
});
