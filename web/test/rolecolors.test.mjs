// Role colors (Settings > Look and feel > Role colors): one Sode-wide color each for Source, Destination, Preset and
// Take. Pure: the page puts what roleColorVars gives on <html> (rolecolors.js), and sodecolors.css maps it onto the kit.
import test from 'node:test';
import assert from 'node:assert/strict';
import { roleColorVars, contrastRatio } from '../rolecolorrules.js';

test('a blank color keeps the kit look: no vars for it', () => {
  assert.deepEqual(roleColorVars({}), {});
  assert.deepEqual(roleColorVars({ sourceColor: '', destinationColor: '', presetColor: '', takeColor: '' }), {});
  assert.deepEqual(roleColorVars(null), {});
});

test('a set color gives its fill, a hover shade and black or white ink', () => {
  const v = roleColorVars({ sourceColor: '#1e3a8a', takeColor: '#ffcc00' });
  assert.deepEqual(Object.keys(v).sort(), ['source', 'take']);
  assert.equal(v.source.c, '#1e3a8a');
  assert.equal(v.source.ink, '#fff');
  assert.equal(v.take.c, '#ffcc00');
  assert.equal(v.take.ink, '#000');
  assert.notEqual(v.source.hover, v.source.c);
});

test('a value that is not #rrggbb is ignored, as the server refuses it', () => {
  assert.deepEqual(roleColorVars({ presetColor: 'red', takeColor: 'url(x)' }), {});
});

test('contrastRatio is the WCAG 2 ratio', () => {
  assert.equal(contrastRatio('#000000', '#ffffff').toFixed(1), '21.0');
  assert.equal(contrastRatio('#777777', '#777777'), 1);
});

// Text on a fill must read at 4.5:1 or more in any theme: the fill and its ink are one value in both.
test('the ink reads at 4.5:1 or more on the fill and on the hover shade, for light, mid and dark colors', () => {
  const colors = ['#000000', '#ffffff', '#1e3a8a', '#ffcc00', '#777777', '#3a7bd5', '#4a8639', '#7ae85a', '#e5483b', '#5b86f0', '#8a8a35', '#f0963e'];
  for (const hex of colors) {
    const { preset } = roleColorVars({ presetColor: hex });
    for (const fill of [preset.c, preset.hover]) {
      const ink = preset.ink === '#fff' ? '#ffffff' : '#000000';
      assert.ok(contrastRatio(ink, fill) >= 4.5, `${hex}: ${preset.ink} on ${fill} is ${contrastRatio(ink, fill).toFixed(2)}`);
    }
  }
});
