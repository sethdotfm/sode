// The editor's Multiview warnings: where a producer could get stuck. One line for each Page that has a problem. They
// never block a save. Pure; editormultiview.js shows them.
import { isPip, pageRole } from './multiviewrules.js';
import { goToState } from './panelnav.js';
import { pagesOf } from './panelpages.js';

const pageText = (p, i) => (p.name?.trim() ? `Page ${i + 1}, ${p.name.trim()}` : `Page ${i + 1}`);

const TARGET = {
  missing: () => 'a deleted Page',
  disabled: (n) => `Page ${n} (disabled)`,
  empty: (n) => `Page ${n} (no cells)`,
};

// What is wrong with the Pages that pips open, one part for each such Page: "2 pips open Page 3 (disabled)".
function pipProblems(panel, pages, cells) {
  const counts = new Map();
  for (const c of cells) {
    if (!isPip(panel, c)) continue;
    const what = TARGET[goToState(pages, c)]?.(pages.findIndex((p) => p.id === c.page) + 1);
    if (what) counts.set(what, (counts.get(what) || 0) + 1);
  }
  return [...counts].map(([what, n]) => `${n} pip${n > 1 ? 's open' : ' opens'} ${what}`);
}

export function multiviewWarnings(panel) {
  const pages = pagesOf(panel);
  return pages.flatMap((p, i) => {
    const cells = p.cells || [];
    const role = pageRole(panel, p.id);
    const lacks = (kind) => !cells.some((c) => c.kind === kind);
    const parts = pipProblems(panel, pages, cells);
    // As needsTake (editorsaverules.js) does: an unset mode is Take mode, and nobody can stage on a disabled Page.
    if (p.enabled !== false && (role.multiview || role.source) && panel.settings.mode !== 'instant' && lacks('take')) parts.push('no Take cell');
    if (role.source && lacks('backToMultiview')) parts.push('no Back to Multiview cell');
    return parts.length ? [`${pageText(p, i)}: ${parts.join(', ')}.`] : [];
  });
}
