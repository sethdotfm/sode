// The editor's lines of text. The status line is a kit error note while it says that a save failed, and a hint else.
import { $, el } from './core.js';
import { tone } from './tones.js';
import { LONG_REFUSAL } from './editorsaverules.js';

export function say(id, text, failed = false) {
  const n = $(id);
  n.textContent = text;
  n.hidden = !text;
  if (id === 'ed-status') n.className = `${failed ? tone('failed', 'note') : 'bl-hint'} sode__hint`;
}

// Puts node, a line with role="status", in a box that has the room of a refused save from the start, at each width and
// Scale. A hidden copy of a long refusal gives the box its height, so a text that comes or goes moves nothing. A
// text that is longer still scrolls in the box. cls is the text's class.
export function noteRoom(node, cls = '') {
  const box = el('div', 'sode-noteroom', el('div', { class: `${cls} sode-noteroom__hold`, 'aria-hidden': 'true' }, LONG_REFUSAL));
  node.replaceWith(box);
  box.append(node);
  return box;
}
