import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';
import { centreNudge } from '../hidehistoryrules.js';
import { resolve } from '../prefs.js';

const web = join(dirname(fileURLToPath(import.meta.url)), '..');
const view = { left: 100, right: 1180, top: 200, bottom: 520 };

test('nudges the boxes, not the block, to the viewport centre', () => {
  const box = { left: 120, right: 1000, top: 330, bottom: 370 };
  assert.deepEqual(centreNudge(box, view, 1280, 720), { x: 80, y: 10 });
});

test('never pushes the block past a viewport edge', () => {
  const box = { left: 120, right: 1000, top: 210, bottom: 250 };
  assert.deepEqual(centreNudge(box, view, 1280, 720), { x: 80, y: 130 });
  const low = { left: 120, right: 1000, top: 500, bottom: 520 };
  assert.deepEqual(centreNudge(low, view, 1280, 720), { x: 80, y: -150 });
});

test('never moves the block up over a banner', () => {
  const low = { left: 120, right: 1000, top: 500, bottom: 520 };
  // A banner ends at 160: the block goes up 40 px, not the 150 px it wants.
  assert.deepEqual(centreNudge(low, view, 1280, 720, 160), { x: 80, y: -40 });
  // Already at the floor: no move up at all.
  assert.deepEqual(centreNudge(low, view, 1280, 720, 200), { x: 80, y: 0 });
  // A move down is not limited by the floor.
  const high = { left: 120, right: 1000, top: 210, bottom: 250 };
  assert.deepEqual(centreNudge(high, view, 1280, 720, 160), { x: 80, y: 130 });
});

test('a block taller than the room stays put', () => {
  const tall = { left: 0, right: 1280, top: -50, bottom: 800 };
  assert.deepEqual(centreNudge({ left: 0, right: 1280, top: 300, bottom: 340 }, tall, 1280, 720), { x: 0, y: 0 });
  // The floor is below the block's top and the block reaches past the bottom edge: no room to move.
  assert.deepEqual(centreNudge({ left: 120, right: 1000, top: 500, bottom: 540 }, { ...view, bottom: 730 }, 1280, 720, 300), { x: 80, y: 0 });
});

test('hideHistory resolves this browser, then Me, then Everyone, then off', () => {
  assert.equal(resolve('hideHistory', null, null, null), 'off');
  assert.equal(resolve('hideHistory', null, null, { hideHistory: true }), 'on');
  assert.equal(resolve('hideHistory', null, { hideHistory: 'off' }, { hideHistory: true }), 'off');
  assert.equal(resolve('hideHistory', 'on', { hideHistory: 'off' }, { hideHistory: false }), 'on');
});

test('desktop.css hides only the desktop History under data-sode-hide-history', () => {
  const css = readFileSync(join(web, 'desktop.css'), 'utf8');
  assert.match(css, /:root\[data-layout="desktop"\]\[data-sode-hide-history\]:not\(\[data-sode-pick=""\]\) #patch-view > \.sode__history \{\s*display: none;/);
});

// historyShown() must agree with the CSS, or keyboard mode stays off while History shows.
test('History shows again while a preset picks takes from it', () => {
  const pick = readFileSync(join(web, 'historypick.js'), 'utf8');
  assert.match(pick, /dataset\.sodePick = st\.mode === 'boxes' \? 'boxes' : ''/);
  const hist = readFileSync(join(web, 'desktophistory.js'), 'utf8');
  assert.match(hist, /historyShown = \(\) => !hideHistoryOn\(\) \|\| document\.documentElement\.dataset\.sodePick === ''/);
});
