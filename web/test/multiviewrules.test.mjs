import test from 'node:test';
import assert from 'node:assert/strict';
import { multiviewOn, isPip, pipTarget, pageRole, backTarget } from '../multiviewrules.js';

const pip = (page, n = 4) => ({ r: 1, c: 1, rs: 1, cs: 1, kind: 'destination', n, page });
const plain = { r: 1, c: 2, rs: 1, cs: 1, kind: 'destination', n: 9 };
const source = { r: 1, c: 1, rs: 1, cs: 1, kind: 'source', n: 2 };
const P = (id, cells = [], enabled = true) => ({ id, enabled, cells });
const panel = (pages, settings = { multiview: true }, more = {}) => ({ rows: 4, cols: 8, pages, settings, ...more });

test('Multiview is active only when it is on, on a Buttons panel, with no fixed destination', () => {
  assert.equal(multiviewOn(panel([])), true);
  assert.equal(multiviewOn(panel([], {})), false);
  assert.equal(multiviewOn(panel([], undefined)), true);
  assert.equal(multiviewOn({ pages: [] }), false);
  assert.equal(multiviewOn(null), false);
  assert.equal(multiviewOn(panel([], { multiview: 'yes' })), false);
  assert.equal(multiviewOn(panel([], { multiview: true, fixedDests: [{ n: 2 }] })), false);
  assert.equal(multiviewOn(panel([], { multiview: true, fixedDests: [] })), true);
  assert.equal(multiviewOn(panel([], { multiview: true }, { type: 'grid' })), false);
});

test('a pip is a Destination cell with a target, while Multiview is active', () => {
  const on = panel([]);
  assert.equal(isPip(on, pip('s')), true);
  assert.equal(isPip(on, pip('gone')), true);
  assert.equal(isPip(on, plain), false);
  assert.equal(isPip(on, pip('')), false);
  assert.equal(isPip(on, { ...source, page: 's' }), false);
  assert.equal(isPip(panel([], {}), pip('s')), false);
  assert.equal(isPip(panel([], { multiview: true, fixedDests: [{ n: 2 }] }), pip('s')), false);
});

test('a pip opens its Page when that Page is there and enabled, also when it has no cells', () => {
  const p = panel([P('m', [pip('s')]), P('s'), P('off', [source], false)]);
  assert.equal(pipTarget(p, pip('s')), 's');
  assert.equal(pipTarget(p, pip('off')), null);
  assert.equal(pipTarget(p, pip('gone')), null);
  assert.equal(pipTarget(p, plain), null);
  assert.equal(pipTarget({ ...p, settings: {} }, pip('s')), null);
});

test('a Page is a Multiview Page, a Source Page, both or neither', () => {
  const p = panel([P('index', [{ ...source, kind: 'goToPage', page: 'm' }]), P('m', [pip('both')]), P('both', [pip('s')]), P('s', [source])]);
  const none = { multiview: false, source: false };
  assert.deepEqual(pageRole(p, 'index'), none);
  assert.deepEqual(pageRole(p, 'm'), { multiview: true, source: false });
  assert.deepEqual(pageRole(p, 'both'), { multiview: true, source: true });
  assert.deepEqual(pageRole(p, 's'), { multiview: false, source: true });
  assert.deepEqual(pageRole(p, 'gone'), none);
  assert.deepEqual(pageRole({ ...p, settings: {} }, 'm'), none);
});

test('Back to Multiview goes to the recorded Page, else the first enabled Multiview Page, else the first enabled Page', () => {
  const p = panel([P('index', [source]), P('off', [pip('s')], false), P('m1', [pip('s')]), P('m2', [pip('s')]), P('s', [source])]);
  assert.equal(backTarget(p, 's', 'm2'), 'm2');
  assert.equal(backTarget(p, 's', ''), 'm1');
  assert.equal(backTarget(p, 's', 'off'), 'm1');
  assert.equal(backTarget(p, 's', 'gone'), 'm1');
  assert.equal(backTarget(panel([P('index', [source]), P('off', [pip('s')], false), P('s', [source])]), 's', 'off'), 'index');
});

test('Back to Multiview never goes to the Page it is on, and goes nowhere while Multiview does nothing', () => {
  const chain = panel([P('a', [pip('b')]), P('b', [pip('c')]), P('c', [source])]);
  assert.equal(backTarget(chain, 'c', 'b'), 'b');
  assert.equal(backTarget(chain, 'b', 'b'), 'a');
  assert.equal(backTarget(panel([P('s', [source])]), 's', ''), null);
  // On the only Multiview Page, the other Page is not a place to return to.
  assert.equal(backTarget(panel([P('m', [pip('s')]), P('s', [source])]), 'm', ''), null);
  assert.equal(backTarget(panel([P('m', [pip('s')]), P('s', [source])]), 'm', 'm'), null);
  assert.equal(backTarget({ ...chain, settings: {} }, 'c', 'b'), null);
});
