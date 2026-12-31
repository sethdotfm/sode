import test from 'node:test';
import assert from 'node:assert/strict';
import { LAYOUTS, layoutPlan, shrinkPlan, fillPips, layoutCells, destPatch, pipsText } from '../multiviewlayouts.js';

const box = (c) => [c.r, c.c, c.rs, c.cs];
const plan = (id, rows, cols, take = false) => layoutPlan(id, { rows, cols, take });
const pips = (...a) => plan(...a).pips.map(box);

test('the five layouts, by the name that a person reads', () => {
  assert.deepEqual(
    LAYOUTS.map((l) => [l.name, l.pips.length]),
    [
      ['2 x 2', 4],
      ['3 x 3', 9],
      ['4 x 4', 16],
      ['1 + 5', 6],
      ['2 + 8', 10],
    ],
  );
});

test('each pip is a square block of grid squares, as large as fits, and the pips are together in reading order', () => {
  assert.deepEqual(pips('2x2', 4, 8), [
    [1, 1, 2, 2],
    [1, 3, 2, 2],
    [3, 1, 2, 2],
    [3, 3, 2, 2],
  ]);
  assert.deepEqual(pips('4x4', 4, 8).slice(2, 5), [
    [1, 3, 1, 1],
    [1, 4, 1, 1],
    [2, 1, 1, 1],
  ]);
  assert.deepEqual(pips('3x3', 9, 11).slice(2, 4), [
    [1, 7, 3, 3],
    [4, 1, 3, 3],
  ]);
  assert.deepEqual(pips('1+5', 6, 8), [
    [1, 1, 4, 4],
    [1, 5, 2, 2],
    [3, 5, 2, 2],
    [5, 1, 2, 2],
    [5, 3, 2, 2],
    [5, 5, 2, 2],
  ]);
  assert.deepEqual(pips('2+8', 4, 8), [
    [1, 1, 2, 2],
    [1, 3, 2, 2],
    [3, 1, 1, 1],
    [3, 2, 1, 1],
    [3, 3, 1, 1],
    [3, 4, 1, 1],
    [4, 1, 1, 1],
    [4, 2, 1, 1],
    [4, 3, 1, 1],
    [4, 4, 1, 1],
  ]);
});

test('Take is beside the pips, or under them when only that leaves the pips larger', () => {
  const last = (...a) => [box(plan(...a, true).pips.at(-1)), box(plan(...a, true).take)];
  assert.deepEqual(last('2x2', 4, 8), [
    [3, 3, 2, 2],
    [1, 5, 4, 2],
  ]);
  assert.deepEqual(last('4x4', 4, 8), [
    [4, 4, 1, 1],
    [1, 5, 4, 1],
  ]);
  assert.deepEqual(last('2x2', 5, 4), [
    [3, 3, 2, 2],
    [5, 1, 1, 4],
  ]);
  assert.equal(plan('2x2', 4, 8).take, null);
});

const size = (...a) => {
  const p = plan(...a);
  return [p.fits, p.cols, p.rows];
};

test('a layout that does not fit gives the smallest larger size, and no side is smaller than it was', () => {
  assert.deepEqual(size('4x4', 4, 8, true), [true, 8, 4]);
  assert.deepEqual(size('4x4', 4, 4), [true, 4, 4]);
  assert.deepEqual(size('4x4', 4, 4, true), [false, 5, 4]);
  assert.deepEqual(size('2+8', 3, 8, true), [false, 8, 4]);
  assert.deepEqual(size('1+5', 2, 2), [false, 3, 3]);
  assert.deepEqual(size('3x3', 24, 1, true), [false, 3, 24]);
});

test('a layout that fits takes away the rows and columns that it does not fill, when no other Page has a cell there', () => {
  const small = (others, ...a) => {
    const p = shrinkPlan(plan(...a), others);
    return [p.cols, p.rows];
  };
  const at = (r, c, rs = 1, cs = 1) => ({ r, c, rs, cs, kind: 'source' });
  assert.deepEqual(small([], '2x2', 4, 8, true), [6, 4]);
  assert.deepEqual(small([], '3x3', 4, 8), [3, 3]);
  assert.deepEqual(small([], '4x4', 4, 4), [4, 4], 'nothing to take away');
  assert.deepEqual(small([at(4, 6), at(1, 1)], '2x2', 4, 8, true), [6, 4]);
  assert.deepEqual(small([at(1, 1), at(1, 7)], '2x2', 4, 8, true), [8, 4]);
  assert.deepEqual(small([at(1, 6, 1, 2)], '2x2', 4, 8, true), [8, 4], 'a merged cell is not cut');
  assert.deepEqual(small([{ r: 4, c: 1, kind: 'take' }], '3x3', 4, 8), [8, 4]);
  assert.deepEqual(small([], '3x3', 24, 1), [3, 24], 'a panel that is too small only grows');
});

test('on every grid the cells are inside it and never on each other, and each pip is a square block', () => {
  for (const { id } of LAYOUTS)
    for (const take of [true, false])
      for (let rows = 1; rows <= 24; rows++)
        for (let cols = 1; cols <= 24; cols++) {
          const p = plan(id, rows, cols, take);
          const at = `${id} on ${cols} x ${rows}`;
          assert.ok(p.rows >= rows && p.cols >= cols && p.rows <= 24 && p.cols <= 24, at);
          assert.ok(
            p.pips.every((c) => c.rs === c.cs),
            at,
          );
          const seen = new Set();
          for (const c of [...p.pips, ...(p.take ? [p.take] : [])]) {
            assert.ok(c.rs > 0 && c.cs > 0 && c.r + c.rs - 1 <= p.rows && c.c + c.cs - 1 <= p.cols, at);
            for (let r = c.r; r < c.r + c.rs; r++)
              for (let k = c.c; k < c.c + c.cs; k++) {
                assert.ok(!seen.has(`${r},${k}`), at);
                seen.add(`${r},${k}`);
              }
          }
        }
});

const D = (n, router) => ({
  category: 'destination',
  key: `destination:${n}`,
  n,
  label: `MV ${n}`,
  num: n + 1,
  off: false,
  ...(router ? { router, rn: n % 65536 } : {}),
});
const ns = (list) => list.map((e) => e?.n ?? null);

test('the list fills from the first destination in router order, over gaps and past what the Rights leave out', () => {
  const list = [D(2), D(3), { ...D(5), off: true }, D(6), D(9)];
  assert.deepEqual(ns(fillPips(list, list[1], 3)), [3, 6, 9]);
  assert.deepEqual(ns(fillPips(list, null, 2)), [null, null]);
});

test('too few destinations leave the rest with none, and the fill never goes to another router', () => {
  assert.deepEqual(ns(fillPips([D(7), D(8)], D(8), 4)), [8, null, null, null]);
  const two = [D(8, 'A'), D(9, 'A'), D(65536, 'B'), D(65537, 'B')];
  assert.deepEqual(ns(fillPips(two, two[1], 3)), [9, null, null]);
  assert.deepEqual(ns(fillPips(two, two[2], 3)), [65536, 65537, null]);
});

test('the cells hold each destination, the Page and Take, and a pip with none has no number', () => {
  const p = plan('2x2', 2, 3, true);
  assert.deepEqual(layoutCells(p, [D(4), null, D(65539, 'B')], 'aaaa0002'), [
    { r: 1, c: 1, rs: 1, cs: 1, kind: 'destination', n: 4, page: 'aaaa0002' },
    { r: 1, c: 2, rs: 1, cs: 1, kind: 'destination', page: 'aaaa0002' },
    { r: 2, c: 1, rs: 1, cs: 1, kind: 'destination', n: 3, router: 'B', page: 'aaaa0002' },
    { r: 2, c: 2, rs: 1, cs: 1, kind: 'destination', page: 'aaaa0002' },
    { r: 1, c: 3, rs: 2, cs: 1, kind: 'take' },
  ]);
  assert.equal('page' in layoutCells(plan('2x2', 2, 2), [], '')[0], false);
});

test('the pips with no destination, in words', () => {
  assert.equal(pipsText([4]), 'Pip 4');
  assert.equal(pipsText([7, 8, 9]), 'Pips 7 to 9');
  assert.equal(pipsText([7, 9, 10, 11]), 'Pips 7 and 9 to 11');
  assert.equal(pipsText([3, 5, 6, 8]), 'Pips 3, 5 to 6 and 8');
});

test('another destination keeps the levels that its router has, and a cell with levels never loses its router', () => {
  const fit = (router, levels) => (router === 'B' ? levels.filter((l) => l < 3) : levels);
  const cell = { kind: 'destination', n: 1, router: 'A', levels: [1, 3], page: 'aaaa0002' };
  assert.deepEqual(destPatch(cell, D(4, 'A'), fit), { n: 4, router: 'A' });
  assert.deepEqual(destPatch(cell, D(65539, 'B'), fit), { n: 3, router: 'B', levels: [1] });
  assert.deepEqual(destPatch(cell, null, fit), { n: undefined, router: 'A' });
  assert.deepEqual(destPatch({ ...cell, levels: undefined }, null, fit), { n: undefined, router: undefined });
});
