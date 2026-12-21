// The Cell tab's Color for display cells: any color, Muted or Solid, and No color for the kit look. Rules are
// cellcolor.js; the panel page and the editor square draw it the same way.
import { el, icon, setTip } from './core.js';
import { segmented } from './formbits.js';
import { SHOW_KINDS } from './panelrules.js';
import { CELL_COLOR, colorPatch } from './cellcolor.js';

const HEX = /^#?[0-9a-f]{6}$/i;
const hexOf = (v) => (HEX.test(v.trim()) ? `#${v.trim().replace(/^#/, '').toLowerCase()}` : '');

// patch(fields, join, kinds) changes the selected cells of those kinds.
export function createColorField({ ed, patch }) {
  const input = el('input', 'bl-input bl-w-md');
  input.id = 'ed-cell-color';
  input.spellcheck = false;
  input.autocomplete = 'off';
  input.placeholder = 'No color';
  input.setAttribute('aria-label', 'Cell color');
  // The native picker stays in layout (invisible) so it opens at the button, as the Level colors picker does.
  const pick = el('input', { type: 'color', class: 'sode__colorpick-under', tabIndex: -1, 'aria-hidden': 'true' });
  const pickBtn = el('button', 'bl-btn bl-btn--ghost bl-btn--icon', icon('palette'));
  pickBtn.type = 'button';
  pickBtn.id = 'ed-cell-color-pick';
  setTip(pickBtn, 'Pick a color');
  pickBtn.setAttribute('aria-label', 'Pick a cell color');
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
      ['solid', 'Solid'],
    ],
    (v) => send({ tone: v }),
    { full: true },
  );
  const row = el('div', 'sode-side__colorrow', input, el('span', 'sode__colorpick-wrap', pickBtn, pick), clear);
  const node = el('div', 'bl-field sode__field', Object.assign(el('label', null, 'Color'), { htmlFor: input.id }), row, tone.node, note);
  node.id = 'ed-cell-color-field';
  let toneNow = 'muted';

  // A new color goes on every selected cell with the tone shown; a new tone keeps each cell's own color.
  function send({ color, tone: t = toneNow }) {
    toneNow = t;
    tone.disable(ed.readOnly() || !hexOf(input.value));
    patch((x) => colorPatch({ color: color ?? x.color ?? '', tone: t }), 'color', SHOW_KINDS);
  }

  input.addEventListener('input', () => {
    const t = input.value.trim();
    const bad = t !== '' && !hexOf(t);
    input.classList.toggle('bl-input--invalid', bad);
    note.textContent = bad ? 'A color is hex, like #3a7bd5.' : '';
    if (!bad) send({ color: hexOf(t) });
  });
  pickBtn.addEventListener('click', () => {
    pick.value = hexOf(input.value) || '#808080';
    try {
      pick.showPicker();
    } catch {
      pick.click();
    }
  });
  pick.addEventListener('input', () => {
    input.value = pick.value;
    input.dispatchEvent(new Event('input'));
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
      const colors = new Set(cs.map((x) => (CELL_COLOR.test(x.color ?? '') ? x.color.toLowerCase() : '')));
      const color = colors.size === 1 ? [...colors][0] : '';
      if (fresh || input !== document.activeElement) {
        input.value = color;
        input.classList.remove('bl-input--invalid');
        note.textContent = '';
      }
      input.placeholder = colors.size > 1 ? 'Several values' : 'No color';
      toneNow = cs.every((x) => x.tone === 'solid') ? 'solid' : 'muted';
      tone.set(toneNow);
      for (const n of [input, pickBtn, clear]) n.disabled = ed.readOnly();
      tone.disable(ed.readOnly() || !color);
    },
  };
}
