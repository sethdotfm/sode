import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { presetKeysProblem, resolveKeys, withNewKey, followMove, dropKeys, cleanPresetKeys, presetRef } from '../presetkeyrules.js';

// The Go tests read the same cases (internal/config/presetkeys_test.go).
const doc = JSON.parse(readFileSync(new URL('./presetkey_cases.json', import.meta.url), 'utf8'));
const has = (list) => (ref) => list.includes(ref);

test('presetKeysProblem: the shared cases, with the server’s words', () => {
  for (const c of doc.problems) assert.equal(presetKeysProblem(c.owner, c.keys), c.problem, JSON.stringify(c));
});

test('resolveKeys: the shared cases', () => {
  for (const c of doc.resolve) assert.deepEqual(resolveKeys(c.own, c.everyone, has(c.live)), c.want, c.why);
});

test('withNewKey: the shared cases', () => {
  for (const c of doc.assign) assert.deepEqual(withNewKey(c.map, c.resolved, has(c.exists), c.preset), c.want, c.why);
});

test('followMove: the shared cases', () => {
  for (const c of doc.follow) assert.deepEqual(followMove(c.own, c.everyone, has(c.exists), c.from, c.to), c.want, c.why);
});

test('dropKeys: the shared cases', () => {
  for (const c of doc.drop) assert.deepEqual(dropKeys(c.map, c.preset), c.want, c.why);
});

test('cleanPresetKeys: a stored map that is not right reads as what can be kept', () => {
  assert.deepEqual(cleanPresetKeys(null), []);
  assert.deepEqual(cleanPresetKeys('x'), []);
  assert.deepEqual(
    cleanPresetKeys([
      { key: 3, preset: 'preset:local:b' },
      { key: 1, preset: ' preset:global:a ' },
      { key: 3, preset: 'preset:local:c' },
      { key: 12, preset: 'preset:local:d' },
      { key: 2, preset: 'page:log' },
      { key: '4', preset: 'preset:local:e' },
      null,
    ]),
    [
      { key: 1, preset: 'preset:global:a' },
      { key: 3, preset: 'preset:local:b' },
    ],
  );
  assert.equal(presetRef('user', 'x1'), 'preset:user:x1');
});
