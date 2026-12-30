// Cut, Copy, Paste and Delete for the mouse, in a row under the smart menu's list (editormenu.js foot). Each button runs the
// command of its key, and the status line says the same words.
// The row is a panel, or the page would show through a button that is off.
import { el, icon } from './core.js';
import { keyLabel, ariaKeys } from './keys.js';

const BUTTONS = [
  ['cut', 'Cut', 'scissors', 'mod+x'],
  ['copy', 'Copy', 'copy', 'mod+c'],
  ['paste', 'Paste', 'clipboard-paste', 'mod+v'],
  ['delete', 'Delete', 'trash-2', 'delete'],
];

// run(name) runs one command. paint(cells) turns off what needs a selected cell. Paste stays on, since the page cannot
// know what the clipboard has. The buttons are made one time, so a change of the selection keeps them in place.
export function createClipRow(run) {
  const needCells = [];
  const node = el(
    'div',
    { class: 'bl-panel sode-ed__clip', role: 'group', 'aria-label': 'Selected cells' },
    ...BUTTONS.map(([name, word, id, keys]) => {
      const b = el('button', { class: 'bl-btn bl-btn--sm', type: 'button', 'data-clip': name, 'aria-keyshortcuts': ariaKeys(keys) });
      b.append(icon(id), word, el('kbd', { 'aria-hidden': 'true' }, keyLabel(keys)));
      b.addEventListener('click', () => run(name));
      if (name !== 'paste') needCells.push(b);
      return b;
    }),
  );
  return { node, paint: (cells) => needCells.forEach((b) => (b.disabled = !cells)) };
}
