import test from 'node:test';
import assert from 'node:assert/strict';
import { aimTriangle, inTriangle, aiming } from '../menuaimrules.js';

// A flyout to the right of the menu, from y 100 to 400; the item ends at x 200.
const right = { left: 200, right: 500, top: 100, bottom: 400 };
const left = { left: -300, right: 0, top: 100, bottom: 400 };

test('the triangle runs from behind the apex to the near edge of the flyout', () => {
  assert.deepEqual(aimTriangle({ x: 150, y: 120 }, right), [
    { x: 146, y: 120 },
    { x: 200, y: 100 },
    { x: 200, y: 400 },
  ]);
  assert.deepEqual(aimTriangle({ x: 50, y: 120 }, left), [
    { x: 54, y: 120 },
    { x: 0, y: 100 },
    { x: 0, y: 400 },
  ]);
});

test('a diagonal move down toward a flyout on the right is aiming', () => {
  assert.equal(aiming({ x: 150, y: 120 }, { x: 170, y: 160 }, right), true);
  assert.equal(aiming({ x: 150, y: 120 }, { x: 199, y: 390 }, right), true);
});

test('a move straight down or away from the flyout is not aiming', () => {
  assert.equal(aiming({ x: 100, y: 120 }, { x: 100, y: 160 }, right), false);
  assert.equal(aiming({ x: 150, y: 120 }, { x: 120, y: 140 }, right), false);
  assert.equal(aiming({ x: 150, y: 120 }, { x: 170, y: 60 }, right), false);
});

test('a flyout on the left aims the other way', () => {
  assert.equal(aiming({ x: 50, y: 120 }, { x: 30, y: 170 }, left), true);
  assert.equal(aiming({ x: 50, y: 120 }, { x: 80, y: 170 }, left), false);
});

test('a point on an edge or a corner is inside', () => {
  const t = [
    { x: 0, y: 0 },
    { x: 10, y: 0 },
    { x: 0, y: 10 },
  ];
  assert.equal(inTriangle({ x: 5, y: 0 }, t), true);
  assert.equal(inTriangle({ x: 10, y: 0 }, t), true);
  assert.equal(inTriangle({ x: 6, y: 6 }, t), false);
});
