// The guard against a double press. A press that arms a button, or that removes a row so the next row's Remove comes
// under the pointer, calls guardNext(e). For PRESS_GUARD_MS the next click at that place, or by key, does nothing. A held key does
// nothing until it is up. The time is the kit guard's (GUIDE.md). A click from a script is no press, so it passes.

export const PRESS_GUARD_MS = 400;
const NEAR_PX = 12;

let last = null; // { until, x, y, key } of the press, or { until, all }

// Pure (node-tested). Whether a click at the time now is a second press of p. The detail of a click by key is 0.
export function blocksPress(p, click, now) {
  if (!p) return false;
  if (p.all) return now < p.until;
  if (p.key) return click.detail === 0 && (p.held || now < p.until);
  return now < p.until && click.detail !== 0 && Math.hypot(click.x - p.x, click.y - p.y) <= NEAR_PX;
}

// e: the press, by default the event that runs now.
export function guardNext(e = globalThis.event) {
  if (!e?.isTrusted) return;
  const key = e.detail === 0;
  last = { until: performance.now() + PRESS_GUARD_MS, x: e.clientX, y: e.clientY, key, held: key };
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
  // Space clicks as it goes up, so a new press of Space comes after this. For Enter after Space, only its own keydown does.
  document.addEventListener('keydown', (e) => !e.repeat && last && (last.held = false), true);
  document.addEventListener('keyup', () => last && (last.held = false), true);
}
