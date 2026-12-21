import test from 'node:test';
import assert from 'node:assert/strict';
import { previewModel } from '../previewrules.js';

// A route as an adapter gives it: ends are ids, the rest is what the table shows.
const route = (dst, will, now) => ({ dst, will, now });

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
  assert.deepEqual(m.counts, { routes: 5, change: 3, there: 2, out: 1 });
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
