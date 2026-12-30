// What a Source or Destination box holds (boxpick.js): a pick shows its ID as a chip and only its name as text.
import './domstub.mjs';
import test from 'node:test';
import assert from 'node:assert/strict';

let sock = null;
globalThis.document = new Proxy(document, { get: (t, k) => (k === 'baseURI' ? 'http://sode.test/' : t[k]) });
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

const { connect, srcItem } = await import('../core.js');
const { boxHold } = await import('../boxpick.js');

const router = (uid, prefix, srcs) => ({ uid, prefix, title: `Router ${prefix}`, numberOffset: 1, levels: [], srcs, dsts: [], tally: [] });
const A = [
  [0, 'Camera B'],
  [3, 'GFX'],
  [11, 'VTR'],
  [122, 'Camera A'],
  [123, 'Camera B'],
  [129, '4 ME 1'],
  [130, '4 ME 2'],
  [131, ''],
  [132, '12'],
];
const B = [
  [122, 'Camera A'],
  [123, 'Camera B'],
  [200, 'Camera C'],
];
function start(...routers) {
  connect();
  sock.onopen();
  sock.onmessage({ data: JSON.stringify({ t: 'hello', version: '', cfg: { filterSets: [], presets: [] }, routers }) });
}
const one = () => start(router('aaa', 'A', A));
const two = () => start(router('aaa', 'A', A), router('bbb', 'B', B));
const found = (h) => h.find('src').map((it) => it.label);
const held = (n, uid) => {
  const h = boxHold();
  h.put(srcItem(n - 1, '', uid));
  return h;
};

test('a pick shows its ID apart from its name, and reads as its whole label', () => {
  two();
  const h = held(123, 'bbb');
  assert.deepEqual([h.id, h.text, h.label, h.router], ['B.123', 'Camera A', 'B.123 Camera A', 'bbb']);
  one();
  assert.deepEqual([held(123).id, held(123).text], ['123', 'Camera A']);
});

test('one letter of the name changed: the pick goes, and the names are searched, the router of the pick first', () => {
  two();
  const h = held(123, 'bbb');
  h.edit('Camera B');
  assert.deepEqual([h.pick, h.id, h.router], [null, '', 'bbb']);
  assert.deepEqual(found(h), ['B.124 Camera B', 'A.1 Camera B', 'A.124 Camera B']);
  h.edit('Camera C');
  assert.equal(found(h)[0], 'B.201 Camera C');
});

test('an edited name that starts with digits, or is digits only, is a name and not a number', () => {
  one();
  const h = held(130);
  h.edit('4 ME 2');
  assert.deepEqual(found(h), ['131 4 ME 2']);
  const d = held(133);
  d.edit('1');
  assert.deepEqual(found(d).slice(0, 2), ['133 12', '130 4 ME 1'], 'no number 1');
  h.edit('4');
  assert.deepEqual(found(h), ['130 4 ME 1', '131 4 ME 2'], 'never the number 4');
});

test('typing over the whole pick, or after the text is empty, is a new search', () => {
  two();
  const h = held(123, 'bbb');
  h.edit('4', true);
  assert.equal(h.router, null);
  assert.equal(found(h)[0], 'A.4 GFX');
  const g = held(123, 'bbb');
  g.edit('Camera');
  g.edit('');
  g.edit('4');
  assert.equal(found(g)[0], 'A.4 GFX');
  const s = held(123, 'bbb');
  s.edit('A.4');
  assert.equal(found(s)[0], 'A.4 GFX', 'a text that shares nothing with the name was not an edit of it');
});

test('typed and pasted text finds what it found: number, prefix, name, both, a full label', () => {
  two();
  const typed = (t) => {
    const h = boxHold();
    h.edit(t);
    return found(h)[0];
  };
  assert.deepEqual(['123', 'B.123', 'B123', 'Camera B', 'B.cam', '123 cam', 'B.123 Camera A'].map(typed), [
    'A.123 Camera A',
    'B.123 Camera A',
    'B.123 Camera A',
    'A.1 Camera B',
    'B.123 Camera A',
    'A.123 Camera A',
    'B.123 Camera A',
  ]);
});

test('a router typed in front of an edited name is searched', () => {
  two();
  const h = held(124);
  h.edit('B.Camera B');
  assert.equal(h.router, 'bbb');
  assert.equal(found(h)[0], 'B.124 Camera B');
});

test('a pick with no name shows its number as text, so an edit of it is a number', () => {
  one();
  const h = held(132);
  assert.deepEqual([h.id, h.text], ['', '132']);
  h.edit('12');
  assert.equal(found(h)[0], '12 VTR');
});

test('a pick that the box still holds is its own best match, also with the same name on a lower number', () => {
  one();
  assert.deepEqual(found(held(124)).slice(0, 2), ['124 Camera B', '1 Camera B']);
});

test('+ typed into a pick gives the pick back', () => {
  one();
  const h = held(124);
  h.edit('Camera B+');
  assert.equal(h.takePlus(), true);
  assert.deepEqual([h.pick.label, h.text], ['124 Camera B', 'Camera B']);
  h.edit('Camera A');
  h.edit('Camera A+');
  assert.equal(h.takePlus(), true);
  assert.deepEqual([h.pick, h.text], [null, 'Camera A']);
  h.type('');
  h.edit('1+2+');
  assert.deepEqual([h.takePlus(), h.text], [true, '12'], 'pasted');
  h.put({ n: 1, num: '2', name: 'CAM+1', lname: 'cam+1', label: '2 CAM+1' });
  h.edit('CAM+2');
  assert.deepEqual([h.takePlus(), h.text], [false, 'CAM+2'], 'a + of the name itself');
});

test('a list typed from a name keeps its names, and never becomes a list of numbers', () => {
  one();
  const h = held(130);
  h.edit('4 ME 1-2');
  assert.equal(h.listText, '4 ME 1-2');
  h.edit('4-6');
  assert.equal(h.listText, '');
  h.type('4-6');
  assert.equal(h.listText, '4-6');
  two();
  h.type('B.4-6');
  assert.equal(h.listText, '4-6');
});
