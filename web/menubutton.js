// A menu button (WAI-ARIA Authoring Practices, Menu Button): the kit's bl-menu-wrap holds the button and its bl-menu.
// Enter, Space or Down opens the menu on its first item, Up on its last. In the menu Up and Down move and wrap, and Home
// and End go to the ends. Enter or a click runs an item. Esc or Tab closes it, and Esc gives focus back to the button.

import { el, icon } from './core.js';

let seq = 0;

// items: [{ id, text, run }]. text of the button; ic: its icon id.
export function menuButton(text, items, { ic = 'plus', cls = '' } = {}) {
  const menuId = `sode-menu-${++seq}`;
  const button = el(
    'button',
    { class: `bl-btn ${cls}`.trim(), type: 'button', 'aria-haspopup': 'menu', 'aria-expanded': 'false', 'aria-controls': menuId },
    icon(ic),
    text,
    icon('chevron-down'),
  );
  const menu = el('ul', { class: 'bl-menu sode-menubtn__menu', id: menuId, role: 'menu', 'aria-label': text, hidden: true });
  const buttons = items.map((it) => {
    const b = el('button', { class: 'bl-menu__item', type: 'button', role: 'menuitem', tabIndex: -1, 'data-item': it.id }, it.text);
    b.addEventListener('click', () => {
      close(false);
      it.run();
    });
    menu.append(el('li', { role: 'none' }, b));
    return b;
  });
  const wrap = el('div', 'bl-menu-wrap sode-menubtn', button, menu);

  const isOpen = () => !menu.hidden;
  function open(at = 0) {
    if (button.disabled) return;
    menu.hidden = false;
    button.setAttribute('aria-expanded', 'true');
    document.addEventListener('pointerdown', outside, true);
    buttons[(at + buttons.length) % buttons.length]?.focus();
  }
  function close(refocus) {
    if (!isOpen()) return;
    menu.hidden = true;
    button.setAttribute('aria-expanded', 'false');
    document.removeEventListener('pointerdown', outside, true);
    if (refocus) button.focus();
  }
  function outside(e) {
    if (!wrap.contains(e.target)) close(false);
  }
  button.addEventListener('click', () => (isOpen() ? close(true) : open(0)));
  button.addEventListener('keydown', (e) => {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      open(e.key === 'ArrowDown' ? 0 : -1);
    }
  });
  menu.addEventListener('keydown', (e) => {
    const i = buttons.indexOf(document.activeElement);
    const to = { ArrowDown: i + 1, ArrowUp: i - 1, Home: 0, End: -1 }[e.key];
    if (to != null) {
      e.preventDefault();
      buttons[(to + buttons.length) % buttons.length].focus();
    } else if (e.key === 'Escape') {
      e.preventDefault();
      e.stopPropagation();
      close(true);
    } else if (e.key === 'Tab') close(false);
  });
  return { wrap, button, open, close, isOpen };
}
