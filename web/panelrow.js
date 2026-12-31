// What the row over the cells of a Buttons panel says (#panel-status), and the count on its Take. Pure. The order is one
// rule, rowSays: a failure, then a status, then a line that helps. The destination that a press changes stands before
// each of them, since no other text is allowed to hide it. On a Multiview Page and a Source Page the line says what to do.
import { errorText, undoneText, routersDownText } from './panelrules.js';
import { isPip, pipOf, pageRole } from './multiviewrules.js';
import { undoneOf, resultShown, currentSource } from './panelmodel.js';

// The words of the Instant hint in sidebarrules.js (test/panelrow.test.mjs).
export const INSTANT_LINE = 'A press sends the route at once.';

const has = (cells, ...kinds) => cells.some((c) => kinds.includes(c.kind));
const onPage = (cells, dst) => cells.some((c) => c.kind === 'destination' && c.n === dst);

// The destinations that a Source press on this Page changes, and that no cell of it shows.
function hiddenTargets({ st, cells }) {
  if (!has(cells, 'source') && !(st.fixed && has(cells, 'preset'))) return [];
  return (st.fixed || (st.view ? [st.view.dst] : [])).filter((dst) => !onPage(cells, dst));
}

function targetText(ctx) {
  const dsts = hiddenTargets(ctx);
  if (!dsts.length) return '';
  const list = dsts.map(ctx.names.destination).join(', ');
  return dsts.length > 3 ? `Changing ${dsts.length} destinations: ${list}.` : `Changing ${list}.`;
}

// A failed Result shows in its own cell. This is for one with no cell on this Page.
function failedElsewhere({ st, cells, names, now }) {
  const failed = Object.keys(st.results)
    .map(Number)
    .filter((dst) => !onPage(cells, dst) && resultShown(st, dst, now)?.result === 'failed');
  if (!failed.length) return '';
  const why = failed.length === 1 ? resultShown(st, failed[0], now).text.replace(/^Failed(?=:)/, '') : '';
  return `Failed on ${failed.map(names.destination).join(', ')}${why}`;
}

// The next step on a Page of Multiview. With no window open, a Source Page cannot take a source press.
function stepText({ st, panel, cells, names, env, now }) {
  const { multiview, source } = pageRole(panel, st.page);
  if (!multiview && !source) return '';
  const sources = has(cells, 'source');
  if (sources && st.view) {
    const name = names.destination(st.view.dst);
    const result = resultShown(st, st.view.dst, now)?.result;
    const { src } = st.results[st.view.dst] || {};
    // Only while the router still shows it there: another person can change it in the same seconds.
    if ((result === 'connected' || result === 'already') && currentSource(env, st) === src) return `${names.source(src)} is now in ${name}.`;
    return env?.protectedDsts.has(st.view.dst) ? `${name} is protected. Choose a different window.` : `Choose a source for ${name}.`;
  }
  if (multiview) return 'Choose a window to change.';
  return sources ? 'Choose a window first.' : '';
}

const SENDERS = { source: 'a source', preset: 'a preset', undo: 'Undo' };

// Beside windows it names what sends, since a press on a window only opens its Page.
function instantText({ st, panel, cells }) {
  const senders = Object.keys(SENDERS).filter((k) => has(cells, k));
  if (st.mode !== 'instant' || !senders.length) return '';
  if (!cells.some((c) => isPip(panel, c))) return INSTANT_LINE;
  return `A press on ${senders.map((k) => SENDERS[k]).join(' or ')} sends the route at once.`;
}

function failure(ctx) {
  const undone = undoneOf(ctx.st, ctx.now);
  const { multiview, source } = pageRole(ctx.panel, ctx.st.page);
  return errorText(ctx.st.error, ctx.names, multiview || source) || (undone?.failed.length ? undoneText(undone, ctx.names) : '') || failedElsewhere(ctx);
}

// A window has the words of its cell in each text.
const windowNames = (panel, names) => ({ ...names, destination: (dst) => pipOf(panel, dst)?.caption || names.destination(dst) });

// ctx is paintGrid's with { cells, places, down, why, ask, banner, ended }. why: the reason that a pressed control is off.
// ask: what a take on a tie line also changes. banner: the update banner shows. Gives { lead, text, kind, line }.
export function rowSays(all) {
  const ctx = { ...all, names: windowNames(all.panel, all.names) };
  const { st, names, now, cells, places, down, why, ask, banner, ended } = ctx;
  if (ended) return { lead: '', text: '', kind: 'info' };
  const undone = undoneOf(st, now);
  const status = [
    ['error', failure(ctx)],
    ['info', why],
    ['info', ask],
    ['ok', undone && undoneText(undone, names)],
    ['error', routersDownText(places, down, cells)],
  ].find((x) => x[1]);
  const step = status || banner ? '' : stepText(ctx);
  const [kind, text] = status || ['info', instantText(ctx)];
  return { lead: step || targetText(ctx), text, kind };
}

// The number on Take: how many routes it sends, when that is more than one or this Page does not name one of them. 0 for
// no number.
export function takeCount({ st, cells }) {
  if (st.mode !== 'take') return 0;
  const named = hiddenTargets({ st, cells });
  const unseen = st.staged.some((x) => !onPage(cells, x.dst) && !named.includes(x.dst));
  return st.staged.length > 1 || unseen ? st.staged.length : 0;
}
