import test from 'node:test';
import assert from 'node:assert/strict';
import { previewModel, headParts, plural, nowRows, evenCols, swatchGrid, sharedLevels, sameLevels } from '../previewrules.js';

// A route as an adapter gives it: ends are ids, the rest is what the table shows.
const route = (dst, will, now) => ({ dst, key: dst, will, now });

test('previewModel: counts, order, grey and left out for a mix', () => {
  const m = previewModel({
    routes: [
      route('D1', [{ id: 'S1', levels: [1, 2] }], [{ id: 'S9', levels: [1, 2] }]),
      route('D2', [{ id: 'S1', levels: [1, 2] }], [{ id: 'S1', levels: [1, 2] }]),
      route(
        'D3',
        [{ id: 'S1', levels: [1, 2] }],
        [
          { id: 'S1', levels: [1] },
          { id: 'S2', levels: [2] },
        ],
      ),
      route('D4', [{ id: 'S2', levels: [3] }], [{ id: 'S2', levels: [3] }]),
      route('D5', [{ id: 'S2', levels: [3] }], [{ id: null, levels: [3] }]),
    ],
    out: [{ reason: 'Destination 9: not on the router' }],
  });
  assert.equal(m.head, '5 routes, 3 changes, 2 already there, 1 left out');
  assert.deepEqual(m.counts, { routes: 5, change: 3, there: 2, part: 0, out: 1 });
  assert.deepEqual(
    m.rows.map((r) => [r.dst ?? '', r.state]),
    [
      ['', 'out'],
      ['D1', 'change'],
      ['D2', 'there'],
      ['D3', 'change'],
      ['D4', 'there'],
      ['D5', 'change'],
    ],
  );
  assert.equal(m.rows[0].reason, 'Destination 9: not on the router');
});

test('previewModel: the levels of a row are those it will get, in order', () => {
  const m = previewModel({
    routes: [
      route(
        'D1',
        [
          { id: 'S1', levels: [3, 1] },
          { id: 'S2', levels: [2] },
        ],
        [],
      ),
    ],
  });
  assert.deepEqual(m.rows[0].levels, [1, 2, 3]);
  assert.equal(m.rows[0].state, 'change');
  assert.equal(m.head, '1 route, 1 change');
});

test('previewModel: a route with no levels or no source changes nothing it can say is there', () => {
  const m = previewModel({ routes: [route('D1', [{ id: 'S1', levels: [] }], [])] });
  assert.equal(m.rows[0].state, 'change');
});

test('previewModel: every route already there, and a take of left-out parts only', () => {
  const there = previewModel({ routes: [route('D1', [{ id: 'S1', levels: [1] }], [{ id: 'S1', levels: [1] }])] });
  assert.equal(there.head, '1 route, 1 already there');
  const none = previewModel({ routes: [], out: [{ reason: 'a' }, { reason: 'b' }] });
  assert.equal(none.head, '0 routes, 2 left out');
});

test('previewModel: a destination with a route and a left-out part counts once, as partly left out', () => {
  const m = previewModel({
    routes: [route('D1', [{ id: 'S1', levels: [1] }], [{ id: 'S9', levels: [1] }]), route('D2', [{ id: 'S1', levels: [1] }], [])],
    out: [
      { key: 'D1', reason: 'Level 2: protected' },
      { key: 'D1', reason: 'Level 3: protected' },
      { key: 'D7', reason: 'Protected' },
      { reason: 'Source 4: not on the router' },
    ],
  });
  assert.deepEqual(m.counts, { routes: 2, change: 2, there: 0, part: 1, out: 2 });
  assert.equal(m.head, '2 routes, 2 changes, 1 partly left out, 2 left out');
});

test('headParts: each count with its words, for a bl-num on the number', () => {
  assert.deepEqual(headParts({ routes: 1, change: 0, there: 1, part: 0, out: 2 }), [
    [1, 'route'],
    [1, 'already there'],
    [2, 'left out'],
  ]);
});

test('plural: one word, or the many form', () => {
  assert.equal(plural(1, 'route'), '1 route');
  assert.equal(plural(2, 'route'), '2 routes');
  assert.equal(plural(2, 'entry', 'entries'), '2 entries');
});

test('nowRows: a source not known or nothing routed has no id', () => {
  const rows = [
    { src: 4, levels: [1] },
    { src: -1, levels: [2] },
    { src: null, levels: [3] },
  ];
  assert.deepEqual(
    nowRows(
      rows,
      (r) => `R ${r.src}`,
      (r) => `S${r.src}`,
    ),
    [
      { id: 'R 4', src: 4, levels: [1], show: 'S4' },
      { id: null, src: -1, levels: [2], show: 'S-1' },
      { id: null, src: null, levels: [3], show: 'Snull' },
    ],
  );
});

test('evenCols: rows of swatches split as evenly as they can, at most nine to a row', () => {
  assert.equal(evenCols(0), 1);
  assert.equal(evenCols(1), 1);
  assert.equal(evenCols(9), 9);
  assert.equal(evenCols(10), 5);
  assert.equal(evenCols(16), 8);
  assert.equal(evenCols(17), 9);
  assert.equal(evenCols(18), 9);
  assert.equal(evenCols(19), 7);
  assert.equal(evenCols(64), 8);
});

test('swatchGrid: an odd count in two rows puts the first swatch alone, two rows high, as on the main page', () => {
  assert.deepEqual(swatchGrid(17), { cols: 9, odd: true }, '1 tall, then 8 and 8');
  assert.deepEqual(swatchGrid(11), { cols: 6, odd: true });
  assert.deepEqual(swatchGrid(16), { cols: 8, odd: false });
  assert.deepEqual(swatchGrid(9), { cols: 9, odd: false }, 'one row: no tall swatch');
  assert.deepEqual(swatchGrid(1), { cols: 1, odd: false });
  assert.deepEqual(swatchGrid(19), { cols: 7, odd: false }, 'three rows: no tall swatch');
});

test('sharedLevels: the levels of the most rows, of one router, and none for one row', () => {
  const row = (uid, ...levels) => ({ uid, levels });
  const top = sharedLevels([row('a', 1), row('b', 1, 2), row('b', 1, 2), row('a', 1, 2)]);
  assert.deepEqual(top, row('b', 1, 2));
  assert.equal(sameLevels(row('a', 1, 2), top), false);
  assert.equal(sharedLevels([row('a', 1), row('b', 1)]), null);
});
