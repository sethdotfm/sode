// A strip order (GLOSSARY.md, Presets strip order): one person's list of { preset }, in the order the person dragged.
// An item with no entry comes after the listed ones, in the items' own order. Pure and generic: it works on the items'
// row keys only, so another list of items can use it too. internal/config/presetorder.go checks the same shape with
// the same words (web/test/presetorder_cases.json).
import { moveItem } from './orderedlistrules.js';

// Keep in step with MaxPresetOrder in internal/config/presetorder.go.
export const ORDER_MAX = 200;

const REF = /^preset:(global|user|local):.+$/;
const refOK = (ref) => typeof ref === 'string' && REF.test(ref);

// A stored order as Sode can use it: entries that name an item, the first entry of each. Other fields drop.
export function cleanOrder(list) {
  const seen = new Set();
  for (const e of Array.isArray(list) ? list : []) {
    const ref = typeof e?.preset === 'string' ? e.preset.trim() : '';
    if (refOK(ref)) seen.add(ref);
  }
  return [...seen].map((preset) => ({ preset }));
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

// The items (refs, in their own order) in the person's order. An entry on an item that is gone counts for nothing.
export function arrange(refs, order) {
  const here = new Set(refs);
  const listed = cleanOrder(order).map((e) => e.preset);
  return [...new Set([...listed.filter((r) => here.has(r)), ...refs])];
}

const stored = (refs) => refs.map((preset) => ({ preset }));

// A drag or Alt+Up/Down: the item at place from goes to place to. The stored order then names every item, and entries
// on gone items drop.
export const moveOn = (refs, order, from, to) => stored(moveItem(arrange(refs, order), from, to));

// A new item goes at the end. refs need not hold it yet.
export const addOn = (refs, order, ref) => stored([...arrange(refs, order).filter((r) => r !== ref), ref]);

// An item moved to another scope keeps its place.
export const renameRef = (order, from, to) => cleanOrder(order).map((e) => (e.preset === from ? { preset: to } : e));
