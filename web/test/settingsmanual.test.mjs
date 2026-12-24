import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { MANUAL_PAGES } from '../settingsmanualrules.js';

const read = (f) => readFileSync(new URL(`../${f}`, import.meta.url), 'utf8');

test('each Settings section has a Manual link to a place that is there', () => {
  const sections = [...read('index.html').matchAll(/<fieldset[^>]* data-section="([\w-]+)"/g)].map((m) => m[1]);
  assert.ok(sections.length > 10);
  assert.deepEqual(Object.keys(MANUAL_PAGES).toSorted(), sections.toSorted());
  for (const [section, to] of Object.entries(MANUAL_PAGES)) {
    const [page, id] = to.split('#');
    assert.ok(read(`manual/${page}`).includes(`<h2 id="${id}">`), `${section}: ${to}`);
  }
});
