import { test } from 'node:test';
import assert from 'node:assert/strict';
import './domstub.mjs';

const { unsavedText } = await import('../historyunsaved.js');

test('the banner gives the reason, the count and that takes still work', () => {
  const one = unsavedText({ n: 1, err: 'no space left on device' });
  assert.match(one, /no space left on device\. 1 entry is only in memory, and a restart loses that entry\. Takes still work/);
  assert.match(unsavedText({ n: 12, err: 'x' }), /12 entries are only in memory, and a restart loses those entries\./);
});
