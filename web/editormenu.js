// The smart menu: a small list beside the selection, which it never covers (editorplace.js). It knows nothing about cells: the page gives it items.
// An item is { label, icon, run, chord?, keys?, disabled?, sub?: [{ label, run, current?, disabled?, hint? }] }; chord is the letter that,
// with Ctrl (on a Mac too), runs it, and is shown beside it. keys is the text of another key that runs it, shown the same
// way. note is a line under the items of sub. { divider: true } is a rule between items. Esc and the arrows are the menu's own.
// area() is the part of the window where the menu and its flyouts look for a place first (editorrules.js menuArea). The rest
// of the window comes after it. place is placeBox's stand-in (the Live Editor's Smart menu sits above a Source bar name).
// box() reads the selection's box again after a scroll or a resize. host is the grid whose squares the menu can lie over
// (giveWay), or null. foot is a node under the list, part of the placed box, or null.
import { el, icon } from './core.js';
import { mac } from './keys.js';
import { menuChord, chordText } from './editorrules.js';
import { placeBox, placeSub, EDGE_GAP as GAP } from './editorplace.js';
import { aiming, AIM_REST_MS } from './menuaimrules.js';

// Hover intent (menuaimrules.js): while the pointer heads from an item to its open flyout, items it crosses do not open
// theirs. data-held on the item and data-aim on the menu keep that flyout shown (panels.css). Returns the release.
function aimFlyouts(root) {
  let open = null; // { li, rect }: the item under the pointer, outside its shown flyout
  let held = null; // { li, apex, rect }
  let last = null;
  let timer = 0;
  const itemAt = (t) => (t instanceof Node && root.contains(t) ? [...root.children].find((li) => li.contains(t)) : null);
  const release = () => {
    clearTimeout(timer);
    if (held) delete held.li.dataset.held;
    delete root.dataset.aim;
    held = null;
  };
  const rest = () => {
    clearTimeout(timer);
    timer = setTimeout(release, AIM_REST_MS);
  };
  document.addEventListener('pointermove', (e) => {
    if (root.hidden || e.pointerType === 'touch') {
      open = last = null;
      return void release();
    }
    const p = { x: e.clientX, y: e.clientY };
    const li = itemAt(e.target);
    if (held) {
      if (li !== held.li && aiming(held.apex, p, held.rect)) rest();
      else release();
    } else if (open && li !== open.li && last && aiming(last, p, open.rect)) {
      held = { li: open.li, apex: last, rect: open.rect };
      held.li.dataset.held = '';
      root.dataset.aim = '';
      rest();
    }
    open = null;
    if (!held && li?._sub && !li._sub.contains(e.target)) {
      const rect = li._sub.getBoundingClientRect();
      if (rect.width) open = { li, rect };
    }
    last = p;
  });
  return release;
}

// The menu lies over the squares beside the selection, and a press there with Shift held is for the square. So while Shift
// is down the menu is out of sight. With focus in the menu it stays, since a hidden field loses its focus, and only its
// flyouts take the pointer. Under a flyout nothing changes: a Shift-click in Find's list picks a range.
function giveWay(pop) {
  const end = () => delete pop.dataset.shift;
  document.addEventListener(
    'keydown',
    (e) => {
      if (e.key !== 'Shift') return end(); // a capital letter opens Find, and a hidden box takes no focus
      if (e.repeat || pop.querySelector('.bl-menu__sub:hover')) return;
      pop.dataset.shift = pop.contains(document.activeElement) ? 'through' : 'away';
    },
    true,
  );
  document.addEventListener('keyup', (e) => e.key === 'Shift' && end(), true);
  window.addEventListener('blur', end);
}

// A press in the foot can change the selection and the list over it. The pressed buttons stay where they are until the
// pointer goes or something else is pressed; then again() places the box. Returns () => the held screen box, or null.
function holdFoot(foot, again) {
  let at = null;
  const end = () => {
    if (!at) return;
    at = null;
    again();
  };
  foot.addEventListener('click', () => (at = foot.getBoundingClientRect()), true);
  // A finger leaves as it lifts, before the click.
  foot.addEventListener('pointerleave', (e) => e.pointerType === 'mouse' && end());
  for (const type of ['pointerdown', 'keydown']) document.addEventListener(type, (e) => !foot.contains(e.target) && end(), true);
  window.addEventListener('resize', end);
  return () => at;
}

const viewport = () => ({ left: 0, top: 0, right: document.documentElement.clientWidth, bottom: document.documentElement.clientHeight });

// Puts a page's own flyout (Find, Artwork) in its place again after it opened or changed.
export const fitFlyout = (panel) => panel.parentElement?._fit?.();

// head is a node of fixed height over the items. It hides in a window too short for it.
export function createSmartMenu(host, { onEscape, head, area = viewport, place = placeBox, box: readBox, foot = null }) {
  const root = el('ul', 'bl-menu sode-ed__menu');
  root.setAttribute('role', 'menu');
  root.hidden = true;
  // The box that is placed: all that floats beside the selection.
  const pop = el('div', 'sode-ed__pop', root, foot);
  pop.hidden = true;
  document.body.append(pop);

  const top = head ? [el('li', 'sode-ed__head', head)] : [];
  for (const li of top) li.setAttribute('role', 'none');

  let current = [];
  let spot = null; // the last placing: { sel, anchor, areas, side }

  // Ctrl+letter: true when it ran an item. The grid's keydown calls this too.
  const run = (e) => {
    const it = menuChord(current, e);
    if (it) it.run();
    return !!it;
  };

  const buttons = () => [...root.querySelectorAll(':scope > li > .bl-menu__item')];
  const releaseAim = aimFlyouts(root);

  root.addEventListener('keydown', (e) => {
    releaseAim();
    const list = buttons();
    const i = list.indexOf(document.activeElement);
    if (e.key === 'Escape') {
      e.preventDefault();
      onEscape();
    } else if (i >= 0 && e.key === (list[i].parentElement.dataset.subSide === 'left' ? 'ArrowLeft' : 'ArrowRight')) {
      // The arrow toward the flyout goes into it.
      const into = list[i].parentElement.querySelector(':scope > .bl-menu__sub input, :scope > .bl-menu__sub button');
      if (into) {
        e.preventDefault();
        into.focus();
      }
    } else if (run(e)) {
      e.preventDefault();
    } else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      if (i < 0) return; // inside a flyout: it handles its own arrows
      e.preventDefault();
      list[(i + (e.key === 'ArrowDown' ? 1 : -1) + list.length) % list.length]?.focus();
    }
  });

  // A closed flyout has no size, so data-measure lays it out unseen (panels.css).
  function measured(li, read) {
    const closed = !li._sub.offsetWidth;
    if (closed) li.dataset.measure = '';
    const out = read(li._sub);
    if (closed) delete li.dataset.measure;
    return out;
  }
  function fitSub(li) {
    if (!spot || root.hidden) return;
    measured(li, (sub) => {
      sub.style.translate = '';
      const size = { w: sub.offsetWidth, h: sub.offsetHeight };
      const at = placeSub({ ...spot, item: li.getBoundingClientRect(), menu: root.getBoundingClientRect(), sub: size, gap: GAP });
      if (li.dataset.subSide !== at.side) {
        li.dataset.subSide = at.side;
        sub.classList.toggle('bl-menu__sub--left', at.side === 'left');
        li._chevron.replaceChildren(icon(at.side === 'left' ? 'chevron-left' : 'chevron-right'));
      }
      const r = sub.getBoundingClientRect();
      const x = Math.round(at.left - r.left);
      const y = Math.round(at.top - r.top);
      if (x || y) sub.style.translate = `${x}px ${y}px`;
    });
  }

  // Opens right; fitSub turns a flyout left once the menu is placed.
  function item(it) {
    if (it.divider) {
      const hr = el('li', 'bl-menu__divider');
      hr.setAttribute('role', 'separator');
      return hr;
    }
    const li = el('li');
    const b = el('button', 'bl-menu__item');
    b.type = 'button';
    b.setAttribute('role', 'menuitem');
    b.disabled = !!it.disabled;
    b.append(icon(it.icon), el('span', '', it.label));
    if (it.chord) b.append(el('span', 'bl-menu__hint sode-ed__keys', chordText(it.chord, mac)));
    else if (it.keys) b.append(el('span', 'bl-menu__hint sode-ed__keys', it.keys));
    if (it.panel) {
      // A flyout the page owns and keeps between rebuilds (Find's box and list), so it carries its own classes.
      b.setAttribute('aria-haspopup', 'true');
      li._chevron = el('span', 'bl-menu__hint', icon('chevron-right'));
      b.append(li._chevron);
      li._sub = it.panel;
      b.addEventListener('click', it.run);
      li.append(b, it.panel);
    } else if (it.sub) {
      b.setAttribute('aria-haspopup', 'true');
      li._chevron = el('span', 'bl-menu__hint', icon('chevron-right'));
      b.append(li._chevron);
      const sub = el('ul', 'bl-menu bl-menu__sub sode-ed__sub');
      sub.setAttribute('role', 'menu');
      for (const s of it.sub) {
        const sb = el('button', 'bl-menu__item', s.icon ? icon(s.icon) : null, el('span', '', s.label));
        sb.type = 'button';
        sb.setAttribute('role', 'menuitem');
        sb.disabled = !!s.disabled;
        // A disabled button gets no pointer events, so a tip would never show: the reason is text beside it.
        if (s.hint) sb.append(el('span', 'bl-menu__hint', s.hint));
        if (s.current) sb.setAttribute('aria-current', 'true');
        sb.addEventListener('click', s.run);
        sub.append(el('li', '', sb));
      }
      if (it.note) {
        const note = el('li', 'bl-hint sode-ed__subnote', it.note);
        note.setAttribute('role', 'none');
        sub.append(note);
      }
      li._sub = sub;
      li.append(b, sub);
    } else {
      b.addEventListener('click', it.run);
      li.append(b);
    }
    if (li._sub) {
      li._fit = () => fitSub(li);
      li.addEventListener('pointerenter', li._fit);
      li.addEventListener('focusin', li._fit);
    }
    return li;
  }

  // A scroll or a resize moves the grid under the menu, so it follows. A scroll in a flyout's own list does not count.
  if (host) {
    giveWay(pop);
    let frame = 0;
    const follow = (e) => {
      if (root.hidden || (e.target instanceof Node && pop.contains(e.target))) return;
      frame ||= requestAnimationFrame(() => {
        frame = 0;
        replace();
      });
    };
    window.addEventListener('scroll', follow, { capture: true, passive: true });
    window.addEventListener('resize', follow);
  }

  const replace = () => {
    const sel = !root.hidden && readBox();
    if (sel) settle(sel);
  };
  const held = foot ? holdFoot(foot, replace) : () => null;

  // The menu goes where its largest flyout has room too, so no flyout must cover the selection later.
  function settle(sel) {
    // A window too short for all of the box: head gives way, since no item and no button is cut off.
    if (head) {
      head.hidden = false;
      head.hidden = pop.offsetHeight > viewport().bottom - 2 * GAP;
    }
    const lis = [...root.children].filter((li) => li._sub);
    const sizes = lis.map((li) => measured(li, (sub) => ({ w: sub.offsetWidth, h: sub.offsetHeight })));
    const sub = sizes.length ? { w: Math.max(...sizes.map((x) => x.w)), h: Math.max(...sizes.map((x) => x.h)) } : null;
    const areas = [area(), viewport()];
    const list = { w: root.offsetWidth, h: root.offsetHeight, top: root.offsetTop };
    const box = { w: pop.offsetWidth, h: pop.offsetHeight, list };
    const at = place({ sel, anchor: sel.anchor, box, sub, areas, gap: GAP });
    root.dataset.side = at.side;
    const keep = held();
    pop.style.left = `${keep ? keep.left - foot.offsetLeft : at.left}px`;
    pop.style.top = `${keep ? keep.top - foot.offsetTop : at.top}px`;
    spot = { sel, anchor: sel.anchor, areas, side: at.side === 'left' ? 'left' : 'right' };
    for (const li of lis) fitSub(li);
  }

  return {
    root,
    pop,
    run,
    // box is the selection's screen box from the grid view; null hides the menu.
    show(box, items) {
      if (!box || !items.length) return void this.hide();
      const focused = root.contains(document.activeElement) ? [...root.querySelectorAll('.bl-menu__item')].findIndex((n) => n === document.activeElement) : -1;
      current = items;
      releaseAim();
      root.hidden = pop.hidden = false;
      pop.style.visibility = '';
      root.replaceChildren(...top, ...items.map(item));
      settle(box);
      if (focused >= 0) root.querySelectorAll('.bl-menu__item')[focused]?.focus();
    },
    hide() {
      releaseAim();
      current = [];
      root.hidden = pop.hidden = true;
    },
    // Places the shown menu at a new box without a rebuild, so focus and an open flyout stay. A null box hides it until
    // the next move or show.
    move(box) {
      if (root.hidden) return;
      pop.style.visibility = box ? '' : 'hidden';
      if (box) settle(box);
    },
    remove: () => pop.remove(),
    focus(label) {
      buttons()
        .find((b) => !b.disabled && (!label || b.querySelector('span')?.textContent === label))
        ?.focus();
    },
  };
}
