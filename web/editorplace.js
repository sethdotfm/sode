// Where the smart menu and its flyouts go, pure. Neither covers the selected cells while any place is free. All rects are
// screen pixels, {left, top, right, bottom}. editormenu.js measures and applies the answer.

// Pixels the menu and its flyouts keep from the edge of the window.
export const EDGE_GAP = 8;

const rectAt = (left, top, { w, h }) => ({ left, top, right: left + w, bottom: top + h });
const inset = (a, by) => ({ left: a.left + by, top: a.top + by, right: a.right - by, bottom: a.bottom - by });
const inside = (r, a) => r.left >= a.left && r.top >= a.top && r.right <= a.right && r.bottom <= a.bottom;
const shared = (a, b) =>
  b ? Math.max(0, Math.min(a.right, b.right) - Math.max(a.left, b.left)) * Math.max(0, Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top)) : 0;
// The start edge wins, so the top of something too tall stays in reach.
const clamp = (v, lo, hi) => Math.max(lo, Math.min(v, hi));
const beats = (a, b) => {
  const i = a.findIndex((v, k) => v !== b[k]);
  return i >= 0 && a[i] < b[i];
};
// The first of the cheapest. A cost is a list of numbers, and an earlier number counts first.
const cheapest = (list) => list.reduce((best, x) => (!best || beats(x.cost, best.cost) ? x : best), null);

// Where one flyout goes: beside its menu item, on side ('left' or 'right') when it fits there, else on the other side. It
// moves up or down off the selection, but it always touches its item, or the pointer could not get to it. With no free place
// it covers least: the anchor cell first, then the selection, then its own menu.
export function placeSub({ item, menu, sub, sel, anchor = null, areas, gap, side = 'right' }) {
  const sides = side === 'left' ? ['left', 'right'] : ['right', 'left'];
  const touches = (r) => r.top <= item.bottom && r.bottom >= item.top;
  const tops = [item.top, sel.bottom + gap, sel.top - gap - sub.h].sort((a, b) => Math.abs(a - item.top) - Math.abs(b - item.top));
  const leftOn = (s) => (s === 'left' ? item.left - sub.w : item.right);
  for (const area of areas.map((a) => inset(a, gap)))
    for (const s of sides)
      for (const t of tops) {
        const r = rectAt(leftOn(s), clamp(t, area.top, area.bottom - sub.h), sub);
        if (inside(r, area) && touches(r) && !shared(r, sel)) return { side: s, left: r.left, top: r.top };
      }
  const area = inset(areas.at(-1), gap);
  const list = [];
  for (const s of sides)
    for (const left of [leftOn(s), item.left])
      for (const t of [...tops, item.bottom, item.top - sub.h]) {
        const r = rectAt(clamp(left, area.left, area.right - sub.w), clamp(t, area.top, area.bottom - sub.h), sub);
        if (touches(r)) list.push({ side: s, left: r.left, top: r.top, cost: [shared(r, anchor), shared(r, sel), shared(r, menu)] });
      }
  const best = cheapest(list);
  return best
    ? { side: best.side, left: best.left, top: best.top }
    : { side: sides[0], left: leftOn(sides[0]), top: clamp(item.top, area.top, area.bottom - sub.h) };
}

const SIDES = ['right', 'left', 'below', 'above'];

// The list's own rect in the box m. When the box is left of the selection, the list is at its right end, so the flyouts
// open away from the selection (panels.css .sode-ed__menu[data-side]).
const listIn = (m, { w, h, top }, side) => rectAt(side === 'left' ? m.right - w : m.left, m.top + top, { w, h });

// Where the menu goes. box is the size of all of it, and sub the size of its largest flyout. box.list is the size of
// the list in it, with its top, when that is less than the box. areas is where to look, the best first (editorrules.js
// menuArea, then the window). In each area it goes right of the selection, else left, below or above, where there is
// room for a flyout too. With no such place, one where the menu itself is off the selection comes first. Else it covers
// least of the selection, and of anchor, the cell that the selection started on.
export function placeBox({ sel, anchor = null, box, sub = null, areas, gap }) {
  // Each place at one side of rect r. Over and under it, the box can move along to make room for a flyout.
  const beside = (r, side, area) => {
    const room = sub?.w ?? 0;
    const along = [r.left, area.left + room, area.right - room - box.w, area.left, area.right - box.w]
      .map((x) => clamp(x, area.left, area.right - box.w))
      .sort((a, b) => Math.abs(a - r.left) - Math.abs(b - r.left));
    const top = clamp(r.top, area.top, area.bottom - box.h);
    if (side === 'right') return [rectAt(r.right + gap, top, box)];
    if (side === 'left') return [rectAt(r.left - gap - box.w, top, box)];
    if (side === 'below') return along.map((x) => rectAt(x, Math.max(area.top, r.bottom + gap), box));
    return along.map((x) => rectAt(x, Math.min(area.bottom, r.top - gap) - box.h, box));
  };
  // The flyouts of the first and of the last item, since each item has its own.
  const list = box.list ?? { w: box.w, h: box.h, top: 0 };
  const subs = (m, side, within) =>
    sub
      ? [
          { ...m, bottom: m.top },
          { ...m, top: m.bottom },
        ].map((item) => {
          const p = placeSub({ item, menu: m, sub, sel, anchor, areas: within, gap, side: side === 'left' ? 'left' : 'right' });
          return rectAt(p.left, p.top, sub);
        })
      : [];
  for (const whole of areas) {
    const area = inset(whole, gap);
    for (const side of SIDES)
      for (const m of beside(sel, side, area)) {
        if (!inside(m, area) || shared(m, sel)) continue;
        const menu = listIn(m, list, side);
        if (subs(menu, side, [whole]).every((r) => inside(r, area) && !shared(r, sel) && !shared(r, menu))) return { side, left: m.left, top: m.top };
      }
  }
  const whole = areas.at(-1);
  const area = inset(whole, gap);
  const places = [];
  for (const r of [sel, anchor || sel])
    for (const side of SIDES)
      for (const raw of beside(r, side, area)) {
        const m = rectAt(clamp(raw.left, area.left, area.right - box.w), clamp(raw.top, area.top, area.bottom - box.h), box);
        const all = [m, ...subs(listIn(m, list, side), side, [whole])];
        const sum = (over) => all.reduce((n, x) => n + shared(x, over), 0);
        places.push({ side, left: m.left, top: m.top, cost: [shared(m, sel) ? 1 : 0, sum(anchor), shared(m, sel), sum(sel)] });
      }
  const { side, left, top } = cheapest(places);
  return { side, left, top };
}

// The Live Editor's Smart menu on a Source bar name: above the name, over the band, so it keeps off the crosspoints. Else
// below it when there is no room above. Lined up with the name's left edge, inside the area.
export function placeAbove(rect, box, area, gap) {
  const left = Math.max(area.left, Math.min(rect.left, area.right - box.w));
  if (rect.top - gap - box.h >= area.top) return { side: 'above', left, top: rect.top - gap - box.h };
  return { side: 'below', left, top: rect.bottom + gap };
}
