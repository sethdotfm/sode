// The take preview's model (preview.js draws it). Pure. Each Confirm gives its take as routes and left-out parts:
//   routes: [{ dst, will: [{ id, levels }], now: [{ id, levels }], ... }], one for each destination. will is what the
//   take sends, now is what the destination has on those levels (Currently). id names a source; a null id is not known.
//   out: [{ reason, dst?, levels? }], the parts Sode leaves out of the take and does not send.
// Rows give the left-out parts first, then the routes in the order given. A route that the destination already has on
// every level is 'there': it shows grey and is still sent. Other keys of a route or part stay on its row.

const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`;

// "5 routes, 3 change, 2 already there, 1 left out". A count of 0 is not said, except the routes.
export function headLine({ routes, change, there, out }) {
  return [
    plural(routes, 'route', 'routes'),
    change ? plural(change, 'changes', 'change') : '',
    there ? `${there} already there` : '',
    out ? `${out} left out` : '',
  ]
    .filter(Boolean)
    .join(', ');
}

// isThere: the destination has the source of each group on each of its levels.
function isThere(r) {
  const on = new Map();
  for (const g of r.now || []) for (const l of g.levels) on.set(l, g.id);
  return r.will.length > 0 && r.will.every((g) => g.id != null && g.levels.length > 0 && g.levels.every((l) => on.get(l) === g.id));
}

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
  const counts = { routes: routes.length, change: routes.length - there, there, out: out.length };
  return { rows, counts, head: headLine(counts) };
}
