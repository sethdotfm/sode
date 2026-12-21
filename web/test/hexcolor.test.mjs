// The one hex color check (web/hexcolor.js) for Level colors, Role colors and the Cell tab's Color.
import test from 'node:test';
import assert from 'node:assert/strict';
import { isTypedHex, toHex, isHex } from '../hexcolor.js';

test('a box takes #rgb or #rrggbb, with or without the #, and stores #rrggbb in lower case', () => {
  assert.equal(toHex('#3A7BD5'), '#3a7bd5');
  assert.equal(toHex(' 3a7bd5 '), '#3a7bd5');
  assert.equal(toHex('#fC0'), '#ffcc00');
  for (const v of ['', 'blue', '#12345', '#1234567', 'url(x)', null, undefined]) {
    assert.equal(isTypedHex(v), false, String(v));
    assert.equal(toHex(v), '', String(v));
  }
});

test('a stored color is #rrggbb only', () => {
  assert.ok(isHex('#3a7bd5'));
  assert.ok(isHex('#3A7BD5'));
  for (const v of ['3a7bd5', '#abc', 'red', 7, null]) assert.equal(isHex(v), false, String(v));
});
