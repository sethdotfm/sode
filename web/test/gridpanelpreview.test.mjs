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
  assert.equal(m.head, '3 routes, 2 change, 1 already there, 1 left out');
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
  assert.equal(m.head, '1 route, 1 changes');
});
