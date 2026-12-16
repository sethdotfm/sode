// The tie confirm page (docs/tielines-design.md, The Tie line picker): the last page of a take of tie routes only. It
// shows each route with its tie lines and what the take changes, and asks for the churning letter, as the take
// Confirm does (keyconfirm.js). Enter does nothing here. Back (Esc) opens the last question again with the same
// choices, so a person who chose wrong loses nothing. A Reserved tie line is named here, so the picker does not ask
// about it a second time (asksReserve).

import { el, on, icon, routerData } from './core.js';
import { trapDialog } from './dialogkeys.js';
import { lockout } from './lockout.js';
import { churnKey } from './lockrules.js';
import { keyLabel } from './keys.js';
import { levelsPhrase } from './levelview.js';
import { srcOf, dstOf, chainText, endChip, viaChip, hitsOf } from './tiepicker.js';

let ui = null; // { root, dialog, count, body, back, cancel, take, trap }
let cur = null; // { o, key, lock }
let lastKey = '';

const prefix = (uid) => routerData(uid).prefix;

function build() {
  const title = el('span', 'bl-modal__title', 'Confirm take');
  title.id = 'tieconfirm-title';
  const count = el('span', 'sode-tiepick__count');
  const body = el('div', 'bl-modal__body sode-tieconfirm__body');
  const button = (id, cls, ...kids) => {
    const b = el('button', `bl-btn ${cls}`, ...kids);
    Object.assign(b, { type: 'button', id });
    return b;
  };
  const back = button(
    'tieconfirm-back',
    'bl-btn--outline sode-btn--fill sode-tiepick__cancel sode-tieconfirm__back',
    icon('arrow-left'),
    `Back (${keyLabel('escape')})`,
  );
  const cancel = button('tieconfirm-cancel', 'bl-btn--outline sode-btn--fill sode-tiepick__cancel', 'Cancel');
  const take = button('tieconfirm-take', 'bl-btn--commit sode-tiepick__take');
  const dialog = el(
    'div',
    'bl-modal sode-tiepick sode-tieconfirm',
    el('div', 'bl-modal__header bl-modal__header--warn', title, count),
    body,
    el('div', 'bl-modal__footer sode-foot', back, cancel, take),
  );
  Object.assign(dialog, { id: 'tieconfirm-dialog', tabIndex: -1 });
  dialog.setAttribute('role', 'dialog');
  dialog.setAttribute('aria-modal', 'true');
  dialog.setAttribute('aria-labelledby', 'tieconfirm-title');
  const root = el('div', 'bl-modal-backdrop sode__scrim', dialog);
  root.id = 'tieconfirm';
  root.hidden = true;
  document.body.append(root);
  dialog.addEventListener('keydown', onKey);
  const trap = trapDialog(root, dialog, () => goBack());
  back.addEventListener('click', () => goBack());
  cancel.addEventListener('click', () => close());
  take.addEventListener('click', () => sendTake());
  ui = { root, dialog, count, body, back, cancel, take, trap };
}

// The keys of the take Confirm: the letter takes, Esc goes back. Tab stays with the trap.
function onKey(e) {
  if (!cur || e.key === 'Tab') return;
  e.preventDefault();
  e.stopPropagation();
  if (e.key === 'Escape') return goBack();
  if (e.repeat || e.ctrlKey || e.metaKey || e.altKey) return;
  if (e.key.toLowerCase() === cur.key) sendTake();
}

// reviewTake opens the page. o:
//   picks: the pick of each tie route that goes (tieflow.js pickOf): { route, path, names, prot }.
//   head: the words of the header, or ''.
//   back(): open the last question again, or null when there is none. Then Esc cancels.
//   onTake(): send the take. onClose(): a cancel.
export function reviewTake(o) {
  if (!ui) build();
  cur?.lock.cancel();
  const key = churnKey(lastKey);
  lastKey = key;
  const keyEl = el('kbd', 'sode__key sode__key--locked', key.toUpperCase());
  const n = o.picks.reduce((a, p) => a + p.names.length, 0);
  ui.count.textContent = [o.head, `${n} ${n === 1 ? 'tie line' : 'tie lines'}`].filter(Boolean).join(': ');
  const hint = o.back ? 'Esc goes back to the tie lines and keeps your choices.' : 'Esc cancels.';
  ui.body.replaceChildren(...o.picks.flatMap(routeNodes), el('div', 'sode__prompt', 'Press ', keyEl, ' to take.', el('span', 'sode__hint', hint)));
  ui.back.hidden = !o.back;
  ui.take.textContent = `Take (${key.toUpperCase()})`;
  ui.take.disabled = true;
  cur = {
    o,
    key,
    lock: lockout(() => {
      keyEl.classList.remove('sode__key--locked');
      ui.take.disabled = false;
    }),
  };
  ui.trap.show();
  ui.body.scrollTop = 0;
  ui.dialog.focus({ preventScroll: true });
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
    ? el('span', 'bl-badge sode-badge bl-badge--warn', icon('triangle-alert'), `Affected destinations: ${n || 'unknown'}`)
    : el('span', 'sode-tiepick__state', icon('circle-check'), 'Affected destinations: none');
  const reserved = hops.flatMap((h, i) =>
    h.sends && h.reserve
      ? [el('div', 'bl-alert bl-alert--warn sode-tieconfirm__reserve', `${names[i]} is Reserved by panel ${h.reserve}. The panel can change it at any time.`)]
      : [],
  );
  const where = `Router ${prefix(route.src.router)} to Router ${prefix(route.dst.router)}`;
  return [
    el(
      'section',
      'sode-tieconfirm__route',
      el('h3', 'sode-tieconfirm__sec', where),
      chain,
      el('ul', 'sode-tieconfirm__list', ...lines),
      el('div', 'sode-tieconfirm__hits', head, ...(rows.length ? [el('ul', 'sode-tiepick__hits', ...rows)] : [])),
      ...reserved,
    ),
  ];
}

function end() {
  const c = cur;
  c?.lock.cancel();
  cur = null;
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
  if (!cur?.lock.ready()) return;
  end().o.onTake();
}

// tieConfirmShown: the page is open.
export const tieConfirmShown = () => cur != null;

// A Lock closes the page, as it closes the take Confirm.
on('locking', () => close());
