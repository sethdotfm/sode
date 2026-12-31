// The guard against a double press. A press that arms a button, or that removes a row so the next row's Remove comes
// under the pointer, calls guardNext(e). For PRESS_GUARD_MS the next click at that place, or by key, does nothing. The time
// is the kit guard's (GUIDE.md). A click from a script is no press, so it passes. A held Enter is one press everywhere.
import { typing } from './gridchords.js';

export const PRESS_GUARD_MS = 400;
const NEAR_PX = 12;

let last = null; // { until, x, y, key } of the press, or { until, all }

// Whether a press came by key: the detail of its click is 0.
export const byKey = (e = globalThis.event) => e?.detail === 0;

// Pure (node-tested). Whether a click at the time now is a second press of p.
export function blocksPress(p, click, now) {
  if (!p || now >= p.until) return false;
  if (p.all) return true;
  return p.key ? byKey(click) : !byKey(click) && Math.hypot(click.x - p.x, click.y - p.y) <= NEAR_PX;
}

// Pure (node-tested). A held Enter clicks a button again and again, and a button clicks on the release of Space only.
// In a field, a held Enter goes on: it adds lines, and steps through matches.
export const heldEnter = (e) => e.key === 'Enter' && !!e.repeat && !typing(e.target);

// e: the press, by default the event that runs now.
export function guardNext(e = globalThis.event) {
  if (e?.isTrusted) last = { until: performance.now() + PRESS_GUARD_MS, x: e.clientX, y: e.clientY, key: byKey(e) };
}

// What is under each pointer changed with no press (panellive.js), so no press counts for the same time.
export function guardAll() {
  last = { until: performance.now() + PRESS_GUARD_MS, all: true };
}
// For the keys that a page handles itself: they make no click.
export const guardsAll = () => !!last?.all && performance.now() < last.until;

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
  // On the window, so it comes before the page's own key handlers, as for a held Esc (dialogkeys.js).
  document.defaultView?.addEventListener(
    'keydown',
    (e) => {
      if (!heldEnter(e)) return;
      e.preventDefault();
      e.stopImmediatePropagation();
    },
    true,
  );
}

// The pad sends a PIN at its last digit, and many people press Enter after it. That Enter is not for the page, where it
// could open a Confirm of a route in the boxes. The first other key, press or
// input ends the wait.
const PIN_ENTER_MS = 1000;
let pinUntil = 0;
export const dropPinEnter = () => (pinUntil = performance.now() + PIN_ENTER_MS);
globalThis.document?.defaultView?.addEventListener(
  'keydown',
  (e) => {
    if (!pinUntil) return;
    const drop = e.key === 'Enter' && performance.now() < pinUntil;
    pinUntil = 0;
    if (!drop) return;
    e.preventDefault();
    e.stopImmediatePropagation();
  },
  true,
);
for (const t of ['pointerdown', 'click', 'input']) globalThis.document?.addEventListener(t, () => (pinUntil = 0), true);
