// The Key field of Save as preset (presetsave.js) and the preset editor (presets.js): which Preset key (GLOSSARY.md)
// opens the preset, or None. It shows the key the person sees and edits the map that holds it (presetkeystore.js
// shownKey). A new preset starts on the lowest free key, as the save gives it. A key that another preset of the same
// map has moves to this one, and the note names the preset that loses it. The save writes the preset first; apply()
// then writes the map, when the key is not the one the save gave. A signed-in person sees no This browser keys, so
// the field is off with None for a This browser preset.

import { el, sentence, whyTip } from './core.js';
import { keyLabel } from './keys.js';
import { showResult } from './plans.js';
import { PRESET_KEYS_MAX, keyHolder, setKey } from './presetkeyrules.js';
import { keysIn, freeKey, shownKey, presetOfRef, savePresetKeys } from './presetkeystore.js';
import { keyMapOf } from './presetkeymaps.js';

// A signed-in person sees Me keys and Everyone's, not This browser's.
const NO_LOCAL_KEY = 'You are signed in, so This browser presets have no key. Save for Me to give it a key.';

const same = (a, b) => a.length === b.length && a.every((k, i) => k.key === b[i].key && k.preset === b[i].preset);

export function keyField(id) {
  const sel = el('select', { class: 'bl-select', id });
  sel.append(new Option('None', '0'), ...Array.from({ length: PRESET_KEYS_MAX }, (_, i) => new Option(keyLabel(`alt+${i + 1}`), String(i + 1))));
  let map = 'local',
    ref = '',
    picked = false;
  sel.addEventListener('change', () => {
    picked = true;
  });
  return {
    sel,
    // ref in scope: a saved preset shows its key, a new one the lowest free key. keep: a key the person picked stays.
    load(scope, nextRef, { saved = false, keep = false } = {}) {
      ref = nextRef;
      const at = saved ? shownKey(ref) : { key: freeKey(scope, ref), map: keyMapOf(scope) };
      map = at.map;
      sel.disabled = !map;
      whyTip(sel, map ? '' : NO_LOCAL_KEY);
      if (!map) picked = false;
      if (keep && picked) return;
      picked = false;
      sel.value = String(at.key);
    },
    picked: () => picked,
    // The preset that loses the key, in words, or ''.
    note() {
      const k = +sel.value;
      const other = map ? presetOfRef(keyHolder(keysIn(map), k, ref)) : null;
      return other ? `${keyLabel(`alt+${k}`)} opens ${other.name} now. Save gives the key to this preset, and ${other.name} gets no key.` : '';
    },
    // After the preset's save has landed: the key the field shows goes to toRef. It goes in the map that shows its key
    // now, since a move can move it. Else it goes in the map of its scope.
    apply(toRef) {
      const to = shownKey(toRef).map;
      if (!to) return;
      const list = keysIn(to);
      const next = setKey(list, toRef, +sel.value);
      if (same(list, next)) return;
      savePresetKeys(to, next).then((r) => {
        if (!r.ok) showResult('error', 'Preset key not saved', sentence(r.err) || 'Not saved.');
      });
    },
  };
}
