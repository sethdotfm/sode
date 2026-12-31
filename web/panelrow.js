// What the row over the cells of a Buttons panel says (#panel-status), and the count on its Take. Pure. The order is one
// rule, rowSays: a failure, then a status, then a line that helps. The destination that a press changes stands before
// each of them, since no other text is allowed to hide it. The line says what Take sends, else what to do next.
import { errorText, undoneText, routersDownText } from './panelrules.js';
import { pagesOf } from './panelpages.js';
import { isPip, pipOf, pageRole } from './multiviewrules.js';
import { undoneOf, resultShown, armed, takeWhy, routed } from './panelmodel.js';

// The words of the Instant hint in sidebarrules.js (test/panelrow.test.mjs).
export const INSTANT_LINE = 'A press sends the route at once.';

const has = (cells, ...kinds) => cells.some((c) => kinds.includes(c.kind));
const onPage = (cells, dst) => cells.some((c) => c.kind === 'destination' && c.n === dst);

// The destinations that a Source press on this Page changes, and that no cell of it shows.
function hiddenTargets({ st, cells }) {
  if (!has(cells, 'source') && !(st.fixed && has(cells, 'preset'))) return [];
  return (st.fixed || (st.view ? [st.view.dst] : [])).filter((dst) => !onPage(cells, dst));
}

const listed = (said) => (said.length > 3 ? `${said.length} destinations: ` : '') + said.join(', ');

// said: the destinations that the rest of the line names.
function targetText(ctx, said = []) {
  const dsts = hiddenTargets(ctx);
  return dsts.every((dst) => said.includes(dst)) ? '' : `Changing ${listed(dsts.map(ctx.names.destination))}.`;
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

// What Take sends. A Take that is off says why. After a failed take the route is still staged, so the line says that first.
function stagedText({ st, panel, cells, names, env, now }) {
  if (st.mode !== 'take' || !st.staged.length) return '';
  const one = (x) => `${names.source(x.src)} to ${names.destination(x.dst)}`;
  if (st.busy) return st.sent.length === 1 ? `Sending: ${one(st.sent[0])}.` : `Sending ${st.sent.length} routes.`;
  const [x, ...more] = st.staged;
  const count = takeCount({ st, cells });
  const what = more.length
    ? `${st.staged.length} routes are staged.`
    : count
      ? `Staged: ${one(x)}.`
      : `${names.source(x.src)} is staged for ${names.destination(x.dst)}.`;
  const failed = st.staged.filter((s) => resultShown(st, s.dst, now)?.result === 'failed').map((s) => names.destination(s.dst));
  const all = failed.length ? `The take to ${listed(failed)} failed. ${what}` : what;
  if (!has(cells, 'take')) return all;
  return `${all} ${armed(st, env) ? `Press Take${count ? ` ${count}` : ''}${failed.length ? ' to try again' : ''}.` : takeWhy(st, env, panel)}`;
}

// Only while the router still shows it there: another person can change it before the next press.
function takenText({ st, names, env }) {
  const [x, ...more] = st.taken;
  if (more.length) return `${st.taken.length} routes taken.`;
  return x && routed(env, x) ? `${names.source(x.src)} is now in ${names.destination(x.dst)}.` : '';
}

function chooseText({ st, panel, cells, names, env }, dsts, windows) {
  if (dsts.length) {
    const held = dsts.find((dst) => env.protectedDsts.has(dst));
    if (held === undefined) return `Choose a source for ${listed(dsts.map(names.destination))}.`;
    return `${names.destination(held)} is protected.${st.fixed ? '' : ` Choose a different ${windows ? 'window' : 'destination'}.`}`;
  }
  if (windows) return 'Choose a window to change.';
  const anywhere = pagesOf(panel).flatMap((p) => p.cells || []);
  return has(cells, 'preset') && !has(anywhere, 'destination') ? 'Choose a preset.' : 'Choose a destination.';
}

// { lead, text }: the next step, and what Take sends or sent. A window with a staged source has no next step but Take.
function stepText(ctx) {
  const { st, panel, cells } = ctx;
  const { multiview, source } = pageRole(panel, st.page);
  const windows = multiview || source;
  if (!windows && st.mode !== 'take') return { lead: targetText(ctx), text: '' };
  const staged = stagedText(ctx);
  const text = staged || takenText(ctx);
  const routes = staged ? st.staged : text ? st.taken : [];
  // A press on a window opens its Page, so a Page of windows alone has none open.
  const chosen = st.fixed || (st.view && (!multiview || has(cells, 'source')) ? [st.view.dst] : []);
  const open = text && st.fixed ? [] : chosen.filter((dst) => !routes.some((x) => x.dst === dst));
  const said = [...open, ...(routes.length === 1 ? [routes[0].dst] : [])];
  const lead = [targetText(ctx, said), open.length || !text ? chooseText(ctx, open, windows) : ''].filter(Boolean).join(' ');
  return { lead, text };
}

const SENDERS = { source: 'a source', preset: 'a preset', undo: 'Undo' };

// Beside windows it names what sends, since a press on a window only opens its Page.
function instantText({ st, panel, cells }) {
  const senders = Object.keys(SENDERS).filter((k) => has(cells, k));
  if (st.mode !== 'instant' || !senders.length) return '';
  if (!cells.some((c) => isPip(panel, c))) return INSTANT_LINE;
  return `A press on ${senders.map((k) => SENDERS[k]).join(' or ')} sends the route at once.`;
}

const pressError = ({ st, panel, names }) => {
  const { multiview, source } = pageRole(panel, st.page);
  return errorText(st.error, names, multiview || source);
};
// A source pressed first is a wrong order and no failure.
const needsChoice = (st) => st.error?.code === 'no-destination' && !st.error.unsent;

function failure(ctx) {
  const undone = undoneOf(ctx.st, ctx.now);
  return (needsChoice(ctx.st) ? '' : pressError(ctx)) || (undone?.failed.length ? undoneText(undone, ctx.names) : '') || failedElsewhere(ctx);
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
  const isDown = routersDownText(places, down, cells);
  const status = [
    ['error', failure(ctx)],
    ['info', needsChoice(st) && pressError(ctx)],
    ['info', why],
    ['info', ask],
    ['ok', undone && undoneText(undone, names)],
    ['error', isDown],
  ].find((x) => x[1]);
  const staged = stagedText(ctx);
  const step = stepText(ctx);
  // A down router can stay down for the whole show, so what Take sends stays beside it.
  if (status) return { lead: status[1] === isDown && staged ? `${step.lead} ${staged}`.trim() : targetText(ctx), text: status[1], kind: status[0] };
  if (banner) return { lead: targetText(ctx), text: staged || instantText(ctx), kind: 'info' };
  return { lead: step.lead, text: [step.text, instantText(ctx)].filter(Boolean).join(' '), kind: 'info' };
}

// The number on Take: how many routes it sends, when that is more than one or this Page does not name one of them. 0 for
// no number.
export function takeCount({ st, cells }) {
  if (st.mode !== 'take') return 0;
  const named = hiddenTargets({ st, cells });
  const unseen = st.staged.some((x) => !onPage(cells, x.dst) && !named.includes(x.dst));
  return st.staged.length > 1 || unseen ? st.staged.length : 0;
}
