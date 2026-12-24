// Lists and limits that the page and the server each hold. When they differ, a panel or a cell that the page makes is
// refused at the save. Reads the Go source, as exportrules.test.mjs does.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { KINDS, SHOW_KINDS, FIXED_MAX } from '../panelrules.js';
import { SHOW_PARTS } from '../pagecells.js';
import { PAGE_NAMES } from '../slugrules.js';
import { PAGE_MAX, PAGE_NAME_MAX } from '../panelpages.js';
import { ROWS_MAX, COLS_MAX } from '../gridmodel.js';
import { ART_MAX_BYTES } from '../sidebarrules.js';
import { ART_B_CHOICES } from '../panellook.js';
import { CELL_TONES } from '../cellcolor.js';

const go = (file) => readFileSync(new URL(`../../internal/app/${file}.go`, import.meta.url), 'utf8');
const find = (file, re) => {
  const m = go(file).match(re);
  assert.ok(m, `${file}.go has no ${re}`);
  return m[1];
};
// The names in Go lists that are not text there.
const NAMES = { mcpSource: 'source', mcpDestination: 'destination', panelDirectoryPage: 'public' };
const words = (body) =>
  body
    .split(',')
    .map((w) => w.trim())
    .filter(Boolean)
    .map((w) => NAMES[w] ?? JSON.parse(w));
const list = (file, name) => words(find(file, new RegExp(`var ${name} = \\[\\]string\\{([^}]*)\\}`)));
const number = (file, name) => {
  const [n, shift = 0] = find(file, new RegExp(`\\b${name}\\s+= ([0-9a-fx]+(?: << \\d+)?)`)).split(' << ');
  return Number(n) << Number(shift);
};

test('cell kinds and their fields', () => {
  assert.deepEqual(list('mcppanels', 'mcpCellKinds').sort(), [...KINDS].sort());
  assert.deepEqual(list('panelpagelist', 'colorCellKinds').sort(), [...SHOW_KINDS].sort());
  const parts = find('panelpagelist', /var cellShowParts = map\[string\]\[\]string\{(.*)\}\n/);
  const got = Object.fromEntries([...parts.matchAll(/"(\w+)": \{([^}]*)\}/g)].map(([, kind, body]) => [kind, words(body)]));
  assert.deepEqual(got, SHOW_PARTS);
  const tones = [...find('panelpagelist', /(case hasTone && .*):\n/).matchAll(/t != "(\w+)"/g)].map((m) => m[1]);
  assert.deepEqual(tones, CELL_TONES);
  const artB = new RegExp(find('artdefaults', /artBRe = regexp\.MustCompile\(`([^`]+)`\)/));
  assert.deepEqual(
    ART_B_CHOICES.filter((c) => !artB.test(c)),
    [],
  );
});

test('panel limits and reserved short names', () => {
  assert.equal(find('paneldirectory', /panelDirectoryPage\s*= "(\w+)"/), NAMES.panelDirectoryPage);
  assert.deepEqual(list('panelstore', 'panelPageNames'), PAGE_NAMES);
  assert.equal(number('panelstore', 'panelRowsMax'), ROWS_MAX);
  assert.equal(number('panelstore', 'panelColsMax'), COLS_MAX);
  assert.equal(number('panelstore', 'panelArtBytes'), ART_MAX_BYTES);
  assert.equal(number('panelpagelist', 'panelPageMax'), PAGE_MAX);
  assert.equal(number('panelpagelist', 'panelPageNameMax'), PAGE_NAME_MAX);
  assert.equal(number('panelfixed', 'panelFixedMax'), FIXED_MAX);
});
