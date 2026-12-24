import test from 'node:test';
import assert from 'node:assert/strict';
import { compareCopies, editsOn, partWords } from '../editorchangedrules.js';

const cell = (n, over = {}) => ({ r: 1, c: n, rs: 1, cs: 1, kind: 'source', n, name: `CAM ${n}`, ...over });
const base = (over = {}) => ({
  id: 'p-1',
  name: 'Wall',
  rev: 1,
  acts: 'session',
  settings: { mode: 'take' },
  rows: 2,
  cols: 4,
  pages: [{ id: 'a', enabled: true, cells: [cell(1)] }],
  ...over,
});
const now = (p, over = {}) => ({ name: p.name, rows: p.rows, cols: p.cols, pages: p.pages, edits: {}, ...over });
const says = (was, fresh, mine) => {
  const c = compareCopies(was, fresh, mine);
  return [[...c.mine], [...c.theirs], c.both];
};

test('a part that only one side changed is no conflict', () => {
  const was = base();
  assert.deepEqual(says(was, base({ rev: 2 }), now(was)), [[], [], []]);
  const fresh = base({ rev: 2, pages: [{ id: 'a', enabled: true, cells: [cell(1), cell(2)] }] });
  assert.deepEqual(says(was, fresh, now(was)), [[], ['layout'], []]);
  assert.deepEqual(says(was, fresh, now(was, { name: 'Mine' })), [['name'], ['layout'], []]);
  assert.deepEqual(says(was, fresh, now(was, { edits: { settings: { mode: 'instant' } } })), [['settings'], ['layout'], []]);
});

test('a part that both sides changed is a conflict, but not when both made it the same', () => {
  const was = base();
  const fresh = base({ rev: 2, name: 'Theirs', slug: 'wall' });
  assert.deepEqual(says(was, fresh, now(was, { name: 'Mine' })), [['name'], ['name', 'slug'], ['name']]);
  assert.deepEqual(says(was, fresh, now(was, { name: 'Theirs' })), [[], ['name', 'slug'], []]);
  const cells = [cell(1), cell(3)];
  const mine = now(was, { pages: [{ id: 'a', enabled: true, cells }] });
  assert.deepEqual(says(was, base({ rows: 3 }), mine), [['layout'], ['layout'], ['layout']]);
});

test('the names that the server fills, key order and Broken marks are no change', () => {
  const was = base();
  const { r, c, ...rest } = cell(1, { name: 'NEW NAME' });
  const fresh = base({ rev: 2, broken: [{ kind: 'source', n: 1 }], art: [{ id: 'x' }], pages: [{ cells: [{ ...rest, c, r }], enabled: true, id: 'a' }] });
  assert.deepEqual(says(was, fresh, now(was)), [[], [], []]);
  const preset = (name) => base({ pages: [{ id: 'a', enabled: true, cells: [{ r: 1, c: 1, rs: 1, cs: 1, kind: 'preset', scope: 'everyone', name }] }] });
  assert.deepEqual(says(preset('A'), preset('B'), now(preset('A'))), [[], ['layout'], []]);
});

test("a Grid panel's two lists are two parts", () => {
  const grid = (over) => ({
    id: 'p-2',
    type: 'grid',
    name: 'G',
    acts: 'session',
    settings: {},
    pages: [],
    sources: { members: [1] },
    destinations: { members: [1] },
    ...over,
  });
  const mine = { name: 'G', rows: 4, cols: 8, pages: [], edits: { sources: { members: [1, 2] } } };
  assert.deepEqual(says(grid(), grid({ destinations: { members: [5] } }), mine), [['sources'], ['destinations'], []]);
  assert.deepEqual(says(grid(), grid({ sources: { members: [5] } }), mine), [['sources'], ['sources'], ['sources']]);
});

test('who can open the panel is one part, so a switch to Public never goes on Rights that the user did not see', () => {
  const was = base({ acts: 'api', clientRights: { levels: [1] } });
  const fresh = base({ acts: 'api', clientRights: { levels: [1, 2] } });
  const edits = { acts: 'public' };
  const c = compareCopies(was, fresh, now(was, { edits }));
  assert.deepEqual(c.both, ['access']);
  assert.deepEqual(editsOn(c.mine, was, edits), { acts: 'public', clientRights: { levels: [1] } });
});

test('a change of Hide from directory alone makes no edit of the Rights or the mode', () => {
  const was = base({ acts: 'public', clientRights: { levels: [1] } });
  const edits = { hideFromDirectory: true };
  const c = compareCopies(was, base({ acts: 'public', clientRights: { levels: [1] }, name: 'Theirs' }), now(was, { edits }));
  assert.deepEqual([...c.mine], ['access']);
  assert.deepEqual(editsOn(c.mine, was, edits), edits);
  assert.deepEqual(editsOn(c.mine, was, { hideFromDirectory: false }), { hideFromDirectory: false });
});

test('only the edits of my parts stay on the new copy', () => {
  const edits = { settings: { mode: 'instant' }, slug: 'mine', acts: undefined };
  assert.deepEqual(editsOn(new Set(['slug', 'name']), base(), edits), { slug: 'mine' });
  assert.equal(partWords(['name', 'layout']), 'Name, Pages and cells');
});
