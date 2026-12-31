// The tie confirm page (docs/tielines-design.md, The Tie line picker): the last page of a take of tie routes only. It
// shows each route with its tie lines and what the take changes, and asks for the churning letter, as the take
// Confirm does (keyconfirm.js). A phone has the slider of its Confirm sheet (slide.js). Enter does nothing here. Back
// (Esc) opens the last question again with the same choices, so a person who chose wrong loses nothing. A Reserved tie
// line is named here, so the picker does not ask about it a second time (asksReserve).
//
// No Take is where the picker's Review or Clear was, and no choice of the picker is where Back was. So a second press in
// one place does nothing (tiepicker.css).

import { el, on, icon, routerData, routerOfItem, commitLook, labelNode } from './core.js';
import { focusBox } from './dialogkeys.js';
import { NO_TAKE, onRouterChange, drawnAs, pinFoot, unpin, redrawBody, changeNote } from './confirmlive.js';
import { modal } from './modal.js';
import { lockout } from './lockout.js';
import { churnKey } from './lockrules.js';
import { takeWord } from './gridpanelphone.js';
import { keyLabel, isLetter } from './keys.js';
import { PREVIEW_DRAW, nowOf, rightsNote, planBlocked } from './plans.js';
import { slider } from './slide.js';
import { layout, onLayout } from './layout.js';
import { fmtTime } from './device.js';
import { tieHeld } from './tieheld.js';
import { previewNodes } from './preview.js';
import { srcOf, dstOf, chainText, endChip, viaChip, hitsOf } from './tiepicker.js';
import { pathKey } from './tiepickrules.js';
import { tone } from './tones.js';

let ui = null; // { root, dialog, count, body, back, cancel, take, slide, handle, track, trap }
let cur = null; // { o, text, key, lock }
let lastKey = '';
const note = changeNote();

const prefix = (uid) => routerData(uid).prefix;

function build() {
  const count = el('span', 'bl-hint sode-tiepick__count');
  const body = el('div', 'bl-modal__body sode-tieconfirm__body');
  const button = (id, cls, ...kids) => {
    const b = el('button', `bl-btn ${cls}`, ...kids);
    Object.assign(b, { type: 'button', id });
    return b;
  };
  const back = button('tieconfirm-back', 'bl-btn--outline sode-tiepick__cancel sode-tieconfirm__back');
  const cancel = button('tieconfirm-cancel', 'bl-btn--outline sode-tiepick__cancel', 'Cancel');
  const take = button('tieconfirm-take', 'bl-btn--commit sode-tiepick__take');
  const handle = el('div', { class: 'sode__slide-handle', id: 'tieconfirm-handle', role: 'slider', tabindex: '0', 'aria-label': 'Slide to take' }, '→');
  for (const [k, v] of Object.entries({ min: 0, max: 100, now: 0 })) handle.setAttribute(`aria-value${k}`, v);
  const track = el('div', { class: 'sode__slide', id: 'tieconfirm-slide' }, el('span', 'sode__slide-label', 'Slide to take'), handle);
  const slide = slider({ track, handle, ready: () => !!cur?.lock.ready(), done: () => sendTake() });
  const m = modal({
    titleId: 'tieconfirm-title',
    title: 'Confirm take',
    cls: 'sode-tiepick sode-tieconfirm',
    rootId: 'tieconfirm',
    dialogId: 'tieconfirm-dialog',
    head: [count],
    body,
    foot: [back, cancel, take],
    onEsc: () => goBack(),
  });
  const { root, dialog } = m;
  // Not in the body, which scrolls: the sentence is always in view, over the buttons.
  const prompt = el('div', 'sode__prompt sode__confirm-prompt');
  body.after(prompt);
  const trap = { show: m.show, hide: m.hide };
  dialog.addEventListener('keydown', onKey);
  back.addEventListener('click', () => pressBack());
  cancel.addEventListener('click', () => close());
  take.addEventListener('click', () => sendTake());
  ui = { root, dialog, count, body, prompt, back, cancel, take, slide, handle, track, trap };
  placeParts();
}

// On a phone, Back and Cancel are in the header, Back where the picker has its title. The slider is alone where the
// picker's buttons were.
function placeParts() {
  if (!ui) return;
  const { dialog, back, cancel, take, track } = ui;
  const phone = layout() === 'phone';
  for (const b of [back, cancel]) phone ? (b.dataset.density = '3') : delete b.dataset.density;
  if (phone) {
    dialog.querySelector('.bl-modal__header').prepend(back, cancel);
    take.replaceWith(track);
  } else {
    dialog.lastElementChild.prepend(back, cancel);
    track.replaceWith(take);
  }
}
onLayout(placeParts);

// The keys of the take Confirm: the letter takes, Esc goes back. Tab stays with the trap. A phone shows no letter, so
// there only the slider takes.
function onKey(e) {
  if (!cur || e.key === 'Tab') return;
  if (e.target === ui.handle && (e.key === 'ArrowRight' || e.key === 'End')) return;
  e.preventDefault();
  e.stopPropagation();
  if (e.key === 'Escape') return goBack();
  if (e.repeat || e.ctrlKey || e.metaKey || e.altKey) return;
  if (layout() !== 'phone' && isLetter(e, cur.key)) sendTake();
}

// reviewTake opens the page. o:
//   picks: the pick of each tie route that goes (tieflow.js pickOf): { route, path, names, prot }.
//   plan: the take's plan with the items that go, for the Rights.
//   head: the words of the header, or ''.
//   back(): open the last question again, or null when there is none. Then Esc cancels, and choose() opens the
//   question of each stored tie line.
//   onTake(): send the take. onClose(): a cancel.
export function reviewTake(o) {
  if (!ui) build();
  const n = new Set(o.picks.flatMap((p) => p.names)).size;
  ui.count.textContent = [o.head, `${n} ${n === 1 ? 'tie line' : 'tie lines'}`].filter(Boolean).join(': ');
  if (o.back) ui.back.replaceChildren(icon('arrow-left'), 'Back', el('span', 'sode__keyname', ` (${keyLabel('escape')})`));
  else ui.back.replaceChildren('Tie lines');
  note.reset();
  draw(o, planNodes(o));
  ui.trap.show();
  ui.body.scrollTop = 0;
  focusBox(ui.dialog, { preventScroll: true });
}

// heldOf: the Protect that stops the route of a pick now (tieheld.js), or null.
const heldOf = ({ route, path, names }) => tieHeld(dstOf(route.dst), route.levels, path, names);

// tieGroups puts the routes that go together by source and tie lines: { p, src, picks }. p is the path of the first one. A
// route can find its tie line switched by one before it, a left-out one too. So a hop sends when it sends for one of them.
function tieGroups(picks) {
  const out = new Map();
  for (const p of picks) {
    const src = srcOf(p.route.src);
    const key = `${routerOfItem(src)} ${src.n} ${pathKey(p.path)}`;
    if (!out.has(key)) out.set(key, { src, picks: [] });
    out.get(key).picks.push(p);
  }
  return [...out.values()].filter((g) => g.picks.some((p) => !heldOf(p)));
}

// A take with more paths or routes than this shows its paths as lines, not as chains of chips. The lines with an Affected
// destination are then over the table, so a long table does not hide them.
const CHAINS_MAX = 2;
const CHAIN_ROUTES_MAX = 4;

// A route that a Protect stops is a left-out row of the table, as in the take Confirm. First comes what the take changes
// besides its routes, then the routes, then the tie lines that change nothing else.
function planNodes(o) {
  const groups = tieGroups(o.picks).map(readGroup);
  const [count, ...table] = previewNodes(tiePreview(o.picks), PREVIEW_DRAW, { short: true });
  const why = blockText(o);
  const head = [why && (rightsNote(o.plan) || el('div', 'bl-text-strong', why))].filter(Boolean);
  if (groups.length <= CHAINS_MAX && o.picks.length <= CHAIN_ROUTES_MAX) return [...head, count, ...table, ...groups.map(chainNode)];
  const loud = groups.filter((g) => g.loud);
  const quiet = groups.filter((g) => !g.loud);
  return [
    ...head,
    count,
    ...(loud.length ? [loudNode(loud)] : []),
    ...table,
    ...(quiet.length
      ? [
          el(
            'section',
            'sode-tieconfirm__route',
            el(
              'h3',
              'bl-label sode-tieconfirm__sec',
              `${quiet.length === 1 ? 'This path changes' : `These ${quiet.length} paths change`} no other destination`,
            ),
            el('ul', 'sode-tieconfirm__quiet', ...quiet.map((g) => el('li', 'sode-tieconfirm__line', ...tieLines(g)))),
          ),
        ]
      : []),
  ];
}

// loudNode: one head with the count of every Affected destination, then a line for each group and what it changes. They
// will show what the line says that the tie line will carry.
function loudNode(loud) {
  const n = loud.reduce((a, g) => a + g.n, 0);
  const unsure = loud.some((g) => g.hits.length && !g.n);
  const head =
    n || unsure
      ? el('span', `${tone('warn', 'badge')} sode-tieconfirm__affected`, `Affected destinations: ${n || 'unknown'}${n && unsure ? ' or more' : ''}`)
      : null;
  const rows = loud.map((g) =>
    el('li', 'sode-tieconfirm__line', ...tieLines(g), ...(g.hits.length ? [el('ul', 'bl-hint sode-tiepick__hits', ...hitRows(g, false))] : []), ...reserves(g)),
  );
  return el('section', 'sode-tieconfirm__route', ...(head ? [el('div', null, head)] : []), el('ul', 'sode-tieconfirm__loud', ...rows));
}

// lostRouter: the router of a hop that has no link now, or undefined. The plan of the take knows its destinations only.
const lostRouter = (o) => o.picks.flatMap((p) => p.path.hops.map((h) => h.router)).find((uid) => routerData(uid).link !== 'up');

// blockText says what stops the whole take now, or ''. It is the first line of the page.
function blockText(o) {
  const why = rightsNote(o.plan)?.textContent || planBlocked(o.plan).block?.text;
  if (why) return why;
  const lost = lostRouter(o);
  return lost ? `Sode is not connected to Router ${prefix(lost)}.` : '';
}

// nothingGoes: a Protect stops each route, so a take would send nothing.
const nothingGoes = (o) => o.picks.every(heldOf);

// draw puts nodes and a new letter on the page and starts the lockout.
function draw(o, nodes) {
  cur?.lock.cancel();
  const text = drawnAs(nodes);
  const key = churnKey(lastKey);
  lastKey = key;
  // The letter is bold text in the sentence; its key cap is on the button, as in the take Confirm.
  const keyEl = el('strong', null, key.toUpperCase());
  const cap = el('kbd', 'sode__key sode__key--locked sode__keyname', key.toUpperCase());
  const none = nothingGoes(o);
  const stopped = none || !!blockText(o);
  const hint = o.back ? 'Esc goes back to the tie lines and keeps your choices.' : 'Press Esc to cancel.';
  ui.body.replaceChildren(...nodes, ...[note.node(tiePreview(o.picks).routes, PREVIEW_DRAW.words)].filter(Boolean));
  ui.prompt.replaceChildren(
    ...(none ? [el('span', null, 'Nothing to take: each route is left out.')] : stopped ? [] : [el('span', 'sode__keyname', 'Press ', keyEl, ' to take.')]),
    el('span', 'bl-hint sode__hint sode__keyname', hint),
  );
  const word = takeWord(o.picks.filter((p) => !heldOf(p)).length);
  ui.take.replaceChildren(word, ' ', cap);
  const label = `Slide to ${word.toLowerCase()}`;
  ui.track.querySelector('.sode__slide-label').textContent = label;
  ui.handle.setAttribute('aria-label', label);
  ui.take.setAttribute('aria-keyshortcuts', key.toUpperCase());
  ui.take.disabled = true;
  commitLook(ui.take, true);
  ui.slide.reset(true);
  cur = {
    o,
    text,
    key,
    lock: stopped
      ? NO_TAKE
      : lockout(() => {
          cap.classList.remove('sode__key--locked');
          ui.take.disabled = false;
          commitLook(ui.take);
          ui.slide.enable();
        }),
  };
}

// The page shows each change of the router as the take Confirm does (keyconfirm.js): names, Currently and Protects. The server checks the tie
// lines and the Affected destinations at the take (tie_line_changed). True when the page is drawn again.
function changed() {
  if (!cur) return false;
  const { o, text } = cur;
  const nodes = planNodes(o);
  if (drawnAs(nodes) === text) return false;
  const onTake = document.activeElement === ui.take;
  pinFoot(ui.dialog);
  const kept = redrawBody(ui.body, () => draw(o, nodes));
  if (onTake || !kept) focusBox(ui.dialog, { preventScroll: true });
  return true;
}
onRouterChange(changed);
on('conn', changed);

// The preview table (preview.js) above the tie line rows: each destination with what it has now and the typed source it
// will show. The destination's own router names Currently, so a tie route never reads as already there.
function tiePreview(picks) {
  const routes = [],
    out = [];
  for (const pick of picks) {
    const { route } = pick;
    const src = srcOf(route.src);
    const dst = dstOf(route.dst);
    const uid = routerOfItem(dst);
    const levels = [...route.levels].sort((a, b) => a - b);
    const row = { dst, key: `${uid} ${dst.n}`, dstShow: labelNode(dst), uid };
    const held = heldOf(pick);
    if (held) {
      out.push({ ...row, levels, reason: held.text });
      continue;
    }
    routes.push({
      ...row,
      will: [{ id: `${routerOfItem(src)} ${src.n}`, levels, show: labelNode(src), badge: el('span', 'bl-badge', `Via ${pick.names.join(', ')}`) }],
      now: nowOf(dst.n, levels, uid, true),
    });
  }
  return { routes, out };
}

// hitRows: a line for each destination that the group changes besides its own. Routes of one group can name the same one.
const hitRows = ({ src, picks }, will = true) => [
  ...new Map(picks.flatMap((p) => hitsOf(p.path, src, undefined, will).rows.map((r) => [r.textContent, r]))).values(),
];

// readGroup reads what a group changes. hops: each with its name and sends. hits: the Affected destinations. loud: the
// person must look at more than its routes.
function readGroup({ src, picks }) {
  const [{ route, path, names }] = picks;
  const goes = picks.filter((p) => !heldOf(p));
  const hops = path.hops.slice(0, -1).map((h, i) => ({
    ...h,
    name: names[i],
    now: picks.find((p) => p.path.hops[i].sends)?.path.hops[i].now || h.now,
    sends: picks.some((p) => p.path.hops[i].sends),
    protect: goes.some((p) => p.prot.includes(names[i])),
  }));
  const n = Math.max(...picks.map((p) => hitsOf(p.path, src).n));
  // A change a short time ago can mean that somebody uses the tie line now.
  const lately = picks.some((p) => p.path.changedLately);
  const hits = hitRows({ src, picks });
  const loud = hits.length > 0 || lately || hops.some((h) => h.protect || (h.sends && (h.reserve || h.now?.mixed)));
  return { route, src, dsts: goes.map((p) => dstOf(p.route.dst)), picks, hops, hits, n, loud };
}

// tieLines: what each tie line of a group carries now and will carry, and its last change if Sode knows it.
const tieLines = ({ hops, src }) =>
  hops.map((h) =>
    el(
      'div',
      null,
      el('strong', null, h.name),
      h.sends ? ` currently carries ${chainText(h.now)}, will carry ${src.label}` : ` carries ${src.label} already`,
      h.sends && h.changed ? `, changed ${h.before ? 'before ' : ''}${fmtTime(h.changed)}` : '',
      h.protect ? el('span', 'sode-tiepick__protect', icon('shield'), 'Protect after the take') : null,
    ),
  );

const reserves = ({ hops }) =>
  hops
    .filter((h) => h.sends && h.reserve)
    .map((h) =>
      el('div', `${tone('warn', 'alert')} sode-tieconfirm__reserve`, `${h.name} is Reserved by panel ${h.reserve}. The panel can change it at any time.`),
    );

// effects: the Affected destinations of a group and its Reserved tie lines.
const effects = (g) => [
  g.hits.length
    ? el(
        'div',
        'sode-tieconfirm__hits',
        el('span', `${tone('warn', 'badge')} sode-tieconfirm__affected`, `Affected destinations: ${g.n || 'unknown'}`),
        el('ul', 'bl-hint sode-tiepick__hits', ...g.hits),
      )
    : el('span', 'sode-tiepick__state', icon('circle-check'), 'Affected destinations: none'),
  ...reserves(g),
];

// chainNode: a group as a chain of chips, then what the take changes.
function chainNode(g) {
  const { route, src, dsts, hops } = g;
  const wire = () => el('span', 'sode-tieconfirm__wire');
  const chain = el(
    'div',
    'sode-tieconfirm__chain',
    endChip(src, 'src'),
    ...hops.flatMap((h) => [wire(), viaChip(h.name)]),
    wire(),
    ...dsts.map((d) => endChip(d, 'dst')),
  );
  const where = `Router ${prefix(route.src.router)} to Router ${prefix(route.dst.router)}`;
  return el('section', 'sode-tieconfirm__route', el('h3', 'bl-label sode-tieconfirm__sec', where), chain, ...tieLines(g), ...effects(g));
}

function end() {
  const c = cur;
  c?.lock.cancel();
  cur = null;
  unpin(ui.dialog);
  ui.trap.hide();
  return c;
}

function goBack() {
  if (!cur) return;
  if (!cur.o.back) return close();
  end().o.back();
}

// The button of goBack also opens the questions of a preset that needed none.
function pressBack() {
  if (!cur) return;
  const { back, choose } = end().o;
  (back || choose)();
}

function close() {
  if (!cur) return;
  end().o.onClose?.();
}

function sendTake() {
  if (!cur?.lock.ready() || changed()) return;
  end().o.onTake();
}

// tieConfirmShown: the page is open.
export const tieConfirmShown = () => cur != null;

// A Lock closes the page, as it closes the take Confirm.
on('locking', () => close());
