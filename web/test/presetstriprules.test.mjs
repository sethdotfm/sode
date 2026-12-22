import { test } from 'node:test';
import assert from 'node:assert/strict';
import { altDigit, stripSlots, STRIP_KEYS } from '../presetstriprules.js';

test('stripSlots: the first nine presets on the strip that the person may use, by position', () => {
  const on = ['preset:global:a', 'preset:global:locked', ...Array.from({ length: 10 }, (_, i) => `preset:user:p${i}`)];
  const live = (ref) => ref !== 'preset:global:locked';
  const got = stripSlots(on, live);
  assert.equal(got.length, STRIP_KEYS);
  assert.deepEqual(got.slice(0, 3), [
    { key: 1, ref: 'preset:global:a' },
    { key: 2, ref: 'preset:user:p0' },
    { key: 3, ref: 'preset:user:p1' },
  ]);
  assert.equal(got[8].ref, 'preset:user:p7');
  assert.deepEqual(stripSlots([], live), []);
});

test('altDigit: an empty key on a Mac is not prevented, so Option+digit types its character', () => {
  const empty = () => false;
  assert.deepEqual(altDigit('alt+4', { isMac: true, filled: empty }), { key: 4, fill: false, prevent: false });
  assert.deepEqual(altDigit('alt+shift+4', { isMac: true, filled: empty }), { key: 4, fill: true, prevent: false });
  assert.deepEqual(altDigit('alt+4', { isMac: true, filled: (n) => n === 4 }), { key: 4, fill: false, prevent: true });
});

test('altDigit: Windows and Linux swallow every Alt+digit, also on an empty key (Firefox switches tabs)', () => {
  assert.deepEqual(altDigit('alt+4', { isMac: false, filled: () => false }), { key: 4, fill: false, prevent: true });
  assert.deepEqual(altDigit('alt+shift+9', { isMac: false, filled: () => true }), { key: 9, fill: true, prevent: true });
});

test('altDigit: other chords are not preset keys', () => {
  for (const c of ['alt+0', '4', 'ctrl+alt+4', 'alt+meta+4', 'alt+a', 'shift+4']) assert.equal(altDigit(c, { isMac: false, filled: () => true }), null, c);
});
