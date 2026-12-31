// The marks of a History search on the drawn rows, and the way to the current match. Both layouts use them.
import { guardNext } from './pressguard.js';

// The row that a search went to pulses, as a Grid name does (gridpanelview.js goTo, gridpanel.css data-hit). It starts when
// the scroll ends. seq picks one of two equal animations, so a new hit restarts the pulse on the same row.
const HIT_MS = 1400; // keep in step with HIT_MS in gridpanelview.js
let hit = null; // { key, seq }
let seq = 1;
let hitEnd = 0;
const paintHit = (row, key) => {
  if (hit?.key === key) row.dataset.hit = hit.seq;
  else delete row.dataset.hit;
};
const paintHits = (list) => {
  for (const row of list.querySelectorAll('[data-key]')) paintHit(row, row.dataset.key);
};
function unpulse(list) {
  clearTimeout(hitEnd);
  hit = null;
  paintHits(list);
}
function pulse(list, key) {
  unpulse(list);
  seq = 1 - seq;
  hit = { key, seq };
  paintHits(list);
  hitEnd = setTimeout(() => unpulse(list), HIT_MS);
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

// Goes to the current match when it is out of view or under the search tools. False while it is not drawn. show is the
// scroll that holds the tools in place (historystick.js); keep is the box that it must not scroll away.
export function showFound(list, now, show, keep = null) {
  const row = list.querySelector(`[data-key="${CSS.escape(now.key)}"]`);
  if (!row) return false;
  const r = row.getBoundingClientRect();
  const at = document.elementFromPoint(r.left + r.width / 2, r.top + 1);
  const low = document.elementFromPoint(r.left + r.width / 2, r.bottom - 1);
  if (row.contains(at) && row.contains(low)) {
    pulse(list, now.key);
    return true;
  }
  unpulse(list);
  // The scroll can bring a row's button under the pointer.
  if (show(row, keep, () => pulse(list, now.key))) guardNext();
  return true;
}
