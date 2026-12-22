// The Key field of Save as preset (presetsave.js) and the preset editor (presets.js): which Preset key (GLOSSARY.md)
// opens the preset, or None. A new preset starts on the lowest free key, as the save gives it. A key that another
// preset of the same map has moves to this one, and the note names the preset that loses it. The save writes the
// preset first; apply() then writes the map, when the key is not the one the save gave.

import { el, sentence } from './core.js';
import { keyLabel } from './keys.js';
import { showResult } from './plans.js';
import { PRESET_KEYS_MAX, keyOf, keyHolder, setKey } from './presetkeyrules.js';
import { keysIn, freeKey, presetOfRef, savePresetKeys } from './presetkeystore.js';

const same = (a, b) => a.length === b.length && a.every((k, i) => k.key === b[i].key && k.preset === b[i].preset);

export function keyField(id) {
  const sel = el('select', { class: 'bl-select', id });
  sel.append(new Option('None', '0'), ...Array.from({ length: PRESET_KEYS_MAX }, (_, i) => new Option(keyLabel(`alt+${i + 1}`), String(i + 1))));
  let scope = 'local',
    ref = '',
    picked = false;
  sel.addEventListener('change', () => {
    picked = true;
  });
  return {
    sel,
    // ref in scope: a saved preset shows its key, a new one the lowest free key. keep: a key the person picked stays.
    load(nextScope, nextRef, { saved = false, keep = false } = {}) {
      scope = nextScope;
      ref = nextRef;
      if (keep && picked) return;
      picked = false;
      sel.value = String(saved ? keyOf(keysIn(scope), ref) : freeKey(scope, ref));
    },
    picked: () => picked,
    // The preset that loses the key, in words, or ''.
    note() {
      const k = +sel.value;
      const other = presetOfRef(keyHolder(keysIn(scope), k, ref));
      return other ? `${keyLabel(`alt+${k}`)} opens ${other.name} now. Save gives the key to this preset, and ${other.name} gets no key.` : '';
    },
    // After the preset's save has landed: the key the field shows goes into the map of toScope, for toRef.
    apply(toScope, toRef) {
      const list = keysIn(toScope);
      const next = setKey(list, toRef, +sel.value);
      if (same(list, next)) return;
      savePresetKeys(toScope, next).then((r) => {
        if (!r.ok) showResult('error', 'Preset key not saved', sentence(r.err) || 'Not saved.');
      });
    },
  };
}
