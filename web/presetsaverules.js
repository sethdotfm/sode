// Save as preset (presetsave.js): pure parts. A take plan (plans.js) is what the place would take. That is the
// boxes and staged routes of the main page or the Grid popup, or the Redo of a History row.

import { NAME_MAX } from './exportfmt.js';
import { plural } from './previewrules.js';
import { itemsToAdd, presetProblem } from './presetstore.js';

const runes = (s) => [...s];
const cut = (s, max) => runes(s).slice(0, max).join('').trimEnd();

// planItems: the plan's routes as preset items, one for each source, level set and pair of routers, in the order the
// plan gives them. routerOf(item) is the router UID of a route end (core.js routerOfItem). A route across routers
// keeps the tie lines of its group, so the preset fires on them (presetref.js across).
export function planItems(plan, routerOf) {
  const by = new Map();
  for (const i of plan.items) {
    for (const g of i.groups) {
      if (!g.levels?.length) continue;
      const router = routerOf(g.src);
      const dstRouter = routerOf(i.dst);
      const levels = [...g.levels].sort((a, b) => a - b);
      const ties = router !== dstRouter ? [...(g.ties || [])] : [];
      const key = [g.src.n, router, dstRouter, levels.join(','), ties.join(',')].join('|');
      if (!by.has(key)) by.set(key, { src: g.src.n, dsts: [], levels, router, ...(router !== dstRouter ? { dstRouter, ties } : {}) });
      const it = by.get(key);
      if (!it.dsts.includes(i.dst.n)) it.dsts.push(i.dst.n);
    }
  }
  return [...by.values()];
}

const endName = (it) => (it.name || it.label || String(it.n)).trim();
const endKey = (it) => `${it.router || ''} ${it.n}`;

// suggestName: a name for the plan's routes that no name in taken has (case is ignored), at most NAME_MAX characters.
// "CAM 1 to MON 1", "CAM 1 to 3 destinations", "2 sources to 3 destinations". A name in use gets " 2", " 3" and so on.
export function suggestName(plan, taken) {
  const srcs = new Map();
  const dsts = new Map();
  for (const i of plan.items) {
    dsts.set(endKey(i.dst), i.dst);
    for (const g of i.groups) srcs.set(endKey(g.src), g.src);
  }
  const from = srcs.size === 1 ? endName([...srcs.values()][0]) : plural(srcs.size, 'source');
  const to = dsts.size === 1 ? endName([...dsts.values()][0]) : plural(dsts.size, 'destination');
  const base = `${from} to ${to}`;
  const used = new Set(taken.map((n) => n.toLowerCase()));
  const first = cut(base, NAME_MAX);
  if (!used.has(first.toLowerCase())) return first;
  for (let k = 2; ; k++) {
    const suffix = ` ${k}`;
    const name = cut(base, NAME_MAX - suffix.length) + suffix;
    if (!used.has(name.toLowerCase())) return name;
  }
}

// intoPreset: preset s with items added to its rows, or in the place of them (replace): { preset, err }. err says why it
// cannot be saved. Rows that s has already are not added again.
export function intoPreset(s, items, replace) {
  if (replace) {
    const preset = { ...s, items };
    return { preset, err: presetProblem(preset) };
  }
  const { items: fresh, err } = itemsToAdd(s.items, items);
  if (!err && !fresh.length) return { preset: s, err: 'The preset has these routes already.' };
  return { preset: { ...s, items: [...s.items, ...fresh] }, err };
}
