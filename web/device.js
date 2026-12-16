// cfg.browserDefaults is cached here for the next load.

import { el, on, emit } from './core.js';
import { PREFS, CACHE_KEY, PROFILE_CACHE_KEY, resolve, own, mine, cachedProfile } from './prefs.js';
import { readJSON, writeJSON, readStr, writeStr, readTab } from './store.js';

let globals = readJSON(CACHE_KEY);
// {user, prefs} of the signed-in user, cached until the profile arrives. Used only while a session token is kept
// (same keys as lock.js TOKEN_KEY / TAB_KEY).
const cached = cachedProfile(readJSON(PROFILE_CACHE_KEY), !!(readStr('sode-session') || readTab('sode-tab-session')));
let mineUser = cached.user;
let mineMap = cached.prefs;
const stored = (name) => readStr(PREFS[name].key);
const resolveAll = () => Object.fromEntries(Object.keys(PREFS).map((n) => [n, resolve(n, stored(n), mineMap, globals)]));
let applied = resolveAll();

export const pref = (name) => applied[name];
export const ownPref = (name) => own(name, stored(name));
export const globalPref = (name) => resolve(name, null, null, globals);
export const defaultPref = (name) => resolve(name, null, mineMap, globals);
export const myPref = (name) => mine(name, mineMap);

function setProfilePrefs(p) {
  const user = p?.name || '';
  mineUser = user;
  mineMap = user ? { ...p.prefs } : {};
  writeJSON(PROFILE_CACHE_KEY, user ? { user, prefs: mineMap } : null);
  applyPrefs();
}
on('profile', setProfilePrefs);
// Nobody or somebody else is in: drop the cached prefs; `profile` brings the right ones.
on('access', (a) => {
  if (mineUser && a.user !== mineUser) setProfilePrefs(null);
});

// '' or unknown goes back to Everyone's default.
export function setPref(name, v) {
  writeStr(PREFS[name].key, own(name, v) ? v : null);
  applyPrefs();
}

function setGlobals(d) {
  globals = d || null;
  writeJSON(CACHE_KEY, globals);
  applyPrefs();
}
on('helloCfg', (cfg) => setGlobals(cfg.browserDefaults));

// Theme, Scale and Density go to the kit's prefs.js (loaded before the modules), which puts them on <html> and
// crossfades a theme change. Sode's prefs win: the kit's own stored copy is only a copy. A held theme (holdTheme) wins
// over the theme pref.
const KIT_THEME = { system: 'auto', light: 'light', dark: 'dark' };
// The kit's own localStorage key (web/vendor/belay-ui/js/prefs.js).
const KIT_KEY = 'belay-ui-prefs';
let heldTheme = '';
// The kit drops the view transition it starts for a theme change. A skipped one (hidden tab, a change before the last
// one ran) then rejects with nobody to catch it. So mark its promises handled. Keep in step with kitSet() in prepaint.js.
function kitSet(kit, k, v) {
  const start = document.startViewTransition;
  if (start)
    document.startViewTransition = (cb) => {
      const t = start.call(document, cb);
      for (const p of [t.ready, t.finished, t.updateCallbackDone]) p?.catch(() => {});
      return t;
    };
  try {
    kit.set(k, v);
  } finally {
    if (start) delete document.startViewTransition;
  }
}
function applyKit() {
  const kit = globalThis.blPrefs;
  if (!kit) return;
  kitSet(kit, 'theme', KIT_THEME[heldTheme || applied.theme]);
  kitSet(kit, 'scale', applied.scale);
  kitSet(kit, 'density', applied.density);
  // The kit stores each value it is given, and has no way to apply one without that. A held theme belongs to this
  // page, not to the viewer. So the stored copy keeps the viewer's theme, and the next page paints it first.
  if (heldTheme) {
    const copy = readJSON(KIT_KEY);
    if (copy && typeof copy === 'object') writeJSON(KIT_KEY, { ...copy, theme: KIT_THEME[applied.theme] });
  }
}

// A page that shows something with its own theme (a panel that stores one) holds it: 'light' or 'dark'. Anything else
// lets go, and the theme pref applies again.
export function holdTheme(t) {
  heldTheme = t === 'light' || t === 'dark' ? t : '';
  applyKit();
}
export const themeHeld = () => heldTheme !== '';
// prepaint.js wrote them before first paint; this covers a page without it.
applyKit();

function applyPrefs() {
  const was = applied;
  applied = resolveAll();
  const changed = (n) => was[n] !== applied[n];
  const root = document.documentElement;
  if (changed('theme') || changed('scale') || changed('density')) applyKit();
  if (changed('flip')) {
    root.toggleAttribute('data-flip', applied.flip === 'on');
    emit('flip');
  }
  if (changed('clock')) {
    timeFmt = null;
    emit('namesChecked');
  }
  if (changed('clock') || changed('searchFilters') || changed('setStack') || changed('stackGap') || changed('nextMode')) emit('history');
  emit('prefs');
}

// 'locale' follows the browser language; pages cannot read the OS 12/24-hour switch.
export const clockPref = () => pref('clock');

export const flipped = () => pref('flip') === 'on';
export const setFlip = (on) => setPref('flip', on ? 'on' : 'off');

export const scrollTopPref = () => pref('scrollTop') === 'on';

// The next value of a pref with steps (Scale, Density), after the last the first. Writes a value, never '': '' would
// follow the defaults and can change nothing.
export function stepPref(name) {
  const steps = Object.keys(PREFS[name].values);
  setPref(name, steps[(steps.indexOf(pref(name)) + 1) % steps.length]);
}

let timeFmt = null;
function timeFormat() {
  if (timeFmt) return timeFmt;
  const pref = clockPref();
  const opts = { minute: '2-digit', second: '2-digit' };
  // hourCycle, not hour12: Chrome shows 24:05 for hour12: false.
  if (pref !== 'locale') opts.hourCycle = pref === '12' ? 'h12' : 'h23';
  // 3:04:05 PM but 03:04:05 / 15:04:05.
  const h12 = /h1[12]/.test(new Intl.DateTimeFormat([], { hour: 'numeric', ...opts }).resolvedOptions().hourCycle);
  timeFmt = new Intl.DateTimeFormat([], { hour: h12 ? 'numeric' : '2-digit', ...opts });
  return timeFmt;
}

const isoDate = (d) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
const dateOf = (d) => (d.toDateString() === new Date().toDateString() ? '' : isoDate(d));
export const fmtTime = (iso) => {
  const d = new Date(iso);
  return [dateOf(d), timeFormat().format(d)].filter(Boolean).join(' ');
};
export const fmtClock = (iso) => timeFormat().format(new Date(iso));
export const timeNodes = (iso) => {
  const d = new Date(iso);
  return [el('span', 'sode__date', `${isoDate(d)} `), timeFormat().format(d)];
};

export function isDark() {
  const t = document.documentElement.dataset.theme;
  return t ? t === 'dark' : matchMedia('(prefers-color-scheme: dark)').matches;
}
// The theme key (themekey.js) and the Palette's Theme row.
export const flipTheme = () => setPref('theme', isDark() ? 'light' : 'dark');
