// The three Preset key maps (GLOSSARY.md, Preset key) as the page reads them, and the rule of a live reference. The
// one place for these reads: presetstore.js and presetkeystore.js both import it. It does not import presetstore.js,
// so refRules takes the preset lists (presetsIn) from its caller.

import { S } from './core.js';
import { readJSON, writeJSON } from './store.js';
import { profile, profileName } from './profile.js';
import { myRights } from './editorrights.js';
import { allowed } from './rightsrules.js';
import { cleanPresetKeys, refScope } from './presetkeyrules.js';

// This browser's map in localStorage.
export const LOCAL_KEYS = 'sode-preset-keys';

export const localKeys = () => cleanPresetKeys(readJSON(LOCAL_KEYS, []));
export const putLocalKeys = (list) => writeJSON(LOCAL_KEYS, list.length ? list : null);
export const userKeys = () => (profileName() ? cleanPresetKeys(profile().presetKeys) : []);
export const globalKeys = () => cleanPresetKeys(S.cfg?.presetKeys);
const MAPS = { local: localKeys, user: userKeys, global: globalKeys };
export const keysIn = (scope) => (MAPS[scope] || (() => []))();

// The person's own map: Me when signed in, else This browser.
export const ownKeyScope = () => (profileName() ? 'user' : 'local');

// The map that gives a key to a preset of scope, or '' for none. A signed-in person sees no This browser keys, so a
// This browser preset gets no key then.
export const keyMapOf = (scope) => (scope === 'local' && profileName() ? '' : scope);

// exists(ref): its preset is there. live(ref): it is there and in the person's Rights, so its key resolves.
export function refRules(presetsIn) {
  const exists = (ref) => {
    const r = refScope(ref);
    return !!r && presetsIn(r.scope).some((p) => p.id === r.id);
  };
  const live = (ref) => exists(ref) && allowed(myRights(), 'presets', refScope(ref).id);
  return { exists, live };
}
