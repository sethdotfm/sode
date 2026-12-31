// The Cell shape of a Buttons panel (cellshape.js) and what the editor stores for it (editorrules.js, sidebarrules.js).
import test from 'node:test';
import assert from 'node:assert/strict';
import { cellShapeOf, shapeFactor, CELL_SHAPES } from '../cellshape.js';
import { newPanel, saveBody, isDirty } from '../editorrules.js';
import { setSetting } from '../sidebarrules.js';
import { createGrid } from '../gridmodel.js';

const shape = (settings, more = {}) => cellShapeOf({ rows: 4, cols: 8, pages: [], settings, ...more });

test('a stored shape is the shape, with Multiview on or off', () => {
  for (const s of ['16:9', '4:3', 'square']) {
    assert.equal(shape({ cellShape: s }), s);
    assert.equal(shape({ cellShape: s, multiview: true }), s);
  }
  assert.deepEqual(
    CELL_SHAPES.map(([v]) => v),
    ['16:9', '4:3', 'square'],
  );
});

test('a saved panel with no shape is square, and 16:9 only while Multiview is active', () => {
  assert.equal(shape({}), 'square');
  assert.equal(shape(undefined), 'square');
  assert.equal(cellShapeOf(null), 'square');
  assert.equal(shape({ multiview: true }), '16:9');
  assert.equal(shape({ multiview: false }), 'square');
  assert.equal(shape({ multiview: true, fixedDests: [{ n: 2 }] }), 'square');
});

test('a shape that this Sode does not know reads as none', () => {
  assert.equal(shape({ cellShape: '21:9' }), 'square');
  assert.equal(shape({ cellShape: 'toString', multiview: true }), '16:9');
});

test('a Grid panel has no shape of its own', () => {
  assert.equal(shape({ cellShape: '16:9' }, { type: 'grid' }), 'square');
});

test('the factor is width over height', () => {
  const f = (cellShape) => shapeFactor({ settings: { cellShape } }).toFixed(3);
  assert.deepEqual([f('16:9'), f('4:3'), f('square')], ['1.778', '1.333', '1.000']);
});

test('a new Buttons panel is 16:9, a new Grid panel stores no shape, and a new panel is not dirty', () => {
  const grid = createGrid();
  assert.equal(saveBody(newPanel(), 'New', grid).settings.cellShape, '16:9');
  assert.equal(isDirty(newPanel(), 'New panel', grid), false);
  const settings = { ...newPanel().settings, theme: 'dark' };
  const wall = saveBody(newPanel(), 'Wall', grid, { type: 'grid', settings });
  assert.deepEqual(wall.settings, { askInstanceName: false, theme: 'dark' });
  assert.deepEqual(saveBody(newPanel(), 'Wall', grid, { type: 'grid' }).settings, { askInstanceName: false });
});

test('each choice is stored, Square too, since no value follows Multiview', () => {
  for (const [v] of CELL_SHAPES) assert.deepEqual(setSetting({ multiview: true }, 'cellShape', v), { multiview: true, cellShape: v });
});
