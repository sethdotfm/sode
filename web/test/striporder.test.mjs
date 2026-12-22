import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { cleanOrder, orderProblem, arrange, withOn, moveOn, setOn, addOn, renameRef, ORDER_MAX } from '../striporder.js';

const A = 'preset:global:a';
const B = 'preset:user:b';
const C = 'preset:local:c';
const D = 'preset:global:d';
const on = (preset) => ({ preset, strip: true });
const off = (preset) => ({ preset, strip: false });

test('orderProblem: the shared cases, with the server’s words', () => {
  const doc = JSON.parse(readFileSync(new URL('./presetorder_cases.json', import.meta.url)));
  assert.ok(doc.problems.length);
  for (const c of doc.problems) assert.equal(orderProblem(c.order), c.problem, c.why);
  const long = Array.from({ length: ORDER_MAX + 1 }, (_, i) => on(`preset:local:p${i}`));
  assert.equal(orderProblem(long), `the strip order holds at most ${ORDER_MAX} entries`);
});

test('cleanOrder: what Sode can use of a stored order', () => {
  assert.deepEqual(cleanOrder(null), []);
  assert.deepEqual(cleanOrder([on(A), { preset: 'nope' }, off(B), on(A), { preset: C }, 7]), [on(A), off(B), on(C)]);
});

test('arrange: listed strip entries first in their order, unlisted presets after in their own order, off ones apart', () => {
  const refs = [A, B, C, D];
  assert.deepEqual(arrange(refs, []), { on: [A, B, C, D], off: [] });
  assert.deepEqual(arrange(refs, [on(C), off(B), on(A), on('preset:global:gone')]), { on: [C, A, D], off: [B] });
  // Off ones keep the presets' own order, not the order's.
  assert.deepEqual(arrange(refs, [off(D), off(A)]).off, [A, D]);
});

test('withOn: the stored form of a strip; gone presets drop', () => {
  assert.deepEqual(withOn([A, B, C], [off(C), off('preset:user:gone')], [B, A]), [on(B), on(A), off(C)]);
});

test('moveOn: a drag or Alt+Up/Down moves one strip preset; the stored order then lists the whole strip', () => {
  const refs = [A, B, C, D];
  assert.deepEqual(moveOn(refs, [off(B)], 2, 0), [on(D), on(A), on(C), off(B)]);
  // Out of range changes nothing.
  assert.deepEqual(moveOn(refs, [off(B)], 0, -1), [on(A), on(C), on(D), off(B)]);
});

test('setOn: untick takes a preset off the strip; tick puts it back at the end', () => {
  const refs = [A, B, C];
  const o1 = setOn(refs, [], B, false);
  assert.deepEqual(o1, [on(A), on(C), off(B)]);
  assert.deepEqual(arrange(refs, o1), { on: [A, C], off: [B] });
  assert.deepEqual(arrange(refs, setOn(refs, o1, B, true)), { on: [A, C, B], off: [] });
});

test('addOn: a new preset goes on the strip at the end, after presets that were unlisted', () => {
  const refs = [A, B, C, D];
  assert.deepEqual(arrange(refs, addOn([A, B, C], [on(C)], D)).on, [C, A, B, D]);
});

test('renameRef: a move between scopes keeps the place', () => {
  assert.deepEqual(renameRef([on(A), off(B)], B, C), [on(A), off(C)]);
  assert.deepEqual(renameRef([on(A)], B, C), [on(A)]);
});
