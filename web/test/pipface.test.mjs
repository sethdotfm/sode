import test from 'node:test';
import assert from 'node:assert/strict';
import { pipFace, pipLabel, pipArt } from '../pipface.js';
import { createState } from '../panelmodel.js';
import { envFrom, namesFrom } from '../panelrules.js';
import { defaultsBy } from '../panellook.js';
import { SPAN } from '../routerids.js';

const pip = { r: 1, c: 1, kind: 'destination', n: 2, page: 'cams' };
const panel = {
  settings: { multiview: true },
  pages: [
    { id: 'wall', cells: [pip] },
    { id: 'gfx', cells: [{ kind: 'source', n: 10, art: 'icon:tv' }] },
    {
      id: 'cams',
      name: 'Cameras',
      cells: [
        { kind: 'source', n: 10, art: 'icon:camera' },
        { kind: 'source', n: 11 },
      ],
    },
  ],
};
const names = namesFrom({
  sources: [
    { n: 10, name: 'Zoom 1' },
    { n: 11, name: 'CAM 2' },
  ],
  destinations: [{ n: 2, name: 'DSM1' }],
});
const envOf = (routes, held = []) => envFrom({ levels: [{ level: 1 }, { level: 2 }], routes }, { protected: held.map((dst) => ({ dst })) });
const ctx = (over = {}) => ({ panel, names, st: createState(), env: envOf([{ dst: 2, level: 1, src: 10 }]), now: 0, ...over });

test('a pip has its current source, its name and the Page that it opens', () => {
  const f = pipFace(pip, ctx());
  assert.equal(f.source, 'Zoom 1');
  assert.equal(f.src, 10);
  assert.equal(pipLabel(f), 'DSM1, current source Zoom 1, opens Page Cameras');
});

test('a pip with Show ID has the ID before its name', () => {
  assert.equal(pipFace(pip, ctx()).id, '');
  const f = pipFace({ ...pip, showId: true }, ctx());
  assert.equal(f.id, '2');
  assert.equal(pipLabel(f), '2 DSM1, current source Zoom 1, opens Page Cameras');
});

test('different sources on different levels are named, and are not one source', () => {
  const f = pipFace(
    pip,
    ctx({
      env: envOf([
        { dst: 2, level: 1, src: 10 },
        { dst: 2, level: 2, src: 11 },
      ]),
    }),
  );
  assert.equal(f.source, 'Mixed sources');
  assert.equal(f.src, -1);
  assert.equal(pipLabel(f), 'DSM1, mixed sources Zoom 1 and CAM 2, opens Page Cameras');
});

test('no source is not the same as no answer yet', () => {
  assert.equal(pipLabel(pipFace(pip, ctx({ env: envOf([{ dst: 2, level: 1, src: -1 }]) }))), 'DSM1, no source, opens Page Cameras');
  const f = pipFace(pip, ctx({ env: envOf([]) }));
  assert.equal(f.source, '');
  assert.equal(pipLabel(f), 'DSM1, opens Page Cameras');
});

test('the label has each state in words', () => {
  const st = { ...createState(), staged: [{ dst: 2, src: 11, levels: [1] }], view: { dst: 2, levels: null } };
  const f = pipFace(pip, ctx({ st, env: envOf([{ dst: 2, level: 1, src: 10 }], [2]) }));
  assert.equal(pipLabel(f), 'DSM1, current source Zoom 1, staged source CAM 2, viewed, protected, opens Page Cameras');
  assert.equal(
    pipLabel(f, { down: true, status: 'Name moved' }),
    'DSM1, current source Zoom 1, staged source CAM 2, viewed, protected, router down, name moved, opens Page Cameras',
  );
  const done = { ...createState(), results: { 2: { result: 'failed', at: 0, error: 'timeout' } } };
  assert.match(pipLabel(pipFace(pip, ctx({ st: done }))), /, failed: timeout, /);
});

test('a greyed pip opens no Page', () => {
  assert.equal(pipLabel(pipFace({ ...pip, page: 'gone' }, ctx())), 'DSM1, current source Zoom 1');
});

test("the artwork is the source's own on the Source Page, then on another Page, then its Default artwork", () => {
  const byList = (list) => defaultsBy(list, 'r-a');
  const none = byList([]);
  assert.equal(pipArt(panel, pip, 10, none).art, 'icon:camera');
  assert.equal(pipArt(panel, { ...pip, page: 'wall' }, 10, none).art, 'icon:tv');
  const defaults = byList([
    { kind: 'source', router: 'r-b', n: 11, art: 'icon:mic' },
    { kind: 'source', router: 'r-a', n: 11, art: 'icon:video', artB: '2' },
  ]);
  const uidOf = (n) => (n >= SPAN ? 'r-b' : 'r-a');
  assert.deepEqual(pick(pipArt(panel, pip, 11, defaults, uidOf)), { art: 'icon:video', artB: '2' });
  assert.equal(pipArt(panel, pip, SPAN + 11, defaults, uidOf).art, 'icon:mic', 'an item of the second router');
});

test('a source with no artwork leaves the artwork that the pip sets, and Hide text then hides nothing', () => {
  const own = { ...pip, art: 'icon:tv', hideText: true };
  const none = defaultsBy([], '');
  assert.equal(pipArt(panel, own, 11, none).art, 'icon:tv');
  assert.equal(pipArt(panel, own, 11, none).hideText, false);
  assert.equal(pipArt(panel, own, 10, none).hideText, true);
  assert.equal(pipArt(panel, own, -1, none).art, 'icon:tv');
  assert.equal(pipArt(panel, pip, -1, none), null);
});

const pick = ({ art, artB }) => ({ art, artB });
