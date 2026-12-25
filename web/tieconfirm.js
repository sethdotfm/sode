// The tie confirm page (docs/tielines-design.md, The Tie line picker): the last page of a take of tie routes only. It
// shows each route with its tie lines and what the take changes, and asks for the churning letter, as the take
// Confirm does (keyconfirm.js). Enter does nothing here. Back (Esc) opens the last question again with the same
// choices, so a person who chose wrong loses nothing. A Reserved tie line is named here, so the picker does not ask
// about it a second time (asksReserve).

import { el, on, icon, routerData, routerOfItem, commitLook, labelNode } from './core.js';
import { focusBox } from './dialogkeys.js';
import { NO_TAKE, onRouterChange, drawnAs, pinFoot, unpin, redrawBody } from './confirmlive.js';
import { layout, onLayout } from './layout.js';
import { modal } from './modal.js';
import { lockout } from './lockout.js';
import { churnKey } from './lockrules.js';
import { keyLabel, isLetter } from './keys.js';
import { levelsPhrase } from './levelview.js';
import { PREVIEW_DRAW, nowOf, rightsNote } from './plans.js';
import { tieHeld } from './tieheld.js';
import { previewNodes } from './preview.js';
import { srcOf, dstOf, chainText, endChip, viaChip, hitsOf } from './tiepicker.js';
import { tone } from './tones.js';

let ui = null; // { root, dialog, count, body, back, cancel, take, trap }
let cur = null; // { o, text, key, lock }
let lastKey = '';

const prefix = (uid) => routerData(uid).prefix;

function build() {
  const count = el('span', 'bl-hint sode-tiepick__count');
  const body = el('div', 'bl-modal__body sode-tieconfirm__body');
  const button = (id, cls, ...kids) => {
    const b = el('button', `bl-btn ${cls}`, ...kids);
    Object.assign(b, { type: 'button', id });
    return b;
  };
  const back = button(
    'tieconfirm-back',
    'bl-btn--outline sode-tiepick__cancel sode-tieconfirm__back',
    icon('arrow-left'),
    'Back',
    el('span', 'sode__keyname', ` (${keyLabel('escape')})`),
  );
  const cancel = button('tieconfirm-cancel', 'bl-btn--outline sode-tiepick__cancel', 'Cancel');
  const take = button('tieconfirm-take', 'bl-btn--commit sode-tiepick__take');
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
  const trap = { show: m.show, hide: m.hide };
  dialog.addEventListener('keydown', onKey);
  back.addEventListener('click', () => goBack());
  cancel.addEventListener('click', () => close());
  take.addEventListener('click', () => sendTake());
  // The buttons are a finger's size on a phone (Density 3).
  const size = () => (layout() === 'phone' ? (take.parentNode.dataset.density = '3') : delete take.parentNode.dataset.density);
  onLayout(size);
  size();
  ui = { root, dialog, count, body, back, cancel, take, trap };
}

// The keys of the take Confirm: the letter takes, Esc goes back. Tab stays with the trap.
function onKey(e) {
  if (!cur || e.key === 'Tab') return;
  e.preventDefault();
  e.stopPropagation();
  if (e.key === 'Escape') return goBack();
  if (e.repeat || e.ctrlKey || e.metaKey || e.altKey) return;
  if (isLetter(e, cur.key)) sendTake();
}

// reviewTake opens the page. o:
//   picks: the pick of each tie route that goes (tieflow.js pickOf): { route, path, names, prot }.
//   plan: the take's plan with the items that go, for the Rights.
//   head: the words of the header, or ''.
//   back(): open the last question again, or null when there is none. Then Esc cancels.
//   onTake(): send the take. onClose(): a cancel.
export function reviewTake(o) {
  if (!ui) build();
  const n = o.picks.reduce((a, p) => a + p.names.length, 0);
  ui.count.textContent = [o.head, `${n} ${n === 1 ? 'tie line' : 'tie lines'}`].filter(Boolean).join(': ');
  ui.back.hidden = !o.back;
  draw(o, planNodes(o));
  ui.trap.show();
  ui.body.scrollTop = 0;
  focusBox(ui.dialog, { preventScroll: true });
}

// heldOf: the Protect that stops the route of a pick now (tieheld.js), or null.
const heldOf = ({ route, path, names }) => tieHeld(dstOf(route.dst), route.levels, path, names);

// A route that a Protect stops is a left-out row of the table, as in the take Confirm, and has no section of its own.
function planNodes(o) {
  const goes = o.picks.filter((p) => !heldOf(p));
  return [rightsNote(o.plan), ...previewNodes(tiePreview(o.picks), PREVIEW_DRAW), ...goes.flatMap(routeNodes)].filter(Boolean);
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
  const stopped = none || !!rightsNote(o.plan);
  const hint = o.back ? 'Esc goes back to the tie lines and keeps your choices.' : 'Esc cancels.';
  ui.body.replaceChildren(
    ...nodes,
    el(
      'div',
      'sode__prompt',
      ...(none ? [el('span', null, 'Nothing to take: each route is left out.')] : stopped ? [] : [el('span', 'sode__keyname', 'Press ', keyEl, ' to take.')]),
      el('span', 'bl-hint sode__hint sode__keyname', hint),
    ),
  );
  ui.take.replaceChildren('Take ', cap);
  ui.take.setAttribute('aria-keyshortcuts', key.toUpperCase());
  ui.take.disabled = true;
  commitLook(ui.take, true);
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
      will: [{ id: `${routerOfItem(src)} ${src.n}`, levels, show: labelNode(src) }],
      now: nowOf(dst.n, levels, uid, true),
    });
  }
  return { routes, out };
}

// routeNodes: one route as a chain of chips, then what its take changes, then each Reserved tie line by name.
function routeNodes(pick) {
  const { route, path, names, prot } = pick;
  const src = srcOf(route.src);
  const dst = dstOf(route.dst);
  const hops = path.hops.slice(0, -1);
  const wire = () => el('span', 'sode-tieconfirm__wire');
  const chain = el('div', 'sode-tieconfirm__chain', endChip(src, 'src'), ...names.flatMap((t) => [wire(), viaChip(t)]), wire(), endChip(dst, 'dst'));
  const { rows, n } = hitsOf(path, src);
  const lines = [
    el('li', null, endChip(dst, 'dst'), ` will show ${src.label}, ${levelsPhrase(route.levels, dst.router || '')}`),
    ...hops.map((h, i) =>
      el(
        'li',
        null,
        viaChip(names[i]),
        h.sends ? ` currently carries ${chainText(h.now)}, will carry ${src.label}` : ` carries ${src.label} already`,
        ...(prot.includes(names[i]) ? [el('span', 'sode-tiepick__protect', icon('shield'), 'Protect after the take')] : []),
      ),
    ),
  ];
  const head = rows.length
    ? el('span', tone('warn', 'badge'), `Affected destinations: ${n || 'unknown'}`)
    : el('span', 'sode-tiepick__state', icon('circle-check'), 'Affected destinations: none');
  const reserved = hops.flatMap((h, i) =>
    h.sends && h.reserve
      ? [el('div', `${tone('warn', 'alert')} sode-tieconfirm__reserve`, `${names[i]} is Reserved by panel ${h.reserve}. The panel can change it at any time.`)]
      : [],
  );
  const where = `Router ${prefix(route.src.router)} to Router ${prefix(route.dst.router)}`;
  return [
    el(
      'section',
      'sode-tieconfirm__route',
      el('h3', 'bl-label sode-tieconfirm__sec', where),
      chain,
      el('ul', 'sode-tieconfirm__list', ...lines),
      el('div', 'sode-tieconfirm__hits', head, ...(rows.length ? [el('ul', 'bl-hint sode-tiepick__hits', ...rows)] : [])),
      ...reserved,
    ),
  ];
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
