// Capture status in the Grid popup: what the picked names have now, as routes for a preset (gridcapture.js).
import test from 'node:test';
import assert from 'node:assert/strict';
import { captureOf, captureWords, captureWhy } from '../gridcapture.js';

const B = 0x10000; // the first item number of the second router
const rows = (o) => new Map(Object.entries(o).map(([d, r]) => [Number(d), new Map(Object.entries(r).map(([l, x]) => [Number(l), x]))]));
const TIE = { id: 'tie1', name: 'TIE 1' };
const world = (o = {}) => {
  const tally = rows(o.tally || {});
  return {
    levelsOf: o.levelsOf || (() => [1, 2]),
    tally,
    via: rows(o.via || {}),
    srcs: new Set(o.srcs || [1, 2, 3, 4, 5, B + 11]),
    dsts: o.dsts || [...tally.keys()],
    up: o.up || (() => true),
    idOf: (e) => (e.router === 'b' ? B : 0) + e.n,
    tieEnd: o.tieEnd || (() => false),
    tieSaved: o.tieSaved || (() => true),
  };
};
const picks = (dsts, srcs = []) => ({ dsts, srcs });

test('ten picked destinations give their present routes, in the order of the picks', () => {
  const tally = {};
  for (let d = 1; d <= 10; d++) tally[d] = { 1: (d % 3) + 1, 2: (d % 3) + 1 };
  const r = captureOf(picks([10, 9, 8, 7, 6, 5, 4, 3, 2, 1]), world({ tally }));
  assert.equal(r.routes.length, 10);
  assert.deepEqual(r.routes[0], { dst: 10, src: 2, levels: [1, 2] });
  assert.deepEqual(r.routes[9], { dst: 1, src: 2, levels: [1, 2] });
  assert.deepEqual(r.out, []);
  assert.equal(captureWords(r), '10 destinations, 10 routes to save');
});

test('a split by level gives one route for each source', () => {
  const r = captureOf(picks([7]), world({ tally: { 7: { 1: 1, 2: 4 } } }));
  assert.deepEqual(r.routes, [
    { dst: 7, src: 1, levels: [1] },
    { dst: 7, src: 4, levels: [2] },
  ]);
  assert.equal(captureWords(r), '1 destination, 2 routes to save');
});

test('a picked source gives the destinations and the levels that it feeds, and no other', () => {
  const r = captureOf(picks([], [3]), world({ tally: { 1: { 1: 3, 2: 3 }, 2: { 1: 3, 2: 4 }, 5: { 1: 4, 2: 4 } } }));
  assert.deepEqual(r.routes, [
    { dst: 1, src: 3, levels: [1, 2] },
    { dst: 2, src: 3, levels: [1] },
  ]);
});

test('with both kinds each destination comes one time, and a picked one has all its levels', () => {
  const r = captureOf(picks([2], [3]), world({ tally: { 1: { 1: 3, 2: 3 }, 2: { 1: 3, 2: 4 } } }));
  assert.deepEqual(r.routes, [
    { dst: 2, src: 3, levels: [1] },
    { dst: 2, src: 4, levels: [2] },
    { dst: 1, src: 3, levels: [1, 2] },
  ]);
  assert.equal(captureWords(r), '2 destinations, 3 routes to save');
});

test('what has no route to save is left out with the reason', () => {
  const w = world({
    tally: { 1: { 1: -1, 2: -1 }, 2: { 1: 3 }, 3: { 1: 9, 2: 3 }, [B + 4]: { 1: B + 11, 2: B + 11 } },
    up: (d) => d < B,
  });
  const r = captureOf(picks([1, 2, 3, B + 4]), w);
  assert.deepEqual(r.routes, [
    { dst: 2, src: 3, levels: [1] },
    { dst: 3, src: 3, levels: [2] },
  ]);
  assert.deepEqual(r.out, [
    { dst: 1, levels: [1, 2], why: 'nothing' },
    { dst: 2, levels: [2], why: 'unknown' },
    { dst: 3, levels: [1], why: 'rights' },
    { dst: B + 4, levels: [1, 2], why: 'down' },
  ]);
  assert.equal(captureWords(r), '2 destinations, 2 routes to save, 4 left out');
});

test('a source that feeds nothing is named too', () => {
  const r = captureOf(picks([], [5]), world({ tally: { 1: { 1: 3, 2: 3 } } }));
  assert.deepEqual(r, { routes: [], out: [{ src: 5, levels: [], why: 'feeds' }] });
});

test('only the levels in the Levels box count, and each router has its own', () => {
  const w = world({
    tally: { 1: { 1: 3, 2: 4 }, [B + 4]: { 1: B + 11, 2: B + 11, 3: B + 11 } },
    levelsOf: (d) => (d < B ? [2] : [1, 3]),
  });
  assert.deepEqual(captureOf(picks([1, B + 4]), w).routes, [
    { dst: 1, src: 4, levels: [2] },
    { dst: B + 4, src: B + 11, levels: [1, 3] },
  ]);
  const none = captureOf(picks([1]), { ...w, levelsOf: () => [] });
  assert.deepEqual(none, { routes: [], out: [{ dst: 1, levels: [], why: 'levels' }] });
});

const viaRow = (o = {}) => ({ via: [TIE], origin: { router: 'a', n: 2 }, ...o });
const tied = (row, o = {}) => world({ tally: { [B + 4]: { 1: B + 11, 2: B + 11 } }, via: { [B + 4]: { 1: row, 2: row } }, tieEnd: (s) => s === B + 11, ...o });

test('a destination that a tie line feeds keeps its real source and the tie lines', () => {
  const want = [{ dst: B + 4, src: 2, levels: [1, 2], ties: ['tie1'], via: 'TIE 1' }];
  assert.deepEqual(captureOf(picks([B + 4]), tied(viaRow())).routes, want);
  // The real source, or the tie line's own end, as a pick.
  assert.deepEqual(captureOf(picks([], [2]), tied(viaRow())).routes, want);
  assert.deepEqual(captureOf(picks([], [B + 11]), tied(viaRow())).routes, want);
});

test("a tie line's own end is never saved as the source", () => {
  const why = (row, o) => {
    const r = captureOf(picks([B + 4]), tied(row, o));
    assert.deepEqual(r.routes, []);
    return r.out[0].why;
  };
  assert.equal(why(viaRow({ origin: null, unknown: 'down' })), 'tieUnknown');
  assert.equal(why(viaRow({ origin: null, loop: true })), 'tieUnknown');
  assert.equal(why(viaRow({ origin: null, nothing: true })), 'tieNothing');
  assert.equal(why(viaRow({ mixed: true })), 'tieMixed');
  // Hidden Rights blank the source. Or the source is one that the Rights do not hold.
  assert.equal(why(viaRow({ origin: null })), 'rights');
  assert.equal(why(viaRow(), { srcs: [B + 11] }), 'rights');
  // A cable for one take only (Other route) is not a tie line that a preset can name.
  assert.equal(why(viaRow(), { tieSaved: () => false }), 'tieOnce');
  // The Via row has not come yet.
  assert.equal(why(viaRow(), { via: {} }), 'tieUnknown');
});

test('a route out and back over tie lines to one router keeps no tie lines', () => {
  const row = { via: [TIE, { id: 'tie2', name: 'TIE 2' }], origin: { router: 'a', n: 2 } };
  const r = captureOf(picks([6]), world({ tally: { 6: { 1: 5 } }, via: { 6: { 1: row } }, levelsOf: () => [1] }));
  assert.deepEqual(r.routes, [{ dst: 6, src: 2, levels: [1] }]);
});

test('the words say why there is nothing to save', () => {
  const names = { destination: (n) => `DST ${n}`, source: (n) => `SRC ${n}`, router: () => 'Router B' };
  assert.equal(captureWords(captureOf(picks([]), world())), 'Pick destinations or sources to save');
  assert.equal(captureWhy(captureOf(picks([]), world()), names), 'Nothing to save: pick destinations or sources first.');
  const w = world({ tally: { 1: { 1: -1, 2: -1 }, 2: { 1: -1, 2: -1 } } });
  assert.equal(captureWhy(captureOf(picks([1]), w), names), 'Nothing to save. DST 1: nothing is routed.');
  assert.equal(captureWhy(captureOf(picks([1, 2]), w), names), 'Nothing to save. DST 1: nothing is routed. 1 more is left out.');
  assert.equal(captureWhy(captureOf(picks([1]), world({ tally: { 1: { 1: 3, 2: 3 } } })), names), '');
});
