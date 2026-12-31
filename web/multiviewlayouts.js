// The ready layouts of a Multiview Page: where the pips and Take go, and the grid size that a layout needs. Also the
// destination of each pip. Pure; editorlayout.js is the dialog.
import { placeOf } from './routerids.js';
import { fillRun } from './findrules.js';

const even = (n) => Array.from({ length: n * n }, (_, i) => [Math.floor(i / n), i % n, 1]);

// side: the layout is side by side units. pips: [row, column, size] in units, in reading order.
export const LAYOUTS = [
  { id: '2x2', name: '2 x 2', side: 2, pips: even(2) },
  { id: '3x3', name: '3 x 3', side: 3, pips: even(3) },
  { id: '4x4', name: '4 x 4', side: 4, pips: even(4) },
  { id: '1+5', name: '1 + 5', side: 3, pips: [[0, 0, 2], ...even(3).filter(([r, c]) => r === 2 || c === 2)] },
  { id: '2+8', name: '2 + 8', side: 4, pips: [[0, 0, 2], [0, 2, 2], ...even(4).filter(([r]) => r >= 2)] },
];

// Take is right of the pips when right is true, else under them.
const roomFor = (side, take, right) => ({ rows: side + (take && !right ? 1 : 0), cols: side + (take && right ? 1 : 0) });

// A unit is k by k squares, so each pip keeps the shape of a button. k is the largest that fits, and the other squares
// stay empty. take: keep room for a Take cell, as long as the pips and at most one unit thick.
// When one square for each unit does not fit, fits is false. Then rows and cols are the smallest larger grid that does.
export function layoutPlan(id, { rows, cols, take = false }) {
  const { side, pips } = LAYOUTS.find((l) => l.id === id);
  const ways = (take ? [true, false] : [true]).map((right) => {
    const least = roomFor(side, take, right);
    const at = { rows: Math.max(rows, least.rows), cols: Math.max(cols, least.cols) };
    const k = Math.floor(Math.min(at.rows - (least.rows - side), at.cols - (least.cols - side)) / side);
    return { ...at, right, k, fits: at.rows === rows && at.cols === cols };
  });
  // sort is stable, so Take is on the right when both ways are equal.
  const [best] = ways.sort((a, b) => b.fits - a.fits || a.rows * a.cols - b.rows * b.cols || b.k - a.k);
  const { k, right } = best;
  const long = side * k;
  const thick = Math.min(k, (right ? best.cols : best.rows) - long);
  return {
    fits: best.fits,
    rows: best.rows,
    cols: best.cols,
    take: !take ? null : right ? { r: 1, c: long + 1, rs: long, cs: thick } : { r: long + 1, c: 1, rs: thick, cs: long },
    pips: pips.map(([r, c, n]) => ({ r: r * k + 1, c: c * k + 1, rs: n * k, cs: n * k })),
  };
}

// The rows and columns that a layout uses.
export function usedSize({ pips, take }) {
  const cells = take ? [...pips, take] : pips;
  return { rows: Math.max(...cells.map((c) => c.r + c.rs - 1)), cols: Math.max(...cells.map((c) => c.c + c.cs - 1)) };
}

// The plan with a grid that the layout fills. others is the cells of the other Pages, since all Pages have one size: with
// one of them outside, the grid keeps its size. A layout that does not fit is not made smaller on its other side.
export function shrinkPlan(plan, others) {
  const { rows, cols } = usedSize(plan);
  const inside = (c) => c.r + (c.rs || 1) - 1 <= rows && c.c + (c.cs || 1) - 1 <= cols;
  return plan.fits && others.every(inside) ? { ...plan, rows, cols } : plan;
}

// count destinations from first on, in router order, each a findEntries entry or null for none. One multiviewer is on
// one router, so the fill stops at the last destination of that router.
export function fillPips(entries, first, count) {
  const run = fillRun(entries, first, null).filter((e) => placeOf(e.n) === placeOf(first.n));
  return Array.from({ length: count }, (_, i) => run[i] || null);
}

// Pip numbers in words: [7, 9, 10, 11] is "Pips 7 and 9 to 11".
export function pipsText(list) {
  const runs = [];
  for (const n of list) {
    const run = runs.at(-1);
    if (run && n === run[1] + 1) run[1] = n;
    else runs.push([n, n]);
  }
  const words = runs.map(([a, b]) => (a === b ? `${a}` : `${a} to ${b}`));
  const last = words.pop();
  return `${list.length > 1 ? 'Pips' : 'Pip'} ${words.length ? `${words.join(', ')} and ${last}` : last}`;
}

// An entry's fields on a cell, as applyFind (findrules.js) stores them. undefined takes a field away in setCells.
export const destFields = (e) => ({ n: e ? (e.rn ?? e.n) : undefined, router: e?.router || undefined });

// The patch of a cell that gets another destination. The levels of a cell belong to its router. So on a new router
// fit(router, levels) gives them (fitLevels in editorlevels.js). A cell with levels and no destination keeps its router.
export function destPatch(cell, e, fit) {
  const to = destFields(e);
  if (!cell.levels) return to;
  if (!e) return { ...to, router: cell.router };
  return to.router === cell.router ? to : { ...to, levels: fit(to.router, cell.levels) };
}

export function layoutCells(plan, dests, page) {
  const set = (cell) => Object.fromEntries(Object.entries(cell).filter(([, v]) => v !== undefined));
  const cells = plan.pips.map((p, i) => set({ ...p, kind: 'destination', ...destFields(dests[i]), page: page || undefined }));
  return plan.take ? [...cells, { ...plan.take, kind: 'take' }] : cells;
}
