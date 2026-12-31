// What the editor says about Multiview: the warnings, the next step and the cells that open no Page. Pure.
// editormultiview.js shows the warnings, editorpanel.js the step and editorview.js the mark on a cell.
import { isPip, pipTarget, pageRole, multiviewOn, inTakeMode } from './multiviewrules.js';
import { goToState, offPage } from './panelnav.js';
import { pagesOf } from './panelpages.js';
import { plural } from './gridmodel.js';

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

// A Page for windows: one that holds pips, or one that no pip opens. A disabled Page shows no windows to anyone.
function forWindows(panel, page) {
  const role = pageRole(panel, page.id);
  return page.enabled !== false && (role.multiview || !role.source);
}

// Why a cell on the Page with this id opens no Page, or '' when it opens one or needs none.
export function opensNoPage(panel, id, cell) {
  if (cell.kind !== 'destination' || !multiviewOn(panel) || pipTarget(panel, cell)) return '';
  const pages = pagesOf(panel);
  const page = pages.find((p) => p.id === id);
  return forWindows(panel, page) ? offPage(pages, cell) : '';
}

// The one line under the Multiview switch, while Multiview is active. The first thing that is left comes first.
export function nextStep(panel) {
  const pages = pagesOf(panel);
  const walls = pages.map((p) => (forWindows(panel, p) ? (p.cells || []).filter((c) => c.kind === 'destination') : []));
  const all = walls.flat();
  if (!all.length) return 'Add Destination cells, or use a ready layout.';
  const has =
    (...states) =>
    (c) =>
      states.includes(goToState(pages, c));
  if (all.every(has('unassigned'))) return 'Choose Destination cells, or use a ready layout.';
  const bare = walls.map((cells) => cells.filter(has('unassigned', 'missing')).length);
  const at = bare.findIndex((n) => n > 0);
  if (at >= 0) return `Page ${at + 1}: choose Opens Page for ${plural(bare[at], 'cell')}.`;
  const off = pages.findIndex((p) => p.enabled === false && all.some((c) => c.page === p.id));
  if (off >= 0) {
    const n = all.filter((c) => c.page === pages[off].id).length;
    return `Turn on Page ${off + 1}. ${plural(n, 'cell')} ${n > 1 ? 'open' : 'opens'} it.`;
  }
  // A Preset cell sends routes too, so a Page of presets is not an empty one.
  const noSources = pages.findIndex((p) => {
    const role = pageRole(panel, p.id);
    return role.source && !role.multiview && p.enabled !== false && !(p.cells || []).some((c) => ['source', 'preset'].includes(c.kind));
  });
  return noSources >= 0 ? `Put the sources on Page ${noSources + 1}.` : 'Each Destination cell opens a Page.';
}

export function multiviewWarnings(panel) {
  const pages = pagesOf(panel);
  return pages.flatMap((p, i) => {
    const cells = p.cells || [];
    const role = pageRole(panel, p.id);
    const lacks = (kind) => !cells.some((c) => c.kind === kind);
    const parts = pipProblems(panel, pages, cells);
    // Nobody can stage on a disabled Page.
    if (p.enabled !== false && (role.multiview || role.source) && inTakeMode(panel) && lacks('take')) parts.push('no Take cell');
    if (role.source && lacks('backToMultiview')) parts.push('no Back to Multiview cell');
    return parts.length ? [`${pageText(p, i)}: ${parts.join(', ')}.`] : [];
  });
}
