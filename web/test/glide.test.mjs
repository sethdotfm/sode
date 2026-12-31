import test from 'node:test';
import assert from 'node:assert/strict';

// The parts of a page that glide.js uses. frames holds the frame that waits; tick runs it at a time of the test.
let frames = [];
const hands = new Map();
globalThis.document = { hidden: false };
globalThis.requestAnimationFrame = (fn) => frames.push(fn);
globalThis.cancelAnimationFrame = () => (frames = []);
globalThis.window = {
  addEventListener: (ev, fn) => hands.set(ev, fn),
  removeEventListener: (ev, fn) => hands.get(ev) === fn && hands.delete(ev),
};
const { glide, gliding, GLIDE_MS, NEAR } = await import('../glide.js');

const box = () => ({
  scrollLeft: 0,
  scrollTop: 0,
  scrollTo({ left = this.scrollLeft, top = this.scrollTop }) {
    this.scrollLeft = left;
    this.scrollTop = top;
  },
});
const tick = (ms) => {
  const run = frames;
  frames = [];
  for (const fn of run) fn(performance.now() + ms);
};

test('a long way starts near the place and ends on it, and done runs one time', () => {
  const b = box();
  let done = 0;
  glide(b, () => b.scrollTo({ top: 9000 }), { done: () => done++ });
  assert.equal(b.scrollTop, 9000 - NEAR);
  tick(GLIDE_MS / 2);
  assert.ok(b.scrollTop > 9000 - NEAR && b.scrollTop < 9000);
  assert.equal(done, 0);
  tick(GLIDE_MS * 2);
  assert.equal(b.scrollTop, 9000);
  assert.deepEqual([done, gliding(b), hands.size, frames.length], [1, false, 0, 0]);
});

test('a second scroll before the end goes on from where the first one is', (t) => {
  const b = box();
  let now = 5000;
  t.mock.method(performance, 'now', () => now);
  let first = 0;
  glide(b, () => b.scrollTo({ top: 300 }), { done: () => first++ });
  tick(GLIDE_MS / 4);
  const at = b.scrollTop;
  now += GLIDE_MS / 4;
  glide(b, () => b.scrollTo({ top: 600 }));
  assert.deepEqual([b.scrollTop, gliding(b)], [at, true]);
  tick(GLIDE_MS);
  assert.deepEqual([b.scrollTop, first, gliding(b), frames.length], [600, 0, false, 0]);
});

test('the scrolls of a held key go to their place at once', () => {
  const b = box();
  glide(b, () => b.scrollTo({ top: 300 }));
  assert.equal(b.scrollTop, 0);
  glide(b, () => b.scrollTo({ top: 600 }));
  assert.deepEqual([b.scrollTop, gliding(b), frames.length], [600, false, 0]);
});

test('a press stops the scroll where it is', () => {
  const b = box();
  let done = 0;
  glide(b, () => b.scrollTo({ top: 300 }), { done: () => done++ });
  tick(GLIDE_MS / 4);
  const at = b.scrollTop;
  hands.get('pointerdown')();
  tick(GLIDE_MS * 2);
  assert.deepEqual([b.scrollTop, done, gliding(b)], [at, 1, false]);
});

test('a scroll of another part wins', () => {
  const b = box();
  let done = 0;
  glide(b, () => b.scrollTo({ top: 300 }), { done: () => done++ });
  tick(GLIDE_MS / 4);
  b.scrollTop = 5000;
  tick(GLIDE_MS * 2);
  assert.deepEqual([b.scrollTop, done, gliding(b), frames.length], [5000, 1, false, 0]);
});
