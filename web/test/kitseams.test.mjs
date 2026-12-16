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
const sources = [...read(web, /\.(js|css|html|svg|json)$/), ...read(join(web, 'test'), /\.m?js$/), ...read(join(repo, 'internal', 'app'), /\.go$/)];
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
