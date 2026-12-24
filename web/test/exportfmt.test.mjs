import test from 'node:test';
import assert from 'node:assert/strict';
import { conflict, renameFor, applyChoices, defaultChoice, renameProblem, sizeProblem, jsonBytes, SOCKET_LIMIT, saveAsName } from '../exportfmt.js';

test('conflicts ignore case; renames are unique and at most 32 runes', () => {
  assert.equal(conflict('show open', ['Show Open']), 'Show Open');
  assert.equal(conflict('x', ['Show Open']), null);
  assert.equal(renameFor('Show', ['Show']), 'Show 2');
  assert.equal(renameFor('Show', ['Show', 'show 2']), 'Show 3');
  const long = 'é'.repeat(32);
  const r = renameFor(long, [long]);
  assert.ok([...r].length <= 32);
  assert.ok(r.endsWith(' 2'));
  assert.equal(defaultChoice('x'), 'both');
  assert.equal(defaultChoice(null), 'import');
  assert.match(renameProblem('', []), /required/);
  assert.match(renameProblem('a'.repeat(33), []), /at most 32/);
  assert.match(renameProblem('Show', ['SHOW']), /already in use/);
  assert.equal(renameProblem('Show 2', ['Show']), '');
});

test('applyChoices: replace in place, keep both renamed, skip, unique among rows', () => {
  const existing = [
    { name: 'A', v: 1 },
    { name: 'B', v: 2 },
  ];
  const incoming = [
    { name: 'a', v: 10 },
    { name: 'B', v: 20 },
    { name: 'C', v: 30 },
    { name: 'b', v: 40 },
    { name: 'D', v: 50 },
  ];
  const r = applyChoices(existing, incoming, [
    { choice: 'replace' },
    { choice: 'both', as: 'B copy' },
    { choice: 'import' },
    { choice: 'both' },
    { choice: 'skip' },
  ]);
  assert.deepEqual(
    r.list.map((x) => `${x.name}:${x.v}`),
    ['a:10', 'B:2', 'B copy:20', 'C:30', 'b 2:40'],
  );
  assert.equal(r.replaced, 1);
  assert.equal(r.added, 3);
  assert.equal(r.skipped, 1);
  assert.deepEqual(existing[0], { name: 'A', v: 1 }, 'input untouched');
});

test('applyChoices: Use current keeps the item here and adds nothing', () => {
  const r = applyChoices([{ name: 'A', v: 1 }], [{ name: 'A', v: 2 }], [{ choice: 'current' }]);
  assert.deepEqual(
    r.list.map((x) => `${x.name}:${x.v}`),
    ['A:1'],
  );
  assert.equal(r.added, 0);
});

test('applyChoices never creates a duplicate even when the choice is import', () => {
  const r = applyChoices([{ name: 'A' }], [{ name: 'A' }], [{ choice: 'import' }]);
  assert.deepEqual(
    r.list.map((x) => x.name),
    ['A', 'A 2'],
  );
});

test('size check refuses what the socket or the profile would', () => {
  assert.equal(sizeProblem('local', { presets: [] }), '');
  const big = Array.from({ length: 700 }, (_, i) => ({ name: 'P' + i, items: [{ src: i, dsts: Array.from({ length: 40 }, (_, k) => k), levels: [] }] }));
  assert.ok(jsonBytes(big) > SOCKET_LIMIT);
  assert.match(sizeProblem('global', { presets: big }), /Too big for one save .* fewer presets/);
  const mid = big.slice(0, 350);
  assert.ok(jsonBytes(mid) > 48 * 1024 && jsonBytes(mid) < SOCKET_LIMIT);
  assert.equal(sizeProblem('global', { presets: mid }), '');
  assert.match(sizeProblem('user', { presets: mid }), /profile holds at most 48 KiB/);
});

test('saveAsName suggests Name 2, or (mine) for Everyone, within 32 characters', () => {
  assert.equal(saveAsName('Open', 'local'), 'Open 2');
  assert.equal(saveAsName('Open', 'global'), 'Open (mine)');
  assert.equal(saveAsName('  ', 'local'), '');
  assert.equal(saveAsName('', ''), '');
  for (const sc of ['local', 'global']) assert.ok([...saveAsName('x'.repeat(40), sc)].length <= 32);
});
