import { test } from 'node:test';
import assert from 'node:assert/strict';
import {
  countAsks,
  presetMarks,
  filterSetMarks,
  statusOf,
  leftOutLines,
  newBannerState,
  useItem,
  dismissItem,
  bannerItems,
  localPresetMarks,
  localFilterMarks,
  cellStatus,
  replaceTerm,
  replaceRows,
} from '../brokenrules.js';

const by1 = () => 1;
const dst = (n, name) => ({ kind: 'destination', ref: { router: 'R', n, name } });
const src = (n, name) => ({ kind: 'source', ref: { router: 'R', n, name } });
const preset = (extra = {}) => ({
  scope: 'global',
  id: 'p1',
  name: 'Studio',
  items: [{ src: 0, dsts: [22, 39], levels: [1, 2], router: 'R', srcName: 'CAM 1', dstNames: {} }],
  ...extra,
});

test('a preset mark counts only while the preset still holds that reference', () => {
  assert.deepEqual(presetMarks(preset({ broken: [dst(22, 'MON 23')] })).broken, [dst(22, 'MON 23')]);
  assert.deepEqual(presetMarks(preset({ broken: [dst(5, 'MON 6')] })).broken, [], 'the editor moved off destination 6');
  assert.deepEqual(presetMarks(preset({ broken: [{ kind: 'level', ref: { router: 'R', n: 2 } }] })).broken.length, 1);
  assert.deepEqual(presetMarks(preset({ moved: [src(0, 'CAM 1')] })).moved.length, 1);
});

test('status: Broken wins over Name moved; no marks is OK', () => {
  assert.equal(statusOf({ broken: [dst(22)], moved: [src(0)] }), 'broken');
  assert.equal(statusOf({ broken: [], moved: [src(0)] }), 'moved');
  assert.equal(statusOf({ broken: [], moved: [] }), '');
});

test('a filter set mark counts while its number or exact term is still in the text', () => {
  const mark = { kind: 'destination', ref: { router: 'R', n: -1, name: 'MON 23' } };
  const num = { kind: 'source', ref: { router: 'R', n: 12 } };
  const set = (src, dst) => ({ scope: 'global', name: 'Desk', f: { src, dst }, broken: [mark, num] });
  assert.equal(filterSetMarks(set('13', '"MON 23", MON'), by1).broken.length, 2);
  assert.equal(filterSetMarks(set('14', '"MON 24"'), by1).broken.length, 0);
  assert.equal(filterSetMarks(set('13', '!"MON 23"'), by1).broken.length, 1, 'a negated term never breaks');
});

test('left out lines name the part and why', () => {
  assert.deepEqual(
    leftOutLines(
      [
        dst(22, 'MON 23'),
        { kind: 'level', ref: { router: 'R', n: 5 } },
        { kind: 'destination', ref: { router: 'R', n: -1, name: 'MON 9' } },
        { kind: 'router', ref: { router: 'X' } },
      ],
      by1,
    ),
    [
      'Destination 23 MON 23: not on the router now',
      'Level 5: not on the router now',
      'Destination "MON 9": no destination has this name now',
      'Its router is not in Sode',
    ],
  );
});

test('the banner shows an item once, until dismissed or fixed', () => {
  const st = newBannerState();
  const broken = { key: 'preset:global:p1', name: 'Studio', broken: [dst(22, 'MON 23')], moved: [] };
  useItem(st, broken);
  useItem(st, broken);
  assert.equal(bannerItems(st, new Map([[broken.key, broken]])).length, 1, 'firing twice shows one entry');

  const fixed = { ...broken, broken: [] };
  assert.equal(bannerItems(st, new Map([[broken.key, fixed]])).length, 0, 'fixed: the entry goes');
  useItem(st, fixed);
  assert.equal(bannerItems(st, new Map([[broken.key, fixed]])).length, 0, 'a fixed item never shows');

  useItem(st, broken);
  dismissItem(st, broken.key);
  useItem(st, broken);
  assert.equal(bannerItems(st, new Map([[broken.key, broken]])).length, 0, 'dismissed stays dismissed for the same marks');
  const worse = { ...broken, broken: [dst(22, 'MON 23'), dst(39, 'MON 40')] };
  useItem(st, worse);
  assert.equal(bannerItems(st, new Map([[broken.key, worse]])).length, 1, 'a new missing part shows it again');
  assert.equal(bannerItems(st, new Map()).length, 0, 'a deleted item goes');
});

test('a panel cell takes the status of the mark on its number', () => {
  const p = { broken: [dst(22, 'MON 23')], moved: [src(0, 'CAM 1')] };
  assert.equal(cellStatus(p, { kind: 'destination', n: 22 }), 'broken');
  assert.equal(cellStatus(p, { kind: 'source', n: 0 }), 'moved');
  assert.equal(cellStatus(p, { kind: 'source', n: 22 }), '');
  assert.equal(cellStatus(p, { kind: 'take' }), '');
});

test('Replace term swaps the Broken term and keeps the rest', () => {
  const name = { kind: 'source', ref: { router: 'R', n: -1, name: 'CAM 3' }, now: 'CAM C' };
  const num = { kind: 'source', ref: { router: 'R', n: 12 } };
  assert.equal(replaceTerm('"CAM 3", PIP, !"CAM 3"', name, by1, 'CAM C'), '"CAM C", PIP, !"CAM 3"');
  assert.equal(replaceTerm('13, 20-30', num, by1, '15'), '15, 20-30');
  assert.equal(replaceTerm('13', num, by1, 'CAM 9'), '"CAM 9"');
  assert.equal(replaceTerm('14', num, by1, '15'), '14', 'no such term: unchanged');
  assert.deepEqual(replaceRows({ f: { src: '"CAM 3"', dst: '' }, broken: [name] }, by1), [{ side: 'src', mark: name, term: '"CAM 3"', now: 'CAM C' }]);
});

test('Name moved alone never shows the banner', () => {
  const st = newBannerState();
  const moved = { key: 'preset:global:p2', name: 'Spare', broken: [], moved: [src(0, 'CAM 1')] };
  useItem(st, moved);
  assert.equal(bannerItems(st, new Map([[moved.key, moved]])).length, 0);
});

test('This browser: a stored name now at another number is Name moved; a gone exact name breaks a set', () => {
  const names = {
    src: new Map([
      [0, 'CAM 9'],
      [4, 'CAM 1'],
    ]),
    dst: new Map([[22, 'MON 23']]),
  };
  const byR = new Map([['R', names]]);
  const p = { scope: 'local', id: 'l1', name: 'Mine', items: [{ src: 0, dsts: [22], levels: [], router: 'R', srcName: 'CAM 1', dstNames: { 22: 'MON 23' } }] };
  assert.deepEqual(localPresetMarks(p, byR, 'R'), { broken: [], moved: [src(0, 'CAM 1')] });
  const renamed = { ...p, items: [{ ...p.items[0], srcName: 'CAM 0' }] };
  assert.deepEqual(localPresetMarks(renamed, byR, 'R').moved, [], 'a plain rename is no mark');
  const set = { scope: 'local', name: 'Mine', f: { src: '"CAM 1", "CAM 7"', dst: '' } };
  assert.deepEqual(localFilterMarks(set, byR).broken, [{ kind: 'source', ref: { router: 'R', n: -1, name: 'CAM 7' } }]);
});

test('counts are asked only by a Role the server answers', () => {
  assert.deepEqual(countAsks('', 'ana'), { all: false, mine: false });
  assert.deepEqual(countAsks('standard', ''), { all: false, mine: false });
  assert.deepEqual(countAsks('standard', 'ana'), { all: false, mine: true });
  assert.deepEqual(countAsks('administrator', 'ana'), { all: true, mine: true });
});

// A deleted tie line makes a preset Broken with the tie kind (docs/tielines-design.md, Presets, rule 5). The mark counts
// while an item still stores that tie line.
test('a tie mark counts while a route stores that tie line', () => {
  const tie = { kind: 'tie', ref: { router: '', n: 0 }, tie: 't1' };
  const far = { src: 0, dsts: [3], levels: [], router: 'R', dstRouter: 'B', ties: ['t1'], srcName: '', dstNames: {} };
  assert.deepEqual(presetMarks(preset({ items: [far], broken: [tie] })).broken, [tie]);
  assert.deepEqual(presetMarks(preset({ broken: [tie] })).broken, [], 'no route stores t1');
  assert.deepEqual(leftOutLines([tie], by1), ['A tie line of a route across routers: not in Sode']);
});

test('two routers with the same numbers: a mark counts for the item and the numbers of its own router', () => {
  const item = { src: 0, dsts: [22], levels: [1], router: 'S', dstNames: {} };
  assert.deepEqual(presetMarks(preset({ items: [item], broken: [dst(22, 'MON 23'), { kind: 'level', ref: { router: 'R', n: 1 } }] })).broken, []);
  const onS = { kind: 'destination', ref: { router: 'S', n: 22, name: 'WALL' } };
  assert.deepEqual(presetMarks(preset({ items: [item], broken: [onS] })).broken, [onS]);
  const offsetOf = (uid) => (uid === 'S' ? 0 : 1);
  const num = { kind: 'source', ref: { router: 'S', n: 12 }, now: '' };
  const set = { f: { router: 'S', src: '12', dst: '' }, broken: [num] };
  assert.equal(filterSetMarks(set, offsetOf).broken.length, 1);
  assert.equal(replaceTerm('12', num, offsetOf, '15'), '15');
  assert.deepEqual(leftOutLines([num], offsetOf), ['Source 12: not on the router now']);
});

test('This browser: an item is checked against the names of its own router', () => {
  const one = (...l) => ({ src: new Map(l), dst: new Map(l) });
  const names = new Map([
    ['R', one([0, 'CAM 1'], [4, 'CAM 2'])],
    ['S', one([0, 'VTR 2'], [4, 'VTR 1'])],
  ]);
  const p = { items: [{ src: 0, dsts: [], levels: [], router: 'S', srcName: 'VTR 1' }] };
  assert.deepEqual(localPresetMarks(p, names, 'R').moved, [{ kind: 'source', ref: { router: 'S', n: 0, name: 'VTR 1' } }]);
  const broken = (f) => localFilterMarks({ f }, names).broken.map((m) => [m.ref.router, m.ref.name]);
  assert.deepEqual(broken({ src: '"VTR 1", "CAM 9"' }), [['', 'CAM 9']], 'a name on any router is not broken');
  assert.deepEqual(broken({ router: 'S', src: '"CAM 1"' }), [['S', 'CAM 1']]);
  names.set('S', one());
  assert.deepEqual(broken({ src: '"CAM 9"' }), [], 'router S has no names yet');
});

test('a route across routers: its source is checked on one router and its destinations on the other', () => {
  const item = { src: 4, dsts: [4], levels: [1], router: 'R', dstRouter: 'S', srcName: 'CAM 5', dstNames: { 4: 'MON 5' } };
  const mark = (kind, router) => ({ kind, ref: { router, n: 4, name: 'X' } });
  const kept = (...marks) => presetMarks(preset({ items: [item], broken: marks })).broken.map((m) => `${m.kind} ${m.ref.router}`);
  assert.deepEqual(kept(mark('source', 'R'), mark('source', 'S'), mark('destination', 'R'), mark('destination', 'S')), ['source R', 'destination S']);
  const level = (router) => ({ kind: 'level', ref: { router, n: 1 } });
  assert.deepEqual(kept(level('R'), level('S'), level('T')), ['level R', 'level S']);
  const side = (...l) => new Map(l);
  const names = new Map([
    ['R', { src: side([4, 'VTR'], [9, 'CAM 5']), dst: side([4, 'OTHER'], [8, 'MON 5']) }],
    ['S', { src: side([4, 'OTHER'], [7, 'CAM 5']), dst: side([4, 'WALL'], [6, 'MON 5']) }],
  ]);
  const moved = () => localPresetMarks({ items: [item] }, names, 'R').moved.map((m) => `${m.kind} ${m.ref.router}`);
  assert.deepEqual(moved(), ['source R', 'destination S']);
  names.get('S').dst.set(4, 'MON 5');
  assert.deepEqual(moved(), ['source R']);
});
