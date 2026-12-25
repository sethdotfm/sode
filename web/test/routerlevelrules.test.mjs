import test from 'node:test';
import assert from 'node:assert/strict';
import { routerLevelsOf } from '../routerlevelrules.js';

const levels = (n, offset) => Array.from({ length: n }, (_, i) => ({ ui: i + 1, wire: i + 1 + offset }));

test('routerLevelsOf: the saved values of a router from the hello', () => {
  assert.deepEqual(routerLevelsOf({ uid: 'b1', levels: levels(17, -1), levelNumbering: 'va', defaultLevels: '1,2,3' }), {
    levels: 17,
    levelWireOffset: -1,
    levelNumbering: 'va',
    defaultLevels: '1-3',
  });
  assert.deepEqual(routerLevelsOf({ uid: 'b1', levels: levels(1, 4), defaultLevels: '1-1' }), {
    levels: 1,
    levelWireOffset: 4,
    levelNumbering: '1',
    defaultLevels: '1',
  });
});
