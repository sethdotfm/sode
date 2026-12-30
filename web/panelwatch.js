// Imported by the Sode page and the panels pages, so a watcher is told on either. An offline alert is a row in the banner
// on Home, and a toast on a page with no banner. Both have the words and the actions of panelwatchrules.js.
import { el, emit, icon, on, onMsg, wsSend, setTip } from './core.js';
import { btn } from './formbits.js';
import {
  ALERT_ACTIONS,
  CLEAR_ALL,
  OPEN_ALERT,
  alarmMsg,
  alertKey,
  alertText,
  alertsKind,
  alertsText,
  goneAlerts,
  noticeKey,
  noticeText,
  shouldNotify,
} from './panelwatchrules.js';
import { guardAll, guardNext } from './pressguard.js';
import { tone } from './tones.js';

const TOAST_MS = 20000;
// The click of a press comes after its pointerup.
const CLICK_MS = 80;
// A pointerup outside the window does not come, so the alerts wait no longer than this.
const PRESS_MS = 5000;

let stack = null;
let badge = null;
// By alertKey, or `back` and the device of a return.
const toasts = new Map();
// One { box, list, head, title, rows } for each layout of Home.
const banners = [];
// The rows of panelsOffline, each with `at`, the time it came.
let offline = [];

function host() {
  if (stack) return stack;
  stack = el('div', 'bl-toast-stack sode-toasts');
  stack.setAttribute('aria-live', 'polite');
  badge = el('a', 'bl-badge');
  badge.href = 'panels';
  badge.hidden = true;
  badge.dataset.panelBadge = '';
  stack.append(badge);
  document.body.append(stack);
  return stack;
}

// An alert that comes or goes moves what is under it, so it waits while a pointer is down.
let pressed = 0;
let waiting = [];
function lift() {
  clearTimeout(pressed);
  pressed = 0;
  const todo = waiting;
  waiting = [];
  for (const f of todo) f();
}
function hold(ms) {
  clearTimeout(pressed);
  pressed = setTimeout(lift, ms);
}
document.addEventListener('pointerdown', () => hold(PRESS_MS), true);
for (const t of ['pointerup', 'pointercancel']) document.addEventListener(t, () => pressed && hold(CLICK_MS), true);
const whenUp = (f) => (pressed ? waiting.push(f) : f());

// The seconds count up on each alert that shows.
const lines = new Map(); // text node -> its row
let tick = 0;
const secsNow = (r) => ({ ...r, secs: r.secs + (Date.now() - r.at) / 1000 });
function count() {
  for (const [node, r] of lines) {
    if (node.isConnected) node.textContent = alertText(secsNow(r)).text;
    else lines.delete(node);
  }
  if (!lines.size) tick = void clearInterval(tick);
}
function countLine(node, r) {
  lines.set(node, r);
  tick ||= setInterval(count, 1000);
}

function actions(r, cls) {
  const link = el('a', 'bl-btn bl-btn--sm', OPEN_ALERT);
  link.href = `panels/${r.panel}`;
  const send = (id) => (e) => {
    guardNext(e);
    wsSend(alarmMsg(r, id));
  };
  const acts = ALERT_ACTIONS.map((a) => {
    const b = btn('bl-btn--sm sode-alert__act', a.text, send(a.id));
    b.dataset.panelAlarm = a.id;
    if (a.id === 'instance' && !r.instance) setTip(b, 'You still get a notice when the whole panel is offline');
    return b;
  });
  return el('div', `sode-alert__acts ${cls}`, link, ...acts);
}

// Takes a card out. Focus in it goes to the same action of the next one.
function takeAway(node) {
  const f = document.activeElement;
  const next = node.contains(f) && (node.nextElementSibling || node.previousElementSibling);
  const same = next && f.dataset.panelAlarm && next.querySelector(`[data-panel-alarm="${f.dataset.panelAlarm}"]`);
  node.remove();
  if (same) same.focus({ preventScroll: true });
}

function dropToast(key) {
  const node = toasts.get(key);
  if (!node) return false;
  toasts.delete(key);
  takeAway(node);
  return true;
}

function showToast(key, t, { row, timed } = {}) {
  dropToast(key);
  const msg = el('div', 'bl-toast__msg', t.text);
  const close = btn('bl-btn--ghost bl-btn--icon bl-btn--sm bl-toast__close', icon('x'), (e) => {
    guardNext(e);
    dropToast(key);
  });
  close.setAttribute('aria-label', 'Dismiss');
  const node = el(
    'div',
    // A panel that came back is healthy, so its toast has no color (tones.js).
    `${tone(t.kind, 'toast')} sode-alert__toast`,
    el('span', 'bl-toast__icon', icon(t.icon)),
    el('div', 'bl-toast__body sode-alert__body', el('div', 'bl-toast__title sode-alert__title', t.title), msg),
    close,
    row ? actions(row, 'sode-alert__acts--toast') : null,
  );
  node.dataset.panelToast = row ? 'lost' : 'back';
  if (t.kind === 'error') node.setAttribute('role', 'alert');
  if (row) {
    // The count is no news to a screen reader.
    msg.setAttribute('aria-live', 'off');
    countLine(msg, row);
  }
  toasts.set(key, node);
  host().append(node);
  if (timed) {
    close.classList.add('sode__toast-timed');
    close.style.setProperty('--toast-ms', `${TOAST_MS}ms`);
    setTimeout(() => whenUp(() => toasts.get(key) === node && dropToast(key)), TOAST_MS);
  }
  fit();
  guardAll();
}

const toastKeys = (kind) => [...toasts].filter(([, node]) => node.dataset.panelToast === kind).map(([k]) => k);

// The toasts that have no room go: first the returns, then the oldest alerts. The badge still counts an alert.
function fit() {
  const keys = [...toastKeys('back'), ...toastKeys('lost')].slice(0, -1);
  while (keys.length && stack.getBoundingClientRect().top < 0) dropToast(keys.shift());
}
addEventListener('resize', fit);

function notice(n) {
  const t = noticeText(n);
  const key = noticeKey(n);
  const back = `back\n${n.panel}\n${n.device.toLowerCase()}`;
  mountBanners();
  if (n.state === 'back') {
    // The person can be away from the screen. So a return that ends an alert still on the page stays until Dismiss.
    const seen = dropToast(key) || (banners.length > 0 && offline.some((r) => alertKey(r) === key));
    showToast(back, t, { timed: !seen });
  } else {
    dropToast(back);
    if (!banners.length) showToast(key, t, { row: { ...n, instance: n.offline ? '' : n.device, at: Date.now() } });
  }
  browserNotice(t, n);
}

function browserNotice(t, n) {
  if (typeof Notification === 'undefined') return;
  if (!shouldNotify(Notification.permission)) return;
  try {
    new Notification(t.title, { body: t.text, tag: `sode-panel-${n.panel}` });
  } catch {}
}

function mountBanners() {
  if (banners.length) return;
  for (const next of [document.getElementById('home-bar'), document.getElementById('m-result')]) {
    if (!next) continue;
    const box = el('div', 'sode__outage');
    box.dataset.panelOutage = '';
    next.before(box);
    const all = btn('bl-btn--sm', CLEAR_ALL, (e) => {
      guardNext(e);
      for (const r of offline) wsSend(alarmMsg(r, 'clear'));
    });
    all.dataset.panelAlarm = 'all';
    const title = el('strong');
    const list = el('div', 'sode__outage-list');
    list.setAttribute('aria-live', 'polite');
    list.dataset.stillList = '';
    banners.push({ box, title, head: el('div', 'sode__outage-head', title, all), list, rows: new Map() });
  }
}

function bannerRow(r) {
  const t = alertText(secsNow(r));
  const text = el('div', null, t.text);
  text.setAttribute('aria-live', 'off');
  countLine(text, r);
  const node = el(
    'div',
    `${tone(t.kind, 'alert')} sode__outage-row`,
    icon(t.icon),
    el('div', 'sode__banner-body sode-alert__title', el('div', 'bl-alert__title', t.title), text),
    actions(r, 'sode-alert__acts--row'),
  );
  node.setAttribute('role', 'group');
  node.setAttribute('aria-label', t.title);
  return node;
}

function drawBanner(b) {
  if (!offline.length) {
    b.rows.clear();
    b.list.replaceChildren();
    return b.box.replaceChildren();
  }
  b.head.hidden = offline.length < 2;
  b.title.textContent = alertsText(offline);
  for (const k of goneAlerts([...b.rows.keys()], offline)) {
    takeAway(b.rows.get(k));
    b.rows.delete(k);
  }
  offline.forEach((r, i) => {
    const key = alertKey(r);
    const node = b.rows.get(key) || bannerRow(r);
    b.rows.set(key, node);
    if (b.list.children[i] !== node) b.list.insertBefore(node, b.list.children[i] || null);
  });
  // The sliding wrapper stays across redraws so only the first appearance animates.
  if (!b.box.firstChild) b.box.append(el('div', 'sode__banner', el('div', 'sode__banner-in', b.head, b.list)));
}

function setAlerts(rows) {
  emit('panelAlerts');
  host();
  mountBanners();
  offline = rows.map((r) => ({ ...r, at: Date.now() }));
  const high = () => banners.map((b) => b.box.offsetHeight).join();
  const was = high();
  banners.forEach(drawBanner);
  if (high() !== was) guardAll();
  const gone = goneAlerts(toastKeys('lost'), offline);
  gone.forEach(dropToast);
  if (gone.length) guardAll();
  badge.hidden = rows.length === 0 || banners.length > 0;
  badge.className = tone(alertsKind(rows), 'badge');
  badge.replaceChildren(...(rows.length ? [icon('wifi-off'), alertsText(rows)] : []));
  setTip(badge, rows.map((r) => alertText(r).title).join('\n'), 'end');
}

export const notifyPermission = () => (typeof Notification === 'undefined' ? 'unsupported' : Notification.permission);

// Call from a click: browsers prompt only for a gesture.
export async function askNotifyPermission() {
  if (notifyPermission() === 'default') {
    try {
      await Notification.requestPermission();
    } catch {}
  }
  return notifyPermission();
}

// Sode sends no empty list at a sign-in. So alerts from before the socket closed go when none comes with the access.
const LIST_MS = 1000;
let listed = true;
on('wsclose', () => (listed = false));
on('access', () => listed || setTimeout(() => listed || whenUp(() => setAlerts([])), LIST_MS));

onMsg('panelNotice', (n) => whenUp(() => notice(n)));
onMsg('panelsOffline', (m) => {
  listed = true;
  whenUp(() => setAlerts(m.offline || []));
});
