import test from 'node:test';
import assert from 'node:assert/strict';

// Proof for the first router split in core.js. These tests record the current behavior, so a refactor that keeps one
// record for each router can show what changes. Router A is the first router, router B the second.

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

const { S, connect, on, routerData, routerOfItem, protectsOf, srcItem, dstItem } = await import('../core.js');

const level = (ui) => ({ ui, wire: ui - 1, label: String(ui) });
const hello = {
  t: 'hello',
  version: '',
  cfg: { filterSets: [], presets: [], bookmarks: [] },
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
  const names = ['tally', 'tallyRows', 'protectedRows', 'protectedOther', 'names', 'namesFrom'];
  const got = [];
  const offs = names.map((n) => on(n, () => got.push(n)));
  send(m);
  offs.forEach((off) => off());
  return got;
}

connect();
sock.onopen();
send(hello);

test('the first router keeps its Protects in S.prot and S.protBy, not in its own record', () => {
  const a = routerData('aaa');
  assert.equal(a, routerData(''), 'blank and the UID give the same record');
  assert.equal(a.first, true);
  assert.equal(S.prot.get(2)?.get(1)?.dev, 5, 'S.prot has router A');
  assert.equal(S.protBy.get(2)?.by, 'Ana', 'S.protBy has router A');
  assert.equal(a.prot.size, 0, 'the prot field of the record of router A stays empty');
  assert.equal(a.protBy.size, 0, 'the protBy field of the record of router A stays empty');
  assert.equal(protectsOf('').prot, S.prot);
  assert.equal(protectsOf('aaa').prot, S.prot, 'the UID of router A also reads S.prot');
  const b = routerData('bbb');
  assert.equal(b.first, false);
  assert.equal(b.prot.get(6)?.get(1)?.dev, 9, 'router B keeps its own');
  assert.equal(protectsOf('bbb').prot, b.prot);
  assert.equal(protectsOf('bbb').device, 4);
  assert.equal(protectsOf('').device, 3);
});

test('tallyRows comes only for the first router; a tally of router B emits tally only', () => {
  assert.deepEqual(emitted({ t: 'tally', routerUid: 'aaa', u: [[2, 1, 0]] }), ['tallyRows', 'tally'], 'router A by its UID');
  assert.deepEqual(emitted({ t: 'tally', u: [[2, 1, 0]] }), ['tallyRows', 'tally'], 'router A with no UID');
  assert.deepEqual(emitted({ t: 'tally', routerUid: 'bbb', u: [[6, 1, 4]] }), ['tally'], 'router B: no tallyRows');
  assert.equal(routerData('bbb').tally.get(6)?.get(1), 4, 'the tally of router B is still applied');
  assert.deepEqual(emitted({ t: 'tally', routerUid: 'zzz', u: [[2, 1, 7]] }), [], 'an unknown UID is dropped');
  assert.equal(routerData('').tally.get(2)?.get(1), 0, 'and does not land on router A');
});

test('protected emits protectedRows for every router, and protectedOther only for routers after the first', () => {
  assert.deepEqual(emitted({ t: 'protected', routerUid: 'aaa', u: [[2, 1, -1]] }), ['protectedRows', 'tally']);
  assert.equal(S.prot.has(2), false, 'router A frees in S.prot');
  assert.deepEqual(emitted({ t: 'protected', routerUid: 'bbb', u: [[6, 1, -1]] }), ['protectedOther', 'protectedRows', 'tally']);
  assert.equal(routerData('bbb').prot.has(6), false, 'router B frees in its own record');
  assert.deepEqual(emitted({ t: 'protected', routerUid: 'zzz', u: [[2, 1, 7]] }), [], 'an unknown UID is dropped');
  assert.equal(S.prot.has(2), false);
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

test('item() gives home to the first router and router to the others; routerOfItem makes home blank', () => {
  const a = dstItem(2);
  const b = dstItem(6, '', 'bbb');
  assert.equal(a.home, 'aaa');
  assert.equal(a.router, undefined);
  assert.equal(b.router, 'bbb');
  assert.equal(b.home, undefined);
  assert.equal(routerOfItem(a), '', 'router A is sent as blank');
  assert.equal(routerOfItem(b), 'bbb');
  assert.equal(routerOfItem({ router: 'aaa' }), '', 'the UID of router A is also sent as blank');
  assert.equal(routerOfItem({ home: 'old' }), 'old', 'a home that is no longer the first router stays');
  assert.equal(routerOfItem({}), '', 'a persisted item with no UID is the first router');
  assert.equal(srcItem(0, '', 'aaa').home, 'aaa', 'the UID of router A makes a home item too');
});
