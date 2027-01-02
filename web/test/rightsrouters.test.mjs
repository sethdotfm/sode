// Each router has its own Sources, Destinations and Levels limit. Keep in step with internal/config/rightsrouters_test.go.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { allowed, draftOf, laterText, rightsOf, planOutside } from '../rightsrules.js';
import { rightsAllow } from '../panelrules.js';
import { makePlaces, rightsIn, itemId } from '../routerids.js';
import { rightsRows } from '../sidebarrules.js';
import { rightsText } from '../usersstagerules.js';

const A = { uid: 'a', prefix: 'A', name: 'Router A', off: 1, levels: 4 };
const B = { uid: 'b', prefix: 'B', name: 'Router B Stage', off: 0, levels: 2 };
const C = { uid: 'c', prefix: 'C', name: 'Router C', off: 1, levels: 4 };
const refs = (router, ...ns) => ns.map((n) => ({ n, router }));
const KINDS = [
  ['sources', 'allSourcesOn'],
  ['dsts', 'allDstsOn'],
];
const states = (d, kind) => d.byRouter.map((b) => (b[kind].all ? 'All' : b[kind].text));

for (const [kind, on] of KINDS) {
  test(`${kind}: a limit on router A leaves router B at All`, () => {
    const d = draftOf({}, [A, B]);
    assert.deepEqual(states(d, kind), ['All', 'All']);
    Object.assign(d.byRouter[0][kind], { all: false, text: '1-2' });
    const { rights } = rightsOf(d);
    assert.deepEqual(rights, { [kind]: refs('a', 0, 1), [on]: ['b'] });
    assert.equal(allowed(rights, kind, 0, 'a'), true);
    assert.equal(allowed(rights, kind, 5, 'a'), false);
    assert.equal(allowed(rights, kind, 5, 'b'), true);
    assert.equal(allowed(rights, kind, 5, 'c'), false, 'a router added later has no items');
    assert.deepEqual(states(draftOf(rights, [A, B, C]), kind), ['1-2', 'All', '']);
  });

  test(`${kind}: All on router A leaves the limit of router B`, () => {
    const d = draftOf({ [kind]: [...refs('a', 0), ...refs('b', 3, 4)] }, [A, B]);
    assert.deepEqual(states(d, kind), ['1', '3-4'], 'each router with its own first number');
    d.byRouter[0][kind].all = true;
    assert.deepEqual(rightsOf(d).rights, { [kind]: refs('b', 3, 4), [on]: ['a'] });
  });

  test(`${kind}: a router that an old list does not name shows no items, and a save keeps it so`, () => {
    const d = draftOf({ [kind]: refs('a', 0) }, [A, B]);
    assert.deepEqual(states(d, kind), ['1', '']);
    d.visibility = 'hidden';
    assert.deepEqual(rightsOf(d).rights, { [kind]: refs('a', 0), visibility: 'hidden' });
  });

  test(`${kind}: All on every router is no limit`, () => {
    const d = draftOf({ [kind]: refs('a', 0) }, [A, B]);
    for (const b of d.byRouter) b[kind].all = true;
    assert.deepEqual(rightsOf(d).rights, {});
  });

  test(`${kind}: a save of another field keeps All by name, and what names a router this page does not know`, () => {
    const byName = { [kind]: [], [on]: ['a'] };
    assert.deepEqual(rightsOf(draftOf(byName, [A])).rights, byName, 'one router is left');
    const more = { [kind]: refs('c', 2), [on]: ['a', 'z'] };
    assert.deepEqual(rightsOf(draftOf(more, [A])).rights, more);
  });

  test(`${kind}: one router saves its list alone, as before`, () => {
    const d = draftOf({}, [A]);
    assert.deepEqual(rightsOf(d).rights, {});
    Object.assign(d.byRouter[0][kind], { all: false, text: '5' });
    assert.deepEqual(rightsOf(d).rights, { [kind]: refs('a', 4) });
  });
}

test('the line about a router added later says what the saved Rights allow there', () => {
  const says = (d) => /gets (\w+) sources and (\w+) destinations/.exec(laterText(d)).slice(1);
  const byName = { sources: [], allSourcesOn: ['a', 'b'] };
  for (const [rights, want] of [
    [{}, ['all', 'all']],
    [byName, ['no', 'all']],
    [{ dsts: refs('a', 1), allDstsOn: ['b'] }, ['all', 'no']],
    [{ ...byName, dsts: [] }, ['no', 'no']],
  ]) {
    const d = draftOf(rights, [A, B]);
    assert.deepEqual(says(d), want);
    const saved = rightsOf(d).rights;
    assert.deepEqual(
      [allowed(saved, 'sources', 1, 'c'), allowed(saved, 'dsts', 1, 'c')],
      want.map((w) => w === 'all'),
    );
  }
  const d = draftOf({}, [A, B]);
  d.byRouter[1].dsts.all = false;
  assert.deepEqual(says(d), ['all', 'no'], 'it follows an edit');
});

test('levels: each router has its own list and its own highest level', () => {
  const d = draftOf({ levels: { a: [1, 2] } }, [A, B]);
  assert.deepEqual(states(d, 'levels'), ['1-2', 'All']);
  Object.assign(d.byRouter[1].levels, { all: false, text: '2' });
  assert.deepEqual(rightsOf(d).rights.levels, { a: [1, 2], b: [2] });
  d.byRouter[0].levels.all = true;
  assert.deepEqual(rightsOf(d).rights.levels, { b: [2] });
  d.byRouter[1].levels.text = '';
  assert.deepEqual(rightsOf(d).rights.levels, { b: [] }, 'an empty list allows no level');
  d.byRouter[1].levels.text = '3';
  assert.equal(rightsOf(d).error, 'Router B Stage, Levels: use 1-2');
});

test('an error names its router with two or more routers', () => {
  const d = draftOf({}, [A, B]);
  Object.assign(d.byRouter[1].dsts, { all: false, text: 'x' });
  assert.match(rightsOf(d).error, /^Router B Stage, Destinations: /);
  const one = draftOf({}, [A]);
  Object.assign(one.byRouter[0].dsts, { all: false, text: 'x' });
  assert.match(rightsOf(one).error, /^Destinations: /);
});

test('the page checks follow the routers with every item', () => {
  const r = { sources: refs('a', 1), allSourcesOn: ['b'], dsts: [], allDstsOn: ['b'] };
  const plan = (router, src) => ({ verb: 'patch', items: [{ dst: { n: 7, router }, groups: [{ src: { n: src, router }, levels: [1] }] }] });
  const uid = (end) => end.router;
  assert.equal(planOutside(r, plan('b', 9), 1, String, uid), '');
  assert.equal(planOutside(r, plan('a', 1), 1, String, uid), 'destination 8 is outside your rights');

  // Item numbers: the place of the router is in the number.
  const item = rightsIn(r, makePlaces([A, B, C]));
  for (const check of [allowed, rightsAllow]) {
    assert.equal(check(item, 'sources', itemId(0, 1)), true);
    assert.equal(check(item, 'sources', itemId(0, 2)), false);
    assert.equal(check(item, 'sources', itemId(1, 2)), true);
    assert.equal(check(item, 'sources', itemId(2, 1)), false);
    assert.equal(check(item, 'dsts', itemId(1, 0)), true);
    assert.equal(check(item, 'dsts', 0), false);
  }
  assert.deepEqual(r.allSourcesOn, ['b'], 'the Rights of the server stay as they came');
});

test('the Rights table and the Save review say what each router has', () => {
  const r = { sources: refs('a', 1, 2), allSourcesOn: ['b'], dsts: [], levels: { a: [1] } };
  assert.deepEqual(
    rightsRows(r, [A, B, C]).map((x) => x[1]),
    ['A: 2, B: All, C: None', 'None', 'A: 1, B: All, C: All', 'All', 'Read-only'],
  );
  assert.deepEqual(
    rightsRows({ ...r, allSourcesOn: [] }, [A]).map((x) => x[1]),
    ['2', 'None', '1', 'All', 'Read-only'],
  );
  assert.equal(rightsText(r), '2 sources and all sources of 1 router, no destinations, 1 level');
  assert.equal(rightsText({ dsts: [], allDstsOn: ['a', 'b'] }), 'all destinations of 2 routers');
});

// The server refuses by outsideRights: TestRightsMatchThePage reads the same file. A case that differs shows a take as
// allowed that the server refuses, or hides one that it allows.
test('planOutside gives the shared refusals', () => {
  const { cases } = JSON.parse(readFileSync(new URL('./rights_cases.json', import.meta.url), 'utf8'));
  assert.ok(cases.length);
  for (const { name, rights, route, refused } of cases) {
    const plan = {
      preset: route.preset,
      presetId: route.preset,
      items: [{ dst: { n: route.dst }, groups: [{ src: { n: route.src }, levels: route.levels }] }],
    };
    const got = planOutside(rights, plan, 0, String, () => route.router);
    assert.equal(got.split(' ')[0], refused, name);
  }
});
