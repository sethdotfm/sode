// The Manual link of each Settings section, at the right end of its heading. It opens the page of the manual that
// explains the section, in a new tab, so unsaved edits stay. web/test/settingsmanual.test.mjs checks each target.
import { el } from './core.js';
import { MANUAL_PAGES } from './settingsmanualrules.js';

export function manualLinks(sections) {
  for (const s of sections) {
    const legend = s.querySelector(':scope > legend');
    const a = el('a', 'bl-hint sode__sec-manual', 'Manual');
    a.href = `manual/${MANUAL_PAGES[s.dataset.section]}`;
    a.target = '_blank';
    a.rel = 'noopener';
    a.setAttribute('aria-label', `Manual: ${legend.firstChild.textContent.trim()} (opens a new tab)`);
    legend.append(a);
  }
}
