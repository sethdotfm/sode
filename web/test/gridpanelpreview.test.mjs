import test from 'node:test';
import assert from 'node:assert/strict';

import './domstub.mjs';
const { gridPreview } = await import('../gridpanelconfirm.js');
const { previewModel } = await import('../previewrules.js');

const item = (dst, groups, now) => ({ dst, dstName: `D${dst}`, groups: groups.map(([src, levels]) => ({ src, srcName: `S${src}`, levels })), now });

test('a Grid panel take: a source already routed is already there, the rest change, warnings are left out first', () => {
  const plan = {
    verb: 'take',
    warnings: ['S3 to D9, since D9 is protected'],
    items: [
      item(1, [[7, [1, 2]]], [{ src: 7, srcName: 'S7', levels: [1, 2] }]),
      item(
        2,
        [[7, [1, 2]]],
        [
          { src: 7, srcName: 'S7', levels: [1] },
          { src: 8, srcName: 'S8', levels: [2] },
        ],
      ),
      item(3, [[7, [1]]], [{ src: -1, srcName: 'nothing', levels: [1] }]),
    ],
  };
  const m = previewModel(gridPreview(plan));
  assert.equal(m.head, '3 routes, 2 changes, 1 already there, 1 left out');
  assert.deepEqual(
    m.rows.map((r) => [r.dstShow ?? '', r.state]),
    [
      ['', 'out'],
      ['D1', 'there'],
      ['D2', 'change'],
      ['D3', 'change'],
    ],
  );
});

test('a Grid panel take made without the tally says nothing is there', () => {
  const m = previewModel(gridPreview({ verb: 'take', items: [item(1, [[7, [1]]])] }));
  assert.equal(m.head, '1 route, 1 change');
});

test('a Grid panel take: a left-out part names its destination, and a destination counts once', () => {
  const plan = {
    verb: 'take',
    warnings: ['S3 to D1: Protected', 'S4 to D9: Protected'],
    out: [
      { dst: 1, dstName: 'D1', levels: [2], reason: 'S3: Protected' },
      { dst: 9, dstName: 'D9', levels: [1], reason: 'S4: Protected' },
    ],
    items: [item(1, [[7, [1]]]), item(2, [[7, [1]]])],
  };
  const m = previewModel(gridPreview(plan));
  assert.equal(m.head, '2 routes, 2 changes, 1 partly left out, 1 left out');
  assert.deepEqual(
    m.rows.map((r) => [r.dstShow ?? '', r.state, r.reason ?? '']),
    [
      ['D1', 'out', 'S3: Protected'],
      ['D9', 'out', 'S4: Protected'],
      ['D1', 'change', ''],
      ['D2', 'change', ''],
    ],
  );
});

test('leftOutPart: a staged route left out names its destination and why', async () => {
  const { leftOutPart } = await import('../gridpanelrights.js');
  const names = { source: (n) => `S${n}`, destination: (n) => `D${n}`, num: (n) => String(n), routerName: (k, n) => `${k[0]}${n}` };
  assert.deepEqual(leftOutPart({ src: 3, dst: 9, levels: [1, 2], why: 'protected' }, names), {
    dst: 9,
    dstName: 'D9',
    levels: [1, 2],
    reason: 'S3: Protected',
  });
  assert.equal(leftOutPart({ src: 3, dst: 9, levels: [1], why: 'rights' }, names).reason, "S3: Outside this panel's Rights");
});

test('a Grid panel take asks about as many routes as the head line counts', async () => {
  const { takeTitle } = await import('../gridpanelconfirm.js');
  const plan = {
    verb: 'take',
    items: [
      item(1, [
        [7, [1]],
        [8, [2]],
      ]),
      item(2, [[7, [1]]]),
    ],
  };
  assert.equal(takeTitle(plan), 'Take 2 routes?');
  assert.equal(previewModel(gridPreview(plan)).counts.routes, 2);
  assert.equal(previewModel(gridPreview(plan)).head, '2 routes, 2 changes');
});
