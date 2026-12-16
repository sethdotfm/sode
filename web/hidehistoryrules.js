// Hide History's nudge: moves #patch-view so the patch boxes, not the whole block, sit at the viewport's centre.

// box: the boxes' span {left, right, top, bottom} as laid out with no nudge; view: #patch-view's box likewise.
// floor: the top limit of the block, below the page header and any banner over it (0 for none).
// The nudge never pushes the block over the floor or past the viewport's bottom edge. So in a short window, the banners
// and Presets stay in view.
export function centreNudge(box, view, vw, vh, floor = 0) {
  const clamp = (d, lo, hi) => (lo > hi ? 0 : Math.min(Math.max(d, lo), hi));
  const dx = vw / 2 - (box.left + box.right) / 2;
  const dy = vh / 2 - (box.top + box.bottom) / 2;
  return {
    x: Math.round(clamp(dx, -view.left, vw - view.right)),
    y: Math.round(clamp(dy, floor - view.top, vh - view.bottom)),
  };
}
