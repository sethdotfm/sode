// Hide History centres the patch row (the Grid button to Clear) on the viewport (docs/agents/web-layout.md).
import { centreNudge } from './hidehistoryrules.js';

const root = document.documentElement;

// The lowest bottom edge of the page header and the banners above #patch-view, plus the page's gap. The fixed Lost link
// banner already moves the page down by --sode-down-h.
function floorOf(sode, view) {
  let floor = 0;
  for (let n = view.previousElementSibling; n; n = n.previousElementSibling) {
    if (!n.getClientRects().length || getComputedStyle(n).position === 'fixed') continue;
    floor = Math.max(floor, n.getBoundingClientRect().bottom);
  }
  return floor && floor + (parseFloat(getComputedStyle(sode).rowGap) || 0);
}

// The CSS rule that makes #patch-view relative is the one switch: while it applies, the nudge applies.
function update() {
  const sode = document.querySelector('.sode');
  const view = document.getElementById('patch-view');
  const row = document.querySelector('.sode__composer');
  const src = document.getElementById('src');
  if (!sode || !view || !row || !src) return;
  const cs = getComputedStyle(view);
  if (cs.position !== 'relative' || !view.getClientRects().length) {
    for (const v of ['--sode-centre-x', '--sode-centre-y']) root.style.removeProperty(v);
    return;
  }
  const ox = parseFloat(cs.left) || 0;
  const oy = parseFloat(cs.top) || 0;
  const shift = (r) => ({ left: r.left - ox, right: r.right - ox, top: r.top - oy, bottom: r.bottom - oy });
  // The row can be wider than its controls, so the last one on a line (+ or Clear) gives the right edge. The text boxes
  // give the height to centre.
  const right = Math.max(...[...row.querySelectorAll('.sode__box--add, #clear-all')].map((n) => n.getBoundingClientRect().right));
  const a = src.getBoundingClientRect();
  const box = shift({ left: row.getBoundingClientRect().left, right, top: a.top, bottom: a.bottom });
  const n = centreNudge(box, shift(view.getBoundingClientRect()), innerWidth, innerHeight, floorOf(sode, view));
  root.style.setProperty('--sode-centre-x', `${n.x}px`);
  root.style.setProperty('--sode-centre-y', `${n.y}px`);
}

let queued = false;
const soon = () => {
  if (queued) return;
  queued = true;
  requestAnimationFrame(() => {
    queued = false;
    update();
  });
};

export function hideHistoryCentre() {
  addEventListener('resize', soon);
  new MutationObserver(soon).observe(root, { attributes: true, attributeFilter: ['data-sode-hide-history', 'data-layout', 'data-sode-pick', 'data-view'] });
  // Anything that moves the boxes: each part of the page and of the block, and each box. A banner that shows moves the
  // block, and Take's label waits on the font.
  const ro = new ResizeObserver(soon);
  for (const n of document.querySelectorAll('.sode > *, #patch-view > *, .sode__boxes .sode__box')) ro.observe(n);
  document.fonts?.ready.then(soon);
  soon();
}
