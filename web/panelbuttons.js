// The Buttons panel body of a panel run (panelrun.js): cells, the state model, the Undo cell and the hold guard.
// ctx is the run's adapter: { ui, art, embedded, page, id, call, callJSON, post, poll, ready, instance, touched }.
import { el, showNote } from './core.js';
import { envFrom, namesFrom, NO_NAMES, drawnCells, undoMoved, downPlaces, cellDown } from './panelrules.js';
import {
  createState,
  pressDestination,
  pressSource,
  sourceState,
  pressPreset,
  clear,
  dropFailed,
  startTake,
  startInstant,
  finishTake,
  RESULT_MS,
  failTake,
  pressUndo,
  finishUndo,
  applyTally,
  carryView,
  carryPage,
  showPage,
  pressPage,
  pressPip,
  pressBack,
  guardDown,
  guardHeld,
  guardCancel,
  GUARD_HOLD_MS,
  UNDONE_MS,
} from './panelmodel.js';
import { startQueued, expireQueue } from './panelqueue.js';
import { rowSays, takeCount } from './panelrow.js';
import { buildGrid, paintGrid, pinEnds } from './panelview.js';
import { onLayout } from './layout.js';
import { bigScroll } from './bigscroll.js';
import { withDefault, defaultsBy } from './panellook.js';
import { pagesOf, defaultsOn } from './panelpages.js';
import { NAV_KINDS, landingPage, pageIndex, wrapOf } from './panelnav.js';
import { isPip, openingPage, pageRole } from './multiviewrules.js';
import { savedPage, savedMultiview, keepPage } from './pagekeep.js';
import { placeOf } from './routerids.js';
import { tiesOn, crossing, affectedLines } from './paneltierules.js';
import { setTone } from './tones.js';
import { guardNext, byKey } from './pressguard.js';

// The status of a take across routers that waits for its second Take.
const tieAskText = (plan) => `${affectedLines(plan).join('. ')}. Press Take again to send.`;

const UNDO_MOVED = 'Undo target changed. Press again.';

// A pip shows its source's artwork, so its own Default artwork stays off (pipface.js).
const cellsOf = (p, id) => {
  const at = pageIndex(pagesOf(p), id);
  const defaults = defaultsOn(pagesOf(p)[at], defaultsBy(p.artDefaults));
  return drawnCells(p, at).map((c) => (isPip(p, c) ? c : withDefault(c, defaults)));
};
// Every Page, so a live update keeps a Destination viewed on another Page.
const everyPage = (p) => pagesOf(p).map((page, i) => ({ id: page.id, cells: drawnCells(p, i) }));
const stateOf = (p) => {
  const set = p.settings || {};
  return createState({
    mode: set.mode,
    multi: set.multi,
    guard: set.guard,
    resultText: set.resultText,
    levels: set.levels || null, // by router; panelmodel.js reads the list of its router
    fixedDests: set.fixedDests,
  });
};
const hasUndo = (p) => pagesOf(p).some((_, i) => drawnCells(p, i).some((c) => c.kind === 'undo'));

export function buttonsBody(ctx, first) {
  const { ui, art, embedded, id } = ctx;
  let panel = first;
  let holdTimer = 0;
  let stopped = false;
  // The Live Editor's run is no instance, so it neither reads nor writes the browser's saved Page.
  const opened = () => {
    if (embedded) return showPage(stateOf(panel), landingPage(pagesOf(panel), ctx.page));
    const multiviewFrom = savedMultiview(id);
    return { ...showPage(stateOf(panel), openingPage(panel, savedPage(id), multiviewFrom)), multiviewFrom, trail: multiviewFrom ? [multiviewFrom] : [] };
  };
  let st = opened();
  let cells = cellsOf(panel, st.page);
  const notePage = () => {
    if (!embedded) keepPage(id, st.page, st.multiviewFrom);
  };
  notePage();
  let env = { levels: [], tally: new Map(), protectedDsts: new Set() };
  // What env was built from. withEtag gives the same reply objects on a 304, so an unchanged poll keeps env.
  let envOf = [];
  let names = namesFrom({});
  let presets = {};
  // The take this instance's Undo cell would undo (GET /panels/<id>/undo), asked for only while a Page has the cell.
  let undoNext;
  let resultTimer = 0;
  let undoCells = hasUndo(panel);
  const uidOf = (n) => ctx.places().uid(placeOf(n));
  const pipDefaults = () => defaultsBy(panel.artDefaults, uidOf(0));
  let defaults = pipDefaults();
  // A take across routers that waits for its second Take (askTies): the staged routes it was asked for, and its plan.
  let tieAsk = null; // { key, plan }
  // The places of the routers that are down (GET /status), while Sode has two or more.
  let down = new Set();
  const tieKey = (s) => JSON.stringify(s.staged);
  // The reason that the last pressed control is off, for a finger, which gets no tooltip.
  let why = null; // { text, at }
  const sayWhy = (e) => {
    const off = e.target.closest('button:disabled');
    if (!off?.dataset.sodeTip) return;
    why = { text: off.dataset.sodeTip, at: Date.now() };
    render();
  };
  for (const n of [ui.grid, ui.ends]) n?.addEventListener('pointerdown', sayWhy);
  const lead = el('span', 'bl-text-strong');
  const says = el('span', 'bl-text-strong');
  ui.status.replaceChildren(lead, says);

  const render = () => {
    const now = Date.now();
    st = expireQueue(st, now, ctx.ready());
    const asks = !st.busy && tieAsk?.key === tieKey(st);
    const ctxOf = {
      st,
      env,
      names,
      now,
      down,
      panel,
      panelName: panel.name,
      instance: ctx.instance(),
      pages: pagesOf(panel),
      wrap: wrapOf(panel),
      undo: undoNext,
      defaults: defaultsOn(pagesOf(panel)[pageIndex(pagesOf(panel), st.page)], defaults),
      uidOf,
      art,
      asks,
      count: takeCount({ st, cells }),
    };
    paintGrid(grid, ctxOf);
    const row = rowSays({
      ...ctxOf,
      cells,
      places: ctx.places(),
      why: why && now - why.at <= UNDONE_MS ? why.text : '',
      ask: asks ? tieAskText(tieAsk.plan) : '',
      banner: !ui.update.hidden,
      ended: ctx.ended(),
    });
    showNote(lead, row.lead && row.text ? `${row.lead} ` : row.lead);
    const fresh = says.textContent !== row.text;
    showNote(says, row.text);
    ui.status.hidden = !row.lead && !row.text;
    // A phone scrolls a long row. A refusal under a long name must be in sight.
    if (fresh) ui.status.scrollTop = row.text ? says.offsetTop - lead.offsetTop : 0;
    says.classList.toggle('bl-text-strong', row.kind !== 'error');
    ui.status.style.setProperty('--sode-chars', Math.max(1, ui.status.textContent.length));
    ui.status.classList.toggle('sode-panel__status--ok', row.kind === 'ok');
    setTone(ui.status, row.kind, 'text');
  };
  const build = () => {
    const g = buildGrid(ui.grid, panel, st.page, cells, onPress, { down: holdDown, cancel: holdCancel }, art);
    g.wrap = pinEnds(ui.ends, ui.grid, g.nodes, cells, pageRole(panel, st.page).source);
    return g;
  };
  let grid = build();
  // On a phone the grid scrolls sideways past its last column that fits (panels.css).
  const bars = embedded ? null : bigScroll(ui.grid, 'x', 'big', { phone: true });
  const stopLayout = onLayout(() => {
    grid = build();
    render();
  });
  // An unpainted Take cell is enabled and the cells have no text, so paint before the first poll.
  render();

  // A poll and a finished take can both ask; only the newest ask's answer counts, since an older one can come back last.
  let undoAsk = 0;
  async function askUndo() {
    if (!undoCells || stopped) return;
    const ask = ++undoAsk;
    try {
      const next = (await ctx.callJSON(`api/v1/panels/${id}/undo`)).undo;
      if (ask !== undoAsk) return;
      undoNext = next;
      // History's own Undo, another tab or a rename moved the target: Take would only get 409.
      if (st.undoId !== null && !st.busy && undoNext?.id !== st.undoId) st = failTake(st, 'conflict', UNDO_MOVED);
    } catch (e) {
      // A refusal (a key without the take scope) greys the cell; a lost link keeps what it knew.
      if (ask === undoAsk && e.status !== undefined) undoNext = undefined;
    }
    render();
  }

  // A staged undo goes to its own route with the id it was staged from, so the server marks that take undone.
  const takeOpts = (started) =>
    started.undoId !== null
      ? { path: `api/v1/panels/${id}/undo`, body: { id: started.undoId }, finish: finishUndo, word: 'undo', onConflict: UNDO_MOVED }
      : { path: 'api/v1/takes', body: { routes: started.routes }, finish: finishTake, word: 'take' };

  // A take across routers in Take mode: the first Take asks the plan of the Reserved tie lines (paneltierules.js). The
  // status shows what they also change. A second Take with the same routes sends that plan. Instant mode sends with no
  // confirm. tieAsk is declared before the first render.
  async function askTies(started) {
    // This Take is an answer to the last failure.
    st = { ...dropFailed(st), error: null };
    const key = tieKey(st);
    let tiePlan;
    try {
      tiePlan = await ctx.tiePlan(started.routes);
    } catch (e) {
      st = failTake(st, e.code || String(e.status), e.status === undefined ? 'Sode did not answer' : e.message || 'Sode refused the take');
      return render();
    }
    if (tieKey(st) === key && !st.busy) tieAsk = { key, plan: tiePlan };
    render();
  }

  async function send(started) {
    if (!started) return;
    const { path, body, finish, word, onConflict } = takeOpts(started);
    if (word === 'take' && st.mode === 'take' && crossing(body.routes)) {
      if (tieAsk?.key !== tieKey(st)) return void askTies(started);
      body.plan = tieAsk.plan;
    }
    tieAsk = null;
    st = started.state;
    render();
    try {
      // Read st after the await: presses made while the POST is out change it.
      const reply = await ctx.post(path, body, started.routes);
      st = finish(st, reply || {}, Date.now());
      // The page paints each second, so the Result would go up to a second late.
      clearTimeout(resultTimer);
      resultTimer = setTimeout(render, RESULT_MS + 20);
      // History moved, so the old answer names an older take; Undo greys until askUndo answers.
      undoNext = undefined;
    } catch (e) {
      const why = (e.code === 'conflict' && onConflict) || e.message;
      st =
        e.status === undefined
          ? failTake(st, 'network', `Sode did not answer. ${word[0].toUpperCase()}${word.slice(1)} not confirmed.`)
          : failTake(st, e.code || String(e.status), why || `Sode refused the ${word}`);
    }
    // Instant mode: the presses made while this one was out.
    const next = startQueued(st, env, Date.now(), ctx.ready() && !ctx.late() && !stopped);
    if (next) st = next.state;
    if (next?.started) {
      ctx.poll();
      return send(next.started);
    }
    render();
    ctx.poll();
    askUndo();
  }

  function holdCancel() {
    clearTimeout(holdTimer);
    st = guardCancel(st);
    render();
  }
  function holdDown() {
    if (!ctx.ready() || st.guard !== 'hold' || !startTake(st, env)) return;
    st = guardDown(st, Date.now()).state;
    clearTimeout(holdTimer);
    holdTimer = setTimeout(() => {
      const held = guardHeld(st, Date.now());
      st = held.state;
      if (held.go && ctx.ready()) send(startTake(st, env));
      render();
    }, GUARD_HOLD_MS);
    render();
  }

  function onPress(cell) {
    const back = cell.kind === 'backToMultiview';
    const nav = back || NAV_KINDS.includes(cell.kind);
    if (!ctx.ready() && !nav) return;
    ctx.touched();
    why = null;
    st = { ...st, taken: [] };
    // A double tap must not press what comes under the pointer: a pip after Back, a source after a pip.
    if (back) {
      guardNext();
      return showNewPage(pressBack(st, panel));
    }
    if (nav) return showNewPage(pressPage(st, cell, pagesOf(panel), wrapOf(panel)));
    // A failed mark goes on Clear even when the cell's router is down, so it cannot stay for good.
    if (cell.kind === 'clear') st = dropFailed(st);
    if (cellDown(cell, down)) return render();
    if (isPip(panel, cell)) {
      guardNext();
      return showNewPage(pressPip(st, cell, panel));
    }
    const now = Date.now();
    if (cell.kind === 'take') {
      if (st.guard === 'hold' || !startTake(st, env)) return;
      const down = guardDown(st, now);
      st = down.state;
      if (down.go) send(startTake(st, env));
      return render();
    }
    if (cell.kind === 'undo') st = pressUndo(st, undoNext, env, panel);
    else if (cell.kind === 'destination') st = pressDestination(st, cell);
    else if (cell.kind === 'source') {
      st = pressSource(st, cell, env, now);
      if (st.mode === 'take' && sourceState(st, cell.n, env) === 'pending') guardNext(); // a double tap must not unstage it
    } else if (cell.kind === 'preset') st = pressPreset(st, cell, env, now, panel);
    else if (cell.kind === 'clear') st = clear(st, panel);
    else return;
    // Instant mode: a Source, Preset or Undo press is the Confirm.
    if (cell.kind === 'source' || cell.kind === 'preset' || cell.kind === 'undo') {
      const started = startInstant(st, env);
      if (started) return void send(started);
    }
    render();
  }

  function showNewPage(next) {
    if (next === st) return;
    clearTimeout(holdTimer);
    // The new Page's cells are new nodes, so a press by key would drop the focus to the top of the document. A held key
    // does nothing on the cell that gets it.
    const keyed = grid.nodes.includes(document.activeElement) && byKey();
    if (keyed) guardNext();
    st = next;
    notePage();
    cells = cellsOf(panel, st.page);
    grid = build();
    render();
    if (keyed) focusOnPage();
  }

  // The pip that was open, else the first cell that takes a press.
  function focusOnPage() {
    const at = st.viewAt;
    const pip = cells.findIndex((c) => at?.page === st.page && c.r === at.r && c.c === at.c);
    (grid.nodes[pip] || grid.nodes.find((n) => n.matches('button:enabled')))?.focus();
  }

  return {
    render,
    // One poll's answers. nm and pr are null when names were not read again; first is the first poll that reached Sode.
    data({ tally, prot, nm, pr, link, first }) {
      down = downPlaces(link, ctx.places());
      if (nm) {
        names = namesFrom(nm);
        presets = pr;
      }
      const was = env;
      const from = [tally, prot, presets, panel.rights, tiesOn(panel)];
      if (from.some((x, i) => x !== envOf[i])) env = envFrom(...from);
      envOf = from;
      env.down = down;
      st = applyTally(st, env);
      // Each ask walks History, so none runs on a timer; it is possible that History moved while Sode was out of reach.
      if (undoMoved(was, env, undoNext) || first) askUndo();
    },
    // The first names read failed: numbers, not blank cells.
    noNames: () => (names = namesFrom(NO_NAMES)),
    pending: () => ({ staged: st.staged.length > 0 || st.queue.length > 0, busy: st.busy, lost: st.error?.reason === 'network' }),
    // A newer saved copy: rebuild the grid and the state from it, and keep the viewed destination.
    apply(p) {
      clearTimeout(holdTimer);
      panel = p;
      defaults = pipDefaults();
      st = carryPage(carryView(stateOf(p), st, everyPage(p)), st, p);
      notePage();
      cells = cellsOf(p, st.page);
      undoCells = hasUndo(p);
      askUndo();
      grid = build();
      render();
    },
    renamed(changed) {
      render();
      if (changed) askUndo();
    },
    stop() {
      stopped = true;
      clearTimeout(resultTimer);
      clearTimeout(holdTimer);
      stopLayout();
      for (const n of [ui.grid, ui.ends]) n?.removeEventListener('pointerdown', sayWhy);
      bars?.stop();
    },
  };
}
