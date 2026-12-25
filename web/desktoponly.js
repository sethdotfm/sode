// Use desktop layout sets This browser's layout, so a large tablet can go on.
import { el } from './core.js';
import { setPref } from './device.js';

// action reads after "to", for example 'edit panels'. lead: an optional first line. flush: in a box that is already a
// frame (a modal), the kit's panel without its own edge (bl-panel--flush).
export function desktopOnly(action, lead = '', { flush = false } = {}) {
  const go = el('button', 'bl-btn bl-btn--sm sode__desktop-only-go', 'Use desktop layout');
  go.type = 'button';
  go.dataset.desktopLayout = '';
  go.addEventListener('click', () => setPref('layout', 'desktop'));
  return el(
    'div',
    `bl-panel${flush ? ' bl-panel--flush' : ''} sode__desktop-only`,
    lead ? el('p', 'sode__desktop-only-lead', lead) : null,
    el('p', 'bl-hint sode__hint', `Open Sode on a computer to ${action}.`),
    go,
  );
}
