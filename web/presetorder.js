// The person's strip order (GLOSSARY.md, Presets strip order) and its saves. A signed-in user's is Profile.presetOrder
// (profileSave), so it follows the user. A Guest's is localStorage sode-preset-order. The rules are striporder.js
// (pure) and presetstriprules.js. The bus event 'presetOrder' says that the strip changed.

import { on, emit } from './core.js';
import { readJSON, writeJSON, STORAGE_FULL } from './store.js';
import { profile, profileName, saveProfile } from './profile.js';
import { myRights, onMyRights } from './editorrights.js';
import { allowed } from './rightsrules.js';
import { allPresets } from './presetstore.js';
import { presetRef } from './presetref.js';
import { cleanOrder, arrange, moveOn, addOn, renameRef } from './striporder.js';
import { stripSlots } from './presetstriprules.js';

const LOCAL = 'sode-preset-order';

export const refOf = (s) => presetRef(s.scope, s.id);
const refs = () => allPresets().map(refOf);
export const readOrder = () => cleanOrder(profileName() ? profile().presetOrder : readJSON(LOCAL, []));

// After a preset's own save, when only the order's save failed.
export const NO_PLACE = 'Its place on the Presets strip is not saved.';

// Saves the whole order, for the user or this browser. Answers { ok, err }.
function saveOrder(list) {
  if (!profileName()) {
    const ok = writeJSON(LOCAL, list.length ? list : null);
    emit('presetOrder');
    return Promise.resolve(ok ? { ok } : { ok, err: STORAGE_FULL });
  }
  // saveProfile holds the new copy at once, so the strip redraws now.
  const done = saveProfile({ presetOrder: list });
  emit('presetOrder');
  return done.then((r) => {
    if (!r.ok) emit('presetOrder');
    return r;
  });
}

// Every preset's ref, in the person's order.
export const stripOrder = () => arrange(refs(), readOrder());

// A preset counts on the strip only in the person's Rights.
const live = (ref) => {
  const s = allPresets().find((p) => refOf(p) === ref);
  return !!s && allowed(myRights(), 'presets', s.id);
};

// The strip's chips: [{ key, ref, preset }], at most nine.
export const stripChips = () => stripSlots(stripOrder(), live).map((c) => ({ ...c, preset: allPresets().find((p) => refOf(p) === c.ref) }));

// The key a preset has (1 to 9), or 0.
export const keyOfRef = (ref) => stripSlots(stripOrder(), live).find((c) => c.ref === ref)?.key || 0;

export const moveOnStrip = (from, to) => saveOrder(moveOn(refs(), readOrder(), from, to));
export const addToStrip = (ref) => saveOrder(addOn(refs(), readOrder(), ref));
// A move to another scope keeps the place; ref names the preset there now.
export const movedTo = (from, to) => saveOrder(renameRef(readOrder(), from, to));

for (const ev of ['presets', 'profile', 'helloData', 'access']) on(ev, () => emit('presetOrder'));
onMyRights(() => emit('presetOrder'));
