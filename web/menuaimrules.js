// Hover intent between a menu item and its open flyout (the safe triangle), pure. The page side is editormenu.js.
// When a pointer moves from the item toward the near edge of the flyout, it can cross other items and the flyout stays.

// ms with no move toward the flyout before normal hover takes over again.
export const AIM_REST_MS = 350;
// px the apex moves back from the flyout, so a first step that is nearly straight up or down still counts.
const SLACK = 4;

// apex is the last point on the item; rect is the flyout's screen box ({ left, right, top, bottom }).
export function aimTriangle(apex, rect) {
  const right = (rect.left + rect.right) / 2 >= apex.x;
  const x = right ? rect.left : rect.right;
  return [
    { x: apex.x + (right ? -SLACK : SLACK), y: apex.y },
    { x, y: rect.top },
    { x, y: rect.bottom },
  ];
}

// A point on an edge is inside.
export function inTriangle(p, [a, b, c]) {
  const side = (u, v) => (v.x - u.x) * (p.y - u.y) - (v.y - u.y) * (p.x - u.x);
  const s1 = side(a, b);
  const s2 = side(b, c);
  const s3 = side(c, a);
  return !((s1 < 0 || s2 < 0 || s3 < 0) && (s1 > 0 || s2 > 0 || s3 > 0));
}

export const aiming = (apex, p, rect) => inTriangle(p, aimTriangle(apex, rect));
