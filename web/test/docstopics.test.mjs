import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import vm from 'node:vm';
import { TOPICS, PAGE_TOPICS, docsHref, docsOffered, docsMatches } from '../docsrules.js';
import { SECTION_TOPICS } from '../settingsdocsrules.js';

const web = new URL('../', import.meta.url);
const read = (f) => readFileSync(new URL(f, web), 'utf8');

test('each Docs topic goes to a page and a heading that are there', () => {
  const gone = Object.entries(TOPICS).filter(([, to]) => {
    const [page, id] = to.split('#');
    let html = '';
    try {
      html = read(`docs/${page}`);
    } catch {
      return true;
    }
    return id !== undefined && !html.includes(`<h2 id="${id}">`);
  });
  assert.deepEqual(gone, []);
});

test('each topic that the app names is in TOPICS, and each topic is used', () => {
  const files = readdirSync(web).filter((f) => f.endsWith('.js') && f !== 'docsrules.js');
  const all = files.map((f) => read(f)).join('\n');
  const named = [
    ...all.matchAll(/(?:docsLink|fixLink|docsHref)\(\s*'(\w+)'/g),
    ...all.matchAll(/setTopic\(\w+, '(\w+)'/g),
    ...all.matchAll(/headerLink\('[\w-]+', '(\w+)'/g),
    ...all.matchAll(/\bdocs: '(\w+)'/g),
    ...all.matchAll(/\btopic: '(\w+)'/g),
  ].map((m) => m[1]);
  assert.ok(named.length > 25);
  for (const t of [...named, ...Object.values(PAGE_TOPICS), ...Object.values(SECTION_TOPICS)]) assert.ok(Object.hasOwn(TOPICS, t), t);
  const pages = Object.values(PAGE_TOPICS);
  assert.deepEqual(
    Object.keys(TOPICS).filter((t) => !all.includes(`'${t}'`) && !pages.includes(t)),
    [],
  );
  assert.throws(() => docsHref('nothing'));
});

test('each Settings section has a Docs topic', () => {
  const sections = [...read('index.html').matchAll(/<fieldset[^>]* data-section="([\w-]+)"/g)].map((m) => m[1]);
  assert.ok(sections.length > 10);
  assert.deepEqual(Object.keys(SECTION_TOPICS).toSorted(), sections.toSorted());
});

test('a kiosk never offers the Docs, and a panel page only to a signed-in user', () => {
  assert.equal(docsOffered({ page: 'main', kiosk: false, user: '' }), true);
  assert.equal(docsOffered({ page: 'directory', kiosk: false, user: '' }), true);
  assert.equal(docsOffered({ page: 'panel', kiosk: false, user: '' }), false);
  assert.equal(docsOffered({ page: 'panel', kiosk: false, user: 'Ana' }), true);
  assert.equal(docsOffered({ page: 'panel', kiosk: true, user: 'Ana' }), false);
});

test('the Palette finds the sections that people ask for', () => {
  const box = { window: {} };
  vm.runInNewContext(read('docs/search.js'), box);
  const first = (q) => docsMatches(box.window.sodeDocs, q)[0];
  assert.equal(first('manual')?.href, 'docs/index.html', 'the old name finds the front page');
  assert.equal(first('undo')?.href, 'docs/history.html#undo');
  assert.equal(first('tie line')?.href, 'docs/routers.html#tie-lines');
  assert.equal(first('lost PIN')?.href, 'docs/troubleshooting.html#pin');
  assert.equal(first('lost PIN').strong, true);
  assert.deepEqual(docsMatches(box.window.sodeDocs, 'zzqq'), []);
  assert.deepEqual(docsMatches(box.window.sodeDocs, 'u'), [], 'one letter is too little');
  assert.ok(docsMatches(box.window.sodeDocs, 'router').length <= 5);
});
