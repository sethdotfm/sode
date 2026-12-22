// A strip order (GLOSSARY.md, Presets strip order): one person's list of { preset, strip }, in the order the person
// dragged. Entries with strip true come first on the strip, in list order. An item with no entry is on the strip,
// after them, in the items' own order. Strip false keeps an item off the strip. Pure and generic: it works on the
// items' row keys only, so another list of items can use it too. internal/config/presetorder.go checks the same shape
// with the same words (web/test/presetorder_cases.json).
import { moveItem } from './orderedlistrules.js';

// Keep in step with MaxPresetOrder in internal/config/presetorder.go.
export const ORDER_MAX = 200;

const REF = /^preset:(global|user|local):.+$/;
const refOK = (ref) => typeof ref === 'string' && REF.test(ref);

// A stored order as Sode can use it: entries that name an item, the first entry of each, strip true unless false.
export function cleanOrder(list) {
  const out = [];
  const seen = new Set();
  for (const e of Array.isArray(list) ? list : []) {
    const ref = typeof e?.preset === 'string' ? e.preset.trim() : '';
    if (!refOK(ref) || seen.has(ref)) continue;
    seen.add(ref);
    out.push({ preset: ref, strip: e.strip !== false });
  }
  return out;
}

// Why Sode refuses an order, or ''.
export function orderProblem(list) {
  if (list.length > ORDER_MAX) return `the strip order holds at most ${ORDER_MAX} entries`;
  const seen = new Set();
  for (const e of list) {
    if (!refOK(e?.preset)) return 'an entry in the strip order needs a preset';
    if (seen.has(e.preset)) return 'the strip order has a preset two times';
    seen.add(e.preset);
  }
  return '';
}

// The items (refs, in their own order) as { on, off }: on is the strip in order, off is the rest in the items' order.
// An entry on an item that is gone counts for nothing.
export function arrange(refs, order) {
  const here = new Set(refs);
  const listed = new Map(cleanOrder(order).map((e) => [e.preset, e.strip]));
  const on = cleanOrder(order)
    .filter((e) => e.strip && here.has(e.preset))
    .map((e) => e.preset);
  for (const r of refs) if (!listed.has(r)) on.push(r);
  return { on, off: refs.filter((r) => listed.get(r) === false) };
}

// The stored form of a strip: each item on it in order, then each item off it. Entries on gone items drop.
export function withOn(refs, order, on) {
  const off = arrange(refs, order).off.filter((r) => !on.includes(r));
  return [...on.map((preset) => ({ preset, strip: true })), ...off.map((preset) => ({ preset, strip: false }))];
}

// A drag or Alt+Up/Down: the item at place from on the strip goes to place to.
export const moveOn = (refs, order, from, to) => withOn(refs, order, moveItem(arrange(refs, order).on, from, to));

// The check box: yes puts ref on the strip at the end, no takes it off.
export function setOn(refs, order, ref, yes) {
  const on = arrange(refs, order).on.filter((r) => r !== ref);
  if (yes) return withOn(refs, order, [...on, ref]);
  return [...withOn(refs, order, on).filter((e) => e.preset !== ref), { preset: ref, strip: false }];
}

// A new item goes on the strip at the end. refs need not hold it yet.
export const addOn = (refs, order, ref) => withOn(refs, order, [...arrange(refs, order).on.filter((r) => r !== ref), ref]);

// An item moved to another scope keeps its place.
export const renameRef = (order, from, to) => cleanOrder(order).map((e) => (e.preset === from ? { ...e, preset: to } : e));
