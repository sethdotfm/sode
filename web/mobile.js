// Phone layout: one text field steps Source → Destination → Levels; a bottom sheet with a slider
// confirms. A blank Source or Destination goes to the other first (to see what is on it) and
// comes back.

import {
  $,
  el,
  S,
  on,
  connState,
  linked,
  whyTip,
  renderDown,
  sameEnd,
  dstItem,
  labelNode,
  routerOfItem,
  routerData,
  queryRest,
  linkList,
  commitLook,
} from './core.js';
import { askWhileStaged } from './leaveguard.js';
import { defaultLevelsWord, allLevels, levelText, levelSource, oneLevel } from './levelview.js';
import { levelBox } from './levelbox.js';
import { roundLevels } from './levelcorners.js';
import { levelRouterOf } from './levels.js';
import { fedBy, fedThroughTies } from './routes.js';
import { flipped } from './device.js';
import { paintServer, paintRouters } from './connview.js';
import { barMark } from './routerlinkrules.js';
import { statusInfo } from './statusinfo.js';
import { renderDegraded } from './degradedview.js';
import { downLink, fixIcon } from './docslink.js';
import { patchPlan, planTakes, rightsOff, lastTake, nextTake, armedAdd, boxPatch, lastChip, lastButton } from './plans.js';
import { layout, onLayout } from './layout.js';
import { kbdUp } from './keyboard.js';
import { guardNext } from './pressguard.js';
import { phoneTyping, guardPress } from './mobiletyping.js';
import { nowCard, nowWords, plainNow, stopOf } from './mobilenow.js';
import { phoneUser } from './mobileuser.js';
import { phoneNews, newsNow } from './phonenews.js';
import { presetHost } from './presets.js';
import { lastFill } from './historyrows.js';
import { presetAdd } from './presetadd.js';
import { boxRouter, setBoxRouter, wireBoxRouter } from './boxrouter.js';
import { pickBox } from './boxpick.js';
import { takeWord } from './gridpanelphone.js';
import { noMatchNote } from './boxlist.js';
import { listHold } from './protects.js';
import { combobox, feeding } from './widgets.js';
import { mobileHistory, closeSwipes } from './mobilehistory.js';
import { mobileConfirm } from './mobileconfirm.js';
import { picksNow, endNow, sayGone } from './picknow.js';
import { tone } from './tones.js';

const STEPS = ['src', 'dst', 'lvl'];
const PROMPT = { src: 'Source', dst: 'Destination', lvl: 'Levels' };
const order = () => (flipped() ? ['dst', 'src', 'lvl'] : STEPS);
const inputs = { src: $('m-src'), dst: $('m-dst'), lvl: $('m-lvl') };
// What the Source and Destination fields hold (boxpick.js). A step that is done keeps its pick in M and its field is empty.
// A field holds a pick only while the person changes that step.
const holds = { src: pickBox(inputs.src, $('m-src-id')), dst: pickBox(inputs.dst, $('m-dst-id')) };
const view = $('mobile-view');
const M = {
  step: order()[0],
  sel: { src: null },
  dsts: [],
  dstFirst: false,
  feedOpen: false,
  nowOpen: false,
};
askWhileStaged(() => layout() === 'phone' && M.dsts.length > 1);
function matchesOf(k) {
  if (k === 'lvl' || M.sel[k]) return [];
  const opts = { def: boxRouter(k), n: 50 };
  const added = (d) => M.dsts.some((x) => sameEnd(x, d));
  const found = holds[k].find(k, { ...opts, keep: k === 'dst' ? (d) => !added(d) : undefined });
  const { text } = holds[k];
  // No names yet: nothing can match.
  if (found.length || !queryRest(text).trim() || !routerData(holds[k].router ?? boxRouter(k))[`${k}s`].length) return found;
  return Object.assign([], { note: noMatchNote(k, text, holds[k].find(k, opts).length > 0) });
}
// The best match sits nearest the input (column-reverse list), so ↑ moves to the next-best.
const matches = combobox(() => inputs[M.step], $('m-matches'), {
  source: () => matchesOf(M.step),
  onPick: () => advance(),
  add: (it) => {
    addDst(it, true);
    inputs.dst.focus();
  },
  canAdd: () => M.step === 'dst',
  outside: (it) => rightsOff(M.step === 'src' ? 'sources' : 'dsts', it),
  held: (it) => (M.step === 'dst' ? listHold(it) : null),
  press: 'click',
  cls: 'bl-menu__item sode-m__match',
  hiCls: 'active sode-m__match--hi',
  reverse: true,
});
// What Next, + and the summary take: nothing while the list only shows a router ("A.") and no row is picked.
const best = () => matches.picks()[0];
// The default router of each box, as on the desktop (desktop.js). The two layouts share it.
const routers = ['src', 'dst'].map((k) =>
  wireBoxRouter(k, $(`m-${k}-router`), {
    shown: () => holds[k].router ?? boxRouter(k),
    typed: () => holds[k].router != null,
    picked: (uid) => {
      setBoxRouter(k, uid);
      const t = holds[k].label.trim();
      if (t) holds[k].type(`${routerData(uid).prefix}.${holds[k].isName ? t : queryRest(t)}`);
      unshake();
      matches.refresh();
      renderThread();
    },
  }),
);
const paintRouterButtons = () => routers.forEach((r) => r.paint());
// Typed levels are levels of the router of the route's destination, as on the desktop. The picks follow it
// (followLevels).
// What source src feeds: on its own router on every level, and through tie lines.
const feedList = (src) => {
  const uid = routerOfItem(src);
  return [
    ...fedBy(src.n, allLevels(uid), uid).map((d) => dstItem(d, '', uid)),
    ...fedThroughTies(src).map((f) => ({ ...dstItem(f.dst, '', f.router), via: f.row })),
  ];
};
const lvlRouter = () => levelRouterOf({ dsts: M.dsts, src: M.sel.src }, routerOfItem) || routerData('').uid;
let lvlAt = '';
const allBtn = $('m-all');
const lvl = levelBox(inputs.lvl, $('m-picks'), allBtn, () => levelSource(lvlRouter()), {
  hold: 'pointerdown',
  onChange: () => renderThread(),
  main: true,
});
function followLevels() {
  if (lvlRouter() === lvlAt) return;
  lvlAt = lvlRouter();
  lvl.repick();
}
const active = () => layout() === 'phone' && document.documentElement.dataset.view !== 'settings' && !document.documentElement.hasAttribute('data-sode-setup');

function renderConn() {
  const c = connState();
  const srv = paintServer($('m-ws-dot'), $('m-ws-text'), c);
  const list = linkList();
  // One Routers icon at any router count, so the header always fits. A press on it or on the Server status opens the
  // router list.
  statusInfo($('m-routers').closest('header'), paintRouters($('m-routers'), barMark(list), true), srv);
  renderDown($('m-down'), c, downLink);
  renderDegraded($('m-degraded'), c, true);
  if (phone()) renderThread();
}

// What stops the take that Take would confirm now, and how many routes it sends: { off, text, n }.
function goStop() {
  const levels = M.step === 'lvl' && S.cfg && !presetAdd.active() ? lvl.levels() : null;
  if (!levels?.length || !M.sel.src || !M.dsts.length) return { off: M.step === 'lvl' && !presetAdd.active() && !linked(), text: '', n: 0 };
  const plan = patchPlan(M.sel.src, M.dsts, levels);
  const stop = stopOf(plan);
  return { ...stop, n: planTakes(plan, stop.prot) };
}

// Next works offline. Take is off while Sode knows that the take sends nothing, and the line over the picks says why, with
// its help link. A press on it shakes that line and lets the keyboard go, so it is off by aria-disabled.
function syncGo(stop) {
  const b = $('m-go');
  b.classList.toggle('disabled', stop.off);
  b.setAttribute('aria-disabled', String(stop.off));
  whyTip(b, stop.off ? stop.text : '');
}

// Take on the last step. While a preset adds patches (presetadd.js) it is Add in the add colour: it adds the patch and
// sends nothing.
const takeState = () => ({ word: presetAdd.active() ? 'Add' : takeWord(goStop().n), ok: presetAdd.active(), disabled: false });
function paintGo() {
  const last = M.step === 'lvl';
  const t = takeState();
  const stop = goStop();
  if ($('m-go').textContent !== (last ? t.word : 'Next')) $('m-go').textContent = last ? t.word : 'Next';
  syncGo(stop);
  commitLook($('m-go'), last && !t.ok);
  $('m-go').classList.toggle('bl-btn--ok', last && t.ok);
  paintWhy(stop);
}

// One line that keeps its room on the Levels step, so what it says moves no control.
function paintWhy(stop) {
  const node = $('m-why');
  // While the person types, what went wrong comes before what the destination has now.
  const news = !stop.text && view.classList.contains('sode-m--typing') ? newsNow()?.text : '';
  const text = stop.text || news || (M.dsts.length === 1 ? nowWords(M.dsts[0]) : M.dsts.map((d) => d.label).join(', '));
  $('m-why-row').hidden = M.step !== 'lvl';
  const fix = $('m-why-row').querySelector('a');
  if ((fix?.dataset.docs || '') !== (stop.topic || '')) {
    fix?.remove();
    if (stop.topic) $('m-why-row').append(fixIcon(stop.topic));
  }
  if (node.textContent !== text) node.textContent = text;
  node.classList.toggle('bl-text-strong', !!(stop.text || news));
  node.classList.toggle('bl-text-muted', !stop.text && !news);
}
on('presetAdd', () => paintGo());

// While a field has the focus, Clear also closes the keyboard, so it stays on.
function paintCancel() {
  $('m-cancel').disabled =
    M.step === order()[0] && !M.sel.src && !M.dsts.length && STEPS.every((k) => !inputs[k].value) && !view.classList.contains('sode-m--typing');
}

function setStep(step, focus = true) {
  unshake();
  routers.forEach((r) => r.close());
  // Another button can come under the finger: Take in the place of Next.
  if (step !== M.step && globalThis.event?.type === 'click') guardNext();
  M.step = step;
  $('m-bar').dataset.step = step;
  for (const k of STEPS) inputs[k].hidden = k !== step;
  $('m-step').textContent = PROMPT[step];
  $('m-step').htmlFor = inputs[step].id;
  $('m-add').disabled = step !== 'dst';
  $('m-picker').hidden = step !== 'lvl';
  matches.refresh();
  lvl.render();
  if (focus) inputs[step].focus();
  renderThread();
}

// Nothing matches the typing: the kit error rim on the box, with words (a color alone tells nothing), and a shake.
function shake(node) {
  $('m-bar').classList.add('bl-field--error');
  node.setAttribute('aria-invalid', 'true');
  $('m-nomatch').textContent = node === inputs.lvl ? 'Not levels' : matches.current() ? 'Choose one' : 'No match';
  shakeNode(node);
}
function shakeNode(node) {
  node.classList.remove('sode-m__shake');
  void node.offsetWidth; // a second refusal shakes again
  node.classList.add('sode-m__shake');
}
function unshake() {
  $('m-bar').classList.remove('bl-field--error');
  for (const k of STEPS) inputs[k].classList.remove('sode-m__shake');
  $('m-nomatch').textContent = '';
  for (const k of STEPS) inputs[k].removeAttribute('aria-invalid');
}

// Focus moves within the same handler so the phone keeps its keyboard open.
function advance() {
  const step = M.step;
  if (step === 'src') {
    if (!M.sel.src) {
      if (!inputs.src.value.trim() && !M.dsts.length) {
        M.dstFirst = true;
        return setStep('dst');
      }
      const it = best();
      if (!it) return shake(inputs.src);
      choose(it);
    }
    return setStep(M.dsts.length ? 'lvl' : 'dst');
  }
  if (step === 'dst') {
    if (!inputs.dst.value.trim() && !M.dsts.length && !M.sel.src) return setStep('src');
    if (inputs.dst.value.trim() || matches.moved || !M.dsts.length) {
      const it = best();
      if (!it) return shake(inputs.dst);
      addDst(it);
    }
    return setStep(M.sel.src ? 'lvl' : 'src');
  }
  const missing = order().find((k) => (k === 'src' ? !M.sel.src : k === 'dst' && !M.dsts.length));
  if (missing) return setStep(missing);
  const levels = lvl.levels();
  if (!levels) return shake(inputs.lvl);
  inputs.lvl.blur();
  if (presetAdd.active()) return addBoxes();
  if (goStop().text && goStop().off) return shakeNode($('m-why'));
  sheetFor(patchPlan(M.sel.src, M.dsts, levels));
}

// The boxes' patch as a preset row: { ok, text }. The boxes clear after an add.
function addBoxes() {
  const r = presetAdd.addPatch(boxPatch(M.sel.src, [...M.dsts], lvl));
  if (r.ok) reset();
  return r;
}

// + empties the box after the add, as the desktop does, so the next digits start a new search. The matches that are
// left stay open for the next add. On the empty box, +
// adds the next add (nextAdd, boxlist.js), which the box shows (paintArmed).
function plus() {
  if (M.step !== 'dst') return;
  const typed = inputs.dst.value.trim();
  const it = typed || matches.moved ? best() : armed();
  if (!it) return shake(inputs.dst);
  addDst(it, true);
  inputs.dst.focus();
}

function choose(it) {
  M.sel.src = it;
  M.feedOpen = false;
  M.nowOpen = false;
  holds.src.put(null);
  matches.close();
  renderThread();
}

// The last + add arms the next add on the empty box, by the Next match behavior setting as on the desktop. Typing, a
// Next, an edit and a reset end it.
let lastAdd = null;
const armed = () => (lastAdd && !inputs.dst.value ? armedAdd(lastAdd, (d) => M.dsts.some((x) => sameEnd(x, d))) : null);

function paintArmed() {
  const d = armed();
  const text = d ? `+ adds ${d.label}` : 'Destination';
  if (inputs.dst.placeholder !== text) inputs.dst.placeholder = text;
}

// plus: the add came from +, so it arms the next add.
function addDst(it, plus = false) {
  if (!M.dsts.some((d) => sameEnd(d, it))) M.dsts.push(it);
  M.nowOpen = false;
  holds.dst.put(null);
  lastAdd = plus ? it : null;
  renderThread();
  if (!plus || !matches.drop((d) => M.dsts.some((x) => sameEnd(x, d)))) matches.close();
}

// As desktop.js readPicks: each pick shows the name that its router has now.
function readPicks() {
  const { src, dsts, gone } = picksNow(M.sel.src, M.dsts);
  M.sel.src = src;
  M.dsts = dsts;
  if (lastAdd) lastAdd = endNow('dst', lastAdd);
  for (const [k, hold] of Object.entries(holds)) {
    const { pick } = hold;
    const now = pick && endNow(k, pick);
    if (now === pick) continue;
    if (!now) gone.push(pick.label);
    hold.put(now);
  }
  sayGone(gone);
}

function editDst(i) {
  lastAdd = null;
  const [it] = M.dsts.splice(i, 1);
  holds.dst.put(it);
  setStep('dst');
  inputs.dst.select();
  matches.refresh();
}

function reset() {
  M.sel = { src: null };
  M.dsts = [];
  M.dstFirst = false;
  for (const k of ['src', 'dst']) holds[k].put(null);
  lastAdd = null;
  lvl.clear();
  setStep(order()[0], false);
}

// Last and Next as on the desktop, each in its own place; a tap fills the step. With no take yet the slot is empty.
const boxState = () => ({ src: M.sel.src, dsts: M.dsts, levels: lvl.levels() || [] });

function renderLast() {
  const k = M.step;
  const state = S.cfg && boxState();
  const what = { src: 'source', dst: 'destinations', lvl: 'levels' }[k];
  const last = state && lastTake();
  const chips = (!last ? [] : k === 'lvl' ? ['Last'] : ['Last', 'Next']).map((name) => {
    const next = name === 'Next';
    const chip = lastChip(next ? nextTake(state) : last, state);
    const b = lastButton(k, name, chip[k], k === 'lvl' ? chip.lvlBar : null);
    b.id = `m-${name.toLowerCase()}-chip`;
    b.setAttribute('aria-label', next ? `Next: use the ${what} after the last take's` : `Use the last take's ${what}`);
    b.addEventListener('pointerdown', (e) => e.preventDefault());
    b.addEventListener('click', () => useLast(k, next));
    return b;
  });
  $('m-last-row').hidden = k !== 'lvl' && (!chips.length || !view.classList.contains('sode-m--typing'));
  // The Levels step has no Next, so All levels has its half of the row.
  $('m-last').replaceChildren(...(k === 'lvl' ? [chips[0] || el('span'), allBtn] : chips));
}

function pickSrc(it) {
  closeSwipes();
  choose(it);
  setStep(M.dsts.length ? 'lvl' : 'dst');
}

function useLast(k, next = false) {
  const fill = lastFill(k, next, boxState());
  if (!fill || fill.none) return;
  const t = fill.t;
  if (k === 'src') {
    choose(t.src);
    setStep(M.dsts.length ? 'lvl' : 'dst');
  } else if (k === 'dst') {
    for (const d of t.dsts) if (!M.dsts.some((x) => sameEnd(x, d))) M.dsts.push(d);
    holds.dst.put(null);
    matches.close();
    setStep(M.sel.src ? 'lvl' : 'src');
  } else {
    lvl.set(t.levels);
  }
}

function editSrc() {
  const it = M.sel.src;
  M.sel.src = null;
  holds.src.put(it);
  setStep('src');
  inputs.src.select();
  matches.refresh();
}

function tap(node, label, onTap) {
  if (label) node.setAttribute('aria-label', label);
  node.addEventListener('pointerdown', (e) => e.preventDefault());
  node.addEventListener('click', (e) => {
    e.stopPropagation();
    onTap();
  });
  return node;
}

const maybe = (k) => (M.step === k && inputs[k].value.trim() ? best() : null);

function sumRow(k, ...vals) {
  const row = el(
    'div',
    `${ROLEBAR[k] || ''} sode-m__sum-row sode-m__sum-row--${k}` + (M.step === k ? ' sode-m__sum-row--on' : ''),
    // The row of the box that takes the typing now has its name in strong text.
    el('span', `bl-label sode-m__sum-key${M.step === k ? ' bl-text-strong' : ''}`, PROMPT[k]),
    el('span', 'sode-m__sum-vals', ...vals),
  );
  return tap(row, null, () => {
    if (M.step !== k) setStep(k);
  });
}

// The role strip (sodeparts.css) marks the Source and Destination rows.
const ROLEBAR = { src: 'sode-role sode-role--src', dst: 'sode-role sode-role--dst' };
const sumVal = (it, k, cls = '') => el('span', `sode-chip sode-chip--${k} sode-m__sum-val` + cls, el('span', 'bl-truncate', labelNode(it)));
const sumNone = (text) => el('span', 'bl-hint sode__hint', text);

function summary() {
  const src = M.sel.src
    ? tap(
        el('button', 'bl-btn sode-chip sode-chip--src sode-m__sum-val', el('span', 'bl-truncate', labelNode(M.sel.src))),
        `Source ${M.sel.src.label}, tap to change`,
        editSrc,
      )
    : maybe('src')
      ? sumVal(maybe('src'), 'src', ' bl-text-muted sode-m__sum-val--maybe')
      : sumNone(M.step === 'src' && !M.dsts.length && !inputs.src.value.trim() ? '— Press Next to select a destination first.' : '—');
  const blankDst = M.step === 'dst' && !M.sel.src && !M.dsts.length && !inputs.dst.value.trim();
  const dsts = M.dsts.map((it, i) =>
    tap(
      el('button', 'bl-btn sode-chip sode-chip--dst sode-m__sum-val', el('span', 'bl-truncate', labelNode(it))),
      `Destination ${it.label}, tap to change`,
      () => editDst(i),
    ),
  );
  const next = maybe('dst');
  if (next) dsts.push(sumVal(next, 'dst', ' bl-text-muted sode-m__sum-val--maybe'));
  const levels = lvl.levels();
  const rows = {
    src: () => sumRow('src', src),
    dst: () => sumRow('dst', ...(dsts.length ? dsts : [sumNone(blankDst ? '— Press Next to select a source first.' : '—')])),
    lvl: () =>
      sumRow(
        'lvl',
        levels
          ? el('span', 'bl-num sode-m__sum-lvls', oneLevel(lvlRouter()) ? 'All levels' : levelText(levels, lvlRouter()))
          : el('span', tone('error', 'badge'), 'Not valid'),
        levels && lvl.empty() && !oneLevel(lvlRouter()) ? sumNone(`(${defaultLevelsWord(lvlRouter())})`) : null,
      ),
  };
  return el('div', 'bl-panel sode-m__sum', ...order().map((k) => rows[k]()));
}

// While a field has the focus, the steps so far are over the matches. Else the one line of the route is enough, since
// Presets and History need the room.
function renderThread() {
  followLevels();
  paintArmed();
  paintGo();
  paintCancel();
  paintRouterButtons();
  if (!S.cfg) return;
  const typing = view.classList.contains('sode-m--typing');
  $('m-compose').replaceChildren(...(typing && M.step !== 'lvl' ? [summary()] : []));
  renderPin(M.step === 'lvl' || (!typing && (!!M.sel.src || M.dsts.length > 0)));
  renderNow(typing);
  renderLast();
}

function renderPin(show) {
  $('m-pin').hidden = !show;
  if (!show) return;
  const pin = (k, text, label, onTap) =>
    tap(el('button', `bl-btn sode-chip sode-chip--sm sode-chip--${k} sode-m__pin-end`, el('span', 'bl-truncate', text)), label, onTap);
  const none = (k) =>
    tap(el('button', 'bl-btn bl-btn--ghost bl-btn--sm sode-m__pin-end', el('span', 'bl-truncate', `No ${PROMPT[k]}`)), `Choose a ${PROMPT[k]}`, () =>
      setStep(k),
    );
  const { src } = M.sel;
  const n = M.dsts.length;
  $('m-pin-route').replaceChildren(
    src ? pin('src', labelNode(src), `Source ${src.label}, tap to change`, editSrc) : none('src'),
    el(
      'span',
      'sode-m__pin-to',
      el('span', 'sode__arrow', '→'),
      n === 1
        ? pin('dst', labelNode(M.dsts[0]), `Destination ${M.dsts[0].label}, tap to change`, () => editDst(0))
        : n
          ? pin('dst', `${n} destinations`, `${n} destinations, tap to change`, () => setStep('dst'))
          : none('dst'),
    ),
  );
}

// Over the composer: what the newest destination has now, else what the source feeds. The line over Take says it on the
// Levels step, where the picks need the room while the keyboard is up.
function renderNow(typing) {
  const nodes = [];
  const last = M.dsts[M.dsts.length - 1] || maybe('dst');
  const said = M.step === 'lvl' && (typing || (last && plainNow(last)));
  if (last && !said) {
    // With no source, the route view of one destination offers Protect and Free Protect.
    const confirm = !M.sel.src && M.dsts.length <= 1 ? (p) => sheetFor(p) : null;
    const onToggle = () => {
      M.nowOpen = !M.nowOpen;
      renderThread();
    };
    nodes.push(nowCard(last, { more: Math.max(0, M.dsts.length - 1), confirm, open: M.nowOpen, onToggle }));
  } else if (M.sel.src && !said) {
    nodes.push(
      feeding(feedList(M.sel.src), {
        uid: routerOfItem(M.sel.src),
        open: M.feedOpen,
        onToggle: () => {
          M.feedOpen = !M.feedOpen;
          renderThread();
        },
        onPick: (d) => {
          addDst(dstItem(d.n, '', d.router || ''));
          setStep('lvl');
        },
        hold: 'pointerdown',
      }),
    );
  }
  $('m-now').replaceChildren(...nodes);
  $('m-now').hidden = !nodes.length;
  roundLevels($('m-now'));
}

const sheetFor = (plan) => {
  // The sheet's Cancel can come under the finger.
  if (globalThis.event?.type === 'click') guardNext();
  closeSwipes();
  sheet.open(plan);
};
const hist = mobileHistory({ sheetFor, pickSrc });
const sheet = mobileConfirm(reset);

inputs.src.addEventListener('input', () => {
  M.sel.src = null;
  matches.refresh();
  renderThread();
});
// Read from the value: phone keyboards often send no usable key code.
inputs.dst.addEventListener('input', () => {
  if (holds.dst.takePlus()) {
    matches.refresh();
    plus();
    return;
  }
  lastAdd = null;
  matches.refresh();
  renderThread();
});
for (const k of STEPS) {
  inputs[k].addEventListener('keydown', (e) => {
    if (!active() || matches.nav(e)) return;
    if (e.key === 'Enter') {
      e.preventDefault();
      advance();
    } else if (e.key === 'Backspace' && !inputs[k].value) {
      // Backspace on an empty step goes back to edit the previous pick (Source-first: Levels →
      // Destination's newest → source; Destination-first: Source → newest destination).
      const back = k === 'lvl' ? order().slice(0, 2).reverse() : k === 'dst' ? ['dst', 'src'] : flipped() || M.dstFirst ? ['dst'] : [];
      const to = back.find((b) => (b === 'dst' ? M.dsts.length : M.sel.src));
      if (!to) return;
      e.preventDefault();
      if (to === 'dst') {
        holds.dst.put(M.dsts.pop());
      } else {
        holds.src.put(M.sel.src);
        M.sel.src = null;
      }
      setStep(to);
      matches.refresh();
    }
  });
}
// The number pad has no ! , or -: these keys type the words for them at the cursor, spaced.
for (const b of $('m-ops').children) {
  b.addEventListener('pointerdown', (e) => e.preventDefault());
  b.addEventListener('click', () => {
    const i = inputs.lvl;
    const a = i.selectionStart ?? i.value.length,
      z = i.selectionEnd ?? a;
    const pre = /(^|\s)$/.test(i.value.slice(0, a)) ? '' : ' ';
    i.setRangeText(`${pre}${b.dataset.op} `, a, z, 'end');
    i.dispatchEvent(new Event('input'));
  });
}
// Backspace right after such a word takes the word and its spaces. beforeinput: phone keyboards
// often send no key code.
inputs.lvl.addEventListener('beforeinput', (e) => {
  const i = inputs.lvl;
  if (e.inputType !== 'deleteContentBackward' || i.selectionStart !== i.selectionEnd) return;
  const before = i.value.slice(0, i.selectionStart);
  const m = before.match(/\s*\b(not|and|through)\s*$/i);
  if (!m) return;
  e.preventDefault();
  i.setRangeText('', m.index, i.selectionStart, 'end');
  i.dispatchEvent(new Event('input'));
});
for (const id of ['m-go', 'm-add', 'm-cancel']) $(id).addEventListener('pointerdown', (e) => e.preventDefault());
$('m-go').addEventListener('click', advance);
$('m-add').addEventListener('click', plus);
$('m-cancel').addEventListener('click', () => {
  guardNext();
  reset();
  document.activeElement?.blur();
});

phoneTyping(view, [
  [
    'sode-m--typing',
    (n) => STEPS.some((k) => inputs[k] === n),
    () => {
      renderThread();
      $('m-thread').scrollTop = 0;
    },
  ],
  ['sode-m--filtering', (n) => !!n?.closest('#m-recent [data-search]')],
]);
phoneUser($('m-user'));
for (const k of STEPS) inputs[k].addEventListener('input', unshake);

// iOS Safari does not shrink the layout viewport for the keyboard: size the phone view to the
// visual viewport. Android Chrome resizes itself (interactive-widget).
const vv = window.visualViewport;
if (vv) {
  const fit = () => {
    const r = document.documentElement.style;
    r.setProperty('--vvh', `${vv.height}px`);
    r.setProperty('--vvt', `${vv.offsetTop}px`);
    document.documentElement.toggleAttribute('data-kbd', kbdUp(vv, window.innerHeight));
    guardPress();
  };
  vv.addEventListener('resize', fit);
  vv.addEventListener('scroll', fit);
  fit();
}

on('hello', () => {
  hist.pager.reset();
  lvlAt = lvlRouter();
  lvl.reset();
  readPicks();
  setStep(M.step, false);
  hist.renderHistory();
});
// The thread and History are hidden on the other layouts, so only the phone layout draws them. onLayout draws them when it comes back.
const phone = () => layout() === 'phone';
on('names', () => {
  readPicks();
  matches.refresh(true);
  if (phone()) renderThread();
});
for (const ev of ['tally', 'protectedRows', 'myRights']) on(ev, () => phone() && renderThread());
on('conn', renderConn);
// A Protect row's Undo follows the router's state, the sign-in and the Rights (historyrows.js protectActions).
for (const ev of ['protectedRows', 'myRights', 'conn']) on(ev, () => phone() && hist.renderHistory());
on('history', () => {
  if (!phone()) return;
  hist.renderHistory();
  renderLast();
  // A Next match behavior change comes as history (device.js).
  paintArmed();
});
on('last', renderLast);
phoneNews(() => paintGo());
on('flip', () => {
  if (!M.sel.src && !M.dsts.length) setStep(order()[0], false);
  else renderThread();
});
onLayout((l) => {
  hist.placeBar();
  if (l !== 'phone') sheet.close();
  else {
    renderThread();
    hist.renderHistory();
    renderLast();
  }
});

// Start on the right step so a Destination-first browser does not show Source until hello.
setStep(order()[0], false);

presetHost({
  active,
  confirm: sheetFor,
  patch: () => boxPatch(M.sel.src, [...M.dsts], lvl),
  // The phone's Grid popup has its own Take and Clear (gridpaneltake.js), so these are Take and the reset.
  take: () => (presetAdd.active() ? addBoxes() : (advance(), null)),
  clearAll: reset,
  takeState,
  picks: () => ({ src: M.sel.src, dsts: [...M.dsts], levels: lvl.empty() ? [] : lvl.levels() || [] }),
  clear: reset,
  focus: () => setStep(order()[0], false),
});
