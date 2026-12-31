// Hard rule 8 (AGENTS.md): Take is off, with the reason in words, when each staged destination is protected or its router is down.
import test from 'node:test';
import assert from 'node:assert/strict';
import './domstub.mjs';
import { createState, armed, startTake, takeWhy } from '../panelmodel.js';

const B = 0x10000; // the first number of the second router (routerids.js)
const env = (more = {}) => ({ levels: [1], tally: new Map(), protectedDsts: new Set(), down: new Set(), ...more });
const staged = (...dsts) => ({ ...createState(), staged: dsts.map((dst) => ({ dst, src: 1, levels: [1] })) });

test('Take is off while the router of each staged destination is down', () => {
  const down = new Set([1]);
  const st = staged(B + 2, B + 3);
  assert.equal(armed(st, env()), true);
  assert.equal(armed(st, env({ down })), false);
  assert.equal(startTake(st, env({ down })), null, 'nor does a hold send it');
  assert.equal(takeWhy(st, env({ down })), 'The router of each staged destination is down.');
  assert.equal(takeWhy(staged(B + 2), env({ down })), 'The router of the staged destination is down.');
  assert.equal(armed(staged(2, B + 2), env({ down })), true, 'one of them can go');
});

test('Take says why it is off for a protected destination, no levels and an empty plan', () => {
  assert.equal(takeWhy(staged(2), env({ protectedDsts: new Set([2]) })), 'A staged destination is protected.');
  assert.equal(takeWhy({ ...createState(), staged: [{ dst: 2, src: 1, levels: [] }] }, env()), 'A staged route has no levels.');
  assert.equal(takeWhy(createState(), env()), 'Nothing to take: no route is staged.');
  assert.equal(takeWhy(staged(2), env()), '');
});
