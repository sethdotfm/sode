// The phone view while a composer field has the focus: Presets and the header's buttons hide (owner's exception to "Buttons
// stay in place", AGENTS.md), so no press can meet what comes back in their place.
import { guardNext } from './pressguard.js';

// The kit's control height is 44 px or more on a touch control. A rem grows with Scale, so a lower Density holds that size
// at a large Scale, and the composer leaves room for the matches over the keyboard.
const DENSITY = { composer: { 130: 2, 150: 1 }, status: { 130: 1, 150: 1 } };
const TOUCH = { composer: 3, status: 0 }; // 0: the Density of the page

// Under this height the keyboard is up on a small phone: two rows of narrow level picks, low match rows.
const SHORT_PX = 460;

// A keyboard closes some time after the press that ends the typing.
const RETURN_MS = 700;

// The guard needs a click. A tap beside each control has only its pointerup on iOS.
const point = (e) => ({ isTrusted: e.isTrusted, detail: 1, clientX: e.clientX, clientY: e.clientY, at: performance.now() });
let press = null; // the last one whose click is over
let up = null; // the last pointerup
let down = false;

// Nothing under the last press takes a second one, as the layout under it changes now.
export function guardPress(p = press) {
  if (p && performance.now() - p.at < RETURN_MS) guardNext(p);
}

export function phoneTyping({ view, fields, onChange }) {
  const typing = () => fields.includes(document.activeElement);
  function sync() {
    // The layout waits for the end of a press, so its click goes to the control that the person aimed at.
    if (down || view.classList.contains('sode-m--typing') === typing()) return;
    view.classList.toggle('sode-m--typing', typing());
    onChange();
    if (!typing()) guardPress(up);
  }
  document.addEventListener('pointerdown', () => (down = true), true);
  for (const ev of ['pointerup', 'pointercancel'])
    document.addEventListener(
      ev,
      (e) => {
        if (ev === 'pointerup') {
          const p = (up = point(e));
          // The click of this press comes after its pointerup, and the guard must not stop it.
          setTimeout(() => (press = p), 60);
        }
        setTimeout(() => {
          down = false;
          sync();
        }, 0);
      },
      true,
    );
  document.addEventListener('click', (e) => e.detail && (press = point(e)), true);
  for (const f of fields) {
    f.addEventListener('focus', sync);
    f.addEventListener('blur', () => setTimeout(sync, 0));
  }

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
  new ResizeObserver(() => view.toggleAttribute('data-short', view.clientHeight > 0 && view.clientHeight < SHORT_PX)).observe(view);
}
