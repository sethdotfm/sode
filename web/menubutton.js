// A menu button (WAI-ARIA Authoring Practices, Menu Button): the kit's bl-menu-wrap holds the button and its bl-menu.
// Enter, Space or Down opens the menu on its first item, Up on its last. In the menu Up and Down move and wrap, and Home
// and End go to the ends. Enter or a click runs an item. Esc or Tab closes it, and Esc gives focus back to the button.

import { el, icon, on, setTip, whyTip, needsLink } from './core.js';

let seq = 0;

const itemButton = (it) =>
  el('button', { class: 'bl-menu__item', type: 'button', role: 'menuitem', tabIndex: -1, 'data-item': it.id }, it.ic ? icon(it.ic) : null, it.text);

// The keys and the open state that both menu buttons share. buttons(): the items that can run now. hold(open): the
// caller's own part of an open or a close.
function wire(button, menu, buttons, hold = () => {}) {
  const isOpen = () => !menu.hidden;
  function open(at = 0) {
    if (button.disabled || isOpen()) return;
    menu.hidden = false;
    hold(true);
    button.setAttribute('aria-expanded', 'true');
    document.addEventListener('pointerdown', outside, true);
    const all = buttons();
    all[(at + all.length) % all.length]?.focus({ preventScroll: true });
  }
  function close(refocus) {
    if (!isOpen()) return;
    menu.hidden = true;
    button.setAttribute('aria-expanded', 'false');
    document.removeEventListener('pointerdown', outside, true);
    if (refocus) button.focus({ preventScroll: true });
    hold(false);
  }
  function outside(e) {
    if (!button.contains(e.target) && !menu.contains(e.target)) close(false);
  }
  button.addEventListener('click', () => (isOpen() ? close(true) : open(0)));
  button.addEventListener('keydown', (e) => {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      open(e.key === 'ArrowDown' ? 0 : -1);
    }
  });
  menu.addEventListener('keydown', (e) => {
    const all = buttons();
    const i = all.indexOf(document.activeElement);
    const to = { ArrowDown: i + 1, ArrowUp: i - 1, Home: 0, End: -1 }[e.key];
    if (to != null) {
      e.preventDefault();
      all[(to + all.length) % all.length]?.focus();
    } else if (e.key === 'Escape') {
      e.preventDefault();
      e.stopPropagation();
      close(true);
    } else if (e.key === 'Tab') close(false);
  });
  return { open, close, isOpen };
}

// items: [{ id, text, run }]. text of the button, or its node with name as the words of the menu; ic: its icon id, '' for none.
export function menuButton(text, items, { ic = 'plus', cls = '', name = text } = {}) {
  const menuId = `sode-menu-${++seq}`;
  const button = el(
    'button',
    { class: `bl-btn ${cls}`.trim(), type: 'button', 'aria-haspopup': 'menu', 'aria-expanded': 'false', 'aria-controls': menuId },
    ic && icon(ic),
    text,
    icon('chevron-down'),
  );
  const menu = el('ul', { class: 'bl-menu sode-menubtn__menu', id: menuId, role: 'menu', 'aria-label': name, hidden: true });
  const buttons = items.map((it) => {
    const b = itemButton(it);
    b.addEventListener('click', () => {
      close(false);
      it.run();
    });
    menu.append(el('li', { role: 'none' }, b));
    return b;
  });
  const wrap = el('div', 'bl-menu-wrap sode-menubtn', button, menu);
  const { open, close, isOpen } = wire(button, menu, () => buttons);
  return { wrap, button, open, close, isOpen };
}

// The three dots menu of a list row. One menu is open at a time. It is on the body, at the button, since a list that
// scrolls would cut it. So it follows its button on a scroll. It closes when the button leaves the window, and with the
// Lock.
let shown = null; // { close, place } of the open one
for (const k of ['resize', 'scroll']) window.addEventListener(k, () => shown?.place(), true);
on('locking', () => shown?.close(false));

// True while a row's menu is open: the list then waits with its next draw (onClose).
export const moreOpen = () => !!shown;

// items: [{ id, text, ic, label, tip, why, link, run }]. why: the reason that the item is off, '' while it can run. link:
// the item needs the router link. label names what the item acts on. The button has the focus when an item runs, so a
// dialog that the item opens gives the focus back to the row. With no item that can run the button is off and says none.
export function moreButton(label, items, { cls = '', none = '', onClose = () => {} } = {}) {
  const button = el(
    'button',
    { class: 'bl-btn bl-btn--ghost bl-btn--icon', type: 'button', 'aria-haspopup': 'menu', 'aria-expanded': 'false', 'aria-label': label },
    icon('ellipsis-vertical', false),
  );
  if (cls) button.classList.add(cls);
  setTip(button, 'More actions', 'end');
  if (items.every((it) => it.why)) {
    button.disabled = true;
    whyTip(button, none);
    return button;
  }
  const menu = el('ul', { class: 'bl-menu sode-more__menu', role: 'menu', 'aria-label': label, hidden: true });
  const { close } = wire(
    button,
    menu,
    () => [...menu.querySelectorAll('.bl-menu__item:not(:disabled)')],
    (open) => {
      if (open) {
        shown?.close(false);
        shown = { close, place };
        menu.replaceChildren(...items.map((it) => el('li', { role: 'none' }, moreItem(it))));
        document.body.append(menu);
        place();
      } else {
        shown = null;
        menu.remove();
        onClose();
      }
    },
  );
  function moreItem(it) {
    const b = itemButton(it);
    if (it.label) b.setAttribute('aria-label', it.label);
    setTip(b, it.tip);
    if (it.why) {
      b.disabled = true;
      whyTip(b, it.why);
    } else if (it.link) needsLink(b);
    b.addEventListener('click', () => {
      if (b.getAttribute('aria-disabled') === 'true') return;
      close(true);
      it.run(button);
    });
    return b;
  }
  // Under the button with their right edges in line; over it when the window has no room under it.
  function place() {
    const at = button.getBoundingClientRect();
    const box = menu.getBoundingClientRect();
    const root = document.documentElement;
    if (at.bottom <= 0 || at.top >= root.clientHeight) return close(false);
    const top = at.bottom + box.height <= root.clientHeight ? at.bottom : Math.max(0, at.top - box.height);
    menu.style.left = `${Math.max(0, at.right - box.width)}px`;
    menu.style.top = `${top}px`;
  }
  return button;
}
