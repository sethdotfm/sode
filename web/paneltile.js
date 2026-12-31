// The words and the one state of a button on a Multiview Page and a Source Page (sode-tile, ADR 0015). Pure but for its nodes:
// panelview.js puts them in the button. A state has its own strip at the bottom, whose room is always there.
import { el, icon } from './core.js';
import { sourceState, presetState, currentOfDestination, pendingRoutes, resultShown, isSending, undoState } from './panelmodel.js';
import { cellDown } from './panelrules.js';
import { isPip, pageRole } from './multiviewrules.js';
import { NAV_KINDS, navText } from './panelnav.js';
import { pipFace, pipLabel, lower } from './pipface.js';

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

const RESULT_ICON = { connected: 'check', already: 'equal' };
const waits = (sending, name = '') => ({ s: sending ? 'sending' : 'next', text: (sending ? 'Sending' : 'Next') + name });

// The first that applies is the one that shows: what stops the button, then what waits, then what is.
function destinationMark(cell, ctx, colon) {
  const { st, env, names, now } = ctx;
  const result = resultShown(st, cell.n, now);
  if (result?.result === 'failed') return { s: 'failed', icon: 'x', text: result.text };
  const x = pendingRoutes(st).find((r) => r.dst === cell.n);
  if (x) return waits(isSending(st, x), `${colon} ${names.source(x.src)}`);
  if (env.protectedDsts.has(cell.n)) return { s: 'held', text: 'Protected' };
  return result && { s: 'done', icon: RESULT_ICON[result.result], text: result.text, label: result.word };
}

function markOf(cell, ctx) {
  const { st, env, down, panel } = ctx;
  if (cellDown(cell, down)) return { s: 'down', icon: 'server-off', text: 'Router down' };
  if (cell.kind === 'destination') return destinationMark(cell, ctx, isPip(panel, cell) ? ':' : '');
  if (cell.kind === 'source') {
    const s = sourceState(st, cell.n, env);
    // The last answer of a router that is down is no confirmation.
    if (s === 'current') return cellDown({ kind: 'destination', n: st.view.dst }, down) ? null : { s: 'here', text: 'Showing here' };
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

function strip(mark) {
  if (!mark) return el('span', 'sode-tile__state');
  const i = mark.icon && tileIcon(mark.icon);
  if (i && mark.s === 'down') i.classList.add('bl-icon--error');
  const n = line('sode-tile__state', mark.text, ...(i ? [i] : []), ...(mark.text ? [el('span', 'bl-clamp-2 sode-tile__say', mark.text)] : []));
  return n;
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
  const mark = markOf(cell, ctx);
  const id = cell.showId === true ? names.id(cell) : '';
  const name = names.of(cell);
  const says = mark && lower(mark.label || mark.text);
  let words;
  let label = ariaOf(id ? `${id} ${name}` : name, mark && (mark.s === 'next' || mark.s === 'here' ? mark.text : says), lower(status));
  if (isPip(panel, cell)) {
    const f = pipFace(cell, ctx);
    words = [small(f.id ? `${f.id} ${f.name}` : f.name), large(f.source)];
    label = pipLabel(f, { state: mark?.s === 'next' ? mark.text : says, status });
  } else if (cell.kind === 'destination') {
    const src = currentOfDestination(st, env, cell);
    const source = src >= 0 ? names.source(src) : '';
    words = [...(id ? [small(id)] : []), large(name, 'bl-truncate'), small(source)];
    label = ariaOf(label, source && `current source ${source}`, st.view?.dst === cell.n && 'viewed');
  } else {
    words = [...(id ? [small(id)] : []), large(name)];
  }
  return { state: mark?.s || '', kids: [el('span', 'sode-tile__words', ...words), strip(mark)], label };
}
