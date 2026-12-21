import test from 'node:test';
import assert from 'node:assert/strict';

// A stub page whose <html> keeps its attributes, and a localStorage that records each write.
const attrs = new Set();
const node = () => new Proxy(function () {}, { get: (t, k) => (k === Symbol.toPrimitive ? () => '' : node()), apply: () => node(), set: () => true });
const root = new Proxy(
  {},
  {
    get: (t, k) => {
      if (k === 'toggleAttribute') return (name, on) => (on ? attrs.add(name) : attrs.delete(name));
      if (k === 'hasAttribute') return (name) => attrs.has(name);
      return node();
    },
    set: () => true,
  },
);
globalThis.document = new Proxy(node(), { get: (t, k) => (k === 'documentElement' ? root : node()) });
const store = new Map();
const writes = [];
globalThis.localStorage = {
  getItem: (k) => (store.has(k) ? store.get(k) : null),
  setItem: (k, v) => {
    writes.push(k);
    store.set(k, String(v));
  },
  removeItem: (k) => {
    writes.push(k);
    store.delete(k);
  },
};

test('the toggle writes only this browser, the explicit opposite, and the page attribute follows', async () => {
  const { toggleHideHistory, hideHistoryOn, emit } = await import('./all.mjs');
  // Everyone has it on. A toggle must turn it off, so it must not write '' (that follows Everyone).
  emit('helloCfg', { browserDefaults: { hideHistory: true } });
  assert.equal(hideHistoryOn(), true);
  assert.equal(attrs.has('data-sode-hide-history'), true);
  writes.length = 0;
  toggleHideHistory();
  assert.equal(hideHistoryOn(), false);
  assert.equal(store.get('sode-hide-history'), 'off');
  assert.equal(attrs.has('data-sode-hide-history'), false);
  assert.deepEqual(writes, ['sode-hide-history']);
  toggleHideHistory();
  assert.equal(store.get('sode-hide-history'), 'on');
  assert.equal(attrs.has('data-sode-hide-history'), true);
  assert.deepEqual(writes, ['sode-hide-history', 'sode-hide-history']);
});

test('the Palette row says what it does next and keeps one key', async () => {
  const { catalogue, rowByKey } = await import('../palettecatalogue.js');
  const row = (hideHistory) => rowByKey(catalogue({ page: 'main', who: {}, hideHistory }), 'action:hideHistory');
  assert.equal(row('off').label, 'Hide History');
  assert.equal(row('on').label, 'Show History');
  assert.equal(rowByKey(catalogue({ page: 'main', who: { phone: true }, hideHistory: 'off' }), 'action:hideHistory'), null);
});
