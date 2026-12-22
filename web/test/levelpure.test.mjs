// Levels and numbering come in as arguments: a panel page has no socket.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { contrastRatio } from '../rolecolorrules.js';
import { levelLabelOf, levelStyle, levelDefaultOf, parseLevelsIn, levelInputOf, levelTextOf, relabelLevelsFor, levelRouterOf } from '../levels.js';

const apiLevels = (n, mode = '1') => Array.from({ length: n }, (_, i) => ({ level: i + 1, label: levelLabelOf([], mode, i + 1), swatch: 'x' }));

test('levelLabelOf: the level own label, a mode preview, or the numbering', () => {
  const lv = [
    { level: 1, label: 'V' },
    { level: 2, label: '1' },
  ];
  assert.equal(levelLabelOf(lv, 'va', 2), '1');
  assert.equal(levelLabelOf(lv, 'va', 3), '2');
  assert.equal(levelLabelOf(lv, '1', 1, '0'), '0');
  assert.equal(levelLabelOf(lv, '1', 1, 'va'), 'V');
  assert.equal(levelLabelOf([{ ui: 4, label: 'x' }], '1', 4), 'x');
  assert.equal(levelLabelOf([], '0', 5), '4');
});

test('levelStyle: a hex color gets black or white ink, a swatch gets a token', () => {
  assert.deepEqual(levelStyle({ color: '#ffffff', swatch: '01' }), { color: '#ffffff', ink: '#000' });
  assert.deepEqual(levelStyle({ color: '#000000', swatch: '01' }), { color: '#000000', ink: '#fff' });
  assert.deepEqual(levelStyle({ swatch: '03' }), { color: 'var(--bl-signal-03)', ink: null });
});

// A mid green, blue or olive that a user sets does not read with black in the dark theme.
test('levelStyle: mid-tone fills get white ink, light fills black', () => {
  for (const c of ['#4a8639', '#5b86f0', '#8a8a35', '#4fa03a']) assert.equal(levelStyle({ color: c }).ink, '#fff', c);
  for (const c of ['#7ae85a', '#f5e663', '#67e8f9', '#b5efcb']) assert.equal(levelStyle({ color: c }).ink, '#000', c);
});

// The default Level colors as internal/config/config.go gives them (DefaultLevelColors), which the hello sends.
const DEFAULTS = readFileSync(new URL('../../internal/config/config.go', import.meta.url), 'utf8')
  .match(/var DefaultLevelColors = \[\]string\{([^}]*)\}/)[1]
  .match(/#[0-9a-f]{6}/g);
// APCA lightness contrast |Lc| (SAPC 0.0.98G) of ink on a fill. The guard uses the measure the ink is chosen by. WCAG 2
// ratios rank black first on mid-tone fills, where black does not read in the dark theme.
const apca = (ink, fill) => {
  const y = (hex) => {
    const lin = (i) => (parseInt(hex.slice(i, i + 2), 16) / 255) ** 2.4;
    const v = 0.2126729 * lin(1) + 0.7151522 * lin(3) + 0.072175 * lin(5);
    return v < 0.022 ? v + (0.022 - v) ** 1.414 : v;
  };
  const [t, b] = [y(ink), y(fill)];
  const s = b > t ? (b ** 0.56 - t ** 0.57) * 1.14 : (b ** 0.65 - t ** 0.62) * 1.14;
  return Math.abs(s) < 0.1 ? 0 : (Math.abs(s) - 0.027) * 100;
};
const long = (hex) => (hex.length === 4 ? '#' + [...hex.slice(1)].map((c) => c + c).join('') : hex);

test('levelDefaultOf: past the 17 defaults a level takes the 16 audio colors again, in step with its swatch', () => {
  assert.equal(DEFAULTS.length, 17);
  assert.equal(levelDefaultOf(DEFAULTS, 1), DEFAULTS[0]);
  assert.equal(levelDefaultOf(DEFAULTS, 2), DEFAULTS[1]);
  assert.equal(levelDefaultOf(DEFAULTS, 17), DEFAULTS[16]);
  assert.equal(levelDefaultOf(DEFAULTS, 18), DEFAULTS[1]);
  assert.equal(levelDefaultOf(DEFAULTS, 33), DEFAULTS[16]);
  assert.equal(levelDefaultOf(DEFAULTS, 34), DEFAULTS[1]);
  for (let ui = 2; ui <= 256; ui++) assert.notEqual(levelDefaultOf(DEFAULTS, ui), DEFAULTS[0], `level ${ui} has no video color`);
  assert.equal(levelDefaultOf([], 3), '');
});

// Lc 55: the swatch's number is bold, where APCA asks less than the Lc 60 of body text.
test('every default level color gives its number the better ink and at least Lc 55, past level 17 too', () => {
  for (let ui = 1; ui <= 40; ui++) {
    const color = levelDefaultOf(DEFAULTS, ui);
    const { ink } = levelStyle({ color, swatch: '01' });
    assert.ok(ink, `level ${ui} has ink`);
    const lc = apca(long(ink), color);
    const other = apca(ink === '#000' ? '#ffffff' : '#000000', color);
    assert.ok(lc >= 55 && lc >= other, `level ${ui} ${color} with ${ink}: Lc ${lc.toFixed(0)}, other ink Lc ${other.toFixed(0)}`);
  }
});

// Owner: every default swatch has the same ink, so all the numbers are one color.
test('every default level color takes black ink at 4.5:1 or more', () => {
  for (const [i, color] of DEFAULTS.entries()) {
    assert.equal(levelStyle({ color }).ink, '#000', `level ${i + 1} ${color}`);
    assert.ok(contrastRatio('#000000', color) >= 4.5, `level ${i + 1} ${color}: ${contrastRatio('#000000', color).toFixed(2)}`);
  }
});

test('parseLevelsIn: blank means the default levels, typed in 1 numbering', () => {
  const ctx = { levels: apiLevels(17), numbering: 'va', defaultLevels: '1-3' };
  assert.deepEqual(parseLevelsIn('', ctx), [1, 2, 3]);
  assert.deepEqual(parseLevelsIn('v,1', ctx), [1, 2]);
  assert.equal(parseLevelsIn('', ctx, true), null);
  assert.deepEqual(parseLevelsIn('', { ...ctx, levels: apiLevels(4), defaultLevels: '' }), [1, 2, 3, 4], 'blank default levels are every level');
  assert.equal(parseLevelsIn('18', { ...ctx, numbering: '1' }), null);
});

test('parseLevelsIn: on a router with one level, any typed levels mean its one level', () => {
  const one = { levels: apiLevels(1, 'va'), numbering: 'va', defaultLevels: '1-1' };
  assert.deepEqual(parseLevelsIn('1-17', { ...one, numbering: '1' }), [1]);
  assert.deepEqual(parseLevelsIn('a3', one), [1]);
  assert.deepEqual(parseLevelsIn('v', one), [1]);
  assert.deepEqual(parseLevelsIn('', one), [1]);
  assert.equal(parseLevelsIn('', one, true), null);
  assert.equal(parseLevelsIn('abc', one), null);
  // A router with more levels still refuses a level past its count.
  assert.equal(parseLevelsIn('1-18', { levels: apiLevels(17), numbering: '1', defaultLevels: '1-17' }), null);
});

test('levelInputOf and levelTextOf follow the numbering', () => {
  assert.equal(levelInputOf([1, 2, 3, 5], apiLevels(17, 'va'), 'va'), 'V,1-2,4', 'V never starts a range');
  assert.equal(levelTextOf([1, 2, 3, 5], apiLevels(17, 'va'), 'va'), 'V, 1–2, 4');
  assert.equal(levelTextOf([1, 2], apiLevels(17, 'va'), 'va'), 'V, 1');
  assert.equal(levelInputOf([1, 2], apiLevels(17, 'va'), 'va', '1'), '1-2');
  assert.equal(levelTextOf([1, 2, 3, 5], apiLevels(17, '0'), '0'), '0–2, 4');
});

test('relabelLevelsFor: text keeps its levels when the numbering changes', () => {
  const lv = apiLevels(17);
  assert.equal(relabelLevelsFor('1-3', apiLevels(17, 'va'), 'va', { mode: '1', max: 17 }), 'V,1-2');
  assert.equal(relabelLevelsFor('1-3', lv, '1', { mode: '1', max: 17 }), '1-3');
  assert.equal(relabelLevelsFor('1-3', lv, 'va', null), '1-3');
});

test('levelRouterOf: typed levels follow the router of the destination, else the typed prefix, else the source', () => {
  const routerOf = (it) => it.router || '';
  const routerOfText = (t) => (t.startsWith('B.') ? 'b1' : '');
  const a = { n: 1 };
  const b = { n: 2, router: 'b1' };
  assert.equal(levelRouterOf({ dsts: [b, a], src: a }, routerOf), 'b1');
  assert.equal(levelRouterOf({ dsts: [a, b], src: b }, routerOf), '');
  assert.equal(levelRouterOf({ dsts: [], dstText: 'B.4', src: a }, routerOf, routerOfText), 'b1');
  assert.equal(levelRouterOf({ dsts: [], src: b }, routerOf), 'b1');
  assert.equal(levelRouterOf({}, routerOf), '');
  // The phone and the desktop parse with that router: typed 1-17 on a router with one level is its one level.
  const ctx = { b1: { levels: apiLevels(1), numbering: '1', defaultLevels: '1' }, '': { levels: apiLevels(17), numbering: '1', defaultLevels: '1-17' } };
  assert.deepEqual(parseLevelsIn('1-17', ctx[levelRouterOf({ dsts: [b] }, routerOf)]), [1]);
  assert.deepEqual(
    parseLevelsIn('1-17', ctx[levelRouterOf({ dsts: [a] }, routerOf)]),
    apiLevels(17).map((l) => l.level),
  );
});
