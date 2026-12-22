// The Presets dialog (presetdialog.js): pure parts, node-tested (test/presetdialogrules.test.mjs).

import { NAME_MAX } from './exportfmt.js';

// The name of a new preset that has no routes yet.
export const NEW_NAME = 'New preset';

const cut = (s, max) => [...s].slice(0, max).join('').trimEnd();

// freeName: name, or name with " 2", " 3" and so on, that no name in taken has (case is ignored), at most NAME_MAX
// characters. from 2: a copy, which always gets a number.
export function freeName(name, taken, from = 1) {
  const used = new Set(taken.map((n) => String(n).toLowerCase()));
  const base = String(name).trim();
  if (from < 2 && !used.has(cut(base, NAME_MAX).toLowerCase())) return cut(base, NAME_MAX);
  for (let k = Math.max(2, from); ; k++) {
    const suffix = ` ${k}`;
    const out = cut(base, NAME_MAX - suffix.length) + suffix;
    if (!used.has(out.toLowerCase())) return out;
  }
}

// dropRoute: items without destination dst (an internal number) of item i. An item with no destination left goes. So
// does item i when dst is null or not one of its destinations: that is a left-out part with no destination.
export function dropRoute(items, i, dst) {
  const it = items[i];
  const left = dst == null || !it?.dsts.includes(dst) ? [] : it.dsts.filter((n) => n !== dst);
  return items.flatMap((x, k) => (k !== i ? [x] : left.length ? [{ ...x, dsts: left }] : []));
}

// unsavedGate: the Settings rule. With unsaved changes the first try warns and the second goes. An edit arms it again.
export function unsavedGate() {
  let warned = false;
  return {
    pass(dirty) {
      if (!dirty || warned) {
        warned = false;
        return true;
      }
      warned = true;
      return false;
    },
    edited() {
      warned = false;
    },
  };
}

// listMove: the next index from at by step (1 or -1) in a list of n, wrapping; -1 for an empty list.
export function listMove(at, step, n) {
  if (!n) return -1;
  if (at < 0) return step > 0 ? 0 : n - 1;
  return (at + step + n) % n;
}

// presetRows: the list's rows. keyOf(preset) is its Preset key digit, or 0. on: the refs on the strip
// (preset:<scope>:<id>), in the person's order. With no search the strip comes first in that order, then the rest; a
// search keeps the rank order of list.
export function presetRows(list, { keyOf, on, searching }) {
  const rows = list.map((s) => ({
    scope: s.scope,
    id: s.id,
    name: s.name,
    key: keyOf(s),
    ref: `${s.scope}:${s.id}`,
    on: on.includes(`preset:${s.scope}:${s.id}`),
  }));
  if (searching) return rows;
  const at = (r) => on.indexOf(`preset:${r.ref}`);
  return [...rows.filter((r) => r.on).sort((a, b) => at(a) - at(b)), ...rows.filter((r) => !r.on)];
}

// The columns of a preset route's level swatches. It finds the fewest rows of at most nine, then puts the same count in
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
