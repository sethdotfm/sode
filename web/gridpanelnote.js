// The chip and Clear button beside a Grid panel's Take button. The words come from pickNote
// (gridpanelphone.js); Clear does what Esc does (gridpanelkeys.js clearAction).
import { el, setTip } from './core.js';
import { chipParts } from './gridpanelphone.js';

const setText = (n, t, worded) => {
  const [shown, rest] = chipParts(t, document.documentElement.dataset.layout === 'phone', worded);
  if (n.firstChild.data !== shown) n.firstChild.data = shown;
  if (n.lastChild.textContent !== rest) n.lastChild.textContent = rest;
  setTip(n, rest && t);
  if (n.hidden === !!t) n.hidden = !t;
};

// host is the Levels box; before is the node they go in front of (the Take button). onClear runs on a press.
// worded: the host has room for a word on the phone too.
export function clearNote(host, before, onClear, worded = false) {
  const chip = el('span', 'sode-chip sode-chip--sm sode-gridpanel__chip', document.createTextNode(''), el('span', 'bl-sr-only'));
  const note = el('div', 'sode-gridpanel__note', chip);
  note.setAttribute('role', 'status');
  const clear = el('button', 'bl-btn sode-gridpanel__clear', 'Clear');
  clear.type = 'button';
  clear.id = 'panel-clear';
  clear.setAttribute('aria-keyshortcuts', 'Escape');
  setTip(clear, 'Esc. One route: right-click, Alt-click or Delete', 'end');
  clear.addEventListener('click', onClear);
  // A press keeps focus where it was, so the grid keeps its keys.
  clear.addEventListener('mousedown', (e) => e.preventDefault());
  host.insertBefore(note, before);
  host.insertBefore(clear, before);
  return {
    // n is pickNote's words; can is true when Clear has something to drop.
    paint(n, can) {
      setText(chip, n, worded);
      // Staged routes are orange on a panel page (docs/color-roles.md); picks stay neutral.
      chip.classList.toggle('sode-chip--staged', / staged$/.test(n));
      if (clear.disabled === can) clear.disabled = !can;
    },
    remove() {
      note.remove();
      clear.remove();
    },
  };
}
