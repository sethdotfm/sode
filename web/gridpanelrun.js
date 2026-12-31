// The Grid panel body of a panel run (panelrun.js). It reads and sends only through ctx, the run's /api/v1 adapter.
// So another adapter can drive the same view. ctx is panelrun.js's: { ui, art, embedded, page, id, call, callJSON, post,
// poll, ready, instance, keyed, touched }. The main page's Grid popup (gridpopup.js) is an adapter with no saved panel.
// It gives confirm(routes, { warnings, out, onSent }), asking(), shown(), undo() and onStage(staged) in place of an id and post.
// gridpanelmode.js says which parts the body then has. An adapter's optional pressMode() gives a press policy
// (gridpaneladd.js) or null. A policy takes the presses, and then nothing is staged or sent.
// The rules are pure modules (gridpanel*.js); this file joins them to the DOM.
import { envFrom, namesFrom, NO_NAMES } from './panelrules.js';
import { arrange } from './gridpanelarrange.js';
import {
  createStage,
  restage,
  stageRoutes,
  stagedCount,
  confirmRoutes,
  cancelConfirm,
  dropStaged,
  unstageRoute,
  startSend,
  afterTake,
  stageText,
  stagedEnds,
  resultText,
} from './gridpanelstage.js';
import { createPicks, pickName, pickCount, dropPicks, diagonal, extendPick, dragPick, enterGrid } from './gridpanelpick.js';
import { pieOn, otherRouterLevels } from './gridpanellevels.js';
import { viaOn, viaText } from './viarules.js';
import { otherSources, otherText, stageable, skippedText, refusalText, leftOut, keepLive, leftOutText, leftOutLine, leftOutPart } from './gridpanelrights.js';
import { gridKeyAction, findBoxAction, clearAction, repeats } from './gridpanelkeys.js';
import { guardsAll } from './pressguard.js';
import { sourceJump, holderJump, jumpText } from './gridpaneljump.js';
import { stageUndo, leaveUndo, afterUndo, undoText } from './gridpanelundo.js';
import { createFind, typed, currentMatch, stepMatch, switchMode, clearFind, stepBox } from './gridpanelfind.js';
import { findBoxes } from './gridpanelfindbox.js';
import { planOf, livePlan } from './gridpanelplan.js';
import { gridConfirm } from './gridpanelconfirm.js';
import { focusHome } from './dialogkeys.js';
import { buildGridPanel } from './gridpanelview.js';
import { pinsOf } from './gridpanelwindow.js';
import { CORNER, MOVES, moveCursor, pointOf, cursorAt, barOf, rangeCursor, rangeKind } from './gridpanelcursor.js';
import { isLine, linePairs, lineShown, lineStage } from './gridpanelline.js';
import { lineGestures } from './gridpanelgesture.js';
import { levelTextOf } from './levels.js';
import { el, LINK_DOWN, showNote } from './core.js';
import { editHref } from './panelsrules.js';
import { shortcutList, keyListTab } from './shortcuts.js';
import { restPoint, tapMods, pickNote } from './gridpanelphone.js';
import { onLayout } from './layout.js';
import { gridHead } from './gridpanelheadview.js';
import { crossing, affectedLines } from './paneltierules.js';
import { emptyText } from './gridpanelhead.js';
import { gridPosition } from './gridpanelpos.js';
import { gridArtwork } from './gridpanelartwork.js';
import { gridLevelBox } from './gridpanellevelbox.js';
import { gridEmpty } from './gridpanelempty.js';
import { gridTake } from './gridpaneltake.js';
import { gridParts, crossOk } from './gridpanelmode.js';
import { placeOf, tallyAt } from './routerids.js';
import { setTone } from './tones.js';

const NOTE_MS = 4000;
const UNDO_MOVED = 'The Undo target changed. Press u again.';
// Like the moves, these work in an embedded run only with focus in the grid.
const FIND_KEYS = new Set(['findSrcs', 'findDsts', 'nextMatch', 'prevMatch']);
const sameList = (a, b) => a.length === b.length && a.every((x, k) => x === b[k]);
const sameAxes = (a, b) => sameList(a.srcs, b.srcs) && sameList(a.dsts, b.dsts);

// A focused field or header button keeps its own Enter; the crosspoints are the grid's, the search boxes are not.
const inControl = (grid) => {
  const a = document.activeElement;
  const own = grid.contains(a) && !a.closest('.sode-gridpanel__find');
  return !!a && a !== document.body && !own && a.matches('button, input, select, textarea, a[href], [contenteditable]');
};

export function gridBody(ctx, first) {
  const { ui } = ctx;
  const parts = gridParts(ctx, first);
  const pressMode = () => ctx.pressMode?.() || null;
  let panel = first;
  let st = createStage({ mode: parts.mode });
  let tally = null;
  let env = envFrom({}, {});
  let names = namesFrom({});
  let namesReply = {};
  let drawn = null; // the { full, axes } the view was last given; null makes the next rebuild redraw
  // The last tally and protected replies, and names reply, as text. A 304 replays the same text, so a poll that
  // changed nothing does no work and the tick paints only the status line.
  let dataSig = '';
  // The reply objects behind dataSig. withEtag gives the same objects on a 304, so the poll skips the stringify.
  let dataOf = null;
  let namesSig = '';
  let dirty = true;
  // Picks and other sources use full (gridAxes). The grid shows axes: full less what a Filter hides.
  let axes = { srcs: [], dsts: [] };
  let full = { srcs: [], dsts: [] };
  // A load starts with no search. A live update keeps the search.
  let find = createFind();
  let matches = { srcs: [], dsts: [] }; // findMatches for each box, best first
  let matched = { srcs: new Set(), dsts: new Set() }; // the same, for the paint of each drawn name
  let boxes = null;
  let shownSrcs = new Set();
  let out = []; // staged routes left out (gridpanelrights.js), as of the last render
  let g = null;
  let picks = createPicks();
  let toldPicks = null;
  let toldStaged = null;
  let at = null; // the crosspoint under the cursor, whose press the preview shows
  let cur = CORNER;
  // After a pointer move a scroll moves the cursor to what is under the pointer; after a key it does not.
  let ptr = null; // { x, y } in client px while the pointer leads, else null.
  let keyed = false; // true after a key move: only then can the cursor draw its box on a bar.
  let line = null; // A Drawn line { a, b, keys } in crosspoint units (gridpanelline.js). keys is true for a v line.
  let gest = null;
  let pos = null; // the phone's position strips (gridpanelpos.js)
  // "N staged" in the header: staged routes can be scrolled out of view.
  const count = el('span', 'sode-chip sode-chip--sm sode-gridpanel__count');
  count.id = 'panel-staged';
  count.hidden = true;
  // The panel page's header has its own boxes (gridpanelheadview.js); the Live Editor keeps its own.
  const head = parts.head ? gridHead(ui, count, { onCopy: copyPanel }) : null;
  head?.access(first, !ctx.keyed?.());
  if (!head) ui.head?.querySelector('.sode-panels__spacer')?.before(count);
  let note = { text: '', at: 0 }; // a result or refusal, shown for NOTE_MS
  const noteOf = (text, ok = false) => ({ text, at: Date.now(), ok });
  const phone = () => document.documentElement.dataset.layout === 'phone';
  const takeRow = gridTake(ctx, ui, { onTake: () => openConfirm(), onClear: () => clearStep(clearAction(clearCtx())) });
  let stopped = false;
  const nameArtOf = gridArtwork(
    ctx,
    () => panel,
    () => render(),
    () => stopped,
    () => tally?.router || '',
    (n) => ctx.places?.().uid(placeOf(n)) || '',
  );

  // What the last polls said, for the staged routes that no longer apply.
  const world = () => ({ env, rights: panel.rights, names: namesReply, heldBy: ctx.heldBy });
  const staged = (s, d) => st.staged.filter((x) => x.src === s && x.dst === d).map((x) => x.level);
  const view = {
    get names() {
      return names;
    },
    get levels() {
      return tally?.levels || [];
    },
    levelText: (list) => levelTextOf(list, tally?.levels || [], tally?.levelNumbering),
    pie: (s, d) => pieOn(env, s, d),
    // The Via row of a crosspoint that a tie line feeds, and its words for the tip (viarules.js).
    via: (s, d) => viaOn(env, s, d),
    viaText: (row) => viaText(row, (o) => ctx.viaLabel?.(o) ?? names.source(ctx.places ? ctx.places().id(o.router, o.n) : o.n)),
    staged,
    held: (d) => stagedEnds(st).dsts.has(d),
    heldSrc: (s) => stagedEnds(st).srcs.has(s),
    marks: null, // the press policy's marks and words (gridpaneladd.js) as of the last render
    picked: (kind, n) => picks[kind].includes(n),
    // Filter shows only matches, so only Find marks them. With only a router typed ("B."), a step comes first.
    found: (kind, n) => find.mode === 'find' && matched[kind].has(n) && !(matches[kind].bare && find[kind].at === null),
    leftOut: (s, d) => out.some((r) => r.src === s && r.dst === d),
    protected: (d) => env.protectedDsts.has(d),
    // Who holds a protected destination, when the host knows ({ icon, text, tip, owner }); the Grid popup does.
    hold: (d) => (env.protectedDsts.has(d) && ctx.holdOf?.(d)) || null,
    art: (kind, n) => nameArtOf(kind, n),
    other(d) {
      const o = otherSources(env, d, shownSrcs);
      return { text: otherText(o, names), tip: o.length ? `Not on this panel: ${o.map((x) => names.source(x)).join(', ')}` : '' };
    },
  };

  // Picks hidden by a Filter still count; the downward run uses what shows.
  const diagonalAt = (xp) => diagonal(picks, xp, { srcs: full.srcs, dsts: full.dsts, shownDsts: axes.dsts });
  // A Diagonal skips protected rows.
  const pairsAt = (xp) => stageable(diagonalAt(xp), env).pairs;

  // What release would do: the routes numbered, protected rows skipped, red past the cap.
  const lineDry = () => {
    const pairs = isLine(line.a, line.b) ? linePairs(picks, line.a, line.b, axes, full) : [];
    const r = lineStage(st, pairs, env, pairLevels);
    const skip = new Set(r.skipped);
    return { pairs, kept: pairs.filter((x) => !skip.has(x)), r };
  };

  // Numbered targets only while names are picked; a press with none is the crosspoint itself. A phone has no hover,
  // so with no crosspoint under the cursor the targets show from the picks' rest point.
  const preview = () => {
    if (line) {
      const { kept, r } = lineDry();
      g.line(lineShown(picks, line.a, line.b, axes));
      return g.preview(kept, r.over, r.skipped);
    }
    g.line(null);
    const from = at || (phone() && restPoint(picks, axes, cur));
    const pairs = from && pickCount(picks) && !pressMode() ? pairsAt(from) : [];
    g.preview(pairs, pairs.length > 1 && stageRoutes(st, pairs, pairLevels).st.error?.code === 'cap');
  };

  const render = () => {
    const blank = g && emptyText({ srcs: full.srcs.length, dsts: full.dsts.length, canEdit: panel.canEdit && !ctx.embedded, owner: panel.owner });
    if (!blank) empty.free();
    view.marks = pressMode()?.marks() || null;
    paintLevels();
    dirty = false;
    out = leftOut(st, world());
    if (g) {
      g.paint(view);
      preview();
    }
    const n = stagedCount(st);
    showNote(count, n ? `${n} staged` : '');
    takeRow.paint(
      { mode: st.mode, staged: n, busy: st.busy, canSend: !pressMode() },
      pickNote({ srcs: picks.srcs.length, dsts: picks.dsts.length, staged: n }),
      !!clearAction(clearCtx()),
    );
    // The Grid popup's staged list (gridpopup.js). A new array is a new stage.
    if (ctx.onStage && st.staged !== toldStaged) ctx.onStage((toldStaged = st.staged));
    empty.paint(g, blank, [ui.levels, head?.finds]);
    // The Live Editor (editorlive.js), where the picks are also the lists' selection, and the Grid popup's shield
    // (gridpopshield.js). picks is replaced on every change.
    if (ui.onPicks && picks !== toldPicks) ui.onPicks((toldPicks = picks));
    boxes?.paint(find, countsOf());
    status();
  };
  const empty = gridEmpty(ctx, ui);
  // Results and errors fade on the clock, so the status line is what the tick paints each time. On the panel page's
  // desktop layout they show in the banner (gridpanelheadview.js). A note is new by its time. A state's text goes when
  // the state clears.
  const status = () => {
    const held = stageText(st.error) || refusalText(st.error, names, ctx.holderOf?.(st.error?.dst)) || undoText(st.error) || leftOutText(out, names);
    const fresh = Date.now() - note.at < NOTE_MS && note.text;
    const text = held || fresh || '';
    const ok = !st.error && !!text && note.ok;
    const behind = held && fresh && fresh !== held ? `${note.at}` : undefined;
    const banner = head?.say({ text, kind: ok ? 'ok' : 'error', key: held || `${note.at}`, held: !!held, behind });
    showNote(ui.status, banner ? '' : text);
    ui.status.classList.toggle('sode-panel__status--ok', ok);
    setTone(ui.status, ok ? 'info' : 'error', 'text');
  };
  // The page's Copy: the same copy as /panels and the editor's Save a copy, then the editor opens on it.
  async function copyPanel() {
    try {
      const made = await ctx.callJSON(`api/v1/panels/${ctx.id}/copy`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: '{}' });
      location.assign(editHref(made.id));
    } catch (e) {
      note = noteOf(e.status === undefined ? `${LINK_DOWN} No copy made.` : e.message || 'Copy not saved');
      render();
    }
  }
  // From the run after each poll and every second. New policy marks (the host's fresh()) paint in full.
  const tick = () => (dirty || (pressMode()?.marks() || null) !== view.marks ? render() : status());

  // The view moves its nodes to the new items only when the shown sources or destinations change.
  const rebuild = () => {
    const next = arrange(panel, namesReply, { find, picks, cur, axes });
    matches = next.matches;
    matched = { srcs: new Set(matches.srcs), dsts: new Set(matches.dsts) };
    if (drawn && sameAxes(drawn.full, next.full) && sameAxes(drawn.axes, next.axes)) return;
    drawn = { full: next.full, axes: next.axes };
    ({ cur, axes, full, picks } = next);
    // A line is in display order, so new axes end it.
    if (line) {
      gest?.cancel();
      line = null;
    }
    shownSrcs = new Set(full.srcs);
    at = null;
    const all = { ...axes, srcPins: pinsOf(panel.sources, axes.srcs), dstPins: pinsOf(panel.destinations, axes.dsts) };
    if (g) g.setAxes(all);
    else {
      g = buildGridPanel(ui.grid, all, { onPress, onName, onPoint, onJump });
      g.onDraw(() => ptr && pointAt(ptr.x, ptr.y));
      if (head) pos = gridPosition(g, g.scroll.parentNode, phone);
      boxes = findBoxes(head?.finds || ui.finds || g.head, { onText: findText, onMode: findMode, onStep: findStep });
      gest = lineGestures(g, {
        start: lineStart,
        move: lineMove,
        end: lineEnd,
        cancel: dropLine,
        name: onTouchName,
        span: onSpan,
        spanEnd: () => (spanBase = null),
      });
    }
    setCursor(cur);
  };

  const countsOf = () => {
    const c = (k) => ({ n: matches[k].length, at: matches[k].indexOf(currentMatch(find, k, matches[k])) + 1 });
    return { srcs: c('srcs'), dsts: c('dsts') };
  };

  // Puts the cursor on the current match of a box, on the same row or column, and scrolls to it.
  function toMatch(kind) {
    const k = axes[kind].indexOf(currentMatch(find, kind, matches[kind]));
    if (k < 0 || !g) return;
    ptr = null;
    setCursor(kind === 'srcs' ? { i: cur.i, j: k } : { i: k, j: cur.j });
    g.glide(kind, k);
  }

  function findText(kind, text) {
    find = typed(find, kind, text);
    rebuild();
    toMatch(kind);
    render();
  }

  function findMode() {
    find = switchMode(find);
    rebuild();
    render();
  }

  function findStep(kind, dir) {
    if (!kind || !find[kind].text.trim()) return;
    find = stepMatch(find, kind, matches[kind], dir);
    toMatch(kind);
    render();
  }

  function findBox(kind, act) {
    if (act === 'nextMatch') findStep(kind, 1);
    else if (act === 'prevMatch') findStep(kind, -1);
    else if (act === 'mode') findMode();
    else if (act === 'swap') boxes.input(kind === 'srcs' ? 'dsts' : 'srcs').focus();
    else if (act === 'leave') {
      // Keyboard mode on the found names. An embedded run gets its keys only with focus in the grid.
      keyed = true;
      g.scroll.focus({ preventScroll: true });
      setCursor(cur);
    }
  }

  // The cursor keeps its item (arrange), which a Filter's end can move far out of view.
  function unfind() {
    find = clearFind(clearFind(find, 'srcs'), 'dsts');
    rebuild();
    render();
    g?.reveal(cur);
  }

  // plan is what the confirm showed, or what Take sends with the box off (left: what it left out). An Undo goes to
  // its own route with the id it was staged from, so the server marks that take undone.
  async function send(plan) {
    const { routes, undoId } = plan;
    const undo = undoId !== undefined;
    const word = undo ? 'undo' : 'take';
    // An Undo answer asked before this send names the take before it.
    undoAsk++;
    st = startSend(st);
    render();
    let failed = null;
    try {
      const reply = await (undo ? ctx.post(`api/v1/panels/${ctx.id}/undo`, { id: undoId }, routes) : ctx.post('api/v1/takes', { routes, plan: plan.tie }));
      const bad = (reply?.results || []).filter((r) => !r.ok);
      const n = (reply?.results || routes).length;
      note = bad.length
        ? noteOf(`${undo ? 'Undo' : 'Take'} failed on ${[...new Set(bad.map((r) => names.destination(r.dst)))].join(', ')}`)
        : noteOf(`${resultText(n, undo)}${plan.left ? `. ${plan.left}` : ''}`, !plan.left);
    } catch (e) {
      failed =
        e.status === undefined
          ? `No answer from Sode. Check History for the ${word}.`
          : (undo && e.code === 'conflict' && UNDO_MOVED) || e.message || `Sode refused the ${word}`;
    }
    st = undo ? afterUndo(st, failed) : afterTake(st, failed);
    render();
    ctx.poll();
  }

  // Each ask walks History, so u asks one time for each press. Only the newest ask's answer counts, and only while nothing
  // else is in progress.
  let undoAsk = 0;
  async function pressUndo() {
    if (!parts.panelUndo) return ctx.undo?.();
    if (!confirm || st.busy || !ctx.ready()) return;
    ctx.touched();
    const ask = ++undoAsk;
    let next;
    let failed = null;
    try {
      next = (await ctx.callJSON(`api/v1/panels/${ctx.id}/undo`)).undo;
    } catch (e) {
      failed = e;
    }
    if (ask !== undoAsk || stopped || st.busy || !ctx.ready() || confirm.isOpen()) return;
    if (failed) {
      note = noteOf(failed.status === undefined ? 'Sode did not answer' : failed.message || 'Sode refused the Undo');
      return render();
    }
    const staged = st.undoId === null ? stagedCount(st) : 0;
    const tried = stageUndo(st, next, env);
    if (tried.error || !staged) return takeUndo(next);
    confirm.open({ verb: 'undo', replace: staged, next });
    render();
  }

  // Instant mode holds nothing staged, so its Undo confirm opens at once.
  function takeUndo(next) {
    st = stageUndo(st, next, env);
    render();
    if (!st.error && st.mode === 'instant') openConfirm();
  }

  const box = gridLevelBox(
    ui,
    () => tally,
    () => panel,
    () => {
      paintLevels();
      ctx.onLevels?.(box.value());
    },
  );
  const paintLevels = () => {
    const words = levelTextOf(pressLevels(), tally?.levels || [], tally?.levelNumbering);
    head?.paintLevels(words);
    ctx.paintLevels?.(words);
  };
  const pressLevels = () => box.levels();
  // A route takes the levels of the router of its destination (gridpanellevels.js otherRouterLevels).
  const pairLevels = ({ dst }) => {
    const place = placeOf(dst);
    return place ? otherRouterLevels(pressLevels(), box.empty(), tallyAt(tally, place), panel.rights, panel.settings) : pressLevels();
  };

  const confirm =
    parts.ownConfirm && document.getElementById('confirm')
      ? gridConfirm({
          tally: () => tally,
          settings: () => panel.confirm,
          live: (plan) => livePlan(plan, world(), names, tally),
          onTake: (plan) => (plan.replace ? takeUndo(plan.next) : send(plan)),
          onClose: () => {
            st = cancelConfirm(st);
            render();
          },
        })
      : null;
  // The page's own Confirm is open (the Grid popup): that page has the keys.
  if (parts.ownConfirm && !ctx.embedded) focusHome(() => g?.scroll);
  const asking = () => !!confirm?.isOpen() || !!ctx.asking?.();

  // Routes that no longer apply are left out with the reason and dropped here. With the box off (st.ask false), this
  // is the Confirm and sends at once; Instant mode always asks.
  function openConfirm() {
    if (!parts.ownConfirm) return askPage();
    if (!confirm || st.busy) return;
    const ask = st.ask || st.mode === 'instant';
    // The server sends an Undo whole, so nothing is left out of it here.
    if (st.undoId !== null) {
      const routes = confirmRoutes(st);
      if (!ask) return send({ routes, undoId: st.undoId });
      return confirm.open({ ...planOf(routes, names, tally), verb: 'undo', routes, undoId: st.undoId });
    }
    const was = leftOut(st, world());
    st = keepLive(st, world());
    const routes = confirmRoutes(st);
    if (routes && !ask) return send({ routes, left: leftOutText(was, names) });
    if (routes) openTake({ ...planOf(routes, names, tally), routes, stage: st, was });
    else if (was.length) note = noteOf(leftOutText(was, names));
    render();
  }

  // A take across routers asks the plan of its Reserved tie lines first, so the confirm shows what they also change
  // (paneltierules.js). A press while the plan is on its way drops it.
  async function openTake(plan) {
    if (!crossing(plan.routes) || !ctx.tiePlan) return confirm.open(plan);
    const was = st.staged;
    let tie;
    try {
      tie = await ctx.tiePlan(plan.routes);
    } catch (e) {
      note = noteOf(e.status === undefined ? 'Sode did not answer' : e.message || 'Sode refused the take');
      return render();
    }
    if (stopped || st.staged !== was || st.busy || !ctx.ready() || confirm.isOpen()) return;
    confirm.open({ ...plan, tie, tieFor: JSON.stringify(plan.routes), also: affectedLines(tie) });
    render();
  }

  // With no saved panel, the page's Confirm sends the routes. They stay staged until the page sends them.
  function askPage() {
    if (st.busy || asking()) return;
    const was = leftOut(st, world());
    st = keepLive(st, world());
    const routes = confirmRoutes(st);
    if (routes) {
      const sent = st.staged;
      ctx.confirm(routes, {
        warnings: was.map((r) => leftOutLine(r, names)),
        out: was.map((r) => leftOutPart(r, names)),
        onSent() {
          if (st.staged !== sent) return;
          st = afterTake(st, null);
          render();
        },
      });
    } else if (was.length) note = noteOf(leftOutText(was, names));
    render();
  }

  // A press policy takes the press: true when there is one. An Alt-click or an open Confirm adds nothing. A policy with
  // picks set (capturePolicy) leaves the names to the picks.
  const ownsNames = () => !!pressMode() && !pressMode().picks;
  function policyPress(kind, n, e) {
    const m = pressMode();
    if (kind !== 'xp' && !ownsNames()) return false;
    if (m && !e?.altKey && !asking()) say(m.press(kind, n, { levels: pressLevels(), tally: env.tally, srcs: shownSrcs, dsts: full.dsts }));
    return !!m;
  }
  // A result as a press's own note; the host's too (the Grid popup's Add).
  function say({ text, ok }) {
    note = noteOf(text, ok);
    render();
  }

  function onPress(xp, e) {
    if (policyPress('xp', xp, e)) return;
    if (!ctx.ready() || st.busy || asking()) return;
    if (e?.altKey) return unstageAt(xp);
    ctx.touched();
    st = keepLive(leaveUndo(st), world());
    const all = diagonalAt(xp);
    const { pairs, err } = stageable(all, env);
    if (err) {
      st = { ...st, error: err };
      return render();
    }
    const r = stageRoutes(st, pairs, pairLevels);
    st = r.st;
    const keep = new Set(pairs);
    const skipped = all.filter((x) => !keep.has(x));
    afterStage(r, st.error ? '' : skippedText(skipped, names));
  }

  // After a press or a line. skip names the protected rows it left out. An Instant send writes its own banner when
  // it answers, so skip goes with the send.
  function afterStage(r, skip) {
    if (r.send) return send({ routes: r.send, left: skip });
    if (skip) note = noteOf(skip);
    render();
    if (r.confirm) openConfirm();
  }

  // Alt-click or Delete on a staged crosspoint: only that route goes. Clear and Esc drop them all.
  function unstageAt(xp) {
    if (!view.staged(xp.src, xp.dst).length) return;
    ctx.touched();
    st = unstageRoute(leaveUndo(st), xp);
    render();
  }

  const canStage = () => ctx.ready() && !st.busy && !asking() && !pressMode();

  function lineStart(a) {
    if (!canStage()) return gest.cancel();
    ctx.touched();
    line = { a, b: a, keys: false };
    // A full render, so the Clear button can drop the line.
    render();
  }

  function lineMove(b) {
    if (!line) return;
    line = { ...line, b };
    preview();
  }

  function lineEnd(b) {
    if (!line) return;
    line = { ...line, b };
    stageLine();
  }

  function dropLine() {
    if (!line) return;
    line = null;
    render();
  }

  // Esc and the Clear button: act is clearAction's.
  function clearCtx() {
    return { line: !!line, picks: pickCount(picks), staged: st.staged.length };
  }
  function clearStep(act) {
    if (act === 'unline') {
      gest?.cancel();
      dropLine();
    } else if (act === 'unpick') {
      picks = dropPicks(picks);
      render();
    } else if (act === 'drop') {
      st = dropStaged(st);
      render();
    }
  }

  // Release, or Space in v mode. A line that ends on its start row stages nothing.
  function stageLine() {
    if (!canStage()) return dropLine();
    st = keepLive(leaveUndo(st), world());
    const { pairs, r } = lineDry();
    line = null;
    if (!pairs.length) return render();
    st = r.st;
    afterStage(r, st.error ? '' : skippedText(r.skipped, names));
  }

  const centre = (c) => ({ x: c.j + 0.5, y: c.i + 0.5 });

  // A long-press on a name adds the range from the last pick, as a Shift-click does; a double-tap jumps, as a
  // right-click does.
  function onTouchName(kind, n, how) {
    if (how === 'long') onName(kind, n, { shiftKey: true });
    else onJump(kind, n);
  }

  // A mouse drag along a bar. spanBase is the picks at the press. An edge scroll can pass many names in one frame,
  // so the paint waits for the next frame.
  let spanBase = null;
  let spanFrame = 0;
  function onSpan(kind, from, to, add) {
    if (!ctx.ready() || ownsNames()) return;
    spanBase ??= picks;
    picks = dragPick(spanBase, kind, from, to, add, axes[kind]);
    spanFrame ||= requestAnimationFrame(() => {
      spanFrame = 0;
      if (!stopped) render();
    });
  }

  function onName(kind, n, e) {
    if (policyPress(kind, n)) return;
    if (!ctx.ready()) return;
    // A finger has no modifier keys on any layout, so a touch tap adds or removes too.
    picks = pickName(picks, kind, n, tapMods(e, phone() || e.pointerType === 'touch'), axes[kind]);
    render();
  }

  function setCursor(c) {
    cur = c;
    // The box on a bar is for the keys only; while the pointer leads, the ring and the name outlines are enough.
    g.cursor(c, keyed);
    onAt(pointOf(c, axes));
  }

  // A scroll calls this again with the last pointer place, so the cursor marks the crosspoint a click would hit.
  function pointAt(x, y) {
    const c = g.cellAt(x, y);
    if (c && (c.i !== cur.i || c.j !== cur.j)) setCursor(c);
  }

  function onPoint(x, y) {
    ptr = { x, y };
    keyed = false;
    pointAt(x, y);
  }

  const dims = () => ({ rows: axes.dsts.length, cols: axes.srcs.length, page: g.page() });
  // A jump moves the cursor as a key does. r is from gridpaneljump.js. held: the axis that does not scroll (g.jump).
  function jumped(r, held) {
    if (!r || !g) return;
    if (r.c) {
      ptr = null;
      setCursor(r.c);
      g.jump(r.c, held);
    } else {
      note = noteOf(jumpText(r, names, tally?.levels || []));
      render();
    }
  }
  const jumpFrom = (c, from) => sourceJump(c, axes, env, pressLevels(), full.srcs, from);

  // Right-clicks on one name step on from the last one: a source through its destinations, a destination through its
  // sources. The pointer on the name moves the cursor off that crosspoint. The name stays under the pointer.
  let lastStep = null; // { kind, src, dst } of the last right-click step
  function onJump(kind, n) {
    // A right-click on a staged crosspoint unstages it, as Alt-click does; anywhere else it jumps.
    if (kind === 'xp' && view.staged(n.src, n.dst).length) return canStage() && unstageAt(n);
    const step = (r, held) => {
      lastStep = r?.c ? { kind: held, src: axes.srcs[r.c.j], dst: axes.dsts[r.c.i] } : null;
      jumped(r, held);
    };
    if (kind !== 'srcs') {
      const dst = kind === 'xp' ? n.dst : n;
      const from = lastStep?.kind === 'dsts' && lastStep.dst === dst ? lastStep.src : null;
      return step(jumpFrom({ i: axes.dsts.indexOf(dst), j: kind === 'xp' ? axes.srcs.indexOf(n.src) : -1 }, from), 'dsts');
    }
    const j = axes.srcs.indexOf(n);
    const on = lastStep?.kind === 'srcs' && lastStep.src === n;
    step(holderJump({ i: on ? axes.dsts.indexOf(lastStep.dst) : cur.j === j ? cur.i : -1, j }, axes, env), 'srcs');
  }

  function moveTo(move) {
    ptr = null;
    let next = moveCursor(cur, move, dims());
    // A v line stays on the crosspoints.
    if (line?.keys) next = { i: Math.max(0, next.i), j: Math.max(0, next.j) };
    else next = enterGrid(cur, next, picks, axes);
    setCursor(next);
    if (move === 'corner') g.scroll.scrollTo(0, 0);
    else g.reveal(cur);
    if (line?.keys) lineMove(centre(cur));
  }

  // Space, x and Shift moves on a bar: the same picks as a click, a Cmd-click and a Shift-click.
  function pickAt(act) {
    const ranged = act.startsWith('range:');
    const kind = ranged ? rangeKind(cur, act.slice('range:'.length)) : barOf(cur);
    const name = (c) => cursorAt(c, axes)[kind === 'srcs' ? 'src' : 'dst'];
    if (!ctx.ready() || !g || (kind !== 'srcs' && kind !== 'dsts')) return;
    if (ownsNames()) return ranged || policyPress(kind, name(cur));
    if (act === 'pick' || act === 'add') picks = pickName(picks, kind, name(cur), { toggle: act === 'add' }, axes[kind]);
    else {
      const from = name(cur);
      ptr = null;
      setCursor(rangeCursor(cur, act.slice('range:'.length), dims()));
      g.reveal(cur);
      picks = extendPick(picks, kind, from, name(cur), axes[kind]);
    }
    render();
  }

  function onAt(xp) {
    if (at?.src === xp?.src && at?.dst === xp?.dst) return;
    at = xp;
    // Only the preview: a full paint on each pointer move is too slow on a large grid.
    if (g && (pickCount(picks) || g.previewing())) preview();
  }

  // The key list (shortcuts.js). An embedded run has none.
  const keyList =
    parts.keyList && document.getElementById('keys')
      ? shortcutList({ keyMode: () => false, fromHistory: () => false, enterKeys() {}, focusFirst: () => document.activeElement?.blur() })
      : null;
  // As on the main page (desktopkeys.js): Esc and ? close it, and Tab stays in the list.
  function listKey(e) {
    e.stopPropagation();
    if (e.key === 'Escape' || e.key === '?' || gridKeyAction(e, {}) === 'keys') {
      e.preventDefault();
      keyList.close(true);
    } else if (e.key === 'Tab') keyListTab(e);
  }

  const onKey = (e) => {
    // The Grid popup stays alive while it is closed, to keep its state. Then the main page has every key.
    if (ctx.shown && !ctx.shown()) return;
    // The editor's list drawer beside the Live Editor (editorlive.js) keeps every key of its own.
    if (ui.aside?.contains(e.target)) return;
    if (confirm?.isOpen()) return confirm.key(e);
    if (ctx.asking?.()) return;
    if (keyList?.shown()) return listKey(e);
    // The Offline cover blocks the grid's keys as it blocks the mouse, also for the time after it goes (panelwait.js).
    if (ui.offline && (!ui.offline.hidden || guardsAll())) return;
    // A dialog over the run (the editor's Icon library) keeps its keys; dialogkeys.js stops them only at its root. The
    // Grid popup is itself the kit's backdrop, so its own run is not under a dialog.
    const over = e.target.closest?.('.bl-modal-backdrop:not([hidden])');
    if (over && !over.contains(ui.grid)) return;
    // The page lock's sign-in and dialogs handle their keys first.
    if (e.defaultPrevented) return;
    // The Live Editor's own keys (editorlivemenu.js): editor undo, the rows clipboard and the Smart menu win over the run's.
    if (ui.editKey?.(e, { bar: barOf(cur), inControl: inControl(ui.grid), line: !!line })) return;
    // A search box's own keys come before the grid's, so Esc there leaves the box and does not drop picks.
    const box = boxes?.kindOf(e.target);
    if (box) {
      const boxAct = findBoxAction(e);
      if (!boxAct) return;
      e.preventDefault();
      e.stopPropagation();
      return findBox(box, boxAct);
    }
    const finding = stepBox(find) !== null;
    // Only the Levels box: other fields (the instance name, the editor's) keep their own Esc.
    const inField = !!document.activeElement && document.activeElement.id === 'panel-lvl';
    const act = gridKeyAction(e, {
      staged: st.staged.length,
      picks: pickCount(picks),
      inControl: inControl(ui.grid),
      inField,
      bar: barOf(cur),
      finding,
      line: !!line,
      canSend: !pressMode(),
    });
    // A phone has no key list. With no saved panel, Esc never drops the staged routes: they stay for the page's list.
    if (!act || (act === 'keys' && (!keyList || phone())) || (act === 'drop' && !parts.panel)) return;
    const moves =
      MOVES.has(act) ||
      act === 'pick' ||
      act === 'add' ||
      act.startsWith('range:') ||
      ['press', 'line', 'jump', 'step', 'undo', 'unstage'].includes(act) ||
      FIND_KEYS.has(act);
    // In the Live Editor the editor keeps its keys; the grid's moves work only with focus in the grid.
    if (moves && ctx.embedded && !ui.grid.contains(document.activeElement)) return;
    // Also stops a focused crosspoint button's own click on Space, which would press it a second time.
    e.preventDefault();
    e.stopPropagation();
    if (e.repeat && !repeats(act)) return;
    keyed = true;
    if (MOVES.has(act)) {
      if (g) moveTo(act);
    } else if (act === 'pick' || act === 'add' || act.startsWith('range:')) pickAt(act);
    else if (act === 'keys') keyList.open();
    else if (act === 'press') {
      if (line) return stageLine();
      const xp = pointOf(cur, axes);
      if (xp && g) onPress(xp);
    } else if (act === 'line') {
      if (pointOf(cur, axes) && canStage()) {
        ctx.touched();
        line = { a: centre(cur), b: centre(cur), keys: true };
        render();
      }
    } else if (act === 'leave') {
      document.activeElement.blur();
      g?.scroll.focus({ preventScroll: true });
    } else if (act === 'unline' || act === 'unpick' || act === 'drop') clearStep(act);
    else if (act === 'unfind') unfind();
    else if (act === 'unstage') {
      const xp = pointOf(cur, axes);
      if (xp && canStage()) unstageAt(xp);
    } else if (act === 'jump') jumped(jumpFrom(cur));
    else if (act === 'step') jumped(holderJump(cur, axes, env));
    else if (act === 'undo') pressUndo();
    else if (act === 'confirm') openConfirm();
    else if (act === 'levels') {
      const i = document.getElementById('panel-lvl');
      i?.focus();
      i?.select();
    } else if (act === 'findSrcs' || act === 'findDsts') {
      const i = boxes?.input(act === 'findSrcs' ? 'srcs' : 'dsts');
      i?.focus();
      i?.select();
    } else if (act === 'nextMatch') findStep(stepBox(find), 1);
    else if (act === 'prevMatch') findStep(stepBox(find), -1);
  };
  // Capture, so the grid's keys come before the page's own handlers.
  document.addEventListener('keydown', onKey, true);
  // The Live Editor moves the picks and the cursor to names after it edits its lists, and places its Smart menu at the
  // cursor's name.
  ui.useRun?.({
    pick(kind, ns) {
      const shown = ns.filter((n) => axes[kind].includes(n));
      picks = { ...dropPicks(picks), [kind]: shown, anchor: { srcs: null, dsts: null, [kind]: shown[0] ?? null } };
      const k = axes[kind].indexOf(shown[0]);
      if (k >= 0 && g) {
        ptr = null;
        keyed = true;
        setCursor(kind === 'srcs' ? { i: -1, j: k } : { i: k, j: -1 });
        g.reveal(cur);
      }
      render();
    },
    cursor: () => ({ bar: barOf(cur), ...cursorAt(cur, axes) }),
  });
  // A turned phone or a changed Layout setting shows or hides the rest-point targets.
  const offLayout = onLayout(render);

  return {
    render: tick,
    // version is optional. The Grid popup counts its own changes, so a version stands in for the tally and protected text.
    data({ tally: t, prot, nm, version }) {
      if (!nm && dataOf?.[0] === t && dataOf[1] === prot) return;
      dataOf = [t, prot];
      const sig = version == null ? JSON.stringify([t, prot]) : `v${version}`;
      // A 304 on names gives the same object (etagfetch.js), so the 90 KB stringify runs only on a change.
      const nmSig = nm && nm !== namesReply ? JSON.stringify(nm) : namesSig;
      if (sig === dataSig && nmSig === namesSig) return;
      dirty = true;
      dataSig = sig;
      tally = t;
      env = envFrom(t, prot, {}, panel.rights, crossOk(parts, panel));
      const renamed = nmSig !== namesSig;
      if (renamed) {
        namesSig = nmSig;
        namesReply = nm;
        names = namesFrom(nm);
      }
      box.sync();
      // The axes come from the panel and the names, not the tally.
      if (renamed) rebuild();
      confirm?.refresh();
    },
    // The first names read failed: numbers, not blank labels.
    noNames() {
      names = namesFrom(NO_NAMES);
      dirty = true;
      drawn = null;
      rebuild();
      confirm?.refresh();
    },
    pending: () => ({ staged: st.staged.length > 0, busy: st.busy }),
    apply(p) {
      // The staged routes it shows are dropped below.
      if (confirm?.isOpen()) confirm.close();
      panel = p;
      head?.access(p, !ctx.keyed?.());
      st = restage(st, parts.panel ? p : {});
      drawn = null;
      // env reads the panel's Rights, so the next poll makes it again.
      dataSig = '';
      dataOf = null;
      box.sync();
      rebuild();
      render();
    },
    renamed: render,
    // The Grid popup's seams (gridpopup.js). aim puts the cursor on a { src, dst } and scrolls to it; a null on one
    // axis keeps that axis. levels fills the Levels box ([] is the default levels, or levelbox.js value()).
    aim({ src, dst }) {
      const c = { i: dst == null ? -1 : axes.dsts.indexOf(dst), j: src == null ? -1 : axes.srcs.indexOf(src) };
      if (c.i < 0 && c.j < 0) return;
      keyed = true;
      jumped({ c });
    },
    levels(list) {
      box.fill(list);
      render();
    },
    openConfirm,
    // What the page's Confirm would get now, with nothing changed: { routes, warnings, out }, routes null when no
    // staged route applies (Save as preset, gridpopup.js).
    peek() {
      const was = leftOut(st, world());
      return { routes: confirmRoutes(keepLive(st, world())), warnings: was.map((r) => leftOutLine(r, names)), out: was.map((r) => leftOutPart(r, names)) };
    },
    say,
    drop() {
      clearStep('drop');
    },
    unpick() {
      clearStep('unpick');
    },
    // What the picks cover, for Capture status (gridcapture.js captureOf).
    picked: () => ({ picks, levelsOf: (dst) => pairLevels({ dst }), tally: env.tally, via: env.via, srcs: shownSrcs, dsts: full.dsts }),
    // From each panel read (panelrun.js), so staged routes that leave the Rights are left out at once.
    read(p) {
      const { rights: r, confirm: c } = p;
      head?.access(p, !ctx.keyed?.());
      if (c) panel = { ...panel, confirm: c };
      if (JSON.stringify(r ?? null) === JSON.stringify(panel.rights ?? null)) return;
      panel = { ...panel, rights: r };
      dataSig = '';
      dataOf = null;
      box.sync();
      rebuild();
      confirm?.refresh();
      render();
    },
    stop() {
      stopped = true;
      document.removeEventListener('keydown', onKey, true);
      gest?.stop();
      pos?.stop();
      g?.stop();
      count.remove();
      head?.stop();
      takeRow.stop();
      offLayout();
      box.stop();
      if (confirm?.isOpen()) confirm.close();
      if (keyList?.shown()) keyList.close();
    },
  };
}
