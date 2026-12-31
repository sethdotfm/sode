// The one state of a Source, Destination, Preset or Undo cell, and the strip at its bottom that says it. The room of the strip
// is always there, so no word moves when a state comes or goes. A button on a Multiview Page and a Source Page also has
// its words from here (sode-tile, ADR 0015). Pure but for its nodes: panelview.js puts them in the button.
import { el, icon } from './core.js';
import { sourceState, presetState, currentOfDestination, pendingRoutes, resultShown, isSending, undoState } from './panelmodel.js';
import { cellDown, presetKey, presetName } from './panelrules.js';
import { isPip, pageRole } from './multiviewrules.js';
import { NAV_KINDS, navText } from './panelnav.js';
import { pipFace, pipLabel, lower } from './pipface.js';
import { PANEL_STATES } from './statewords.js';

const STRIP_KINDS = ['source', 'destination', 'preset', 'undo'];
const PLAIN_KINDS = ['clear', ...NAV_KINDS];

// Back to Multiview has this look on each Page. Take keeps its own, and a cell that takes no press is no button.
export function isTile(panel, page, cell) {
  if (cell.kind === 'backToMultiview') return true;
  const role = pageRole(panel, page);
  return (role.multiview || role.source) && [...STRIP_KINDS, ...PLAIN_KINDS].includes(cell.kind);
}

const tileIcon = (id) => {
  const i = icon(id);
  i.classList.add('sode-tile__icon');
  return i;
};

// text adds to the word of the state, or stands for it.
const mark = (s, text = PANEL_STATES[s].word) => ({ s, icon: PANEL_STATES[s].icon, text });
const waits = (sending, name = '') => {
  const s = sending ? 'sending' : 'next';
  return mark(s, PANEL_STATES[s].word + name);
};

// The first that applies is the one that shows: what stops the button, then what waits, then what is.
function destinationMark(cell, ctx, colon) {
  const { st, env, names, now } = ctx;
  const result = resultShown(st, cell.n, now);
  if (result?.result === 'failed') return mark('failed', result.text);
  const x = pendingRoutes(st).find((r) => r.dst === cell.n);
  if (x) return waits(isSending(st, x), `${colon} ${names.source(x.src)}`);
  if (env.protectedDsts.has(cell.n)) return mark('held');
  return result && { ...mark(result.result, result.text), s: 'done', label: result.word };
}

// A preset with no route that can go: the router of each destination is down.
function presetDown(cell, env, down) {
  const items = cell.kind === 'preset' && down?.size ? env.presets?.get(presetKey(cell.scope, presetName(env, cell))) : null;
  return !!items?.length && items.every((it) => it.dsts.every((n) => cellDown({ kind: 'destination', n }, down)));
}

export function markOf(cell, ctx) {
  const { st, env, down, panel } = ctx;
  if (cellDown(cell, down) || presetDown(cell, env, down)) return mark('down');
  if (cell.kind === 'destination') return destinationMark(cell, ctx, isPip(panel, cell) ? ':' : '');
  if (cell.kind === 'source') {
    const s = sourceState(st, cell.n, env);
    // The last answer of a router that is down is no confirmation.
    if (s === 'current') return cellDown({ kind: 'destination', n: st.view.dst }, down) ? null : mark('here');
    return s === 'pending' ? waits(pendingRoutes(st).some((x) => x.dst === st.view?.dst && x.src === cell.n && isSending(st, x))) : null;
  }
  const staged = cell.kind === 'preset' ? presetState(st, cell, env) : undoState(st);
  return staged === 'pending' ? waits(st.busy) : null;
}

// --sode-chars and --sode-word are the length of the text and of its longest word: a long name gets smaller letters
// (panels.css). Past 40, small letters help less than a cut.
function line(cls, text, ...kids) {
  const words = String(text).trim();
  const n = el('span', cls, ...(kids.length ? kids : [text]));
  n.style.setProperty('--sode-chars', Math.min(40, Math.max(1, words.length)));
  n.style.setProperty('--sode-word', Math.min(20, Math.max(1, ...words.split(/\s+/).map((w) => w.length))));
  return n;
}
const small = (text) => line('sode-tile__name bl-truncate bl-text-muted', text);
const large = (text, cls = 'bl-clamp-2') => line('sode-tile__main', text, el('span', `sode-tile__cut ${cls}`, text));

export function strip(m) {
  if (!m) return el('span', 'sode-tile__state');
  const i = m.icon && tileIcon(m.icon);
  if (i && m.s === 'down') i.classList.add('bl-icon--error');
  return line('sode-tile__state', m.text, ...(i ? [i] : []), ...(m.text ? [el('span', 'bl-clamp-2 sode-tile__say', m.text)] : []));
}

// The state of a cell that has the kit's crosspoint look. Its green fill is the mark of the current source, and the mark in
// its corner has the icon of a good Result.
export function plainMark(cell, ctx) {
  const m = markOf(cell, ctx);
  if (m?.s === 'here') return null;
  return m?.s === 'done' ? m.text && { ...m, icon: '' } : m;
}

const ariaOf = (...parts) => parts.filter(Boolean).join(', ');

// Gives { state, kids, label }. status is the words of a Broken or Name moved mark.
export function tileOf(cell, ctx, status = '') {
  const { st, env, names, panel } = ctx;
  const one = (label, n = large(label)) => ({ state: '', kids: [el('span', 'sode-tile__words', n)], label });
  if (cell.kind === 'backToMultiview') {
    const text = cell.caption || 'Back';
    return one(names.of(cell), line('sode-tile__main sode-tile__back', text, tileIcon('arrow-left'), el('span', 'bl-clamp-2 sode-tile__cut', text)));
  }
  if (PLAIN_KINDS.includes(cell.kind)) return one(NAV_KINDS.includes(cell.kind) ? navText(cell, ctx.pages) : names.of(cell));
  const m = markOf(cell, ctx);
  const id = cell.showId === true ? names.id(cell) : '';
  const name = names.of(cell);
  const says = m && lower(m.label || m.text);
  let words;
  let label = ariaOf(id ? `${id} ${name}` : name, m && (m.s === 'next' || m.s === 'here' ? m.text : says), lower(status));
  if (isPip(panel, cell)) {
    const f = pipFace(cell, ctx);
    words = [small(f.id ? `${f.id} ${f.name}` : f.name), large(f.source)];
    label = pipLabel(f, { state: m?.s === 'next' ? m.text : says, status });
  } else if (cell.kind === 'destination') {
    const src = currentOfDestination(st, env, cell);
    const source = src >= 0 ? names.source(src) : '';
    words = [...(id ? [small(id)] : []), large(name, 'bl-truncate'), small(source)];
    label = ariaOf(label, source && `current source ${source}`, st.view?.dst === cell.n && 'viewed');
  } else {
    words = [...(id ? [small(id)] : []), large(name)];
  }
  return { state: m?.s || '', kids: [el('span', 'sode-tile__words', ...words), strip(m)], label };
}
