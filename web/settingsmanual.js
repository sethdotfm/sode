// The Manual link of each Settings section, at the right end of its heading. It opens the page of the manual that
// explains the section (settingsmanualrules.js).
import { manualLink } from './manuallink.js';
import { SECTION_TOPICS } from './settingsmanualrules.js';

export function manualLinks(sections) {
  for (const s of sections) {
    const legend = s.querySelector(':scope > legend');
    legend.append(manualLink(SECTION_TOPICS[s.dataset.section], legend.firstChild.textContent.trim(), 'sode__sec-manual'));
  }
}
