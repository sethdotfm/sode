// The manual (web/manual) must work from Sode, from GitHub Pages and from a folder with file://. So its pages load
// only files beside them, with relative addresses and classic scripts, and each internal link has a target.
import test from 'node:test';
import assert from 'node:assert/strict';
import { existsSync, readFileSync, readdirSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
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
