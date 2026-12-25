// An open Confirm shows the router's state of now. When what it shows changes, it draws its body again, with a new letter
// and a new lockout. So it never sends something other than what it shows. A change that it does not show does nothing:
// on a busy router the lockout would never end. keyconfirm.js, mobileconfirm.js and tieconfirm.js use this.
import { on } from './core.js';

// onRouterChange calls fn one time in a frame after names, tally, Protects (they come as tally too), Rights or a hello.
// A Confirm also looks at the press, since a change can come between two frames.
export function onRouterChange(fn) {
  let frame = 0;
  const later = () => {
    frame ||= requestAnimationFrame(() => {
      frame = 0;
      fn();
    });
  };
  for (const ev of ['names', 'tally', 'myRights', 'hello']) on(ev, later);
}

// The lock of a Confirm that Rights stop now: its Take stays off until they change again.
export const NO_TAKE = { ready: () => false, cancel() {} };

// What the nodes show, to compare two draws. Take it before the nodes are in the page, where a big scroll bar marks them.
export const drawnAs = (nodes) => nodes.map((n) => n.outerHTML ?? String(n)).join('\n');

// pinFoot keeps the lower edge and the width of a dialog, so a longer or shorter body moves no button (base.css
// data-pinned). offsetTop does not see an entry animation, but it is a whole pixel. The middle of the box has the part of
// a pixel, since a scale does not move it.
export function pinFoot(dialog) {
  if (dialog.hasAttribute('data-pinned')) return;
  const whole = dialog.offsetParent.clientHeight - dialog.offsetTop - dialog.offsetHeight;
  const box = dialog.getBoundingClientRect();
  const exact = dialog.offsetParent.getBoundingClientRect().bottom - (box.top + box.bottom + parseFloat(getComputedStyle(dialog).height)) / 2;
  const below = Math.abs(exact - whole) < 1 ? exact : whole;
  dialog.style.setProperty('--sode-pin', `${below}px`);
  dialog.style.setProperty('--sode-pin-w', getComputedStyle(dialog).width);
  dialog.setAttribute('data-pinned', '');
}
export const unpin = (dialog) => dialog.removeAttribute('data-pinned');

// redrawBody runs draw, which replaces what body holds, and keeps the scroll places and the focus in it. False when the
// focus was in a part that is gone.
export function redrawBody(body, draw) {
  const parts = ['.sode__plan-extra input', '.sode-preview__scroll'];
  const held = body.contains(document.activeElement);
  const at = held && parts.find((s) => document.activeElement.matches(s));
  const top = body.scrollTop;
  const table = body.querySelector(parts[1])?.scrollTop;
  draw();
  body.scrollTop = top;
  const scroll = body.querySelector(parts[1]);
  if (scroll && table) scroll.scrollTop = table;
  const next = at ? body.querySelector(at) : null;
  next?.focus({ preventScroll: true });
  return !held || !!next;
}
