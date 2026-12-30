// The Cell tab's Page picker: the panel's Pages by number and name, for the selected Go to Page cells. While Multiview is
// active, the selected Destination cells have it too, as Opens Page, which makes them pips. A warning shows when a target
// was deleted, is disabled or has no cells. Rules are targetChoices and targetWarning (panelnav.js).
import { el, showSlot } from './core.js';
import { opt } from './formbits.js';
import { targetChoices, targetWarning } from './panelnav.js';
import { multiviewOn } from './multiviewrules.js';
import { tone } from './tones.js';

const MIXED = 'mixed'; // no Page has this id: they are 8 hex digits

// patch(fields, join, kinds) changes the selected cells of those kinds.
export function createPageTarget({ ed, patch }) {
  let kind = '';
  const select = el('select', 'bl-select');
  select.id = 'ed-cell-page';
  const label = Object.assign(el('label', null, 'Page'), { htmlFor: 'ed-cell-page' });
  const warn = el('div', `${tone('warn', 'note')} sode-side__room`);
  warn.id = 'ed-cell-page-warn';
  const node = el('div', 'sode__field', label, el('span', 'bl-select-wrap', select), warn);
  select.addEventListener('change', () => patch({ page: select.value || undefined }, null, [kind]));

  // Two lines at most, the room that the note keeps: many cells with different faults give a count.
  function warningFor(cells, pages) {
    const texts = cells.map((c) => targetWarning(pages, c, ed.storedGrid().cells));
    if (new Set(texts).size === 1) return texts[0];
    return `${texts.filter(Boolean).length} of ${cells.length} cells open a deleted, disabled or empty Page.`;
  }

  return {
    node,
    // Destination cells keep Opens Page when other kinds are selected with them, as Levels does.
    update(selected) {
      const pips = multiviewOn(ed.fields()) ? selected.filter((c) => c.kind === 'destination') : [];
      const cells = pips.length ? pips : selected.every((c) => c.kind === 'goToPage') ? selected : [];
      node.hidden = !cells.length;
      if (node.hidden) return;
      kind = cells[0].kind;
      label.textContent = pips.length ? 'Opens Page' : 'Page';
      const pages = ed.pages();
      const choices = targetChoices(pages);
      const page = cells[0].page || '';
      const mixed = cells.some((c) => (c.page || '') !== page);
      const known = choices.some((x) => x.value && x.value === page);
      // What is there now stays chosen under its own line, so the cells do not change when you only look at them.
      const now = mixed
        ? [{ value: MIXED, text: 'Different Pages', disabled: true }]
        : page && !known
          ? [{ value: page, text: 'A deleted Page', disabled: true }]
          : [];
      select.replaceChildren(
        opt('', pips.length ? 'None' : 'Choose a Page'),
        ...[...now, ...choices].map((x) => Object.assign(opt(x.value, x.text), { disabled: x.disabled })),
      );
      select.value = mixed ? MIXED : page;
      select.disabled = ed.readOnly();
      const text = warningFor(cells, pages);
      warn.textContent = text;
      showSlot(warn, !!text);
    },
  };
}
