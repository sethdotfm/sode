import test from 'node:test';
import assert from 'node:assert/strict';
import {
  durationText,
  noticeText,
  deviceFrom,
  shouldNotify,
  keepaliveBody,
  KEEPALIVE_MS,
  permissionText,
  streamPath,
  retryMs,
  alertText,
  alertsText,
  alertsKind,
  alertKey,
  noticeKey,
  alarmMsg,
  ALERT_ACTIONS,
  goneAlerts,
  renameTo,
  fromPanel,
} from '../panelwatchrules.js';

test('a call from a panel page says its panel and instance in headers, and keeps the ones it had', () => {
  assert.deepEqual(fromPanel({ headers: { 'Content-Type': 'application/json' } }, 'p-1', 'Lobby'), {
    headers: { 'Content-Type': 'application/json', 'X-Sode-Panel': 'p-1', 'X-Sode-Instance': 'Lobby' },
  });
  assert.deepEqual(fromPanel({ method: 'POST' }, 'p-1', ''), { method: 'POST', headers: { 'X-Sode-Panel': 'p-1' } });
  assert.deepEqual(fromPanel({}, '', 'Lobby'), {});
  assert.deepEqual(fromPanel(undefined, 'p-1', 'Lobby'), { headers: { 'X-Sode-Panel': 'p-1', 'X-Sode-Instance': 'Lobby' } });
});

test('durations read in the largest sensible unit', () => {
  assert.equal(durationText(1), '1 second');
  assert.equal(durationText(46), '46 seconds');
  assert.equal(durationText(60), '1 minute');
  assert.equal(durationText(125), '2 minutes 5 seconds');
  assert.equal(durationText(3600 + 300), '1 hour 5 minutes');
  assert.equal(durationText(2 * 86400), '2 days');
});

const wall = { panel: 'p-1', name: 'Wall', device: 'Lobby', secs: 50 };
const lobby = { ...wall, instance: 'lobby' };
const door = { panel: 'p-2', name: 'Door', device: 'Hall', secs: 9 };

test('an alert of a panel is an error, and one instance of it is a warning', () => {
  assert.deepEqual(alertText(wall), {
    kind: 'error',
    icon: 'wifi-off',
    title: 'Wall is offline',
    text: 'No instance is online. Lobby: no contact for 50 seconds.',
  });
  assert.deepEqual(alertText(lobby), { kind: 'warn', icon: 'wifi-off', title: 'Wall lost Lobby', text: 'No contact for 50 seconds.' });
});

test('a notice has the same words as the alert in the list', () => {
  const lost = { state: 'lost', panel: 'p-1', name: 'Wall', device: 'Lobby', secs: 50 };
  assert.deepEqual(noticeText({ ...lost, offline: true }), alertText(wall));
  assert.deepEqual(noticeText({ ...lost, offline: false }), alertText(lobby));
  assert.equal(noticeKey({ ...lost, offline: true }), alertKey(wall));
  assert.equal(noticeKey({ ...lost, offline: false }), alertKey(lobby));
});

test('a return has no color and names what came back', () => {
  const back = { state: 'back', panel: 'p-1', name: 'Wall', device: 'Lobby', secs: 130 };
  assert.deepEqual(noticeText({ ...back, offline: false }), {
    kind: 'ok',
    icon: 'wifi',
    title: 'Wall: Lobby is back',
    text: 'Lobby is back after 2 minutes 10 seconds.',
  });
  assert.equal(noticeText({ ...back, offline: true }).title, 'Wall is back');
});

test('the words over many alerts and on the badge count what they hold', () => {
  assert.equal(alertsText([wall]), '1 panel offline');
  assert.equal(alertsText([wall, door]), '2 panels offline');
  assert.equal(alertsText([lobby]), '1 instance offline');
  assert.equal(alertsText([lobby, { ...lobby, instance: 'hall' }]), '2 instances offline');
  assert.equal(alertsText([door, lobby]), '1 panel and 1 instance offline');
  assert.equal(alertsText([door, wall, lobby]), '2 panels and 1 instance offline');
  assert.equal(alertsKind([lobby]), 'warn');
  assert.equal(alertsKind([lobby, door]), 'error');
});

test('each alert has the same actions, and each one says what it is for', () => {
  assert.deepEqual(
    ALERT_ACTIONS.map((a) => a.text),
    ['Clear for now', 'Stop notifying for this instance', 'Stop notifying for this panel'],
  );
  const sent = (r) => ALERT_ACTIONS.map((a) => [alarmMsg(r, a.id).instance, alarmMsg(r, a.id).action]);
  assert.deepEqual(sent(lobby), [
    ['lobby', 'clear'],
    ['lobby', 'stop'],
    ['', 'stop'],
  ]);
  // The alert of a panel names its last instance.
  assert.deepEqual(sent(wall), [
    ['', 'clear'],
    ['Lobby', 'stop'],
    ['', 'stop'],
  ]);
  assert.deepEqual(alarmMsg(lobby, 'clear'), { t: 'panelAlarm', panel: 'p-1', instance: 'lobby', action: 'clear' });
});

test('an open toast goes when its alert is not in the list', () => {
  const open = [alertKey(wall), alertKey(lobby), alertKey(door)];
  assert.deepEqual(goneAlerts(open, [lobby, door]), [alertKey(wall)]);
  assert.deepEqual(goneAlerts(open, []), open);
});

test('a device name is trimmed and capped as the server caps it', () => {
  assert.equal(deviceFrom('  Lobby '), 'Lobby');
  assert.equal(deviceFrom('x'.repeat(60)).length, 40);
  assert.equal(deviceFrom(null), '');
  assert.deepEqual(JSON.parse(keepaliveBody(' Lobby ')), { device: 'Lobby' });
});

test('the keepalive is 15 seconds', () => assert.equal(KEEPALIVE_MS, 15000));

test('a browser notification fires whenever the person allowed them', () => {
  assert.equal(shouldNotify('granted'), true);
  assert.equal(shouldNotify('denied'), false);
  assert.equal(shouldNotify('default'), false);
});

test('the notification state tells the person what the browser allows', () => {
  assert.equal(permissionText('granted').state, 'on');
  assert.equal(permissionText('default').state, 'ask');
  assert.equal(permissionText('denied').state, 'blocked');
  assert.match(permissionText('denied').text, /blocked/);
  assert.equal(permissionText('unsupported').state, 'none');
});

test('the stream path carries the device and a retry backs off to 10 seconds', () => {
  assert.equal(streamPath('p-1', ' Lobby tablet '), 'api/v1/panels/p-1/instances/stream?device=Lobby%20tablet');
  assert.deepEqual([0, 1, 2, 3, 4, 9].map(retryMs), [1000, 2000, 4000, 8000, 10000, 10000]);
});

test('a rename is the trimmed name when it is new and not empty, else nothing', () => {
  assert.equal(renameTo('Lobby', '  Bar '), 'Bar');
  assert.equal(renameTo('Lobby', 'lobby'), 'lobby');
  assert.equal(renameTo('Lobby', ' Lobby '), '');
  assert.equal(renameTo('Lobby', '   '), '');
});
