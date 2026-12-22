import { test } from 'node:test';
import assert from 'node:assert/strict';
import { browserPins, browserPrefs, browserPresetKeys, mergeByName } from '../browserimport.js';
import { choicesFor } from '../importrules.js';

test('only known preferences with known values come from a file', () => {
  assert.deepEqual(browserPrefs({ theme: 'dark', clock: 'sundial', layout: 3, shoeSize: '9', presets: [] }), { theme: 'dark' });
  assert.deepEqual(browserPrefs(null), {});
});

test('Add import updates by name and keeps the rest; Replace keeps only the file', () => {
  const local = [{ name: 'Cams' }, { name: 'Mons', x: 1 }];
  const file = [{ name: 'mons', x: 2 }, { name: 'New' }];
  assert.deepEqual(mergeByName(local, file, false), [{ name: 'Cams' }, { name: 'mons', x: 2 }, { name: 'New' }]);
  assert.deepEqual(mergeByName(local, file, true), file);
});

test('This browser Palette pins are one list: bad keys and repeats drop', () => {
  const file = { palettePins: ['page:log', 'https://example.com/', 'page:log', 'preset:local:p-1', 7] };
  assert.deepEqual(browserPins(file, false), ['page:log', 'preset:local:p-1']);
  assert.equal(browserPins({ palettePins: [] }, false), null);
  assert.deepEqual(browserPins({ palettePins: [] }, true), []);
  assert.equal(browserPins({ theme: 'dark' }, true), null);
});

test('Default artwork offers no Rename, since it is one per item', () => {
  assert.deepEqual(
    choicesFor('artwork', { kind: 'default' }).map(([v]) => v),
    ['new', 'current', 'skip'],
  );
  assert.equal(choicesFor('artwork', { kind: 'icon' }).length, 4);
});

test('This browser Preset keys: Add import puts a key in where it is free, Replace import takes the file', () => {
  const file = {
    presetKeys: [
      { key: 1, preset: 'preset:local:a' },
      { key: 2, preset: 'preset:local:b' },
      { key: 3, preset: 'preset:local:c' },
      { key: 12, preset: 'preset:local:d' },
    ],
  };
  const now = [
    { key: 1, preset: 'preset:local:x' },
    { key: 2, preset: 'preset:local:gone' },
    { key: 5, preset: 'preset:local:c' },
  ];
  const exists = (ref) => ref !== 'preset:local:gone';
  assert.deepEqual(browserPresetKeys(file, false, now, exists), [
    { key: 1, preset: 'preset:local:x' },
    { key: 2, preset: 'preset:local:b' },
    { key: 5, preset: 'preset:local:c' },
  ]);
  assert.deepEqual(browserPresetKeys(file, true, now, exists), file.presetKeys.slice(0, 3));
  assert.equal(browserPresetKeys({ theme: 'dark' }, true, now, exists), null);
});
