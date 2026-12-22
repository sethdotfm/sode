// The three Preset key maps (GLOSSARY.md, Preset key) and their saves. Everyone's is cfg.presetKeys (the `presetKeys`
// message, a Trusted user or an Administrator; the hello and the presets message carry it). Me is Profile.presetKeys
// (profileSave). This browser's is localStorage sode-preset-keys; presetstore.js keeps it in step with This browser's
// presets. presetkeymaps.js reads the maps, and the rules are in presetkeyrules.js. The bus event 'presetKeys' says that a map changed.

import { S, on, onMsg, emit, request } from './core.js';
import { profileName, saveProfile } from './profile.js';
import { allPresets, presetsIn } from './presetstore.js';
import { resolveKeys, refScope, stripKeys, withNewKey, keyOf } from './presetkeyrules.js';
import { LOCAL_KEYS, localKeys, globalKeys, keysIn, ownKeyScope, keyMapOf, refRules } from './presetkeymaps.js';
import { writeJSON } from './store.js';

export { localKeys, keysIn };

// The preset a reference names, or null.
export function presetOfRef(ref) {
  const r = refScope(ref);
  return (r && allPresets().find((p) => p.scope === r.scope && p.id === r.id)) || null;
}
// A reference resolves when its preset is there and in the person's Rights.
const { exists: existsRef, live: liveRef } = refRules(presetsIn);
export { liveRef };

const resolved = () => resolveKeys(keysIn(ownKeyScope()), globalKeys(), liveRef);

// The preset of each key, [0] for key 1, as { scope, id } or null. The person's own key wins, per key.
export const resolvedKeys = () => resolved().map((ref) => (ref ? refScope(ref) : null));

// The strip's chip of each key, [0] for key 1, or null (presetkeyrules.js stripKeys).
export const stripChips = () => stripKeys(keysIn(ownKeyScope()), globalKeys(), liveRef, existsRef);

// The key a new preset ref in scope gets: the lowest free key, as the save gives it (withNewKey), or 0 for none.
export function freeKey(scope, ref) {
  const map = keyMapOf(scope);
  return map ? keyOf(withNewKey(keysIn(map), resolved(), existsRef, ref), ref) : 0;
}

// The key on which the person sees ref, and the map that a Key field writes: { key, map }. key is 0 for none. map is
// '' when the person cannot give ref a key. The own map comes first, as the own key wins. Everyone's key counts only where no own
// key hides it; when one does, a pick goes to the own map. With no entry, a pick goes to the map of ref's scope.
export function shownKey(ref) {
  const map = keyMapOf(refScope(ref)?.scope);
  if (!map) return { key: 0, map: '' };
  const own = ownKeyScope();
  const mine = keyOf(keysIn(own), ref);
  if (mine) return { key: mine, map: own };
  const theirs = keyOf(globalKeys(), ref);
  if (theirs && resolved()[theirs - 1] === ref) return { key: theirs, map: 'global' };
  return { key: 0, map: theirs ? own : map };
}

// Saves a whole map. Answers { ok, err }. This browser's is written at once.
export function savePresetKeys(scope, list) {
  if (scope === 'local') {
    writeJSON(LOCAL_KEYS, list.length ? list : null);
    emit('presetKeys');
    return Promise.resolve({ ok: true });
  }
  if (scope === 'user') {
    if (!profileName()) return Promise.resolve({ ok: false, err: 'Sign in to save to Me.' });
    return saveProfile({ presetKeys: list });
  }
  return request('presetKeysResult', { t: 'presetKeys', presetKeys: list });
}

onMsg('presetKeys', (m) => {
  S.cfg = { ...S.cfg, presetKeys: Array.isArray(m.presetKeys) ? m.presetKeys : [] };
  emit('presetKeys');
});
for (const ev of ['presets', 'profile', 'helloData']) on(ev, () => emit('presetKeys'));
