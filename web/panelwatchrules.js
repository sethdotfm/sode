// Monitoring text and timing (docs/panels-design.md, Monitoring). Pure.

export const KEEPALIVE_MS = 15000;
const RETRY_MIN_MS = 1000;
const RETRY_MAX_MS = 10000;

export const streamPath = (id, device) => `api/v1/panels/${id}/instances/stream?device=${encodeURIComponent(deviceFrom(device))}`;

export const retryMs = (n) => Math.min(RETRY_MAX_MS, RETRY_MIN_MS * 2 ** Math.max(0, n));
const DEVICE_MAX = 40;

export function durationText(secs) {
  const s = Math.max(0, Math.round(secs));
  const plural = (n, w) => `${n} ${w}${n === 1 ? '' : 's'}`;
  if (s < 60) return plural(s, 'second');
  if (s < 3600) {
    const m = Math.floor(s / 60);
    return plural(m, 'minute') + (s % 60 ? ` ${plural(s % 60, 'second')}` : '');
  }
  if (s < 86400) {
    const h = Math.floor(s / 3600);
    const m = Math.floor((s % 3600) / 60);
    return plural(h, 'hour') + (m ? ` ${plural(m, 'minute')}` : '');
  }
  const d = Math.floor(s / 86400);
  const h = Math.floor((s % 86400) / 3600);
  return plural(d, 'day') + (h ? ` ${plural(h, 'hour')}` : '');
}

// One offline alert has one set of words, one icon and one set of actions, on the toast and on the Home banner. r: a row of
// panelsOffline. A row with an `instance` is one lost instance; a row with none is a whole panel.
export function alertText(r) {
  const secs = durationText(r.secs);
  if (r.instance) return { kind: 'warn', icon: 'wifi-off', title: `${r.name} lost ${r.device}`, text: `No contact for ${secs}.` };
  return { kind: 'error', icon: 'wifi-off', title: `${r.name} is offline`, text: `No instance is online. ${r.device}: no contact for ${secs}.` };
}
export const alertKey = (r) => `${r.panel}\n${(r.instance || '').toLowerCase()}`;

export const OPEN_ALERT = 'Open panel';
export const ALERT_ACTIONS = [
  { id: 'clear', text: 'Clear for now' },
  { id: 'instance', text: 'Stop notifying for this instance' },
  { id: 'panel', text: 'Stop notifying for this panel' },
];
export const CLEAR_ALL = 'Clear all for now';

export const alarmMsg = (r, id) => ({
  t: 'panelAlarm',
  panel: r.panel,
  instance: id === 'panel' ? '' : r.instance || (id === 'instance' ? r.device : ''),
  action: id === 'clear' ? 'clear' : 'stop',
});

// offline: the panel has no instance left, or had none before this return.
const noticeRow = (n) => ({ ...n, instance: n.offline ? '' : n.device });
export const noticeKey = (n) => alertKey(noticeRow(n));
export function noticeText(n) {
  if (n.state !== 'back') return alertText(noticeRow(n));
  return {
    kind: 'ok',
    icon: 'wifi',
    title: n.offline ? `${n.name} is back` : `${n.name}: ${n.device} is back`,
    text: `${n.device} is back after ${durationText(n.secs)}.`,
  };
}

// The badge, and the head over two or more alerts.
export function alertsText(rows) {
  const one = rows.filter((r) => r.instance).length;
  const count = (n, noun) => (n ? [`${n} ${noun}${n === 1 ? '' : 's'}`] : []);
  return `${[...count(rows.length - one, 'panel'), ...count(one, 'instance')].join(' and ')} offline`;
}
export const alertsKind = (rows) => (rows.every((r) => r.instance) ? 'warn' : 'error');

// The keys in open that have no row: an action on any page of this user, or a return, ended them.
export function goneAlerts(open, rows) {
  const on = new Set(rows.map(alertKey));
  return open.filter((k) => !on.has(k));
}

export const deviceFrom = (s) =>
  String(s || '')
    .trim()
    .slice(0, DEVICE_MAX);

// Sent even with the page in front, so the person gets the same alert in every browser they watch from.
export const shouldNotify = (permission) => permission === 'granted';

export const keepaliveBody = (device) => JSON.stringify({ device: deviceFrom(device) });

// Headers that tie a page's /api/v1 call to its panel and instance for Communication Log rows (docs/agents/comm-log.md).
// The server trusts them only as the page's own word; a panel's own key proves the panel by itself.
export function fromPanel(init = {}, id, instance, instanceId = '') {
  if (!id) return init;
  const headers = { ...init.headers, 'X-Sode-Panel': id };
  if (instance) headers['X-Sode-Instance'] = deviceFrom(instance);
  if (instanceId) headers['X-Sode-Instance-Id'] = instanceId; // instanceid.js
  return { ...init, headers };
}

// The Notification API is missing in some browsers and over plain HTTP.
export function permissionText(permission) {
  if (permission === 'granted') return { state: 'on', text: 'Browser notifications are on.' };
  if (permission === 'denied') {
    return {
      state: 'blocked',
      text: 'Browser notifications are blocked for this site. Allow them in the browser site settings to get alerts outside this tab.',
    };
  }
  if (permission === 'default') return { state: 'ask', text: 'Browser notifications are not allowed yet.' };
  return { state: 'none', text: 'This browser cannot show notifications here, so alerts show in Sode only.' };
}

// '' when there is nothing to change (blank or the same name).
export function renameTo(current, input) {
  const name = deviceFrom(input);
  return name && name !== current ? name : '';
}
