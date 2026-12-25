// The Palette's manual rows: the headings of the offline manual that hold the query. They are not catalogue rows, so they
// have no pin and no use count, and a typed word never names them as a category. They come after every other line.
import { canOffer } from './manuallink.js';
import { manualMatches } from './manualrules.js';

let reading = false;

// Loads the manual's search data (window.sodeManual, a classic script) at the first query. done runs once, when it came.
export function readManual(done) {
  if (reading || !canOffer()) return;
  reading = true;
  const s = document.createElement('script');
  s.src = new URL('manual/search.js', import.meta.url).href;
  s.addEventListener('load', () => done());
  // The next query asks again.
  s.addEventListener('error', () => {
    reading = false;
    s.remove();
  });
  document.head.append(s);
}

export function manualItems(query) {
  const found = window.sodeManual && canOffer() ? manualMatches(window.sodeManual, query) : [];
  return found.length ? [{ type: 'head', label: 'Manual' }, ...found.map((m) => ({ type: 'manual', ...m }))] : [];
}

// The index of the first manual row when no line above it can be picked with Enter, else -1. A match in the text alone is
// too weak for Enter.
export const manualOnly = (items) => items.findIndex((it) => it.type === 'manual' && it.strong);
