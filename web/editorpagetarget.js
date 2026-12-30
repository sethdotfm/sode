// The Cell tab's Page picker for a Go to Page cell: the panel's Pages by number and name. While Multiview is active, one
// Destination cell has it too, as Opens Page, which makes the cell a pip. A warning shows when the target was deleted, is disabled
// or has no cells. Rules are targetChoices and targetWarning (panelnav.js).
import { el, showSlot } from './core.js';
import { opt } from './formbits.js';
import { targetChoices, targetWarning } from './panelnav.js';
import { multiviewOn } from './multiviewrules.js';
import { tone } from './tones.js';

// patch(fields) changes the selected cell.
export function createPageTarget({ ed, patch }) {
  const select = el('select', 'bl-select');
  select.id = 'ed-cell-page';
  const label = Object.assign(el('label', null, 'Page'), { htmlFor: 'ed-cell-page' });
  const warn = el('div', `${tone('warn', 'note')} sode-side__room`);
  warn.id = 'ed-cell-page-warn';
  const node = el('div', 'sode__field', label, el('span', 'bl-select-wrap', select), warn);
  select.addEventListener('change', () => patch({ page: select.value || undefined }));

  return {
    node,
    // several: more than one cell is selected.
    update(c, several = false) {
      const pip = c.kind === 'destination' && !several && multiviewOn(ed.fields());
      node.hidden = c.kind !== 'goToPage' && !pip;
      if (node.hidden) return;
      label.textContent = pip ? 'Opens Page' : 'Page';
      const pages = ed.pages();
      const choices = targetChoices(pages);
      const known = choices.some((x) => x.value && x.value === c.page);
      // A deleted target stays chosen under its own line, so the cell does not change when you only look at it.
      const lost = c.page && !known ? [{ value: c.page, text: 'A deleted Page', disabled: true }] : [];
      select.replaceChildren(
        opt('', pip ? 'None' : 'Choose a Page'),
        ...[...lost, ...choices].map((x) => Object.assign(opt(x.value, x.text), { disabled: x.disabled })),
      );
      select.value = c.page || '';
      select.disabled = ed.readOnly();
      const text = targetWarning(pages, c, ed.storedGrid().cells);
      warn.textContent = text;
      showSlot(warn, !!text);
    },
  };
}
