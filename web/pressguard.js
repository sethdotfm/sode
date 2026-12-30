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

if (globalThis.document) {
  document.addEventListener(
    'click',
    (e) => {
      if (!e.isTrusted || !blocksPress(last, { detail: e.detail, x: e.clientX, y: e.clientY }, performance.now())) return;
      e.preventDefault();
      e.stopImmediatePropagation();
    },
    true,
  );
  // Space clicks as it goes up, so a new press of Space comes after this.
  document.addEventListener('keyup', () => last && (last.held = false), true);
}
