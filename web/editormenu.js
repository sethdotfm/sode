// The smart menu: a small popup beside the selection, which it never covers (editorplace.js). It knows nothing about
// cells. From the top it has a line of facts, a row of icon buttons (editormenurow.js) and the items the page gives it.
// An item is { label, run, chord?, panel? } or { label, sub: [{ label, run, icon?, current?, disabled?, hint?, keys? }],
// note? }. chord is the letter that runs it with Ctrl, on a Mac too. keys is the key of a command that the page runs
// itself. note is a line under the items of sub. No key shows in the popup: the row's tips and aria-keyshortcuts have them.
import { el, icon } from './core.js';
import { ariaKeys } from './keys.js';
import { modalOpen } from './modal.js';
import { menuChord } from './editorrules.js';
import { createMenuRow } from './editormenurow.js';
import { placeBox, placeSub, EDGE_GAP as GAP } from './editorplace.js';
import { aiming, AIM_REST_MS } from './menuaimrules.js';

// Hover intent (menuaimrules.js): while the pointer heads from an item to its open flyout, items it crosses do not open
// theirs. data-held on the item and data-aim on the menu keep that flyout shown (panels.css). Returns the release.
function aimFlyouts(root, signal) {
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
  const move = (e) => {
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
  };
  document.addEventListener('pointermove', move, { signal });
  return release;
}

// The menu lies over the squares beside the selection, and a press there with Shift held is for the square. So while Shift
// is down the menu is out of sight. With focus in the menu it stays, since a hidden field loses its focus, and only its
// flyouts take the pointer. Under a flyout nothing changes: a Shift-click in Find's list picks a range.
function giveWay(root, signal) {
  const end = () => delete root.dataset.shift;
  document.addEventListener(
    'keydown',
    (e) => {
      if (e.key !== 'Shift') return end(); // a capital letter opens Find, and a hidden box takes no focus
      if (e.repeat || root.querySelector('.bl-menu__sub:hover')) return;
      root.dataset.shift = root.contains(document.activeElement) ? 'through' : 'away';
    },
    { capture: true, signal },
  );
  document.addEventListener('keyup', (e) => e.key === 'Shift' && end(), { capture: true, signal });
  window.addEventListener('blur', end, { signal });
}

// A press in the row can change the selection and the items. The popup stays where it is until the pointer leaves the row
// or something else is pressed; then again() places it. Returns () => the held screen box, or null.
function holdRow(row, root, again, signal) {
  let at = null;
  const end = () => {
    if (!at) return;
    at = null;
    again();
  };
  row.addEventListener('click', () => (at = root.getBoundingClientRect()), true);
  // A finger leaves as it lifts, before the click.
  row.addEventListener('pointerleave', (e) => e.pointerType === 'mouse' && end());
  for (const type of ['pointerdown', 'keydown']) document.addEventListener(type, (e) => !row.contains(e.target) && end(), { capture: true, signal });
  window.addEventListener('resize', end, { signal });
  return () => at;
}

const viewport = () => ({ left: 0, top: 0, right: document.documentElement.clientWidth, bottom: document.documentElement.clientHeight });

// Puts a page's own flyout (Find, Artwork) in its place again after it opened or changed.
export const fitFlyout = (panel) => panel.parentElement?._fit?.();

// facts is the node of the line at the top. toGrid() focuses the grid, and drop() drops the selection, which hides the
// menu. area() is the part of the window where the menu and its flyouts look for a place first (editorrules.js menuArea).
// The rest of the window comes after it. place is placeBox's stand-in (the Live Editor's Smart menu sits above a Source
// bar name). box() reads the selection's box again after a scroll or a resize. host is the grid whose squares the menu can
// lie over (giveWay), or null.
export function createSmartMenu(host, { facts, toGrid, drop, area = viewport, place = placeBox, box: readBox }) {
  const gone = new AbortController();
  const { signal } = gone;
  const row = createMenuRow(toGrid);
  const fixed = [el('li', 'sode-ed__facts', facts), el('li', '', row.node)];
  for (const li of fixed) li.setAttribute('role', 'none');
  const root = el('ul', 'bl-menu sode-ed__menu', ...fixed);
  root.setAttribute('role', 'menu');
  root.hidden = true;
  document.body.append(root);

  let current = []; // the actions and the items
  let lis = [];
  let spot = null; // the last placing: { sel, anchor, areas, side }.
  // An open Find or Artwork flyout keeps its place, so the next press does not miss.
  let kept = null; // { panel, side, left, top, menu: { left, top } }

  // Ctrl+letter: true when it ran an action or an item. The grid's keydown calls this too.
  const run = (e) => {
    const it = menuChord(current, e);
    if (it) it.run();
    return !!it;
  };

  const itemOf = (li) => li.querySelector(':scope > .bl-menu__item');
  const releaseAim = aimFlyouts(root, signal);

  // One Escape closes the menu from any place. A dialog and each part with an Escape of its own come first.
  document.addEventListener(
    'keydown',
    (e) => {
      if (e.key !== 'Escape' || e.defaultPrevented || root.hidden || modalOpen()) return;
      e.preventDefault();
      toGrid();
      drop();
    },
    { signal },
  );

  root.addEventListener('keydown', (e) => {
    releaseAim();
    const at = document.activeElement;
    const li = lis.find((x) => itemOf(x) === at);
    const acts = row.enabled();
    const step = (list, by) => list[(list.indexOf(at) + by + list.length) % list.length]?.focus();
    if (li && e.key === (li.dataset.subSide === 'left' ? 'ArrowLeft' : 'ArrowRight')) {
      // The arrow toward the flyout goes into it.
      const into = li.querySelector(':scope > .bl-menu__sub input, :scope > .bl-menu__sub button');
      if (into) {
        e.preventDefault();
        into.focus();
      }
    } else if (run(e)) {
      e.preventDefault();
    } else if (acts.includes(at) && (e.key === 'ArrowLeft' || e.key === 'ArrowRight')) {
      e.preventDefault();
      step(acts, e.key === 'ArrowRight' ? 1 : -1);
    } else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      if (!li && !acts.includes(at)) return; // inside a flyout: it handles its own arrows
      e.preventDefault();
      // The row is one stop.
      step([li ? acts[0] : at, ...lis.map(itemOf)].filter(Boolean), e.key === 'ArrowDown' ? 1 : -1);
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
      const at = kept?.panel === sub ? kept : placeSub({ ...spot, item: li.getBoundingClientRect(), menu: root.getBoundingClientRect(), sub: size, gap: GAP });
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
    const li = el('li');
    const b = el('button', 'bl-menu__item');
    b.type = 'button';
    b.setAttribute('role', 'menuitem');
    b.append(el('span', '', it.label));
    if (it.chord) b.setAttribute('aria-keyshortcuts', ariaKeys(`ctrl+${it.chord}`));
    if (it.panel) {
      // A flyout the page owns and keeps between rebuilds (Find's box and list), so it carries its own classes.
      b.setAttribute('aria-haspopup', 'true');
      li._chevron = el('span', 'bl-menu__hint', icon('chevron-right'));
      b.append(li._chevron);
      li._sub = it.panel;
      li._own = true;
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
        if (s.keys) sb.setAttribute('aria-keyshortcuts', ariaKeys(s.keys));
        // The pick draws the items again, and the pressed one goes with its focus. A focus in Find stays there.
        sb.addEventListener('click', () => {
          if (sub.contains(document.activeElement)) toGrid();
          s.run();
        });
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
    giveWay(root, signal);
    let frame = 0;
    const follow = (e) => {
      if (root.hidden || (e.target instanceof Node && root.contains(e.target))) return;
      frame ||= requestAnimationFrame(() => {
        frame = 0;
        replace();
      });
    };
    window.addEventListener('resize', () => (kept = null), { signal });
    window.addEventListener('scroll', follow, { capture: true, passive: true, signal });
    window.addEventListener('resize', follow, { signal });
  }

  const replace = () => {
    const sel = !root.hidden && readBox();
    if (sel) settle(sel);
  };
  const held = holdRow(row.node, root, replace, signal);

  // The menu goes where its largest flyout has room too, so no flyout must cover the selection later.
  function settle(sel) {
    const wide = lis.filter((li) => li._sub);
    const sizes = wide.map((li) => measured(li, (sub) => ({ w: sub.offsetWidth, h: sub.offsetHeight })));
    const sub = sizes.length ? { w: Math.max(...sizes.map((x) => x.w)), h: Math.max(...sizes.map((x) => x.h)) } : null;
    const areas = [area(), viewport()];
    const box = { w: root.offsetWidth, h: root.offsetHeight };
    const at = place({ sel, anchor: sel.anchor, box, sub, areas, gap: GAP });
    root.dataset.side = at.side;
    // At a new Scale the menu has a new size, and the kept place can put it past the window.
    if (kept && (kept.menu.left + box.w > innerWidth || kept.menu.top + box.h > innerHeight)) kept = null;
    const { left, top } = held() ?? kept?.menu ?? at;
    root.style.left = `${left}px`;
    root.style.top = `${top}px`;
    spot = { sel, anchor: sel.anchor, areas, side: at.side === 'left' ? 'left' : 'right' };
    for (const li of wide) fitSub(li);
  }

  function keepFlyout() {
    const li = !root.hidden && lis.find((x) => x._own && x._sub.offsetWidth);
    if (!li) return null;
    if (kept?.panel === li._sub) return kept;
    const at = li._sub.getBoundingClientRect();
    const menu = root.getBoundingClientRect();
    return { panel: li._sub, side: li.dataset.subSide, left: at.left, top: at.top, menu: { left: menu.left, top: menu.top } };
  }

  // A redraw keeps the focus on the same item, by its label. When that item is gone, the grid gets it. A page's own
  // flyout puts its focus back itself.
  function keepFocus() {
    const at = document.activeElement;
    const li = lis.find((x) => x.contains(at) && !(x._own && x._sub.contains(at)));
    if (!li) return () => {};
    const label = (b) => b.querySelector('span').textContent;
    const same = (list, was) => list.find((b) => label(b) === label(was) && !b.disabled);
    const top = itemOf(li);
    return () => {
      const b = same(lis.map(itemOf), top);
      if (!b) return toGrid();
      b.focus(); // which shows its flyout, so an item in it can take the focus
      if (at !== top) same([...b.parentElement.querySelectorAll('.bl-menu__sub .bl-menu__item')], at)?.focus();
    };
  }

  return {
    root,
    run,
    // box is the selection's screen box from the grid view; null hides the menu. acts are the row's.
    show(box, acts, items) {
      if (!box) return void this.hide();
      const refocus = keepFocus();
      kept = keepFlyout();
      current = [...acts, ...items];
      releaseAim();
      root.hidden = false;
      root.style.visibility = '';
      row.paint(acts);
      for (const li of lis) li.remove();
      lis = items.map(item);
      root.append(...lis);
      settle(box);
      refocus();
    },
    hide() {
      releaseAim();
      current = [];
      root.hidden = true;
    },
    // Places the shown menu at a new box without a rebuild, so focus and an open flyout stay. A null box hides it until
    // the next move or show.
    move(box) {
      if (root.hidden) return;
      root.style.visibility = box ? '' : 'hidden';
      if (box) settle(box);
    },
    remove() {
      gone.abort();
      root.remove();
    },
    focus: () => lis[0] && itemOf(lis[0]).focus(),
  };
}
