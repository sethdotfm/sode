import test from 'node:test';
import assert from 'node:assert/strict';
import { stepScroll, homeScroll } from '../historystickrules.js';

// The page: the tools are 40 high with their own place at 600, and the rows of 50 start at 640.
const page = { natural: 600, h: 40, base: 0, end: 900, rowH: 50 };
const row = (i) => 640 + i * 50;
// Where the browser draws sticky tools.
const drawn = (natural, { top, scroll }) => Math.max(natural - scroll, top);
const shownAt = (rowTop, { scroll }) => rowTop - scroll;

test('a step far down keeps the tools where they are, with the match under them', () => {
  const to = stepScroll({ ...page, y: 500, rowTop: row(30) });
  assert.equal(drawn(600, to), 500);
  assert.ok(shownAt(row(30), to) >= 540 && shownAt(row(30), to) + 50 <= 900);
});

test('a step back to the first row does not let the tools go down', () => {
  const to = stepScroll({ ...page, y: 500, rowTop: row(0) });
  assert.equal(drawn(600, to), 500);
  assert.equal(shownAt(row(0), to), 540);
});

test('each place of the tools with room for a row stays, for each row', () => {
  for (let y = 0; y <= 600; y += 7)
    for (let i = 0; i < 40; i++) {
      const to = stepScroll({ ...page, y, rowTop: row(i) });
      assert.equal(drawn(600, to), y);
      assert.ok(shownAt(row(i), to) >= y + 40 && shownAt(row(i), to) + 50 <= 900, `y ${y}, row ${i}`);
    }
});

test('with too little room the tools go up by what is missing and no more', () => {
  const to = stepScroll({ ...page, y: 590, end: 660, rowTop: row(5) });
  assert.equal(drawn(600, to), 570); // 660 - 50 - 40
  assert.equal(shownAt(row(5), to), 610);
});

test('a row higher than the window starts under the tools at the top', () => {
  const to = stepScroll({ ...page, y: 100, end: 200, rowH: 500, base: 10, rowTop: row(2) });
  assert.equal(drawn(600, to), 10);
  assert.equal(shownAt(row(2), to), 50);
});

test('tools out of view come to the top of the window', () => {
  assert.equal(drawn(600, stepScroll({ ...page, y: -300, base: 20, rowTop: row(9) })), 20);
});

test('the end of a search brings the list back under the tools, which stay', () => {
  assert.equal(600 - homeScroll({ natural: 600, y: 130 }), 130);
  assert.equal(homeScroll({ natural: 600, y: 700 }), 0);
});
