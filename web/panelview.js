// paintGrid is called after every change. The grid holds one state: the last current source it painted (showLanded).
import { el, icon, commitLook, whyTip } from './core.js';
import { artOf, artBOf, artBBadge, cellScale, labelOf } from './panellook.js';
import { paintCellColor } from './cellcolor.js';
import { currentLabel, nameCellText, presetKey, presetName, SHOW_KINDS, cellDown } from './panelrules.js';
import { PAGE_KINDS, pageCellText, isHeading } from './pagecells.js';
import { cellStatus } from './brokenrules.js';
import { PANEL_STATES } from './statewords.js';
import {
  sourceState,
  destinationState,
  presetState,
  currentOfDestination,
  currentSource,
  seenSource,
  landedSource,
  RESULT_MS,
  armed,
  takeWhy,
  BUSY,
  resultShown,
  guardWaiting,
  undoReady,
  undoState,
  GUARD_HOLD_MS,
  GUARD_DOUBLE_MS,
} from './panelmodel.js';
import { NAV_KINDS, navTarget, navText, offPage } from './panelnav.js';
import { pagesOf } from './panelpages.js';
import { shapeFactor } from './cellshape.js';
import { multiviewOn, isPip, pipTarget, backTarget } from './multiviewrules.js';
import { pipFace, pipArt } from './pipface.js';
import { isTile, tileOf, plainMark, strip } from './paneltile.js';
import { fitNames } from './namefit.js';

// A cell's artwork is built one time with the grid and never touched by the paint functions (fill keeps it). A <use>
// that is detached and re-attached re-resolves its sprite and blinks (TestChromePanelArtHolds). The row holds
// Icon A (sprite icon or image) and then Icon B (a glyph); null when the cell has neither. Beside a sprite icon the
// two share the row 40 to 60 (panels.css). An image fills the row and Icon B is a corner badge (artBBadge), so any
// Icon A drawn as an image gets the badge here. A two-character glyph is marked so its font fits.
export function artNode(cell, art) {
  const a = artOf(cell);
  const b = artBOf(cell);
  if (!a && !b) return null;
  const badge = artBBadge(cell);
  const row = el('div', `bl-text-strong sode-panel__art${a && !a.icon ? ' sode-panel__art--fill' : ''}`);
  row.setAttribute('aria-hidden', 'true');
  if (a?.icon) {
    const svg = icon(a.icon, false);
    svg.setAttribute('class', 'bl-icon sode-panel__art-a');
    row.append(svg);
  } else if (a) {
    row.append(artImage('sode-panel__art-a', art, a.id, a.lib));
  }
  if (b)
    row.append(el('span', `bl-num sode-panel__art-b${b.length > 1 ? ' sode-panel__art-b--wide' : ''}${badge ? ' bl-badge sode-panel__art-b--badge' : ''}`, b));
  return row;
}

// Where the label of a cell is, on the panel's cell, the editor's square and the Cell tab's preview alike (panels.css).
// Middle has no mark: it is the look of a cell that stores no place. withId: the node shows its ID, or a Take the step of its
// guard, which stays under the artwork when the text is hidden.
export function paintLabel(node, drawn, withId = false) {
  const label = labelOf(drawn);
  if (label === 'hide') node.dataset.hideText = '1';
  else delete node.dataset.hideText;
  const pos = label === 'hide' && withId ? 'bottom' : label;
  if (pos === 'top' || pos === 'bottom') node.dataset.labelPos = pos;
  else delete node.dataset.labelPos;
}

// An uploaded image from createArt, hidden until it loads. An Icon library SVG becomes a mask in the text color, as a
// sprite icon is drawn. So it changes with the theme, and a multi-color file draws in one color. A mask, like an
// <img>, never runs the file's script. Anything else is an <img> in its own colors. The swap needs the node in place by then, which a
// resolved promise's later turn gives.
export function artImage(cls, art, id, lib) {
  const img = el('img', cls);
  img.alt = '';
  img.hidden = true;
  art?.look(id).then((l) => {
    if (!l) return;
    if (lib && l.type.startsWith('image/svg+xml')) {
      const mask = el('span', `${cls} sode-panel__art-mask`);
      mask.style.maskImage = `url("${l.url}")`;
      img.replaceWith(mask);
      return;
    }
    img.src = l.url;
    img.hidden = false;
  });
  return img;
}

// Replaces a cell's children apart from its artwork, and only when they differ from the last paint. So the one-second
// redraw does not touch an idle cell. The copies are what was painted, since namefit.js changes the nodes.
function fill(b, ...kids) {
  if (b._kids?.length === kids.length && kids.every((n, i) => n.isEqualNode(b._kids[i]))) return;
  for (const n of [...b.childNodes]) if (n !== b._art && n !== b._status && n !== b._mark) n.remove();
  b._kids = kids.map((n) => n.cloneNode(true));
  b._fresh = true;
  b.append(...kids);
}

// A Broken or Name moved cell's status: an icon only, as panel pages show status (docs/panels-design.md). No banner. It has
// no color, since yellow is Take on a panel (statewords.js).
function statusIcon(status) {
  if (!status) return null;
  const i = icon(PANEL_STATES[status].icon);
  i.classList.add('sode-panel__status-mark');
  i.setAttribute('role', 'img');
  i.setAttribute('aria-label', PANEL_STATES[status].word);
  i.dataset.status = status;
  return i;
}

// A Source or Destination cell on a down router: its strip says so, and aria-disabled, since a press does nothing
// (panelbuttons.js). The status line names the router.
function paintDown(b, cell, down) {
  const on = cellDown(cell, down);
  if (on === !!b._down) return;
  b._down = on;
  if (on) b.setAttribute('aria-disabled', 'true');
  else b.removeAttribute('aria-disabled');
  whyTip(b, on ? 'The router of this cell is down.' : '');
}

// The kit part of each kind; a kind not named is a plain bl-btn.
const CELL_CLASS = {
  source: 'bl-btn bl-xpt bl-xpt--source',
  destination: 'bl-btn bl-xpt bl-xpt--dest',
  take: 'bl-btn bl-btn--commit sode-panel__take',
  ...Object.fromEntries(SHOW_KINDS.map((k) => [k, 'bl-panel'])),
};

// A Heading has no box: muted words beside the cells that they name (.sode-heading in panels.css).
export const HEADING_CLASS = 'sode-heading bl-text-strong bl-text-muted';
function cellClass(cell, tile) {
  if (tile) return 'bl-btn sode-tile';
  return isHeading(cell) ? HEADING_CLASS : CELL_CLASS[cell.kind] || 'bl-btn';
}

// hold is { down(cell), cancel() } for a Take cell with a hold guard: pointer or Enter and Space start it, and a leave ends it.
// art is createArt's answer, for cells with uploaded artwork. page is the id of the Page of the cells.
export function buildGrid(host, panel, page, cells, onPress, hold, art) {
  host.replaceChildren();
  // --sode-cell-min is 0 but on a phone (panels.css), where the cells keep a width that holds a word.
  host.style.gridTemplate = `repeat(${panel.rows}, minmax(var(--sode-row-min, auto), 1fr)) / repeat(${panel.cols}, minmax(var(--sode-cell-min, 0px), 1fr))`;
  // The Cell shape, except on a phone, where the grid fills the screen (panels.css).
  const shape = shapeFactor(panel);
  host.toggleAttribute('data-even-rows', shape !== 1 || multiviewOn(panel));
  host.toggleAttribute('data-cell-shape', shape !== 1);
  host.style.setProperty('--sode-ratio', `${panel.cols * shape} / ${panel.rows}`);
  // On the page too, so the header can end where the grid ends (panels.css).
  for (const n of [host, host.parentElement]) {
    n?.style.setProperty('--sode-cols', panel.cols);
    n?.style.setProperty('--sode-rows', panel.rows);
    n?.style.setProperty('--sode-shape', shape);
  }
  const nodes = cells.map((cell) => {
    // A label cell shows text and a press does nothing, so it is a kit panel, not a button.
    const label = SHOW_KINDS.includes(cell.kind);
    const tile = isTile(panel, page, cell);
    const b = el(label ? 'div' : 'button', `sode-panel__cell sode-panel__cell--${cell.kind} ${isPip(panel, cell) ? 'sode-pip ' : ''}${cellClass(cell, tile)}`);
    b._tile = tile;
    if (!label) b.type = 'button';
    if (cell.fontSize) b.style.setProperty('--cell-fs', cellScale(cell));
    paintCellColor(b, cell);
    const pip = isPip(panel, cell);
    b._art = pip ? null : artNode(cell, art); // paintPipArt
    if (b._art) b.append(b._art);
    b._status = statusIcon(cellStatus(panel, cell));
    if (b._status) b.append(b._status);
    if (!tile && (cell.kind === 'source' || cell.kind === 'destination')) b.append((b._mark = markIcon()));
    const step = cell.kind === 'take' && panel.settings?.mode !== 'instant' && ['hold', 'double'].includes(panel.settings?.guard);
    if (!pip) paintLabel(b, cell, showsId(cell) || step);
    b.style.gridArea = `${cell.r} / ${cell.c} / span ${cell.rs} / span ${cell.cs}`;
    if (!label) b.addEventListener('click', () => onPress(cell));
    // Off from the start: the grid is measured before its first paint, and the kit would fade the look from on to off.
    if (cell.kind === 'take') {
      b.disabled = true;
      commitLook(b, true);
    }
    if (cell.kind === 'take' && hold) {
      b.addEventListener('pointerdown', () => hold.down(cell));
      for (const ev of ['pointerup', 'pointerleave', 'pointercancel', 'blur']) b.addEventListener(ev, hold.cancel);
      b.addEventListener('keydown', (e) => (e.key === 'Enter' || e.key === ' ') && !e.repeat && hold.down(cell));
      b.addEventListener('keyup', hold.cancel);
    }
    host.append(b);
    return b;
  });
  return { host, cells, nodes };
}

// The phone's grid scrolls sideways when its cells do not fit. So its Back, Clear and Take cells go to the bar under it and
// never leave the screen (AGENTS.md: never hide an action). The nodes keep their listeners; buildGrid empties
// the grid only, so the bar is emptied here on each build. The rows and columns that only they held go too, so the
// grid does not scroll to an empty place.
// Gives the function that wraps the cells of a Source Page to the width (wrapCells), or null.
export function pinEnds(bar, host, nodes, cells, source = false) {
  if (!bar) return null;
  const row = bar.firstElementChild;
  const phone = document.documentElement.dataset.layout === 'phone';
  const ENDS = ['backToMultiview', 'clear', 'take'];
  // One Back is enough in the bar. A second one keeps its place on the Page.
  const end = (i) => ENDS.includes(cells[i].kind) && (cells[i].kind !== 'backToMultiview' || cells.findIndex((c) => c.kind === 'backToMultiview') === i);
  const pinned = nodes.map((node, i) => ({ node, at: ENDS.indexOf(cells[i].kind) })).filter((_, i) => end(i));
  row.replaceChildren(...(phone ? pinned.sort((a, b) => a.at - b.at).map((x) => x.node) : []));
  bar.hidden = !row.children.length;
  const kept = cells.filter((_, i) => !end(i));
  if (!phone || !kept.length) return null;
  const rows = Math.max(...kept.map((c) => c.r + c.rs - 1));
  const cols = Math.max(...kept.map((c) => c.c + c.cs - 1));
  const lay = (r, c) => {
    host.style.gridTemplate = `repeat(${r}, minmax(var(--sode-row-min, auto), 1fr)) / repeat(${c}, minmax(var(--sode-cell-min, 0px), 1fr))`;
    host.style.setProperty('--sode-rows', r);
  };
  lay(rows, cols);
  return source ? wrapCells(host, lay, { rows, cols, items: nodes.map((node, i) => ({ node, cell: cells[i] })).filter((_, i) => !end(i)) }) : null;
}

// A Source Page on a phone: each source is in sight with no sideways scroll. The places on the Page stay while they fit.
function wrapCells(host, lay, { rows, cols, items }) {
  const order = items.toSorted((a, b) => a.cell.r - b.cell.r || a.cell.c - b.cell.c);
  let was = 0;
  return () => {
    const css = getComputedStyle(host);
    const gap = parseFloat(css.columnGap) || 0;
    const min = parseFloat(css.getPropertyValue('--sode-cell-min')) * parseFloat(getComputedStyle(document.documentElement).fontSize);
    if (!host.clientWidth || !(min > 0)) return;
    const n = Math.min(cols, Math.max(1, Math.floor((host.clientWidth + gap) / (min + gap))));
    if (n === was) return;
    was = n;
    const wraps = n < cols;
    lay(wraps ? Math.ceil(items.length / n) : rows, n);
    order.forEach(({ node, cell }, i) => {
      node.style.gridArea = wraps ? `${Math.floor(i / n) + 1} / ${(i % n) + 1}` : `${cell.r} / ${cell.c} / span ${cell.rs} / span ${cell.cs}`;
    });
  };
}

const markIcon = () => {
  const i = icon(PANEL_STATES.connected.icon);
  i.classList.add('sode-panel__mark');
  return i;
};

// Show ID: the number that people see, before the name on its line. It is outside the name's own span, so it stays when
// the text is hidden. In a narrow cell it goes on a line over the name.
const showsId = (cell) => cell.showId === true && (cell.kind === 'source' || cell.kind === 'destination');
function withId(cell, names) {
  const id = showsId(cell) ? names.id(cell) : '';
  if (!id) return nameText(names.of(cell));
  return el('span', 'sode-panel__withid', el('small', 'bl-num sode-panel__id', id), ' ', nameText(names.of(cell), id.length + 1));
}

function paintSource(b, cell, ctx) {
  const { st, env, names } = ctx;
  // The last answer of a router that is down is no confirmation.
  const off = st.view && cellDown({ kind: 'destination', n: st.view.dst }, ctx.down);
  const is = sourceState(st, cell.n, env);
  const s = off && is === 'current' ? 'idle' : is;
  b.dataset.s = s;
  if (s === 'current') b.setAttribute('aria-current', 'true');
  else b.removeAttribute('aria-current');
  if (b._tile) return fillTile(b, cell, ctx);
  fillPlain(b, cell, ctx, withId(cell, names));
}

// The mark keeps its icon while it fades. aria-label is set only while it shows.
function paintResult(b, good) {
  const m = b._mark;
  if (good && m.dataset.result !== good.result) {
    m.replaceChildren(...icon(PANEL_STATES[good.result].icon).childNodes);
    m.dataset.result = good.result;
  }
  b.toggleAttribute('data-landed', !!good);
  m.setAttribute('aria-hidden', String(!good));
  if (good) {
    m.setAttribute('role', 'img');
    m.setAttribute('aria-label', good.word);
  }
}

// --sode-chars is the length of a name, so that a long one gets smaller letters in a cell of a set shape (panels.css). more is
// the room of its ID, in characters. Past 40, small letters help less than a cut.
function nameText(text, more = 0) {
  const n = el('span', 'sode-panel__text bl-clamp-2', text);
  n.style.setProperty('--sode-chars', Math.min(40, Math.max(1, String(text).trim().length + more)));
  return n;
}

// A pip's artwork follows its source, so it is built again on a change of source, and on no other paint (it would blink).
function paintPipArt(b, cell, src, { panel, defaults, uidOf, art }) {
  const drawn = pipArt(panel, cell, src, defaults, uidOf);
  const key = drawn ? `${drawn.art || ''} ${drawn.artB || ''}` : '';
  if (b._artKey !== key) {
    b._art?.remove();
    b._art = drawn && artNode(drawn, art);
    if (b._art) b.prepend(b._art);
    b._artKey = key;
  }
  // Always over the words. With Hide text the pip's name stays.
  paintLabel(b, { ...drawn, labelPos: 'bottom' }, true);
}

// The words and the state of a button on a Multiview Page or a Source Page (paneltile.js).
function fillTile(b, cell, ctx) {
  const t = tileOf(cell, ctx, b._status?.getAttribute('aria-label') || '');
  b.dataset.state = t.state;
  fill(b, ...t.kids);
  sayLabel(b, t.label);
}

const sayLabel = (b, label) => b.getAttribute('aria-label') !== label && b.setAttribute('aria-label', label);

function paintDestination(b, cell, ctx) {
  const { st, env, names, now, panel } = ctx;
  const pip = isPip(panel, cell);
  b.disabled = pip && pipTarget(panel, cell) === null;
  if (!b._down) offWhy(b, offPage(pagesOf(panel), cell));
  b.dataset.s = destinationState(st, cell.n);
  b.dataset.v = st.view?.dst === cell.n ? '1' : '';
  if (b._tile) {
    b.dataset.result = resultShown(st, cell.n, now)?.result || '';
    if (pip) paintPipArt(b, cell, pipFace(cell, ctx).src, ctx);
    return fillTile(b, cell, ctx);
  }
  const shown = resultShown(st, cell.n, now);
  paintResult(b, shown && shown.result !== 'failed' ? shown : null);
  b.dataset.result = shown?.result || '';
  const src = currentOfDestination(st, env, cell);
  fillPlain(b, cell, ctx, withId(cell, names), el('small', 'sode-panel__text', src >= 0 ? names.source(src) : ''));
}

// The words of a cell with the kit's crosspoint look, over the strip of its state.
function fillPlain(b, cell, ctx, ...words) {
  const m = plainMark(cell, ctx);
  b.dataset.state = m?.s || '';
  fill(b, ...words, strip(m));
}

// A cell with one text.
function fillName(b, cell, ctx) {
  if (b._tile) return fillTile(b, cell, ctx);
  if (cell.kind === 'clear') fill(b, el('span', 'sode-panel__text', ctx.names.of(cell)));
  else fillPlain(b, cell, ctx, nameText(ctx.names.of(cell)));
}

function paintPreset(b, cell, ctx) {
  const { st, env } = ctx;
  b.dataset.s = presetState(st, cell, env);
  fillName(b, cell, ctx);
  b.disabled = !env.presets?.has(presetKey(cell.scope, presetName(env, cell)));
  offWhy(b, 'This preset is not available to this panel.');
}

function paintCurrent(b, cell, { st, env, names, down }) {
  const off = st.view && cellDown({ kind: 'destination', n: st.view.dst }, down);
  const src = off ? -1 : currentSource(env, st);
  const label = currentLabel(cell, st.view ? names.destination(st.view.dst) : '');
  fill(b, el('small', 'sode-panel__text', label), el('span', 'sode-panel__text', off ? PANEL_STATES.down.word : src >= 0 ? names.source(src) : ''));
}

function paintName(b, cell, ctx) {
  const t = nameCellText(cell, ctx);
  fill(b, ...(t.caption ? [el('small', 'sode-panel__text', t.caption)] : []), el('span', 'sode-panel__text', t.value));
}

function paintPageCell(b, cell, ctx) {
  const t = pageCellText(cell, { ...ctx, page: ctx.st.page });
  const top = t.caption ? [el('small', 'sode-panel__text', t.caption)] : [];
  // Under the page's title, which is level 1.
  if (t.heading) top.push(el('span', { class: 'sode-panel__text', role: 'heading', 'aria-level': '2' }, t.heading));
  fill(b, ...top, ...t.lines.map((l) => el('span', 'sode-panel__text', l)));
}

// Greyed and unpressable when the press would go nowhere: a disabled or deleted target, or an end without wrap.
function paintNav(b, cell, ctx) {
  const { st, pages = [], wrap = true } = ctx;
  b.disabled = navTarget(pages, st.page, cell, wrap) === null;
  offWhy(b, cell.kind === 'goToPage' ? offPage(pages, cell) : 'There is no other Page this way.');
  if (b._tile) fillTile(b, cell, ctx);
  else fill(b, el('span', 'sode-panel__text', navText(cell, pages)));
}

// Greyed when there is no other Page to go to, or Multiview does nothing.
function paintBack(b, cell, ctx) {
  const { st, panel } = ctx;
  b.disabled = backTarget(panel, st.page, st.trail) === null;
  offWhy(b, multiviewOn(panel) ? 'There is no other Page to go back to.' : 'Multiview is off on this panel.');
  fillTile(b, cell, ctx);
}

function paintUndo(b, cell, ctx) {
  const { st, undo } = ctx;
  const on = undoReady(st, undo);
  b.disabled = !on;
  b.dataset.s = undoState(st);
  fillName(b, cell, ctx);
  offWhy(b, st.busy ? BUSY : undo === null ? 'Nothing to undo.' : undo?.reason || 'Sode has no undo for this panel now.');
}

// The next step of a guard, or ''. asks: a take on a tie line waits for its second Take (panelbuttons.js askTies).
function guardStep({ st, now, asks }) {
  if (st.mode !== 'take') return '';
  if (st.holdAt) return 'Continue to hold';
  if (st.guard === 'hold') return 'Hold to take';
  return asks || guardWaiting(st, now) ? 'Press again' : '';
}

// count is takeCount's (panelrow.js). Beside other words it is apart, in brackets: "Press again 3" would read as an order.
// A caption keeps its place. The step and the count are one line under it, with its room there before it shows. Hide text
// hides the name only. An empty count keeps its room in the phone's bar, which is as high as its text (panels.css).
function takeKids(b, cell, ctx) {
  const { st, count } = ctx;
  const step = guardStep(ctx);
  const own = !!cell.caption || !!b.dataset.hideText;
  const guarded = st.mode === 'take' && st.guard !== 'none';
  b.toggleAttribute('data-two-lines', guarded);
  if (!own && !step) return [el('span', 'sode-panel__text', count ? `Take ${count}` : 'Take')];
  const words = el('span', 'sode-panel__text', own ? cell.caption || 'Take' : step);
  const number = count ? `(${count})` : '';
  if (own && (guarded || step)) return [words, el('small', 'sode-panel__step', step && number ? `${step} ` : step, el('span', 'bl-num', number))];
  return st.mode === 'take' ? [words, el('small', 'bl-num sode-panel__count', number)] : [words];
}

// The reason that a cell is off, as its tip. The row over the cells says it on a press (panelbuttons.js sayWhy).
const offWhy = (b, why) => whyTip(b, b.disabled ? why : '');

// The check shows on the source that a change put on the viewed destination, from here or from anywhere else. It goes
// after RESULT_MS, or at once when the source is no longer current.
function showLanded(grid, { st, env }) {
  const is = seenSource(env, st);
  const src = landedSource(grid.seen, is);
  const moved = grid.seen?.dst !== is.dst || grid.seen?.src !== is.src;
  grid.seen = is;
  if (!moved) return;
  clearTimeout(grid.landedTimer);
  const mark = (n) => grid.cells.forEach((c, i) => c.kind === 'source' && grid.nodes[i].toggleAttribute('data-landed', n >= 0 && c.n === n));
  mark(src);
  if (src >= 0) grid.landedTimer = setTimeout(mark, RESULT_MS, -1);
}

export function paintGrid(grid, ctx) {
  showLanded(grid, ctx);
  const on = armed(ctx.st, ctx.env);
  grid.cells.forEach((cell, i) => {
    const b = grid.nodes[i];
    if (cell.kind === 'source' || cell.kind === 'destination') paintDown(b, cell, ctx.down);
    if (cell.kind === 'source') paintSource(b, cell, ctx);
    else if (cell.kind === 'destination') paintDestination(b, cell, ctx);
    else if (cell.kind === 'preset') paintPreset(b, cell, ctx);
    else if (cell.kind === 'current') paintCurrent(b, cell, ctx);
    else if (cell.kind === 'panelName' || cell.kind === 'instanceName') paintName(b, cell, ctx);
    else if (PAGE_KINDS.includes(cell.kind)) paintPageCell(b, cell, ctx);
    else if (cell.kind === 'clear') fillName(b, cell, ctx);
    else if (cell.kind === 'undo') paintUndo(b, cell, ctx);
    else if (NAV_KINDS.includes(cell.kind)) paintNav(b, cell, ctx);
    else if (cell.kind === 'backToMultiview') paintBack(b, cell, ctx);
    else {
      fill(b, ...takeKids(b, cell, ctx));
      // Sode's own hold and double-press guard, with its own name: the kit's guard script (ADR 0014) is not loaded.
      b.dataset.sodeGuard = ctx.st.holdAt ? 'holding' : guardWaiting(ctx.st, ctx.now) ? 'waiting' : '';
      b.style.setProperty('--wait-ms', `${ctx.st.holdAt ? GUARD_HOLD_MS : GUARD_DOUBLE_MS}ms`);
      b.disabled = !on;
      commitLook(b, true);
      whyTip(b, takeWhy(ctx.st, ctx.env, ctx.panel));
      b.classList.toggle('sode-panel__take--armed', on);
    }
  });
  // Info cells list more than one text, each on its own line. A cell that grows with its words has no height to share.
  const phone = document.documentElement.dataset.layout === 'phone';
  const kept = phone || grid.host.hasAttribute('data-even-rows');
  const named = grid.nodes.filter((_, i) => !PAGE_KINDS.includes(grid.cells[i].kind));
  fitNames(grid.host, named, (b) => b._tile || kept, grid.wrap);
}
