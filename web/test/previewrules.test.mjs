import test from 'node:test';
import assert from 'node:assert/strict';
import { previewModel, headParts, plural, nowRows } from '../previewrules.js';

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
  assert.equal(m.head, '5 routes, 3 change, 2 already there, 1 left out');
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
  assert.equal(m.head, '1 route, 1 changes');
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
  assert.equal(m.head, '2 routes, 2 change, 1 partly left out, 2 left out');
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
  assert.equal(plural(2, 'changes', 'change'), '2 change');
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
      { id: 'R 4', levels: [1], show: 'S4' },
      { id: null, levels: [2], show: 'S-1' },
      { id: null, levels: [3], show: 'Snull' },
    ],
  );
});
