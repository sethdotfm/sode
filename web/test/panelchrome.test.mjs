import test from 'node:test';
import assert from 'node:assert/strict';
import { headHidden, fullscreenWords, withKiosk } from '../panelchromerules.js';

test('the Kiosk button adds its flag to the address and keeps the rest', () => {
  assert.equal(withKiosk(''), '#kiosk=1');
  assert.equal(withKiosk('#'), '#kiosk=1');
  assert.equal(withKiosk('#key=abc'), '#key=abc&kiosk=1');
  assert.equal(withKiosk('#kiosk=1&x=2'), '#kiosk=1&x=2');
  assert.equal(withKiosk('#kiosk=0'), '#kiosk=0&kiosk=1');
});

test('the header hides for a kiosk or a panel without a title bar', () => {
  assert.equal(headHidden(false, true), false);
  assert.equal(headHidden(true, true), true);
  assert.equal(headHidden(false, false), true);
});

test('the buttons name what the next press does', () => {
  assert.deepEqual(fullscreenWords(false), { icon: 'maximize', label: 'Full screen' });
  assert.deepEqual(fullscreenWords(true), { icon: 'minimize', label: 'Leave full screen' });
});
