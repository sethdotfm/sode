import { test } from 'node:test';
import assert from 'node:assert/strict';
import './domstub.mjs';

const { unsavedWords } = await import('../historyunsaved.js');

test('the banner gives the reason, the count and that takes still work', () => {
  const one = unsavedWords({ n: 1, err: 'no space left on device' }, null);
  assert.equal(one.title, 'History is not saved');
  assert.match(one.text, /^Takes still work\. 1 entry is only in memory, and a restart loses it \(no space left on device\)\.$/);
  assert.match(unsavedWords({ n: 12, err: 'x' }, null).text, /12 entries are only in memory, and a restart loses them/);
});

test('the same banner tells of the Communication Log', () => {
  const log = unsavedWords(null, { n: 2, err: 'x' });
  assert.equal(log.title, 'Communication Log is not saved');
  assert.match(log.text, /^Takes still work\. 2 rows are only in memory, and a restart loses them \(x\)\.$/);
  assert.match(unsavedWords(null, { n: 0, err: 'x' }).text, /Router messages do not go in the log \(x\)/);
  const both = unsavedWords({ n: 1, err: 'x' }, { n: 2, err: 'x' });
  assert.equal(both.title, 'History and Communication Log are not saved');
  assert.match(both.text, /1 entry and 2 rows are only in memory, and a restart loses them/);
});
