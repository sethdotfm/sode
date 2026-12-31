import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

const web = fileURLToPath(new URL('../', import.meta.url));
const scan = (re) => readdirSync(web).filter((f) => f.endsWith('.js') && re.test(readFileSync(web + f, 'utf8')));

test('a take that worked has one word: taken', () => assert.deepEqual(scan(/['"`]Success/), []));
