import './domstub.mjs';
import { test } from 'node:test';
import assert from 'node:assert/strict';

globalThis.matchMedia ??= () => ({ matches: false, addEventListener() {} });
const { wholeFile } = await import('../exportcalls.js');

test('a download that stops says what to do', async () => {
  await assert.rejects(wholeFile({ blob: () => Promise.reject(new TypeError('network error')) }), /stopped before its end\. Try again\./);
  assert.equal(await wholeFile({ blob: async () => 'zip' }), 'zip');
});
