// paintGrid is called after every change. The grid holds one state: the last current source it painted (showLanded).
import { el, icon, commitLook, whyTip } from './core.js';
import { artOf, artBOf, artBBadge, cellScale, labelOf, textHidden } from './panellook.js';
import { paintCellColor } from './cellcolor.js';
import { currentLabel, nameCellText, presetKey, presetName, SHOW_KINDS, cellDown } from './panelrules.js';
import { PAGE_KINDS, pageCellText } from './pagecells.js';
import { cellStatus, STATUS_TEXT } from './brokenrules.js';
import {
  sourceState,
  destinationState,
  pendingRoutes,
  presetState,
  currentOfDestination,
  currentSource,
  seenSource,
  landedSource,
  RESULT_MS,
  armed,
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
import { multiviewOn, isPip, pipOf, pipTarget, backTarget } from './multiviewrules.js';
import { pipFace, pipLabel, backLabel, pipArt } from './pipface.js';

const RESULT_ICON = { connected: 'check', already: 'equal', failed: 'x' };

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
// redraw does not touch an idle cell.
function fill(b, ...kids) {
  const now = [...b.childNodes].filter((n) => n !== b._art && n !== b._status && n !== b._down && n !== b._mark);
  if (now.length === kids.length && now.every((n, i) => n.isEqualNode(kids[i]))) return;
  for (const n of now) n.remove();
  b.append(...kids);
}

// A Broken or Name moved cell's status: an icon only, as panel pages show status (docs/panels-design.md). No banner.
function statusIcon(status) {
  if (!status) return null;
  const i = icon(status === 'broken' ? 'unlink' : 'arrow-right-left');
  i.classList.add('bl-icon--warn', 'sode-panel__status-mark');
  i.setAttribute('role', 'img');
  i.setAttribute('aria-label', STATUS_TEXT[status]);
  i.dataset.status = status;
  return i;
}

// A Source or Destination cell on a down router: the mark of a Broken cell's place, and aria-disabled, since a press
// does nothing (panelbuttons.js). The status line names the router.
function paintDown(b, cell, down) {
  const on = cellDown(cell, down);
  if (on === !!b._down) return;
  if (on) {
    b._down = icon('server-off');
    b._down.classList.add('bl-icon--error', 'sode-panel__status-mark', 'sode-panel__status-mark--down');
    b._down.removeAttribute('aria-hidden');
    b._down.setAttribute('role', 'img');
    b._down.setAttribute('aria-label', 'Router down');
    b.append(b._down);
    b.setAttribute('aria-disabled', 'true');
    whyTip(b, 'The router of this cell is down.');
  } else {
    b._down.remove();
    b._down = null;
    b.removeAttribute('aria-disabled');
    whyTip(b, '');
  }
}

// The kit part of each kind; a kind not named is a plain bl-btn.
const CELL_CLASS = {
  source: 'bl-btn bl-xpt bl-xpt--source',
  destination: 'bl-btn bl-xpt bl-xpt--dest',
  take: 'bl-btn bl-btn--commit sode-panel__take',
  ...Object.fromEntries(SHOW_KINDS.map((k) => [k, 'bl-panel'])),
};

// hold is { down(cell), cancel() } for a Take cell with a hold guard: pointer or Enter and Space start it, and a leave ends it.
// art is createArt's answer, for cells with uploaded artwork.
export function buildGrid(host, panel, cells, onPress, hold, art) {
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
    const b = el(
      label ? 'div' : 'button',
      `sode-panel__cell sode-panel__cell--${cell.kind} ${isPip(panel, cell) ? 'sode-pip ' : ''}${CELL_CLASS[cell.kind] || 'bl-btn'}`,
    );
    if (!label) b.type = 'button';
    if (cell.fontSize) b.style.setProperty('--cell-fs', cellScale(cell));
    paintCellColor(b, cell);
    const pip = isPip(panel, cell);
    b._art = pip ? null : artNode(cell, art); // paintPipArt
    if (b._art) b.append(b._art);
    b._status = statusIcon(cellStatus(panel, cell));
    if (b._status) b.append(b._status);
    if (cell.kind === 'source' || cell.kind === 'destination') b.append((b._mark = markIcon()));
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
  return { cells, nodes };
}

// The phone's grid scrolls sideways when its cells do not fit. So its Clear and Take cells go to the bar under it and
// never leave the screen (AGENTS.md: never hide an action). The nodes keep their listeners; buildGrid empties
// the grid only, so the bar is emptied here on each build. The rows and columns that only they held go too, so the
// grid does not scroll to an empty place.
export function pinEnds(bar, host, nodes, cells) {
  if (!bar) return;
  const row = bar.firstElementChild;
  const phone = document.documentElement.dataset.layout === 'phone';
  const end = (i) => cells[i].kind === 'clear' || cells[i].kind === 'take';
  row.replaceChildren(...(phone ? nodes.filter((_, i) => end(i)) : []));
  bar.hidden = !row.children.length;
  const kept = cells.filter((_, i) => !end(i));
  if (bar.hidden || !kept.length) return;
  const rows = Math.max(...kept.map((c) => c.r + c.rs - 1));
  const cols = Math.max(...kept.map((c) => c.c + c.cs - 1));
  host.style.gridTemplate = `repeat(${rows}, 1fr) / repeat(${cols}, minmax(var(--sode-cell-min, 0px), 1fr))`;
  host.style.setProperty('--sode-rows', rows);
}

const markIcon = () => {
  const i = icon('check');
  i.classList.add('sode-panel__mark');
  return i;
};

// Show ID: the number that people see, before the name on its line. It is outside the name's own span, so it stays when
// the text is hidden. In a narrow cell it goes on a line over the name.
const showsId = (cell) => cell.showId === true && (cell.kind === 'source' || cell.kind === 'destination');
const idParts = (cell, names) => {
  const id = showsId(cell) ? names.id(cell) : '';
  return id ? [el('small', 'bl-num sode-panel__id', id), ' '] : [];
};

function paintSource(b, cell, { st, env, names }) {
  const s = sourceState(st, cell.n, env);
  b.dataset.s = s;
  if (s === 'current') b.setAttribute('aria-current', 'true');
  else b.removeAttribute('aria-current');
  const id = idParts(cell, names);
  const name = el('span', 'sode-panel__text', names.of(cell));
  fill(b, id.length ? el('span', 'sode-panel__withid', ...id, name) : name);
}

// The mark keeps its icon while it fades. aria-label is set only while it shows.
function paintResult(b, good) {
  const m = b._mark;
  if (good && m.dataset.result !== good.result) {
    m.replaceChildren(...icon(RESULT_ICON[good.result]).childNodes);
    m.dataset.result = good.result;
  }
  b.toggleAttribute('data-landed', !!good);
  m.setAttribute('aria-hidden', String(!good));
  if (good) {
    m.setAttribute('role', 'img');
    m.setAttribute('aria-label', good.word);
  }
}

// --sode-chars is how many characters a line has, so that a low cell can make a line small enough to show all of it
// (panels.css). more is the room of its icons, in characters. Past 20, small text would help less than an ellipsis.
const fitted = (n, more = 0) => {
  n.style.setProperty('--sode-chars', Math.min(20, Math.max(1, n.textContent.trim().length + more)));
  return n;
};

// A destination's present source (or Protected), and its staged source with an arrow when it has one.
function routeLines({ st, env, names }, cell) {
  const cur = currentOfDestination(st, env, cell);
  const under = env.protectedDsts.has(cell.n) ? 'Protected' : cur >= 0 ? names.source(cur) : '';
  const staged = pendingRoutes(st).find((x) => x.dst === cell.n);
  const lines = [el('small', 'sode-panel__text', under)];
  if (staged)
    lines.push(
      el('small', 'sode-panel__staged sode-panel__text', el('span', 'sode-panel__arrow', '→ '), el('span', 'sode-panel__stagedname', names.source(staged.src))),
    );
  return lines;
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
  b.toggleAttribute('data-hide-text', !!drawn && textHidden(drawn));
}

const stateIcon = (id, label) => {
  const i = icon(id);
  i.removeAttribute('aria-hidden');
  i.setAttribute('role', 'img');
  i.setAttribute('aria-label', label);
  return i;
};

const pipLine = (cls, ...kids) => {
  const icons = kids.filter((k) => typeof k === 'object');
  for (const i of icons) i.classList.add('sode-pip__icon');
  return fitted(el('small', `sode-pip__line bl-truncate ${cls}`.trim(), ...kids), 2 * icons.length);
};
const stagedLine = (f, cls = '') => pipLine(cls, '→ ', f.staged);

// Name small at the top, source large under it (owner, docs/panels-design.md, Multiview). Hide text hides the source's
// words only (sode-panel__text), since the artwork names nothing else.
function paintPip(b, cell, ctx) {
  const f = pipFace(cell, ctx);
  const failed = f.result?.result === 'failed';
  paintResult(b, failed ? null : f.result);
  b.dataset.result = f.result?.result || '';
  paintPipArt(b, cell, f.src, ctx);
  const states = [];
  if (f.staged) states.push(stagedLine(f));
  if (failed) states.push(pipLine('', icon(RESULT_ICON.failed), ' ', f.result.text));
  if (f.held) states.push(pipLine('', stateIcon('lock', 'Protected'), ' Protected'));
  if (f.result?.text && !failed) states.push(pipLine('', f.result.text));
  // A low cell has room for one of them (panels.css): the failure, else the first. The lock is then beside the name.
  const kept = failed && f.staged ? 1 : 0;
  states.forEach((n, i) => n.classList.add(i === kept ? 'sode-pip__state' : 'sode-pip__extra'));
  const marks = [];
  if (f.viewed) marks.push(stateIcon('eye', 'Viewed'), ' ');
  if (f.held && states.length > 1) {
    const lock = stateIcon('lock', 'Protected');
    lock.classList.add('sode-pip__low');
    marks.push(lock, ' ');
  }
  const main = [fitted(el('span', 'sode-pip__source sode-panel__text', el('span', 'bl-clamp-2 sode-pip__cut', f.source))), ...states];
  main.at(-1).classList.add('sode-pip__last');
  fill(b, pipLine('sode-pip__name', ...marks, f.id && `${f.id} `, f.name), ...main);
  const label = pipLabel(f, { down: !!b._down, status: b._status?.getAttribute('aria-label') || '' });
  sayLabel(b, label);
}

const sayLabel = (b, label) => b.getAttribute('aria-label') !== label && b.setAttribute('aria-label', label);

function paintDestination(b, cell, ctx) {
  const { st, env, names, now, panel } = ctx;
  const pip = isPip(panel, cell);
  b.disabled = pip && pipTarget(panel, cell) === null;
  if (!b._down) offWhy(b, offPage(pagesOf(panel), cell));
  b.dataset.s = destinationState(st, cell.n);
  b.dataset.v = st.view?.dst === cell.n ? '1' : '';
  b.classList.toggle('bl-xpt--protected', env.protectedDsts.has(cell.n));
  if (pip) return paintPip(b, cell, ctx);
  const id = idParts(cell, names);
  const name = el(
    'span',
    id.length ? 'sode-panel__withid' : '',
    ...id,
    fitted(el('span', 'sode-panel__text', names.of(cell)), id.length ? names.id(cell).length + 1 : 0),
  );
  const shown = resultShown(st, cell.n, now);
  // A failure is a line of its own with its words. Other Results are the mark in the corner, so the name does not move.
  const good = shown && shown.result !== 'failed' ? shown : null;
  const failed = shown && !good && el('small', 'sode-panel__result sode-panel__result--failed sode-panel__text', icon(RESULT_ICON.failed), ' ', shown.text);
  paintResult(b, good);
  if (good?.text) name.append(' ', el('small', 'sode-panel__result sode-panel__text', good.text));
  b.dataset.result = shown?.result || '';
  const kids = [name, ...routeLines(ctx, cell)];
  if (failed) kids.push(failed);
  fill(b, ...kids);
}

function paintPreset(b, cell, { st, env, names }) {
  b.dataset.s = presetState(st, cell, env);
  fill(b, el('span', 'sode-panel__text', names.of(cell)));
  b.disabled = !env.presets?.has(presetKey(cell.scope, presetName(env, cell)));
  offWhy(b, 'This preset is not available to this panel.');
}

function paintCurrent(b, cell, { st, env, names }) {
  const src = currentSource(env, st);
  const label = currentLabel(cell, st.view ? names.destination(st.view.dst) : '');
  fill(b, el('small', 'sode-panel__text', label), el('span', 'sode-panel__text', src >= 0 ? names.source(src) : ''));
}

function paintName(b, cell, ctx) {
  const t = nameCellText(cell, ctx);
  fill(b, ...(t.caption ? [el('small', 'sode-panel__text', t.caption)] : []), el('span', 'sode-panel__text', t.value));
}

function paintPageCell(b, cell, ctx) {
  const t = pageCellText(cell, { ...ctx, page: ctx.st.page });
  const cap = t.caption ? [el('small', 'sode-panel__text', t.caption)] : [];
  fill(b, ...cap, ...t.lines.map((l) => el('span', 'sode-panel__text', l)));
}

// Greyed and unpressable when the press would go nowhere: a disabled or deleted target, or an end without wrap.
function paintNav(b, cell, { st, pages = [], wrap = true }) {
  b.disabled = navTarget(pages, st.page, cell, wrap) === null;
  offWhy(b, cell.kind === 'goToPage' ? offPage(pages, cell) : 'There is no other Page this way.');
  fill(b, el('span', 'sode-panel__text', navText(cell, pages)));
}

// Greyed when there is no other Page to go to, or Multiview does nothing. With no viewed pip it shows its words only.
function paintBack(b, cell, ctx) {
  const { st, names, panel } = ctx;
  b.disabled = backTarget(panel, st.page, st.trail) === null;
  offWhy(b, multiviewOn(panel) ? 'There is no other Page to go back to.' : 'Multiview is off on this panel.');
  const words = names.of(cell);
  const f = st.view && !b.disabled ? pipFace({ kind: 'destination', n: st.view.dst, levels: st.view.levels }, ctx) : null;
  sayLabel(b, f ? backLabel(words, f) : words);
  if (!f) return fill(b, el('span', 'sode-panel__text', words));
  // In a low cell the arrow takes the place of the words, so the pip and its sources keep their room (panels.css).
  const arrow = icon('arrow-left');
  arrow.classList.add('sode-pip__low');
  // Two lines, since the pips of one multiviewer often differ only at the end of their names.
  const name = fitted(el('small', 'sode-panel__text sode-pip__pip', el('span', 'bl-clamp-2 sode-pip__cut', arrow, f.name)), 2);
  const lines = [pipLine('sode-panel__text', ...(f.held ? [stateIcon('lock', 'Protected'), ' '] : []), f.source)];
  if (f.staged) lines.push(stagedLine(f, 'sode-panel__text'));
  fill(b, el('small', 'sode-panel__text sode-pip__words', words), name, ...lines);
}

function paintUndo(b, cell, { st, names, undo }) {
  const on = undoReady(st, undo);
  b.disabled = !on;
  b.dataset.s = undoState(st);
  fill(b, el('span', 'sode-panel__text', names.of(cell)));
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
const BUSY = 'Sode waits for the answer to the last take.';
const offWhy = (b, why) => whyTip(b, b.disabled ? why : '');

function takeWhy({ st, env, panel }, on) {
  if (on) return '';
  if (st.busy) return BUSY;
  if (st.mode !== 'take') return 'Not used in Instant mode: a press sends the route at once.';
  if (!st.staged.length) return 'Nothing to take: no route is staged.';
  const held = st.staged.find((x) => env.protectedDsts?.has(x.dst));
  if (held) return pipOf(panel, held.dst) ? 'A window with a staged source is protected.' : 'A staged destination is protected.';
  return 'A staged route has no levels.';
}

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
    else if (cell.kind === 'clear') fill(b, el('span', 'sode-panel__text', ctx.names.of(cell)));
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
      whyTip(b, takeWhy(ctx, on));
      b.classList.toggle('sode-panel__take--armed', on);
    }
  });
}
