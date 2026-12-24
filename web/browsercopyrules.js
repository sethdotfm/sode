// Pure (docs/agents/profiles.md).

import { PREFS } from './prefs.js';

// The prefs a profile holds: config.PrefValues, which TestPrefTable keeps in step with PREFS.
const ME_PREFS = Object.keys(PREFS);

// The lists in browserValues() that are not prefs. The copy takes filter sets and presets as rows, and leaves this
// browser's Palette pins where they are.
const NOT_PREFS = ['filterSets', 'presets', 'palettePins'];

// values: browserValues() from exportcalls.js. A pref with no Me counterpart is shown, not copied.
export function copyDoc(values, mePrefs = ME_PREFS) {
  const prefs = {};
  const browserOnly = [];
  for (const [name, value] of Object.entries(values)) {
    if (NOT_PREFS.includes(name)) continue;
    if (mePrefs.includes(name)) prefs[name] = value;
    else browserOnly.push({ name, value });
  }
  return { prefs, browserOnly, filterSets: values.filterSets || [], presets: values.presets || [] };
}

// The review sheet's rows, one for each filter set and preset, as This browser holds them. The copy stays in one Sode, so
// each reference and each filter set keeps its router and its numbers. A row keeps its id too.
export const copyRows = ({ filterSets, presets }) => [
  ...filterSets.map((s) => ({ kind: 'filter', name: s.name, id: s.id || '', f: { ...s.f }, choice: '', as: '' })),
  ...presets.map((p) => ({ kind: 'preset', name: p.name, id: p.id || '', items: p.items, choice: '', as: '' })),
];

const MOVED = new Set(['import', 'replace', 'both']);

// Skip and Use current did not reach Me, so this browser keeps them. filterSets come back as moves so an active set follows its new name.
export function toClear({ prefs, rows }, keep) {
  const out = { prefs: [], filterSets: [], presets: [] };
  if (keep) return out;
  for (const p of prefs) if (p.on) out.prefs.push(p.name);
  for (const r of rows) {
    if (!MOVED.has(r.choice)) continue;
    if (r.kind === 'filter') out.filterSets.push({ from: r.name, to: r.as || r.name });
    else out.presets.push(r.name);
  }
  return out;
}

export const moveText = (what, keep) => (keep ? `${what} copied to Me. This browser keeps them too.` : `${what} moved to Me.`);
