import { test } from 'node:test';
import assert from 'node:assert/strict';
import { stripKeys, setKey, keyOf, keyHolder, altDigit } from '../presetkeyrules.js';

const has = (list) => (ref) => list.includes(ref);
const A = 'preset:global:a';
const B = 'preset:user:b';
const C = 'preset:global:c';

test('stripKeys: the person’s own key wins, per key; an entry outside the Rights shows No access only where nothing else does', () => {
  const own = [
    { key: 1, preset: B },
    { key: 2, preset: 'preset:user:gone' },
    { key: 4, preset: 'preset:user:hidden' },
  ];
  const everyone = [
    { key: 1, preset: A },
    { key: 2, preset: C },
    { key: 3, preset: 'preset:global:locked' },
    { key: 4, preset: A },
  ];
  const live = has([A, B, C]);
  const exists = has([A, B, C, 'preset:global:locked', 'preset:user:hidden']);
  const got = stripKeys(own, everyone, live, exists);
  assert.equal(got.length, 9);
  assert.deepEqual(got.slice(0, 5), [
    { key: 1, preset: B, state: 'ok' },
    { key: 2, preset: C, state: 'ok' },
    { key: 3, preset: 'preset:global:locked', state: 'noAccess' },
    { key: 4, preset: A, state: 'ok' },
    null,
  ]);
  assert.ok(got.slice(4).every((x) => x === null));
});

test('setKey: a picked key moves to the preset and takes it away from the preset that had it; 0 is None', () => {
  const list = [
    { key: 1, preset: A },
    { key: 3, preset: C },
  ];
  assert.deepEqual(setKey(list, B, 3), [
    { key: 1, preset: A },
    { key: 3, preset: B },
  ]);
  assert.deepEqual(setKey(list, A, 2), [
    { key: 2, preset: A },
    { key: 3, preset: C },
  ]);
  assert.deepEqual(setKey(list, A, 0), [{ key: 3, preset: C }]);
  assert.deepEqual(setKey(list, A, 1), list);
});

test('keyOf and keyHolder: the key of a preset, and the other preset on a key', () => {
  const list = [
    { key: 1, preset: A },
    { key: 3, preset: C },
  ];
  assert.equal(keyOf(list, C), 3);
  assert.equal(keyOf(list, B), 0);
  assert.equal(keyHolder(list, 3, B), C);
  assert.equal(keyHolder(list, 3, C), '');
  assert.equal(keyHolder(list, 2, B), '');
  assert.equal(keyHolder(list, 0, B), '');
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

test('altDigit: with no isMac it reads the platform at the key press (keys.js isMacPlatform)', async () => {
  const was = Object.getOwnPropertyDescriptor(globalThis, 'navigator');
  Object.defineProperty(globalThis, 'navigator', { value: { platform: 'MacIntel' }, configurable: true });
  try {
    assert.equal(altDigit('alt+2', { filled: () => false }).prevent, false);
  } finally {
    if (was) Object.defineProperty(globalThis, 'navigator', was);
    else delete globalThis.navigator;
  }
});
