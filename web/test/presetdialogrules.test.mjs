// The Presets dialog (presetdialog.js): its pure parts.
import test from 'node:test';
import assert from 'node:assert/strict';
import { freeName, dropRoute, unsavedGate, listMove, presetRows, evenCols, swatchGrid, NEW_NAME } from '../presetdialogrules.js';

test('freeName: the name, else the name with 2, 3 and so on, case ignored and at most 32 characters', () => {
  assert.equal(freeName('Studio', []), 'Studio');
  assert.equal(freeName('Studio', ['studio']), 'Studio 2');
  assert.equal(freeName('Studio', ['Studio', 'Studio 2']), 'Studio 3');
  assert.equal(freeName('Studio', ['Studio'], 2), 'Studio 2', 'a copy starts at 2');
  assert.equal(freeName('Studio', [], 2), 'Studio 2');
  const long = 'x'.repeat(32);
  assert.equal(freeName(long, [long]), `${'x'.repeat(30)} 2`);
  assert.equal(freeName(NEW_NAME, [NEW_NAME]), 'New preset 2');
});

test('dropRoute: one destination goes from its item, and an item with none left goes', () => {
  const items = [
    { src: 1, dsts: [4, 5], levels: [] },
    { src: 2, dsts: [6], levels: [1] },
  ];
  assert.deepEqual(dropRoute(items, 0, 4), [
    { src: 1, dsts: [5], levels: [] },
    { src: 2, dsts: [6], levels: [1] },
  ]);
  assert.deepEqual(dropRoute(items, 1, 6), [{ src: 1, dsts: [4, 5], levels: [] }]);
  assert.deepEqual(dropRoute(items, 0, null), [{ src: 2, dsts: [6], levels: [1] }], 'no destination: the whole item');
  assert.deepEqual(items[0].dsts, [4, 5], 'the input stays as it was');
  assert.deepEqual(dropRoute(items, 0, 99), [{ src: 2, dsts: [6], levels: [1] }], 'a destination the item does not have: the whole item');
});

test('unsavedGate: the first try with unsaved changes warns, the second goes, an edit arms it again', () => {
  const g = unsavedGate();
  assert.equal(g.pass(false), true, 'nothing unsaved goes');
  assert.equal(g.pass(true), false);
  assert.equal(g.pass(true), true);
  assert.equal(g.pass(true), false, 'after a pass it warns again');
  g.pass(true);
  g.edited();
  assert.equal(g.pass(true), false, 'an edit after the warning warns again');
});

test('listMove: wraps, and an empty list stays at -1', () => {
  assert.equal(listMove(0, 1, 3), 1);
  assert.equal(listMove(2, 1, 3), 0);
  assert.equal(listMove(0, -1, 3), 2);
  assert.equal(listMove(-1, 1, 3), 0);
  assert.equal(listMove(-1, -1, 3), 2);
  assert.equal(listMove(0, 1, 0), -1);
});

test('presetRows: the strip first in the person’s order, then the rest; each row has its key digit or 0', () => {
  const list = [
    { scope: 'global', id: 'a', name: 'A' },
    { scope: 'user', id: 'b', name: 'B' },
    { scope: 'local', id: 'c', name: 'C' },
  ];
  const keyOf = (s) => (s.id === 'b' ? 1 : 0);
  const on = ['preset:user:b', 'preset:local:c'];
  assert.deepEqual(presetRows(list, { keyOf, on, searching: false }), [
    { scope: 'user', id: 'b', name: 'B', key: 1, ref: 'user:b', on: true },
    { scope: 'local', id: 'c', name: 'C', key: 0, ref: 'local:c', on: true },
    { scope: 'global', id: 'a', name: 'A', key: 0, ref: 'global:a', on: false },
  ]);
});

test('presetRows: a search keeps the rank order', () => {
  const list = [
    { scope: 'global', id: 'a', name: 'A' },
    { scope: 'user', id: 'b', name: 'B' },
  ];
  const rows = presetRows(list, { keyOf: () => 0, on: ['preset:user:b'], searching: true });
  assert.deepEqual(
    rows.map((r) => [r.ref, r.on]),
    [
      ['global:a', false],
      ['user:b', true],
    ],
  );
});

test('evenCols: rows of swatches split as evenly as they can, at most nine to a row', () => {
  assert.equal(evenCols(0), 1);
  assert.equal(evenCols(1), 1);
  assert.equal(evenCols(9), 9);
  assert.equal(evenCols(10), 5);
  assert.equal(evenCols(16), 8);
  assert.equal(evenCols(17), 9);
  assert.equal(evenCols(18), 9);
  assert.equal(evenCols(19), 7);
  assert.equal(evenCols(64), 8);
});

test('swatchGrid: an odd count in two rows puts the first swatch alone, two rows high, as on the main page', () => {
  assert.deepEqual(swatchGrid(17), { cols: 9, odd: true }, '1 tall, then 8 and 8');
  assert.deepEqual(swatchGrid(11), { cols: 6, odd: true });
  assert.deepEqual(swatchGrid(16), { cols: 8, odd: false });
  assert.deepEqual(swatchGrid(9), { cols: 9, odd: false }, 'one row: no tall swatch');
  assert.deepEqual(swatchGrid(1), { cols: 1, odd: false });
  assert.deepEqual(swatchGrid(19), { cols: 7, odd: false }, 'three rows: no tall swatch');
});
