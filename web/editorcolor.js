// The Cell tab's Color for display cells: any color, Muted or Saturated (the switch on, stored as solid), and No color for
// the kit look. Rules are cellcolor.js; the panel page and the editor square draw it the same way.
import { el, setTip } from './core.js';
import { colorPicker } from './formbits.js';
import { SHOW_KINDS } from './panelrules.js';
import { colorPatch } from './cellcolor.js';
import { isHeading } from './pagecells.js';
import { isHex, toHex } from './hexcolor.js';
import { statusWarning } from './statuscolor.js';

// patch(fields, join, kinds) changes the selected cells of those kinds.
export function createColorField({ ed, patch }) {
  const input = el('input', 'bl-input');
  input.id = 'ed-cell-color';
  input.spellcheck = false;
  input.autocomplete = 'off';
  input.placeholder = 'No color';
  input.setAttribute('aria-label', 'Cell color');
  const picker = colorPicker(input, { label: 'Pick a cell color', id: 'ed-cell-color-pick' });
  picker.node.classList.add('bl-w-md');
  const clear = el('button', 'bl-btn', 'No color');
  clear.type = 'button';
  clear.id = 'ed-cell-color-clear';
  const note = el('span', 'bl-hint bl-text-strong sode__hint sode__colornote');
  note.setAttribute('role', 'status');
  const tone = el('input', 'bl-switch__input');
  tone.type = 'checkbox';
  tone.id = 'ed-cell-tone';
  tone.setAttribute('role', 'switch');
  tone.addEventListener('change', () => send({ tone: tone.checked ? 'solid' : 'muted' }));
  const toneLabel = el('label', 'bl-check', tone, el('span', 'bl-check__label', 'Saturated'));
  setTip(toneLabel, 'Off: a light tint of the color. On: the color fills the cell.');
  const row = el('div', 'sode-side__colorrow', clear, toneLabel);
  const label = Object.assign(el('label', null, 'Color'), { htmlFor: input.id });
  // The row is outside the bl-field. The kit dims a field's label while a control in it is disabled, and the switch is
  // disabled until there is a color.
  const box = el('div', 'bl-field sode__field', label, picker.node, note);
  const node = el('div', 'sode__field', box, row);
  node.id = 'ed-cell-color-field';
  let toneNow = 'muted';

  // A new color goes on every selected cell with the tone shown; a new tone keeps each cell's own color.
  function send({ color, tone: t = toneNow }) {
    toneNow = t;
    tone.disabled = ed.readOnly() || !toHex(input.value);
    patch((x) => !isHeading(x) && colorPatch({ color: color ?? x.color ?? '', tone: t }), 'color', SHOW_KINDS);
  }

  input.addEventListener('input', () => {
    const t = input.value.trim();
    const bad = t !== '' && !toHex(t);
    input.classList.toggle('bl-input--invalid', bad);
    note.textContent = bad ? 'A color is hex, like #3a7bd5.' : statusWarning(toHex(t));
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
      const none = cs.every(isHeading);
      label.textContent = none ? 'Color, not for a heading' : 'Color';
      const off = ed.readOnly() || none;
      const colors = new Set((none ? [] : cs).map((x) => (isHex(x.color) ? x.color.toLowerCase() : '')));
      const color = colors.size === 1 ? [...colors][0] : '';
      if (fresh || input !== document.activeElement) {
        input.value = color;
        input.classList.remove('bl-input--invalid');
        note.textContent = statusWarning(color);
      }
      input.placeholder = colors.size > 1 ? 'Several values' : 'No color';
      toneNow = !none && cs.every((x) => x.tone === 'solid') ? 'solid' : 'muted';
      tone.checked = toneNow === 'solid';
      for (const n of [input, picker.button, clear]) n.disabled = off;
      tone.disabled = off || !color;
    },
  };
}
