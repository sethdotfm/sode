// The Tie line picker (docs/tielines-design.md, The Tie line picker; GLOSSARY.md). It opens for each question of a
// take, one after the other (tieflow.js). A question is one hop that one or more routes share. The picker shows the
// plan of the first route, and the destinations of every route of the question. The server gives the ranked paths (tiepage.go, the message
// tiePlan): the page never computes paths. The keys and the selection are in tiepickrules.js. The picker only
// chooses: tieflow.js opens the tie confirm page (tieconfirm.js), and that sends the take.
//
// Look: the source on the left, then one column for each step, then the destinations (tiepickmap.js). A cable in
// --bl-tieline runs through the chosen tie line of each step (docs/color-roles.md). A Protected choice is grey and
// says why. Under the map is the chosen path and its Affected destinations, in a box of one height.
//
// Live update: the server pushes each change that can change the plan (a tally, a Protect, a router status, the tie
// lines). While the picker is open, each one makes the page ask for the plan again with tiePlan. A change on the chosen
// path starts the lockout again and marks the changed rows (refresh). The selection never moves by itself. The server
// keeps nothing for an open picker.
//
// Protect (docs/tielines-design.md, Protect in a tie take): a person with the Protect right presses P or the shield
// of a step. The take then asks Sode to protect the upstream destination of that step's tie line after every hop
// (tieprotect.go). Without the right, the shield and the key hint are hidden and P does nothing.
//
// No path: the picker opens with each reason by name (The Tie line picker, rule 10), and Review stays off. A route that
// comes back on the live update makes the choices show.
//
// Other route: a person types a destination on the router of the source and a source on the router of the
// destination. The plan then has a path through that Other route, and the picker chooses it. Its form stays out
// of the painted plan, so a live update keeps what the person typed.

import { el, on, icon, commitLook, request, srcItem, dstItem, labelNode, routerData, tallyText, setTip, whyTip } from './core.js';
import { chord, keyLabel } from './keys.js';
import { focusBox } from './dialogkeys.js';
import { layout, onLayout, keepFocusInView } from './layout.js';
import { quiet } from './manuallink.js';
import { modal } from './modal.js';
import { lockout } from './lockout.js';
import { fmtClock, fmtTime } from './device.js';
import { showResult } from './banner.js';
import { levelsPhrase } from './levelview.js';
import { tieMap } from './tiepickmap.js';
import {
  chosen,
  choices,
  choose,
  keyStep,
  ready,
  changedText,
  shownSteps,
  memberChanges,
  countUp,
  refresh,
  tieMarked,
  hitMarked,
  pathUsable,
  heldText,
  asksReserve,
  confirmReserve,
  reservedHops,
  reserveText,
  pathKey,
  protectable,
  protectOn,
  toggleProtect,
  usedLast,
  choiceLook,
} from './tiepickrules.js';
import { withOtherRoutes, otherRouteEnds, addOtherRoute, chooseOtherRoute, storedText, chainWords, feedingHop, destsWord } from './tiepickrules.js';
import { mayProtect } from './protects.js';
import { reasonText } from './tietakerules.js';
import { endShow } from './routes.js';
import { viaWordMark } from './viaview.js';
import { tone } from './tones.js';

let ui = null; // { root, dialog, head, body, top, map, sum, one, clear, split, take, trap, pKey, dKey }
// { st, o, oneOffs, plans, hits, lock, unlocked, timer, wait, asking, again }. o: the options of pickRoute. oneOffs:
// the Other routes that the person stated ({from, to}). plans: the routes of the last 409 body. hits: the
// members whose path the live update found changed. wait: the timer of the next plan; asking: a plan is on its way;
// again: a change came while it was.
let cur = null;

// REPLAN_MS joins the changes of one burst (a take moves many crosspoints) into one plan.
const REPLAN_MS = 150;

export const srcOf = (e) => srcItem(e.n, e.name || '', e.router);
export const dstOf = (e) => dstItem(e.n, e.name || '', e.router);
const prefix = (uid) => routerData(uid).prefix;

// chainText says what a tie line carries now (Via, docs/tielines-design.md).
export const chainText = (c) => chainWords(c, (o) => srcOf(o).label, prefix);

// The standard chips of a source and a destination (routes.js endShow), and the Via mark of a tie line (viaview.js).
// On a phone the name wraps in the chip (tiepicker.css), since no tip says the rest of a cut one.
function whole(chip) {
  if (layout() === 'phone') chip.firstChild.classList.remove('bl-truncate');
  return chip;
}
export const endChip = (it, kind) => whole(endShow(kind, labelNode(it)));
export const viaChip = (name) => whole(viaWordMark(name));
// chainChips gives what a tie line carries as chips: the source, then each tie line it comes Via. Text when there is
// no one source to show.
export function chainChips(c) {
  if (!c?.origin || c.loop || c.unknown || c.nothing) return [chainText(c)];
  const via = (c.via || []).map((v) => viaChip(v.name || v.id));
  return [endChip(srcOf(c.origin), 'src'), ...(via.length ? [el('span', 'sode-tiepick__via', 'Via ', ...via)] : []), ...(c.mixed ? [' (mixed)'] : [])];
}

function build() {
  const head = el('span', 'bl-hint sode-tiepick__count');
  const top = el('div', 'sode-tiepick__top');
  const map = tieMap();
  const sum = el('div', 'bl-panel sode-tiepick__sum');
  const one = otherRouteForm();
  const body = el('div', 'bl-modal__body sode-tiepick__body', top, map.node, sum, one.node);
  const clear = el('button', 'bl-btn');
  clear.type = 'button';
  clear.id = 'tiepick-clear';
  clear.textContent = 'Clear this route';
  const cancel = el('button', 'bl-btn bl-btn--outline sode-tiepick__cancel');
  cancel.type = 'button';
  cancel.id = 'tiepick-cancel';
  cancel.textContent = 'Cancel';
  const split = el('button', 'bl-btn');
  split.type = 'button';
  split.id = 'tiepick-split';
  split.textContent = 'Choose per destination';
  setTip(split, `Give each destination of this hop its own choice (${keyLabel('d')})`);
  const pKey = el('span', null, ', ', el('kbd', null, keyLabel('p')), ' protect');
  const dKey = el('span', null, ', ', el('kbd', null, keyLabel('d')), ' per destination');
  const take = el('button', 'bl-btn bl-btn--commit sode-tiepick__take');
  take.type = 'button';
  take.id = 'tiepick-take';
  const m = modal({
    titleId: 'tiepick-title',
    title: 'Tie line picker',
    cls: 'sode-tiepick',
    rootId: 'tiepick',
    dialogId: 'tiepick-dialog',
    head: [head],
    manual: 'tiePicker',
    body,
    foot: [keyHints(pKey, dKey), split, clear, cancel, take],
    onEsc: () => close(),
  });
  const { root, dialog } = m;
  const trap = { show: m.show, hide: m.hide };
  // A click on the link gives the keys back to the picker.
  const help = dialog.querySelector('a[data-manual]');
  help.addEventListener('click', (e) => e.detail && focusBox(dialog, { preventScroll: true }));
  // The keys go to the picker before the trap on root: Tab moves between steps here.
  dialog.addEventListener('keydown', onKey);
  cancel.addEventListener('click', () => close());
  take.addEventListener('click', () => send());
  clear.addEventListener('click', () => clearRoute());
  split.addEventListener('click', () => splitHop());
  const more = el('div', { class: 'sode-tiepick__more', 'data-density': '3' });
  ui = { root, dialog, help, head, body, top, map, sum, one, more, clear, split, cancel, take, trap, pKey, dKey };
  keepFocusInView(body);
  placeParts();
}

// The phone's footer has Cancel and the main button only, in reach of a thumb. Its other buttons are with Other route,
// after the steps (tiepicker.css).
function placeParts() {
  if (!ui) return;
  const phone = layout() === 'phone';
  const { more, one, split, clear, cancel, sum, body } = ui;
  if (phone) {
    more.append(one.node, split, clear);
    sum.before(more);
  } else {
    body.append(one.node);
    cancel.before(split, clear);
    more.remove();
  }
  if (cur) paint({ quiet: true });
}
onLayout(placeParts);

// otherRouteForm: the Other route button and its form. The labels name the routers when the picker opens.
function otherRouteForm() {
  const toggle = el('button', 'bl-btn bl-btn--sm');
  toggle.type = 'button';
  toggle.id = 'tiepick-oneoff';
  toggle.textContent = 'Other route';
  setTip(toggle, 'Use a cable that is not a tie line in Sode, for this take only');
  const field = (id) => {
    const label = el('label');
    label.htmlFor = id;
    const input = el('input', 'bl-input');
    Object.assign(input, { id, type: 'number', min: '0' });
    return { label, input, node: el('div', 'bl-field sode__field', label, el('span', 'bl-number-wrap sode-number', input)) };
  };
  const from = field('tiepick-oneoff-from');
  const to = field('tiepick-oneoff-to');
  const use = el('button', 'bl-btn bl-btn--sm');
  use.type = 'button';
  use.id = 'tiepick-oneoff-use';
  use.textContent = 'Use';
  const why = el('p', 'bl-hint sode__hint sode-tiepick__oneoff-why');
  why.id = 'tiepick-oneoff-why';
  why.setAttribute('role', 'status');
  const form = el(
    'div',
    'bl-panel sode-tiepick__oneoff-form',
    el('p', 'bl-hint sode__hint', 'Sode does not know what this cable feeds on the far router, so the Affected destinations there show as unknown.'),
    el('div', 'bl-fields sode__fields', from.node, to.node),
    use,
    why,
  );
  form.id = 'tiepick-oneoff-form';
  form.hidden = true;
  // The form floats over the map, above the button, so the button and the map keep their places in a low window too.
  toggle.setAttribute('aria-expanded', 'false');
  toggle.setAttribute('aria-controls', form.id);
  toggle.addEventListener('click', () => showOtherRoute(form.hidden));
  use.addEventListener('click', () => useOtherRoute());
  return { node: el('div', 'sode-tiepick__oneoff', form, toggle), toggle, form, from, to, why };
}

function showOtherRoute(show) {
  const { one } = ui;
  one.form.hidden = !show;
  one.toggle.setAttribute('aria-expanded', String(show));
  if (show) {
    one.from.input.focus();
    // On a phone the form is in the page, under the steps. With the keyboard up, a frame later.
    if (layout() === 'phone') one.form.scrollIntoView({ block: 'nearest' });
  } else focusBox(ui.dialog, { preventScroll: true });
}

// resetOtherRoute clears the form for the route of a new picker.
function resetOtherRoute(route) {
  const { one } = ui;
  one.from.label.textContent = `Destination on Router ${prefix(route.src.router)}`;
  one.to.label.textContent = `Source on Router ${prefix(route.dst.router)}`;
  one.from.input.value = '';
  one.to.input.value = '';
  one.why.textContent = '';
  one.form.hidden = true;
  one.toggle.setAttribute('aria-expanded', 'false');
}

// useOtherRoute asks for the plan with the typed Other route and chooses the path through it.
async function useOtherRoute() {
  const c = cur;
  if (!c) return;
  const { one } = ui;
  const r = otherRouteEnds(c.st.route, one.from.input.value, one.to.input.value, (uid) => routerData(uid).off);
  if (r.why) {
    one.why.textContent = `${r.why}.`;
    return;
  }
  one.why.textContent = 'Asking the server…';
  const list = addOtherRoute(c.oneOffs, r.ends);
  const { route, m } = await askPlan(withOtherRoutes(c.o.routes(), list), c.o.at);
  if (cur !== c) return;
  if (!route) {
    one.why.textContent = m.body?.error?.message || m.err || 'The server refused the Other route.';
    return;
  }
  c.oneOffs = list;
  c.st = chooseOtherRoute(refresh(c.st, route).st, r.ends);
  one.why.textContent = '';
  startLock();
  paint({ user: true });
  showOtherRoute(false);
}

// pKey: the hint of P, which shows only with the Protect right. dKey: the hint of D, which shows only on a question
// with more than one destination.
function keyHints(pKey, dKey) {
  const k = (spec) => el('kbd', null, keyLabel(spec));
  return el('span', 'bl-hint sode-tiepick__keys', k('j'), ' ', k('k'), ' choose, ', k('h'), ' ', k('l'), ' step', pKey, dKey, ', ', k('escape'), ' cancel');
}

// mayShield: the person has the Protect right, and the picker can send a Protect (not the preset editor's).
const mayShield = () => mayProtect() && !cur?.o.use;

function onKey(e) {
  if (!cur) return;
  // In the Other route form, the keys type. Enter uses the cable.
  if (e.target.closest?.('.sode-tiepick__oneoff-form')) {
    if (chord(e) === 'enter') {
      e.preventDefault();
      e.stopPropagation();
      useOtherRoute();
    }
    return;
  }
  const c = chord(e);
  // Enter on the Manual link opens it. It is not Review.
  if (e.target === ui.help && c === 'enter') return e.stopPropagation();
  const { st, act } = keyStep(cur.st, c, mayShield());
  if ((st === cur.st && !act) || (act === 'split' && !cur.o.split)) return;
  e.preventDefault();
  e.stopPropagation();
  if (act === 'split') return splitHop();
  if (act === 'cancel') return close();
  if (act === 'send') return send();
  cur.st = st;
  paint({ user: true });
}

// pickRoute asks the server for the plan of one route and opens the picker on it. o:
//   routes(): the routes of the plan request (tietakerules.js, planRequest). at: the place in it of the route that
//   the picker shows; none for a request of one route.
//   first: { route, all }, a plan that the caller has already, so the picker does not ask again.
//   members: the routes of the question ({ at, dst }), the route at first. Their destinations show, and a change on
//   any of them marks the hop. None: the destination of the route.
//   state(route): the picker's state from the route of the 409 body (pickState or reopenState).
//   head: the hop of the question and its destinations ("A → B, for B.1 B.2"), or a function of the state that gives
//   it, or ''.
//   why: why the server refused the take before this question. The phone shows it, since the picker covers the result.
//   final: the button opens the tie confirm page ("Review"); else it goes on to the next step of the take ("Next").
//   review: the take ends on the tie confirm page, which asks about Reserved tie lines, so the picker does not.
//   onPick(st, oneOffs): the person chose a path. clear(): Clear this route, or null for none; clearText its word.
//   split(): give each destination its own question, or null. onClose(): a cancel.
//   oneOffs: the Other routes that the person stated before ({from, to}), or none.
//   use: the word of the button that chooses the path, in place of Review or Next. The preset editor uses it: the
//   picker then only chooses saved tie lines, so it has no Other route form and no Protect.
export async function pickRoute(o) {
  const { route, all, m } = o.first?.route ? o.first : await askPlan(withOtherRoutes(o.routes(), o.oneOffs), o.at);
  if (route) return open(o, o.state(route), all);
  showResult('error', 'Not sent', m.body?.error?.message || m.err || 'The server refused the route.');
  o.onClose?.();
}

// askPlan asks the server for the plan of routes, with no take. It gives { route, all }. route is the route of the
// 409 body at place at of the request, and all are every route of the body. With no at, the body must have one
// route. When the server gave no plan, it gives { m } with the answer.
async function askPlan(routes, at) {
  const m = await request('tiePlanResult', { t: 'tiePlan', routes });
  const code = m.body?.error?.code;
  const all = m.body?.routes || [];
  const route = at == null ? (all.length === 1 ? all[0] : null) : all.find((r) => r.route === at);
  if (m.status === 409 && (code === 'tie_line_needed' || code === 'no_path') && route) return { route, all };
  return { m };
}

// replan asks for the plan again while the picker is open. A change that comes while a plan is on its way asks again
// after it.
function replan() {
  const c = cur;
  if (!c || c.wait) return;
  c.wait = setTimeout(async () => {
    c.wait = 0;
    if (c.asking) {
      c.again = true;
      return;
    }
    c.asking = true;
    const { route, all } = await askPlan(withOtherRoutes(c.o.routes(), c.oneOffs), c.o.at);
    c.asking = false;
    if (cur !== c) return;
    if (route) {
      const { st, changed } = refresh(c.st, route);
      // A change on the path of another route of the question marks its destination.
      const p = chosen(st);
      const prefix = (p?.hops || []).slice(0, shownSteps(st).to + 1).map((h) => h.tie?.id || '');
      const others = (c.o.members || []).slice(1).map((x) => x.at);
      const hit = p ? memberChanges(c.plans, all, others, prefix) : [];
      c.plans = all;
      c.hits = [...new Set([...c.hits, ...hit])];
      c.st = st;
      if (changed || hit.length) startLock();
      paint({ quiet: true });
    }
    if (c.again) {
      c.again = false;
      replan();
    }
  }, REPLAN_MS);
}

for (const ev of ['tally', 'protectedRows', 'conn', 'tieLines']) on(ev, replan);

// startLock starts the lockout of the open picker again: its button waits until it ends.
function startLock() {
  const c = cur;
  c.lock?.cancel();
  c.unlocked = false;
  c.lock = lockout(() => {
    if (cur !== c) return;
    c.unlocked = true;
    paintTake();
  });
}

// review: the button of this picker opens the tie confirm page.
const review = (o) => o.final && !o.use;

function open(o, st, plans) {
  if (!ui) build();
  stop();
  cur = { st, o, oneOffs: o.oneOffs || [], plans, hits: [], unlocked: false, timer: countUp(tick) };
  resetOtherRoute(st.route);
  ui.clear.hidden = !o.clear;
  ui.clear.textContent = o.clearText || 'Clear this route';
  ui.split.hidden = !o.split;
  ui.dKey.hidden = !o.split;
  ui.take.replaceChildren(o.use || (review(o) ? 'Review' : 'Next'), el('span', 'sode__keyname', ` (${keyLabel('enter')})`));
  ui.one.node.hidden = !!o.use;
  ui.map.reset();
  startLock();
  // The map measures its rows, so the dialog shows before the first paint.
  ui.trap.show();
  quiet(ui.help);
  paint();
  focusBox(ui.dialog, { preventScroll: true });
}

// stop ends the lockout, the timer and a waiting plan of the open picker.
function stop() {
  if (!cur) return;
  cur.lock?.cancel();
  cur.timer.stop();
  clearTimeout(cur.wait);
  cur.wait = 0;
  ui.map.stop();
}

function close(sent = false) {
  if (!cur) return;
  const c = cur;
  stop();
  cur = null;
  ui.trap.hide();
  if (!sent) c.o.onClose?.();
}

// tiePickShown: the picker is open (the page leaves its keys to it).
export const tiePickShown = () => cur != null;

function paintTake() {
  ui.take.disabled = !cur.unlocked || !ready(cur.st);
  // The confirm lockout is a wait, so it gets no reason.
  whyTip(ui.take, cur.unlocked && !ready(cur.st) ? 'Choose a path that can be used.' : '');
  commitLook(ui.take, true);
}

function tick() {
  if (!cur) return;
  const now = Date.now();
  for (const n of ui.body.querySelectorAll('[data-changed]')) {
    n.textContent = changedText({ changed: n.dataset.changed, before: n.dataset.before === '1' }, now, fmtTime);
  }
}

// paint shows the state. user: the person moved the selection, so the lists glide. quiet: a live update, so no wire
// draws in again.
function paint({ user = false, quiet = false } = {}) {
  const { st, o } = cur;
  const { route } = st;
  const p = chosen(st);
  const src = srcOf(route.src);
  const dst = dstOf(route.dst);
  const shown = shownSteps(st);
  const steps = [];
  if (p) for (let s = shown.from; s <= shown.to; s++) steps.push(stepModel(s));
  ui.head.textContent = typeof o.head === 'function' ? o.head(st) : o.head || '';
  const dsts = o.members?.length ? o.members.map((x) => x.dst) : [dst];
  const to = dsts.flatMap((d, i) => (i ? [', ', labelNode(d)] : [labelNode(d)]));
  ui.top.replaceChildren(
    ...whyNode(o),
    el('div', 'sode-tiepick__route', 'Route ', labelNode(src), ' to ', ...to, `, ${levelsPhrase(route.levels, dst.router || '')}`),
    ...reasonsNode(route),
    ...reserveNode(st),
    ...storedNode(st),
    ...lastNode(st),
  );
  ui.map.paint({ src: srcEnd(src), dst: dstsEnd(st), steps, focus: st.step, user, quiet });
  ui.sum.replaceChildren(...sumNodes(st, p, src, dsts));
  ui.pKey.hidden = !mayShield();
  paintTake();
}

// reserveNode is the extra confirm of a Reserved tie line: it shows after the first press, until the path changes.
function reserveNode(st) {
  if (!reservedHops(st).length || st.reserveOk !== pathKey(chosen(st))) return [];
  const n = el('div', `${tone('warn', 'alert')} sode-tiepick__reserve`, reserveText(st, cur.o.use || 'Next'));
  n.setAttribute('role', 'alert');
  return [n];
}

// storedNode says what the tie confirm page of a preset found on its stored tie lines. A caution when the person
// must choose again, with text.
function storedNode(st) {
  const { text, warn } = storedText(st);
  if (!text) return [];
  const n = warn ? el('div', `${tone('warn', 'alert')} sode-tiepick__stored`, text) : el('p', 'bl-hint sode__hint sode-tiepick__stored', text);
  n.setAttribute('role', 'status');
  return [n];
}

function whyNode(o) {
  if (!o.why || layout() !== 'phone') return [];
  const n = el('div', `${tone('error', 'alert')} sode-tiepick__why`, o.why);
  n.setAttribute('role', 'alert');
  return [n];
}

// lastNode says why a Redo could not keep a tie line that the take used last time (lastState). A caution, with text.
function lastNode(st) {
  if (!st.lastWhy) return [];
  const n = el('div', `${tone('warn', 'alert')} sode-tiepick__stored`, st.lastWhy);
  n.setAttribute('role', 'status');
  return [n];
}

// reasonsNode names each reason when no path is usable (The Tie line picker, rule 10). An error alert, with text.
function reasonsNode(route) {
  if (route.paths.some(pathUsable)) return [];
  const list = route.reasons?.length ? route.reasons.map((x) => reasonText(x, prefix)) : ['No tie line path is usable'];
  return [
    el(
      'div',
      `${tone('error', 'alert')} sode-tiepick__reasons`,
      el('div', 'bl-alert__title', 'No usable path'),
      el('ul', 'sode-tiepick__why', ...list.map((t) => el('li', null, t))),
    ),
  ];
}

// The wire meets the pin of each end (tiepickmap.js): the source chip, and the box that holds the destination chips.
const srcEnd = (src) => [el('span', 'bl-label sode-tiepick__word', `Source on Router ${prefix(src.router || '')}`), pin(endChip(src, 'src'))];
const pin = (n) => (n.classList.add('sode-tiepick__pin'), n);

// dstsEnd shows the destinations of the question. The destination of the route that the picker shows is marked from
// its own path (st.marks.end), the others from memberChanges.
function dstsEnd(st) {
  const { o } = cur;
  const members = o.members?.length ? o.members : [{ dst: dstOf(st.route.dst) }];
  const routers = [...new Set(members.map((x) => prefix(x.dst.router || '')))];
  const word = el('span', 'bl-label sode-tiepick__word', destsWord(members.length, routers));
  const rows = members.map((x, i) => {
    const marked = i === 0 ? st.marks?.end : cur.hits.includes(x.at);
    return el('div', 'sode-tiepick__dst', endChip(x.dst, 'dst'), ...(marked ? [changedMark()] : []));
  });
  const group = pin(el('div', 'sode-tiepick__dsts', ...rows));
  group.classList.toggle('sode-tiepick__dsts--many', rows.length > 1);
  group.classList.toggle('bl-panel', rows.length > 1);
  return [word, group];
}

// changedMark marks a row that the live update or a refused take found changed. Caution color, with text.
const changedMark = (text = 'Changed') => el('span', `${tone('warn', 'badge')} sode-tiepick__mark`, text);

// stepModel gives the map one step: its head and its rows, each with a sig of all that it shows.
function stepModel(s) {
  const { st } = cur;
  const p = chosen(st);
  const hop = p.hops[s];
  const next = p.hops[s + 1];
  const hopWords = `Router ${prefix(hop.router)} to Router ${prefix(next.router)}`;
  const shield = mayShield();
  const phone = layout() === 'phone';
  const pressed = protectOn(st, hop.tie.id) && protectable(hop);
  const cs = choices(st, s);
  const rows = cs.map((c) => {
    const on = c.tie === hop.tie.id;
    const look = choiceLook(st, s, c, cs);
    const h = c.hop;
    const prot = on && protectOn(st, c.tie) && protectable(h);
    const sig = JSON.stringify([
      c.name,
      look,
      on,
      c.held,
      c.gone,
      heldText(h, fmtClock),
      chainText(h.now),
      !!h.sends,
      h.changed,
      h.before,
      prot,
      usedLast(st, s, c.tie),
      on && tieMarked(st, c.tie),
    ]);
    return { key: c.tie, sig, on, lit: on && !c.held && !c.gone, held: c.held, make: () => choiceNode(s, c, on, look, prot) };
  });
  return {
    s,
    label: `Tie lines from Router ${prefix(hop.router)} to Router ${prefix(next.router)}`,
    head: {
      sig: JSON.stringify([s, hopWords, shield, hop.tie.id, pressed, protectable(hop), phone]),
      // The step number has its own line, so a long router name wraps under it and never leaves one word alone.
      make: () => [
        el(
          'span',
          'bl-label sode-tiepick__word sode-tiepick__steptext',
          el('span', 'bl-text-strong sode-tiepick__stepno', `Step ${s + 1}: `),
          el('span', 'sode-tiepick__hop', hopWords),
        ),
        ...(shield ? [shieldNode(s, hop, pressed)] : []),
      ],
    },
    rows,
  };
}

// shieldNode is the Protect button of step s. It acts on the chosen tie line of the step. A tie line that has a
// Protect already cannot get one, so its button is off.
function shieldNode(s, hop, pressed) {
  const id = hop.tie.id;
  const name = hop.tie.name || id;
  const b = el(
    'button',
    'bl-btn bl-btn--sm sode-tiepick__shield',
    icon(pressed ? 'shield-check' : 'shield'),
    pressed ? `Protect ${name}: on` : `Protect ${name}`,
  );
  b.type = 'button';
  b.dataset.tie = id;
  if (layout() === 'phone') b.dataset.density = '3';
  b.disabled = !protectable(hop);
  b.setAttribute('aria-pressed', pressed ? 'true' : 'false');
  setTip(b, `Protect the upstream destination of ${name} after the take (${keyLabel('p')})`, 'end');
  if (b.disabled) whyTip(b, `The upstream destination of ${name} has a Protect already.`);
  b.tabIndex = -1;
  b.addEventListener('pointerdown', (e) => e.pointerType === 'mouse' && e.preventDefault());
  b.addEventListener('click', () => {
    if (!cur) return;
    cur.st = toggleProtect({ ...cur.st, step: s }, s);
    paint({ user: true });
    focusBox(ui.dialog, { preventScroll: true });
  });
  return b;
}

// LOOKS gives the class of each state of choiceLook. Each class is a literal, so the color checks see it
// (web/test/colorroles.test.mjs).
const LOOKS = {
  held: 'sode-tiepick__choice--grey',
  has: 'sode-tiepick__choice--has',
  change: 'sode-tiepick__choice--change',
  free: 'sode-tiepick__choice--free',
};

// stateNode is the word of the state of a choice. "Has it" has a check, "3 change" and "Reserved" are caution badges
// (the kit's dot, no icon), and a held choice says why it is grey.
function stateNode(look, c) {
  const h = c.hop;
  if (look.state === 'has') return el('span', 'bl-hint sode-tiepick__has', icon('circle-check'), look.text);
  if (look.state === 'change') return el('span', `${tone('warn', 'badge')} sode-tiepick__changes`, look.text);
  if (look.state === 'free') return el('span', 'bl-hint sode-tiepick__free', look.text);
  if (c.gone) return el('span', 'bl-hint sode-tiepick__off', 'Gone');
  if (!c.held && h.reserve) return el('span', `${tone('warn', 'badge')} sode-tiepick__reserved`, 'Reserved');
  return el('span', 'bl-hint sode-tiepick__off', icon('lock'), h.protect ? 'Protected' : 'No path');
}

function choiceNode(s, c, on, look, prot) {
  const h = c.hop;
  const held = heldText(h, fmtClock);
  const changed = el('span', 'bl-num sode-tiepick__ago', changedText(h, Date.now(), fmtTime));
  if (h.changed) {
    changed.dataset.changed = h.changed;
    changed.dataset.before = h.before ? '1' : '0';
  }
  // The dot has no words of its own, so its tip says what a lit one means.
  // The kit's radio shows the choice; it is inert, so the tip and the press stay on the span.
  const radio = el('input', 'bl-check__input');
  radio.type = 'radio';
  radio.checked = on;
  radio.disabled = !!c.held;
  radio.tabIndex = -1;
  radio.inert = true;
  const wire = el('span', 'sode-tiepick__wire', radio);
  setTip(wire, on ? 'Chosen tie line' : 'Choose this tie line');
  // The Best badge always holds its room, so no row changes size when the best one moves.
  const best = el('span', 'bl-badge sode-tiepick__best', 'Best');
  if (!look.best) {
    best.dataset.off = '';
    best.setAttribute('aria-hidden', 'true');
  }
  const b = el(
    'button',
    'bl-panel sode-tiepick__choice',
    wire,
    el(
      'span',
      'sode-tiepick__id',
      el('span', 'bl-text-strong sode-tiepick__tie', c.name),
      el('span', 'bl-hint sode-tiepick__now', el('span', 'sode-tiepick__currently', 'Currently'), ' ', ...chainChips(h.now)),
    ),
    el('span', 'sode-tiepick__slot', best, stateNode(look, c)),
    el(
      'span',
      'bl-hint sode-tiepick__detail',
      ...(held ? [el('span', 'sode-tiepick__held', `${held}.`)] : []),
      ...(c.gone ? [el('span', 'sode-tiepick__held', 'Not in the plan now.')] : []),
      changed,
      ...(prot ? [el('span', 'sode-tiepick__protect', icon('shield'), 'Protect after the take')] : []),
      ...(usedLast(cur.st, s, c.tie) ? [el('span', 'bl-badge sode-tiepick__last', 'Used last time')] : []),
      ...(on && tieMarked(cur.st, c.tie) ? [changedMark()] : []),
    ),
  );
  b.type = 'button';
  b.dataset.tie = c.tie;
  b.setAttribute('role', 'option');
  b.setAttribute('aria-selected', on ? 'true' : 'false');
  b.classList.toggle('sode-tiepick__choice--on', on);
  b.classList.toggle('sode-tiepick__choice--held', c.held);
  // The chosen row has no fill (O3): its dot and aria-selected mark it. The kit's locked look marks a held one.
  b.classList.toggle('bl-xpt--locked', c.held);
  b.classList.add(LOOKS[look.state]);
  b.classList.toggle('sode-tiepick__choice--best', look.best);
  // The selection is the focus of the list: a mouse press keeps the focus on the dialog, so the keys stay with the
  // picker. A touch keeps its default, so the list can scroll.
  b.tabIndex = -1;
  b.addEventListener('pointerdown', (e) => e.pointerType === 'mouse' && e.preventDefault());
  b.addEventListener('click', () => {
    if (!cur) return;
    cur.st = choose(cur.st, s, c.tie);
    paint({ user: true });
    focusBox(ui.dialog, { preventScroll: true });
  });
  return b;
}

// What an Affected destination shows now. When it takes the downstream end of a tie line on the chosen path, it shows
// what that tie line carries. Else it shows the tally of its router.
export function nowShows(e, p) {
  const t = routerData(e.router).tally.get(e.n);
  const s = t ? [...t.values()][0] : null;
  const i = feedingHop(p, e.router, s);
  return i >= 0 ? chainText(p.hops[i].now) : tallyText(s, e.router);
}

// hitsOf gives the lines of the Affected destinations of path p, and their count. will false: the words before the lines
// say what each one will show.
export function hitsOf(p, src, mark = () => false, will = true) {
  const rows = p.affected.map((e) =>
    el(
      'li',
      'sode-tiepick__hit',
      labelNode(dstOf(e)),
      `: currently ${nowShows(e, p)}${will ? `, will show ${src.label}` : ''}`,
      ...(mark(e) ? [' ', changedMark('New')] : []),
    ),
  );
  if (p.others) rows.push(el('li', 'sode-tiepick__hit', `${p.others} more that you cannot see`));
  for (const u of p.unknown || []) {
    const what =
      u.why === 'one_off' ? 'unknown downstream of an Other route' : `unknown (Router ${prefix(u.router)} ${u.why === 'down' ? 'down' : 'not read'})`;
    rows.push(el('li', 'sode-tiepick__hit', what));
  }
  if (p.loop) rows.push(el('li', 'sode-tiepick__hit', '∞ the chain comes back to a tie line'));
  return { rows, n: p.affected.length + (p.others || 0) };
}

// The list of Affected destinations keeps the room of the most that any path of the route gives. That is two to a
// line, up to two lines. Thus the box does not change size when the person moves.
const HIT_LINES = 2;
const hitLines = (route) =>
  Math.min(
    Math.ceil(Math.max(0, ...route.paths.map((x) => x.affected.length + (x.others ? 1 : 0) + (x.unknown?.length || 0) + (x.loop ? 1 : 0))) / 2),
    HIT_LINES,
  );

// sumNodes: the chosen path as chips, its state in words, and its Affected destinations.
function sumNodes(st, p, src, dsts) {
  const ties = p ? p.hops.slice(0, -1).map((h) => h.tie?.name || h.tie?.id) : [];
  const arrow = () => icon('arrow-right');
  const chips = [endChip(src, 'src'), ...ties.flatMap((t) => [arrow(), viaChip(t)]), arrow(), ...dsts.map((d) => endChip(d, 'dst'))];
  const { rows, n } = p ? hitsOf(p, src, (e) => hitMarked(st, e)) : { rows: [], n: 0 };
  let state;
  if (!ready(st)) state = el('span', 'bl-text-disabled sode-tiepick__state sode-tiepick__state--off', icon('lock'), 'No usable path');
  else if (rows.length)
    state = el('span', `${tone('warn', 'badge')} sode-tiepick__state sode-tiepick__state--warn`, `Affected destinations: ${n || 'unknown'}`);
  else state = el('span', 'sode-tiepick__state', icon('circle-check'), 'Affected destinations: none');
  const mark = st.marks?.affected ? [changedMark()] : [];
  const list = el('ul', 'bl-hint sode-tiepick__hits', ...rows);
  list.style.setProperty('--sode-tiepick-hit-lines', hitLines(st.route));
  list.hidden = !hitLines(st.route);
  return [el('div', 'sode-tiepick__path', el('b', null, 'Path:'), ...chips, el('span', 'sode-tiepick__head', state, ...mark)), list];
}

// send: the person chose the path. A Reserved tie line asks one more time first, and the lockout starts again. On a
// take that ends on the tie confirm page, that page asks in its place.
function send() {
  if (!cur?.unlocked || !ready(cur.st)) return;
  if (asksReserve(cur.st, !!cur.o.review)) {
    cur.st = confirmReserve(cur.st);
    startLock();
    return paint({ quiet: true });
  }
  const { st, o, oneOffs } = cur;
  close(true);
  o.onPick(st, oneOffs);
}

// splitHop gives each destination of the question its own question.
function splitHop() {
  const o = cur?.o;
  if (!o?.split) return;
  close(true);
  o.split();
}

function clearRoute() {
  const o = cur?.o;
  if (!o?.clear) return;
  close(true);
  o.clear();
}

// A Lock closes the picker, as it closes the take Confirm.
on('locking', () => close());
