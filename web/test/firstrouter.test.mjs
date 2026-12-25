import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

// core.js keeps one record for each router, by its UID. Router A is the default router (the first of the hello's
// routers list), router B the second.

const node = () => new Proxy(function () {}, { get: (t, k) => (k === Symbol.toPrimitive ? () => '' : node()), apply: () => node(), set: () => true });
const doc = node();
globalThis.document = new Proxy(doc, { get: (t, k) => (k === 'baseURI' ? 'http://sode.test/' : doc[k]) });
const store = new Map();
globalThis.localStorage = { getItem: (k) => store.get(k) ?? null, setItem: (k, v) => store.set(k, String(v)), removeItem: (k) => store.delete(k) };
let sock = null;
globalThis.WebSocket = class {
  static OPEN = 1;
  readyState = 1;
  constructor() {
    sock = this;
  }
  send() {}
  close() {}
};
globalThis.setInterval = () => 0;

const { S, connect, on, routerData, routerOfItem, protectsOf, srcItem, dstItem, isDefaultRouter } = await import('../core.js');

const level = (ui) => ({ ui, wire: ui - 1, label: String(ui) });
const hello = {
  t: 'hello',
  version: '',
  cfg: { filterSets: [], presets: [] },
  routers: [
    {
      uid: 'aaa',
      prefix: 'A',
      levels: [level(1)],
      srcs: [[0, 'CAM 1']],
      dsts: [[2, 'MON 3']],
      tally: [],
      status: { router: 'up' },
      protected: [[2, 1, 5, 1]],
      protectBy: [{ dst: 2, by: 'Ana', device: 3, levels: [1] }],
      protectDevice: 3,
    },
    {
      uid: 'bbb',
      prefix: 'B',
      levels: [level(1)],
      srcs: [[4, 'B CAM']],
      dsts: [[6, 'B MON']],
      tally: [],
      status: { router: 'up' },
      protected: [[6, 1, 9, 1]],
      protectBy: [],
      protectDevice: 4,
    },
  ],
};
const send = (m) => sock.onmessage({ data: JSON.stringify(m) });

// The events that one message emits, in order.
function emitted(m) {
  const names = ['tally', 'tallyRows', 'protectedRows', 'names', 'namesFrom'];
  const got = [];
  const offs = names.map((n) => on(n, () => got.push(n)));
  send(m);
  offs.forEach((off) => off());
  return got;
}

connect();
sock.onopen();
send(hello);

test('each router keeps its Protects in its own record; S has none', () => {
  const a = routerData('aaa');
  assert.equal(a, routerData(''), 'blank and the UID give the same record');
  assert.equal(isDefaultRouter(a), true);
  assert.equal('prot' in S, false, 'S.prot is gone');
  assert.equal('protBy' in S, false, 'S.protBy is gone');
  assert.equal(a.prot.get(2)?.get(1)?.dev, 5, 'the record of router A has its Protects');
  assert.equal(a.protBy.get(2)?.by, 'Ana', 'and its record of them');
  assert.equal(protectsOf('').prot, a.prot);
  assert.equal(protectsOf('aaa').prot, a.prot, 'the UID of router A reads the same');
  assert.equal(protectsOf('aaa').by, a.protBy);
  const b = routerData('bbb');
  assert.equal(isDefaultRouter(b), false);
  assert.equal(b.prot.get(6)?.get(1)?.dev, 9, 'router B keeps its own');
  assert.equal(protectsOf('bbb').prot, b.prot);
  assert.equal(protectsOf('bbb').device, 4);
  assert.equal(protectsOf('').device, 3);
});

test('tallyRows comes for every router with its UID; an unknown UID emits nothing', () => {
  const rows = [];
  const off = on('tallyRows', (u, uid) => rows.push(uid));
  assert.deepEqual(emitted({ t: 'tally', routerUid: 'aaa', u: [[2, 1, 0]] }), ['tallyRows', 'tally'], 'router A by its UID');
  assert.deepEqual(emitted({ t: 'tally', u: [[2, 1, 0]] }), ['tallyRows', 'tally'], 'router A with no UID');
  assert.deepEqual(emitted({ t: 'tally', routerUid: 'bbb', u: [[6, 1, 4]] }), ['tallyRows', 'tally'], 'router B too');
  off();
  assert.deepEqual(rows, ['aaa', 'aaa', 'bbb'], 'each with the UID of its router');
  assert.equal(routerData('bbb').tally.get(6)?.get(1), 4, 'the tally of router B is applied');
  assert.deepEqual(emitted({ t: 'tally', routerUid: 'zzz', u: [[2, 1, 7]] }), [], 'an unknown UID is dropped');
  assert.equal(routerData('').tally.get(2)?.get(1), 0, 'and does not land on router A');
});

test('protected emits protectedRows with the UID for every router', () => {
  const rows = [];
  const off = on('protectedRows', (uid) => rows.push(uid));
  assert.deepEqual(emitted({ t: 'protected', routerUid: 'aaa', u: [[2, 1, -1]] }), ['protectedRows', 'tally']);
  assert.equal(routerData('aaa').prot.has(2), false, 'router A frees in its own record');
  assert.deepEqual(emitted({ t: 'protected', routerUid: 'bbb', u: [[6, 1, -1]] }), ['protectedRows', 'tally']);
  assert.equal(routerData('bbb').prot.has(6), false, 'router B frees in its own record');
  assert.deepEqual(emitted({ t: 'protected', routerUid: 'zzz', u: [[2, 1, 7]] }), [], 'an unknown UID is dropped');
  assert.equal(routerData('aaa').prot.has(2), false);
  off();
  assert.deepEqual(rows, ['aaa', 'bbb']);
  send(hello);
});

test('an open Tie line picker plans again on protectedRows, so a Protect change of router B reaches it', () => {
  const src = readFileSync(new URL('../tiepicker.js', import.meta.url), 'utf8');
  const line = src.split('\n').find((l) => l.includes('on(ev, replan)'));
  assert.ok(line?.includes("'protectedRows'"), line);
});

test('an unknown UID in names, namesChecked, viaRows or status leaves the first router alone', () => {
  // routerData gives the first router for a UID that the hello did not list, so each case must check routerKnown.
  assert.equal(routerData('zzz'), routerData(''));
  const a = routerData('');
  a.namesAt = 7;
  a.via = new Map([[2, new Set([1])]]);
  const events = (m) => {
    const got = [];
    const names = ['names', 'namesFrom', 'namesChecked', 'viaRows', 'tally', 'conn'];
    const offs = names.map((n) => on(n, () => got.push(n)));
    send(m);
    offs.forEach((off) => off());
    return got;
  };
  const link = a.link;
  assert.deepEqual(events({ t: 'names', routerUid: 'zzz', srcs: [[0, 'GONE']], dsts: [], at: 1 }), []);
  assert.deepEqual(events({ t: 'namesChecked', routerUid: 'zzz', at: 42 }), []);
  assert.deepEqual(events({ t: 'status', routerUid: 'zzz', router: 'down', addr: 'x' }), []);
  assert.deepEqual(events({ t: 'viaRows', routerUid: 'zzz', rows: [{ dst: 5, level: 1 }] }), []);
  assert.equal(a.srcBy.get(0)?.name, 'CAM 1', 'the names of router A stay');
  assert.equal(a.namesAt, 7, 'namesAt stays');
  assert.equal(a.link, link, 'the link stays');
  assert.equal(a.via.get(2)?.has(1), true, 'the Via rows stay');
  assert.equal(a.via.has(5), false);
  send(hello);
});

test('names, namesChecked, viaRows and status of a known UID or no UID still change that router', () => {
  for (const uid of ['aaa', '']) {
    const a = routerData(uid);
    assert.deepEqual(emitted({ t: 'names', routerUid: uid, srcs: [[0, 'N' + uid]], dsts: [], at: 11 }), ['names', 'namesFrom']);
    assert.equal(a.srcBy.get(0)?.name, 'N' + uid);
    assert.equal(a.namesAt, 11);
    send({ t: 'namesChecked', routerUid: uid, at: 12 });
    assert.equal(a.namesAt, 12);
    send({ t: 'status', routerUid: uid, router: 'down', addr: 'x' });
    assert.equal(a.link, 'down');
    send({ t: 'viaRows', routerUid: uid, rows: [{ dst: 2, level: 1 }] });
    assert.equal(a.via.get(2)?.has(1), true);
  }
  send({ t: 'names', routerUid: 'bbb', srcs: [[4, 'B2']], dsts: [], at: 5 });
  assert.equal(routerData('bbb').srcBy.get(4)?.name, 'B2');
  send(hello);
});

test('every item has the UID of its router; routerOfItem gives it as it is', () => {
  const a = dstItem(2);
  const b = dstItem(6, '', 'bbb');
  assert.equal(a.router, 'aaa', 'an item of the default router has its UID');
  assert.equal(b.router, 'bbb');
  assert.equal(srcItem(0, '', 'aaa').router, 'aaa');
  for (const it of [a, b, srcItem(0), srcItem(4, '', 'bbb'), dstItem(9), dstItem(9, '', 'zzz')]) assert.equal('home' in it, false, 'no item has home');
  assert.equal(routerOfItem(a), 'aaa', 'router A is sent by its UID');
  assert.equal(routerOfItem(b), 'bbb');
  assert.equal(routerOfItem({ router: 'aaa' }), 'aaa');
  assert.equal(routerOfItem({ router: 'old' }), 'old', 'a UID that the hello does not list stays');
  assert.equal(routerOfItem({}), 'aaa', 'after a hello, an item with no UID is the default router');
  assert.equal(dstItem(9, '', 'zzz').prefix, undefined, 'an item of an unknown router shows no prefix');
  assert.equal(a.prefix, 'A', 'with two routers, an item of the default router shows its prefix');
});

test('an import names a missing item with the number of its own router', async () => {
  const { missingList } = await import('../transfertree.js');
  const [first, second] = S.routers;
  routerData(first.uid).off = 1;
  routerData(second.uid).off = 101;
  const at = (router) => ({ kind: 'source', ref: { router, n: 4, name: 'VT 7' } });
  assert.equal(missingList([at(first.uid), at(second.uid)]), 'source VT 7 (5), source VT 7 (105)');
});
