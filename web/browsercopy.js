// browserCopy makes the server write one Settings saves row (docs/agents/profiles.md).

import { on, request } from './core.js';
import { browserValues } from './exportcalls.js';
import { copyDoc, toClear } from './browsercopyrules.js';
import { openReview } from './reviewsheet.js';
import { setPref } from './device.js';
import { moveLocalSets } from './filterstore.js';
import { localPresets, putLocalPresets } from './presetstore.js';

const send = async (parts) => {
  const m = await request('browserCopyResult', { t: 'browserCopy', ...parts });
  return { ok: !!m.ok, err: m.err || '' };
};

function clear(moved, keep) {
  const c = toClear(moved, keep);
  for (const name of c.prefs) setPref(name, '');
  const gone = (names) => (s) => !names.some((n) => n.toLowerCase() === s.name.toLowerCase());
  if (c.filterSets.length) moveLocalSets(c.filterSets);
  if (c.presets.length) putLocalPresets(localPresets().filter(gone(c.presets)));
}

export function openBrowserCopy() {
  openReview({
    doc: copyDoc(browserValues()),
    scope: 'user',
    title: 'Copy this browser to My user',
    source: 'This browser',
    copy: { send, clear },
  });
}

on('openBrowserCopy', openBrowserCopy);
