import test from 'node:test';
import assert from 'node:assert/strict';
import { multiviewWarnings, nextStep, opensNoPage } from '../multiviewwarnings.js';

const cell = (kind, more = {}) => ({ r: 1, c: 1, rs: 1, cs: 1, kind, ...more });
const pip = (page) => cell('destination', { n: 4, page });
const take = cell('take');
const back = cell('backToMultiview');
const source = cell('source', { n: 2 });
const P = (id, name, cells = [], enabled = true) => ({ id, name, enabled, cells });
const warn = (pages, settings = {}, more = {}) => multiviewWarnings({ rows: 4, cols: 8, pages, settings: { multiview: true, ...settings }, ...more });

test('a Multiview panel with Take on both Pages and a way back has no warning', () => {
  assert.deepEqual(warn([P('m', 'Wall', [pip('s'), take]), P('s', 'Cams', [source, take, back])]), []);
});

test('in Take mode, a Multiview Page and a Source Page with no Take cell each warn by name', () => {
  const pages = [P('m', 'Wall', [pip('s')]), P('s', '', [source, back])];
  const want = ['Page 1, Wall: no Take cell.', 'Page 2: no Take cell.'];
  assert.deepEqual(warn(pages, { mode: 'take' }), want);
  assert.deepEqual(warn(pages), want, 'a panel with no stored mode is in Take mode');
  assert.deepEqual(warn(pages, { mode: 'instant' }), []);
});

test('a disabled Page needs no Take cell, as in the question before a save', () => {
  assert.deepEqual(warn([P('m', 'Wall', [pip('s'), take]), P('s', 'Cams', [source, take, back]), P('x', 'Old', [pip('s')], false)]), []);
});

test('a Source Page with no Back to Multiview cell warns in both modes, on one line with the Take warning', () => {
  const pages = [P('m', 'Wall', [pip('s'), take]), P('s', 'Cams', [source])];
  assert.deepEqual(warn(pages), ['Page 2, Cams: no Take cell, no Back to Multiview cell.']);
  assert.deepEqual(warn(pages, { mode: 'instant' }), ['Page 2, Cams: no Back to Multiview cell.']);
});

test('a Page that is both a Multiview Page and a Source Page warns one time for Take', () => {
  assert.deepEqual(warn([P('a', 'A', [pip('b'), take]), P('b', 'B', [pip('c')]), P('c', 'C', [source, take, back])]), [
    'Page 2, B: no Take cell, no Back to Multiview cell.',
  ]);
});

test('pips that open a deleted, disabled or empty Page warn on the Page that holds them', () => {
  const pages = [P('m', 'Wall', [pip('gone'), pip('gone'), pip('off'), pip('none'), take]), P('off', 'Old', [take, back], false), P('none', '')];
  assert.deepEqual(warn(pages, { mode: 'instant' }), [
    'Page 1, Wall: 2 pips open a deleted Page, 1 pip opens Page 2 (disabled), 1 pip opens Page 3 (no cells).',
    'Page 3: no Back to Multiview cell.',
  ]);
});

test('an index Page and a Page that no pip opens have no warning', () => {
  const good = [P('m', 'Wall', [pip('s'), take]), P('s', 'Cams', [source, take, back])];
  assert.deepEqual(warn([P('i', 'Index', [cell('goToPage', { page: 'm' })]), ...good, P('x', 'Spare', [source, cell('destination', { n: 9 })])]), []);
});

test('there are no warnings while Multiview does nothing', () => {
  const pages = [P('m', 'Wall', [pip('gone')])];
  assert.equal(warn(pages).length, 1);
  assert.deepEqual(warn(pages, { multiview: false }), []);
  assert.deepEqual(warn(pages, { fixedDests: [{ n: 2 }] }), []);
  assert.deepEqual(warn(pages, {}, { type: 'grid' }), []);
});

const plain = cell('destination', { n: 5 });
const step = (pages, settings = {}) => nextStep({ rows: 4, cols: 8, pages, settings: { multiview: true, ...settings } });

test('the next step, from an empty panel to a finished one', () => {
  assert.equal(step([P('m', 'Wall')]), 'Add Destination cells, or use a ready layout.');
  assert.equal(step([P('m', 'Wall', [plain, plain])]), 'Choose Destination cells, or use a ready layout.');
  assert.equal(step([P('i', 'Index'), P('m', 'Wall', [pip('s'), plain]), P('s', '', [back])]), 'Page 2: choose Opens Page for 1 cell.');
  assert.equal(step([P('m', 'Wall', [pip('s')]), P('s', '', [back, take])]), 'Put the sources on Page 2.');
  assert.equal(step([P('m', 'Wall', [pip('s')]), P('s', '', [back, take, source])]), 'Each Destination cell opens a Page.');
  assert.equal(step([P('m', 'Wall', [pip('s')]), P('s', '', [cell('preset')])]), 'Each Destination cell opens a Page.', 'a Page of presets routes too');
});

test('the next step after a Page is deleted or disabled', () => {
  assert.equal(step([P('m', 'Wall', [pip('gone'), pip('gone')])]), 'Page 1: choose Opens Page for 2 cells.');
  assert.equal(step([P('m', 'Wall', [pip('off'), pip('off')]), P('off', '', [source], false)]), 'Turn on Page 2. 2 cells open it.');
  assert.equal(step([P('m', 'Wall', [pip('off')]), P('off', '', [source], false)]), 'Turn on Page 2. 1 cell opens it.');
  assert.equal(step([P('m', 'Wall', [pip('s')]), P('s', '', [source]), P('x', 'Old', [plain], false)]), 'Each Destination cell opens a Page.');
});

test('a Destination cell on a Source Page needs no Page, and a pip there makes it a Multiview Page', () => {
  const wall = P('m', 'Wall', [pip('s')]);
  assert.equal(step([wall, P('s', '', [source, plain])]), 'Each Destination cell opens a Page.');
  assert.equal(step([wall, P('s', '', [source, plain, pip('m')])]), 'Page 2: choose Opens Page for 1 cell.');
});

test('a cell that opens no Page says why, and only while Multiview does something', () => {
  const pages = [P('m', 'Wall', [pip('s'), plain]), P('s', '', [source, plain]), P('off', '', [plain], false)];
  const why = (page, c, settings = {}) => opensNoPage({ pages, settings: { multiview: true, ...settings } }, page, c);
  assert.equal(why('m', plain), 'This cell has no Page to open.');
  assert.equal(why('m', pip('gone')), 'The Page of this cell was deleted.');
  assert.equal(why('m', pip('off')), 'The Page of this cell is disabled.');
  assert.equal(why('m', pip('s')), '');
  assert.equal(why('m', source), '');
  assert.equal(why('s', plain), '');
  assert.equal(why('off', plain), '');
  assert.equal(why('m', plain, { multiview: false }), '');
  assert.equal(why('m', plain, { fixedDests: [{ n: 2 }] }), '');
});
