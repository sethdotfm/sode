// Writes a file's values to this browser; pure parts are in browserimport.js.

import { browserPins, browserPrefs, mergeByName } from './browserimport.js';
import { setPref } from './device.js';
import { localSets, normFilter, putLocalSets } from './filterstore.js';
import { localPresets, putLocalPresets, storedPreset } from './presetstore.js';
import { putLocalPins } from './pinstore.js';

// Resolves the lists that the storage of this browser did not take (store.js), as ['presets'].
export async function applyBrowser(values, replace) {
  const lost = [];
  const prefs = Object.entries(browserPrefs(values)).map(([name, v]) => setPref(name, v));
  if (prefs.includes(false)) lost.push('preferences');
  const list = (x) => [].concat(x || []).filter((s) => s?.name);
  const sets = list(values?.filterSets).map((s) => ({ scope: 'local', name: String(s.name), f: normFilter(s.f) }));
  if (!putLocalSets(mergeByName(localSets(), sets, replace))) lost.push('filter sets');
  const presets = list(values?.presets).map((s) => ({ scope: 'local', ...storedPreset(s) }));
  if (!putLocalPresets(mergeByName(localPresets(), presets, replace))) lost.push('presets');
  const pins = browserPins(values, replace);
  if (pins && !(await putLocalPins(pins)).ok) lost.push('Palette pins');
  return lost;
}
