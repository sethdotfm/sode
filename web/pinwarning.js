// The setup wizard's warning about a PIN that is easy to guess, for a new user and for a restore without PINs.
import { el, showSlot } from './core.js';
import { tone } from './tones.js';
import { simplePin, SIMPLE_PIN, PINS_DIFFER, pinsDiffer } from './setupwizardrules.js';

// The note under Repeat PIN while the two PINs differ. It keeps its room. max: the most digits of a PIN.
export function differNote(id, pin, pin2, max) {
  const note = el('span', { class: tone('error', 'note'), id, role: 'alert' });
  const check = () => {
    const on = pinsDiffer(pin.value, pin2.value, max);
    showSlot(note, on);
    const text = on ? PINS_DIFFER : '\u00a0';
    if (note.textContent !== text) note.textContent = text;
    pin2.setAttribute('aria-invalid', String(on));
    pin2.setAttribute('aria-describedby', id);
  };
  for (const i of [pin, pin2]) i.addEventListener('input', check);
  check();
  return note;
}

// The note keeps its room while it does not show. A live region speaks when its text changes, not when it shows.
// So a screen reader gets the words from a region of their own.
export function pinWarning(id, input) {
  const note = el('span', { class: tone('warn', 'note'), id, 'aria-hidden': 'true' }, SIMPLE_PIN);
  const said = el('span', { class: 'bl-sr-only', id: `${id}-said`, role: 'status' });
  const check = () => {
    const on = simplePin(input.value);
    showSlot(note, on);
    const text = on ? SIMPLE_PIN : '';
    if (said.textContent !== text) said.textContent = text;
    if (on) input.setAttribute('aria-describedby', said.id);
    else input.removeAttribute('aria-describedby');
  };
  input.addEventListener('input', check);
  check();
  return el('div', null, note, said);
}
