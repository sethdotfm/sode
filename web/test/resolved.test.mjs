// The Resolved mark of Failed History takes (resolved.js), and what a row then offers.
import test from 'node:test';
import assert from 'node:assert/strict';
import { resolvedIndex } from '../resolved.js';

const node = () => new Proxy(function () {}, { get: (t, k) => (k === Symbol.toPrimitive ? () => '' : node()), apply: () => node(), set: () => true });
globalThis.document = node();
const store = new Map();
globalThis.localStorage = { getItem: (k) => store.get(k) ?? null, setItem: (k, v) => store.set(k, String(v)), removeItem: (k) => store.delete(k) };

const take = (id, o = {}) => ({ id, time: `t${id}`, src: 7, dst: 5, levels: [1, 2], ok: true, ...o });
const bad = (id, o = {}) => take(id, { ok: false, ...o });

test('a Retry that went through resolves the Failed take', () => {
  assert.deepEqual([...resolvedIndex([take(2, { retry: 1 }), bad(1)])], [[1, [2]]]);
});

test('a Failed Retry, a plain take and a Retry of an entry not loaded resolve nothing', () => {
  assert.equal(resolvedIndex([bad(2, { retry: 1 }), bad(1)]).size, 0);
  assert.equal(resolvedIndex([take(2), bad(1)]).size, 0);
  assert.equal(resolvedIndex([take(3, { retry: 2 }), bad(1)]).size, 0);
});

test('a Retry of a Retry resolves both', () => {
  const m = resolvedIndex([take(3, { retry: 2 }), bad(2, { retry: 1 }), bad(1)]);
  assert.deepEqual([...m.keys()].sort(), [1, 2]);
});

test('only the levels that failed count, and together the Retries must confirm them all', () => {
  assert.equal(resolvedIndex([take(2, { retry: 1, levels: [2] }), bad(1, { failed: [2] })]).size, 1);
  assert.equal(resolvedIndex([take(2, { retry: 1, levels: [2] }), bad(1)]).size, 0);
  assert.deepEqual(resolvedIndex([take(3, { retry: 1, levels: [1] }), take(2, { retry: 1, levels: [2] }), bad(1)]).get(1), [2, 3]);
});

test('a resolved take offers Redo, and a Group retries only what is still Failed', async () => {
  const { againPlan, routerData } = await import('./all.mjs');
  routerData('').levelBy = new Map([
    [1, {}],
    [2, {}],
  ]);
  const done = againPlan({ e: bad(1, { resolved: [2] }) });
  assert.equal(done.verb, 'redo');
  assert.ok(!done.items[0].retry);
  const group = againPlan({ f: { entries: [bad(1, { resolved: [4] }), bad(2, { dst: 6 }), take(3)] } });
  assert.equal(group.verb, 'retry');
  assert.deepEqual(
    group.items.map((i) => i.retry.id),
    [2],
  );
});

test('a click marks Failed takes seen, a second click takes it back, and a new entry with an old id is not seen', async () => {
  const { isSeen, toggleSeen } = await import('../failedseen.js');
  toggleSeen([bad(1), bad(2)]);
  assert.ok(isSeen(bad(1)) && isSeen(bad(2)));
  assert.equal(isSeen(bad(1, { time: 'later' })), false);
  toggleSeen([bad(1), bad(2)]);
  assert.equal(isSeen(bad(1)), false);
});
