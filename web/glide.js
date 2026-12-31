// The one scroll to a place (docs/agents/web-layout.md, Motion). Not the browser's own smooth scroll: that takes longer for
// a longer way (1.4 s down Settings), and a second scroll does not end it.
const CALM = globalThis.matchMedia?.('(prefers-reduced-motion: reduce)') ?? { matches: false }; // (no matchMedia in the Node tests)
export const GLIDE_MS = 240;
// px: a longer way starts this near the place, so the direction still shows.
export const NEAR = 480;
const running = new Map(); // scroller to its stop

export const gliding = (scroller) => running.has(scroller);

// place() scrolls to the place in one step. done() runs one time, when the scroll is there or a person stops it. A scroll
// that comes before the last one ended goes to its place at once, so a key that repeats waits for nothing.
export function glide(scroller, place, { now = false, done = () => {} } = {}) {
  const busy = running.get(scroller);
  busy?.();
  const at = () => ({ left: scroller.scrollLeft, top: scroller.scrollTop });
  const put = (left, top) => scroller.scrollTo({ left, top, behavior: 'instant' });
  const from = at();
  place();
  const to = at();
  const dx = to.left - from.left;
  const dy = to.top - from.top;
  const far = Math.hypot(dx, dy);
  if (now || busy || CALM.matches || document.hidden || far < 1) return done();
  const part = Math.min(1, NEAR / far);
  let last = to;
  const step = (left) => {
    put(to.left - dx * part * left, to.top - dy * part * left);
    last = at();
  };
  step(1);
  let frame = 0;
  const HANDS = ['wheel', 'touchstart', 'pointerdown'];
  const stop = () => {
    cancelAnimationFrame(frame);
    running.delete(scroller);
    for (const ev of HANDS) window.removeEventListener(ev, byHand, true);
  };
  // Under a press, a control holds still.
  const byHand = () => {
    stop();
    done();
  };
  for (const ev of HANDS) window.addEventListener(ev, byHand, { capture: true, passive: true });
  running.set(scroller, stop);
  const t0 = performance.now();
  const tick = (t) => {
    // Another part scrolled (a cursor key, a search that was cleared): that one wins.
    const is = at();
    if (Math.hypot(is.left - last.left, is.top - last.top) > 1) return byHand();
    const k = Math.min(1, Math.max(0, t - t0) / GLIDE_MS);
    step((1 - k) ** 3);
    if (k < 1) return void (frame = requestAnimationFrame(tick));
    stop();
    done();
  };
  frame = requestAnimationFrame(tick);
}

// The page's own scroll to node.
export const glideTo = (node, block, opts) => glide(document.scrollingElement, () => node.scrollIntoView({ behavior: 'instant', block }), opts);
