// Hard rule 6 (AGENTS.md): the color pickers warn when a color looks like a status, name the status, and never refuse.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';
import { STATUS_HUES, statusWarning } from '../statuscolor.js';

const web = join(dirname(fileURLToPath(import.meta.url)), '..');
const tokens = readFileSync(join(web, 'vendor/belay-ui/css/bl.tokens.css'), 'utf8');

test('the hues are the hues of the kit, in both themes', () => {
  for (const { hue, hexes } of STATUS_HUES) {
    const kit = [...tokens.matchAll(new RegExp(`--bl-hue-${hue}(?:-lamp|-fill)?:\\s*([^;]*);`, 'g'))]
      .flatMap((m) => m[1].match(/#[0-9a-f]{6}\b/gi) || [])
      .map((h) => h.toLowerCase());
    assert.ok(kit.length >= 2, hue);
    for (const h of kit) assert.ok(hexes.includes(h), `${hue} ${h}`);
  }
});

test('a color that looks like a status gives a warning that names it', () => {
  for (const [hex, says] of [
    ['#ff0000', 'a failure'],
    ['#e02020', 'a failure'],
    ['#ffcc00', 'Take'],
    ['#22c55e', 'the current source'],
    ['#a855f7', 'no data'],
    ['#1d4ed8', 'an override'],
    ['#ff6a2a', 'a staged route'],
  ])
    assert.match(statusWarning(hex), new RegExp(`^This color looks like ${says}\\b.*\\.$`), hex);
});

test('the kit colors of Source and Destination, grays and pale tints give none', () => {
  for (const hex of ['#c4dbd1', '#3f5d52', '#e2d7c0', '#5c5340', '#808080', '#000000', '#ffffff', '#24262b', '#d8c8d8', '', 'red', '#12'])
    assert.equal(statusWarning(hex), '', hex);
});

test('yellow is the color of Take, so the Take color can have it', () => {
  assert.equal(statusWarning('#facc15', 'take'), '');
  assert.match(statusWarning('#ff0000', 'take'), /failure/);
});
