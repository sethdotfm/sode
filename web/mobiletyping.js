// The phone view while a composer field has the focus. Presets and the header's buttons hide (owner's exception to "Buttons
// stay in place", AGENTS.md). No press can meet what comes back in their place.
import { guardNext } from './pressguard.js';

// The kit's control height is 44 px or more on a touch control. A rem grows with Scale, so a lower Density holds that size
// at a large Scale. The composer then leaves room for the matches over the keyboard.
const DENSITY = { composer: { 130: 2, 150: 1 }, page: { 130: 1, 150: 1 }, chip: { 130: 1, 150: 1 } };
const TOUCH = { composer: 3, page: 0, chip: 1 }; // 0: the Density of the page

// Under this height the keyboard is up on a small phone: two rows of narrow level picks, low match rows.
const SHORT_PX = 460;
// Under this one a second row of picks has no room beside controls of a large Scale.
const TIGHT_PX = 350;

// A keyboard closes some time after the press that ends the typing.
const RETURN_MS = 700;

// A press with no click by then (a scroll, a tap beside each control) is over.
const CLICK_MS = 80;

// The guard needs a click. A tap beside each control has only its pointerup on iOS.
const point = (e) => ({ isTrusted: e.isTrusted, detail: 1, clientX: e.clientX, clientY: e.clientY, at: performance.now() });
let press = null; // the last one whose click is over
let up = null; // the last pointerup
let down = false;

// Nothing under the last press takes a second one, as the layout under it changes now.
export function guardPress(p = press) {
  if (p && performance.now() - p.at < RETURN_MS) guardNext(p);
}

// modes: [class of the view, whether the focus asks for it, what to do on a change]. Each one hides controls while a
// field has the focus.
export function phoneTyping(view, modes) {
  function sync() {
    // The layout waits for the end of a press, so its click goes to the control that the person aimed at.
    if (down) return;
    for (const [cls, wants, onChange] of modes) {
      const on = wants(document.activeElement);
      if (view.classList.contains(cls) === on) continue;
      view.classList.toggle(cls, on);
      onChange?.();
      if (!on) guardPress(up);
    }
  }
  // The click of a press comes after its pointerup, and the layout and the guard must wait for it.
  let end = 0;
  const release = (p) => {
    if (p) press = p;
    down = false;
    sync();
  };
  const releaseIn = (ms, p) => {
    clearTimeout(end);
    end = setTimeout(release, ms, p);
  };
  const start = (e) => {
    if (!e.isTrusted) return;
    clearTimeout(end);
    down = true;
  };
  document.addEventListener('pointerdown', start, true);
  document.addEventListener('pointerup', (e) => releaseIn(CLICK_MS, (up = point(e))), true);
  document.addEventListener('pointercancel', () => releaseIn(0), true);
  document.addEventListener('click', (e) => e.detail && releaseIn(0, point(e)), true);
  view.addEventListener('focusin', sync);
  view.addEventListener('focusout', () => setTimeout(sync, 0));

  const root = document.documentElement;
  const sized = () => {
    for (const n of view.querySelectorAll('[data-m-touch]')) {
      const d = DENSITY[n.dataset.mTouch][root.dataset.scale] || TOUCH[n.dataset.mTouch];
      if (d) n.dataset.density = d;
      else delete n.dataset.density;
    }
  };
  new MutationObserver(sized).observe(root, { attributes: true, attributeFilter: ['data-scale'] });
  sized();
  new ResizeObserver(() => {
    const h = view.clientHeight;
    if (h > 0 && h < SHORT_PX) view.dataset.short = h < TIGHT_PX ? 'tight' : '';
    else delete view.dataset.short;
  }).observe(view);
}
