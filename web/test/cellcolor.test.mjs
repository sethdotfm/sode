// A display cell's own color (editor Cell tab > Color). Pure: the panel page and the editor square put what cellColorOf
// gives on the node, and sodecolors.css draws it.
import test from 'node:test';
import assert from 'node:assert/strict';
import { cellColorOf, colorPatch } from '../cellcolor.js';
import { readBlock, blockText } from '../gridclip.js';
import { CLIP_MARK, CLIP_VERSION } from '../gridclip.js';

test('a display cell with a color is muted unless its tone is solid', () => {
  assert.deepEqual(cellColorOf({ kind: 'info', color: '#3A7BD5' }), { c: '#3a7bd5', tone: 'muted', ink: null });
  assert.deepEqual(cellColorOf({ kind: 'current', color: '#ffe680', tone: 'solid' }), { c: '#ffe680', tone: 'solid', ink: '#000' });
  assert.equal(cellColorOf({ kind: 'pageName', color: '#1a2b4c', tone: 'solid' }).ink, '#fff');
});

test('no color, a bad color or a kind that a press acts on keeps the kit look', () => {
  for (const c of [{ kind: 'info' }, { kind: 'info', color: 'blue' }, { kind: 'source', n: 1, color: '#3a7bd5' }, { kind: 'take', color: '#3a7bd5' }]) {
    assert.equal(cellColorOf(c), null, JSON.stringify(c));
  }
});

test('the Cell tab stores a color and a solid tone; a cleared color takes the tone with it', () => {
  assert.deepEqual(colorPatch({ color: '#3a7bd5' }), { color: '#3a7bd5', tone: undefined });
  assert.deepEqual(colorPatch({ color: '#3a7bd5', tone: 'solid' }), { color: '#3a7bd5', tone: 'solid' });
  assert.deepEqual(colorPatch({ color: '', tone: 'solid' }), { color: undefined, tone: undefined });
});

test('a copied block keeps a cell color and refuses a bad one', () => {
  const block = (cell) =>
    blockText({ sode: CLIP_MARK, version: CLIP_VERSION, panel: '', rows: 1, cols: 1, cells: [{ r: 1, c: 1, rs: 1, cs: 1, kind: 'info', ...cell }] });
  assert.deepEqual(readBlock(block({ color: '#3a7bd5', tone: 'solid' })).cells[0], { r: 1, c: 1, rs: 1, cs: 1, kind: 'info', color: '#3a7bd5', tone: 'solid' });
  assert.equal(readBlock(block({ color: 'red' })), null);
  assert.equal(readBlock(block({ color: '#3a7bd5', tone: 'bright' })), null);
});
