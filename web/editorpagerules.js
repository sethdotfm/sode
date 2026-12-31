// The editor's Pages bar rules: Add Page, Move up and down, rename, enable, Delete Page, Copy to and which Pages are
// open. Pure; editorpagebar.js draws them and paneleditor.js holds the list. None of these is an undo step except
// Copy to (docs/panels-design.md). Pages are named by id, which never changes, so Go to Page cells keep their target.
import { PAGE_MAX, PAGE_NAME_MAX, newPageId } from './panelpages.js';
import { moveItem } from './orderedlistrules.js';
import { isPip, holdsPip } from './multiviewrules.js';

export const OPEN_MAX = 4;

export const addPage = (pages, id = newPageId()) => (pages.length >= PAGE_MAX ? pages : [...pages, { id, enabled: true, cells: [] }]);

// The panel's Pages with a new one that has the way back and, with take, a Take cell. The cells `at` of the Page `from` open it.
// The two are at opposite ends, so the sources go between them.
export function addSourcePage(pages, from, at, { rows, cols, take }, id = newPageId()) {
  const added = addPage(pages, id);
  if (added === pages) return pages;
  const cell = (r, c, kind) => ({ r, c, rs: 1, cs: 1, kind });
  const cells = [cell(1, 1, 'backToMultiview')];
  if (take && rows * cols > 1) cells.push(cell(rows, cols, 'take'));
  const opens = (c) => at.some((x) => x.r === c.r && x.c === c.c);
  return added.map((p) => {
    if (p.id === id) return { ...p, cells, defaultArt: false };
    if (p.id !== from) return p;
    // With its first pips it is a new Multiview Page.
    return { ...p, cells: p.cells.map((c) => (opens(c) ? { ...c, page: id } : c)), ...(holdsPip(p) ? {} : { defaultArt: false }) };
  });
}

// to out of range (Move up on the first Page, Move down on the last) changes nothing.
export const movePage = moveItem;

export function renamePage(pages, i, text) {
  const name = String(text ?? '')
    .trim()
    .slice(0, PAGE_NAME_MAX);
  return pages.map((p, j) => {
    if (j !== i) return p;
    const rest = { ...p };
    delete rest.name;
    return name ? { ...rest, name } : rest;
  });
}

// The last enabled Page stays on (the same pages back), since the panel page would fall back to a disabled Page 1.
export function enablePage(pages, i, on) {
  if (!on && pages[i]?.enabled !== false && pages.filter((p) => p.enabled !== false).length <= 1) return pages;
  return pages.map((p, j) => (j === i ? { ...p, enabled: !!on } : p));
}

// A panel keeps at least one Page, and one of them enabled. Go to Page cells to a deleted Page stay as they are and read
// as missing (panelnav.js).
export function deletePage(pages, i) {
  const left = pages.filter((_, j) => j !== i);
  return left.length && left.some((p) => p.enabled !== false) ? left : pages;
}

// How many Go to Page cells and how many pips, on any Page, open the Page with this id.
export function leadsTo(panel, id) {
  const to = panel.pages.flatMap((p) => p.cells || []).filter((c) => c.page === id);
  return { cells: to.filter((c) => c.kind === 'goToPage').length, pips: to.filter((c) => isPip(panel, c)).length };
}

// What Delete Page says about them, after its question.
export const leadsText = ({ cells, pips }) =>
  (cells ? ` ${cells} Go to Page cell${cells > 1 ? 's lead' : ' leads'} to it and will turn dashed.` : '') +
  (pips ? ` ${pips} pip${pips > 1 ? 's open' : ' opens'} it and will turn dashed.` : '');

// Page from's cells onto Page to, which keeps its id, name and enabled. replaced counts the cells it had; null for a
// Page onto itself.
export function copyPage(pages, from, to) {
  if (from === to || !pages[from] || !pages[to]) return null;
  const cells = structuredClone(pages[from].cells || []);
  return { pages: pages.map((p, j) => (j === to ? { ...p, cells } : p)), replaced: (pages[to].cells || []).length };
}

// After a change to the Page list. focus is a Page that exists, else the first. open holds only Pages that exist, and
// it holds focus, else it is focus alone.
export function settle({ pages, focus, open }) {
  const has = (id) => pages.some((p) => p.id === id);
  const f = has(focus) ? focus : pages[0].id;
  const o = open.filter(has);
  return { pages, focus: f, open: o.includes(f) ? o : [f] };
}

// A plain click opens one Page. Cmd or Ctrl-click adds a Page or takes one away, up to OPEN_MAX and never the last.
export function openClick(open, id, multi) {
  if (!multi) return [id];
  if (open.includes(id)) return open.length > 1 ? open.filter((x) => x !== id) : open;
  return open.length >= OPEN_MAX ? open : [...open, id];
}
