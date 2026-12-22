import test from 'node:test';
import assert from 'node:assert/strict';

const node = () => new Proxy(function () {}, { get: (t, k) => (k === Symbol.toPrimitive ? () => '' : node()), apply: () => node(), set: () => true });
globalThis.document = new Proxy({ baseURI: 'http://sode.test/' }, { get: (t, k) => (k in t ? t[k] : node()) });
const mem = new Map();
globalThis.localStorage = { getItem: (k) => (mem.has(k) ? mem.get(k) : null), setItem: (k, v) => mem.set(k, String(v)), removeItem: (k) => mem.delete(k) };
const si = globalThis.setInterval;
globalThis.setInterval = (...a) => {
  const t = si(...a);
  t.unref?.();
  return t;
};
class FakeWS {
  static OPEN = 1;
  constructor() {
    this.readyState = 1;
    this.lastRx = Date.now();
    FakeWS.last = this;
  }
  send() {}
  close() {}
}
globalThis.WebSocket = FakeWS;

const item = { src: 0, dsts: [1], levels: [] };
const stored = (id, name) => ({ id, name, items: [{ src: { n: 0 }, dsts: [{ n: 1 }], levels: [] }] });

// A Guest: own keys are This browser's.
const setup = async () => {
  const m = await import('./all.mjs');
  const k = await import('../presetkeystore.js');
  m.S.cfg = { filterSets: [], presets: [stored('a', 'A')], presetKeys: [{ key: 1, preset: 'preset:global:a' }] };
  m.routerData('').uid = '0123456789abcdef';
  mem.clear();
  if (!FakeWS.last) m.connect();
  signIn('');
  return { ...m, ...k };
};
const deliver = (msg) => FakeWS.last.onmessage({ data: JSON.stringify(msg) });
const signIn = (name, presets = [], presetKeys = []) => deliver({ t: 'profile', name, prefs: {}, filterSets: [], presets, presetKeys });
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

test('signed in, a This browser preset gets no key: the person sees only Me keys', async () => {
  const m = await setup();
  signIn('Ana');
  m.saveLocalPreset({ name: 'B', items: [item] });
  const ref = `preset:local:${localIds(m).B}`;
  assert.deepEqual(m.localKeys(), []);
  assert.equal(m.freeKey('local', ref), 0);
  assert.deepEqual(m.shownKey(ref), { key: 0, map: '' });
});

test('shownKey: the key the person sees, own map first, then Everyone’s', async () => {
  const m = await setup();
  // After a move from Me to Everyone the mover's Me map names the Everyone preset.
  signIn('Ana', [stored('b', 'B')], [{ key: 3, preset: 'preset:global:a' }]);
  assert.deepEqual(m.shownKey('preset:global:a'), { key: 3, map: 'user' });
  // Everyone's key alone.
  signIn('Ana');
  assert.deepEqual(m.shownKey('preset:global:a'), { key: 1, map: 'global' });
  // An own key on the same digit hides Everyone's: the person sees no key, and a pick goes to the own map.
  signIn('Ana', [stored('b', 'B')], [{ key: 1, preset: 'preset:user:b' }]);
  assert.deepEqual(m.shownKey('preset:global:a'), { key: 0, map: 'user' });
  // No key anywhere: a pick goes to the map of the preset's scope.
  assert.deepEqual(m.shownKey('preset:user:c'), { key: 0, map: 'user' });
});

test('a Guest export carries This browser’s Preset keys in browser.yaml', async () => {
  const m = await setup();
  m.saveLocalPreset({ name: 'B', items: [item] });
  const b = localIds(m).B;
  const { browserValues } = await import('../exportcalls.js');
  assert.deepEqual(browserValues().presetKeys, [{ key: 2, preset: `preset:local:${b}` }]);
});
