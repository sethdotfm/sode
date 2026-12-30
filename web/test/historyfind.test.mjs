// Find in the History search boxes: which rows match, which one is current and where a step goes.
import test from 'node:test';
import assert from 'node:assert/strict';

const node = () => new Proxy(function () {}, { get: (t, k) => (k === Symbol.toPrimitive ? () => '' : node()), apply: () => node(), set: () => true });
globalThis.document = node();
const store = new Map();
globalThis.localStorage = { getItem: (k) => store.get(k) ?? null, setItem: (k, v) => store.set(k, String(v)), removeItem: (k) => store.delete(k) };

const T = (s) => new Date(Date.UTC(2026, 9, 23, 14, 0, s)).toISOString();
const take = (id, src, dst, o = {}) => ({
  id,
  src,
  srcName: `CAM ${src}`,
  dst,
  dstName: `MON ${dst}`,
  levels: [1],
  prev: [],
  ok: true,
  time: T(id * 60),
  ...o,
});

const setup = async () => {
  const m = await import('./all.mjs');
  m.S.cfg = { filterSets: [] };
  Object.assign(m.routerData(''), { off: 0, srcBy: new Map(), dstBy: new Map() });
  m.setFilter(m.FILTER_DEFAULT);
  m.setSearch({ src: '', dst: '' });
  if (m.searchMode() !== 'filter') m.switchSearchMode();
  return m;
};
const key = (r) => (r.f ? r.f.group : r.e.id);

test('the mode starts as Filter and lasts through a new search', async () => {
  const { searchMode, switchSearchMode, setSearch } = await setup();
  assert.equal(searchMode(), 'filter');
  switchSearchMode();
  setSearch({ src: '"CAM 1"', dst: '' });
  setSearch({ src: '', dst: '' });
  assert.equal(searchMode(), 'find');
});

test('Find keeps each row, and with both boxes a match fits both', async () => {
  const { histRows, setSearch, switchSearchMode, rowFound } = await setup();
  const hist = [take(4, 1, 7), take(3, 2, 7), take(2, 1, 8), take(1, 2, 8)];
  setSearch({ src: '"CAM 1"', dst: '' });
  assert.deepEqual(histRows(hist).map(key), [4, 2]);
  switchSearchMode();
  assert.deepEqual(histRows(hist).map(key), [4, 3, 2, 1]);
  assert.deepEqual(histRows(hist).filter(rowFound).map(key), [4, 2]);
  setSearch({ src: '"CAM 1"', dst: '"MON 8"' });
  assert.deepEqual(histRows(hist).filter(rowFound).map(key), [2]);
});

test('Find marks a Group with a match in it, and a stacked row by any of its changes', async () => {
  const { histRows, setSearch, switchSearchMode, rowFound } = await setup();
  const g = { group: 'g1', groupN: 2 };
  const hist = [
    take(5, 3, 9, { time: T(12) }),
    take(4, 1, 9, { time: T(10) }),
    take(3, 1, 6, { ...g, time: T(5) }),
    take(2, 2, 5, { ...g, time: T(5) }),
    take(1, 4, 4, { time: T(0) }),
  ];
  switchSearchMode();
  setSearch({ src: '"CAM 1"', dst: '' });
  const rows = histRows(hist);
  assert.deepEqual(rows.map(key), [5, 'g1', 1]);
  assert.equal(rows[0].e.merged, 2);
  assert.deepEqual(rows.filter(rowFound).map(key), [5, 'g1']);
  // One entry of the Group must fit both boxes.
  setSearch({ src: '"CAM 1"', dst: '"MON 5"' });
  assert.deepEqual(histRows(hist).filter(rowFound), []);
});

test('Search in History uses filters holds in Find', async () => {
  const { histRows, setSearch, switchSearchMode, setFilter, setPref, FILTER_DEFAULT } = await setup();
  const hist = [take(2, 1, 7), take(1, 1, 8)];
  setFilter({ ...FILTER_DEFAULT, dst: '"MON 7"' });
  switchSearchMode();
  setSearch({ src: '"CAM 1"', dst: '' });
  assert.deepEqual(histRows(hist).map(key), [2, 1]);
  setPref('searchFilters', 'on');
  assert.deepEqual(histRows(hist).map(key), [2]);
  setPref('searchFilters', 'off');
});

test('the current match is an entry, so a new take or a new stack keeps it', async () => {
  const { findPlaces, currentPlace } = await import('../historyfind.js');
  const row = (id, ...older) => ({ e: { id, chain: [id, ...older].map((n) => ({ id: n })) } });
  const all = () => true;
  const rows = [row(9), row(7), row(5)];
  assert.equal(currentPlace(rows, findPlaces(rows, all), 7), 1);
  const now = [row(11), row(9), row(10, 7), row(5)];
  assert.equal(currentPlace(now, findPlaces(now, all), 7), 2);
  // A match that went gives the first; no match gives none.
  assert.equal(currentPlace(now, findPlaces(now, all), 8), 0);
  assert.equal(currentPlace(now, [], 7), -1);
});

test('a step wraps, but Next at the last loaded match asks for older rows first', async () => {
  const { stepPlace } = await import('../historyfind.js');
  const at = (i, dir, more, n = 3) => stepPlace({ n, i, dir, more });
  assert.equal(at(0, 1, true), 1);
  assert.equal(at(2, 1, true), 'older');
  assert.equal(at(2, 1, false), 0);
  assert.equal(at(0, -1, true), 2);
  assert.equal(at(-1, 1, true, 0), 'older');
  assert.equal(at(-1, 1, false, 0), -1);
});

test('the count claims only what is loaded', async () => {
  const { countText } = await import('../historyfind.js');
  assert.equal(countText({ n: 12, i: 2, more: true }), '3 of 12 loaded');
  assert.equal(countText({ n: 12, i: 2, more: false }), '3 of 12');
  assert.equal(countText({ n: 0, i: -1, more: true }), 'No match loaded');
  assert.equal(countText({ n: 0, i: -1, more: false }), 'No match');
  assert.equal(countText({ n: 2, i: 1, more: true, busy: true }), 'Searching…');
});

test('Next goes to a match on a page that is not loaded', async () => {
  const { S, setSearch, switchSearchMode, takePage, emit } = await setup();
  const { findNow, stepFind } = await import('../historyfinder.js');
  const sent = [];
  S.ws = { readyState: 1, send: (x) => sent.push(JSON.parse(x)) };
  S.histLoading = false;
  S.hist = [take(9, 1, 7), take(8, 2, 7)];
  S.histMore = true;
  switchSearchMode();
  setSearch({ src: '"CAM 1"', dst: '' });
  assert.deepEqual([findNow().i, findNow().n, findNow().key], [0, 1, 'e9']);
  stepFind(1);
  assert.equal(findNow().busy, true);
  const page = (entries, more) => {
    assert.equal(takePage({ before: S.hist.at(-1).id, entries, more }), true);
    emit('history');
  };
  page([take(7, 2, 7), take(6, 3, 7)], true);
  assert.equal(findNow().busy, true);
  page([take(5, 1, 8), take(4, 1, 7)], true);
  assert.deepEqual([findNow().busy, findNow().i, findNow().n, findNow().key], [false, 1, 3, 'e5']);
  assert.deepEqual(
    sent.map((m) => m.before),
    [8, 6],
  );
  // The end of History: the current match stays, and the next press wraps.
  stepFind(1);
  stepFind(1);
  page([take(3, 2, 7)], false);
  assert.deepEqual([findNow().busy, findNow().key, findNow().more], [false, 'e4', false]);
  stepFind(1);
  assert.equal(findNow().key, 'e9');
  // A new take at the top is a match too, and the current one stays.
  S.hist = [take(10, 1, 5), ...S.hist];
  emit('history');
  assert.deepEqual([findNow().i, findNow().key], [1, 'e9']);
  setSearch({ src: '', dst: '' });
  assert.equal(findNow().n, 0);
  S.hist = [];
});
