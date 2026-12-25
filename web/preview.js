// The take preview: one table for every take Confirm (the main page, the phone, a Grid panel and the tie confirm page).
// It only shows; the take path sends. The model is previewrules.js. A leaf: the caller gives how a page draws levels,
// so a Grid panel page, which reads no levels from the hello, uses it too.
//   show: each route's and group's shown name (dstShow on a row, show on a group: a node or text).
//   bar(levels, row): the level swatches of a row (levelSwatches). words(levels, row): the levels as text, for a cell with two sources.
// A group can carry badge, a node after its name (Staged, Via).
import { el } from './core.js';
import { tone } from './tones.js';
import { previewModel, swatchGrid, sharedLevels, sameLevels } from './previewrules.js';
import { levelSlot } from './levelbox.js';

// The levels sit under the destination's name, not in a column of their own, so a phone at Scale 100 fits the table.
const HEADS = ['Destination', 'Currently', 'Will get'];

// levelSwatches: the swatch of each level a row takes, and no others, as small swatches in even rows (owner, 2026-12-22).
// 17 levels are a tall first swatch, then two rows of 8, as on the main page (base.css sode__bar--odd). levels are level
// objects (levelbox.js); label names them for a screen reader.
export function levelSwatches(levels, label) {
  const g = swatchGrid(levels.length);
  const bar = el(
    'span',
    { class: `sode-preview__levels${g.odd ? ' sode__bar--odd' : ''}`, role: 'img', 'aria-label': label },
    ...levels.map((l) => {
      const s = levelSlot(l, true);
      s.className += s.textContent.length > 1 ? ' sode-level--sm sode-level--two' : ' sode-level--sm';
      return s;
    }),
  );
  bar.style.setProperty('--sode-swatch-cols', String(g.cols));
  return bar;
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

// Each count is a number (bl-num); the commas and words are text.
const headNode = (m) =>
  el(
    'div',
    'bl-text-strong sode-preview__head',
    ...m.parts.flatMap(([n, words], i) => [i ? ', ' : null, el('span', 'bl-num', String(n)), ` ${words}`]).filter(Boolean),
  );

// previewNodes: the head line and the table, for a take given as previewModel takes it. short: the levels that most rows
// share show one time over the table, and a row shows its own only when they differ (sharedLevels).
export function previewNodes(take, draw, { short = false } = {}) {
  const m = previewModel(take);
  const same = short ? sharedLevels(m.rows) : null;
  const every = same && m.rows.every((r) => sameLevels(r, same));
  const rowDraw = same ? { ...draw, bar: (levels, row) => (sameLevels(row, same) ? null : draw.bar(levels, row)) } : draw;
  const table = el(
    'table',
    'bl-table bl-table--compact sode-preview__table',
    el('thead', null, el('tr', null, ...HEADS.map((h) => el('th', { scope: 'col' }, h)))),
    el('tbody', null, ...m.rows.map((r) => rowNode(r, rowDraw))),
  );
  // Nothing in the table takes focus, so the region does: a keyboard scrolls it (llms.txt, bl-grid-body).
  return [
    headNode(m),
    ...(same
      ? [
          el(
            'div',
            'sode-preview__shared',
            el('span', 'bl-label', every ? 'Levels of each route' : 'Levels, if a route does not show its own'),
            draw.bar(same.levels, same),
          ),
        ]
      : []),
    el(
      'div',
      `bl-panel sode-preview${short ? ' sode-preview--short' : ''}`,
      el('div', { class: 'sode-preview__scroll', role: 'region', tabindex: '0', 'aria-label': 'Routes of the take' }, table),
    ),
  ];
}

// previewEditNodes: the same head line and table, for the Presets dialog (presetroutes.js), which edits a preset in it.
// take gives the head line, as the take Confirm counts it. parts are the preset's items, each with its own take: each
// part is a tbody of its rows, so a row belongs to one item. edit(part) gives a row that edits the part in place, or
// null. tail(row, part) gives the node of the last column (the remove button); act(tr, row, part) makes the row live.
export function previewEditNodes(take, parts, draw, { edit, tail, act, label }) {
  const m = previewModel(take);
  const body = (part) => {
    const ed = edit(part);
    if (ed) return el('tbody', { class: 'sode-preview__part', 'data-editing': '' }, ed);
    return el(
      'tbody',
      'sode-preview__part',
      ...previewModel(part.take).rows.map((r) => {
        const tr = rowNode(r, draw);
        tr.append(el('td', 'sode-preview__tail', tail(r, part)));
        act(tr, r, part);
        return tr;
      }),
    );
  };
  const table = el(
    'table',
    'bl-table bl-table--compact sode-preview__table',
    el('thead', null, el('tr', null, ...HEADS.map((h) => el('th', { scope: 'col' }, h)), el('th', { scope: 'col' }, el('span', 'bl-sr-only', 'Remove')))),
    ...parts.map(body),
  );
  return [headNode(m), el('div', 'bl-panel sode-preview', el('div', { class: 'sode-preview__scroll', role: 'region', 'aria-label': label }, table))];
}
