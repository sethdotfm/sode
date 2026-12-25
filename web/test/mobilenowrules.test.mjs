import test from 'node:test';
import assert from 'node:assert/strict';
import { nowRows, nowLine, goStop, NOW_ROWS } from '../mobilenowrules.js';

const row = (text, levels) => ({ text, levels });

test('one source is one line with its levels', () => {
  assert.equal(nowLine([row('CAM 7', 'all levels')]), 'Now CAM 7, all levels');
  assert.equal(nowLine([]), '');
});

test('a split destination says how many sources it has before their names', () => {
  assert.equal(nowLine([row('CAM 1', 'levels 1-4'), row('CAM 7', 'level 5')]), 'Now 2 sources: CAM 1 on 1-4, CAM 7 on 5');
});

test('the card counts the sources that it does not show', () => {
  const g = ['a', 'b', 'c', 'd', 'e'];
  assert.deepEqual(nowRows(g.slice(0, NOW_ROWS), false), { rows: ['a', 'b', 'c'], more: 0 });
  assert.deepEqual(nowRows(g, false), { rows: ['a', 'b'], more: 3 });
  assert.deepEqual(nowRows(g, true), { rows: g, more: 0 });
});

test('Go is off for a take that sends nothing, and the words say why', () => {
  assert.deepEqual(goStop({ total: 1 }), { off: false, text: '' });
  assert.deepEqual(goStop({ server: false, total: 1 }), { off: true, text: 'The Server link is down' });
  assert.deepEqual(goStop({ down: [''], total: 1 }), { off: true, text: 'The Router link is down' });
  assert.deepEqual(goStop({ down: ['B'], total: 1 }), { off: true, text: 'Router B is down' });
  assert.deepEqual(goStop({ title: 'Not in your Rights', total: 1 }), { off: true, text: 'Not in your Rights' });
  assert.deepEqual(goStop({ title: 'x', holds: ['Router lock by device 9'], total: 1 }), { off: true, text: 'Router lock by device 9' });
  assert.deepEqual(goStop({ title: 'x', holds: ['a', 'b'], total: 2 }), { off: true, text: 'All 2 destinations are protected' });
});

test('a take with some protected destinations stays on and counts what it leaves out', () => {
  assert.deepEqual(goStop({ holds: ['a'], total: 3 }), { off: false, text: '1 of 3 left out: protected' });
});
