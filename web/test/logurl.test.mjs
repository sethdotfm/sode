import test from 'node:test';
import assert from 'node:assert/strict';
import { hasLogState, readLogState, writeLogState } from '../logurl.js';
import { KIND_IDS } from '../logkinds.js';

const dflt = { kinds: ['connect', 'command'] };

test('a bare address has no state, so the saved filter is used', () => {
  assert.equal(hasLogState(''), false);
  assert.equal(hasLogState('?x=1'), false);
  assert.equal(hasLogState('?range=1h'), true);
});

test('a view goes to the address and comes back the same', () => {
  const view = {
    filter: { kinds: ['link', 'api'], problems: true, src: 'CAM 1', dst: '1-4', routers: ['u1', 'u2'] },
    range: null,
    from: '2026-12-21T10:00',
    to: '2026-12-21T11:30:59',
  };
  const back = readLogState('?' + writeLogState(view), dflt);
  assert.deepEqual(back, { ...view, filter: { ...view.filter, kinds: KIND_IDS.filter((k) => ['link', 'api'].includes(k)) } });
});

test('a range moves with the clock, so it keeps no From or To', () => {
  const q = writeLogState({ filter: { kinds: ['link'], problems: false, src: '', dst: '', routers: [] }, range: '6h', from: 'x', to: 'y' });
  assert.equal(q, 'show=link&range=6h');
  assert.deepEqual(readLogState('?range=6h&from=2026-12-21T10:00', dflt), {
    filter: { kinds: dflt.kinds, problems: false, src: '', dst: '', routers: [] },
    range: '6h',
    from: '',
    to: '',
  });
});

test('values that are not valid are left out', () => {
  const s = readLogState('?show=nope&range=2y&from=yesterday&to=2026-12-21T25', dflt);
  assert.deepEqual(s.filter.kinds, KIND_IDS);
  assert.equal(s.range, null);
  assert.equal(s.from, '');
  assert.equal(s.to, '');
});
