import { test } from 'node:test';
import assert from 'node:assert/strict';
import { placeBox, placeSub, placeAbove } from '../editorplace.js';

const rect = (left, top, w, h) => ({ left, top, right: left + w, bottom: top + h });
const at = (p, size) => rect(p.left, p.top, size.w, size.h);
const cover = (a, b) => Math.max(0, Math.min(a.right, b.right) - Math.max(a.left, b.left)) * Math.max(0, Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top));

// A 1600 by 900 window: the grid is 1100 wide with 8 columns and 4 rows, and the sidebar starts at 1140.
const win = rect(0, 0, 1600, 900);
const beside = { left: 0, top: 200, right: 1140, bottom: 900 };
const cell = (r, c, rows = 1, cols = 1) => rect(40 + (c - 1) * 132, 200 + (r - 1) * 132, cols * 132 - 4, rows * 132 - 4);
const box = { w: 200, h: 240 };
const sub = { w: 384, h: 320 };
const put = (sel, over = {}) => placeBox({ sel, box, sub, areas: [beside, win], gap: 8, ...over });

test('the menu goes right of the selection, else left, else below, else above, with room for its flyouts', () => {
  assert.deepEqual(put(cell(2, 1)), { side: 'right', left: 176, top: 332 });
  assert.deepEqual(put(cell(2, 8)), { side: 'left', left: 756, top: 332 });
  // The middle columns have room for the menu at a side, but not for the menu and a flyout.
  assert.deepEqual(put(cell(2, 5)), { side: 'below', left: 568, top: 468 });
  assert.equal(put(cell(4, 5)).side, 'above');
  // Under the selection it moves along only as far as a flyout needs.
  assert.deepEqual(put(cell(1, 1, 1, 8), { areas: [{ ...beside, right: 700 }, win] }), { side: 'below', left: 40, top: 336 });
  assert.deepEqual(put(cell(1, 2, 1, 5), { areas: [{ ...beside, right: 740 }, win] }), { side: 'below', left: 148, top: 336 });
});

// The menu and a flyout from its first item and its last one, as the page places them.
function check(name, sel, over = {}, clear = true) {
  const o = { sel, box, sub, areas: [beside, win], gap: 8, ...over };
  const p = placeBox(o);
  const menu = at(p, o.box);
  const parts = [['menu', menu]];
  for (const top of [menu.top, menu.bottom - 36]) {
    const item = { ...menu, top, bottom: top + 36 };
    parts.push(['flyout', at(placeSub({ ...o, item, menu, side: p.side === 'left' ? 'left' : 'right' }), o.sub)]);
  }
  const w = o.areas.at(-1);
  for (const [what, r] of parts) {
    assert.ok(r.left >= w.left && r.top >= w.top && r.right <= w.right && r.bottom <= w.bottom, `${name}: the ${what} is in the window`);
    if (clear) assert.equal(cover(r, sel), 0, `${name}: the ${what} is off the selection`);
    if (o.anchor) assert.equal(cover(r, o.anchor), 0, `${name}: the ${what} is off the anchor cell`);
  }
  return p.side;
}

test('the menu and its flyouts keep off the selection from every cell, a full row and a full column', () => {
  for (let r = 1; r <= 4; r++) for (let c = 1; c <= 8; c++) check(`cell ${r},${c}`, cell(r, c));
  for (let r = 1; r <= 4; r++) check(`row ${r}`, cell(r, 1, 1, 8));
  for (let c = 1; c <= 8; c++) check(`column ${c}`, cell(1, c, 4, 1));
  assert.equal(check('row 1', cell(1, 1, 1, 8)), 'below');
  assert.equal(check('row 4', cell(4, 1, 1, 8)), 'above');
});

test('the menu goes over the sidebar and the header only when the grid area has no free place', () => {
  // Six columns wide and all rows: nothing is free left of the sidebar, but over it there is room.
  const sel = cell(1, 1, 4, 6);
  assert.deepEqual(put(sel, { sub: { w: 300, h: 320 } }), { side: 'right', left: 836, top: 200 });
  // A low window: the only free place is over the header.
  const low = { areas: [{ ...beside, bottom: 640 }, rect(0, 0, 1140, 640)] };
  assert.equal(check('low window', cell(2, 1, 1, 8), { ...low, box: { w: 200, h: 200 }, sub: { w: 384, h: 220 } }), 'above');
});

test('with no free place the menu covers least, and never the anchor cell', () => {
  const all = cell(1, 1, 4, 8);
  for (const [r, c] of [
    [1, 1],
    [1, 8],
    [4, 1],
    [4, 8],
  ])
    check(`all cells from ${r},${c}`, all, { anchor: cell(r, c) }, false);
  // Room for the menu alone is used, also when a flyout must cover some of the selection.
  const p = put(cell(1, 1, 4, 6), { anchor: cell(1, 1), areas: [beside, beside] });
  assert.equal(cover(at(p, box), cell(1, 1, 4, 6)), 0);
});

test('at Scale 150 and in a narrow window the menu and its flyouts still keep off a cell', () => {
  const big = { box: { w: 300, h: 340 }, sub: { w: 576, h: 480 }, areas: [win] };
  for (let r = 1; r <= 4; r++) for (let c = 1; c <= 8; c++) check(`Scale 150, ${r},${c}`, cell(r, c), { ...big, areas: [win] }, false);
  for (const [r, c] of [
    [1, 1],
    [4, 1],
    [1, 8],
    [4, 8],
  ])
    check(`Scale 150 corner ${r},${c}`, cell(r, c), big);
  const narrow = rect(0, 0, 640, 900);
  for (let r = 1; r <= 4; r++)
    for (let c = 1; c <= 4; c++) check(`narrow ${r},${c}`, rect(20 + (c - 1) * 150, 120 + (r - 1) * 100, 146, 96), { areas: [narrow] });
});

test('a flyout opens beside its item, on the other side when that has room, and moves off the selection', () => {
  const area = rect(0, 0, 1000, 600);
  const menu = rect(300, 100, 200, 200);
  const item = rect(300, 140, 200, 36);
  const to = (o) => placeSub({ item, menu, sub: { w: 300, h: 200 }, sel: rect(100, 100, 192, 90), areas: [area], gap: 8, ...o });
  assert.deepEqual(to({}), { side: 'right', left: 500, top: 140 });
  assert.deepEqual(to({ side: 'left', sel: rect(508, 100, 100, 60) }), { side: 'right', left: 500, top: 168 });
  // Low on the page it moves up to stay in the window.
  assert.equal(to({ sub: { w: 300, h: 500 } }).top, 92);
});

test('with no place for the menu and its flyouts, the menu itself still keeps off the selection', () => {
  const sel = { left: 253, top: 170, right: 736, bottom: 421 };
  const o = { sel, box: { w: 180, h: 260 }, sub: { w: 300, h: 380 }, areas: [{ left: 0, top: 0, right: 832, bottom: 447 }], gap: 8 };
  assert.equal(cover(at(placeBox(o), o.box), sel), 0);
  assert.equal(cover(at(placeBox({ ...o, anchor: { left: 253, top: 170, right: 313, bottom: 232 } }), o.box), sel), 0);
});

test('placeAbove puts the Live Editor menu over a Source bar name, else under it, inside the area', () => {
  const area = { left: 0, top: 0, right: 1000, bottom: 800 };
  const menu = { w: 200, h: 150 };
  assert.deepEqual(placeAbove({ left: 100, top: 300, right: 160, bottom: 400 }, menu, area, 8), { side: 'above', left: 100, top: 142 });
  assert.deepEqual(placeAbove({ left: 900, top: 100, right: 960, bottom: 200 }, menu, area, 8), { side: 'below', left: 800, top: 208 });
});

// The button row under the list is wider than the list. A flyout opens beside the list and can lie over the row.
test('a box wider than its list keeps its flyouts beside the list, off the selection', () => {
  const wide = { w: 530, h: 280, list: { w: 200, h: 240, top: 0 } };
  const listAt = (p) => rect(p.side === 'left' ? p.left + wide.w - 200 : p.left, p.top, 200, 240);
  for (let r = 1; r <= 4; r++)
    for (let c = 1; c <= 8; c++) {
      const sel = cell(r, c);
      const o = { sel, box: wide, sub, areas: [beside, win], gap: 8 };
      const p = placeBox(o);
      assert.equal(cover(at(p, wide), sel), 0, `${r},${c}: the box`);
      const menu = listAt(p);
      for (const top of [menu.top, menu.bottom - 36]) {
        const f = placeSub({ ...o, item: { ...menu, top, bottom: top + 36 }, menu, side: p.side === 'left' ? 'left' : 'right' });
        assert.equal(cover(at(f, sub), sel), 0, `${r},${c}: a flyout`);
      }
    }
  assert.equal(put(cell(2, 1), { box: wide }).side, 'right');
  assert.deepEqual(put(cell(2, 8), { box: wide }), { side: 'left', left: 426, top: 332 });
});
