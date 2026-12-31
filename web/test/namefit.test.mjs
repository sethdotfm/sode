import test from 'node:test';
import assert from 'node:assert/strict';
import { fitName } from '../namefitrules.js';

// Each letter is half as wide as it is high.
const wide = (t) => [...t].length * 0.5;
const box = (w, h) => ({ w, h, base: 24, floor: 12, wide });

test('a short name keeps the size of its cell on one line', () => {
  assert.deepEqual(fitName('CAM 1', box(200, 100)), { size: 24, lines: ['CAM 1'], cut: false });
});

test('a long name breaks one time and at a space only', () => {
  const f = fitName('DIRECTOR MULTIVIEW', box(125, 100));
  assert.deepEqual(f.lines, ['DIRECTOR', 'MULTIVIEW']);
  assert.equal(f.size, 24);
  assert.deepEqual(fitName('ENGINEERING-DESK', box(120, 100)).lines, ['ENGINEERING-DESK'], 'a hyphen is no break');
});

test('a longer one gets smaller letters before it loses a letter', () => {
  const f = fitName('DIRECTOR MULTIVIEW BOTTOM LEFT', box(110, 100));
  assert.equal(f.cut, false);
  assert.ok(f.size < 24 && f.size >= 12, String(f.size));
  assert.equal(f.lines.join(' '), 'DIRECTOR MULTIVIEW BOTTOM LEFT');
});

test('at 12 px the middle goes, so names that differ at the end stay different', () => {
  const [a, b] = ['MV 3 BOTTOM LEFT WINDOW 11', 'MV 3 BOTTOM LEFT WINDOW 12'].map((n) => fitName(n, box(60, 34)));
  for (const f of [a, b]) {
    assert.equal(f.cut, true);
    assert.equal(f.size, 12);
    assert.ok(f.lines.length <= 2 && f.lines.every((l) => wide(l) * 12 <= 60), f.lines.join('|'));
    assert.match(f.lines.join(' '), /^MV.*….*1[12]$/);
  }
  assert.notEqual(a.lines.join(' '), b.lines.join(' '));
});

test('the letter spacing takes its room at each size', () => {
  const f = fitName('ABCDEFGHIJ', { ...box(80, 100), space: 1 });
  assert.ok(wide('ABCDEFGHIJ') * f.size + 10 <= 80, String(f.size));
  assert.equal(f.cut, false);
});

test('a low cell gives one line, and a name with no room is only the mark of a cut', () => {
  assert.equal(fitName('DIRECTOR MULTIVIEW BOTTOM', box(80, 16)).lines.length, 1);
  assert.deepEqual(fitName('WWWW', box(3, 40)), { size: 12, lines: ['…'], cut: true });
  assert.deepEqual(fitName('', box(80, 40)).lines, ['']);
});
