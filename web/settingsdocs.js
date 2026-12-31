// The Docs link of each Settings section, at the right end of its heading. It opens the page of the Docs that
// explains the section (settingsdocsrules.js).
import { docsLink } from './docslink.js';
import { SECTION_TOPICS } from './settingsdocsrules.js';

export function docsLinks(sections) {
  for (const s of sections) {
    const legend = s.querySelector(':scope > legend');
    legend.append(docsLink(SECTION_TOPICS[s.dataset.section], legend.firstChild.textContent.trim(), 'sode__sec-docs'));
  }
}
