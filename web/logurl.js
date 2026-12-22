// The /log page's filters and uptime window in its address, so a saved address or a reload opens the same view. Pure.
// The address wins over this browser's saved filter (sode-log-filter); a bare /log uses the saved one.
import { normalizeKinds } from './logkinds.js';
import { presetId } from './uptime.js';

// The query names. They are part of a saved address, so a rename breaks old saved addresses (docs/persisted-names.md).
const KEYS = ['show', 'problems', 'source', 'destination', 'routers', 'range', 'from', 'to'];
// A datetime-local value: local time, seconds optional.
const STAMP = /^\d{4}-\d\d-\d\dT\d\d:\d\d(:\d\d)?$/;

export const hasLogState = (search) => KEYS.some((k) => new URLSearchParams(search).has(k));

const list = (v) => (v ? v.split(',').filter(Boolean) : []);

// filter is what log.js keeps ({kinds, problems, src, dst, routers}). range is a preset id or null. from and to are the
// values of the From and To boxes. A value that is not valid is left out, so a hand-made address cannot break the page.
export function readLogState(search, dflt) {
  const q = new URLSearchParams(search);
  const stamp = (k) => (STAMP.test(q.get(k) || '') ? q.get(k) : '');
  const range = q.get('range');
  return {
    filter: {
      kinds: q.has('show') ? normalizeKinds(list(q.get('show')), dflt.kinds) : dflt.kinds.slice(),
      problems: q.get('problems') === '1',
      src: q.get('source') || '',
      dst: q.get('destination') || '',
      routers: list(q.get('routers')),
    },
    range: range && presetId(range) === range ? range : null,
    from: range ? '' : stamp('from'),
    to: range ? '' : stamp('to'),
  };
}

// The query for one view, without its "?". A range moves with the clock, so it never has From or To.
export function writeLogState({ filter, range, from, to }) {
  const q = new URLSearchParams();
  q.set('show', filter.kinds.join(','));
  if (filter.problems) q.set('problems', '1');
  if (filter.src) q.set('source', filter.src);
  if (filter.dst) q.set('destination', filter.dst);
  if (filter.routers.length) q.set('routers', filter.routers.join(','));
  if (range) q.set('range', range);
  else {
    if (from) q.set('from', from);
    if (to) q.set('to', to);
  }
  return q.toString();
}
