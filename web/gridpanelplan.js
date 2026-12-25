import { confirmRoutes } from './gridpanelstage.js';
import { leftOut, keepLive, leftOutLine, leftOutPart } from './gridpanelrights.js';

// The plan a Grid panel's confirm shows, from the routes it will send. Pure. Names are the current Router names.
// names is namesFrom (panelrules.js). Items are in destination number order, as a person reads a list. With tally (the last
// GET /tally answer), each item also has now: what the destination has on the take's levels before the take. Each end
// also has a label item { num, name } (labelOf), so the confirm shows numbers and names as Home's Confirm does.
export function planOf(routes, names, tally = null) {
  const items = new Map();
  for (const r of routes) {
    if (!items.has(r.dst)) items.set(r.dst, { dst: r.dst, dstName: names.destination(r.dst), dstLabel: labelOf(names, 'destination', r.dst), groups: [] });
    items.get(r.dst).groups.push({ src: r.src, srcName: names.source(r.src), srcLabel: labelOf(names, 'source', r.src), levels: r.levels });
  }
  const out = [...items.values()].sort((a, b) => a.dst - b.dst);
  if (tally) for (const item of out) item.now = currentlyOf(item, tally, names);
  return { verb: 'take', items: out };
}

// livePlan reads an open Confirm's plan again, so it shows and sends the routes that apply now. It changes the plan in
// place, as planNow (plans.js) does. plan.stage is the staged routes at open, plan.was what was left out then. A route
// that was left out stays out. The server sends an Undo whole, so only its names and Currently change.
export function livePlan(plan, world, names, tally) {
  if (plan.replace) return;
  if (plan.undoId !== undefined) {
    plan.items = planOf(plan.routes, names, tally).items;
    return;
  }
  const was = [...plan.was, ...leftOut(plan.stage, world)];
  plan.routes = confirmRoutes(keepLive(plan.stage, world)) || [];
  plan.items = planOf(plan.routes, names, tally).items;
  plan.warnings = was.map((r) => leftOutLine(r, names));
  plan.out = was.map((r) => leftOutPart(r, names));
  // The tie lines were planned for the routes of then.
  if (plan.tie) plan.moved = JSON.stringify(plan.routes) !== plan.tieFor;
}

// As the main page's bySource (routes.js): one row per source, in level order. src is null when the tally does not
// say (unknown, or outside the Rights) and -1 when nothing is routed. The words are tallyText's (core.js).
export function currentlyOf(item, tally, names) {
  const levels = [...new Set(item.groups.flatMap((g) => g.levels))].sort((a, b) => a - b);
  const on = new Map((tally.routes || []).filter((r) => r.dst === item.dst).map((r) => [r.level, r.src]));
  const rows = new Map();
  for (const l of levels) {
    const src = on.has(l) ? on.get(l) : null;
    if (!rows.has(src)) rows.set(src, []);
    rows.get(src).push(l);
  }
  return [...rows].map(([src, ls]) => ({
    src,
    srcName: src == null ? 'unknown' : src < 0 ? 'nothing' : names.source(src),
    ...(src != null && src >= 0 ? { srcLabel: labelOf(names, 'source', src) } : {}),
    levels: ls,
  }));
}

// The number as shown and the Router name: an empty name when the router has given none, so only the number shows.
// kind is 'source' or 'destination'.
export const labelOf = (names, kind, n) => ({ num: names.num(n), name: names.routerName(kind, n) });
