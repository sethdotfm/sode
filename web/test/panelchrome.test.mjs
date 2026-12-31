import test from 'node:test';
import assert from 'node:assert/strict';
import { headHidden, fullscreenWords, withKiosk, mayShape, panelsHref } from '../panelchromerules.js';

test('the Kiosk button adds its flag to the address and keeps the rest', () => {
  assert.equal(withKiosk(''), '#kiosk=1');
  assert.equal(withKiosk('#'), '#kiosk=1');
  assert.equal(withKiosk('#key=abc'), '#key=abc&kiosk=1');
  assert.equal(withKiosk('#kiosk=1&x=2'), '#kiosk=1&x=2');
  assert.equal(withKiosk('#kiosk=0'), '#kiosk=0&kiosk=1');
});

test('the header hides for a kiosk or a panel without a title bar', () => {
  assert.equal(headHidden(false, true), false);
  assert.equal(headHidden(true, true), true);
  assert.equal(headHidden(false, false), true);
});

test('the buttons name what the next press does', () => {
  assert.deepEqual(fullscreenWords(false), { icon: 'maximize', label: 'Full screen' });
  assert.deepEqual(fullscreenWords(true), { icon: 'minimize', label: 'Leave full screen' });
});

test('Kiosk mode and Full width are for a signed-in person who can edit the panel', () => {
  const panel = { canEdit: false, owner: 'Ana' };
  assert.equal(mayShape({ user: 'Bo', trusted: false }, { ...panel, canEdit: true }), true);
  assert.equal(mayShape({ user: 'Bo', trusted: false }, panel), false);
  assert.equal(mayShape({ user: 'Bo', trusted: true }, panel), true, 'a panel on its own key says canEdit false');
  assert.equal(mayShape({ user: 'Ana', trusted: false }, panel), true);
  assert.equal(mayShape({ user: '' }, { ...panel, canEdit: true }), false);
  assert.equal(mayShape(null, panel), false);
  assert.equal(mayShape({ user: 'Ana' }, null), false);
});

test('the Panels icon opens the public directory only for a signed-out person whom /panels would ask to sign in', () => {
  const locked = { locks: { panel: true } };
  assert.equal(panelsHref({ user: '', cfg: locked }), 'panels/public');
  assert.equal(panelsHref({ user: 'Ana', cfg: locked }), 'panels');
  assert.equal(panelsHref({ user: '', cfg: { locks: { panel: false } } }), 'panels');
  assert.equal(panelsHref({ user: '', cfg: { ...locked, publicPanels: false } }), 'panels');
  assert.equal(panelsHref({ user: '', cfg: null }), 'panels');
});
