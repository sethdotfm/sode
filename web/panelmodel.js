// A panel's state model: view, stage, arm and Take. No DOM, no clock and no network (test/panelmodel.test.mjs). Every
// function returns a new state. env is the router's answer: { levels, tally: Map(dst -> Map(level -> src)), protectedDsts,
// presets, rights, down: the places of the routers that are down }. The plan is panel-wide, so a Page change leaves the view and staged alone.
import { presetKey, presetName, rightsAllow, fixedDestsOf, envAt } from './panelrules.js';
import { navTarget, landingPage } from './panelnav.js';
import { pagesOf } from './panelpages.js';
import { multiviewOn, pipOf, pipTarget, backTarget, pageRole, openingPage } from './multiviewrules.js';
import { PANEL_STATES } from './statewords.js';
import { levelsOn } from './routerlevels.js';
import { acrossRouters, placeOf } from './routerids.js';

// How long a good Result shows on its destination, and the check of a change that landed on its source.
export const RESULT_MS = 5000;
export const UNDONE_MS = 4000;
export const GUARD_DOUBLE_MS = 1500;
export const GUARD_HOLD_MS = 800;

const fixedView = (fixed) => (fixed.length ? { dst: fixed[0], levels: null } : null);

export function createState(settings = {}) {
  const fixed = fixedDestsOf({ settings });
  return {
    mode: settings.mode || 'take',
    multi: settings.multi !== false,
    levels: settings.levels || null,
    resultText: !!settings.resultText,
    guard: settings.guard === 'hold' || settings.guard === 'double' ? settings.guard : 'none',
    guardAt: 0, // first press of a double-press guard
    holdAt: 0, // start of a hold, 0 when none is running
    fixed: fixed.length ? fixed : null,
    view: fixedView(fixed), // { dst, levels }: levels is the destination cell's own set, null for all
    // The cell whose press gave the view: { view, page, r, c, opens }. opens is the Page that a pip press opened. It is
    // about the present view only while view is that same object (viewedCell).
    viewAt: null,
    staged: [], // [{ dst, src, levels }] in the order staged
    busy: false,
    sent: [], // the staged routes of the take that is out; a press since then only stages
    // The routes pressed while an Instant take is out (panelqueue.js). queuedAt is the newest press.
    queue: [],
    queuedAt: 0,
    answerFailed: false, // the last take or undo failed, was refused or had no answer
    taken: [], // good routes of the last take; the next press ends them (panelrow.js).
    results: {}, // dst -> { result, src, at, error }
    error: null,
    undone: null, // the Undo cell's last finished undo: { routes, failed, at }.
    undoId: null, // set while the plan is a staged undo: the id GET /panels/<id>/undo answered, which Take sends back
    page: '',
    multiviewFrom: '', // the Page of the last pip press, which a reload opens (openingPage)
    trail: [], // the Pages of the pip presses that led here, for Back to Multiview
  };
}

export const showPage = (st, page) => ({ ...st, page });

// A Go to Page, Next Page or Previous Page press. One that goes nowhere (greyed) returns st itself.
export function pressPage(st, cell, pages, wrap) {
  const to = navTarget(pages, st.page, cell, wrap);
  return to === null ? st : openPage(st, to);
}

const openPage = (st, page) => ({ ...st, page, guardAt: 0, holdAt: 0 });

const viewOf = (cell) => ({ dst: cell.n, levels: cell.levels || null });

const viewCell = (st, cell, opens = '') => {
  const view = viewOf(cell);
  return { ...st, view, viewAt: { view, page: st.page, r: cell.r, c: cell.c, opens }, error: null };
};

const before = (trail, page) => (trail.includes(page) ? trail.slice(0, trail.indexOf(page)) : trail);

// null when a Preset, an Undo or nothing gave the view.
const viewedCell = (st) => (st.view && st.viewAt?.view === st.view ? st.viewAt : null);

// A pip press never unstages, so it is not pressDestination. A greyed pip (its Page is deleted or disabled) returns st itself.
export function pressPip(st, cell, panel) {
  const to = pipTarget(panel, cell);
  if (to === null) return st;
  // A Page is in the trail once, so pips that open each other do not make it longer.
  return { ...openPage(viewCell(dropFailed(st, cell.n), cell, to), to), multiviewFrom: st.page, trail: [...before(st.trail, st.page), st.page] };
}

// Back ends the change, so no window is open. viewAt stays: the focus goes to that window (panelbuttons.js).
export function pressBack(st, panel) {
  const to = backTarget(panel, st.page, st.trail);
  return to === null ? st : { ...openPage(st, to), view: null, trail: st.trail.includes(to) ? before(st.trail, to) : [] };
}

// On a Source Page only a pip press changes the pip, so the next source press never goes to another one. With no pip
// viewed there, none is chosen.
const keepPip = (st, next, panel) => (pageRole(panel, st.page).source ? { ...next, view: st.view } : next);

const inSet = (levels, set) => (set ? levels.filter((l) => set.includes(l)) : levels);

// The panel's level subset on the router of env. An empty list means every level.
const panelLevels = (st, env) => {
  const l = levelsOn(st.levels, env.router);
  return l?.length ? l : null;
};

// A take sends the levels the panel, the Source cell and the Destination cell all allow, on the router of dst.
function shared(st, all, srcLevels, dstLevels, dst) {
  const env = envAt(all, placeOf(dst));
  return inSet(inSet(inSet(inSet(env.levels, levelsOn(env.rights?.levels, env.router)), panelLevels(st, env)), srcLevels), dstLevels);
}

// A preset route with blank levels takes those of the cell or the panel. With neither, it takes the router's Default
// levels. An empty Levels box on a Grid panel does the same (gridpanellevels.js otherRouterLevels).
function presetLevels(st, all, it, cell, dst) {
  const env = envAt(all, placeOf(dst));
  if (it.levels?.length) return inSet(env.levels, it.levels);
  return cell.levels || panelLevels(st, env) ? null : (env.defaults ?? null);
}

const quiet = (env) => env.rights?.visibility === 'hidden';

// The first route piece the Rights refuse, as an error, or null. Hidden Visibility makes it quiet.
export function outsideRights(env, src, dst) {
  const what = !rightsAllow(env.rights, 'dsts', dst) ? 'destination' : !rightsAllow(env.rights, 'sources', src) ? 'source' : '';
  return what ? { code: 'outside-rights', what, src, dst, quiet: quiet(env) } : null;
}

// Each source on the routed levels that the panel and the cell send, one time, in level order.
export function sourcesOfDestination(st, all, cell) {
  const env = envAt(all, placeOf(cell.n));
  const row = env.tally.get(cell.n);
  const srcs = inSet(inSet(env.levels, panelLevels(st, env)), cell.levels).map((l) => row?.get(l) ?? -1);
  return [...new Set(srcs.filter((s) => s >= 0))];
}

// The one source on every one of those levels, or -1 when there is none or the levels differ.
export function currentOfDestination(st, all, cell) {
  const srcs = sourcesOfDestination(st, all, cell);
  return srcs.length === 1 ? srcs[0] : -1;
}

export const currentSource = (env, st) => (st.view ? currentOfDestination(st, env, { n: st.view.dst, levels: st.view.levels }) : -1);

// The current source as the last paint saw it. known: a tally came, so a first tally is not a change.
export const seenSource = (env, st) => ({ dst: st.view?.dst ?? -1, src: currentSource(env, st), known: !!st.view && !!env.tally.get(st.view.dst)?.size });

// The source that a change put on the viewed destination, or -1. Another viewed destination is not a change.
export const landedSource = (was, is) => (was?.known && was.dst === is.dst && was.src !== is.src ? is.src : -1);

// The router already has the route on every level it sends; a level with no tally yet counts as different.
export const routed = (env, x) => x.levels.every((l) => env.tally.get(x.dst)?.get(l) === x.src);

// A refusal or a take with no answer has no clock: the next press on a cell that opens no Page ends it.
const fail = (st, error) => ({ ...st, error });

// The server plans a staged undo itself from the take, so it cannot send part of one or one merged with other
// routes. Sent through /takes, its routes would leave the take undoable. A press that changes routes drops it whole.
const dropUndo = (st) => (st.undoId === null ? st : { ...st, staged: [], undoId: null });

// A refused press leaves a staged undo as it was.
const overUndo = (st, press) => {
  const next = press(dropUndo(st));
  return next.error && st.undoId !== null ? { ...st, error: next.error } : next;
};

// The routes a cell shows as pending: what waits for its turn stands in front of what is on its way.
export const pendingRoutes = (st) => (st.queue.length ? [...st.staged.filter((x) => !st.queue.some((q) => q.dst === x.dst)), ...st.queue] : st.staged);

// On its way, or in Instant mode behind one that is: no press is left to send it.
export const isSending = (st, x) => st.busy && (st.mode === 'instant' || st.sent.includes(x));

const queues = (st) => st.busy && st.mode === 'instant';

// A Source or Preset press on an Instant panel whose take is still out. It waits in the queue, and the newest press
// for a destination wins. The routes on their way stay as they are. For their destinations the tally still has the source from before the
// take, so nothing there reads as routed already.
function pressQueued(st, env, now, press) {
  const tally = new Map(env.tally);
  for (const x of st.staged) tally.delete(x.dst);
  const next = press({ ...st, staged: [], undoId: null }, { ...env, tally });
  const own = st.fixed || (st.view ? [st.view.dst] : []);
  const drop = new Set(next.error ? own : [...next.staged.map((x) => x.dst), ...(next.staged.length ? [] : own)]);
  const waiting = st.queue.filter((x) => !drop.has(x.dst));
  if (next.error) return { ...st, queue: waiting, error: next.error };
  const queue = [...waiting, ...next.staged.filter((x) => !st.staged.some((y) => sameRoute(x, y)))];
  return { ...st, queue, queuedAt: now, view: next.view, error: null };
}

// The view and the staged routes have no clock: they stay until a press, a take or Clear ends them.
export function pressDestination(st, cell) {
  st = dropFailed(st, cell.n);
  const waits = (x) => x.dst === cell.n;
  if (st.view?.dst === cell.n && st.queue.some(waits)) return { ...st, queue: st.queue.filter((x) => !waits(x)), error: null };
  const own = !queues(st) && st.staged.some((x) => x.dst === cell.n);
  if (st.view?.dst === cell.n && own) return { ...(st.undoId === null ? unstage(st, cell.n) : dropUndo(st)), error: null };
  return viewCell(st, cell);
}

const sameRoute = (x, y) => y.dst === x.dst && y.src === x.src && String(y.levels) === String(x.levels);

// A second press on a staged source unstages it. Not in Instant mode: only a failed route is staged there, and the press
// is its retry.
const stagedAlready = (st, routes) => st.mode === 'take' && routes.every((x) => st.staged.some((y) => sameRoute(x, y)));

// A refusal on any one fixed destination refuses the whole press. One that already has the source on every level
// the route sends is left out.
function pressSourceFixed(st, cell, env) {
  const routes = [];
  for (const dst of st.fixed) {
    if (env.protectedDsts.has(dst)) return fail(st, { code: 'protected', dst });
    if (acrossRouters(cell.n, dst) && !env.ties) return fail(st, { code: 'across-routers', src: cell.n, dst });
    const denied = outsideRights(env, cell.n, dst);
    if (denied) return fail(st, denied);
    const levels = shared(st, env, cell.levels, null, dst);
    if (!levels.length) return fail(st, { code: 'no-common-levels', src: cell.n, dst });
    const route = { dst, src: cell.n, levels };
    if (!routed(env, route)) routes.push(route);
  }
  const again = stagedAlready(st, routes) && st.staged.length === routes.length;
  return { ...st, staged: again ? [] : routes, error: null };
}

export const pressSource = (st, cell, env, now) =>
  queues(st) ? pressQueued(st, env, now, (s, e) => pressSourceOne(s, cell, e)) : overUndo(st, (s) => pressSourceOne(s, cell, env));

function pressSourceOne(st, cell, env) {
  if (st.fixed) return pressSourceFixed(st, cell, env);
  if (!st.view) return fail(st, { code: 'no-destination' });
  const dst = st.view.dst;
  if (env.protectedDsts.has(dst)) return fail(st, { code: 'protected', dst });
  if (acrossRouters(cell.n, dst) && !env.ties) return fail(st, { code: 'across-routers', src: cell.n, dst });
  const denied = outsideRights(env, cell.n, dst);
  if (denied) return fail(st, denied);
  const levels = shared(st, env, cell.levels, st.view.levels, dst);
  if (!levels.length) return fail(st, { code: 'no-common-levels', src: cell.n, dst });
  // Instant mode sends the take on the press, so only a failed route can still be staged: a new press replaces it.
  const others = st.multi && st.mode === 'take' ? st.staged.filter((x) => x.dst !== dst) : [];
  const route = { dst, src: cell.n, levels };
  const staged = cell.n === currentSource(env, st) || stagedAlready(st, [route]) ? others : [...others, route];
  return { ...st, staged, error: null };
}

// With fixed destinations a Preset keeps only its routes to them.
const presetItems = (st, items) =>
  st.fixed ? items.map((it) => ({ ...it, dsts: it.dsts.filter((d) => st.fixed.includes(d)) })).filter((it) => it.dsts.length) : items;

// A Preset stages every route it holds or none: one refused route refuses the whole preset.
export const pressPreset = (st, cell, env, now, panel) =>
  keepPip(st, queues(st) ? pressQueued(st, env, now, (s, e) => pressPresetOne(s, cell, e)) : overUndo(st, (s) => pressPresetOne(s, cell, env)), panel);

function pressPresetOne(st, cell, env) {
  const name = presetName(env, cell);
  const all = env.presets?.get(presetKey(cell.scope, name));
  if (!all?.length) return fail(st, { code: 'no-preset', name });
  if (!rightsAllow(env.rights, 'presets', env.presetIds?.get(presetKey(cell.scope, name))))
    return fail(st, { code: 'outside-rights', what: 'preset', name, quiet: quiet(env) });
  const items = presetItems(st, all);
  if (!items.length) return fail(st, { code: 'preset-no-fixed', name });
  const dsts = new Set(items.flatMap((it) => it.dsts));
  if (!st.fixed && !st.multi && dsts.size > 1) return fail(st, { code: 'preset-multi', name });
  // Rows with the same source and destination are one route, on the tie lines of the first row (resolvePreset).
  const merged = new Map();
  for (const it of items) {
    for (const dst of it.dsts) {
      if (env.protectedDsts.has(dst)) return fail(st, { code: 'protected', dst });
      const denied = outsideRights(env, it.src, dst);
      if (denied) return fail(st, denied);
      if (acrossRouters(it.src, dst) && !env.ties) return fail(st, { code: 'across-routers', src: it.src, dst });
      const levels = shared(st, env, presetLevels(st, env, it, cell, dst), cell.levels, dst);
      if (!levels.length) return fail(st, { code: 'no-common-levels', src: it.src, dst });
      // A route across routers keeps the preset's tie lines: the panel sends them under its Reserved rule
      // (paneltierules.js storedClash).
      const same = merged.get(`${dst} ${it.src}`);
      if (same) same.levels = [...new Set([...same.levels, ...levels])].sort((a, b) => a - b);
      else merged.set(`${dst} ${it.src}`, { dst, src: it.src, levels, ...(it.ties?.length && acrossRouters(it.src, dst) ? { ties: it.ties } : {}) });
    }
  }
  const routes = [...merged.values()];
  // The fixed set is staged together, so a press replaces the whole plan, as a Source press does.
  if (st.fixed) return { ...st, staged: routes, error: null };
  const taken = new Set(routes.map((x) => x.dst));
  const others = st.multi && st.mode === 'take' ? st.staged.filter((x) => !taken.has(x.dst)) : [];
  return { ...st, staged: [...others, ...routes], view: { dst: routes[0].dst, levels: null }, error: null };
}

export const unstage = (st, dst) => ({ ...st, staged: st.staged.filter((x) => x.dst !== dst) });

export const clear = (st, panel) =>
  keepPip(
    st,
    {
      ...dropFailed(st),
      view: fixedView(st.fixed || []),
      staged: [],
      queue: [],
      undoId: null,
      error: null,
      undone: null,
      guardAt: 0,
      holdAt: 0,
    },
    panel,
  );

export const valid = (st, env, x) => !env.protectedDsts.has(x.dst) && x.levels.length > 0;

const ready = (st, env) => !st.busy && st.staged.length > 0 && st.staged.every((x) => valid(st, env, x));

const downDst = (env, x) => !!env.down?.has(placeOf(x.dst));

// Take goes while one staged route or more can reach its router.
export const armed = (st, env) => st.mode === 'take' && ready(st, env) && !st.staged.every((x) => downDst(env, x));

export const BUSY = 'Sode waits for the answer to the last take.';

// Why Take is off, '' while it is on.
export function takeWhy(st, env, panel) {
  if (armed(st, env)) return '';
  if (st.busy) return BUSY;
  if (st.mode !== 'take') return 'Not used in Instant mode: a press sends the route at once.';
  if (!st.staged.length) return 'Nothing to take: no route is staged.';
  const held = st.staged.find((x) => env.protectedDsts?.has(x.dst));
  if (held) return panel && pipOf(panel, held.dst) ? 'A window with a staged source is protected.' : 'A staged destination is protected.';
  if (!st.staged.every((x) => downDst(env, x))) return 'A staged route has no levels.';
  return st.staged.length > 1 ? 'The router of each staged destination is down.' : 'The router of the staged destination is down.';
}

// ties: the tie lines that a preset stores for the route. bare (paneltierules.js) takes them off before the send.
export const plan = (st) => st.staged.map((x) => ({ src: x.src, dst: x.dst, levels: x.levels, ...(x.ties ? { ties: x.ties } : {}) }));

// The routes to send and the busy state, or null when a press must do nothing. undoId set means the plan is a staged
// undo, sent as POST /panels/<id>/undo so the server marks the take undone.
export const start = (st) => ({
  routes: plan(st),
  undoId: st.undoId,
  state: { ...dropFailed(st), busy: true, sent: st.staged, answerFailed: false, taken: [], error: null, undone: null },
});

export function startTake(st, env) {
  return armed(st, env) ? start(st) : null;
}

// Instant mode: the press that staged the route is the Confirm, so the page calls this right after it. A refused press
// is no Confirm: a route a failed take left staged must not go with it.
export function startInstant(st, env) {
  return st.mode !== 'instant' || st.error || !ready(st, env) ? null : start(st);
}

// Take guards. none: one press goes. double: a second press within GUARD_DOUBLE_MS goes.
// hold: the page calls guardHeld after GUARD_HOLD_MS and guardCancel on release or leave.
export function guardDown(st, now) {
  if (st.guard === 'double') {
    if (st.guardAt && now - st.guardAt <= GUARD_DOUBLE_MS) return { state: { ...st, guardAt: 0 }, go: true };
    return { state: { ...st, guardAt: now }, go: false };
  }
  if (st.guard === 'hold') return { state: { ...st, holdAt: now }, go: false };
  return { state: st, go: true };
}

export function guardHeld(st, now) {
  const go = st.holdAt > 0 && now - st.holdAt >= GUARD_HOLD_MS;
  return { state: go ? { ...st, holdAt: 0 } : st, go };
}

export const guardCancel = (st) => (st.holdAt ? { ...st, holdAt: 0 } : st);

export const guardWaiting = (st, now) => st.guard === 'double' && st.guardAt > 0 && now - st.guardAt <= GUARD_DOUBLE_MS;

const anyFailed = (reply) => (reply.results || []).some((r) => r.result === 'failed');

// A take's and an undo's per-route results, as the /api/v1/takes answer gives them. A Late Result or a router
// refusal arrives as failed.
const resultsOf = (st, reply, now) => {
  const results = { ...st.results };
  for (const r of reply.results || []) results[r.dst] = { result: r.result, src: r.src, at: now, error: r.error || '' };
  return results;
};

// A failed Result has no clock: it stays until the next press on its destination (dst) or on Take (dst undefined).
export function dropFailed(st, dst) {
  const keep = Object.entries(st.results).filter(([d, r]) => r.result !== 'failed' || (dst !== undefined && Number(d) !== dst));
  return keep.length === Object.keys(st.results).length ? st : { ...st, results: Object.fromEntries(keep) };
}

// Connected and Already routes leave the plan; a Failed one stays staged.
export function finishTake(st, reply, now) {
  // By destination and source: a press while the POST was out staged a new route to a destination the take sent.
  const gone = new Set((reply.results || []).filter((r) => r.result !== 'failed').map((r) => `${r.dst}:${r.src}`));
  return {
    ...st,
    busy: false,
    answerFailed: anyFailed(reply),
    taken: st.sent.filter((x) => gone.has(`${x.dst}:${x.src}`)),
    results: resultsOf(st, reply, now),
    staged: st.staged.filter((x) => !gone.has(`${x.dst}:${x.src}`)),
  };
}

// A refused or unanswered undo leaves no plan behind: it is possible that its id is stale, and another Undo press asks afresh.
export const failTake = (st, reason, message) => ({
  ...dropUndo(st),
  busy: false,
  answerFailed: true,
  error: { code: 'refused', reason, message, ...(st.busy && st.error?.unsent ? { unsent: true } : {}) },
});

// The Undo cell. next is GET /panels/<id>/undo's `undo`. It is null when this instance has nothing left to undo, and
// undefined before an answer or when the key lacks the take scope.
export const undoReady = (st, next) => !st.busy && !!next?.allowed;

// An Undo press stages the reverse of the take GET answered, whole and as the server will send it, in place of the
// plan. The Take cell or, in instant mode, the press itself sends it. Pressed again before a Take, it stages the same
// take, since the server marks a take undone only after its undo is sent.
export function pressUndo(st, next, env, panel) {
  if (st.busy) return st;
  if (!next) return fail(st, { code: 'nothing-to-undo' });
  if (!next.allowed) return fail(st, { code: 'refused', message: next.reason });
  const dst = next.routes.find((r) => env.protectedDsts.has(r.dst))?.dst;
  if (dst !== undefined) return fail(st, { code: 'protected', dst });
  const staged = next.routes.map((r) => ({ dst: r.dst, src: r.src, levels: r.levels }));
  const view = st.fixed ? st.view : { dst: staged[0].dst, levels: null };
  return keepPip(st, { ...st, staged, view, undoId: next.id, error: null }, panel);
}

export const undoState = (st) => (st.undoId === null ? 'idle' : 'pending');

// The undo plan goes whatever the results: a failed route leaves its take undoable, so Undo stages it again.
// undone is outside error, so instant mode's next press still goes.
export function finishUndo(st, reply, now) {
  const rs = reply.results || [];
  const undone = { routes: rs.map((r) => ({ src: r.src, dst: r.dst })), failed: rs.filter((r) => r.result === 'failed').map((r) => r.dst), at: now };
  return { ...dropUndo(st), busy: false, answerFailed: anyFailed(reply), results: resultsOf(st, reply, now), undone };
}

// A good undo shows for UNDONE_MS. One that failed shows while a destination still has its failed Result.
export function undoneOf(st, now) {
  const u = st.undone;
  if (!u) return null;
  return (u.failed.length ? u.failed.some((dst) => st.results[dst]?.result === 'failed') : now - u.at <= UNDONE_MS) ? u : null;
}

// The router moved: a stage it now satisfies has nothing left to send. A staged undo stays whole, as the server sends
// it whole (a satisfied route comes back Already).
export function applyTally(st, env) {
  if (st.undoId !== null) return st;
  const staged = st.staged.filter((x) => !routed(env, x));
  return staged.length === st.staged.length ? st : { ...st, staged };
}

export function sourceState(st, n, env) {
  if (!st.view) return 'idle';
  if (st.fixed && pendingRoutes(st).some((x) => x.src === n)) return 'pending';
  // Before current: a press that goes back waits on the source that the tally still has.
  if (st.queue.some((x) => x.dst === st.view.dst && x.src === n)) return 'pending';
  if (currentSource(env, st) === n) return 'current';
  return pendingRoutes(st).some((x) => x.dst === st.view.dst && x.src === n) ? 'pending' : 'idle';
}

// pending while the plan holds every route of the preset, so the cell says it is what is staged.
export function presetState(st, cell, env) {
  const all = env.presets?.get(presetKey(cell.scope, presetName(env, cell)));
  const items = all?.length ? presetItems(st, all) : [];
  if (!items.length) return 'idle';
  return items.every((it) => it.dsts.every((d) => pendingRoutes(st).some((x) => x.dst === d && x.src === it.src))) ? 'pending' : 'idle';
}

export function destinationState(st, n) {
  if (pendingRoutes(st).some((x) => x.dst === n)) return 'staged';
  return st.view?.dst === n ? 'view' : 'idle';
}

export function resultOf(st, dst, now) {
  const r = st.results[dst];
  if (r?.result === 'failed') return r.result;
  // A route staged since then has the cell's marks.
  return r && now - r.at < RESULT_MS && !st.staged.some((x) => x.dst === dst) ? r.result : null;
}

// What a destination shows after a take: the icon's result and word, and the text only when the panel turned it on.
// A failure always has its text. It adds the first part of the server's reason, if any. The rest lists each level and
// does not fit a cell.
export function resultShown(st, dst, now) {
  const result = resultOf(st, dst, now);
  if (!result) return null;
  const { word } = PANEL_STATES[result];
  if (result === 'failed') {
    const why = st.results[dst].error.split(/[:;]/)[0].trim();
    return { result, word, text: why ? `${word}: ${why}` : word };
  }
  return { result, word, text: st.resultText ? word : '' };
}

const sameLevels = (a, b) => String(a || null) === String(b || null);

// The cell of the new copy that view stands for, as { page, cell }, or undefined. at is the pressed cell (viewedCell). The
// same destination can be on two Pages with different levels, so levels never come from a cell that was not pressed.
function cellOfView(pages, view, at) {
  const same = pages.flatMap(({ id, cells }) => cells.filter((c) => c.kind === 'destination' && c.n === view.dst).map((cell) => ({ page: id, cell })));
  const pressed = at && same.find((x) => x.page === at.page && x.cell.r === at.r && x.cell.c === at.c);
  if (pressed) return pressed;
  const alike = same.filter((x) => sameLevels(x.cell.levels, view.levels));
  return alike.find((x) => x.page === at?.page) || alike[0] || (at ? undefined : same[0]);
}

// A live update builds a fresh state; the viewed destination survives it when the new copy still has its cell. pages is
// [{ id, cells }]. A fixed list in the new copy is its own view. The way back survives too, and so does each failure:
// an update is no press.
export function carryView(next, prev, pages) {
  if (prev !== next) {
    const { multiviewFrom, trail, error, taken, results, undone } = prev;
    next = { ...next, multiviewFrom, trail, error, taken, results, undone };
  }
  if (!prev.view || next.fixed) return next;
  const at = viewedCell(prev);
  const hit = cellOfView(pages, prev.view, at);
  if (!hit) return next;
  const view = viewOf(hit.cell);
  return { ...next, view, viewAt: at && { ...at, view, page: hit.page, r: hit.cell.r, c: hit.cell.c } };
}

// next is what carryView gave. The Page stays, unless the update took it away or took the viewed pip away. A person who
// came to a Source Page with no pip stays there. So does the Live Editor, which opens on the Page that you edit.
export function carryPage(next, prev, panel) {
  if (!multiviewOn(panel)) return carryPageOff(next, prev, panel);
  const kept = landingPage(pagesOf(panel), prev.page) === prev.page;
  const lostPip = !!prev.view && !next.view && !pageRole(panel, prev.page).multiview;
  return showPage(next, kept && !lostPip ? prev.page : openingPage(panel, prev.page, next.multiviewFrom));
}

// With Multiview off, Back is greyed. So a person whose pip opened this Page goes back to the Page of that pip, with no
// view but that of a Fixed destination. This happens one time: opens goes, since the Page is then one like any other.
function carryPageOff(next, prev, panel) {
  const pages = pagesOf(panel);
  if (viewedCell(prev)?.opens === prev.page) return showPage({ ...next, view: fixedView(next.fixed || []) }, landingPage(pages, prev.multiviewFrom));
  return showPage(next.viewAt?.opens ? { ...next, viewAt: { ...next.viewAt, opens: '' } } : next, landingPage(pages, prev.page));
}
