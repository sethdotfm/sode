import test from 'node:test';
import assert from 'node:assert/strict';
import { liveChange } from '../panelslive.js';

const p = (id, more = {}) => ({ id, name: id, rows: 4, cols: 8, cells: [], online: 0, watching: false, ...more });

test('an equal read changes nothing, also when only the online marks moved', () => {
  const old = [p('a'), p('b')];
  assert.deepEqual(pick(liveChange(old, [p('a', { online: 2 }), p('b')], 'a')), { list: false, open: 'same' });
});

test('a new panel changes the list and leaves the open panel', () => {
  const r = liveChange([p('b')], [p('a'), p('b')], 'b');
  assert.deepEqual(pick(r), { list: true, open: 'same' });
  assert.deepEqual(
    r.panels.map((x) => x.id),
    ['a', 'b'],
  );
});

test('a saved layout or name of the open panel changes it', () => {
  assert.equal(liveChange([p('a')], [p('a', { cells: [{ r: 1, c: 1, kind: 'take' }] })], 'a').open, 'changed');
  assert.equal(liveChange([p('a')], [p('a', { name: 'EVS 1' })], 'a').open, 'changed');
});

test('a deleted open panel is gone, and another deleted one only changes the list', () => {
  assert.deepEqual(pick(liveChange([p('a'), p('b')], [p('b')], 'a')), { list: true, open: 'gone' });
  assert.deepEqual(pick(liveChange([p('a'), p('b')], [p('b')], 'b')), { list: true, open: 'same' });
});

test('a new order changes the list', () => {
  assert.equal(liveChange([p('a'), p('b')], [p('b'), p('a')], 'a').list, true);
});

test('the page keeps its own watch over an older read', () => {
  assert.equal(liveChange([p('a', { watching: true })], [p('a')], 'a').panels[0].watching, true);
  assert.deepEqual(liveChange([p('a', { leftOutInstances: ['lobby'] })], [p('a', { leftOutInstances: [] })], 'a').panels[0].leftOutInstances, ['lobby']);
});

const pick = ({ list, open }) => ({ list, open });
