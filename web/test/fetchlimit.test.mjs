import test from 'node:test';
import assert from 'node:assert/strict';
import { limitFetch, withLimits, takeLimitMs, READ_LIMIT_MS, SEND_LIMIT_MS } from '../fetchlimit.js';
import { guardFetch, jsonCall } from '../sessionkeyrules.js';

// A fetch that never answers, and ends only when it is stopped.
const hang = (seen) => (_path, init) =>
  new Promise((_, no) => {
    seen.push(init);
    if (init.signal?.aborted) no(init.signal.reason);
    init.signal?.addEventListener('abort', () => no(init.signal.reason));
  });

test('a fetch with no answer ends at its limit, and jsonCall reads it as a lost network', async () => {
  const seen = [];
  const e = await jsonCall(limitFetch(hang(seen)))('p', { limitMs: 20 }).catch((x) => x);
  assert.equal(e.name, 'TimeoutError');
  assert.equal(e.status, undefined);
  assert.equal(seen[0].signal.aborted, true);
  assert.equal('limitMs' in seen[0], false);
  // A fetch that does not listen to its signal ends too.
  assert.equal((await limitFetch(() => new Promise(() => {}))('p', { limitMs: 20 }).catch((x) => x)).name, 'TimeoutError');
});

test('a body that stops part way ends at the limit', async () => {
  const half = async () => new Response(new globalThis.ReadableStream({ start: (c) => c.enqueue(new TextEncoder().encode('{"a":')) }));
  assert.equal((await limitFetch(half)('p', { limitMs: 20 }).catch((x) => x)).name, 'TimeoutError');
});

test('an answer in time keeps its status, headers and body, and a 304 has none', async () => {
  const ok = await limitFetch(async () => new Response('{"a":1}', { status: 201, headers: { ETag: '"x"' } }))('p', { limitMs: 1000 });
  assert.deepEqual([ok.status, ok.ok, ok.headers.get('ETag'), await ok.json()], [201, true, '"x"', { a: 1 }]);
  assert.equal((await limitFetch(async () => new Response(null, { status: 304 }))('p', { limitMs: 1000 })).status, 304);
});

test("the caller's own signal still stops the call, with its own reason", async () => {
  const ctl = new AbortController();
  const out = limitFetch(hang([]))('p', { limitMs: 5000, signal: ctl.signal }).catch((x) => x);
  ctl.abort();
  assert.equal((await out).name, 'AbortError');
  assert.equal((await limitFetch(hang([]))('p', { limitMs: 5000, signal: ctl.signal }).catch((x) => x)).name, 'AbortError');
});

test('without a limit the fetch is as it was', async () => {
  const init = { method: 'POST' };
  assert.equal(await limitFetch(async (p, i) => [p, i])('p', init).then((x) => x[1]), init);
});

test('a Retry-After wait does not count, and each method has its limit', async () => {
  let n = 0;
  const f = guardFetch(
    limitFetch(async () => new Response('{}', n++ ? { status: 200 } : { status: 429, headers: { 'Retry-After': '1' } })),
    { sleep: () => new Promise((r) => setTimeout(r, 60)), now: () => (n > 0 ? 1000 * n++ : 0) },
  );
  await f('p', { limitMs: 30 });
  assert.equal((await f('p', { limitMs: 30 })).status, 200);
  const got = [];
  const call = withLimits(async (_p, i) => got.push(i.limitMs));
  await call('p');
  await call('p', { method: 'POST' });
  await call('p', { limitMs: 5 });
  assert.deepEqual(got, [READ_LIMIT_MS, SEND_LIMIT_MS, 5]);
});

test("a take's limit is longer than the server's deadline for its routes", () => {
  const server = (...waves) => waves.reduce((sum, n) => sum + 35000 * Math.ceil(n / 8) + 10000, 0);
  const plain = (n) => Array.from({ length: n }, () => ({}));
  for (const n of [1, 8, 9, 25, 200]) assert.ok(takeLimitMs(plain(n)) > server(n), `${n} routes`);
  assert.equal(takeLimitMs(), takeLimitMs(plain(1)));
  // Tie lines: one wave for each step of the longest chain.
  const tied = (n, ties) => Array.from({ length: n }, () => ({ ties }));
  assert.ok(takeLimitMs(tied(25, [{ id: 't-1' }])) > server(25, 25));
  assert.ok(takeLimitMs(tied(1, [{ id: 't-1' }, { id: 't-2' }, { from: { n: 1 }, to: { n: 2 } }])) > server(1, 1, 1, 1));
});
