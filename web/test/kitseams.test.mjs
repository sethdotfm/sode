// Seams of the move to Belay Lab UI (ADR 0014) that a file scan can check. The browser checks are in
// internal/app/kitseams_browser_test.go.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync, existsSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join, relative } from 'node:path';

const web = join(dirname(fileURLToPath(import.meta.url)), '..');
const repo = join(web, '..');
const self = fileURLToPath(import.meta.url);
const read = (dir, re) =>
  readdirSync(dir)
    .filter((f) => re.test(f))
    .map((f) => join(dir, f))
    .filter((f) => f !== self)
    .map((f) => [relative(repo, f), readFileSync(f, 'utf8')]);
const manual = join(web, 'manual');
const sources = [
  ...read(web, /\.(js|css|html|svg|json)$/),
  ...read(manual, /\.(js|css|html)$/),
  ...read(join(web, 'test'), /\.m?js$/),
  ...read(join(repo, 'internal', 'app'), /\.go$/),
];
const hits = (re, from = sources) => from.flatMap(([f, s]) => s.split('\n').flatMap((line, i) => (re.test(line) ? [`${f}:${i + 1}`] : [])));

// The old kit's names are built here from parts, so this file does not find itself through a copy.
const OLD = 'p' + 'b';

test('no name or path of the old kit in web/, web/test or internal/app', () => {
  assert.deepEqual(hits(new RegExp(`(^|[^\\w-])(--)?${OLD}-[a-z]`)), []);
  assert.deepEqual(hits(new RegExp(`vendor/${OLD}`.replace(OLD, 'patch' + 'bay'), 'i')), []);
  assert.equal(existsSync(join(web, 'vendor', 'patch' + 'bay')), false);
});

// Takes stay amber with the churning-letter confirm, so the kit's arm-then-fire guard would ask a second time.
test("no page loads the kit's guard.js, and nothing carries its data-guard", () => {
  const pages = sources.filter(([f]) => !f.includes('test'));
  assert.deepEqual(hits(/(^|[^\w])guard\.js|data-guard\b|dataset\.guard\b|data-agent-confirm|dataset\.agentConfirm/, pages), []);
});

// Sode never overrides a kit class (ADR 0014). A gap is a sode- class beside the bl- class on the element. A selector
// with no Sode part changes the kit on every page. A bl- part in a Sode container (`.sode__field .bl-input`) lays out
// a kit part in a Sode box. The count of those in each file can only go down. A new rule puts a sode- class on it.
const css = [...readdirSync(web), 'manual/manual.css']
  .filter((f) => f.endsWith('.css'))
  .map((f) => [f, readFileSync(join(web, f), 'utf8').replace(/\/\*[\s\S]*?\*\//g, (c) => c.replace(/[^\n]/g, ' '))]);
// Splits at top level only, so a comma or a space inside :is(…) or […] stays.
const splitTop = (s, sep) => {
  const out = [];
  let depth = 0;
  let cur = '';
  for (const c of s) {
    if (c === '(' || c === '[') depth++;
    if (c === ')' || c === ']') depth--;
    if (depth === 0 && sep.test(c)) {
      out.push(cur);
      cur = '';
    } else cur += c;
  }
  return [...out, cur].map((x) => x.trim()).filter(Boolean);
};
// :has(…) looks at other elements, so its bl- classes are not the compound's own.
const ownPart = (compound) => compound.replace(/:has\((?:[^()]|\([^()]*\))*\)/g, '');
const kitOnly = (compound) => /\.bl-/.test(ownPart(compound)) && !/\.sode[-_]/.test(ownPart(compound));
const sodePart = (compound) => /\.sode[-_]|#[\w-]|\[data-sode-/.test(ownPart(compound));
const selectors = css.flatMap(([f, s]) =>
  [...s.matchAll(/([^{};]+)\{/g)]
    .map((m) => [f, m[1].trim(), s.slice(0, m.index + m[0].length).split('\n').length])
    .filter(([, sel]) => sel && !sel.startsWith('@') && !/^(from|to|\d+%)\b/.test(sel))
    .flatMap(([file, sel, line]) => splitTop(sel, /,/).map((one) => [file, one, line, splitTop(one, /[\s>+~]/)])),
);

test('no Sode CSS selector overrides a kit class', () => {
  const global = selectors.filter(([, , , parts]) => parts.some(kitOnly) && !parts.some(sodePart));
  assert.deepEqual(
    global.map(([f, one, line]) => `${f}:${line} ${one}`),
    [],
  );
});

// Kit parts inside a Sode container, by file. Lower a number when a rule goes; never raise one.
const SCOPED = {
  'approvalcards.css': 1,
  'bar.css': 3,
  'base.css': 30,
  'desktop.css': 2,
  'exportimport.css': 4,
  'gridpanel.css': 8,
  'gridpanelphone.css': 2,
  'gridpopup.css': 1,
  'history.css': 31,
  'lock.css': 11,
  'log.css': 3,
  'mobile.css': 6,
  'palette.css': 4,
  'panelmon.css': 1,
  'panels.css': 14,
  'routers.css': 3,
  'setup.css': 5,
  'tiepicker.css': 5,
};
test('kit parts inside a Sode container do not grow', () => {
  const counts = {};
  for (const [f, , , parts] of selectors) if (kitOnly(parts.at(-1)) && parts.some(sodePart)) counts[f] = (counts[f] ?? 0) + 1;
  const over = Object.entries(counts).filter(([f, n]) => n > (SCOPED[f] ?? 0));
  assert.deepEqual(over, [], JSON.stringify(counts));
});

// The kit says to set a token in app CSS (llms.txt): these three are Sode's, each with its reason where it is set.
// Any other kit token is read, never set.
const TOKENS = new Set(['--bl-font-num', '--bl-border-w', '--bl-accent-bar-w']);
// The Role colors set the kit's role and commit colors, in sodecolors.css only (ADR 0014 addendum, 2026-12-20).
const ROLE_TOKENS = new Set([
  '--bl-source',
  '--bl-source-hover',
  '--bl-dest',
  '--bl-dest-hover',
  '--bl-commit',
  '--bl-commit-hover',
  '--bl-commit-fill',
  '--bl-commit-fill-hover',
  '--bl-text-on-commit',
]);
const owned = (f, t) => TOKENS.has(t) || (f.endsWith('sodecolors.css') && ROLE_TOKENS.has(t));
test('Sode CSS sets no kit token but the three it owns and the Role colors', () => {
  const set = css.flatMap(([f, s]) =>
    s.split('\n').flatMap((l, i) => [...l.matchAll(/(--bl-[\w-]+)\s*:/g)].filter((m) => !owned(f, m[1])).map((m) => `${f}:${i + 1} ${m[1]}`)),
  );
  assert.deepEqual(set, []);
});

// Each kit class whose look Sode changes goes with its sode- class, so a new field or button looks as the others do.
const PAIRS = [
  ['bl-number-wrap', 'sode-number'],
  ['bl-modal__footer', 'sode-foot'],
  ['bl-toast-stack', 'sode-toasts'],
];
test('each kit class that Sode restyles has its sode- class beside it', () => {
  const pages = sources.filter(([f]) => /^web\/[^/]+\.(js|html)$/.test(f));
  const alone = PAIRS.flatMap(([kit, own]) =>
    hits(new RegExp(`^(?!.*(classList|\\.contains\\(|querySelector|closest\\(|^\\s*//)).*(?<![.\\w-])${kit}(?![\\w-])(?!.*${own})`), pages).map(
      (h) => `${h} ${kit}`,
    ),
  );
  assert.deepEqual(alone, []);
});
