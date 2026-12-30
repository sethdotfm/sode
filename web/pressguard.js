// The guard against a double press. A press that arms a button, or that removes a row so the next row's Remove comes
// under the pointer, calls guardNext(e). For PRESS_GUARD_MS the next click at that place, or by key, does nothing. A held key does
// nothing until it is up. The time is the kit guard's (GUIDE.md). A click from a script is no press, so it passes.

export const PRESS_GUARD_MS = 400;
const NEAR_PX = 12;

let last = null; // { until, x, y, key, held } of the press
let enterDown = false;

// Whether a press came by key: the detail of its click is 0.
export const byKey = (e = globalThis.event) => e?.detail === 0;

// Pure (node-tested). Whether a click at the time now is a second press of p.
export function blocksPress(p, click, now) {
  if (!p) return false;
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
