// The labels of a panel before the first names answer, and after a failed one.
import test from 'node:test';
import assert from 'node:assert/strict';
import { namesFrom, NO_NAMES } from '../panelrules.js';

test('before the first answer a label is blank; after a failed read it is the number', () => {
  const src = { kind: 'source', n: 10 };
  assert.equal(namesFrom({}).of(src), '');
  assert.equal(namesFrom({}).destination(3), '');
  assert.equal(namesFrom(NO_NAMES).of(src), 'Source 10');
  assert.equal(namesFrom({ sources: [], destinations: [], numberOffset: 1 }).destination(3), 'Destination 4');
  assert.equal(namesFrom({}).of({ ...src, caption: 'Studio' }), 'Studio');
});
