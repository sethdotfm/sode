import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { PANEL_CHIPS, chipsOf, withChips, pressChip, chipStates, noMatchText } from '../panelchips.js';
import { thumbCells, gridThumb } from '../panelsrules.js';

const ids = (list) => list.map((x) => x.id);
const kiosk = { id: 'a', settings: { kiosk: true } };
const both = { id: 'b', settings: { kiosk: true, fullscreen: true } };
const plain = { id: 'c', settings: {} };
const grid = { id: 'd', type: 'grid', settings: { mode: 'instant' } };
const all = [kiosk, both, plain, grid];

test('each chip comes from a setting of the panel', () => {
  assert.deepEqual(ids(chipsOf(plain)), []);
  assert.deepEqual(ids(chipsOf({})), []);
  assert.deepEqual(ids(chipsOf(both)), ['kiosk', 'fullscreen']);
  assert.deepEqual(ids(chipsOf(grid)), ['instant', 'grid']);
  assert.deepEqual(ids(chipsOf({ settings: { wake: true } })), ['wake']);
  assert.deepEqual(ids(chipsOf({ settings: { landscape: true } })), ['fullscreen', 'landscape'], 'landscape also goes to full screen');
  assert.deepEqual(ids(chipsOf({ settings: { mode: 'take', kiosk: false } })), []);
});

test('pressed chips combine: a panel needs all of them', () => {
  assert.deepEqual(ids(withChips(all, [])), ['a', 'b', 'c', 'd']);
  assert.deepEqual(ids(withChips(all, ['kiosk'])), ['a', 'b']);
  assert.deepEqual(ids(withChips(all, ['kiosk', 'fullscreen'])), ['b']);
  assert.deepEqual(ids(withChips(all, ['kiosk', 'grid'])), []);
});

test('a second press turns a chip off', () => {
  assert.deepEqual(pressChip([], 'kiosk'), ['kiosk']);
  assert.deepEqual(pressChip(['kiosk', 'grid'], 'kiosk'), ['grid']);
});

test('the chip set never changes; one that no panel has is disabled, but not while it is pressed', () => {
  const states = (panels, pressed) => chipStates(panels, pressed);
  assert.deepEqual(ids(states([], [])), ids(PANEL_CHIPS));
  assert.ok(states([], []).every((s) => s.disabled && !s.on));
  const off = states(all, ['kiosk']).filter((s) => s.disabled);
  assert.deepEqual(ids(off), ['landscape', 'wake']);
  const gone = states([plain], ['kiosk']).find((s) => s.id === 'kiosk');
  assert.deepEqual([gone.on, gone.disabled], [true, false]);
});

test('the empty line names what filters the list', () => {
  assert.equal(noMatchText('', []), '');
  assert.equal(noMatchText(' st a ', []), 'No panel has "st a" in its name.');
  assert.equal(noMatchText('', ['kiosk']), 'No panel has Kiosk mode.');
  assert.equal(noMatchText('', ['grid', 'kiosk', 'wake']), 'No panel has Kiosk mode, Stays awake and Grid panel.');
  assert.equal(noMatchText('zz', ['kiosk']), 'No panel has "zz" in its name and also Kiosk mode.');
});

test('the picture of a directory panel is the picture of the same panel on /panels', () => {
  const cells = [
    { r: 1, c: 1, kind: 'source', n: 4 },
    { r: 1, c: 1, kind: 'take' },
    { r: 2, c: 1, cs: 2, kind: 'take' },
    { r: 9, c: 1, kind: 'clear' },
  ];
  const picture = cells.map(({ r, c, cs, kind }) => ({ r, c, ...(cs ? { cs } : {}), kind }));
  const mine = thumbCells({ rows: 2, cols: 2, pages: [{ cells }] });
  assert.equal(mine.length, 2);
  assert.deepEqual(thumbCells({ rows: 2, cols: 2, picture }), mine);
  const two = [{ n: 1 }, { n: 2 }];
  assert.deepEqual(gridThumb({ sources: { count: 2 }, destinations: {} }), gridThumb({ sources: { members: two }, destinations: { members: 'all' } }));
});

test('the server sends each setting that a chip reads', () => {
  const go = readFileSync(new URL('../../internal/app/paneldirectory.go', import.meta.url), 'utf8');
  const list = /range \[\]string\{([^}]*)\} \{\n\t\tif s\[k\] == true/.exec(go)[1].match(/\w+/g);
  const mode = { mode: 'instant' };
  for (const c of PANEL_CHIPS) {
    if (c.id === 'grid') continue;
    const sent = [...list.map((k) => ({ [k]: true })), mode];
    assert.ok(
      sent.some((settings) => c.has({ settings })),
      `no sent setting shows ${c.id}`,
    );
  }
});
