import test from 'node:test';
import assert from 'node:assert/strict';
import { rowsMoved, rowMark } from '../rowguard.js';
import { whoseText } from '../whosechange.js';

test('a row on top, a row that goes and a stack that changes move the rows', () => {
  assert.equal(rowsMoved(['a', 'b'], ['x', 'a', 'b']), true);
  assert.equal(rowsMoved(['a', 'b'], ['b']), true);
  assert.equal(rowsMoved(['e12'], ['e13']), true);
});

test('the first rows, the same rows and older rows at the end move none', () => {
  assert.equal(rowsMoved([], ['a']), false);
  assert.equal(rowsMoved(['a', 'b'], ['a', 'b']), false);
  assert.equal(rowsMoved(['a', 'b'], ['a', 'b', 'c']), false);
});

test('a Group that grows in its place has a new mark', () => {
  const f = (...ids) => rowMark({ f: { group: 4, entries: ids.map((id) => ({ id })) } });
  assert.notEqual(f(1, 2), f(1, 2, 3));
  assert.equal(rowMark({ e: { id: 7 } }), 'e7');
});

const keyOf = (x) => `k${x.id}`;
const who = (entries, own = [], me = 'Ana') => whoseText(entries, { own, me, users: ['Ana', 'Ben'], keyOf });

test('an Undo of the person’s own takes says nothing', () => {
  assert.equal(who([{ id: 1, client: 'Ana' }]), '');
  assert.equal(who([{ id: 1, client: '10.0.0.4' }], ['k1'], ''), '');
});

test('a take of the person who was signed in before in this tab is not the own one', () => {
  assert.equal(who([{ id: 1, client: 'Ana' }], ['k1'], 'Ben'), 'Not your change: by Ana');
  assert.equal(who([{ id: 1, client: 'Ana' }], ['k1'], ''), 'Not your change: by Ana');
});

test('an Undo of another change names whose it is', () => {
  assert.equal(who([{ id: 1, ext: true }]), 'Not your change: External');
  assert.equal(who([{ id: 1, client: 'Ben' }]), 'Not your change: by Ben');
  assert.equal(who([{ id: 1, client: '10.0.0.4' }]), 'Not your change: made in another browser or tab');
  assert.equal(
    who([
      { id: 1, client: 'Ana' },
      { id: 2, client: 'Ben' },
    ]),
    'Not all are your changes: by Ben',
  );
  // An External is never the person's own, also with an id that an old take had.
  assert.equal(who([{ id: 1, ext: true }], ['k1']), 'Not your change: External');
});
