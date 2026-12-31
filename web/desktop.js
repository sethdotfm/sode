import {
  $,
  el,
  S,
  on,
  needsLink,
  renderDown,
  dstLabel,
  dstItem,
  srcItem,
  labelNode,
  routerData,
  routerOfItem,
  queryRest,
  routerHints,
  sameEnd,
  setTip,
  icon,
  commitLook,
  whyTip,
  linked,
  setLinkDisabled,
  showSlot,
} from './core.js';
import { tone } from './tones.js';
import { keyLabel } from './keys.js';
import { boxRouter, setBoxRouter, wireBoxRouter, ROUTER_CHORD } from './boxrouter.js';
import { pickBox } from './boxpick.js';
import { parseList, namedAs, listMatches, missingNote, noMatchNote, LIST_MAX } from './boxlist.js';
import { paintConn } from './connview.js';
import { setOffline } from './windowstate.js';
import { renderDegraded } from './degradedview.js';
import { levelBar, allLevels, levelSource, levelsShown } from './levelview.js';
import { roundLevels } from './levelcorners.js';
import { levelBox } from './levelbox.js';
import { levelRouterOf } from './levels.js';
import { fedBy, currentlyNodes, underHead, onWords, pickEnd, fedThroughTies, endShow } from './routes.js';
import { viaMark } from './viaview.js';
import { scrollTopPref, flipped, setFlip } from './device.js';
import {
  resultNode,
  showResult,
  patchPlan,
  planBlocked,
  showBlocked,
  planNow,
  planStopped,
  stopWords,
  rightsOff,
  sendTakes,
  lastTake,
  nextTake,
  armedAdd,
  boxPatch,
  lastChip,
  lastButton,
  VERBS,
  planVerb,
  planSummary,
  planTakes,
  planRoutes,
  PREVIEW_DRAW,
} from './plans.js';
import { layout } from './layout.js';
import { presetHost } from './presets.js';
import { lastFill } from './historyrows.js';
import { presetAdd } from './presetadd.js';
import { savePreset } from './presetsave.js';
import { keyConfirm } from './keyconfirm.js';
import { showAll } from './showall.js';
import { shortcutList } from './shortcuts.js';
import { downLink } from './docslink.js';
import { combobox } from './widgets.js';
import { desktopHistory } from './desktophistory.js';
import { desktopKeys } from './desktopkeys.js';
import { hideHistoryCentre } from './hidehistory.js';
import { gridShown, toggleGrid, gridRefuses, stagedCount, takeStaged, stagedPlan, dropStaged, takeRoutes, paintTake } from './gridpopup.js';
import { takeWord } from './gridpanelphone.js';
import { protectKey, listHold } from './protects.js';
import { stopOf } from './mobilenow.js';
import { tieTake } from './tieflow.js';
import { guardTieUndo } from './tieundo.js';
import { guardNext } from './pressguard.js';
import { picksNow, endNow, sayGone } from './picknow.js';
import { askWhileStaged } from './leaveguard.js';
import { giveFocus } from './dialogkeys.js';
import { keySentence } from './confirmtext.js';

let dsts = [];
askWhileStaged(() => layout() !== 'phone' && dsts.length > 0);
const chosen = (d) => dsts.some((x) => sameEnd(x, d));
const MAX_MATCHES = 100;
// hold is what the box holds (boxpick.js). list(rt) is the box's list on router rt (routerData); with none, on the box's
// router (routerOfBox).
const boxes = {
  src: { input: $('src'), hold: pickBox($('src'), $('src-id')), list: (rt = routerData(routerOfBox('src'))) => rt.srcs },
  dst: {
    input: $('dst'),
    hold: pickBox($('dst'), $('dst-id')),
    list: (rt = routerData(routerOfBox('dst'))) => (dsts.length ? rt.dsts.filter((d) => !chosen(d)) : rt.dsts),
  },
};
// The picks. Only a hold's put changes one.
const sel = {
  get src() {
    return boxes.src.hold.pick;
  },
  get dst() {
    return boxes.dst.hold.pick;
  },
};
// A box's router is the one that it names (a pick, B.12, B12), else its default router (boxrouter.js).
const routerOfBox = (k) => boxes[k].hold.router ?? boxRouter(k);
for (const k of ['src', 'dst']) {
  const b = boxes[k];
  b.cb = combobox(b.input, $(`${k}-menu`), {
    source: () => matchesOf(k),
    onPick: (it) => (it.hint ? typeRouter(k, it.prefix) : select(k, it)),
    add: k === 'dst' ? (it) => addDst(it) : undefined,
    addTip: 'Add as a destination',
    onPickAll: k === 'dst' ? (items) => addAll(items) : undefined,
    foot: $(`${k}-count`),
    onRender: () => b.all?.sync(),
    outside: (it) => !it.hint && rightsOff(k === 'src' ? 'sources' : 'dsts', it),
    held: k === 'dst' ? listHold : null,
  });
  b.router = wireBoxRouter(k, $(`${k}-router`), {
    shown: () => routerOfBox(k),
    typed: () => b.hold.router != null,
    key: ROUTER_CHORD,
    onList: () => b.cb.close(),
    picked: (uid) => {
      setBoxRouter(k, uid);
      const t = b.hold.label.trim();
      if (t) typeRouter(k, routerData(uid).prefix, b.hold.isName ? t : queryRest(t));
      else {
        if (b.cb.open) b.all.open();
        followLevels();
      }
    },
  });
}
// typeRouter puts router prefix p and text in box k ("C.cam"), so the box searches that router (routerQuery).
function typeRouter(k, p, text = '') {
  const b = boxes[k];
  b.hold.type(`${p}.${text}`);
  unmark(k);
  if (document.activeElement === b.input) b.cb.refresh();
  else b.cb.close();
  b.router.paint();
  if (k === 'dst') renderChips();
  renderTally();
  followLevels();
}
// A typed list ("11-13", "Rec 1-4", boxlist.js) in the Destination box shows its destinations all selected, so Enter,
// Tab, + and Ctrl+Enter add exactly what shows. A text that starts a name is a search. The Source box takes one source:
// a list there gets a note that points to the Grid.
function matchesOf(k) {
  const { hold } = boxes[k];
  const rt = routerData(routerOfBox(k));
  const all = k === 'src' ? rt.srcs : rt.dsts;
  const q = hold.listText;
  const list = q && parseList(q);
  if (!list || namedAs(q, all)) {
    // Routers that the text could start to name come first; Enter still picks the first source or destination.
    const named = hold.isName ? null : hold.router;
    const hints = hold.isName ? [] : routerHints(hold.text);
    const def = boxRouter(k);
    const found = hold.find(k, { def, n: MAX_MATCHES, keep: k === 'dst' && dsts.length ? (d) => !chosen(d) : undefined });
    if (!found.length && !hints.length && all.length && queryRest(hold.text).trim())
      return Object.assign([], { note: noMatchNote(k, hold.text, hold.find(k, { def, n: 1 }).length > 0) });
    // The open list covers the router button, so the list names the router that the text names.
    const rt = named != null ? routerData(named) : null;
    const on = rt && `router ${rt.prefix}${rt.title ? ` (${rt.title})` : ''}`;
    const note = !rt ? '' : queryRest(hold.text).trim() ? `Searches ${on} first.` : `Type a name or number on ${on}.`;
    return hints.length || note
      ? Object.assign([...hints, ...found], { total: found.total, browse: found.browse, start: found.length ? hints.length : 0, note })
      : found;
  }
  if (k === 'src') return Object.assign([], { note: `One source only. For many routes, use the Grid (${keyLabel('ctrl+e')}).` });
  if (list.tooMany) return Object.assign([], { note: `A list can have ${LIST_MAX} destinations or fewer.` });
  const { found, missing } = listMatches(list, rt.dsts);
  const rows = found.filter((d) => !chosen(d));
  const note = missingNote(missing) || (found.length && !rows.length ? 'These destinations are added.' : '');
  return Object.assign(rows, { all: true, note });
}

// Typed levels are levels of the router of the route's destination. That is the router of a chosen destination, else
// the router that the Destination box's text names, else the router of the source. The picker follows it (followLevels).
const typedRouter = (t) => (t.trim() ? routerOfBox('dst') : '');
// Always a UID, so typed text and a pick on the same router compare equal.
const lvlRouter = () =>
  levelRouterOf({ dsts: sel.dst ? [sel.dst, ...dsts] : dsts, dstText: boxes.dst.input.value, src: sel.src }, routerOfItem, typedRouter) || routerData('').uid;
let lvlAt = '';
const lvlInput = $('lvl');
const lvl = levelBox(lvlInput, $('lvl-pick'), $('lvl-all'), () => levelSource(lvlRouter()), { onChange: () => renderTally(), main: true });
function followLevels() {
  if (lvlRouter() === lvlAt) return;
  lvlAt = lvlRouter();
  lvl.repick();
  historyView.paintGrids();
}
// With the Levels box hidden, a move to Levels goes to the last box before Take, where Enter takes.
function toLevels() {
  focusBox(levelsShown() ? lvlInput : flipped() ? boxes.src.input : boxes.dst.input);
}

const active = () =>
  layout() === 'desktop' && document.documentElement.dataset.view !== 'settings' && !document.documentElement.hasAttribute('data-sode-setup');

function renderConn() {
  const c = paintConn({
    root: $('conn'),
    srvDot: $('conn-srv-dot'),
    srvText: $('conn-srv-text'),
    routers: $('conn-routers'),
    addr: $('conn-addr'),
  });
  // The banner (renderDown) says it in words.
  setOffline(!!c.down);
  renderDown($('conn-down'), c, downLink);
  renderDegraded($('conn-degraded'), c);
}
needsLink($('patch'));

// While a preset adds routes, the empty box that stopped Add has the reason under it. The line keeps its room for the
// whole session.
let needs = '';
const NEEDS = { src: 'Choose a source.', dst: 'Choose a destination.' };
function whyLine(k) {
  const n = el('div', tone('failed', 'note'), NEEDS[k]);
  showSlot(n, needs === k);
  return n;
}

// The error edge of a box that stops a take. A text with no match is said one time.
function mark(k) {
  const { input, cb } = boxes[k];
  input.classList.add('bl-input--invalid');
  input.setAttribute('aria-invalid', 'true');
  if (input.value.trim() && !cb.open) cb.refresh();
  if (presetAdd.active() && !input.value.trim()) {
    needs = k;
    renderTally();
  }
  const say = cb.note;
  if (say && $('box-say').textContent !== say) $('box-say').textContent = say;
}
function unmark(k) {
  const { input } = boxes[k];
  if (needs === k) {
    needs = '';
    renderTally();
  }
  input.classList.remove('bl-input--invalid');
  if (!input.hasAttribute('aria-invalid')) return;
  input.removeAttribute('aria-invalid');
  $('box-say').textContent = '';
}

function select(k, it) {
  if (k === 'dst') lastAdd = null;
  const b = boxes[k];
  b.hold.put(it);
  unmark(k);
  b.cb.close();
  b.router.paint();
  if (k === 'dst') renderChips();
  renderTally();
}

// New names or a new hello: each pick shows the name that its router has now, so the Confirm never asks with an old one.
function readPicks() {
  if (!sel.src && !sel.dst && !dsts.length) return;
  const { src, dsts: ds, gone } = picksNow(sel.src, allDsts());
  const dst = (sel.dst && ds.find((d) => sameEnd(d, sel.dst))) || null;
  dsts = ds.filter((d) => d !== dst);
  if (lastAdd) lastAdd = endNow('dst', lastAdd);
  for (const [k, now] of Object.entries({ src, dst })) {
    const { input, router, hold } = boxes[k];
    if (sel[k] === now) continue;
    const whole = document.activeElement === input && input.selectionStart === 0 && input.selectionEnd === input.value.length;
    hold.put(now);
    if (whole) input.select();
    router.paint();
  }
  renderChips();
  sayGone(gone);
}

const allDsts = () => (sel.dst && !chosen(sel.dst) ? [...dsts, sel.dst] : [...dsts]);

// After an add the box is empty, so the next digits start a new search. The last add arms the next add (of a list, the
// one with the highest router number). On the empty box, +, Ctrl+Enter and the + button add nextAdd's destination. The
// box shows it (paintArmed). It uses the Next match behavior setting, as the Next chip does. Typing, any pick, a take and
// Clear end it. With no add directly before, an add on the empty box does nothing.
let lastAdd = null;
const armed = () => {
  if (lastAdd === null || sel.dst || boxes.dst.input.value) return null;
  return armedAdd(lastAdd, chosen);
};

function addDst(pick) {
  const b = boxes.dst;
  b.input.focus();
  // A row moved to in the browse list counts though the box holds no text.
  if (!pick && b.cb.moved) pick = b.cb.current();
  if (pick?.hint) return typeRouter('dst', pick.prefix);
  if (!pick && !sel.dst && !b.input.value.trim()) {
    pick = armed();
    if (!pick) return;
  }
  if (pick) return addAll([pick], true);
  if (sel.dst) return addAll([sel.dst], true);
  if (!b.cb.open) b.cb.refresh();
  const picks = b.cb.picks();
  if (!picks.length) mark('dst');
  else if (picks[0].hint) typeRouter('dst', picks[0].prefix);
  else addAll(picks, true);
}

// more: the list stays open for the next add (#dst-add, a row's +, + and Ctrl+Enter). With no match left, or no list
// open, it is the whole list at the next add.
function addAll(items, more = false) {
  const b = boxes.dst;
  for (const d of items) if (!chosen(d)) dsts.push(d);
  b.hold.put(null);
  unmark('dst');
  lastAdd = items.reduce((a, d) => (!a || d.n > a.n ? d : a), null);
  if (!more) b.cb.close();
  else if (!b.cb.drop(chosen)) b.cb.browse(b.list(routerData(routerOfItem(lastAdd))), armed()?.n);
  renderChips();
  renderTally();
}

// The armed next add shows in the empty box as a destination chip, laid over the input (CSS hides it once there is text).
// A placeholder cannot hold a chip, so it stays one space, which keeps :placeholder-shown; aria-description says the add.
let armedAt = null;
function paintArmed() {
  const d = armed();
  if (d === armedAt) return;
  armedAt = d;
  const slot = $('dst-armed');
  slot.hidden = !d;
  const key = keyLabel('mod+enter');
  slot.replaceChildren(...(d ? [el('span', null, `${key} adds:`), endShow('dst', labelNode(d))] : []));
  if (d) boxes.dst.input.setAttribute('aria-description', `${key} adds ${d.label}`);
  else boxes.dst.input.removeAttribute('aria-description');
}

// Ctrl-click on a destination elsewhere on the page: it joins the chips, with the box's own pick.
function addEnd(it) {
  lastAdd = null;
  const have = allDsts();
  dsts = have.some((x) => sameEnd(x, it)) ? have : [...have, it];
  if (sel.dst) boxes.dst.hold.put(null);
  boxes.dst.cb.close();
  renderChips();
  renderTally();
}

function renderChips() {
  const box = $('dst-chips');
  box.hidden = !dsts.length;
  box.replaceChildren(
    ...dsts.map((d, i) => {
      const x = el('button', 'bl-chip__remove sode__chip-x', icon('x'));
      x.type = 'button';
      x.tabIndex = -1;
      x.setAttribute('aria-label', `Remove ${d.label}`);
      x.addEventListener('mousedown', (e) => e.preventDefault());
      x.addEventListener('click', (e) => {
        guardNext(e);
        dsts.splice(i, 1);
        lastAdd = null;
        renderChips();
        renderTally();
      });
      const chip = el('span', 'sode-chip sode-chip--dst sode__end sode__end--dst sode__dst-chip', el('span', 'bl-truncate', labelNode(d)), x);
      chip.setAttribute('role', 'listitem');
      return chip;
    }),
  );
  const n = allDsts().length;
  $('dst-label').textContent = n > 1 ? `Destinations (${n})` : 'Destination';
}

// Last does what Ctrl+S/D/F do, and Next what Ctrl+Shift+S/D do. Each has a fixed slot: with nothing to give it stays
// there, disabled. A browser with no take yet has empty slots.
const boxState = () => ({ src: sel.src, dsts: allDsts(), levels: lvl.levels() || [] });

function renderLast() {
  if (!S.cfg) return;
  const state = boxState();
  const last = lastTake();
  const values = { Last: lastChip(last, state), Next: lastChip(nextTake(state), state) };
  for (const k of ['src', 'dst', 'lvl']) {
    const slot = document.querySelector(`[data-last="${k}"]`);
    const key = { src: 's', dst: 'd', lvl: 'f' }[k];
    const what = { src: 'source', dst: 'destination', lvl: 'levels' }[k];
    const chips = !last
      ? []
      : (k === 'lvl' ? ['Last'] : ['Last', 'Next']).map((name) => {
          const next = name === 'Next';
          const b = lastButton(k, name, values[name][k], k === 'lvl' ? values[name].lvlBar : null);
          b.id = `${name.toLowerCase()}-${k}`;
          const full = values[name][k] ? `: ${b.querySelector('.sode__last-text').textContent}` : '';
          setTip(b, `${name} ${what}${full} (${keyLabel(`ctrl+${next ? 'shift+' : ''}${key}`)})${b.disabled ? '. Nothing to fill now.' : ''}`);
          b.addEventListener('click', () => useLast(k, next));
          b.tabIndex = -1;
          b.addEventListener('mousedown', (e) => e.preventDefault());
          return b;
        });
    // The handlers read the boxes when pressed, so a chip that did not change stays, with its hover and its tip.
    if (chips.length === slot.children.length && chips.every((c, i) => c.isEqualNode(slot.children[i]))) continue;
    slot.replaceChildren(...chips);
  }
}
// A Next match behavior change comes as history (device.js), so the next add's hint changes with it.
on('history', () => {
  renderLast();
  paintArmed();
});
on('last', renderLast);

// Fills one box from the last take, then focuses the opposite box only if empty, else Levels.
// next: use nextTake() and remember it so a repeat goes on. When there is nothing to fill, focus
// stays in that kind's box, so a keyboard user keeps their place.
function useLast(k, next = false) {
  const stay = () => (k === 'lvl' ? toLevels() : focusBox(boxes[k].input));
  const fill = lastFill(k, next, boxState());
  if (fill?.none) {
    stay();
    return showResult('info', 'No earlier take', '');
  }
  if (!fill) return stay();
  const t = fill.t;
  if (k === 'src') {
    select('src', t.src);
    const dstEmpty = !sel.dst && !dsts.length && !boxes.dst.input.value.trim();
    if (dstEmpty) focusBox(boxes.dst.input);
    else toLevels();
  } else if (k === 'dst') {
    const have = allDsts();
    const add = t.dsts.filter((d) => !have.some((x) => sameEnd(x, d)));
    if (add.length) {
      dsts = [...have, ...add.slice(0, -1)];
      select('dst', add[add.length - 1]);
    }
    const srcEmpty = !sel.src && !boxes.src.input.value.trim();
    if (srcEmpty) focusBox(boxes.src.input);
    else toLevels();
  } else if (levelsShown()) {
    lvl.set(t.levels);
    focusBox(lvlInput);
  } else stay();
}

// on: the levels of d that have the source. `via`: the Via row of a destination that a tie line feeds.
function sendingRow(d, on, uid, via = null) {
  const pick = pickEnd('dst', dstLabel(d, uid), 'Add as a destination', () => {
    const have = allDsts();
    const it = dstItem(d, '', uid);
    if (!have.some((x) => sameEnd(x, it))) {
      dsts = have;
      select('dst', it);
    }
    toLevels();
  });
  return el('div', 'sode__route', levelBar(on, uid), pick, ...(via ? [viaMark(via)] : []));
}

// The route view of one destination: no source, one destination. It offers Protect and Free Protect.
const routeView = () => !sel.src && !boxes.src.input.value.trim() && allDsts().length === 1;
const protectFromKeys = (set) => routeView() && protectKey(allDsts()[0], set, openConfirm);

function pickSrc(n, uid = '') {
  select('src', srcItem(n, '', uid));
  toLevels();
}

function renderTally() {
  followLevels();
  renderLast();
  paintTakes();
  paintArmed();
  const srcUnder = $('src-under'),
    dstUnder = $('dst-under');
  if (!S.cfg) {
    srcUnder.replaceChildren();
    return dstUnder.replaceChildren();
  }
  if (sel.src) {
    const uid = routerOfItem(sel.src);
    const levels = lvl.levels() || allLevels(uid);
    const t = routerData(uid).tally;
    const fed = fedBy(sel.src.n, levels, uid).map((d) =>
      sendingRow(
        d,
        levels.filter((u) => t.get(d).get(u) === sel.src.n),
        uid,
      ),
    );
    // Through tie lines too, on every level of the router downstream (docs/tielines-design.md, Via).
    const through = fedThroughTies(sel.src).map((f) => sendingRow(f.dst, f.levels, f.router, f.row));
    const n = fed.length + through.length;
    srcUnder.replaceChildren(
      underHead(onWords(n), false, uid),
      n ? el('div', 'sode__under-list', ...fed, ...through) : el('div', 'bl-hint sode__hint', 'No destination has it on these levels'),
    );
    roundLevels(srcUnder);
  } else srcUnder.replaceChildren();
  const ds = allDsts();
  if (ds.length) {
    dstUnder.replaceChildren(...ds.flatMap((d) => currentlyNodes(d, pickSrc, routeView() ? openConfirm : null)));
    roundLevels(dstUnder);
  } else dstUnder.replaceChildren();
  if (!presetAdd.active()) return;
  srcUnder.prepend(whyLine('src'));
  dstUnder.prepend(whyLine('dst'));
}

const historyView = desktopHistory({
  select,
  addEnd,
  focusBox,
  openConfirm,
  focusSearch,
  openKeys: () => keys.open(),
  boxes,
  active,
  // A History level grid: it fills the Levels box alone and stages nothing.
  levels: {
    router: lvlRouter,
    fill: (list) => {
      lvl.set(list);
      focusBox(lvlInput);
    },
  },
  protect: (set) => protectFromKeys(set),
});
const { renderHistory, enterKeys, keyMode, histList, histArea, pager, useEnd } = historyView;

// Per browser; index.html applies it before first paint.

function showFlip() {
  const on = flipped();
  $('flip').setAttribute('aria-pressed', String(on));
  setTip($('flip'), on ? 'Show Source first' : 'Show Destination first');
}
$('flip').addEventListener('mousedown', (e) => e.preventDefault());
$('flip').addEventListener('click', () => setFlip(!flipped()));
on('flip', showFlip);
showFlip();

const keys = shortcutList({ keyMode, fromHistory: histArea, enterKeys, focusFirst: () => focusBox(boxes.src.input) });

function focusSearch(k) {
  const f = $('history-search').querySelector(`[data-search-${k}]`);
  if ($('history-search').hidden) return;
  f.focus();
  f.select();
}

let confirmBack = null;
let confirmKeys = false;
let confirmFromHist = false; // decided at open: rows get redrawn
let confirmRow = '';

const confirm = keyConfirm({
  verb: planVerb,
  count: planTakes,
  summary: planSummary,
  now: planNow,
  routes: planRoutes,
  words: PREVIEW_DRAW.words,
  stopped: planStopped,
  stopText: stopWords,
  enter: () => !!S.cfg?.confirmEnter,
  spaceHint: true,
  prompt: (key, plan) => keySentence(key, plan.verb === 'unprotect' ? 'free' : planVerb(plan), S.cfg.confirmEnter),
  onTake: (p, viaKeys) => {
    // A One Take of the staged routes with the boxes' route (gridpopup.js) clears the boxes as a patch does.
    if (sendTakes(p) && (VERBS[p.verb].resets || p.resets)) clearAll();
    else focusBack(viaKeys);
  },
  onClose: (p, viaKeys) => {
    if (p?.verb === 'patch') toLevels();
    else focusBack(viaKeys, false);
  },
});

function wantsMatch(k) {
  const b = boxes[k];
  return b.cb.moved || (!sel[k] && !!b.input.value.trim());
}

const boxesEmpty = () => !sel.src && !sel.dst && !dsts.length && !boxes.src.input.value.trim() && !boxes.dst.input.value.trim();

// The route the boxes hold, as tryConfirm would send it, or null. It marks nothing and moves no focus.
function boxRoute() {
  const ds = allDsts();
  const dstText = !sel.dst && boxes.dst.input.value.trim();
  const levels = lvl.levels();
  return sel.src && ds.length && !dstText && levels ? { src: sel.src, dsts: ds, levels } : null;
}

// One Take: with staged routes, Take sends them and the boxes' route in one Confirm (gridpopup.js). Boxes with only
// part of a route stay out of the take, because one box can find an item on the grid (Ctrl+e). An Enter that picks a
// match only picks it, as with nothing staged. It goes on to the empty box and opens no Confirm. While a preset adds
// routes (presetadd.js) it adds the boxes' patch, sends nothing and gives { ok, text }. focus false keeps focus where
// it is (the Grid popup's Take). enter: the press was Enter in a box.
function patchNow(focus = true, enter = false) {
  const picked = pickTyped();
  if (picked === 'hint') return null;
  if (presetAdd.active()) {
    if (focus && stopsAt(enter && picked)) return null;
    const r = presetAdd.addPatch(boxPatch(sel.src, allDsts(), lvl));
    if (r.ok) clearAll(focus);
    return r;
  }
  if (stagedCount() && (!picked || boxRoute()) && takeStaged()) return null;
  tryConfirm(enter && picked);
  return null;
}

// Typed text not yet picked takes its best match, as Enter picks it: before a Take, and before Ctrl+e finds the box on
// the grid. True when it picked one. With no match the box keeps its text.
function pickTyped() {
  let picked = false;
  for (const k of ['src', 'dst']) {
    const b = boxes[k];
    if (wantsMatch(k)) {
      if (!b.cb.open) b.cb.refresh();
      const got = b.cb.accept();
      if (got === 'hint') return 'hint';
      picked = got || picked;
    }
  }
  return picked;
}

// The one Clear (#clear-all) and Esc: the boxes and the staged routes.
const nothingToClear = () => boxesEmpty() && lvl.empty() && !stagedCount();
function clearEverything(focus = true) {
  dropStaged();
  clearAll(focus);
}
// Take counts what it sends when that is more than one route. While a preset adds routes it is Add in the add colour. disabled is for the Grid popup's Take: the page's own stays live, so a press with
// empty boxes marks the box to fill. why: the reason that Take is off when Sode knows that the take sends nothing.
function takeState() {
  const adding = presetAdd.active();
  const box = boxRoute();
  const plan = !adding && linked() ? takePlan(box) : null;
  const stop = plan && stopOf(plan);
  const n = plan ? planTakes(plan, stop.prot) : takeRoutes(box);
  return { word: adding ? 'Add' : takeWord(n), ok: adding, disabled: !adding && !box && !stagedCount(), why: stop?.off ? `${stop.text}.` : '' };
}
function paintTakes() {
  const none = nothingToClear();
  $('clear-all').disabled = none;
  whyTip($('clear-all'), none ? 'Nothing to clear: the boxes are empty and no route is staged.' : '');
  const t = takeState();
  if ($('patch').textContent !== t.word) $('patch').textContent = t.word;
  // Amber only with something to take (owner); empty, it stays live but plain, so a press still marks the box to fill.
  commitLook($('patch'), !t.ok && !t.disabled);
  // Off as while the link is down: a press still says the reason in the banner.
  setLinkDisabled($('patch'), !linked() || !!t.why, t.why);
  $('patch').classList.toggle('bl-btn--ok', t.ok);
  paintTake();
}

// The Grid popup's Save as preset (presetsave.js) saves the plan that Take would confirm, from what the boxes
// hold now and the staged routes. It sends nothing, picks no typed match, marks no box and moves no focus, so the boxes keep
// their plan. saveWhy is why there is nothing to save.
const saveWhy = () =>
  presetAdd.active() ? 'Take adds to the preset now.' : takeState().disabled ? 'Nothing to save: the boxes are empty and no route is staged.' : '';
function takePlan(box = boxRoute()) {
  const staged = stagedCount() ? stagedPlan(box) : null;
  return staged || (box && patchPlan(box.src, box.dsts, box.levels));
}
function saveAsPreset(back) {
  if (saveWhy()) return;
  const plan = takePlan();
  if (plan) savePreset(plan, back);
}

// The first box that stops a take or an Add gets the focus. True when there is one. enterPicked: this Enter picked a
// match, so the box that is empty now gets no error edge.
function stopsAt(enterPicked) {
  for (const k of ['src', 'dst']) {
    // Chips alone are fine, but text that matched nothing still stops the patch.
    const b = boxes[k];
    if (!sel[k] && (k === 'src' || !dsts.length || b.input.value.trim())) {
      b.input.focus();
      if (!enterPicked || b.input.value.trim()) mark(k);
      return true;
    }
  }
  if (lvl.levels()) return false;
  lvlInput.classList.add('bl-input--invalid');
  toLevels();
  return true;
}

function tryConfirm(enterPicked = false) {
  if (!S.cfg || stopsAt(enterPicked)) return;
  openConfirm(patchPlan(sel.src, allDsts(), lvl.levels()));
}

function openConfirm(plan) {
  // The Undo of a tie take asks the server first (tieundo.js); it comes back here with the plan to confirm.
  if (guardTieUndo(plan, openConfirm)) return;
  const { block, prot, tie } = planBlocked(plan);
  if (block) return showBlocked(block, plan);
  if (tie) {
    const back = document.activeElement;
    // The pickers come first. In a take of tie routes only, the last picker sends: a send clears the boxes as a patch
    // does. A take with a plain route then opens the confirm.
    return tieTake(plan, prot, {
      onSent: (p) => (VERBS[p.verb].resets ? clearAll() : giveFocus(back)),
      onClose: () => (plan.verb === 'patch' ? toLevels() : giveFocus(back)),
      confirm: (p, pr) => showConfirm(p, pr, back),
    });
  }
  showConfirm(plan, prot, document.activeElement);
}

function showConfirm(plan, prot, back) {
  confirmBack = back;
  confirmKeys = keyMode();
  confirmFromHist = confirmBack === histList || histArea(confirmBack);
  confirmRow = confirmFromHist ? confirmBack.closest('[data-key]')?.dataset.key : '';
  confirm.open(plan, prot);
}

// Focus returns to where the confirm opened. Keyboard mode returns only if it was on and the answer came from the
// keyboard. After a take from History, focus goes to Source and the boxes stay.
function focusBack(viaKeys, sent = true) {
  if (confirmKeys && viaKeys) enterKeys();
  else if (!confirmFromHist) giveFocus(confirmBack);
  else if (!sent && confirmBack !== histList) giveFocus(againIn(confirmBack));
  else focusBox(boxes.src.input);
}
// A draw of History makes new rows, so a button of a row is found again by its row and name.
function againIn(b) {
  if (b?.isConnected || !confirmRow) return b;
  const row = histList.querySelector(`[data-key="${CSS.escape(confirmRow)}"]`);
  return [...(row?.querySelectorAll('button') || [])].find((x) => x.getAttribute('aria-label') === b.getAttribute('aria-label'));
}

function clearAll(focus = true) {
  dsts = [];
  for (const k of ['src', 'dst']) select(k, null);
  lvl.clear();
  renderTally();
  if (focus) boxes.src.input.focus();
}

for (const k of ['src', 'dst']) {
  const b = boxes[k];
  b.input.addEventListener('input', () => {
    if (k === 'dst') lastAdd = null;
    unmark(k);
    b.cb.refresh();
    b.router.paint();
    renderTally();
  });
  b.input.addEventListener('blur', () => b.cb.close());
  // Focus lists nothing in an empty or confirmed box: its Show all button is there (↓/↑ opens
  // the list too).
  b.input.addEventListener('focus', () => {
    unmark(k);
    if (!sel[k] && b.input.value.trim()) b.cb.refresh();
    b.all.sync();
  });
  b.all = showAll(b, $(`${k}-all`), () => sel[k]);
}
function showList(k, at, keepMoved = false) {
  const b = boxes[k];
  if (sel[k] || !b.input.value.trim()) b.cb.browse(b.list(), at, { keepMoved });
  else b.cb.refresh(keepMoved);
}
// A focus on a box scrolls to the top (Settings, This browser).
const calm = matchMedia('(prefers-reduced-motion: reduce)');
// From down the page, skip the browser's own jump so the scroll animates all the way.
function focusBox(input) {
  input.focus({ preventScroll: scrollTopPref() });
}
for (const input of [boxes.src.input, boxes.dst.input, lvlInput]) {
  input.addEventListener('focus', () => {
    input.select();
    // Not while the Lock goes up or away: the page keeps its scroll. At the top too, as this stops a scroll down to
    // History that started a moment ago (desktophistory.js toHistory).
    if (active() && scrollTopPref() && !document.documentElement.dataset.sodeLock) {
      const up = () => window.scrollTo({ top: 0, behavior: calm.matches ? 'auto' : 'smooth' });
      const atTop = window.scrollY === 0;
      up();
      // A scroll down that started a moment ago can be some pixels on while scrollY is still 0. Then the page stops there.
      if (atTop) requestAnimationFrame(() => requestAnimationFrame(() => document.activeElement === input && window.scrollY > 0 && up()));
    }
  });
}

desktopKeys({
  boxes,
  dsts: () => dsts,
  confirm,
  keys,
  historyView,
  active,
  select,
  addDst,
  useLast,
  focusBox,
  wantsMatch,
  mark,
  patchNow,
  clearEverything,
  nothingToClear,
  grid: { shown: gridShown, toggle: toggleGrid, refuses: gridRefuses },
});

$('dst-add').addEventListener('mousedown', (e) => e.preventDefault());
$('dst-add').addEventListener('click', () => addDst());
setTip($('dst-add'), `Add destination (+, ${keyLabel('mod+enter')})`);
$('patch').addEventListener('mousedown', (e) => e.preventDefault()); // keep focus where it was
$('patch').addEventListener('click', () => patchNow());
$('clear-all').addEventListener('mousedown', (e) => e.preventDefault());
$('clear-all').addEventListener('click', () => clearEverything());
on('staged', paintTakes);
on('presetAdd', () => {
  if (!presetAdd.active()) needs = '';
  renderTally();
});

on('hello', () => {
  pager.reset();
  lvlAt = lvlRouter();
  lvl.reset();
  // A Settings save sends a new hello, so an open page follows a change of levels.
  const box = lvlInput.closest('.sode__box');
  box.hidden = !levelsShown();
  if (box.hidden) {
    lvl.clear();
    if (document.activeElement === lvlInput) toLevels();
  }
  readPicks();
  renderTally();
  renderHistory();
});
on('names', () => {
  readPicks();
  for (const k of ['src', 'dst']) {
    const b = boxes[k];
    if (document.activeElement !== b.input || (!b.cb.open && (sel[k] || !b.input.value.trim()))) continue;
    showList(k, b.cb.open ? b.cb.current()?.n : sel[k]?.n, true);
  }
  renderTally();
});
on('tally', renderTally);
on('myRights', renderTally); // the route view's Protect follows the Protect right
// Done (or Cancel) in a pick bar: a match list must not stay open over the page.
on('pick', () => {
  if (!presetAdd.active()) for (const k of ['src', 'dst']) boxes[k].cb.close();
});
on('conn', () => {
  renderConn();
  renderTally();
});
// One redraw per frame: each take in a burst sends an entry, and a redraw rebuilds every row.
let histFrame = 0;
const redrawHistory = () => {
  histFrame ||= requestAnimationFrame(() => {
    histFrame = 0;
    renderHistory();
  });
};
on('history', redrawHistory);
// A Protect row's Undo follows the router's state, the sign-in and the Rights (historyrows.js protectActions).
on('protectedRows', redrawHistory);
on('myRights', redrawHistory);
on('conn', redrawHistory);
on('result', (r) => $('result').replaceChildren(resultNode(r)));

presetHost({
  active,
  confirm: openConfirm,
  patch: () => boxPatch(sel.src, allDsts(), lvl),
  picks: () => ({ src: sel.src, dsts: allDsts(), levels: lvl.empty() ? [] : lvl.levels() || [] }),
  // The Grid popup's Levels box is this one (gridpopup.js pullLevels).
  levels: () => lvl.value(),
  setLevels: (v) => lvl.put(v),
  clear: clearAll,
  // The Grid popup's Take and Clear (gridpopup.js), with no focus move: the boxes are under the popup.
  take: () => patchNow(false),
  clearAll: () => clearEverything(false),
  takeState,
  // The Grid popup's Save as preset: what its Take would take.
  save: (back) => saveAsPreset(back),
  saveWhy,
  focus: () => boxes.src.input.focus(),
  // Back from the Grid popup: the first empty box, else Levels, so the next Enter takes (owner's rule).
  entry: () => (!sel.src ? focusBox(boxes.src.input) : !allDsts().length ? focusBox(boxes.dst.input) : toLevels()),
  route: boxRoute,
  // showGrid picks typed text first, so the popup opens on what the boxes show, not on the last place.
  pickTyped,
  // A staged route's chips (gridpopup.js), as a History row's.
  useEnd,
  addEnd,
  fill: (p) => {
    dsts = p.dsts.slice(0, -1);
    select('src', p.src);
    select('dst', p.dsts[p.dsts.length - 1]);
    if (p.levels.length) lvl.set(p.levels);
    else lvl.clear();
    toLevels();
  },
});

hideHistoryCentre();
