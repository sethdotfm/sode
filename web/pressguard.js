// The guard against a double press. A press that arms a button, or that removes a row so the next row's Remove comes
// under the pointer, calls guardNext(e). For PRESS_GUARD_MS the next click at that place, or by key, does nothing. A held key does
// nothing until it is up. The time is the kit guard's (GUIDE.md). A click from a script is no press, so it passes.

export const PRESS_GUARD_MS = 400;
const NEAR_PX = 12;

let last = null; // { until, x, y, key, held } of the press, or { until, all }
let enterDown = false;

// Whether a press came by key: the detail of its click is 0.
export const byKey = (e = globalThis.event) => e?.detail === 0;

// Pure (node-tested). Whether a click at the time now is a second press of p.
export function blocksPress(p, click, now) {
  if (!p) return false;
  if (p.all) return now < p.until;
  if (p.key) return byKey(click) && (p.held || now < p.until);
  return now < p.until && !byKey(click) && Math.hypot(click.x - p.x, click.y - p.y) <= NEAR_PX;
}

// Pure (node-tested). The guard that a press arms. Only a click by Enter comes while its key is down. Space clicks after
// its own keyup, so no release would end a hold of it.
export const pressOf = (e, now, enterDown) => {
  const key = byKey(e);
  return { until: now + PRESS_GUARD_MS, x: e.clientX, y: e.clientY, key, held: key && enterDown };
};

// Pure (node-tested). p after a key event. Only Enter ends its own hold. A new press of it means that its release was lost.
export const afterKey = (p, e) => (p?.held && e.key === 'Enter' && !e.repeat ? { ...p, held: false } : p);

// e: the press, by default the event that runs now.
export function guardNext(e = globalThis.event) {
  if (e?.isTrusted) last = pressOf(e, performance.now(), enterDown);
}

// What is under each pointer changed with no press (panellive.js), so no press counts for the same time.
export function guardAll() {
  last = { until: performance.now() + PRESS_GUARD_MS, all: true };
}

// A redraw between the down and the up of a press loses the click, or puts another control under the pointer. So a change
// that no press made waits while pressing() is true. afterPress(f) runs f at once, or when the press ends.
const CLICK_MS = 80; // the click comes after its pointerup
const PRESS_MS = 5000; // a pointerup outside the window does not come
let pressed = 0;
let waiting = [];
function lift() {
  clearTimeout(pressed);
  pressed = 0;
  const todo = waiting;
  waiting = [];
  for (const f of todo) f();
}
function hold(ms) {
  clearTimeout(pressed);
  pressed = setTimeout(lift, ms);
}
export const pressing = () => !!pressed;
export const afterPress = (f) => (pressed ? waiting.push(f) : f());

if (globalThis.document) {
  document.addEventListener('pointerdown', () => hold(PRESS_MS), true);
  for (const t of ['pointerup', 'pointercancel']) document.addEventListener(t, () => pressed && hold(CLICK_MS), true);
  document.addEventListener(
    'click',
    (e) => {
      if (!e.isTrusted || !blocksPress(last, { detail: e.detail, x: e.clientX, y: e.clientY }, performance.now())) return;
      e.preventDefault();
      e.stopImmediatePropagation();
    },
    true,
  );
  for (const type of ['keydown', 'keyup'])
    document.addEventListener(
      type,
      (e) => {
        if (e.key === 'Enter') enterDown = type === 'keydown';
        last = afterKey(last, e);
      },
      true,
    );
  // Its release goes to the window that has the focus then.
  document.defaultView?.addEventListener('blur', () => {
    enterDown = false;
    if (last) last = { ...last, held: false };
  });
}
