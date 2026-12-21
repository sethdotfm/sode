// A Palette row's ⋯ menu (palette.js): Pin or Unpin (Alt+P) and Bookmark or Remove bookmark (Alt+B). Each item shows an
// icon, its text and its key. The keys work on the selected row without the menu. The focus stays in the search box,
// so the menu's buttons take no focus, and Esc closes the menu before it clears the search.

import { el, icon } from './core.js';
import { keyLabel } from './keys.js';

// host: the element the menu sits in (position: relative). act(what, row): what is 'pin' or 'bookmark'.
export function rowMenu(host, act) {
  const menu = el('ul', { class: 'bl-menu sode-palette__menu', id: 'palette-menu', role: 'menu', 'aria-label': 'Row actions', hidden: true });
  host.append(menu);
  menu.addEventListener('mousedown', (e) => e.preventDefault());
  let row = null;
  let from = null;

  const item = (what, ic, text, key) => {
    const b = el(
      'button',
      { class: 'bl-menu__item', type: 'button', role: 'menuitem', tabIndex: -1, 'data-act': what },
      icon(ic),
      el('span', null, text),
      el('span', 'bl-menu__hint', keyLabel(key)),
    );
    b.addEventListener('click', () => {
      const r = row;
      close();
      act(what, r);
    });
    return el('li', { role: 'none' }, b);
  };

  function outside(e) {
    if (!menu.contains(e.target) && e.target !== from && !from?.contains(e.target)) close();
  }

  // state: { pinned, bookmarked, canBookmark }. button: the ⋯ button, which the menu sits at.
  function open(button, r, { pinned, bookmarked, canBookmark }) {
    if (isOpen() && from === button) return close();
    close();
    row = r;
    from = button;
    menu.replaceChildren(
      item('pin', pinned ? 'pin-off' : 'pin', pinned ? 'Unpin' : 'Pin', 'alt+p'),
      ...(canBookmark ? [item('bookmark', bookmarked ? 'bookmark-minus' : 'bookmark-plus', bookmarked ? 'Remove bookmark' : 'Bookmark', 'alt+b')] : []),
    );
    menu.hidden = false;
    button.setAttribute('aria-expanded', 'true');
    // Right edges in line, under the button; above it when the window has no room below. The kit's menu pins to the
    // host's start edge (inset-inline-start), so the left edge is set here; it stays inside the window.
    const h = host.getBoundingClientRect();
    const b = button.getBoundingClientRect();
    const w = menu.offsetWidth;
    const mh = menu.offsetHeight;
    const gap = 4;
    const edge = 8;
    const left = Math.max(edge, Math.min(b.right - w, window.innerWidth - w - edge));
    const below = b.bottom + gap;
    const up = below + mh > window.innerHeight - edge && b.top - gap - mh >= edge;
    const top = up ? b.top - gap - mh : Math.max(edge, Math.min(below, window.innerHeight - mh - edge));
    menu.style.insetInlineStart = 'auto';
    menu.style.left = `${left - h.left}px`;
    menu.style.top = `${top - h.top}px`;
    document.addEventListener('pointerdown', outside, true);
  }

  function close() {
    if (!isOpen()) return false;
    menu.hidden = true;
    from?.setAttribute('aria-expanded', 'false');
    from = row = null;
    document.removeEventListener('pointerdown', outside, true);
    return true;
  }

  const isOpen = () => !menu.hidden;
  return { open, close, isOpen };
}
