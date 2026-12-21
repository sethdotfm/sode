import test from 'node:test';
import assert from 'node:assert/strict';
import { suggest, suggestGroups, placesOf, suggestSig, acceptName, acceptMany, endsKey, SUGGEST_MAX } from '../tielinesuggest.js';

const A = {
  uid: 'a',
  dst: [
    [0, 'Stage Mon'],
    [1, '  '],
  ],
  src: [[0, 'CAM 1']],
};
const B = {
  uid: 'b',
  dst: [[2, 'Other']],
  src: [
    [5, ' stage mon '],
    [6, ''],
  ],
};

test('exact name match across routers, trimmed and case ignored', () => {
  const got = suggest([A, B], [], new Set());
  assert.equal(got.length, 1);
  assert.deepEqual(got[0].from, { router: 'a', n: 0 });
  assert.deepEqual(got[0].to, { router: 'b', n: 5 });
  assert.equal(got[0].name, 'stage mon');
});

test('blank names and the same router give nothing', () => {
  assert.deepEqual(suggest([A], [], new Set()), []);
  const blankA = { uid: 'a', dst: [[0, '']], src: [] };
  const blankB = { uid: 'b', dst: [], src: [[0, '']] };
  assert.deepEqual(suggest([blankA, blankB], [], new Set()), []);
});

test('an existing tie line or a dismissal hides the suggestion', () => {
  const t = { from: { router: 'a', n: 0 }, to: { router: 'b', n: 5 }, name: 'x' };
  assert.deepEqual(suggest([A, B], [t], new Set()), []);
  assert.deepEqual(suggest([A, B], [], new Set([endsKey(t.from, t.to)])), []);
});

const spare = (uid, count) => ({
  uid,
  dst: Array.from({ length: count }, (_, i) => [i, 'SPARE']),
  src: Array.from({ length: count }, (_, i) => [i, 'SPARE']),
});

test('suggestions group by link direction in router order, each with a short list and a count of the rest', () => {
  const a = spare('a', 50);
  const b = spare('b', 50);
  const groups = suggestGroups(suggest([a, b], [], new Set()));
  assert.deepEqual(
    groups.map((g) => [g.key, g.from, g.to, g.total, g.shown.length, g.more]),
    [
      ['a>b', 'a', 'b', 2500, SUGGEST_MAX, 2500 - SUGGEST_MAX],
      ['b>a', 'b', 'a', 2500, SUGGEST_MAX, 2500 - SUGGEST_MAX],
    ],
  );
  assert.deepEqual(groups[0].shown[1].to, { router: 'b', n: 1 });
  assert.deepEqual(groups[1].shown[0].from, { router: 'b', n: 0 });
  // The names can come in any order; the list does not change.
  const rev = (r) => ({ ...r, dst: [...r.dst].reverse(), src: [...r.src].reverse() });
  assert.deepEqual(suggestGroups(suggest([rev(a), rev(b)], [], new Set())), groups);
});

test('after one accept or dismissal the next suggestion takes the same place, and the others stay', () => {
  const routers = [spare('a', 6), spare('b', 6)];
  const first = suggestGroups(suggest(routers, [], new Set()));
  const was = first[0].shown.map((s) => s.key);
  const gone = was[3];
  const next = suggestGroups(suggest(routers, [], new Set([gone])), placesOf(first));
  const now = next[0].shown.map((s) => s.key);
  assert.equal(now.length, SUGGEST_MAX);
  assert.equal(now.indexOf(gone), -1);
  // Every other row keeps its place; the slot of the gone one has the first suggestion that did not show.
  assert.deepEqual(
    now.filter((_, i) => i !== 3),
    was.filter((_, i) => i !== 3),
  );
  assert.equal(now[3], endsKey({ router: 'a', n: 3 }, { router: 'b', n: 2 }));
  assert.equal(next[0].more, first[0].more - 1);
  // The other direction does not change.
  assert.deepEqual(next[1], first[1]);
});

test('a place with nothing left to fill it stays as an empty row, and an empty group keeps its place', () => {
  const routers = [
    {
      uid: 'a',
      dst: [
        [0, 'X'],
        [1, 'Y'],
      ],
      src: [],
    },
    {
      uid: 'b',
      dst: [],
      src: [
        [0, 'X'],
        [1, 'Y'],
      ],
    },
  ];
  const first = suggestGroups(suggest(routers, [], new Set()));
  const next = suggestGroups(suggest(routers, [], new Set([first[0].shown[0].key])), placesOf(first));
  assert.deepEqual(
    next[0].shown.map((s) => s?.name ?? null),
    [null, 'Y'],
  );
  assert.equal(next[0].more, 0);
  // The empty row stays from one build to the next, and a new suggestion fills it.
  assert.deepEqual(suggestGroups(suggest(routers, [], new Set([first[0].shown[0].key])), placesOf(next)), next);
  assert.deepEqual(
    suggestGroups(suggest(routers, [], new Set()), placesOf(next))[0].shown.map((s) => s.name),
    ['X', 'Y'],
  );
  // With nothing left anywhere there are no groups.
  assert.deepEqual(suggestGroups(suggest(routers, [], new Set(first[0].shown.map((s) => s.key))), placesOf(first)), []);
  // A group with nothing left keeps its place while another group has suggestions.
  const two = [...routers, { uid: 'c', dst: [], src: [[0, 'X']] }];
  const start = suggestGroups(suggest(two, [], new Set()));
  assert.deepEqual(
    start.map((g) => g.key),
    ['a>b', 'a>c'],
  );
  const ab = start[0].shown.map((s) => s.key);
  const after = suggestGroups(suggest(two, [], new Set(ab)), placesOf(start));
  assert.deepEqual(
    after.map((g) => [g.key, g.total, g.shown.length]),
    [
      ['a>b', 0, 2],
      ['a>c', 1, 1],
    ],
  );
});

test('the same suggestions give the same signature, so the list is not built again', () => {
  const one = suggestGroups(suggest([A, B], [], new Set()));
  assert.equal(suggestSig(one), suggestSig(suggestGroups(suggest([A, B], [], new Set()))));
  assert.notEqual(suggestSig(one), suggestSig(suggestGroups(suggest([A, B], [], new Set([one[0].shown[0].key])))));
  const renamed = { ...B, src: [[5, 'STAGE MON']] };
  assert.notEqual(suggestSig(one), suggestSig(suggestGroups(suggest([A, renamed], [], new Set()))));
});

test('accept many adds one tie line for each, each with its own name', () => {
  const old = [{ id: 't1', name: 'SPARE', from: { router: 'a', n: 9 }, to: { router: 'b', n: 9 } }];
  const picks = suggestGroups(suggest([spare('a', 2), spare('b', 2)], [], new Set()))[0].shown.slice(0, 3);
  const got = acceptMany(old, picks);
  assert.deepEqual(
    got.map((t) => [t.id, t.name, `${t.from.router}.${t.from.n}`, `${t.to.router}.${t.to.n}`]),
    [
      ['t1', 'SPARE', 'a.9', 'b.9'],
      ['', 'SPARE 2', 'a.0', 'b.0'],
      ['', 'SPARE 3', 'a.0', 'b.1'],
      ['', 'SPARE 4', 'a.1', 'b.0'],
    ],
  );
});

test('accept name stays unique and short', () => {
  assert.equal(acceptName('TIE', [{ name: 'tie' }]), 'TIE 2');
  assert.equal(acceptName('TIE', [{ name: 'tie' }, { name: 'TIE 2' }]), 'TIE 3');
  assert.equal([...acceptName('x'.repeat(40), [])].length, 32);
});
