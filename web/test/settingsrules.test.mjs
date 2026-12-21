import test from 'node:test';
import assert from 'node:assert/strict';
import { intProblem, namesTimeText, positionTip, hiddenRouterChoice, hiddenProblem } from '../settingsrules.js';

const e = (key, value, type = 'int') => ({ key, type, value });

test('blank idle time is fine (means 0)', () => {
  assert.equal(intProblem([e('autoLockMinutes', '')]), null);
});
test('whole numbers pass', () => {
  assert.equal(intProblem([e('autoLockMinutes', '5'), e('pollSeconds', ' 60 ')]), null);
});
test('decimals and words fail', () => {
  assert.equal(intProblem([e('autoLockMinutes', '1.5')]).key, 'autoLockMinutes');
  assert.equal(intProblem([e('autoLockMinutes', 'abc')]).key, 'autoLockMinutes');
});
test('other blank numbers fail, non-int fields are ignored', () => {
  assert.equal(intProblem([e('pollSeconds', '')]).key, 'pollSeconds');
  assert.equal(intProblem([e('name', 'x', 'text')]), null);
});
test('a key left out of the config does not matter: only field values are read', () => {
  assert.equal(intProblem([e('autoLockMinutes', '0')]), null);
});

const fmt = (iso) => `T${iso}`;
test('saved names show their time until the first read', () => {
  assert.equal(namesTimeText({ at: '0001-01-01T00:00:00Z', savedAt: '2026-11-12T14:02:00Z' }, fmt), 'Names from T2026-11-12T14:02:00Z');
  assert.equal(namesTimeText({ at: null, savedAt: '2026-11-12T14:02:00Z' }, fmt), 'Names from T2026-11-12T14:02:00Z');
});
test('a read wins over the saved time', () => {
  assert.equal(namesTimeText({ at: '2026-11-18T09:00:00Z', savedAt: '2026-11-12T14:02:00Z' }, fmt), 'Last re-read T2026-11-18T09:00:00Z');
});
test('no names yet', () => {
  assert.equal(namesTimeText({ at: '0001-01-01T00:00:00Z', savedAt: null }, fmt), 'Not read yet');
});

test('positionTip: the level of each router that takes a color position', () => {
  const lv = (labels) => labels.map((label, i) => ({ ui: i + 1, label }));
  const routers = [
    { prefix: 'A', levels: lv(['1', '2', '3']) },
    { prefix: 'B', levels: lv(['0', '1']) },
    { prefix: 'C', levels: lv(['V', '1', '2']) },
  ];
  assert.equal(positionTip(1, routers), 'Position 1. A: 1, B: 0, C: V.');
  assert.equal(positionTip(3, routers), 'Position 3. A: 3, C: 2.');
  assert.equal(positionTip(9, routers), 'Position 9. No router has this many levels.');
  assert.equal(positionTip(1, routers.slice(0, 1)), '', 'one router: no tip');
});

test('the Hidden destinations router select shows only with two or more routers', () => {
  const name = (r) => r.title;
  const a = { uid: 'a0a0a0a0', title: 'A' },
    b = { uid: 'b0b0b0b0', title: 'B' };
  assert.equal(hiddenRouterChoice('', [a], name).hidden, true);
  const two = hiddenRouterChoice('', [a, b], name);
  assert.equal(two.hidden, false);
  assert.deepEqual(two.opts, [
    { value: '', text: 'No router' },
    { value: 'a0a0a0a0', text: 'A' },
    { value: 'b0b0b0b0', text: 'B' },
  ]);
  assert.deepEqual(hiddenRouterChoice('gone', [a, b], name).opts.at(-1), { value: 'gone', text: 'gone' }, 'a stored router stays');
});

test('Hidden destinations refuse number terms with no router when Sode has two or more routers', () => {
  assert.deepEqual(hiddenProblem('9, MON', '', 2), { text: 'Number terms need a router.', router: true });
  assert.equal(hiddenProblem('9, MON', 'a0a0a0a0', 2), null);
  assert.equal(hiddenProblem('9, MON', '', 1), null, 'one router: the numbers are its');
  assert.equal(hiddenProblem('MON, "CAM 1", /^X/', '', 2), null, 'name terms match on every router');
  assert.equal(hiddenProblem("'unclosed", '', 2).router, false);
});
