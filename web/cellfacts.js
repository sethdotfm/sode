// What the selected cells hold, for editorfacts.js: rows of [key, value] in the Cell tab, and one line in the smart
// menu. Pure (test/cellfacts.test.mjs).
import { kindLabel } from './editorrules.js';
import { goToState } from './panelnav.js';
import { pageLabel } from './panelpages.js';
import { LEVEL_KINDS, plural } from './gridmodel.js';

const NONE = 'Not chosen';

function pageOf(cell, pages) {
  const state = goToState(pages, cell);
  if (state === 'unassigned') return NONE;
  if (state === 'missing') return 'Page deleted';
  const i = pages.findIndex((p) => p.id === cell.page);
  return pageLabel(pages[i], i);
}

function oneCell(c, { names, pages }) {
  const rows = [];
  if (LEVEL_KINDS.includes(c.kind)) {
    const id = names.id(c);
    if (id) rows.push(['ID', id]);
    rows.push(['Name', Number.isInteger(c.n) ? names.routerName(c.kind, c.n, c.router) || 'No name' : NONE]);
  } else if (c.kind === 'preset') {
    rows.push(['Name', c.name || NONE]);
    if (c.name) rows.push(['Scope', c.scope === 'me' ? 'Me' : 'Everyone']);
  } else if (c.kind === 'goToPage') rows.push(['Page', pageOf(c, pages)]);
  rows.push(['Type', kindLabel(c.kind)]);
  if (c.caption) rows.push(['Text', c.caption]);
  return rows;
}

// The lowest and the highest ID on each router, in the order of their prefixes.
function idRange(cells, names) {
  const on = new Map();
  for (const c of cells) {
    const id = names.id(c);
    if (!id) continue;
    const prefix = id.slice(0, id.lastIndexOf('.') + 1);
    const at = on.get(prefix) || { low: c.n, high: c.n, first: id, last: id };
    if (c.n < at.low) Object.assign(at, { low: c.n, first: id });
    if (c.n > at.high) Object.assign(at, { high: c.n, last: id });
    on.set(prefix, at);
  }
  return [...on]
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([, at]) => (at.low === at.high ? at.first : `${at.first} to ${at.last}`))
    .join(', ');
}

// names is cellNamesFrom's answer and pages the panel's Page list.
export function cellFacts(cells, { names, pages = [] }) {
  if (!cells.length) return [['Type', 'Empty']];
  if (cells.length === 1) return oneCell(cells[0], { names, pages });
  const kinds = new Set(cells.map((c) => c.kind));
  const rows = [
    ['Cells', String(cells.length)],
    ['Type', kinds.size > 1 ? 'Mixed' : kindLabel(cells[0].kind)],
  ];
  for (const kind of LEVEL_KINDS) {
    const ids = idRange(
      cells.filter((c) => c.kind === kind),
      names,
    );
    if (ids) rows.push([kinds.size > 1 ? `${kindLabel(kind)} IDs` : 'IDs', ids]);
  }
  return rows;
}

// The smart menu's line, as [main, more]: the item and its kind, else the kind and its text or Page.
export function factsLine(cells, { names, pages = [] }) {
  if (!cells.length) return ['Empty', ''];
  const kind = new Set(cells.map((c) => c.kind)).size > 1 ? 'Mixed' : kindLabel(cells[0].kind);
  if (cells.length > 1) return [plural(cells.length, 'cell'), kind];
  const [c] = cells;
  if (LEVEL_KINDS.includes(c.kind))
    return [Number.isInteger(c.n) ? `${names.id(c)} ${names.routerName(c.kind, c.n, c.router) || 'No name'}`.trim() : NONE, kind];
  if (c.kind === 'goToPage') return [kind, pageOf(c, pages)];
  return [kind, (c.kind === 'preset' ? c.name || NONE : c.caption) || ''];
}
