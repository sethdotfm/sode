import test from 'node:test';
import assert from 'node:assert/strict';
import { INSTANCE_ID_KEY, instanceId, moveInstanceId } from '../instanceid.js';
import { fromPanel } from '../panelwatchrules.js';

function storage(start = {}) {
  const kept = new Map(Object.entries(start));
  globalThis.localStorage = {
    getItem: (k) => kept.get(k) ?? null,
    setItem: (k, v) => kept.set(k, String(v)),
    removeItem: (k) => kept.delete(k),
  };
  return kept;
}

test('an ID is random hex that the server takes, and this browser keeps it', () => {
  storage();
  const id = instanceId('');
  assert.match(id, /^[0-9a-f]{32}$/);
  assert.equal(instanceId(''), id);
  storage();
  assert.notEqual(instanceId(''), id);
});

test('each name of a link has its own ID, and the stored name has one', () => {
  storage();
  const ids = ['', 'A', 'B', '__proto__'].map(instanceId);
  assert.equal(new Set(ids).size, 4);
  // The server ignores the case of a name.
  assert.deepEqual(['', ' a ', 'b', '__proto__'].map(instanceId), ids);
});

test('a new name in the address keeps the ID, and the old name gets a new one', () => {
  storage();
  const a = instanceId('A');
  const other = instanceId('B');
  moveInstanceId('A', 'B');
  assert.equal(instanceId('B'), a);
  assert.ok(![a, other].includes(instanceId('A')));
  // A second page of the same instance hears the rename too.
  const b = instanceId('B');
  moveInstanceId('gone', 'B');
  moveInstanceId('B', 'b');
  assert.equal(instanceId('B'), b);
});

test('a value that is no ID is replaced', () => {
  for (const bad of ['{', '[]', '"x"', 'null', '{"":"short"}', '{"":7}']) {
    storage({ [INSTANCE_ID_KEY]: bad });
    const id = instanceId('');
    assert.match(id, /^[0-9a-f]{32}$/, bad);
    assert.equal(instanceId(''), id, bad);
  }
});

test('with blocked storage a page with no name has an ID until it closes, and a named page goes by its name', () => {
  globalThis.localStorage = {
    getItem() {
      throw new Error('blocked');
    },
    setItem() {
      throw new Error('blocked');
    },
  };
  const id = instanceId('');
  assert.match(id, /^[0-9a-f]{32}$/);
  assert.equal(instanceId(''), id);
  assert.equal(instanceId('Lobby'), '');
});

test('a call of a panel page carries the ID beside the name', () => {
  assert.deepEqual(fromPanel({}, 'p-1', 'Lobby', 'abc').headers, { 'X-Sode-Panel': 'p-1', 'X-Sode-Instance': 'Lobby', 'X-Sode-Instance-Id': 'abc' });
  assert.deepEqual(fromPanel({}, 'p-1', '', 'abc').headers, { 'X-Sode-Panel': 'p-1', 'X-Sode-Instance-Id': 'abc' });
});
