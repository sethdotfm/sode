import test from 'node:test';
import assert from 'node:assert/strict';

const node = () => new Proxy(function () {}, { get: (t, k) => (k === Symbol.toPrimitive ? () => '' : node()), apply: () => node(), set: () => true });
globalThis.document = node();
const mem = new Map();
globalThis.localStorage = { getItem: (k) => (mem.has(k) ? mem.get(k) : null), setItem: (k, v) => mem.set(k, String(v)), removeItem: (k) => mem.delete(k) };

const item = { src: 0, dsts: [1], levels: [] };
const stored = (id, name) => ({ id, name, items: [{ src: { n: 0 }, dsts: [{ n: 1 }], levels: [] }] });

// A Guest: own keys are This browser's.
const setup = async () => {
  const m = await import('./all.mjs');
  const k = await import('../presetkeystore.js');
  m.S.cfg = { filterSets: [], presets: [stored('a', 'A')], presetKeys: [{ key: 1, preset: 'preset:global:a' }] };
  m.routerData('').uid = '0123456789abcdef';
  mem.clear();
  return { ...m, ...k };
};
const shown = (k) => k.resolvedKeys().map((r) => (r ? `${r.scope}:${r.id}` : ''));
const localIds = (m) => Object.fromEntries(m.localPresets().map((p) => [p.name, p.id]));

test('a new This browser preset takes the lowest free key, and a delete moves no other key', async () => {
  const m = await setup();
  for (const name of ['B', 'C', 'D']) m.saveLocalPreset({ name, items: [item] });
  const id = localIds(m);
  assert.deepEqual(shown(m), ['global:a', `local:${id.B}`, `local:${id.C}`, `local:${id.D}`, '', '', '', '', '']);
  m.deleteLocalPreset('c');
  assert.deepEqual(shown(m), ['global:a', `local:${id.B}`, '', `local:${id.D}`, '', '', '', '', '']);
  // A rename keeps the id, so it keeps the key.
  m.saveLocalPreset({ id: id.B, name: 'B2', items: [item] }, 'B');
  assert.equal(shown(m)[1], `local:${id.B}`);
  // An import that drops a preset drops its key.
  m.putLocalPresets(m.localPresets().filter((p) => p.name !== 'D'));
  assert.deepEqual(m.localKeys(), [{ key: 2, preset: `preset:local:${id.B}` }]);
});

test('the person’s own key wins, per key', async () => {
  const m = await setup();
  m.saveLocalPreset({ name: 'B', items: [item] });
  const b = localIds(m).B;
  await m.savePresetKeys('local', [{ key: 1, preset: `preset:local:${b}` }]);
  assert.deepEqual(shown(m).slice(0, 2), [`local:${b}`, '']);
  // An own entry on a preset that is gone does not hide Everyone's.
  m.deleteLocalPreset('B');
  assert.deepEqual(shown(m).slice(0, 2), ['global:a', '']);
});

test('a move between This browser and Everyone keeps the key', async () => {
  const m = await setup();
  // Into This browser: copy first, so the copy takes Everyone's key on it; the delete from Everyone comes after.
  m.saveLocalPreset({ id: 'a', name: 'A', items: [item] });
  m.S.cfg = { ...m.S.cfg, presets: [], presetKeys: [] };
  assert.deepEqual(shown(m)[0], 'local:a');
  // And out again: Everyone has the copy, then the delete here makes this browser's key follow it.
  m.S.cfg = { ...m.S.cfg, presets: [stored('a', 'A')], presetKeys: [{ key: 4, preset: 'preset:global:a' }] };
  m.deleteLocalPreset('A');
  assert.deepEqual(m.localKeys(), [{ key: 1, preset: 'preset:global:a' }]);
  assert.deepEqual(shown(m).slice(0, 4), ['global:a', '', '', 'global:a']);
});
