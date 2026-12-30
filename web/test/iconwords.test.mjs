import test from 'node:test';
import assert from 'node:assert/strict';
import { iconFilter, ICON_WORDS } from '../iconwords.js';
import { ART_ICONS } from '../sidebarrules.js';
import { pickerSections } from '../iconlibrules.js';

test('a search finds an icon by the words that broadcast people use for it', () => {
  const finds = (text, name) => assert.ok(iconFilter(ART_ICONS, text).includes(name), `${text}: ${iconFilter(ART_ICONS, text)}`);
  for (const [text, name] of [
    ['camera', 'video'],
    ['film', 'video'],
    ['ptz', 'video'],
    ['tape', 'rotate-ccw'],
    ['tape', 'refresh-cw'],
    ['tape', 'undo-2'],
    ['tape', 'redo-2'],
    ['EVS', 'rotate-ccw'],
    ['multiviewer', 'tv'],
    ['program', 'monitor'],
    ['slate', 'clapperboard'],
    ['VT', 'film'],
    ['lav', 'mic'],
    ['ifb', 'headphones'],
    ['tally', 'radio'],
    ['encoder', 'cast'],
    ['remote', 'globe'],
    ['sdi', 'cable'],
    ['graphics', 'layers-3'],
    ['logo', 'image'],
    ['guests', 'users'],
    ['stage', 'projector'],
    ['quad', 'layout-grid'],
  ])
    finds(text, name);
});

test('a match on a name comes before a match on a word, and each part keeps its order', () => {
  assert.deepEqual(iconFilter(['video', 'monitor', 'camera'], 'camera'), ['camera', 'video']);
  assert.deepEqual(iconFilter(['film', 'tv', 'video', 'clapperboard'], 'video'), ['video', 'film', 'clapperboard']);
  assert.deepEqual(iconFilter(['tv', 'mic'], ''), ['tv', 'mic']);
});

test('each typed word must match, a name part or the start of a word', () => {
  assert.deepEqual(iconFilter(ART_ICONS, 'arrow previous'), ['arrow-left']);
  assert.deepEqual(iconFilter(ART_ICONS, 'tie line'), ['cable']);
  assert.deepEqual(iconFilter(ART_ICONS, 'LED wall'), ['projector']);
  assert.deepEqual(iconFilter(ART_ICONS, 'icrophone'), []);
});

test('each icon has words, and each key of the map is an icon of the picker', () => {
  assert.deepEqual(Object.keys(ICON_WORDS).toSorted(), ART_ICONS.toSorted());
  for (const [name, words] of Object.entries(ICON_WORDS)) assert.ok(words.trim(), name);
});

test('the Cell tab picker uses the words for the default icons, not for a library icon', () => {
  const s = pickerSections([{ id: '0000000a', name: 'video' }], ['video', 'camera'], 'camera');
  assert.deepEqual(s[0].tiles, []);
  assert.deepEqual(
    s[1].tiles.map((t) => t.name),
    ['camera', 'video'],
  );
});
