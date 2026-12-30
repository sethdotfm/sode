import test from 'node:test';
import assert from 'node:assert/strict';
import { createGrid, select, setKind, isUnassigned, cellAt, applyFill } from '../gridmodel.js';

const grid = (cells) => createGrid({ rows: 4, cols: 8, cells });

test('a Preset cell is unassigned until it names a preset, and Clear and Current need nothing', () => {
  const g = grid([
    { r: 1, c: 1, kind: 'preset' },
    { r: 1, c: 2, kind: 'preset', scope: 'me', name: 'Show open' },
    { r: 1, c: 3, kind: 'clear' },
    { r: 1, c: 4, kind: 'current' },
  ]);
  assert.equal(g.cells.length, 4);
  assert.deepEqual(
    g.cells.filter(isUnassigned).map((c) => c.c),
    [1],
  );
});

test('Type from Preset to another kind drops the preset it named and keeps the caption', () => {
  const g = setKind(select(grid([{ r: 1, c: 1, kind: 'preset', scope: 'me', name: 'Show open', caption: 'Open' }]), 1, 1), 'source');
  const c = cellAt(g, 1, 1);
  assert.deepEqual([c.scope, c.name, c.caption], [undefined, undefined, 'Open']);
});

test('Type keeps a cell color between display kinds and drops it on a kind that a press acts on', () => {
  const colored = grid([{ r: 1, c: 1, kind: 'info', color: '#3a7bd5', tone: 'solid' }]);
  const shown = cellAt(setKind(select(colored, 1, 1), 'panelName'), 1, 1);
  assert.deepEqual([shown.color, shown.tone], ['#3a7bd5', 'solid']);
  const pressed = cellAt(setKind(select(colored, 1, 1), 'source'), 1, 1);
  assert.deepEqual([pressed.color, pressed.tone], [undefined, undefined]);
});

test('a pip keeps the Page that it opens when it gets another destination, and loses it with its kind', () => {
  const g = grid([{ r: 1, c: 1, kind: 'destination', n: 4, page: 'cams' }]);
  assert.deepEqual(applyFill(g, { kind: 'destination', slots: [{ r: 1, c: 1, n: 7 }] }).cells[0], {
    r: 1,
    c: 1,
    rs: 1,
    cs: 1,
    kind: 'destination',
    n: 7,
    page: 'cams',
  });
  assert.equal(applyFill(g, { kind: 'source', slots: [{ r: 1, c: 1, n: 7 }] }).cells[0].page, undefined);
});
