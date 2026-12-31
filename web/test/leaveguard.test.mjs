import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

const web = new URL('../', import.meta.url);

test('each reload that Sode starts goes through leaveguard.js, so staged routes never hold it', () => {
  const hits = readdirSync(fileURLToPath(web))
    .filter((f) => f.endsWith('.js') && f !== 'leaveguard.js')
    .filter((f) => /location\??\.(reload|replace)\(/.test(readFileSync(new URL(f, web), 'utf8')));
  assert.deepEqual(hits, []);
});
