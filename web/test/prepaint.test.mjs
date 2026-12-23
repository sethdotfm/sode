import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';
import vm from 'node:vm';
import { PREFS, resolve, cachedProfile } from '../prefs.js';

const src = readFileSync(join(dirname(fileURLToPath(import.meta.url)), '..', 'prepaint.js'), 'utf8');

// The page's dataset (layout, and flip and sodeHideHistory when on). Its kit field holds the values given to the kit's
// prefs.js: kit.theme (auto for system), kit.scale and kit.density.
function run({ own = {}, profile, global, session, tab, phoneMedia = false, only, style = {}, blPrefs = fakeKit() }) {
  const store = new Map(Object.entries({ 'sode-format': '2', ...own }));
  if (profile !== undefined) store.set('sode-profile-prefs', JSON.stringify(profile));
  if (global !== undefined) store.set('sode-browser-defaults', JSON.stringify(global));
  if (session) store.set('sode-session', 'tok');
  const dataset = {};
  const document = { documentElement: { dataset, style: { setProperty: (k, v) => (style[k] = v) } }, currentScript: { dataset: only ? { only } : {} } };
  const localStorage = { getItem: (k) => (store.has(k) ? store.get(k) : null), removeItem: (k) => store.delete(k) };
  const sessionStorage = { getItem: (k) => (k === 'sode-tab-session' && tab ? 'tok' : null) };
  vm.runInNewContext(src, { document, localStorage, sessionStorage, matchMedia: () => ({ matches: phoneMedia }), blPrefs });
  Object.defineProperty(dataset, 'kit', { value: blPrefs?.got });
  Object.defineProperty(dataset, 'store', { value: store });
  return dataset;
}

function fakeKit() {
  const got = {};
  return { got, set: (k, v) => (got[k] = v) };
}

const NAMES = ['theme', 'scale', 'density', 'layout', 'flip', 'hideHistory'];
// The on/off prefs that prepaint.js shows as a present attribute.
const ATTR = { flip: 'flip', hideHistory: 'sodeHideHistory' };
const junk = [undefined, 'nonsense', '', 7, null, {}, [], 'constructor'];
const valuesOf = (name) => [...Object.keys(PREFS[name].values), ...(PREFS[name].bool ? [true, false] : []), ...junk];
const sessions = [
  { session: false, tab: false },
  { session: true, tab: false },
  { session: false, tab: true },
];

for (const name of NAMES) {
  test(`prepaint agrees with resolve() for ${name}`, () => {
    const key = PREFS[name].key;
    const fails = [];
    let n = 0;
    for (const own of valuesOf(name)) {
      for (const prof of valuesOf(name)) {
        for (const glob of valuesOf(name)) {
          for (const { session, tab } of sessions) {
            for (const phoneMedia of name === 'layout' ? [false, true] : [false]) {
              const stored = typeof own === 'string' ? own : null;
              const profile = { user: 'amy', prefs: prof === undefined ? {} : { [name]: prof } };
              const global = glob === undefined ? {} : { [name]: glob };
              const ds = run({ own: stored === null ? {} : { [key]: stored }, profile, global, session, tab, phoneMedia });
              let want = resolve(name, stored, cachedProfile(profile, session || tab).prefs, global);
              if (name === 'layout' && want === 'auto') want = phoneMedia ? 'phone' : 'desktop';
              const fromKit = name === 'theme' ? (ds.kit.theme === 'auto' ? 'system' : ds.kit.theme) : ds.kit[name];
              const got = ATTR[name] ? (ATTR[name] in ds ? 'on' : 'off') : name === 'layout' ? ds.layout : fromKit;
              n++;
              if (got !== want) {
                const at = JSON.stringify({ own, prof, glob, session, tab, phoneMedia });
                fails.push(`${at}: prepaint ${got}, resolve ${want}`);
              }
            }
          }
        }
      }
    }
    assert.ok(n > 500, `only ${n} cases ran`);
    assert.deepEqual(fails.slice(0, 5), []);
  });
}

test('prepaint ignores a cached profile with no user or no prefs object', () => {
  const global = { theme: 'dark' };
  for (const profile of [{ user: '', prefs: { theme: 'light' } }, { user: 'amy', prefs: 'x' }, { prefs: { theme: 'light' } }, null, 'junk']) {
    assert.equal(run({ profile, global, session: true }).kit.theme, 'dark', JSON.stringify(profile));
  }
});

test('prepaint with data-only=theme sets the theme, scale, density and layout, and no other pref', () => {
  const ds = run({ global: { theme: 'dark', scale: '130', density: '3', layout: 'phone', flip: true, hideHistory: true }, only: 'theme' });
  assert.deepEqual({ ...ds }, { theme: 'dark', layout: 'phone', blLayout: 'phone' });
  assert.deepEqual(ds.kit, { theme: 'dark', scale: '130', density: '3' });
});

test('prepaint sets no accent and drops the kept accent of the removed page border color', () => {
  const kept = JSON.stringify({ '--bl-accent': 'light-dark(#0a6f9f, #5fb2e8)' });
  for (const only of [undefined, 'theme']) {
    const style = {};
    const ds = run({ own: { 'sode-accent': kept }, only, style });
    assert.deepEqual(style, {});
    assert.equal(ds.store.has('sode-accent'), false);
  }
});

test('prepaint drops sode-bookmarks, a removed key, on every page', () => {
  for (const only of [undefined, 'theme']) {
    const ds = run({ own: { 'sode-bookmarks': '[{"url":"https://example.com/","label":"Docs"}]', 'sode-palette-pins': '["page:log"]' }, only });
    assert.equal(ds.store.has('sode-bookmarks'), false);
    assert.equal(ds.store.has('sode-palette-pins'), true);
  }
});

// The kit's prefs.js sets them on <html>, also on a page with data-only="theme". Sode puts only the theme there first,
// since the kit changes it after the first frame.
test('prepaint gives the kit the theme, scale and density, on every page', () => {
  for (const only of [undefined, 'theme']) {
    for (const [theme, kit] of [
      ['dark', 'dark'],
      ['light', 'light'],
      ['system', 'auto'],
    ]) {
      const calls = [];
      const ds = run({ own: { 'sode-theme': theme, 'sode-scale': '115', 'sode-density': '1' }, only, blPrefs: { set: (...a) => calls.push(a) } });
      assert.deepEqual(calls, [
        ['theme', kit],
        ['scale', '115'],
        ['density', '1'],
      ]);
      assert.equal(ds.theme, kit === 'auto' ? undefined : kit, `${only} ${theme}`);
    }
  }
  assert.doesNotThrow(() => run({ own: { 'sode-theme': 'dark' }, blPrefs: null }), 'a page with no prefs.js');
});

// prepaint.js owns the one bridge to the kit's prefs.js; device.js calls it and has no copy of it.
test('prepaint keeps the one kit bridge, and device.js calls it', () => {
  const store = new Map([['sode-format', '2']]);
  const calls = [];
  const kit = {
    set: (k, v) => (calls.push([k, v]), store.set('belay-ui-prefs', JSON.stringify({ ...JSON.parse(store.get('belay-ui-prefs') || '{}'), [k]: v }))),
  };
  const ctx = {
    document: { documentElement: { dataset: {}, style: {} }, currentScript: { dataset: { only: 'theme' } } },
    localStorage: { getItem: (k) => (store.has(k) ? store.get(k) : null), setItem: (k, v) => store.set(k, v), removeItem: (k) => store.delete(k) },
    sessionStorage: { getItem: () => null },
    matchMedia: () => ({ matches: false }),
    blPrefs: kit,
  };
  ctx.globalThis = ctx;
  vm.runInNewContext(src, ctx);
  assert.equal(typeof ctx.sodeKit?.apply, 'function');
  calls.length = 0;
  ctx.sodeKit.apply({ theme: 'system', scale: '130', density: '1', held: 'dark' });
  assert.deepEqual(calls, [
    ['theme', 'dark'],
    ['scale', '130'],
    ['density', '1'],
  ]);
  // A held theme belongs to the page: the kit's stored copy keeps the viewer's theme.
  assert.equal(JSON.parse(store.get('belay-ui-prefs')).theme, 'auto');
  ctx.sodeKit.apply({ theme: 'light', scale: '100', density: '2', held: '' });
  assert.equal(JSON.parse(store.get('belay-ui-prefs')).theme, 'light');
  assert.doesNotThrow(() => ctx.sodeKit.apply({ theme: 'dark', scale: '100', density: '2', held: '' }));
  const device = readFileSync(join(dirname(fileURLToPath(import.meta.url)), '..', 'device.js'), 'utf8');
  assert.doesNotMatch(device, /startViewTransition|belay-ui-prefs|blPrefs/);
  assert.match(device, /sodeKit\??\.apply\(/);
});
