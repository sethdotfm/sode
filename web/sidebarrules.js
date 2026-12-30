// What the panel editor's sidebar stores and says. Pure. Stored names are in docs/persisted-names.md.
import { fixedDestsOf, FIXED_MAX } from './panelrules.js';
import { CATEGORY_ICON } from './findrules.js';
import { levelsOn } from './routerlevels.js';

export { FIXED_MAX };

export const FONT_MIN = 50;
export const FONT_MAX = 200;
export const ART_MAX_BYTES = 2 << 20; // keep in step with panelArtBytes in internal/app/panelstore.go and docs/api.md
export const ART_TYPES = ['image/jpeg', 'image/png', 'image/gif', 'image/svg+xml'];

// Each panel setting's default. A value equal to it is dropped from the stored settings. The panel page
// reads a missing key as the default (panelmodel.js createState and panellook.js lookOf). askInstanceName is left out:
// the server sends a missing one as true, so it is stored as chosen.
const DEFAULTS = {
  titleBar: true,
  fontSize: 100,
  theme: 'auto',
  wake: false,
  fullscreen: false,
  landscape: false,
  mode: 'take',
  multi: true,
  guard: 'none',
  resultText: false,
  kiosk: false,
  wrapPages: true,
  multiview: false,
  updateNow: false,
};

export function setSetting(settings, key, value) {
  const out = { ...settings };
  const v = key === 'levels' ? levelSubset(value) : value;
  if (key === 'levels' ? !v : v === DEFAULTS[key]) delete out[key];
  else out[key] = v;
  return out;
}

// settings.levels is a UI level subset by router UID (routerlevels.js), where none chosen and every level both mean
// all. A plain list is the request form for the one router. Lists are sorted; empty ones go.
function levelSubset(value) {
  const sorted = (l) => (Array.isArray(l) && l.length ? [...l].sort((a, b) => a - b) : null);
  if (!value || Array.isArray(value)) return sorted(value);
  const out = {};
  for (const [router, l] of Object.entries(value)) if (sorted(l)) out[router] = sorted(l);
  return Object.keys(out).length ? out : null;
}

// Fixed destination (settings.fixedDests). The order is kept: the first one is what the Current Source cell reads.
// Entries are references: a kept one as stored, a new one on router. With none given it is {n}, which the server fills in while
// Sode has one router. Never a bare number.
const withFixed = (settings, list, router) => {
  const out = { ...settings };
  const kept = Array.isArray(settings?.fixedDests) ? settings.fixedDests : [];
  const ref = (n) => kept.find((x) => x && typeof x === 'object' && x.n === n) || { ...(router && { router }), n };
  if (list.length) out.fixedDests = list.map(ref);
  else delete out.fixedDests;
  return out;
};
export function addFixed(settings, n, router = '') {
  const list = fixedDestsOf({ settings });
  return list.includes(n) || list.length >= FIXED_MAX ? settings : withFixed(settings, [...list, n], router);
}
export const dropFixed = (settings, n) =>
  withFixed(
    settings,
    fixedDestsOf({ settings }).filter((x) => x !== n),
  );

// The Mode of a panel: one choice that writes settings.mode and, on a Buttons panel, settings.guard. A Grid panel has
// no guard and has the take confirm, so it keeps a stored guard as it is. The hints have one line of the sidebar.
const INSTANT = { id: 'instant', label: 'Instant', hint: 'A press sends the route at once.', set: { mode: 'instant', guard: 'none' } };
const TAKE = { id: 'take', label: 'Take', hint: 'A press stages the route. Take sends it.', set: { mode: 'take', guard: 'none' } };
const BUTTONS_MODES = [
  INSTANT,
  TAKE,
  { id: 'hold', label: 'Hold to Take', hint: 'A press stages the route. Hold Take to send it.', set: { mode: 'take', guard: 'hold' } },
  { id: 'double', label: 'Press Take twice', hint: 'A press stages the route. The second Take sends it.', set: { mode: 'take', guard: 'double' } },
];
const GRID_MODES = [
  { ...INSTANT, set: { mode: 'instant' } },
  { ...TAKE, set: { mode: 'takeOnly' } },
  { id: 'confirm', label: 'Take + Confirm', hint: 'A press stages the route. Take opens the Confirm.', set: { mode: 'take' } },
];
export const modeChoices = (grid) => (grid ? GRID_MODES : BUTTONS_MODES);
export const INSTANT_WORD = INSTANT.label;

// The choice that a stored panel shows. It reads the settings as the panel page does (panelmodel.js createState).
export function modeOf(settings, grid) {
  const { mode, guard } = settings || {};
  if (mode === 'instant') return 'instant';
  if (grid) return mode === 'takeOnly' ? 'take' : 'confirm';
  return guard === 'hold' || guard === 'double' ? guard : 'take';
}

export const setMode = (settings, id, grid) =>
  Object.entries(modeChoices(grid).find((c) => c.id === id).set).reduce((s, [key, v]) => setSetting(s, key, v), settings);

// A panel's Text size: the stored settings.fontSize, in percent, and its word. panels.css and gridpanel.css draw it.
export const TEXT_SIZES = [
  ['80', 'Small'],
  ['100', 'Medium'],
  ['130', 'Large'],
];

// step is the Text size to show as picked, '' for another stored number, which custom then says in words.
export function textSizeOf(fontSize) {
  const n = Number.isFinite(fontSize) ? fontSize : DEFAULTS.fontSize;
  const step = TEXT_SIZES.find(([v]) => Number(v) === n)?.[0] || '';
  return { step, custom: step ? '' : `Custom size, ${n}%` };
}

export function fontPercent(text) {
  const t = String(text).trim();
  if (!/^\d+$/.test(t)) return { error: `Use a whole number from ${FONT_MIN} to ${FONT_MAX}.` };
  const value = Number(t);
  return value < FONT_MIN || value > FONT_MAX ? { error: `Use a whole number from ${FONT_MIN} to ${FONT_MAX}.` } : { value };
}

export function artProblem(file) {
  if (!ART_TYPES.includes(file.type)) return 'Artwork is a JPEG, PNG, GIF or SVG image.';
  if (file.size > ART_MAX_BYTES) return 'Artwork is at most 2 MB.';
  return '';
}

// A cell's levels field is a subset of the panel's. Every level, or none chosen, removes the field.
export function levelsPatch(all, chosen) {
  const pick = all.filter((l) => chosen.includes(l));
  return !pick.length || pick.length === all.length ? undefined : pick;
}

// A level box shows what the panel or cell does: no stored subset means every level, so every box is ticked.
export function levelsShown(all, stored) {
  const pick = Array.isArray(stored) ? all.filter((l) => stored.includes(l)) : [];
  return pick.length ? pick : all;
}

// The patch after a tick or untick of one level. The boxes refuse an untick of the last one (levelLocked), as
// nothing ticked would store the same as every level.
export function levelsToggle(all, stored, level, on) {
  const now = levelsShown(all, stored);
  return levelsPatch(all, on ? [...now, level] : now.filter((x) => x !== level));
}

export const levelLocked = (all, stored, level) => {
  const now = levelsShown(all, stored);
  return now.length === 1 && now[0] === level;
};

// Cell kind icons first, then Result and action icons, then pictures.
const MORE_ICONS = [
  'check',
  'equal',
  'x',
  'search',
  'redo-2',
  'refresh-cw',
  'rotate-ccw',
  'arrow-left-right',
  'arrow-up-down',
  'arrow-up',
  'arrow-down',
  'arrow-left',
  'arrow-right',
  'plus',
  'minus',
  'combine',
  'split',
  'hand',
  'pointer',
  'video',
  'tv',
  'monitor',
  'camera',
  'clapperboard',
  'film',
  'projector',
  'cast',
  'mic',
  'headphones',
  'volume-2',
  'speaker',
  'radio',
  'music',
  'play',
  'pause',
  'square',
  'circle',
  'star',
  'flag',
  'bell',
  'power',
  'lock',
  'shield-check',
  'triangle-alert',
  'wifi',
  'cable',
  'globe',
  'layers-3',
  'layout-grid',
  'users',
  'user',
  'house',
  'sun',
  'moon',
  'clock',
  'image',
];
export const ART_ICONS = [...new Set([...Object.values(CATEGORY_ICON), ...MORE_ICONS])];

const amount = (list) => (!Array.isArray(list) ? 'All' : list.length ? String(list.length) : 'None');
// One router's sources or destinations. on: the routers where every item is allowed (rightsrules.js).
const amountOn = (list, on = [], uid) => {
  if (!Array.isArray(list) && !on.length) return 'All';
  return on.includes(uid) ? 'All' : amount((list || []).filter((x) => !x?.router || !uid || x.router === uid));
};

// The Rights table of a client: one [name, value] row per list, then Visibility. No Rights means everything.
// routers: [{uid, prefix}]. With two or more, a row says each router's own limit ("A: 10, B: All").
export function rightsRows(rights, routers = []) {
  const r = rights || {};
  const each = (text) => {
    if (routers.length < 2) return text(routers[0]?.uid);
    const by = routers.map((x) => text(x.uid));
    for (const same of ['All', 'None']) if (by.every((t) => t === same)) return same;
    return by.map((t, i) => `${routers[i].prefix}: ${t}`).join(', ');
  };
  return [
    ['Sources', each((uid) => amountOn(r.sources, r.allSourcesOn, uid))],
    ['Destinations', each((uid) => amountOn(r.dsts, r.allDstsOn, uid))],
    ['Levels', each((uid) => amount(levelsOn(r.levels, uid)))],
    ['Presets', amount(r.presets)],
    ['Visibility', r.visibility === 'hidden' ? 'Hidden' : 'Read-only'],
  ];
}

// The words of a search or of a list of search words, in lower case.
export const wordsOf = (text) =>
  String(text || '')
    .toLowerCase()
    .split(/[\s-]+/)
    .filter(Boolean);

// The search of the Icon library: names that contain every typed word, in the order given. The vendored icons have
// more words (iconwords.js).
export const artFilter = (names, text) => {
  const words = wordsOf(text);
  return names.filter((n) => words.every((w) => n.includes(w)));
};
