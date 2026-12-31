// cfg.browserDefaults is cached here for the next load.

import { el, on, emit } from './core.js';
import { PREFS, CACHE_KEY, PROFILE_CACHE_KEY, resolve, own, mine, cachedProfile } from './prefs.js';
import { readJSON, writeJSON, readStr, writeStr, readTab } from './store.js';
import './rolecolors.js';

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
// false: the storage did not take it (store.js).
export function setPref(name, v) {
  const ok = writeStr(PREFS[name].key, own(name, v) ? v : null);
  applyPrefs();
  return ok;
}

function setGlobals(d) {
  globals = d || null;
  writeJSON(CACHE_KEY, globals);
  applyPrefs();
}
on('helloCfg', (cfg) => setGlobals(cfg.browserDefaults));

// Theme, Scale and Density go to the kit through prepaint.js (sodeKit.apply), the one bridge to its prefs.js. A held
// theme (holdTheme) wins over the theme pref.
let heldTheme = '';
const applyKit = () => globalThis.sodeKit?.apply({ theme: applied.theme, scale: applied.scale, density: applied.density, held: heldTheme });

// A page that shows something with its own theme (a panel that stores one) holds it: 'light' or 'dark'. Anything else
// lets go, and the theme pref applies again.
export function holdTheme(t) {
  heldTheme = t === 'light' || t === 'dark' ? t : '';
  applyKit();
}
export const themeHeld = () => heldTheme !== '';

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
  if (changed('hideHistory')) root.toggleAttribute('data-sode-hide-history', applied.hideHistory === 'on');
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

// Desktop main page only: desktop.css hides History under html[data-layout="desktop"][data-sode-hide-history].
export const hideHistoryOn = () => pref('hideHistory') === 'on';
// Writes the opposite, never '': with Everyone on, '' would follow Everyone and change nothing.
export const toggleHideHistory = () => setPref('hideHistory', hideHistoryOn() ? 'off' : 'on');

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
// With the date always, for a list that a person picks a day from.
export const fmtDateTime = (iso) => `${isoDate(new Date(iso))} ${timeFormat().format(new Date(iso))}`;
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
