import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';
import vm from 'node:vm';
import { PREFS, resolve, cachedProfile } from '../prefs.js';
import { accentFor, accentTokens, ACCENT_TOKENS } from '../accent.js';

const src = readFileSync(join(dirname(fileURLToPath(import.meta.url)), '..', 'prepaint.js'), 'utf8');

// The page's dataset (layout, flip present when on), with the values given to the kit's prefs.js as kit.theme
// (auto for system), kit.scale and kit.density.
function run({ own = {}, profile, global, session, tab, phoneMedia = false, only, style = {}, blPrefs = fakeKit() }) {
  const store = new Map(Object.entries({ 'sode-format': '2', ...own }));
  if (profile !== undefined) store.set('sode-profile-prefs', JSON.stringify(profile));
  if (global !== undefined) store.set('sode-browser-defaults', JSON.stringify(global));
  if (session) store.set('sode-session', 'tok');
  const dataset = {};
  const document = { documentElement: { dataset, style: { setProperty: (k, v) => (style[k] = v) } }, currentScript: { dataset: only ? { only } : {} } };
  const localStorage = { getItem: (k) => (store.has(k) ? store.get(k) : null) };
  const sessionStorage = { getItem: (k) => (k === 'sode-tab-session' && tab ? 'tok' : null) };
  vm.runInNewContext(src, { document, localStorage, sessionStorage, matchMedia: () => ({ matches: phoneMedia }), blPrefs });
  Object.defineProperty(dataset, 'kit', { value: blPrefs?.got });
  return dataset;
}

function fakeKit() {
  const got = {};
  return { got, set: (k, v) => (got[k] = v) };
}

const NAMES = ['theme', 'scale', 'density', 'layout', 'flip'];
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
              const got = name === 'flip' ? ('flip' in ds ? 'on' : 'off') : name === 'layout' ? ds.layout : fromKit;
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

test('prepaint with data-only=theme sets only the theme, scale and density', () => {
  const ds = run({ global: { theme: 'dark', scale: '130', density: '3', layout: 'phone', flip: true }, only: 'theme' });
  assert.deepEqual({ ...ds }, {});
  assert.deepEqual(ds.kit, { theme: 'dark', scale: '130', density: '3' });
});

test('prepaint sets the accent tokens brand.js keeps, on every page', () => {
  const tokens = accentTokens(accentFor('#5fb2e8'));
  for (const only of [undefined, 'theme']) {
    const style = {};
    run({ own: { 'sode-accent': JSON.stringify(tokens) }, only, style });
    assert.deepEqual(style, tokens);
  }
  assert.deepEqual(Object.keys(tokens), ACCENT_TOKENS);
  assert.ok(src.includes(ACCENT_TOKENS.map((k) => `'${k}'`).join(', ')), 'prepaint.js lists ACCENT_TOKENS');
});

test('prepaint sets no accent with no key or a bad one', () => {
  const bad = [undefined, 'junk', '{}', JSON.stringify({ '--bl-accent': 'red;x' }), JSON.stringify({ '--bl-bg': 'light-dark(#000000, #ffffff)' })];
  for (const v of bad) {
    const style = {};
    run({ own: v === undefined ? {} : { 'sode-accent': v }, style });
    assert.deepEqual(style, {}, v);
  }
});

// Sode sets nothing on <html> itself: the kit's prefs.js does, also on a page with data-only="theme".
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
      assert.equal(ds.theme, undefined, `${only} ${theme}`);
    }
  }
  assert.doesNotThrow(() => run({ own: { 'sode-theme': 'dark' }, blPrefs: null }), 'a page with no prefs.js');
});
