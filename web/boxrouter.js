// The default router of each patch box ('src', 'dst'): a bare number in the box means a number on it. Kept for this
// browser by router UID, since an administrator can change a prefix. A new browser, or a router that is gone, gives
// the first router. With one router the button hides. The button shows the router the box's text names while it names
// one (routerNamed), but typed text never changes the default.
import { S, el, icon, on, routerData, setTip } from './core.js';
import { readJSON, writeJSON } from './store.js';
import { hideTip } from './tooltip.js';
import { keyLabel, ariaKeys, chord } from './keys.js';

const KEY = 'sode-box-routers';
// The desktop's key for the router button of the box with the focus (desktopkeys.js).
export const ROUTER_CHORD = 'alt+r';

// boxRouter is the default router of box k, as a routerData UID: blank for the first router.
export function boxRouter(k) {
  const uid = readJSON(KEY, {})?.[k];
  return uid && S.routers.slice(1).some((r) => r.uid === uid) ? uid : '';
}

// setBoxRouter makes router uid (a routerData UID) the default of box k.
export function setBoxRouter(k, uid) {
  const all = readJSON(KEY, {}) || {};
  writeJSON(KEY, { ...all, [k]: uid && uid !== S.routers[0]?.uid ? uid : undefined });
}

// nextRouter is the router after router uid in the list, the first after the last, as a routerData UID.
export function nextRouter(uid) {
  const now = routerData(uid).uid;
  const i = S.routers.findIndex((r) => r.uid === now);
  const next = S.routers[(i + 1) % S.routers.length];
  return next && next !== S.routers[0] ? next.uid : '';
}

// nextBoxRouter makes the router after the current default of box k its default, the first router after the last.
export function nextBoxRouter(k) {
  setBoxRouter(k, nextRouter(boxRouter(k)));
}

// paintBoxRouter shows router uid on button b of box k: "Router B", with the router title in the tip. typed is true
// when the box's text names the router. key is the button's key, '' for none. The button has room for the longest
// prefix, so it keeps its size.
export function paintBoxRouter(k, b, uid = boxRouter(k), typed = false, key = '') {
  const rt = routerData(uid);
  b.hidden = S.routers.length < 2;
  const what = k === 'src' ? 'source' : 'destination';
  const title = rt.title ? ` (${rt.title})` : '';
  const rest = S.routers.filter((r) => r.prefix !== rt.prefix).map((r) => el('span', 'sode__allword-ghost', `Router ${r.prefix}`));
  rest.forEach((g) => g.setAttribute('aria-hidden', 'true'));
  b.replaceChildren(el('span', 'sode__allword', el('span', null, `Router ${rt.prefix}`), ...rest), ...(S.routers.length > 2 ? [icon('chevron-down')] : []));
  const change = `Select to change the router${key && ` (${keyLabel(key)})`}.`;
  setTip(b, typed ? `The text names router ${rt.prefix}${title}. ${change}` : `A ${what} number with no prefix is on router ${rt.prefix}${title}. ${change}`);
}

// wireBoxRouter keeps button b of box k in step with the routers. shown() is the router the button shows (a routerData
// UID) and typed() is true when the box's text names it. A pick calls picked(uid). With two routers a press goes to
// the other one. With more, a press opens a list: release on a router after a slide to pick it, or press it after.
// step() is the press by key, and key names that key. onList runs before the list opens.
export function wireBoxRouter(k, b, { shown = () => boxRouter(k), typed = () => false, picked, key = '', onList = () => {} }) {
  const paint = () => paintBoxRouter(k, b, shown(), typed(), key);
  const menu = el('ul', 'bl-menu sode__menu sode__router-menu');
  menu.setAttribute('role', 'menu');
  menu.setAttribute('aria-label', 'Routers');
  menu.hidden = true;
  // The list hangs under the button, in a box of their own.
  const at = el('span', 'sode__box-router-at');
  b.before(at);
  // The focus stays in the box, so a screen reader gets the router from here.
  const said = el('span', 'bl-sr-only');
  said.setAttribute('role', 'status');
  at.append(b, menu, said);
  b.setAttribute('aria-haspopup', 'menu');
  if (key) b.setAttribute('aria-keyshortcuts', ariaKeys(key));
  let hi = -1;
  let sliding = false;

  const items = () => [...menu.querySelectorAll('.bl-menu__item')];
  const say = (uid, place = '') => {
    const rt = routerData(uid);
    said.textContent = `Router ${rt.prefix}${rt.title ? ` (${rt.title})` : ''}${place}`;
  };
  const mark = (i) => {
    hi = i;
    say(S.routers[i].uid, `, ${i + 1} of ${S.routers.length}`);
    items().forEach((it, j) => {
      it.classList.toggle('active', j === i);
      it.classList.toggle('sode-cursor', j === i);
    });
  };
  const close = () => {
    if (menu.hidden) return;
    menu.hidden = true;
    sliding = false;
    b.setAttribute('aria-expanded', 'false');
    b.style.removeProperty('--sode-tip');
  };
  const pick = (uid) => {
    close();
    picked(uid);
    paint();
    say(uid);
  };
  const open = () => {
    onList();
    const now = routerData(shown()).uid;
    menu.replaceChildren(
      ...S.routers.map((r) => {
        const it = el('button', 'bl-menu__item', el('span', 'sode__num', `${r.prefix}.`), r.title || `Router ${r.prefix}`);
        it.type = 'button';
        it.tabIndex = -1;
        it.dataset.uid = r.uid;
        it.setAttribute('role', 'menuitemradio');
        it.setAttribute('aria-checked', String(r.uid === now));
        if (r.uid === now) it.append(el('span', 'bl-menu__hint', icon('check')));
        return el('li', null, it);
      }),
    );
    menu.hidden = false;
    b.setAttribute('aria-expanded', 'true');
    // The open tip would sit on the current router: --sode-tip off (tooltip.js) hides it while the list is open.
    b.style.setProperty('--sode-tip', 'off');
    hideTip();
    mark(S.routers.findIndex((r) => r.uid === now));
  };
  const itemAt = (e) => document.elementFromPoint(e.clientX, e.clientY)?.closest?.('.sode__router-menu .bl-menu__item');

  // Focus stays in the box, so its text and its open match list stay.
  b.addEventListener('mousedown', (e) => e.preventDefault());
  menu.addEventListener('mousedown', (e) => e.preventDefault());
  b.addEventListener('pointerdown', (e) => {
    if (S.routers.length < 3 || e.button !== 0) return;
    e.preventDefault();
    if (!menu.hidden) return close();
    open();
    sliding = true;
  });
  // Touch captures the pointer to the button, so the item under it comes from elementFromPoint.
  document.addEventListener('pointermove', (e) => {
    if (!sliding) return;
    const it = itemAt(e);
    if (it) mark(items().indexOf(it));
  });
  document.addEventListener('pointerup', (e) => {
    if (!sliding) return;
    sliding = false;
    const it = itemAt(e);
    if (it) pick(it.dataset.uid);
    else if (!b.contains(document.elementFromPoint(e.clientX, e.clientY))) close();
  });
  menu.addEventListener('click', (e) => {
    const it = e.target.closest('.bl-menu__item');
    if (it) pick(it.dataset.uid);
  });
  document.addEventListener('pointerdown', (e) => {
    if (!menu.hidden && !menu.contains(e.target) && !b.contains(e.target)) close();
  });
  // While the list is open its keys come first: the box keeps focus, so the page's own keys would act. Any other key
  // closes it and goes on to the box.
  window.addEventListener(
    'keydown',
    (e) => {
      if (menu.hidden) return;
      const n = S.routers.length;
      const keys = {
        ArrowDown: () => mark((hi + 1) % n),
        ArrowUp: () => mark((hi + n - 1) % n),
        Enter: () => hi >= 0 && pick(S.routers[hi].uid),
        Escape: close,
        Tab: close,
      };
      if (['Shift', 'Control', 'Alt', 'Meta'].includes(e.key)) return;
      const own = key && chord(e) === key;
      if (own || (keys[e.key] && e.key !== 'Tab')) {
        e.preventDefault();
        e.stopPropagation();
      }
      if (own) return e.repeat || close();
      (keys[e.key] || close)();
    },
    true,
  );
  window.addEventListener('blur', close);
  on('locking', close);
  const other = () => S.routers.length === 2 && pick(nextRouter(shown()));
  b.addEventListener('click', other);
  on('hello', () => {
    close();
    paint();
  });
  paint();
  return { paint, close, step: () => (S.routers.length > 2 ? open() : other()) };
}
