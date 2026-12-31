import test from 'node:test';
import assert from 'node:assert/strict';
import './domstub.mjs';
import { isTile } from '../paneltile.js';
import { isSending, createState } from '../panelmodel.js';
import { defaultsOn } from '../panelpages.js';

const pip = { kind: 'destination', n: 1, page: 'cams' };
const panel = {
  settings: { multiview: true },
  pages: [
    { id: 'wall', cells: [pip, { kind: 'clear' }] },
    { id: 'cams', cells: [{ kind: 'source', n: 1 }] },
    { id: 'other', cells: [{ kind: 'source', n: 1 }] },
  ],
};

test('only the buttons of a Multiview Page and a Source Page have the look, and Take keeps its own', () => {
  const on = (page, kind, p = panel) => isTile(p, page, { kind });
  for (const kind of ['source', 'destination', 'preset', 'undo', 'clear', 'goToPage']) {
    assert.equal(on('wall', kind), true, kind);
    assert.equal(on('cams', kind), true, kind);
    assert.equal(on('other', kind), false, kind);
    assert.equal(on('wall', kind, { ...panel, settings: {} }), false, `${kind} with Multiview off`);
  }
  for (const kind of ['take', 'info', 'currentSource']) assert.equal(on('wall', kind), false, kind);
  assert.equal(on('other', 'backToMultiview'), true);
});

test('a route is on its way from the take to the answer. One that was staged after it still waits for Take', () => {
  const x = { src: 1, dst: 1 };
  const later = { src: 2, dst: 2 };
  const st = { ...createState(), mode: 'take', sent: [x] };
  assert.equal(isSending({ ...st, busy: true }, x), true);
  assert.equal(isSending({ ...st, busy: true }, later), false);
  assert.equal(isSending({ ...st, busy: false }, x), false);
  assert.equal(isSending({ ...st, mode: 'instant', busy: true }, later), true);
});

test('Default artwork is on for a Page that says nothing, so a saved panel keeps its look', () => {
  const all = new Map();
  assert.equal(defaultsOn({ id: 'a' }, all), all);
  assert.equal(defaultsOn(undefined, all), all);
  assert.equal(defaultsOn({ id: 'a', defaultArt: false }, all), null);
});
