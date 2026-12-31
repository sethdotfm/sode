// The Grid popup (GLOSSARY.md): the Grid panel body (gridpanelrun.js) over the main page, from an adapter with no saved
// panel. It shows every source and destination in the person's own Rights. Its staged routes go through the main page's
// Confirm and take path as one take, so History shows one Group. They stay in the staged list under the patch boxes
// until they are sent or cleared. The popup state and the list are page memory only: a reload or the Lock drops them.
// One Take: a confirm of the staged routes also holds the route in the patch boxes, when they hold one. The rules are in
// gridpoprules.js.
import {
  $,
  el,
  icon,
  S,
  on,
  emit,
  off,
  linked,
  needsLink,
  setLinkDisabled,
  commitLook,
  srcItem,
  dstItem,
  labelNode,
  routerOfItem,
  routerData,
  protectsOf,
  endSrcLabel,
  setTip,
  showNote,
} from './core.js';
import { pagePlaces, itemRights } from './routerplaces.js';
import { placeOf, routerN, mergeTally, mergeProtected, mergeNames } from './routerids.js';
import { pickOrAdd, keyLabel } from './keys.js';
import { gridBody } from './gridpanelrun.js';
import { levelsBox } from './panelmount.js';
import { boxHost } from './presets.js';
import { confirmShown } from './keyconfirm.js';
import { levelBar, levelsShown } from './levelview.js';
import { layout, onLayout } from './layout.js';
import { routesOf } from './gridpanelstage.js';
import { endButton } from './routes.js';
import { gridShield } from './gridpopshield.js';
import { popPhone } from './gridpopphone.js';
import { gridHold, holdsAt } from './protects.js';
import { protectedText } from './protectrules.js';
import { tallyReplyOf, protectedReplyOf, namesReplyOf, aimOf, stagedRows, routesWord, withBoxRoute, takeCount } from './gridpoprules.js';
import { addedLine, noRouteLine, rowsWord, storedItems, presetItemsOf, itemsOnGrid } from './gridpoprules.js';
import { gridPlan, patchPlan } from './plans.js';
import { onBackdropPress } from './dialogkeys.js';
import { presetAdd } from './presetadd.js';
import { addPolicy, capturePolicy } from './gridpaneladd.js';
import { captureOf, captureWords, captureWhy, captureReason } from './gridcapture.js';
import { tone } from './tones.js';
import { askWhileStaged } from './leaveguard.js';
import { SAVE_WORD, paintSaveButton, savePreset } from './presetsave.js';

// The panel the body runs: every item of every router, Take mode, the person's own Rights. It is never saved and has
// no id. The body works on item numbers (routerids.js); srcOf and dstOf give the main page's items for them.
const PANEL = {
  id: '',
  name: 'Grid',
  type: 'grid',
  sources: { members: 'all' },
  destinations: { members: 'all' },
  pages: [],
  settings: {},
};
const uidOf = (id) => (placeOf(id) ? pagePlaces().uid(placeOf(id)) : '');
const srcOf = (id) => srcItem(routerN(id), '', uidOf(id));
const dstOf = (id) => dstItem(routerN(id), '', uidOf(id));
const idOf = (it) => (it ? pagePlaces().id(it.router || '', it.n) : null);
const panelOf = () => ({ ...PANEL, rights: itemRights(S.myRights) });
const CLEAR_TIP = 'Clear the staged routes and the patch boxes';
const CAPTURE_TIP = 'Pick destinations or sources, then save what they have now as a preset. Nothing goes to the router.';
const FOCUSABLE = 'button:not([disabled]):not([hidden]), input:not([hidden]), [tabindex]:not([tabindex="-1"])';

let pop = null; // { root, shield, adding, acts, ui }, made on the first open
let body = null;
let opened = false; // this tab opened the popup before, so a reopen with no valid pair comes back as left
let shown = false;
let toldLevels = null; // the value both Levels boxes had last, as text
let pulling = false;
let capturing = false; // Capture status is on (gridcapture.js).
let staged = []; // the body's staged entries, { dst, level, src }
askWhileStaged(() => staged.length > 0);
let back = null; // what had focus before the popup opened
let scroll = null; // { left, top } of the grid when it closed
let tick = 0;
let frame = 0;
let namesNew = true;
// Counts the changes to what the tally and protected answers carry, so the body need not compare the answers as text.
let version = 0;

const scroller = () => pop?.ui.grid.querySelector('.sode-gridpanel__scroll');

// The popup only fills the staged list under the patch boxes. So on the desktop layout it is the grid and the band over
// it: the search boxes, the Levels box, Clear and Take. The Levels box is the main page's: a change in one is in the other
// (pullLevels, pushLevels). A press stages at its levels. The phone has no staged list, so the popup has its own Take and
// Clear there, and its parts have other places (gridpopphone.js).
function build() {
  const close = el(
    'button',
    { class: 'bl-btn bl-btn--ghost bl-btn--icon', type: 'button', 'aria-label': 'Close', tip: 'Close (Esc)', tipPos: 'end' },
    icon('x'),
  );
  close.classList.add('sode-gridpop__close');
  close.addEventListener('click', () => hideGrid());
  // The body puts the search boxes in finds and its "N staged" badge before the first spacer; gridpopup.css moves it
  // next to Clear, Take and Close. The take result shows only on the main page. A refusal shows in the band's spacer, so
  // the grid never moves.
  const finds = el('div', 'sode-gridpanel__finds');
  const status = el('p', { class: `${tone('error', 'note')} sode-panel__status`, role: 'status', hidden: true });
  // In Capture status the words are here too, while no refusal shows.
  const words = el('span', { class: 'bl-text-strong sode-gridpop__words', role: 'status', hidden: true });
  const note = el('div', 'sode-panels__spacer sode-gridpop__note', status, words);
  const acts = actions();
  // The badge goes into a slot that keeps its room, so the first staged route and a Clear move no button.
  const staged = el('div', 'sode-gridpop__staged', el('span', 'sode-panels__spacer'));
  const head = el('div', 'sode-gridpop__band', finds, staged, note, acts.rows, acts.clear, acts.capture, acts.save, acts.take, acts.done, close);
  // While a preset adds patches (presetadd.js): a click adds to the preset, Take is Add.
  const adding = el(
    'div',
    { class: 'bl-banner sode-gridpop__adding', hidden: true },
    el('strong', 'sode-gridpop__adding-msg'),
    el('span', 'sode-gridpop__adding-sub', 'Click a crosspoint to add that route, or a name to add the routes it has now. Nothing goes to the router.'),
  );
  const levels = levelsBox();
  const grid = el('div', 'sode-panel__grid');
  const box = el(
    'div',
    {
      class: 'bl-modal sode-gridpop__box',
      role: 'dialog',
      'aria-modal': 'true',
      'aria-label': 'Grid',
      'aria-description': `Esc or ${keyLabel('ctrl+e')} closes the grid. Take sends the staged routes.`,
    },
    adding,
    head,
    levels,
    grid,
  );
  const root = el('div', { class: 'bl-modal-backdrop sode__scrim sode-gridpop', id: 'grid-pop', hidden: true }, box);
  root.addEventListener('keydown', popKey);
  // A press on the margin closes, as on a modal's backdrop. Not trapDialog: its keys would come before the grid's own.
  onBackdropPress(root, () => hideGrid());
  const shield = gridShield(
    box,
    grid,
    (plan) => boxHost()?.confirm(plan),
    () => presetAdd.active() || capturing,
  );
  // A key move puts the shield on the cursor's destination name.
  root.addEventListener('keyup', (e) => !e.target.closest?.('input') && shield.cursor());
  document.body.append(root);
  const phone = popPhone({ band: head, finds, levels, grid, note, rows: acts.rows, done: acts.done, close });
  const onPicks = (p) => {
    shield.picks(p);
    // The words of the new picks take the place of an old refusal.
    if (capturing) body?.say({ text: '', ok: true });
    paintCapture();
  };
  return { root, shield, adding, acts, words, phone, ui: { main: box, head, finds, status, grid, levels, takes: phone.foot, onPicks } };
}

// The Levels box is in the band on the desktop layout. A move keeps its text.
function placeParts() {
  if (!pop) return;
  pop.phone.place(layout() === 'phone');
  pop.root.toggleAttribute('data-one-level', !levelsShown());
}
onLayout(placeParts);

// The main page's Levels box to the popup's: at each open, and after a Clear or a take empties the boxes (paintTake).
function pullLevels() {
  const read = boxHost()?.levels;
  if (!shown || !body || !read || pulling) return;
  const v = read() ?? 'default';
  const key = JSON.stringify(v);
  if (key === toldLevels) return;
  toldLevels = key;
  pulling = true;
  body.levels(v);
  pulling = false;
}
// The popup's to the main page's. Text that is no list of levels yet stays here only.
function pushLevels(v) {
  const host = boxHost();
  if (!shown || pulling || v == null || !host?.setLevels) return;
  toldLevels = JSON.stringify(v);
  host.setLevels(v);
  paintCapture();
}

// The main page's Clear and Take for the mouse (desktop only, gridpopup.css), through the layout's host (presets.js
// presetHost). So Take is the One Take with the boxes' route, or Add, and Clear also clears the boxes.
function actions() {
  const act = (cls, text, tip, fn) => {
    const b = el('button', { class: `bl-btn ${cls} sode-gridpop__act`, type: 'button', tip, disabled: true }, text);
    b.addEventListener('mousedown', (e) => e.preventDefault());
    b.addEventListener('click', fn);
    return b;
  };
  // The rows of the preset while adding, a Sode chip as the staged count is.
  const rows = el('span', { class: 'sode-chip sode-gridpop__act sode-gridpop__rows', role: 'status', hidden: true });
  const done = act('sode-gridpop__done', 'Done', 'Stop adding and go back to the preset', () => {
    hideGrid(false);
    presetAdd.done();
  });
  done.disabled = false;
  done.hidden = true;
  const clear = act('sode-gridpop__clear', 'Clear', CLEAR_TIP, () => (capturing ? body?.unpick() : boxHost()?.clearAll()));
  // The page's Add answers in the bar under the popup, so the popup says it too.
  const take = needsLink(
    commitLook(
      act('bl-btn--commit bl-btn--lg sode-gridpop__take', 'Take', 'Take the staged routes', () => {
        const r = boxHost()?.take();
        if (r?.text) body?.say(r);
      }),
      true,
    ),
  );
  // Save as preset saves what Take would take (desktop.js saveAsPreset), or in Capture status what the picks have now. The
  // phone has no Save as preset, so it has no Capture status.
  const save = act('sode-gridpop__save', SAVE_WORD, '', () => (capturing ? saveCapture() : boxHost()?.save?.(save)));
  const capture = act('sode-gridpop__capture', 'Capture status', CAPTURE_TIP, () => setCapture(!capturing));
  capture.disabled = false;
  capture.setAttribute('aria-pressed', 'false');
  return { rows, clear, capture, save, take, done };
}

// Capture status: the picked names decide what Save as preset saves, which is what they have now. Nothing is staged or
// sent: a crosspoint press stages nothing, and Take, the shield, undo and redo are off. The routes staged before stay.
const captures = capturePolicy('Capture status is on, so a crosspoint stages nothing. Pick destinations or sources.');

// What the picks have now, from the page's live tally.
function capture() {
  const p = body?.picked();
  if (!p) return { routes: [], out: [] };
  const ties = S.cfg?.tieLines || [];
  const ends = new Set(ties.map((t) => pagePlaces().id(t.to.router || '', t.to.n)));
  return captureOf(p.picks, {
    ...p,
    up: (d) => linked() && routerData(uidOf(d)).link === 'up',
    idOf: (e) => pagePlaces().id(e.router || '', e.n),
    tieEnd: (n) => ends.has(n),
    tieSaved: (id) => ties.some((t) => t.id === id),
  });
}
const captureNames = {
  destination: (n) => dstOf(n).label,
  source: (n) => srcOf(n).label,
  router: (n) => (pagePlaces().many ? `Router ${routerData(uidOf(n)).prefix}` : 'The router'),
};

// The dialog opens on the state of this moment, and a later tally change does not change it. After a save the picks go, so
// the user can make the next preset.
function saveCapture() {
  push();
  const r = capture();
  if (!r.routes.length) return paintTake();
  const out = r.out.map((o) => ({ ...o, reason: captureReason(o, captureNames) }));
  savePreset({ ...stagedPlanOf(r.routes, [], out), asNow: true }, scroller())?.answer.then((name) => {
    if (name && capturing) body.unpick();
  });
}

function setCapture(on) {
  if (capturing === on) return;
  capturing = on;
  // The picks go at the end, so the next crosspoint press does not stage a route for each of them.
  if (!on) body?.unpick();
  if (!pop) return;
  pop.acts.capture.setAttribute('aria-pressed', String(on));
  pop.shield.hide();
  if (shown) body?.render();
  paintTake();
}

// The words in the bar, Save as preset and Clear follow the picks and the live tally.
function paintCapture() {
  if (!pop) return;
  const r = capturing && capture();
  showNote(pop.words, r ? captureWords(r) : '');
  if (!r) return;
  paintSaveButton(pop.acts.save, captureWhy(r, captureNames));
  const none = !r.routes.length && !r.out.length;
  pop.acts.clear.disabled = none;
  setTip(pop.acts.clear, none ? 'Nothing to clear: no name is picked.' : 'Clear the picks. The staged routes stay.');
}

// Undo and redo from the page's keys (desktopkeys.js): true when the popup refuses them.
export function gridRefuses() {
  if (!shown || !capturing) return false;
  body?.say({ ok: false, text: 'Undo and redo are off in Capture status.' });
  return true;
}

// The press policy while a preset adds patches (presetadd.js): a press adds to the preset and nothing is sent.
const adds = addPolicy({
  // The grid works on item numbers (routerids.js); the preset's rows hold router numbers with their routers.
  rows: () => presetAdd.rows().map((it) => itemsOnGrid(it, pagePlaces())),
  words: { name: 'in preset', route: ', in the preset' },
  add(r) {
    const labels = { src: (n) => srcOf(n).label, dst: (n) => dstOf(n).label };
    if (!r.items.length) return { ok: false, text: noRouteLine(r, labels) };
    // A route across routers asks for its tie lines first (presets.js addToPreset).
    const places = pagePlaces();
    const a = presetAdd.add(storedItems(r, boxHost()?.picks().levels || []).flatMap((it) => presetItemsOf(it, places)));
    return a.ok ? { ok: true, text: addedLine(r, a.rows, labels) } : a;
  },
});
// The header follows the session: an accent band names the preset, Take is Add, Done ends it and the shield is off.
function paintMode() {
  adds.fresh();
  if (!pop) return;
  const on = presetAdd.active();
  if (on) setCapture(false);
  const { rows, clear, done } = pop.acts;
  presetAdd.cover(shown);
  pop.adding.hidden = !on;
  if (on) pop.adding.firstChild.textContent = `Add patches to ${presetAdd.label()}`;
  pop.root.toggleAttribute('data-adding', on);
  clear.hidden = on;
  done.hidden = !on;
  rows.hidden = !on;
  const word = on ? rowsWord(presetAdd.rows().length) : '';
  if (rows.textContent !== word) rows.textContent = word;
  if (on) pop.shield.hide();
  pop.ui.main.setAttribute(
    'aria-description',
    on
      ? `Adding to ${presetAdd.label()}: a click adds and nothing is sent. Esc or ${keyLabel('ctrl+e')} closes the grid.`
      : `Esc or ${keyLabel('ctrl+e')} closes the grid. Take sends the staged routes.`,
  );
  paintTake();
  if (shown) body?.render();
}
on('presetAdd', paintMode);
on('gridOpen', () => showGrid());

// After the grid's own keys (a capture listener on document), so its search boxes, line and picks take Esc first.
function popKey(e) {
  if (e.defaultPrevented || e.ctrlKey || e.metaKey || e.altKey) return;
  if (e.key === 'Escape') {
    e.preventDefault();
    e.stopPropagation();
    hideGrid();
  } else if (e.key === 'Tab') {
    // Focus stays in the popup, as in a dialog.
    const all = [...pop.root.querySelectorAll(FOCUSABLE)].filter((n) => n.offsetParent);
    const at = all.indexOf(document.activeElement);
    const next = e.shiftKey ? all[(at <= 0 ? all.length : at) - 1] : all[(at + 1) % all.length];
    if (!next) return;
    e.preventDefault();
    next.focus();
  }
}

// The main page's state as the /api/v1 answers that the body reads. The routers after the first join on item numbers.
function push() {
  if (!body || !S.cfg) return;
  const places = pagePlaces();
  const more = places.routers.slice(1).map((r, i) => ({ place: i + 1, rt: routerData(r.uid) }));
  const nm = namesNew
    ? mergeNames(
        namesReplyOf({ srcs: routerData('').srcs, dsts: routerData('').dsts, numberOffset: off() }),
        more.map(({ place, rt }) => ({ place, reply: namesReplyOf({ srcs: rt.srcs, dsts: rt.dsts, numberOffset: rt.off }) })),
        places,
      )
    : null;
  namesNew = false;
  const tally = tallyReplyOf({
    router: routerData('').uid,
    levels: routerData('').levels,
    levelNumbering: routerData('').numbering,
    defaultLevels: routerData('').defaultLevels,
    tally: routerData('').tally,
    via: routerData('').via,
  });
  // Each router's own levels go with its tally, so a route on it takes its levels (gridpanellevels.js otherRouterLevels).
  const others = more.map(({ place, rt }) => ({
    place,
    reply: tallyReplyOf({ router: rt.uid, levels: rt.levels, levelNumbering: rt.numbering, defaultLevels: rt.defaultLevels, tally: rt.tally, via: rt.via }),
  }));
  body.data({
    tally: mergeTally(tally, others),
    prot: mergeProtected(
      protectedReplyOf(protectsOf('').prot),
      more.map(({ place, rt }) => ({ place, reply: protectedReplyOf(protectsOf(rt.uid).prot) })),
    ),
    nm,
    version,
  });
  body.render();
  paintCapture();
}
// A large router sends many rows at once, so the popup reads them once a frame, and only while it shows.
const later = () => {
  if (shown) frame ||= requestAnimationFrame(() => ((frame = 0), push()));
};
// Only a tally, a protected change or a hello changes the tally, the protected list, the levels or the settings.
on('tally', () => {
  version++;
  later();
});
on('conn', later);
on('names', () => {
  namesNew = true;
  later();
});
on('hello', () => {
  version++;
  namesNew = true;
  later();
});
on('myRights', () => body?.read(panelOf()));
on('lockcover', ({ on: covers }) => {
  if (!covers) return;
  hideGrid(false);
  body?.drop();
});

let asked = false; // the last openConfirm of the body reached confirmRoutes

// The staged routes as the main page's plan, through the layout's own Confirm. It sends them as one take, with the
// patch boxes' route (host.route, desktop only) when the boxes hold one. Then a send clears the boxes too (resets), and
// the boxes' route becomes Last, as a patch of the boxes makes it (lastOf). The staged routes never make a Last: they
// can have many sources, so Last and Next would guess.
function confirmRoutes(routes, { warnings, out, onSent }) {
  const host = boxHost();
  if (!host) return;
  asked = true;
  host.confirm({ ...stagedPlanOf(routes, warnings, out, host.route?.()), onSent });
}

// The plan of the staged routes (routes) and the boxes' route (box, or null). A route from the boxes' source to a box
// destination is the boxes' route, and a same staged route joins it. The Confirm shows it apart from the staged ones.
// out gives the left-out parts (leftOutPart, gridpanelrights.js) as the main page's preview rows.
function stagedPlanOf(routes, warnings, out = [], box = null) {
  const parts = out.map((o) => {
    // A picked source that feeds nothing has no destination (Capture status).
    if (o.dst == null) return { reason: o.reason };
    const dst = dstOf(o.dst);
    const uid = routerOfItem(dst);
    return { dst, key: `${uid} ${dst.n}`, dstShow: labelNode(dst), levels: o.levels, uid, reason: o.reason };
  });
  const ends = { src: srcOf, dst: dstOf };
  if (!box) return { ...gridPlan(routes, warnings, ends), out: parts };
  const b = boxNumbers(box);
  const all = withBoxRoute(routes, b).map((r) => ({ ...r, box: r.src === b.src && b.dsts.includes(r.dst) }));
  return { ...gridPlan(all, warnings, ends), out: parts, resets: true, lastOf: patchPlan(box.src, box.dsts, box.levels) };
}

// The plan the main page's Take would confirm with staged routes, with nothing opened or changed: Save as preset
// (desktop.js). box is host.route(). Null when no staged route applies and box is null.
export function stagedPlan(box) {
  if (!body) return null;
  push();
  const { routes, warnings, out } = body.peek();
  if (!routes) return null;
  return stagedPlanOf(routes, warnings, out, box);
}

const boxNumbers = (box) => ({ src: idOf(box.src), dsts: box.dsts.map(idOf), levels: box.levels });

const adapter = () => ({
  ui: pop.ui,
  art: null,
  embedded: false,
  page: '',
  id: '',
  ready: linked,
  touched() {},
  poll: later,
  confirm: confirmRoutes,
  // The phone's Confirm is its slide sheet.
  asking: () => confirmShown() || !$('m-sheet').hidden,
  shown: () => shown,
  undo: () => emit('undoLast'),
  onLevels: pushLevels,
  paintLevels: (words) => pop.phone.paintLevels(words),
  pressMode: () => (presetAdd.active() ? adds : capturing ? captures : null),
  // The main page holds the Protects of the first router only.
  // A phone shows no tip and its names carry a short word, so a refusal says who holds the destination.
  holderOf: (d) => (layout() === 'phone' && d && !placeOf(d) && gridHold(d)?.tip) || '',
  holdOf: (d) => (placeOf(d) ? null : gridHold(d, layout() === 'phone')),
  // The words of the main page's own Confirm, on every router.
  heldBy(d) {
    const dst = dstOf(d);
    return protectedText(holdsAt(dst.n, null, routerOfItem(dst)));
  },
  // The label of a Via origin ({ router, n }), as the patch boxes show it.
  viaLabel: endSrcLabel,
  onStage(list) {
    staged = list;
    paintList();
    emit('staged');
  },
});

export const gridShown = () => shown;

// Opens the popup over the layout that shows. A valid pair in the patch boxes centres it; with none it comes back as left.
export function showGrid() {
  const host = boxHost();
  if (!host || !S.cfg || document.documentElement.dataset.sodeLock) return;
  pop ||= build();
  // Ctrl+e and the Grid button alike: typed text that is not picked takes its best match first (desktop only).
  if (!shown) host.pickTyped?.();
  const p = host.picks();
  const aim = aimOf({ src: idOf(p.src), dst: idOf(p.dsts[0]), first: !opened });
  if (!shown) back = document.activeElement;
  pop.root.hidden = false;
  shown = true;
  placeParts();
  body ||= gridBody(adapter(), panelOf());
  push();
  paintMode();
  // The desktop popup shows the main page's Levels box. The phone's has its own.
  toldLevels = null;
  if (host.levels) pullLevels();
  else if (aim?.levels) body.levels(p.levels);
  const sc = scroller();
  if (!aim && scroll && sc) sc.scrollTo(scroll.left, scroll.top);
  opened = true;
  clearInterval(tick);
  // Results and refusals fade on the clock, as on a panel page.
  tick = setInterval(() => body.render(), 1000);
  // Focus now, not in a frame. The first paint of a large grid can be slow, and an Esc before it must close the popup.
  scroller()?.focus({ preventScroll: true });
  // The view measures itself in the first frame after it shows (its ResizeObserver). The aim waits one frame more. While
  // the popup was hidden the view measured a crosspoint as 0 px, and an aim with that size scrolls nowhere.
  requestAnimationFrame(() => shown && requestAnimationFrame(() => shown && aim && (aim.src != null || aim.dst != null) && body.aim(aim)));
}

export function hideGrid(refocus = true) {
  if (!shown) return;
  setCapture(false);
  const sc = scroller();
  scroll = sc && { left: sc.scrollLeft, top: sc.scrollTop };
  if (pop.root.contains(document.activeElement)) document.activeElement.blur();
  pop.root.hidden = true;
  pop.shield.hide();
  shown = false;
  presetAdd.cover(false);
  clearInterval(tick);
  // The desktop goes back to the patch boxes (host.entry), so the next Enter takes. The phone goes back where it was.
  const entry = boxHost()?.entry;
  if (refocus && entry) entry();
  else if (refocus && back?.isConnected && !pop.root.contains(back)) back.focus({ preventScroll: true });
  back = null;
}

export const toggleGrid = () => (shown ? hideGrid() : showGrid());

// The staged list under the patch boxes (desktop). The phone has the popup's own Take and Clear. The main page's Take
// and Clear act on the list (desktop.js), so it has no buttons of its own.
function paintList() {
  paintTake();
  const box = $('grid-staged');
  if (!box) return;
  const routes = routesOf({ staged });
  const rows = stagedRows(routes);
  box.hidden = !rows.length;
  $('grid-staged-count').textContent = routesWord(routes.length);
  $('grid-staged-list').replaceChildren(...rows.map(stagedRow));
}

// The one painter of the popup's Take and Clear, from the layout's takeState (presets.js presetHost). Take is on
// whenever there is something to send or add, Clear while routes are staged. desktop.js paintTakes calls it too.
export function paintTake() {
  if (!pop) return;
  pullLevels();
  const { take, clear, capture: toggle } = pop.acts;
  const state = boxHost()?.takeState() || { word: 'Take', ok: false, disabled: true };
  const t = capturing ? { ...state, disabled: true } : state;
  if (take.textContent !== t.word) take.textContent = t.word;
  take.disabled = t.disabled;
  commitLook(take, !t.ok);
  take.classList.toggle('bl-btn--ok', t.ok);
  const base = t.ok ? "Add the patch boxes' route to the preset" : 'Take the staged routes';
  const tip = capturing
    ? 'Take is off: Capture status sends nothing. End it to take the staged routes.'
    : t.disabled
      ? 'Nothing to take: the boxes are empty and no route is staged.'
      : base;
  // While the link is down, needsLink's reason shows and this is the tip it gives back (core.js whyTip).
  if (take.hasAttribute('data-sode-tip-live')) take.setAttribute('data-sode-tip-live', tip);
  else setTip(take, tip);
  const host = boxHost();
  setLinkDisabled(take, !linked() || !!state.why, state.why);
  toggle.hidden = pop.acts.save.hidden = presetAdd.active() || !host?.save;
  if (toggle.hidden) setCapture(false);
  if (capturing) return paintCapture();
  clear.disabled = !stagedCount();
  setTip(clear, clear.disabled ? 'Nothing to clear: no route is staged.' : CLEAR_TIP);
  paintSaveButton(pop.acts.save, host?.saveWhy?.() ?? '');
}

// As a History row's route chips: a press puts the end in its patch box, Ctrl+click adds a destination. A chip of
// several destinations adds them all.
function endChip(k, label, tip, use, add) {
  const b = endButton(k, label);
  b.type = 'button';
  b.tabIndex = -1;
  setTip(b, tip);
  b.addEventListener('mousedown', (e) => e.preventDefault());
  pickOrAdd(b, use, add);
  if (k === 'dst') b.classList.add('sode-chip--staged');
  return b;
}

function stagedRow(row) {
  const find = el(
    'button',
    { class: 'bl-btn bl-btn--ghost bl-btn--icon sode__staged-find', type: 'button', 'aria-label': 'Fill the patch boxes' },
    icon('crosshair'),
  );
  setTip(find, `Fill the patch boxes with this route. ${keyLabel('ctrl+e')} finds it on the grid`);
  find.addEventListener('mousedown', (e) => e.preventDefault());
  find.addEventListener('click', () => fillRow(row));
  const host = () => boxHost();
  const src = srcOf(row.src);
  const dsts = row.dsts.map(dstOf);
  const addAll = () => dsts.forEach((d) => host()?.addEnd?.(d));
  const to =
    dsts.length === 1
      ? endChip('dst', labelNode(dsts[0]), 'Use as destination', () => host()?.useEnd?.('dst', dsts[0]), addAll)
      : endChip('dst', `${dsts.length} destinations`, 'Add all as destinations', addAll, addAll);
  return el(
    'li',
    'sode__route sode__staged-row',
    find,
    levelBar(row.levels),
    endChip('src', labelNode(src), 'Use as source', () => host()?.useEnd?.('src', src)),
    el('span', 'sode__arrow', '→'),
    to,
  );
}

// Fills the patch boxes from the row. It stages, sends and opens nothing: Ctrl+e then finds the boxes on the grid.
function fillRow(row) {
  boxHost()?.fill?.({ src: srcOf(row.src), dsts: row.dsts.map(dstOf), levels: row.levels });
}

// The main page's Take with staged routes (desktop.js). False when no confirm opened: no staged route applies now.
export const stagedCount = () => routesOf({ staged }).length;
// The routes the main page's Take sends now: box is host.route(), or null. 0 with nothing staged.
export const takeRoutes = (box) => takeCount(routesOf({ staged }), box && boxNumbers(box));
export function takeStaged() {
  if (!body) return false;
  push();
  asked = false;
  body.openConfirm();
  return asked;
}
// The main page's Clear and Esc (desktop.js).
export const dropStaged = () => body?.drop();

// The phone's Grid button; the desktop one is in the page header (homebar.js).
$('m-grid')?.addEventListener('click', () => showGrid());
