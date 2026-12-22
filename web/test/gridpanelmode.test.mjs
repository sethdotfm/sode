import test from 'node:test';
import assert from 'node:assert/strict';
import { gridParts, crossOk } from '../gridpanelmode.js';
import { gridPanel } from './gridpanelfixture.mjs';

const instant = gridPanel({ settings: { mode: 'instant' } });

test('the panel page runs every part, in the mode its panel sets', () => {
  const p = gridParts({ ui: { name: {} }, embedded: false }, instant);
  assert.deepEqual(p, { panel: true, mode: 'instant', head: true, panelUndo: true, ownConfirm: true, keyList: true, pageTies: false });
});

test('the Live Editor has its panel and its undo, but no deck header', () => {
  const p = gridParts({ ui: {}, embedded: false }, instant);
  assert.equal(p.head, false);
  assert.equal(p.panel, true);
  assert.equal(p.panelUndo, true);
  assert.equal(p.mode, 'instant');
});

test('an adapter with its own confirm has no panel: Take mode, no panel Undo, no deck header, no own confirm', () => {
  const p = gridParts({ ui: { name: {} }, confirm() {} }, instant);
  assert.deepEqual(p, { panel: false, mode: 'take', head: false, panelUndo: false, ownConfirm: false, keyList: false, pageTies: true });
});

test('an adapter with no panel at all still runs in Take mode', () => {
  assert.equal(gridParts({ ui: {}, confirm() {} }, undefined).mode, 'take');
});

test('a panel stages a route across routers only with its Tie lines setting Reserved', () => {
  const parts = gridParts({ ui: { name: {} } }, instant);
  assert.equal(crossOk(parts, instant), false);
  assert.equal(crossOk(parts, { ...instant, tieLines: { mode: 'off' } }), false);
  assert.equal(crossOk(parts, { ...instant, tieLines: { mode: 'reserved', reserved: ['t1'] } }), true);
});

test("the main page's Grid always stages a route across routers: the main page's Tie line picker asks for the tie line", () => {
  const parts = gridParts({ ui: {}, confirm() {} }, instant);
  assert.equal(crossOk(parts, instant), true);
  assert.equal(crossOk(parts, { ...instant, tieLines: { mode: 'off' } }), true);
});
