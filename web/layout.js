// Auto on narrow touch screens, per-browser override, else the global default. Keep in step with prepaint.js, which applies the same rule before first paint.

import { on } from './core.js';
import { pref } from './device.js';

const root = document.documentElement;
const narrowTouch = matchMedia('(max-width: 700px) and (pointer: coarse)');
const listeners = [];

const layoutPref = () => pref('layout');

export const layout = () => root.dataset.layout;
// Returns a function that removes fn.
export const onLayout = (fn) => {
  listeners.push(fn);
  return () => {
    const i = listeners.indexOf(fn);
    if (i >= 0) listeners.splice(i, 1);
  };
};

// On a phone the keyboard makes box lower after the focus came, so the field with the focus can go out of view.
export function keepFocusInView(box) {
  if (typeof ResizeObserver === 'undefined') return;
  new ResizeObserver(() => {
    const at = document.activeElement;
    if (layout() === 'phone' && at?.matches('input') && box.contains(at)) at.scrollIntoView({ block: 'center' });
  }).observe(box);
}

function applyLayout() {
  const p = layoutPref();
  const next = p === 'auto' ? (narrowTouch.matches ? 'phone' : 'desktop') : p;
  if (root.dataset.layout === next) return;
  root.dataset.layout = next;
  if (next === 'phone') root.dataset.blLayout = 'phone';
  else delete root.dataset.blLayout;
  for (const fn of listeners) fn(next);
}

narrowTouch.addEventListener('change', applyLayout);
on('prefs', applyLayout);
applyLayout();
