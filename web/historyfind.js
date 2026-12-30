// Find in the History search boxes. Pure rules over the rows of histRows (history.js); historyfinder.js keeps the state.
// A match is a row: a Group or a stacked row is one match, however many of its entries fit.

// A step goes no further down than this, since each row down to the match is drawn.
export const FIND_ROWS = 1000;

const entriesOf = (row) => (row.f ? [...row.f.entries, ...(row.f.followers || [])] : [row.e, ...(row.e.chain || [])]);
export const rowIds = (row) => entriesOf(row).map((e) => e.id);
export const rowKey = (row) => (row.f ? `f${row.f.group}` : `e${row.e.id}`);

// The indexes of the rows that match.
export const findPlaces = (rows, hit) => rows.flatMap((r, i) => (hit(r) ? [i] : []));

// The index in places of the current match. at is the id of an entry in it, not its row's key: a new take can stack on
// the row, which changes the key. A match that went gives the first one, -1 for none.
export function currentPlace(rows, places, at) {
  const i = at == null ? -1 : places.findIndex((p) => rowIds(rows[p]).includes(at));
  return i >= 0 ? i : places.length ? 0 : -1;
}

// n: the matches; i: the current one; more: History has older rows that are not loaded. The answer is the index to go
// to, 'older' for a search of older rows first, or -1. Both ends wrap.
export function stepPlace({ n, i, dir, more }) {
  if (dir > 0 && i >= n - 1 && more) return 'older';
  return n ? (i + dir + n) % n : -1;
}

export function countText({ n, i, more, busy }) {
  if (busy) return 'Searching…';
  const loaded = more ? ' loaded' : '';
  return n ? `${i + 1} of ${n}${loaded}` : `No match${loaded}`;
}
