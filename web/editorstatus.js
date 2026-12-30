// The editor's lines of text. The status line is a kit error note while it says that a save failed, and a hint else.
// panels.css keeps the room of the higher one, so the change moves nothing.
import { $ } from './core.js';
import { tone } from './tones.js';

export function say(id, text, failed = false) {
  const n = $(id);
  n.textContent = text;
  n.hidden = !text;
  if (id === 'ed-status') n.className = `${failed ? tone('failed', 'note') : 'bl-hint'} sode__hint`;
}
