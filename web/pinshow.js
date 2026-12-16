// The Show PIN eye inside every PIN box. Imports only core.js.
import { el, icon, setTip } from './core.js';

function paint(input, b) {
  const shown = input.type === 'text';
  b.replaceChildren(icon(shown ? 'eye-off' : 'eye'));
  const label = shown ? 'Hide PIN' : 'Show PIN';
  setTip(b, label, 'end');
  b.setAttribute('aria-label', label);
  b.setAttribute('aria-pressed', String(shown));
}

// Gives the box that holds input and its eye; put it where the input went.
export function pinShow(input) {
  const b = el('button', 'bl-btn bl-btn--ghost bl-btn--icon bl-btn--sm sode__pinshow-btn');
  b.type = 'button'; // in a form, a plain button submits it
  paint(input, b);
  // mousedown keeps the focus in the box, so typing goes on.
  b.addEventListener('mousedown', (e) => e.preventDefault());
  b.addEventListener('click', () => {
    input.type = input.type === 'text' ? 'password' : 'text';
    paint(input, b);
  });
  return el('span', 'sode__pinshow', input, b);
}

// A PIN box that closes or clears hides its PIN again, so the next person does not see it.
export function hidePin(input) {
  input.type = 'password';
  const b = input.parentElement?.querySelector('.sode__pinshow-btn');
  if (b) paint(input, b);
}
