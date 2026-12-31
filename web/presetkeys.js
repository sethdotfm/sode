// Page-level keys of the Presets strip. Alt+1-9 (Option on a Mac) open the preset on that Preset key, by position. With Shift
// they fill the boxes from it. Ctrl/Cmd+G opens the Presets dialog. Windows/Linux bare-Alt cancel.

import { S, emit } from './core.js';
import { chord, modChord, mac } from './keys.js';
import { presetShown } from './presets.js';
import { altDigit } from './presetstriprules.js';
import { chipAt, openKey } from './presetstrip.js';
import { MODAL_OPEN } from './modal.js';

// Modal, Settings, setup wizard, lock screen, phone sheet or pick bar (html[data-sode-pick]) over the page. The Grid
// popup is the kit's backdrop too, but presets work over it.
const blocked = () =>
  document.documentElement.dataset.view === 'settings' ||
  document.documentElement.hasAttribute('data-sode-setup') ||
  'sodePick' in document.documentElement.dataset ||
  !!document.querySelector(`${MODAL_OPEN}:not(#grid-pop), #m-sheet:not([hidden])`);

const usable = () => S.cfg && presetShown();

document.addEventListener('keydown', (e) => {
  if (e.repeat || e.defaultPrevented || !usable()) return;
  const c = chord(e);
  const k = altDigit(c, { isMac: mac, filled: (n) => !blocked() && !!chipAt(n) });
  if (k) {
    // Windows and Linux: Alt+1-9 must not reach the browser (Firefox switches tabs), even on an empty key or while
    // blocked. A Mac lets Option+digit type its character unless the key opens a preset.
    if (k.prevent) e.preventDefault();
    if (!blocked()) openKey(k.key, k.fill);
  } else if (modChord(e) === 'mod+g') {
    e.preventDefault();
    if (!blocked()) emit('presetsOpen');
  }
});

// Windows/Linux: a bare Alt release focuses the browser menu bar; swallowed while the strip shows.
document.addEventListener(
  'keyup',
  (e) => {
    if (!mac && e.key === 'Alt' && presetShown()) e.preventDefault();
  },
  true,
);
