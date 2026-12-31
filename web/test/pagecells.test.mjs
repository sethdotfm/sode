import test from 'node:test';
import assert from 'node:assert/strict';
import { showOf, pageCellText, isHeading, SHOW_PARTS } from '../pagecells.js';
import { drawnCells } from '../panelrules.js';
import { cellColorOf } from '../cellcolor.js';
import { createGrid, select, cellAt } from '../gridmodel.js';
import { findEntries, rankFind, findPlan, applyFind } from '../findrules.js';

const pages = [
  { id: 'a', name: 'Studio', cells: [] },
  { id: 'b', name: '', cells: [] },
];
const ctx = { panelName: 'Desk', instance: 'Left', pages };

test('defaults: Page Name shows the name only, Info all but the Page number', () => {
  assert.deepEqual(showOf({ kind: 'pageName' }), ['name']);
  assert.deepEqual(showOf({ kind: 'info' }), ['panel', 'page', 'instance']);
  assert.deepEqual(SHOW_PARTS.info, ['heading', 'panel', 'number', 'page', 'instance']);
});

test('a stored show list wins, unknown parts dropped, order fixed', () => {
  assert.deepEqual(showOf({ kind: 'pageName', show: ['name', 'number'] }), ['number', 'name']);
  assert.deepEqual(showOf({ kind: 'info', show: ['bogus'] }), []);
});

test('Page Name shows the Page it sits on', () => {
  assert.equal(pageCellText({ kind: 'pageName' }, { ...ctx, page: 'a' }).value, 'Studio');
  assert.equal(pageCellText({ kind: 'pageName' }, { ...ctx, page: 'b' }).value, 'Page 2');
  assert.equal(pageCellText({ kind: 'pageName', show: ['number', 'name'] }, { ...ctx, page: 'a' }).value, 'Page 1, Studio');
  assert.equal(pageCellText({ kind: 'pageName', show: ['number'] }, { ...ctx, page: 'b' }).value, 'Page 2');
});

test('Info joins its parts, one per line', () => {
  assert.deepEqual(pageCellText({ kind: 'info' }, { ...ctx, page: 'a' }).lines, ['Desk', 'Studio', 'Left']);
  assert.deepEqual(pageCellText({ kind: 'info', show: ['number', 'page'] }, { ...ctx, page: 'b' }).lines, ['Page 2']);
  assert.deepEqual(pageCellText({ kind: 'info', show: ['panel', 'number'] }, { ...ctx, page: 'b' }).lines, ['Desk', 'Page 2']);
});

test('no instance yet shows the kind words; the caption rides above', () => {
  const t = pageCellText({ kind: 'info', caption: 'Here' }, { pages, page: 'a' });
  assert.deepEqual(t.lines, ['Panel Name', 'Studio', 'Instance Name']);
  assert.equal(t.caption, 'Here');
});

const heading = (more = {}) => ({ r: 1, c: 1, kind: 'info', show: ['heading'], caption: 'Cameras', ...more });

test('a Heading is an Info cell whose text is the heading, over its other parts', () => {
  assert.equal(isHeading(heading()), true);
  assert.equal(isHeading({ kind: 'info', caption: 'Cameras' }), false);
  assert.equal(isHeading({ kind: 'pageName', show: ['heading'] }), false);
  const t = pageCellText(heading({ show: ['page', 'heading'] }), { ...ctx, page: 'a' });
  assert.deepEqual([t.heading, t.caption, t.lines], ['Cameras', '', ['Studio']]);
  for (const caption of [undefined, '', '  ']) assert.equal(pageCellText(heading({ caption }), { ...ctx, page: 'a' }).heading, '');
});

test('a Heading shows no color of its own', () => {
  assert.equal(cellColorOf(heading({ color: '#3a7bd5' })), null);
});

test('Find places a Heading as an Info cell with that one part', () => {
  const e = rankFind(findEntries({ sources: [], destinations: [] }, null, null), 'heading')[0];
  assert.equal(e.label, 'Heading');
  const g = select(createGrid({ rows: 1, cols: 2 }), 1, 1);
  assert.deepEqual(cellAt(applyFind(g, findPlan(g, [e])), 1, 1), { r: 1, c: 1, rs: 1, cs: 1, kind: 'info', show: ['heading'] });
});

test('the page has its cells in reading order, so a heading comes before its row', () => {
  const cells = [{ r: 2, c: 2, kind: 'take' }, { r: 1, c: 2, kind: 'clear' }, heading({ r: 2 }), heading()];
  assert.deepEqual(
    drawnCells({ rows: 2, cols: 2, cells }).map((c) => `${c.r}${c.c}`),
    ['11', '12', '21', '22'],
  );
});
