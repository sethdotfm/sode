import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { cleanOrder, orderProblem, arrange, moveOn, addOn, renameRef, ORDER_MAX } from '../striporder.js';

const A = 'preset:global:a';
const B = 'preset:user:b';
const C = 'preset:local:c';
const D = 'preset:global:d';
const at = (preset) => ({ preset });
const old = (preset, strip) => ({ preset, strip });

test('orderProblem: the shared cases, with the server’s words', () => {
  const doc = JSON.parse(readFileSync(new URL('./presetorder_cases.json', import.meta.url)));
  assert.ok(doc.problems.length);
  for (const c of doc.problems) assert.equal(orderProblem(c.order), c.problem, c.why);
  const long = Array.from({ length: ORDER_MAX + 1 }, (_, i) => at(`preset:local:p${i}`));
  assert.equal(orderProblem(long), `the strip order holds at most ${ORDER_MAX} entries`);
});

test('cleanOrder: what Sode can use of a stored order', () => {
  assert.deepEqual(cleanOrder(null), []);
  assert.deepEqual(cleanOrder([at(A), { preset: 'nope' }, at(B), at(A), at(C), 7]), [at(A), at(B), at(C)]);
});

test('an order with the retired strip flag keeps its order, and an off preset is in it', () => {
  const stored = [old(C, true), old(A, true), old(B, false)];
  assert.deepEqual(cleanOrder(stored), [at(C), at(A), at(B)]);
  assert.deepEqual(arrange([A, B, C, D], stored), [C, A, B, D]);
});

test('arrange: listed presets first in their order, then the rest in their own order', () => {
  const refs = [A, B, C, D];
  assert.deepEqual(arrange(refs, []), refs);
  assert.deepEqual(arrange(refs, [at(C), at('preset:global:gone'), at(A)]), [C, A, B, D]);
});

test('moveOn: a drag or Alt+Up/Down moves one preset; the stored order then lists every preset', () => {
  const refs = [A, B, C, D];
  assert.deepEqual(moveOn(refs, [at('preset:user:gone')], 3, 0), [at(D), at(A), at(B), at(C)]);
  // Out of range changes nothing.
  assert.deepEqual(moveOn(refs, [], 0, -1), refs.map(at));
});

test('addOn: a new preset goes at the end, after presets that were unlisted', () => {
  assert.deepEqual(arrange([A, B, C, D], addOn([A, B, C], [at(C)], D)), [C, A, B, D]);
});

test('renameRef: a move between scopes keeps the place', () => {
  assert.deepEqual(renameRef([at(A), at(B)], B, C), [at(A), at(C)]);
  assert.deepEqual(renameRef([at(A)], B, C), [at(A)]);
});
