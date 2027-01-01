// The key tables of docs/reference.md and the lists behind Ctrl+? (web/index.html, web/panel.html) hold the same keys.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = (f) => readFileSync(new URL(`../../${f}`, import.meta.url), 'utf8');
const NAMES = 'Tab|Enter|Esc|Space|Backspace|Delete|Home|End|PgUp|PgDn|F1|F2|Arrows|[↑↓←→]|arrows|move|click|right-click';
const CHORD = new RegExp(`(?:(?:Ctrl\\*?|Alt|Shift)\\+)*(?:\`[^\`]+\`|(?:${NAMES})(?![\\w-])|(?<=\\+)[a-z0-9,/?](?!\\w))`, 'g');
const ARROWS = ['↑', '↓', '←', '→'];
const text = (html) =>
  html
    .split(/<[^>]*>/)
    .join('')
    .replaceAll('&gt;', '>')
    .replaceAll('&lt;', '<')
    .replaceAll('&amp;', '&');

// One form for both: Ctrl* is Cmd on a Mac, modifiers in one order, and a letter key has no backquotes.
function chord(s) {
  const parts = s === '+' ? ['+'] : s.replaceAll('`', '').split(/(?<=.)\+/);
  const key = parts.pop();
  return [...parts.toSorted(), key].join('+');
}
const spread = (k) => (/arrows$/i.test(k) ? ARROWS.map((a) => k.replace(/arrows$/i, a)) : [k]);

const HTML_KEY = { mod: 'Ctrl*', ctrl: 'Ctrl', alt: 'Alt', shift: 'Shift', enter: 'Enter', up: '↑', down: '↓', home: 'Home', end: 'End' };
const spec = (s) =>
  s
    .split('+')
    .map((p) => HTML_KEY[p] ?? p)
    .join('+');

// A <dt> as chords: <kbd>⇧</kbd>+click and <kbd>Alt</kbd>+<kbd>↑</kbd> <kbd>↓</kbd> each join over the +.
function dtKeys(dt) {
  const s = dt.replace(/<kbd(?: data-key="([^"]*)")?>([^<]*)<\/kbd>/g, (_, k, t) => {
    const key = k
      ? spec(k)
      : text(t)
          .replace(/^⇧(?=.)/, 'Shift+')
          .replace(/^⇧$/, 'Shift');
    return `\u0001${key}\u0002`;
  });
  const out = [];
  let mod = '';
  for (const [, key, plus, word] of s.matchAll(/\u0001([^\u0002]*)\u0002(\+)?(click|move)?|right-click/g)) {
    if (key === undefined) out.push('right-click');
    else if (word) out.push(`${key}+${word}`);
    else if (plus) mod = key;
    else out.push(mod ? `${mod}+${key}` : key);
  }
  return out;
}

function htmlLists(f) {
  const out = {};
  for (const [, name, dl] of read(f).matchAll(/<div class="bl-label sode__label">([^<]*)<\/div>\s*<dl>([\s\S]*?)<\/dl>/g)) {
    const rows = [...dl.matchAll(/<dt>([\s\S]*?)<\/dt><dd>([\s\S]*?)<\/dd>/g)];
    if (rows.length) out[name] = rows.map(([, dt, dd]) => ({ keys: dtKeys(dt).map(chord), does: text(dd) }));
  }
  return out;
}

// A table with two columns is one list, and it is under the empty name.
function docLists(heading) {
  const part = read('docs/reference.md').split(`\n### ${heading}\n`)[1].split(/\n##/)[0];
  const out = {};
  for (const line of part.split('\n').filter((l) => /^\| (?!Where|Key )/.test(l))) {
    const cells = line.slice(2, -2).split(' | ');
    const does = cells.pop();
    const keys = [...cells.pop().matchAll(CHORD)].flatMap(([k]) => spread(k)).map(chord);
    (out[cells[0] ?? ''] ??= []).push({ keys, does });
  }
  return out;
}

const main = htmlLists('web/index.html');
const panel = htmlLists('web/panel.html');
const doc = docLists('Main page');
const grid = docLists('Grid panels');
// [the list, the rows of the reference]
const PAIRS = [
  ['Patch boxes', main['Patch boxes'], doc.Boxes],
  ['Grid popup', main['Grid popup'], doc['Grid popup']],
  ['Match lists', main['Match lists (Source, Destination)'], doc['Match lists']],
  ['Presets', main.Presets, doc.Presets],
  ['Presets dialog', main['Presets dialog'], doc['Presets dialog']],
  ['Preset editor', main['Add routes from the patch boxes (in the preset editor)'], doc['Preset editor']],
  ['Settings', main.Settings, doc.Settings],
  ['Anywhere', main.Anywhere, doc.Anywhere],
  ['Keyboard mode', main['Keyboard mode (History)'], docLists('Keyboard mode')['']],
  ['Palette', main.Palette, docLists('Palette')['']],
  ['Cursor', panel.Cursor, grid.Grid],
  ['Bars', panel['Source bar and Destination bar'], grid['Source and Destination bars']],
  ['Crosspoints', panel.Crosspoints, grid.Crosspoints],
  ['Find', panel.Find, grid.Find],
  ['Panel, anywhere', panel.Anywhere, grid.Anywhere],
];
// Keys that one side has on purpose. The examples of a typed list are not keys.
const ONLY_LIST = {
  'Patch boxes': ['11-13', 'Rec 1-4', 'MV 1-4 PIP 1', 'MV 1-4 PIP 1-2'],
  Presets: ['p'],
  'Keyboard mode': ['Ctrl*+j', 'Ctrl*+k'],
};
const ONLY_DOC = { 'Presets dialog': ['F2', 'Backspace'], 'Keyboard mode': ['p'] };
const all = (rows) => new Set(rows.flatMap((r) => r.keys));

test('each list of keys is in the reference, and the reference has no other keys', () => {
  assert.equal(PAIRS.length, Object.keys(main).length + Object.keys(panel).length, 'each list has its pair');
  const bad = [];
  for (const [name, list, rows] of PAIRS) {
    assert.ok(list && rows, `${name} is on both sides`);
    const [a, b] = [all(list), all(rows)];
    for (const k of a) if (!b.has(k) && !ONLY_LIST[name]?.includes(k)) bad.push(`${name}: the reference has no ${k}`);
    for (const k of b) if (!a.has(k) && !ONLY_DOC[name]?.includes(k)) bad.push(`${name}: the list has no ${k}`);
  }
  assert.deepEqual(bad, []);
});

test('Esc and Backspace do the same in the reference as in the list', () => {
  for (const [name, list, rows] of PAIRS)
    for (const key of ['Esc', 'Backspace']) {
      const of = (x) => x.filter((r) => r.keys.length === 1 && r.keys[0] === key).map((r) => r.does);
      assert.deepEqual(of(rows), of(list), `${name}: ${key}`);
    }
});
