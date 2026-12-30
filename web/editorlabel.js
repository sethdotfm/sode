// The Label selector: Hide, Top, Middle or Bottom, for the text of cells with artwork. The Cell tab (editorart.js) and the
// smart menu's Artwork flyout (editorarttool.js) each make one. The rules are arttoolrules.js.
import { el } from './core.js';
import { btn } from './formbits.js';
import { LABEL_CHOICES } from './arttoolrules.js';

const WORDS = { hide: 'Hide', top: 'Top', middle: 'Middle', bottom: 'Bottom' };

export function createLabelPick(id, set) {
  const name = el('span', 'sode__field-label', 'Label');
  name.id = `${id}-name`;
  const group = el('div', { class: 'bl-btn-group', id, role: 'group', 'aria-labelledby': name.id });
  const buttons = LABEL_CHOICES.map((c) => {
    const b = btn('bl-btn--sm', WORDS[c], () => set(c));
    b.dataset.choice = `label:${c}`;
    return b;
  });
  group.append(...buttons);
  return {
    node: el('div', 'sode__field', name, group),
    // value is sharedLabel's answer. It is '' with no artwork, and then the selector is off and keeps its room.
    update(value, readOnly) {
      buttons.forEach((b, i) => {
        b.disabled = readOnly || !value;
        b.setAttribute('aria-pressed', String(LABEL_CHOICES[i] === value));
      });
    },
  };
}
