// Hard rules 5, 7 and 8 (AGENTS.md): one state has one word, one icon and one color on each page. On a panel, yellow is Take
// or what waits for it. The scan reads the text of the panel pages. falsesignals.mjs has the places that wait for a fix.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';
import { PAGE_STATES } from '../statewords.js';
import { LATER } from './falsesignals.mjs';
import { declarations } from './cssread.mjs';

const web = join(dirname(fileURLToPath(import.meta.url)), '..');
const read = (f) => readFileSync(join(web, f), 'utf8');
const used = new Set();
const later = (file, text) => {
  const hit = LATER.find((e) => e.file === file && e.has.test(text));
  if (hit) used.add(hit);
  return !!hit;
};

// The scripts of a panel page that is running. The editor, the lists and the pickers show no state of a route.
const RUN = /^(panel(view|tile|buttons|row|rules|run|model|queue|keepalive|update|stopped|wait)|pipface|gridpanel\w*)\.js$/;
const scripts = readdirSync(web).filter((f) => RUN.test(f));
const code = (src) => src.replace(/\/\*[\s\S]*?\*\//g, (c) => c.replace(/[^\n]/g, ' ')).replace(/(^|\s)\/\/.*$/gm, '$1');
const lines = (f) =>
  code(read(f))
    .split('\n')
    .map((text, i) => ({ text: text.trim(), at: `${f}:${i + 1}` }));

const COLORS = ['yellow', 'green', 'red', 'white', 'gray', 'orange'];
const FAILURES = ['failed', 'down'];

test('each page gives a word and an icon to one state only', () => {
  for (const [page, states] of Object.entries(PAGE_STATES)) {
    for (const part of ['word', 'icon']) {
      const seen = Object.values(states)
        .map((s) => s[part].toLowerCase())
        .filter(Boolean);
      assert.deepEqual(seen, [...new Set(seen)], `${page}: a second use of one ${part}`);
    }
  }
});

test('a state has the same word on each page', () => {
  const words = new Map();
  const bad = [];
  for (const [page, states] of Object.entries(PAGE_STATES))
    for (const [name, s] of Object.entries(states)) {
      if (!s.word) continue;
      if (!words.has(name)) words.set(name, s.word);
      else if (words.get(name) !== s.word && !later('statewords.js', `${page} ${name}`)) bad.push(`${page} ${name}: ${s.word}`);
    }
  assert.deepEqual(bad, []);
});

test('yellow waits for Take, red is a failure, and no state is orange', () => {
  const bad = [];
  for (const [page, states] of Object.entries(PAGE_STATES))
    for (const [name, s] of Object.entries(states)) {
      const at = `${page} ${name}`;
      assert.ok(COLORS.includes(s.color), `${at}: ${s.color}`);
      if (s.color === 'yellow') assert.equal(name, 'next', at);
      assert.equal(s.color === 'red', FAILURES.includes(name), at);
      if (s.color === 'orange' && !later('statewords.js', at)) bad.push(at);
    }
  assert.deepEqual(bad, []);
});

test('the scripts of a panel page read the words and the icons of a state from the table', () => {
  const words = new Set(
    Object.values(PAGE_STATES).flatMap((p) =>
      Object.values(p)
        .map((s) => s.word)
        .filter(Boolean),
    ),
  );
  const icons = new Set(
    Object.values(PAGE_STATES.multiview)
      .map((s) => s.icon)
      .filter(Boolean),
  );
  const quoted = (list, pre = '') => new RegExp(`${pre}['"\`](${[...list].join('|')})['"\`]`);
  const word = quoted(words);
  const glyph = quoted(icons, String.raw`\bicon\(`);
  const bad = scripts.flatMap(lines).filter(({ text, at }) => (word.test(text) || glyph.test(text)) && !later(at.split(':')[0], text));
  assert.deepEqual(
    bad.map((x) => `${x.at} ${x.text}`),
    [],
    'a state word or a state icon outside statewords.js',
  );
});

// The jobs of yellow: Take, and the state that waits for it.
const TAKE = [
  { file: 'panelview.js', has: /take: 'bl-btn bl-btn--commit/ },
  { file: 'gridpaneltake.js', has: /bl-btn--commit.*'Take'/ },
  { file: 'panel.html', has: /id="confirm-ok">Take</ },
];
const TAKE_CSS = /sode-panel__take|sode-ov__k-take|sode-gridpanel__take|\[data-state="next"\]/;
const AMBER = /bl-btn--commit|bl-[a-z]+(__bar)?--warn\b|tone\('warn'|sode-(chip|badge)--staged/;

test('yellow on a panel page is Take or what waits for it, and nothing is orange', () => {
  const jobs = new Set();
  // A line of markup with no comments.
  const noComment = (text) =>
    text
      .split('<!--')
      .map((part, i) => (i ? part.split('-->').slice(1).join('-->') : part))
      .join('');
  const isTake = (file, text) => {
    const job = TAKE.find((e) => e.file === file && e.has.test(text));
    if (job) jobs.add(job);
    return !!job;
  };
  const bad = [...scripts, 'panel.html']
    .flatMap(lines)
    .filter(({ text }) => AMBER.test(noComment(text)))
    .filter(({ text, at }) => !isTake(at.split(':')[0], text) && !later(at.split(':')[0], text))
    .map((x) => `${x.at} ${x.text}`);
  for (const file of ['panels.css', 'gridpanel.css', 'sodeparts.css'])
    for (const d of declarations(read(file))) {
      if (!/--bl-(view|commit|status-warn)\b/.test(d.val) || TAKE_CSS.test(d.sel)) continue;
      if (!later(file, `${d.sel} ${d.prop}: ${d.val}`)) bad.push(`${file}:${d.line} ${d.sel} { ${d.prop}: ${d.val} }`);
    }
  assert.deepEqual(bad, []);
  assert.equal(jobs.size, TAKE.length, 'an entry of TAKE has no use');
});

// Rule 8. The files that draw an item of a router or a Take, and what shows that the router is down.
const DOWN = [
  ['paneltile.js', 'an item', /cellDown\(/],
  ['panelview.js', 'an item', /cellDown\(/],
  ['panelview.js', 'Take', /takeWhy\(/],
  ['routes.js', 'an item', /downNote\(/],
  ['mobilenow.js', 'an item', /downNote\(/],
  ['desktop.js', 'Take', /stopOf\(/],
  ['mobile.js', 'Take', /stopOf\(/],
  ['gridpopup.js', 'Take', /state\.why/],
  ['gridpanelnodes.js', 'an item', /isDown\(/],
  ['gridpaneltake.js', 'Take', /isDown\(/],
  ['widgets.js', 'an item', /isDown\(/],
  ['presetstrip.js', 'an item', /isDown\(/],
];
test('each place that draws an item or a Take knows when the router is down', () => {
  const bad = DOWN.filter(([file, what, sees]) => !sees.test(code(read(file))) && !later(file, `draws ${what}`));
  assert.deepEqual(bad, []);
});

test('each entry of falsesignals.mjs has a reason and still has a place that needs it', () => {
  for (const e of LATER) assert.ok(e.why.length > 40, `${e.file} ${e.has}: say why`);
  assert.deepEqual(
    LATER.filter((e) => !used.has(e)).map((e) => `${e.file} ${e.has}`),
    [],
    'take these off the list',
  );
});
