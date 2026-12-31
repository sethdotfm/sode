import test from 'node:test';
import assert from 'node:assert/strict';
import { rowsMoved, rowMark, pressMoved, aimed, olderRows, AIM_MS } from '../rowguard.js';
import { whoseText } from '../whosechange.js';

const rows = (...xs) => xs.map((x) => (typeof x === 'string' ? { key: x, mark: x } : x));

test('a row on top, a row that goes and a stack that changes move the rows', () => {
  assert.deepEqual(rowsMoved(rows('a', 'b'), rows('x', 'a', 'b')), ['x', 'a']);
  assert.deepEqual(rowsMoved(rows('a', 'b'), rows('b')), ['b']);
  assert.deepEqual(rowsMoved(rows('e12'), rows('e13')), ['e13']);
});

test('the first rows, the same rows and older rows at the end move none', () => {
  assert.deepEqual(rowsMoved([], rows('a')), []);
  assert.deepEqual(rowsMoved(rows('a', 'b'), rows('a', 'b')), []);
  assert.deepEqual(rowsMoved(rows('a', 'b'), rows('a', 'b', 'c')), []);
});

test('an External that repeats in its stack stops only the press on its own row', () => {
  const keys = rowsMoved(rows('e12', 'e5'), rows('e13', 'e5'));
  assert.deepEqual(keys, ['e13']);
  const moves = [{ at: 0, height: 80, keys }];
  assert.equal(pressMoved(moves, 'e13', 80, 500), true);
  assert.equal(pressMoved(moves, 'e5', 80, 500), false);
  assert.equal(pressMoved(moves, 'e13', 80, 1000), false);
});

test('a stack that gets taller moves the rows under it', () => {
  assert.equal(pressMoved([{ at: 0, height: 80, keys: ['e13'] }], 'e5', 104, 500), true);
});

test('a press on a row that the person aimed at counts only the moves after that', () => {
  const moves = [{ at: 100, height: 80, keys: ['e5'] }];
  const mouse = { key: 'e5', at: 200, wait: AIM_MS };
  assert.equal(aimed(mouse, moves, 'e5', 200 + AIM_MS), true);
  assert.equal(aimed(mouse, moves, 'e5', 199 + AIM_MS), false);
  assert.equal(aimed(mouse, moves, 'e6', 900), false);
  assert.equal(aimed(mouse, [...moves, { at: 300, height: 80, keys: ['e5'] }], 'e5', 900), false);
  assert.equal(aimed(null, moves, 'e5', 900), false);
});

test('a row that the person just opened needs no wait, and a touch on the list is for all rows', () => {
  assert.equal(aimed({ key: 'e5', at: 200, wait: 0 }, [], 'e5', 201), true);
  assert.equal(aimed({ key: null, at: 200, wait: AIM_MS }, [], 'e9', 700), true);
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
  assert.equal(who([{ id: 1, client: '10.0.0.4' }]), 'Not your change: by Guest, in another browser or tab');
  assert.equal(who([{ id: 1, client: 'Zed' }]), 'Not your change: made in another browser or tab');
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

test('older rows that a load adds come in during a hold, and new rows wait', () => {
  const ids = (...n) => n.map((id) => ({ e: { id } }));
  const older = (shown, next) => olderRows(shown, next).map((r) => r.e.id);
  assert.deepEqual(older(ids(5, 4), ids(5, 4, 3, 2)), [3, 2]);
  assert.deepEqual(older(ids(5, 4), ids(6, 5, 4, 3)), [3]);
  // A new row that pushes the last one out of the list adds none.
  assert.deepEqual(older(ids(5, 4), ids(6, 5)), []);
  // A stack that changes and pulls one more row into a list of the same length adds none.
  assert.deepEqual(older(ids(5, 4, 3), ids(6, 4, 2)), []);
});
