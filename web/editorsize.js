// Columns and Rows steppers of the Panel tab. ed.setSize clamps and says what no longer fits (paneleditor.js).
import { el } from './core.js';
import { ROWS_MAX, COLS_MAX } from './gridmodel.js';

function stepper(ed, which, text, max) {
  const input = el('input', 'bl-input');
  input.id = `ed-${which}`;
  input.type = 'number';
  input.min = '1';
  input.max = String(max);
  input.inputMode = 'numeric';
  // The kit's number field: its drawn pair (number.js) and the arrow keys step it, and each step sends change.
  input.addEventListener('change', () => ed.setSize(which, input.value));
  const label = Object.assign(el('label', null, text[0].toUpperCase() + text.slice(1)), { htmlFor: input.id });
  return {
    node: el('div', 'sode-side__step', label, el('span', 'bl-number-wrap bl-w-sm sode-number', input)),
    update() {
      const ro = ed.readOnly();
      if (document.activeElement !== input) input.value = String(ed.grid()[which]);
      input.disabled = ro;
    },
  };
}

export function createSizeFields(ed) {
  const rows = stepper(ed, 'rows', 'rows', ROWS_MAX);
  const cols = stepper(ed, 'cols', 'columns', COLS_MAX);
  return { node: el('div', 'sode-side__steps', cols.node, rows.node), update: () => (cols.update(), rows.update()) };
}
