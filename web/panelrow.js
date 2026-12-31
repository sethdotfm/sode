// What the row over the cells of a Buttons panel says (#panel-status), and the count on its Take. Pure. The order is one
// rule, rowSays: a failure, then a status, then a line that helps. The destination that a press changes stands before
// each of them, since no other text is allowed to hide it.
import { errorText, undoneText, routersDownText } from './panelrules.js';
import { undoneOf, resultShown } from './panelmodel.js';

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

function failure(ctx) {
  const undone = undoneOf(ctx.st, ctx.now);
  return errorText(ctx.st.error, ctx.names) || (undone?.failed.length ? undoneText(undone, ctx.names) : '') || failedElsewhere(ctx);
}

// ctx is paintGrid's with { cells, places, down, why, ask, formOpen, ended }. why: the reason that a pressed control is off.
// ask: what a take on a tie line also changes. formOpen: the Instance name form has the row. Gives { target, text, kind }.
export function rowSays(ctx) {
  const { st, names, now, cells, places, down, why, ask, formOpen, ended } = ctx;
  if (ended) return { target: '', text: '', kind: 'info' };
  const undone = undoneOf(st, now);
  const [kind, text] = [
    ['error', failure(ctx)],
    ['info', why],
    ['info', ask],
    ['ok', undone && undoneText(undone, names)],
    ['error', routersDownText(places, down, cells)],
    ['info', !formOpen && st.mode === 'instant' && has(cells, 'source', 'preset', 'undo') && INSTANT_LINE],
  ].find((x) => x[1]) || ['info', ''];
  return { target: targetText(ctx), text, kind };
}

// The number on Take: how many routes it sends, when that is more than one or this Page does not name one of them. 0 for
// no number.
export function takeCount({ st, cells }) {
  if (st.mode !== 'take') return 0;
  const named = hiddenTargets({ st, cells });
  const unseen = st.staged.some((x) => !onPage(cells, x.dst) && !named.includes(x.dst));
  return st.staged.length > 1 || unseen ? st.staged.length : 0;
}
