// The values are another browser's, so only known values pass.

import { PREFS } from './prefs.js';
import { cleanPins } from './pinrules.js';
import { cleanPresetKeys } from './presetkeyrules.js';

export function browserPrefs(file) {
  const out = {};
  for (const [name, p] of Object.entries(PREFS)) {
    const v = file?.[name];
    if (typeof v === 'string' && Object.hasOwn(p.values, v)) out[name] = v;
  }
  return out;
}

// Names match without regard to case.
export function mergeByName(local, file, replace) {
  if (replace) return file;
  const key = (x) => String(x.name).trim().toLowerCase();
  const out = local.map((x) => file.find((f) => key(f) === key(x)) || x);
  return out.concat(file.filter((f) => !local.some((x) => key(x) === key(f))));
}

// This browser's Palette pins are one list in the person's own order, written whole. null: keep this browser's list.
// Add import keeps it when the file's is empty; Replace import empties it. The pin rules drop an entry they refuse.
export function browserPins(file, replace) {
  if (!Array.isArray(file?.palettePins)) return null;
  const list = cleanPins(file.palettePins);
  return list.length || replace ? list : null;
}

// This browser's Preset keys. null: keep this browser's map. Replace import takes the file's map. Add import puts a
// file key in where it is free here: no entry, or one on a preset that is not here (exists(ref) false). A preset that
// has a key here keeps it.
export function browserPresetKeys(file, replace, now, exists) {
  if (!Array.isArray(file?.presetKeys)) return null;
  const list = cleanPresetKeys(file.presetKeys);
  if (replace) return list;
  const out = [...now];
  for (const k of list) {
    if (out.some((x) => x.preset === k.preset)) continue;
    const at = out.findIndex((x) => x.key === k.key);
    if (at < 0) out.push(k);
    else if (!exists(out[at].preset)) out[at] = k;
  }
  return out.sort((a, b) => a.key - b.key);
}
