import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';
import vm from 'node:vm';

const web = join(dirname(fileURLToPath(import.meta.url)), '..');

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
globalThis.localStorage = {
  getItem: (k) => (store.has(k) ? store.get(k) : null),
  setItem: (k, v) => store.set(k, String(v)),
  removeItem: (k) => store.delete(k),
};
// The kit's prefs.js as device.js sees it: only set() with a value that changes counts.
const kit = {};
const sets = [];
globalThis.blPrefs = {
  set: (k, v) => {
    if (kit[k] === v) return false;
    kit[k] = v;
    sets.push([k, v]);
    return true;
  },
};
// prepaint.js holds the bridge (sodeKit.apply) that device.js calls, as on every page.
globalThis.sessionStorage = { getItem: () => null };
globalThis.matchMedia = () => ({ matches: false });
vm.runInThisContext(readFileSync(join(web, 'prepaint.js'), 'utf8'));

test('scale and density resolve this browser, then Me, then Everyone, then the kit default', async () => {
  const { resolve } = await import('../prefs.js');
  assert.equal(resolve('scale', null, null, null), '100');
  assert.equal(resolve('density', null, null, null), '2');
  assert.equal(resolve('scale', null, null, { scale: '130' }), '130');
  assert.equal(resolve('density', null, { density: '3' }, { density: '1' }), '3');
  assert.equal(resolve('density', '1', { density: '3' }, { density: '2' }), '1');
  assert.equal(resolve('scale', '90', null, null), '100');
});

test('device.js gives the kit the resolved theme, scale and density, and a held theme wins', async () => {
  const { emit, stepPref, pref, setPref, holdTheme, themeHeld } = await import('./all.mjs');
  assert.deepEqual(kit, { theme: 'auto', scale: '100', density: '2' });
  emit('helloCfg', { browserDefaults: { theme: 'dark', scale: '130', density: '1' } });
  assert.deepEqual(kit, { theme: 'dark', scale: '130', density: '1' });
  emit('profile', { name: 'amy', prefs: { density: '3' } });
  assert.equal(kit.density, '3');
  setPref('theme', 'system');
  assert.equal(kit.theme, 'auto');
  holdTheme('light');
  assert.equal(themeHeld(), true);
  setPref('theme', 'dark');
  assert.equal(kit.theme, 'light', 'a held theme wins over the pref');
  holdTheme('auto');
  assert.equal(themeHeld(), false);
  assert.equal(kit.theme, 'dark');
  // Steps go round and write this browser, never '' (that would follow Me or Everyone).
  stepPref('scale');
  assert.equal(store.get('sode-scale'), '150');
  stepPref('scale');
  assert.equal(store.get('sode-scale'), '100');
  assert.equal(pref('scale'), '100');
  stepPref('density');
  assert.equal(store.get('sode-density'), '1');
  assert.equal(kit.scale, '100');
  assert.equal(kit.density, '1');
  emit('profile', null);
});

// Sode sets no root font size: the kit's prefs.js does, from the Scale pref.
test('no Sode CSS sets a font size on html or :root', () => {
  const hits = [];
  for (const f of readdirSync(web).filter((f) => f.endsWith('.css'))) {
    const css = readFileSync(join(web, f), 'utf8').replace(/\/\*[\s\S]*?\*\//g, '');
    for (const m of css.matchAll(/([^{}]+)\{([^{}]*)\}/g)) {
      const roots = m[1].split(',').filter((sel) => /^\s*(html|:root)(\[[^\]]*\]|:not\([^)]*\)|:has\([^)]*\))*\s*$/.test(sel));
      if (roots.length && /(^|;|\s)font(-size)?\s*:/.test(m[2])) hits.push(`${f}: ${m[1].trim()}`);
    }
  }
  assert.deepEqual(hits, []);
});

// Only the kit's prefs.js writes these on <html>, but for the theme that prepaint.js puts there before the first frame.
test('no Sode JS sets data-theme, data-density, data-scrollbars or a font size on <html>', () => {
  const bad =
    /(documentElement|\broot)\.(dataset\.(theme|density|scrollbars)\s*=|style\.fontSize\s*=)|(documentElement|\broot)\.setAttribute\('data-(theme|density|scrollbars)'/;
  const hits = [];
  for (const f of readdirSync(web).filter((f) => f.endsWith('.js'))) {
    readFileSync(join(web, f), 'utf8')
      .split('\n')
      .forEach((line, i) => bad.test(line) && !(f === 'prepaint.js' && /^\s*else root\.dataset\.theme = theme;$/.test(line)) && hits.push(`${f}:${i + 1}`));
  }
  assert.deepEqual(hits, []);
});
