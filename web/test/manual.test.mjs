// The manual (web/manual) must work from Sode, from GitHub Pages and from a folder with file://. So its pages load
// only files beside them, with relative addresses and classic scripts, and each internal link has a target.
import test from 'node:test';
import assert from 'node:assert/strict';
import { existsSync, readFileSync, readdirSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { filterFn } from '../filter.js';
import { PRESET_ROWS, SHEET_CORNER } from '../setupwizardrules.js';
import { DIR, PAGES, bodyOf, pageHtml, searchJs } from './manualframe.mjs';

const read = (f) => readFileSync(join(DIR, f), 'utf8');
const files = readdirSync(DIR).filter((f) => f.endsWith('.html'));
const web = dirname(DIR);

// Every address in a page, with its tag: a link is not a load.
const refs = (html) => [...html.matchAll(/<(\w+)\b[^>]*?\s(href|src|srcset|poster|data|action)="([^"]*)"/g)].map(([, tag, , url]) => ({ tag, url }));
const outside = (url) => /^([a-z][a-z0-9+.-]*:|\/)/i.test(url);

// The faults of one page: a load from another host or from the root of the host, and a broken internal link.
function faults(name, html, has = (path) => existsSync(path), text = read) {
  const bad = [];
  for (const { tag, url } of refs(html)) {
    if (outside(url)) {
      // A plain link to a web page loads nothing. It must be https.
      if (tag !== 'a' || !url.startsWith('https://')) bad.push(`${name}: <${tag}> loads ${url}`);
      continue;
    }
    const [path, id] = url.split('#');
    const file = path ? resolve(DIR, path) : join(DIR, name);
    // Open Sode goes to the root of Sode.
    if (url === '../' && tag === 'a') continue;
    if (!has(file) || !file.startsWith(web)) bad.push(`${name}: <${tag}> ${url} is not there`);
    else if (id && !(path ? text(path) : html).includes(` id="${id}"`)) bad.push(`${name}: ${url} has no such place`);
  }
  if (/<script\b(?![^>]*\ssrc=)/.test(html) || /\son\w+="/.test(html)) bad.push(`${name}: a script in the page (the CSP refuses it)`);
  if (/type="module"/.test(html)) bad.push(`${name}: a module script does not run from file://`);
  return bad;
}

test('the scan finds each kind of fault', () => {
  const one = (html) =>
    faults(
      'take.html',
      html,
      (p) => /take\.html$|take\.webp$/.test(p),
      () => '<h2 id="here">',
    ).length;
  assert.equal(one('<img src="https://example.com/a.png">'), 1);
  assert.equal(one('<link rel="stylesheet" href="//example.com/a.css">'), 1);
  assert.equal(one('<script src="/core.js"></script>'), 1);
  assert.equal(one('<a href="http://example.com/">x</a>'), 1);
  assert.equal(one('<a href="gone.html">x</a>'), 1);
  assert.equal(one('<a href="take.html#gone">x</a>'), 1);
  assert.equal(one('<a href="#gone">x</a>'), 1);
  assert.equal(one('<script>1</script>'), 1);
  assert.equal(one('<script type="module" src="take.html"></script>'), 1);
  assert.equal(one('<a href="https://example.com/">x</a> <a href="take.html#here">x</a> <img src="img/take.webp">'), 0);
});

test('no page loads from outside or has a broken link', () => {
  assert.deepEqual(
    files.flatMap((f) => faults(f, read(f))),
    [],
  );
  for (const f of ['manual.css', 'manual.js']) assert.doesNotMatch(read(f), /https?:|url\(|@import|\bfetch\(|\bimport\b|XMLHttpRequest/, f);
});

test('the page list names each page, and each page has the frame and the search data of today', () => {
  assert.deepEqual(files.toSorted(), PAGES.map(([n]) => `${n}.html`).toSorted());
  const pages = PAGES.map(([n]) => [n, bodyOf(read(`${n}.html`))]);
  const old = pages.filter(([n, body]) => read(`${n}.html`) !== pageHtml(n, body)).map(([n]) => n);
  if (read('search.js') !== searchJs(pages)) old.push('search.js');
  assert.deepEqual(old, [], 'Run: node web/test/manualframe.mjs');
});

test('each page says the Sode version that it is for, first in its text', () => {
  const go = readFileSync(join(web, '..', 'internal', 'app', 'version.go'), 'utf8');
  const [stage, version] = ['Stage', 'Version'].map((n) => go.match(new RegExp(`\\b${n}\\s*=\\s*"([^"]+)"`))[1]);
  for (const f of files)
    assert.match(
      read(f),
      new RegExp(`<main [^>]*>\n<p class="bl-hint">For Sode ${stage} ${version.replaceAll('.', '\\.')}</p>\n<h1>`),
      `${f}. Run: node web/test/manualframe.mjs`,
    );
});

test('a page of another version is out of date, and a new frame writes the version one time', () => {
  const body = '<h1>Take</h1>\n';
  const old = pageHtml('take', body, 'Beta 1.0.0');
  assert.match(old, /For Sode Beta 1\.0\.0/);
  assert.equal(bodyOf(old), body);
  assert.notEqual(old, pageHtml('take', body));
});

test('each page has one h1, no h3 before an h2, and says that an LLM wrote it', () => {
  for (const f of files) {
    const body = bodyOf(read(f));
    assert.equal(body.match(/<h1>/g)?.length, 1, f);
    assert.ok(!body.includes('<h3') || body.indexOf('<h2') < body.indexOf('<h3'), f);
    assert.match(read(f), /<footer[\s\S]*An LLM wrote this draft/, f);
    for (const m of body.matchAll(/<h2(.*?)>/g)) assert.match(m[1], /^ id="[a-z0-9-]+"$/, `${f}: each h2 has an id`);
  }
  assert.match(bodyOf(read('index.html')), /LLM wrote/);
});

test('each image is used, has its size and a text, and is a link to its file', () => {
  const used = new Set();
  for (const f of files)
    for (const [tag, src] of read(f).matchAll(/<img\b[^>]*src="([^"]+)"[^>]*>/g)) {
      used.add(src);
      assert.match(tag, / width="\d+" height="\d+"/, `${f}: ${src}`);
      assert.match(tag, / alt="[^"]{10,}"/, `${f}: ${src}`);
      assert.ok(read(f).includes(`<a href="${src}">${tag}</a>`), `${f}: ${src} is not a link to its file`);
    }
  assert.deepEqual((existsSync(join(DIR, 'img')) ? readdirSync(join(DIR, 'img')) : []).map((f) => `img/${f}`).toSorted(), [...used].toSorted());
});

// The manual must be enough in a room with no internet, so it repeats some parts of other files. These hold the copies.
const root = join(web, '..');
const fromHtml = (s) =>
  s
    .split(/<[^>]*>/)
    .join('')
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>')
    .replace(/&amp;/g, '&');
const cells = (row) => [...row.matchAll(/<t[dh]\b[^>]*>([\s\S]*?)<\/t[dh]>/g)].map(([, c]) => fromHtml(c));
const tableOf = (html, label) => {
  const m = html.match(new RegExp(`aria-label="${label}">([\\s\\S]*?)</table>`));
  assert.ok(m, `no table ${label}`);
  return [...m[1].matchAll(/<tr>([\s\S]*?)<\/tr>/g)].map(([, r]) => cells(r));
};

test('the compose file of First setup is the one of the README', () => {
  const yaml = readFileSync(join(root, 'README.md'), 'utf8').match(/```yaml\n([\s\S]*?)```/)[1];
  assert.equal(fromHtml(read('setup.html').match(/<pre id="compose">([\s\S]*?)<\/pre>/)[1]), yaml);
});

// `latest` can be a release from before the setup wizard, and a compose file with a code in it gives each reader the same code.
test('the Quickstart names one exact version and stops with no setup code', () => {
  const needsCode = /^ +SODE_SETUP_CODE: \$\{SODE_SETUP_CODE:\?Set SODE_SETUP_CODE\}$/m;
  const readme = readFileSync(join(root, 'README.md'), 'utf8');
  assert.match(readme, needsCode);
  assert.match(readFileSync(join(root, 'compose.yaml'), 'utf8'), needsCode);
  const images = [...(readme + read('setup.html')).matchAll(/ghcr\.io\/sethdotfm\/sode:([\w.-]+)/g)].map((m) => m[1]);
  assert.ok(images.length >= 4);
  assert.equal(new Set(images).size, 1, `one version in each place: ${images}`);
  assert.match(images[0], /^\d+\.\d+\.\d+(-rc\.\d+)?$/);
});

test('the Access table of First setup has the words of the wizard', () => {
  const [, ...rows] = tableOf(read('setup.html'), 'Access preset table');
  assert.ok(read('setup.html').includes(` ${SHEET_CORNER}</p>`));
  assert.deepEqual(
    rows.map((r) => r[0]),
    PRESET_ROWS.map(([, text]) => text),
  );
});

test('each variable in the manual is in the reference', () => {
  const known = new Set(readFileSync(join(root, 'docs', 'reference.md'), 'utf8').match(/\bSODE_[A-Z_]+\b/g));
  for (const f of files) for (const v of read(f).match(/\bSODE_[A-Z_]+\b/g) || []) assert.ok(known.has(v), `${f}: ${v}`);
});

test('each filter in the manual does what the manual says', () => {
  const rows = tableOf(read('history.html'), 'You type table').slice(1);
  // [number, name] pairs that each row finds and does not find, in the order of the rows.
  const cases = [
    [
      [65, 'X'],
      [66, '65'],
    ],
    [
      [50, 'X'],
      [51, 'X'],
    ],
    [
      [1, 'my pip 2'],
      [1, 'PI'],
    ],
    [
      [1, 'CAM 65'],
      [65, 'X'],
    ],
    [
      [1, 'cam 1'],
      [1, 'CAM 10'],
    ],
    [
      [1, 'DSM4'],
      [1, 'X DSM4'],
    ],
    [
      [1, 'X'],
      [65, 'PIP'],
    ],
    [
      [50, 'X'],
      [51, 'X'],
    ],
    [
      [1, 'X'],
      [1, 'PIP'],
    ],
  ];
  assert.equal(rows.length, cases.length);
  rows.forEach(([typed], i) => {
    for (const expr of typed.split(/, (?=1 thru|!65)| or /)) {
      const finds = filterFn(expr);
      assert.ok(finds, expr);
      const [yes, no] = cases[i];
      assert.equal(finds(...yes), true, `${expr} finds ${yes}`);
      assert.equal(finds(...no), false, `${expr} does not find ${no}`);
    }
  });
});

test('the README links to pages that the manual has', () => {
  const links = [...readFileSync(join(root, 'README.md'), 'utf8').matchAll(/https:\/\/sethdotfm\.github\.io\/sode\/manual\/([^)\s]*)/g)].map(([, p]) => p);
  assert.ok(links.length > 5);
  for (const p of links) assert.ok(p === '' || files.includes(p), p);
  assert.match(readFileSync(join(root, '.github', 'workflows', 'pages.yml'), 'utf8'), /cp -R web\/manual _site\/manual\n/);
});
