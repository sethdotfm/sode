import test from 'node:test';
import assert from 'node:assert/strict';
import './domstub.mjs';

const { pinWarning } = await import('../pinwarning.js');
const { SIMPLE_PIN } = await import('../setupwizardrules.js');

class Node {
  attrs = {};
  kids = [];
  writes = [];
  heard = null;
  id = '';
  value = '';
  get textContent() {
    return this.writes.at(-1) ?? this.kids.join('');
  }
  set textContent(t) {
    this.writes.push(t);
  }
  append(k) {
    this.kids.push(k);
  }
  setAttribute(k, v) {
    this.attrs[k] = v;
  }
  removeAttribute(k) {
    delete this.attrs[k];
  }
  toggleAttribute(k, on) {
    if (on) this.attrs[k] = '';
    else delete this.attrs[k];
  }
  addEventListener(_, f) {
    this.heard = f;
  }
}

test('the simple-PIN warning changes its live region, keeps its room and describes the PIN field only while it shows', () => {
  globalThis.document = { createElement: () => new Node() };
  const pin = new Node();
  const [note, said] = pinWarning('w', pin).kids;
  const type = (v) => {
    pin.value = v;
    pin.heard();
  };
  const state = () => [said.textContent, 'data-slot-off' in note.attrs, pin.attrs['aria-describedby']];
  assert.equal(said.attrs.role, 'status');
  assert.deepEqual(state(), ['', true, undefined]);
  type('1111');
  assert.deepEqual(state(), [SIMPLE_PIN, false, 'w-said']);
  type('11111');
  assert.equal(said.writes.length, 1, 'one more digit says it again');
  assert.equal(note.textContent, SIMPLE_PIN);
  type('2468');
  assert.deepEqual(state(), ['', true, undefined]);
  assert.equal(note.textContent, SIMPLE_PIN, 'the note lost its words, so its room');
});
