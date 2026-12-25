// The page parts of the import's router names step. el makes plain nodes here, so a test reads the texts.
import { test } from 'node:test';
import assert from 'node:assert/strict';

class Node {
  constructor(tag) {
    Object.assign(this, {
      tag,
      kids: [],
      dataset: {},
      style: {},
      attrs: {},
      options: [],
      classList: { add() {}, remove() {}, toggle() {}, contains: () => false },
    });
  }
  append(...xs) {
    this.kids.push(...xs.filter((x) => x !== '' && x != null));
  }
  setAttribute(k, v) {
    this.attrs[k] = v;
  }
  getAttribute(k) {
    return this.attrs[k] ?? null;
  }
  addEventListener() {}
  querySelector() {
    return null;
  }
  querySelectorAll() {
    return [];
  }
  set textContent(t) {
    this.kids = [t];
  }
  get textContent() {
    return this.kids.map((k) => (k instanceof Node ? k.textContent : String(k))).join('');
  }
  all() {
    return [this, ...this.kids.flatMap((k) => (k instanceof Node ? k.all() : []))];
  }
}
const stub = () => new Proxy(function () {}, { get: (t, k) => (k === Symbol.toPrimitive ? () => '' : stub()), apply: () => stub(), set: () => true });
const make = { createElement: (t) => new Node(t), createElementNS: (_, t) => new Node(t), createTextNode: (t) => t };
globalThis.document = new Proxy(function () {}, { get: (_, k) => make[k] ?? stub()[k], set: () => true });
globalThis.localStorage = { getItem: () => null, setItem() {}, removeItem() {} };

const { remapState, remapView } = await import('../importremap.js');

test('a row has the number of the file router, and its choices have the numbers of the target', () => {
  const refs = [{ key: 'f:source:23', kind: 'source', n: 23, name: 'CAM 3', presets: 1 }];
  const check = {
    plan: {
      remap: {
        routers: [{ uid: 'f', title: 'Truck', target: 'live', default: 'live', offset: 1, candidates: [], refs }],
        targets: [{ uid: 'live', title: 'Studio A', offset: 100, sources: [{ n: 40, name: 'CAM 03' }], destinations: [] }],
      },
    },
  };
  const nodes = remapView(remapState(check), { onChange() {}, onRouter() {}, fmt: String }).flatMap((n) => (n instanceof Node ? n.all() : []));
  const row = nodes.find((n) => n.dataset.row === 'f:source:23');
  assert.match(row.all().find((n) => n.tag === 'strong').textContent, /\b24\b/);
  const pick = nodes.find((n) => n.tag === 'select' && n.dataset.key === 'remap:f:source:23');
  assert.match(pick.attrs['aria-label'], /\b24\b/);
  assert.ok(
    pick.all().some((n) => n.tag === 'option' && /CAM 03 \(140\)/.test(n.textContent)),
    pick.textContent,
  );
});
