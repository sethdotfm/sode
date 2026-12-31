// The setup wizard's warning about a PIN that is easy to guess, for a new user and for a restore without PINs.
import { el, showSlot } from './core.js';
import { tone } from './tones.js';
import { simplePin, SIMPLE_PIN } from './setupwizardrules.js';

export const warnPin = (note, pin) => showSlot(note, simplePin(pin));

export function pinWarning(id, pin) {
  const note = el('span', { class: tone('warn', 'note'), id }, SIMPLE_PIN);
  warnPin(note, pin);
  return el('div', { role: 'status' }, note);
}
