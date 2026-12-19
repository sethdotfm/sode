// Few imports, so the panels pages can use it.
import { el } from './core.js';
import { statusOf, STATUS_TEXT } from './brokenrules.js';
import { tone } from './tones.js';

// null for an item with no marks.
export function statusBadge(status) {
  if (!status) return null;
  const b = el('span', `${tone(status === 'broken' ? 'warn' : 'info', 'badge')} sode__status-badge`, STATUS_TEXT[status]);
  b.dataset.status = status;
  return b;
}

export const panelStatus = (p) => statusOf({ broken: Array.isArray(p?.broken) ? p.broken : [], moved: Array.isArray(p?.moved) ? p.moved : [] });
