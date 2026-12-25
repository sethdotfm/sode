import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import vm from 'node:vm';
import { TOPICS, PAGE_TOPICS, manualHref, manualOffered, manualMatches } from '../manualrules.js';
import { SECTION_TOPICS } from '../settingsmanualrules.js';

const web = new URL('../', import.meta.url);
const read = (f) => readFileSync(new URL(f, web), 'utf8');

test('each manual topic goes to a page and a heading that are there', () => {
  const gone = Object.entries(TOPICS).filter(([, to]) => {
    const [page, id] = to.split('#');
    let html = '';
    try {
      html = read(`manual/${page}`);
    } catch {
      return true;
    }
    return id !== undefined && !html.includes(`<h2 id="${id}">`);
  });
  assert.deepEqual(gone, []);
});

test('each topic that the app names is in TOPICS, and each topic is used', () => {
  const files = readdirSync(web).filter((f) => f.endsWith('.js') && f !== 'manualrules.js');
  const all = files.map((f) => read(f)).join('\n');
  const named = [
    ...all.matchAll(/(?:manualLink|fixLink|manualHref)\(\s*'(\w+)'/g),
    ...all.matchAll(/setTopic\(\w+, '(\w+)'/g),
    ...all.matchAll(/headerLink\('[\w-]+', '(\w+)'/g),
    ...all.matchAll(/\bmanual: '(\w+)'/g),
    ...all.matchAll(/\btopic: '(\w+)'/g),
  ].map((m) => m[1]);
  assert.ok(named.length > 25);
  for (const t of [...named, ...Object.values(PAGE_TOPICS), ...Object.values(SECTION_TOPICS)]) assert.ok(Object.hasOwn(TOPICS, t), t);
  const pages = Object.values(PAGE_TOPICS);
  assert.deepEqual(
    Object.keys(TOPICS).filter((t) => !all.includes(`'${t}'`) && !pages.includes(t)),
    [],
  );
  assert.throws(() => manualHref('nothing'));
});

test('each Settings section has a manual topic', () => {
  const sections = [...read('index.html').matchAll(/<fieldset[^>]* data-section="([\w-]+)"/g)].map((m) => m[1]);
  assert.ok(sections.length > 10);
  assert.deepEqual(Object.keys(SECTION_TOPICS).toSorted(), sections.toSorted());
});

test('a kiosk never offers the manual, and a panel page only to a signed-in user', () => {
  assert.equal(manualOffered({ page: 'main', kiosk: false, user: '' }), true);
  assert.equal(manualOffered({ page: 'directory', kiosk: false, user: '' }), true);
  assert.equal(manualOffered({ page: 'panel', kiosk: false, user: '' }), false);
  assert.equal(manualOffered({ page: 'panel', kiosk: false, user: 'Ana' }), true);
  assert.equal(manualOffered({ page: 'panel', kiosk: true, user: 'Ana' }), false);
});

test('the Palette finds the sections that people ask for', () => {
  const box = { window: {} };
  vm.runInNewContext(read('manual/search.js'), box);
  const first = (q) => manualMatches(box.window.sodeManual, q)[0];
  assert.equal(first('undo')?.href, 'manual/history.html#undo');
  assert.equal(first('tie line')?.href, 'manual/routers.html#tie-lines');
  assert.equal(first('lost PIN')?.href, 'manual/troubleshooting.html#pin');
  assert.equal(first('lost PIN').strong, true);
  assert.deepEqual(manualMatches(box.window.sodeManual, 'zzqq'), []);
  assert.deepEqual(manualMatches(box.window.sodeManual, 'u'), [], 'one letter is too little');
  assert.ok(manualMatches(box.window.sodeManual, 'router').length <= 5);
});
