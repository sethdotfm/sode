import { test } from 'node:test';
import assert from 'node:assert/strict';
import { orderItems } from '../editororder.js';
import { createGrid, select, merge, deselect } from '../gridmodel.js';

const grid = (r2, c2, cells = []) => select(select(createGrid({ rows: 4, cols: 8, cells }), 1, 1), r2, c2, true);
const items = (g, o = {}) => orderItems(g, { order: 'down', dragged: false, pick: () => {}, ...o });

test('Multi-select shows for two or more squares, and one merged cell counts as one', () => {
  assert.equal(items(grid(1, 2)).length, 1);
  assert.equal(items(grid(1, 1)).length, 0);
  assert.equal(items(deselect(grid(1, 2))).length, 0);
  assert.equal(items(merge(grid(1, 2, [{ r: 1, c: 1, kind: 'take' }]))).length, 0);
});

test('Multi-select also shows after a drag of the corner grip', () => {
  assert.equal(items(grid(1, 1), { dragged: true }).length, 1);
  assert.equal(items(deselect(grid(1, 1)), { dragged: true }).length, 0);
});

test('Multi-select names each fill order in words, marks the current one and says what the order does', () => {
  const picked = [];
  const [it] = items(grid(2, 2), { pick: (id) => picked.push(id) });
  assert.equal(it.label, 'Multi-select');
  assert.equal(it.note, 'The order in which Sode fills the selected squares.');
  assert.deepEqual(
    it.sub.map((s) => s.label),
    ['Across, then down', 'Right to left, then down', 'Snake across', 'Down, then across', 'Bottom to top, then across', 'Snake down'],
  );
  assert.ok(it.sub.every((s) => s.icon));
  assert.deepEqual(
    it.sub.filter((s) => s.current).map((s) => s.label),
    ['Down, then across'],
  );
  it.sub[2].run();
  assert.deepEqual(picked, ['snake-across']);
});
