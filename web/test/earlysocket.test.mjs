// early.js opens the page's first socket before the modules run, and connect() in core.js takes it over.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { setTimeout as sleep } from 'node:timers/promises';

const node = () => new Proxy(function () {}, { get: (t, k) => (k === Symbol.toPrimitive ? () => '' : node()), apply: () => node(), set: () => true });
const doc = node();
globalThis.document = new Proxy(doc, { get: (t, k) => (k === 'baseURI' ? 'https://sode.test/sode/' : doc[k]) });
globalThis.location = { host: 'sode.test' };
const made = [];
globalThis.WebSocket = class {
  static OPEN = 1;
  readyState = 0;
  sent = [];
  constructor(url) {
    this.url = String(url);
    made.push(this);
  }
  send(m) {
    this.sent.push(m);
  }
  close() {}
};
globalThis.setInterval = () => 0;
const errors = [];
globalThis.reportError = (e) => errors.push(e);

const { S, connect, on, onMsg, wsSend } = await import('../core.js');
const early = readFileSync(new URL('../early.js', import.meta.url), 'utf8');
const start = () => {
  made.length = 0;
  (0, eval)(early);
  return made[0];
};
const open = (ws) => {
  ws.readyState = 1;
  ws.onopen({ type: 'open' });
};
const say = (ws, m) => ws.onmessage({ type: 'message', data: JSON.stringify(m) });
const seen = [];
onMsg('zebra', (m) => {
  if (m.bad) throw new Error('bad message');
  seen.push(m.n);
});

test('a socket that is open already is taken over, and its messages come in order after connect() returns', async () => {
  const ws = start();
  assert.equal(ws.url, 'wss://sode.test/sode/ws');
  open(ws);
  say(ws, { t: 'zebra', n: 1 });
  say(ws, { t: 'zebra', bad: true });
  connect();
  say(ws, { t: 'zebra', n: 2 });
  assert.deepEqual(seen, [], 'nothing before the entry module ends');
  await sleep(5);
  say(ws, { t: 'zebra', n: 3 });
  assert.deepEqual(seen, [1, 2, 3], 'one bad message loses no other');
  assert.equal(errors.length, 1);
  assert.equal(made.length, 1, 'no second socket');
  assert.equal(S.wsState, 'up');
  assert.equal(globalThis.sodeSocket, undefined);
});

test('a socket that still connects goes up as usual', async () => {
  const ws = start();
  connect();
  await sleep(5);
  assert.equal(S.wsState, 'connecting');
  open(ws);
  assert.equal(S.wsState, 'up');
});

test('the age of the last message counts from when it came, so a dead link takes nothing', async (t) => {
  const ws = start();
  const now = Date.now();
  t.mock.method(Date, 'now', () => now - 8000);
  open(ws);
  t.mock.restoreAll();
  connect();
  await sleep(5);
  assert.equal(wsSend({ t: 'take' }), false);
  assert.deepEqual(ws.sent, []);
});

test('a socket that closed before the modules ran is a lost link, so an offline start is known (swreg.js)', async () => {
  let closed = 0;
  const off = on('wsclose', () => closed++);
  const ws = start();
  ws.readyState = 3;
  ws.onclose({ type: 'close', code: 1006 });
  connect();
  await sleep(5);
  assert.equal(closed, 1);
  assert.equal(S.wsState, 'down');
  off();
});
