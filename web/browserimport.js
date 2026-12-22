// The values are another browser's, so only known values pass.

import { PREFS } from './prefs.js';
import { cleanPins } from './pinrules.js';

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
