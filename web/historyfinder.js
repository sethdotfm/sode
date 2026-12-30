// The current match of the History search, one for both layouts. The rules are in historyfind.js. It emits
// 'find' (go, draw, typed). go: the list must go to the current match. draw: the rows are not drawn for this search yet.
// typed: the search box brought it here, not a step.
import { S, on, emit } from './core.js';
import { histRows, searchActive, searchMode, narrowed, rowFound, requestHistory, SEARCH_PAGE } from './history.js';
import { FIND_ROWS, findPlaces, currentPlace, stepPlace, rowIds, rowKey } from './historyfind.js';

// The pages that one press reads at most.
const FIND_PAGES = 10;

let at = null; // the id of an entry in the current match
let seek = null; // { pages, typed } while a step or a typed search reads older pages
let memo = { rows: null, places: [], keys: new Set() };

const NONE = { n: 0, i: -1, more: false, busy: false, key: null, row: -1, keys: new Set() };

// The rows that Find marks, by key: each match, and in a Group its entries that fit.
const marksOf = (rows, places) =>
  new Set(places.flatMap((p) => [rowKey(rows[p]), ...(rows[p].f ? rows[p].f.shown.filter((e) => rowFound({ e })).map((e) => `e${e.id}`) : [])]));

// n matches, i the current one, its row's index and key. keys are the rows to mark: none in Filter, which shows only
// matches. more: older rows are not loaded.
export function findNow() {
  if (!searchActive()) return NONE;
  const rows = histRows(S.hist);
  if (rows !== memo.rows) {
    const all = narrowed();
    const places = all ? rows.map((_, i) => i) : findPlaces(rows, rowFound);
    memo = { rows, places, keys: all ? NONE.keys : marksOf(rows, places) };
  }
  const { places, keys } = memo;
  const i = currentPlace(rows, places, at);
  const row = i < 0 ? -1 : places[i];
  // Kept from here on, so a new take at the top does not become the current match.
  if (row >= 0 && !rowIds(rows[row]).includes(at)) at = rowIds(rows[row])[0];
  return { n: places.length, i, more: S.histMore, busy: !!seek || (S.histLoading && !places.length), key: row < 0 ? null : rowKey(rows[row]), row, keys };
}

function goTo(i, typed = false) {
  at = rowIds(memo.rows[memo.places[i]])[0];
  emit('find', true, false, typed);
}

// One more page, or the end of the search: History has no more, or the limit.
function pull() {
  if (S.histLoading) return;
  if (memo.rows.length < FIND_ROWS && seek.pages < FIND_PAGES && requestHistory(SEARCH_PAGE)) seek.pages++;
  else seek = null;
}
function older(typed = false) {
  seek = { pages: 0, typed };
  pull();
  emit('find');
}

export function stepFind(dir) {
  if (!searchActive() || seek) return;
  const { i, more } = findNow();
  const n = memo.places.filter((p) => p < FIND_ROWS).length;
  const to = stepPlace({ n, i, dir, more: more && memo.rows.length < FIND_ROWS });
  if (to === 'older') older();
  else if (to >= 0) goTo(to);
}

const stop = () => {
  seek = null;
};
on('hello', stop);
on('historyCleared', () => {
  at = null;
  stop();
});
// typed: a new search. A change of the mode keeps the current match.
on('search', (typed) => {
  stop();
  if (typed) at = null;
  const { n, more } = findNow();
  if (searchMode() !== 'find' || !searchActive()) return emit('find');
  // Filter's own list reads older pages until it is full (historyPager); Find's list is full from the start.
  if (!n && more) older(true);
  else emit('find', true, true, true);
});
on('history', () => {
  if (!searchActive()) return;
  const had = at;
  const { n, i } = findNow();
  if (!seek) return emit('find');
  const next = had == null ? 0 : i + 1;
  if (next < n) {
    const { typed } = seek;
    stop();
    return goTo(next, typed);
  }
  pull();
  emit('find');
});
