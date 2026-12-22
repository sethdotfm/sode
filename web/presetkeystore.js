// The three Preset key maps (GLOSSARY.md, Preset key) and their saves. Everyone's is cfg.presetKeys (the `presetKeys`
// message, a Trusted user or an Administrator; the hello and the presets message carry it). Me is Profile.presetKeys
// (profileSave). This browser's is localStorage sode-preset-keys; presetstore.js keeps it in step with This browser's
// presets. Rules are in presetkeyrules.js. The bus event 'presetKeys' says that a map changed.

import { S, on, onMsg, emit, request } from './core.js';
import { readJSON, writeJSON } from './store.js';
import { profile, profileName, saveProfile } from './profile.js';
import { allPresets, LOCAL_KEYS } from './presetstore.js';
import { myRights } from './editorrights.js';
import { allowed } from './rightsrules.js';
import { cleanPresetKeys, resolveKeys, refScope } from './presetkeyrules.js';

export const localKeys = () => cleanPresetKeys(readJSON(LOCAL_KEYS, []));
export const userKeys = () => (profileName() ? cleanPresetKeys(profile().presetKeys) : []);
export const globalKeys = () => cleanPresetKeys(S.cfg?.presetKeys);
const MAPS = { local: localKeys, user: userKeys, global: globalKeys };
export const keysIn = (scope) => (MAPS[scope] || (() => []))();

// The person's own map: Me when signed in, else This browser.
export const ownKeyScope = () => (profileName() ? 'user' : 'local');

// A reference resolves when its preset is there and in the person's Rights.
export function liveRef(ref) {
  const r = refScope(ref);
  return !!r && allPresets().some((p) => p.scope === r.scope && p.id === r.id) && allowed(myRights(), 'presets', r.id);
}

// The preset of each key, [0] for key 1, as { scope, id } or null. The person's own key wins, per key.
export const resolvedKeys = () => resolveKeys(keysIn(ownKeyScope()), globalKeys(), liveRef).map((ref) => (ref ? refScope(ref) : null));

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
