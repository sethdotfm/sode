// The marks of a History search on the drawn rows, and the scroll to the current match. Both layouts use them.
import { searchActive } from './history.js';
import { guardNext } from './pressguard.js';

const CALM = matchMedia('(prefers-reduced-motion: reduce)');

// The row that a search went to pulses, as a Grid name does (gridpanelview.js goTo, gridpanel.css data-hit). It starts when
// the scroll ends. seq picks one of two equal animations, so a new hit restarts the pulse on the same row.
const HIT_MS = 1400; // keep in step with HIT_MS in gridpanelview.js
const SCROLL_MAX_MS = 1000; // no scrollend comes for a move under a pixel, or on a browser without the event
let hit = null; // { key, seq }
let seq = 1;
let hitEnd = null; // { timer, start } of the scroll or pulse in progress
const paintHit = (row, key) => {
  if (hit?.key === key) row.dataset.hit = hit.seq;
  else delete row.dataset.hit;
};
const paintHits = (list) => {
  for (const row of list.querySelectorAll('[data-key]')) paintHit(row, row.dataset.key);
};
function pulse(list, key, scrolls) {
  if (hitEnd) {
    clearTimeout(hitEnd.timer);
    document.removeEventListener('scrollend', hitEnd.start, true);
  }
  hit = null;
  paintHits(list);
  const start = () => {
    document.removeEventListener('scrollend', start, true);
    clearTimeout(hitEnd.timer);
    seq = 1 - seq;
    hit = { key, seq };
    paintHits(list);
    hitEnd.timer = setTimeout(() => {
      hit = hitEnd = null;
      paintHits(list);
    }, HIT_MS);
  };
  hitEnd = { timer: 0, start };
  if (!scrolls) return start();
  hitEnd.timer = setTimeout(start, SCROLL_MAX_MS);
  // Capture, since the phone scrolls its thread and not the page.
  document.addEventListener('scrollend', start, true);
}

// now: findNow() of historyfinder.js. mark(row, on, current) draws the layout's own mark.
export function paintFound(list, now, mark) {
  for (const row of list.querySelectorAll('[data-key]')) {
    const current = row.dataset.key === now.key;
    mark(row, now.keys.has(row.dataset.key), current);
    if (current) row.setAttribute('aria-current', 'true');
    else row.removeAttribute('aria-current');
    paintHit(row, row.dataset.key);
  }
}

// Scrolls to the current match when it is out of view or under the search tools. False while it is not drawn.
// keep: a box that must stay in view. The phone's boxes are in the list's scroller, so a letter typed in one could scroll
// that box away.
export function showFound(list, now, keep = null) {
  const row = list.querySelector(`[data-key="${CSS.escape(now.key)}"]`);
  if (!row) return false;
  const r = row.getBoundingClientRect();
  const at = document.elementFromPoint(r.left + r.width / 2, r.top + 1);
  const low = document.elementFromPoint(r.left + r.width / 2, r.bottom - 1);
  if (row.contains(at) && row.contains(low)) {
    pulse(list, now.key, false);
    return true;
  }
  if (keep) {
    const box = keep.getBoundingClientRect();
    const by = row.getBoundingClientRect().bottom - keep.closest('.sode-m__thread').getBoundingClientRect().bottom;
    const room = box.top - keep.closest('.sode-m__recent').querySelector('[data-stick]').getBoundingClientRect().bottom;
    if (by > room) return true;
  }
  // The scroll can bring a row's button under the pointer that pressed a step.
  guardNext();
  pulse(list, now.key, true);
  row.scrollIntoView({ block: keep ? 'nearest' : 'center', inline: 'nearest', behavior: CALM.matches ? 'auto' : 'smooth' });
  return true;
}

// While a search runs its tools stay at the top of the window, so a step can be pressed again after the scroll. They have
// the kit panel's fill only while something that comes after them is under them.
const FILL = ['bl-panel', 'bl-panel--flush'];
export function stickTools(tools) {
  const paint = () => {
    const on = searchActive();
    tools.toggleAttribute('data-stick', on);
    const { bottom } = tools.getBoundingClientRect();
    const after = [...tools.parentElement.children].slice([...tools.parentElement.children].indexOf(tools) + 1);
    const moved = on && after.some((n) => n.getClientRects().length && n.getBoundingClientRect().top < bottom - 1);
    for (const c of FILL) tools.classList.toggle(c, moved);
  };
  // Capture, since the phone scrolls its thread and not the page.
  document.addEventListener('scroll', () => tools.hasAttribute('data-stick') && paint(), { capture: true, passive: true });
  return paint;
}
