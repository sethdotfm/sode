// The take preview: one table for every take Confirm (the main page, the phone, a Grid panel and the tie confirm page).
// It only shows; the take path sends. The model is previewrules.js. A leaf: the caller gives how a page draws levels,
// so a Grid panel page, which reads no levels from the hello, uses it too.
//   show: each route's and group's shown name (dstShow on a row, show on a group: a node or text).
//   bar(levels, row): the level swatches of a row (levelSwatches). words(levels, row): the levels as text, for a cell with two sources.
// A group can carry badge, a node after its name (Staged, Via).
import { el } from './core.js';
import { tone } from './tones.js';
import { previewModel } from './previewrules.js';
import { levelSlot } from './levelbox.js';

// The levels sit under the destination's name, not in a column of their own, so a phone at Scale 100 fits the table.
const HEADS = ['Destination', 'Currently', 'Will get'];

// levelSwatches: the swatch of each level a row takes, and no others. So a row of many levels wraps in its cell and
// never pushes the table wider. levels are level objects (levelbox.js); label names them for a screen reader.
export function levelSwatches(levels, label) {
  return el('span', { class: 'sode-preview__levels', role: 'img', 'aria-label': label }, ...levels.map((l) => levelSlot(l, true)));
}

// The phone layout shows each cell under its column's head, since its rows are stacks (base.css).
const cellHead = (text) => el('span', 'bl-label sode-preview__cellhead', text);

// One source on all the row's levels shows its name; more than one also say their levels.
function sourcesCell(groups, row, words, head) {
  if (!groups?.length) return el('td', 'bl-text-muted', cellHead(head), 'Not known');
  const one = groups.length === 1;
  return el(
    'td',
    'sode-preview__srcs',
    cellHead(head),
    ...groups.map((g) => el('div', null, g.show, one ? null : el('span', 'bl-hint sode-preview__lv', words(g.levels, row)), g.badge || null)),
  );
}

// The destination's cell: its name, then the swatches of the levels the row takes.
const dstCell = (row, bar) =>
  el('td', null, el('div', 'sode-preview__dst', el('span', 'sode-preview__name', row.dstShow ?? ''), row.levels?.length ? bar(row.levels, row) : null));

function rowNode(row, { bar, words }) {
  if (row.state === 'out') {
    const reason = el('td', { colSpan: 2 }, el('span', `${tone('warn', 'badge')} sode-preview__badge`, 'Left out'), row.reason);
    return el('tr', { 'data-state': 'out' }, dstCell(row, bar), reason);
  }
  const there = row.state === 'there';
  const will = sourcesCell(row.will, row, words, HEADS[2]);
  if (there) will.append(el('span', 'bl-badge sode-preview__badge', 'Already there'));
  return el('tr', { class: there ? 'bl-text-muted' : null, 'data-state': row.state }, dstCell(row, bar), sourcesCell(row.now, row, words, HEADS[1]), will);
}

// previewNodes: the head line and the table, for a take given as previewModel takes it.
export function previewNodes(take, draw) {
  const m = previewModel(take);
  const table = el(
    'table',
    'bl-table bl-table--compact sode-preview__table',
    el('thead', null, el('tr', null, ...HEADS.map((h) => el('th', { scope: 'col' }, h)))),
    el('tbody', null, ...m.rows.map((r) => rowNode(r, draw))),
  );
  // Each count is a number (bl-num); the commas and words are text.
  const head = m.parts.flatMap(([n, words], i) => [i ? ', ' : null, el('span', 'bl-num', String(n)), ` ${words}`]).filter(Boolean);
  // Nothing in the table takes focus, so the region does: a keyboard scrolls it (llms.txt, bl-grid-body).
  return [
    el('div', 'bl-text-strong sode-preview__head', ...head),
    el('div', 'bl-panel sode-preview', el('div', { class: 'sode-preview__scroll', role: 'region', tabindex: '0', 'aria-label': 'Routes of the take' }, table)),
  ];
}
