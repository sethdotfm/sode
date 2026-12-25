import test from 'node:test';
import assert from 'node:assert/strict';

// A save for This browser says if it landed. Storage can be full, or the browser can block it.

const node = () => new Proxy(function () {}, { get: (t, k) => (k === Symbol.toPrimitive ? () => '' : node()), apply: () => node(), set: () => true });
globalThis.document = node();
const store = new Map();
let full = false;
const write = (fn) => {
  if (full) throw new Error('QuotaExceededError');
  fn();
};
globalThis.localStorage = {
  getItem: (k) => store.get(k) ?? null,
  setItem: (k, v) => write(() => store.set(k, String(v))),
  removeItem: (k) => write(() => store.delete(k)),
};

const m = await import('./all.mjs');
const { scopeWriter } = await import('../globalsave.js');
const { savePins } = await import('../pinstore.js');
const { addToStrip } = await import('../presetorder.js');
m.S.cfg = { filterSets: [], presets: [] };

const show = { id: 'p1', name: 'Show', items: [{ src: 1, dsts: [2], levels: [1] }] };
const whileFull = (fn) => {
  full = true;
  try {
    return fn();
  } finally {
    full = false;
  }
};

test('a preset save for This browser answers false when the storage cannot write', () => {
  assert.equal(
    whileFull(() => m.saveLocalPreset(show)),
    false,
  );
  assert.deepEqual(m.localPresets(), []);
  assert.equal(m.saveLocalPreset(show), true);
  assert.equal(
    whileFull(() => m.deleteLocalPreset('Show')),
    false,
  );
  assert.equal(m.localPresets().length, 1);
  assert.equal(m.deleteLocalPreset('Show'), true);
});

test('a filter set that the storage cannot take is not the active set', () => {
  m.setFilter({ src: 'cam' });
  assert.equal(
    whileFull(() => m.saveLocalSet('Cams')),
    '',
  );
  assert.equal(m.activeSet(), null);
  const id = m.saveLocalSet('Cams');
  assert.equal(m.activeSet().id, id);
  assert.equal(
    whileFull(() => m.deleteLocalSet(id)),
    false,
  );
  assert.equal(m.activeSet().id, id);
});

test('Palette pins and the strip order say so too', async () => {
  const pins = await whileFull(() => savePins(['page:log']));
  assert.equal(pins.ok, false);
  assert.match(pins.err, /full or blocked/);
  assert.equal((await whileFull(() => addToStrip('preset:local:p1'))).ok, false);
});

test('a remove for This browser that did not land does not run done', () => {
  const notes = [];
  const w = scopeWriter({ dropLocal: () => false, same: () => false, key: 'x', listOf: () => [], setNote: (...a) => notes.push(a) });
  w.removeIn('local', 'Show', () => assert.fail('done ran'));
  assert.equal(notes.length, 1);
  assert.equal(notes[0][1], true);
});

test('an import tells which lists this browser did not take', async () => {
  const { applyBrowser } = await import('../browserapply.js');
  const file = { theme: 'light', presets: [show], filterSets: [{ name: 'New', f: { src: 'cam' } }], palettePins: ['page:log'] };
  full = true;
  let lost;
  try {
    lost = await applyBrowser(file, false);
  } finally {
    full = false;
  }
  assert.deepEqual(lost, ['preferences', 'filter sets', 'presets', 'Palette pins']);
  assert.deepEqual(await applyBrowser(file, false), []);
});
