// The take preview's model (preview.js draws it). Pure. Each Confirm gives its take as routes and left-out parts:
//   routes: [{ dst, key?, will: [{ id, levels }], now: [{ id, levels }], ... }], one for each destination. will is what
//   the take sends, now is what the destination has on those levels (Currently). id names a source; a null id is not
//   known. key names the destination, so a left-out part of the same destination counts with it.
//   out: [{ reason, key?, dstShow?, levels? }], the parts Sode leaves out of the take and does not send.
// Rows give the left-out parts first, then the routes in the order given. A route that the destination already has on
// every level is 'there': it shows grey and is still sent. Other keys of a route or part stay on its row.

// plural: "1 route", "2 routes"; many is the word for more than one when it is not one + "s".
export const plural = (n, one, many = `${one}s`) => `${n} ${n === 1 ? one : many}`;

// headParts: the head line's counts as [n, words], so the page can show each number as a number (bl-num). A count of
// 0 is not said, except the routes.
export function headParts({ routes, change = 0, there = 0, part = 0, out = 0 }) {
  return [
    [routes, routes === 1 ? 'route' : 'routes'],
    change ? [change, change === 1 ? 'change' : 'changes'] : null,
    there ? [there, 'already there'] : null,
    part ? [part, 'partly left out'] : null,
    out ? [out, 'left out'] : null,
  ].filter(Boolean);
}

// "5 routes, 3 changes, 2 already there, 1 partly left out, 1 left out".
export const headLine = (counts) =>
  headParts(counts)
    .map(([n, words]) => `${n} ${words}`)
    .join(', ');

// isThere: the destination has the source of each group on each of its levels.
function isThere(r) {
  const on = new Map();
  for (const g of r.now || []) for (const l of g.levels) on.set(l, g.id);
  return r.will.length > 0 && r.will.every((g) => g.id != null && g.levels.length > 0 && g.levels.every((l) => on.get(l) === g.id));
}

// A destination counts once. A left-out part of a destination with a route makes it partly left out. The left-out
// parts of one destination with no route count as one.
export function previewModel({ routes, out = [] }) {
  const rows = [
    ...out.map((o) => ({ ...o, state: 'out' })),
    ...routes.map((r) => ({
      ...r,
      levels: [...new Set(r.will.flatMap((g) => g.levels))].sort((a, b) => a - b),
      state: isThere(r) ? 'there' : 'change',
    })),
  ];
  const there = rows.filter((r) => r.state === 'there').length;
  const routed = new Set(routes.map((r) => r.key).filter((k) => k != null));
  const partKeys = new Set(out.filter((o) => o.key != null && routed.has(o.key)).map((o) => o.key));
  const outKeys = new Set(out.filter((o) => o.key != null && !routed.has(o.key)).map((o) => o.key));
  const loose = out.filter((o) => o.key == null).length;
  const counts = { routes: routes.length, change: routes.length - there, there, part: partKeys.size, out: outKeys.size + loose };
  return { rows, counts, head: headLine(counts), parts: headParts(counts) };
}

// nowRows: what a destination has now (rows { src, levels }, src null when not known and -1 for nothing) as the now
// of a route. idOf(row) names a routed source; it can give null, which the table reads as not known. showOf(row) is
// the shown name. src stays, since nothing (-1) and not known (null) both have a null id (confirmchange.js).
export const nowRows = (rows, idOf, showOf) =>
  (rows || []).map((r) => ({ id: r.src == null || r.src < 0 ? null : idOf(r), src: r.src, levels: r.levels, show: showOf(r) }));

// The columns of a route's level swatches. It finds the fewest rows of at most nine, then puts the same count in
// each row. So 17 levels are 9 and 8, not 13 and 4.
export const SWATCH_ROW_MAX = 9;
export function evenCols(n, max = SWATCH_ROW_MAX) {
  if (n <= 1) return 1;
  return Math.ceil(n / Math.ceil(n / max));
}

// The grid of a route's level swatches. An odd count in two rows puts the first swatch alone on the left, two rows high,
// as the main page does. Then both rows have the same count.
export function swatchGrid(n) {
  const cols = evenCols(n);
  const odd = n % 2 === 1 && Math.ceil(n / SWATCH_ROW_MAX) === 2;
  return { cols, odd };
}

// sameLevels: rows a and b are on the same levels of one router. A row with no levels shows none.
export const sameLevels = (a, b) => !a.levels?.length || (a.uid === b.uid && String(a.levels) === String(b.levels));

// sharedLevels gives a row with the levels that the most rows have, or null when no two rows share them.
export function sharedLevels(rows) {
  const own = rows.filter((r) => r.levels?.length);
  const count = (r) => own.filter((x) => sameLevels(x, r)).length;
  const top = own.reduce((a, r) => (!a || count(r) > count(a) ? r : a), null);
  return top && count(top) > 1 ? top : null;
}
