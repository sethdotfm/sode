// The Cell tab's Color for display cells: any color, Muted or Saturated (stored as solid), and No color for the kit look. Rules are
// cellcolor.js; the panel page and the editor square draw it the same way.
import { el } from './core.js';
import { colorPicker, segmented } from './formbits.js';
import { SHOW_KINDS } from './panelrules.js';
import { colorPatch } from './cellcolor.js';
import { isHex, toHex } from './hexcolor.js';

// patch(fields, join, kinds) changes the selected cells of those kinds.
export function createColorField({ ed, patch }) {
  const input = el('input', 'bl-input bl-w-md');
  input.id = 'ed-cell-color';
  input.spellcheck = false;
  input.autocomplete = 'off';
  input.placeholder = 'No color';
  input.setAttribute('aria-label', 'Cell color');
  const picker = colorPicker(input, { label: 'Pick a cell color', id: 'ed-cell-color-pick', ghost: true });
  const clear = el('button', 'bl-btn', 'No color');
  clear.type = 'button';
  clear.id = 'ed-cell-color-clear';
  const note = el('span', 'bl-hint sode__hint');
  note.setAttribute('role', 'status');
  const tone = segmented(
    'ed-cell-tone',
    'Color tone',
    [
      ['muted', 'Muted'],
      ['solid', 'Saturated'],
    ],
    (v) => send({ tone: v }),
    { full: true },
  );
  const row = el('div', 'sode-side__colorrow', input, picker.node, clear);
  const node = el('div', 'bl-field sode__field', Object.assign(el('label', null, 'Color'), { htmlFor: input.id }), row, tone.node, note);
  node.id = 'ed-cell-color-field';
  let toneNow = 'muted';

  // A new color goes on every selected cell with the tone shown; a new tone keeps each cell's own color.
  function send({ color, tone: t = toneNow }) {
    toneNow = t;
    tone.disable(ed.readOnly() || !toHex(input.value));
    patch((x) => colorPatch({ color: color ?? x.color ?? '', tone: t }), 'color', SHOW_KINDS);
  }

  input.addEventListener('input', () => {
    const t = input.value.trim();
    const bad = t !== '' && !toHex(t);
    input.classList.toggle('bl-input--invalid', bad);
    note.textContent = bad ? 'A color is hex, like #3a7bd5.' : '';
    if (!bad) send({ color: toHex(t) });
  });
  clear.addEventListener('click', () => {
    input.value = '';
    input.dispatchEvent(new Event('input'));
  });

  return {
    node,
    // cs: the selected cells. The field shows only when every one is a display cell; fresh: another selection.
    update(cs, fresh) {
      node.hidden = !cs.length || !cs.every((x) => SHOW_KINDS.includes(x.kind));
      if (node.hidden) return;
      const colors = new Set(cs.map((x) => (isHex(x.color) ? x.color.toLowerCase() : '')));
      const color = colors.size === 1 ? [...colors][0] : '';
      if (fresh || input !== document.activeElement) {
        input.value = color;
        input.classList.remove('bl-input--invalid');
        note.textContent = '';
      }
      input.placeholder = colors.size > 1 ? 'Several values' : 'No color';
      toneNow = cs.every((x) => x.tone === 'solid') ? 'solid' : 'muted';
      tone.set(toneNow);
      for (const n of [input, picker.button, clear]) n.disabled = ed.readOnly();
      tone.disable(ed.readOnly() || !color);
    },
  };
}
