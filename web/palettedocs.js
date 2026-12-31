// The Palette's Docs rows: the headings of the offline Docs that hold the query. They are not catalogue rows, so they
// have no pin and no use count, and a typed word never names them as a category. They come after every other line.
import { canOffer } from './docslink.js';
import { docsMatches } from './docsrules.js';

let reading = false;

// Loads the Docs' search data (window.sodeDocs, a classic script) at the first query. done runs once, when it came.
export function readDocs(done) {
  if (reading || !canOffer()) return;
  reading = true;
  const s = document.createElement('script');
  s.src = new URL('docs/search.js', import.meta.url).href;
  s.addEventListener('load', () => done());
  // The next query asks again.
  s.addEventListener('error', () => {
    reading = false;
    s.remove();
  });
  document.head.append(s);
}

export function docsItems(query) {
  const found = window.sodeDocs && canOffer() ? docsMatches(window.sodeDocs, query) : [];
  return found.length ? [{ type: 'head', label: 'Docs' }, ...found.map((m) => ({ type: 'docs', ...m }))] : [];
}

// The index of the first Docs row when no line above it can be picked with Enter, else -1. A match in the text alone is
// too weak for Enter.
export const docsOnly = (items) => items.findIndex((it) => it.type === 'docs' && it.strong);
