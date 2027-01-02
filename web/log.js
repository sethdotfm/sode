// The /log page: Communication Log rows, newest first and live, with this browser's filters and the uptime graph.
import { $, el, S, on, connect, wsSend, item, labelNode, linkList, routerData, setTip, loadingLook, whyTip, LINK_DOWN } from './core.js';
import { levelSlot } from './levelview.js';
import { clockPref } from './device.js';
import { filterFn } from './filter.js';
import { readJSON, writeJSON } from './store.js';
import { newPager, rowKey, byNewest } from './logpager.js';
import { KINDS, KIND_IDS, WHY_LABEL, kindLabel, addrText, normalizeKinds, allKinds, pressKind, addNewKinds } from './logkinds.js';
import { isEvent, problem, logPasses, sortKeys, cmpKeyed, newestFirst as newestOf, sortRows, pressRouter, linkResult } from './logfilter.js';
import { initDownloads } from './logdownload.js';
import { routerName } from './routerlinkrules.js';
import { fieldText, saveSummary } from './logsaves.js';
import { statusText } from './statustext.js';
import {
  PRESETS,
  DEFAULT_PRESET,
  MAX_SLOTS,
  slotLabel,
  rangeFor,
  slotFor,
  fullSummary,
  uptimeAsk,
  uptimeLineKeys,
  fitPreset,
  recordStart,
  axisLabels,
} from './uptime.js';
import { hasLogState, readLogState, writeLogState } from './logurl.js';
import { uptimeBars, roveBars } from './uptimebars.js';
import { lockState } from './lock.js';
import { lockCovers } from './lockrules.js';
import './inboxdialog.js';
import './historyunsaved.js';
import { showApprovalCards } from './approvalcards.js';
import './palette.js';
import './homekey.js';
import './themekey.js';
import './docskey.js';
import { bigScrollAll } from './bigscroll.js';
import { pullToLoad } from './widgets.js';
import { aiBadge } from './aibadge.js';
import { panelsBar } from './panelsbar.js';

panelsBar(document.querySelector('.sode-log__head'));

// Entries are kept in finish order but stamped with when first sent (or queued), so the log
// is not strictly in time order. A retried message can finish after later ones. Reading back
// for a range goes this much past its start to catch those.
const TIME_SLACK = 30_000;
const FILTER_KEY = 'sode-log-filter';

const DEFAULT_KINDS = ['connect', 'command', 'api', 'link', 'settings'];
// The address's view (logurl.js), when it names one. It wins over the saved filter.
const fromUrl = hasLogState(location.search) ? readLogState(location.search, { kinds: DEFAULT_KINDS }) : null;

function loadFilter() {
  if (fromUrl) return fromUrl.filter;
  const f = readJSON(FILTER_KEY) || {};
  return {
    kinds: Array.isArray(f.kinds) ? normalizeKinds(addNewKinds(f.kinds, f.known), []) : DEFAULT_KINDS.slice(),
    problems: !!f.problems,
    src: typeof f.src === 'string' ? f.src : '',
    dst: typeof f.dst === 'string' ? f.dst : '',
    routers: Array.isArray(f.routers) ? f.routers.filter((u) => typeof u === 'string') : [],
  };
}
let filter = loadFilter();
const anything = () => true;
let srcOk = filterFn(filter.src) || anything;
let dstOk = filterFn(filter.dst) || anything;

function saveFilter() {
  writeJSON(FILTER_KEY, { ...filter, known: KIND_IDS });
  syncUrl();
}

// The view goes to the address on each change (replaceState: no Back step for each chip).
function syncUrl() {
  const q = writeLogState({ filter, range: chipOn, from: $('log-from').value, to: $('log-to').value });
  history.replaceState(history.state, '', `${location.pathname}?${q}${location.hash}`);
}

// Kept only in the address (logurl.js), not in the saved filter. A range far back means reading the log back to it,
// and that must not happen on every open.
const range = { from: null, to: null };

// What the page shows, and what Download filtered rows keeps of the whole log.
// The Routers chips count only with two or more routers, and only for routers that are still there.
const pickedRouters = () => (S.routers.length > 1 ? filter.routers.filter((u) => S.routers.some((r) => r.uid === u)) : []);
const pageFilter = () => ({ ...filter, routers: pickedRouters(), from: range.from, to: range.to });
const passes = (e) => logPasses(e, pageFilter(), routerData(e.router).off, { src: srcOk, dst: dstOk });

function initFilters() {
  const box = $('log-kinds');
  const legend = box.querySelector('legend');
  const chip = (label, press) => {
    const b = el('button', 'bl-btn sode-chip sode-log__chip', label);
    b.type = 'button';
    b.addEventListener('click', () => {
      press();
      saveFilter();
      sync();
      render();
    });
    return b;
  };
  // Problems is its own dimension: after a separator, outside the All logic.
  const allChip = chip('All', () => {
    filter.kinds = KIND_IDS.slice();
  });
  const kindChips = KINDS.map((g) => ({
    id: g.id,
    b: chip(g.label, () => {
      filter.kinds = pressKind(filter.kinds, g.id);
    }),
  }));
  const problemsChip = chip('Problems only', () => {
    filter.problems = !filter.problems;
  });
  const bar = el('span', 'bl-divider bl-divider--vertical sode-log__sep');
  bar.setAttribute('aria-hidden', 'true');
  const sync = () => {
    const all = allKinds(filter.kinds);
    allChip.setAttribute('aria-pressed', String(all));
    for (const k of kindChips) k.b.setAttribute('aria-pressed', String(!all && filter.kinds.includes(k.id)));
    problemsChip.setAttribute('aria-pressed', String(filter.problems));
  };
  box.replaceChildren(legend, allChip, ...kindChips.map((k) => k.b), bar, problemsChip);
  sync();
  // datetime-local is local time. To counts to the end of what it shows: 14:30 is up to
  // 14:30:59.999.
  const from = $('log-from'),
    to = $('log-to');
  const parse = (input, end) => {
    if (!input.value) return null;
    const t = new Date(input.value).getTime();
    if (Number.isNaN(t)) return undefined;
    return end ? t + (input.value.length <= 16 ? 59999 : 999) : t;
  };
  const applyRange = () => {
    const f = parse(from, false),
      t = parse(to, true);
    const bad = f === undefined || t === undefined || (f != null && t != null && f > t);
    from.classList.toggle('bl-input--invalid', bad);
    to.classList.toggle('bl-input--invalid', bad);
    if (bad) return;
    range.from = f;
    range.to = t;
    $('log-range-clear').hidden = f == null && t == null;
    render();
    fill();
    refreshUptime();
    syncUrl();
  };
  const byHand = (e) => {
    if (e.isTrusted) {
      chipOn = null;
      leaveSlot();
    }
    applyRange();
  };
  from.addEventListener('change', byHand);
  to.addEventListener('change', byHand);
  $('log-range-clear').addEventListener('click', () => {
    chipOn = null;
    leaveSlot();
    from.value = to.value = '';
    applyRange();
  });

  for (const side of ['src', 'dst']) {
    const input = $(`log-${side}`);
    input.value = filter[side];
    input.addEventListener('input', () => {
      const fn = filterFn(input.value);
      input.classList.toggle('bl-input--invalid', !fn);
      if (!fn) return;
      filter[side] = input.value;
      if (side === 'src') srcOk = fn;
      else dstOk = fn;
      saveFilter();
      render();
    });
  }
}

// The Routers chips (pressRouter in logfilter.js), with two or more routers only. The hello gives the routers.
function routerChips() {
  const line = $('log-routers-line');
  const box = $('log-routers');
  const legend = box.querySelector('legend');
  line.hidden = S.routers.length < 2;
  if (line.hidden) return box.replaceChildren(legend);
  const uids = S.routers.map((r) => r.uid);
  const chip = (label, press, on) => {
    const b = el('button', 'bl-btn sode-chip sode-log__chip', label);
    b.type = 'button';
    b.setAttribute('aria-pressed', String(on));
    b.addEventListener('click', () => {
      filter.routers = press();
      saveFilter();
      routerChips();
      render();
    });
    return b;
  };
  const picked = pickedRouters();
  box.replaceChildren(
    legend,
    chip('All', () => [], !picked.length),
    ...S.routers.map((r) => chip(routerName(r), () => pressRouter(picked, r.uid, uids), picked.includes(r.uid))),
  );
}
on('hello', routerChips);

const pager = newPager();
// Kept in step with tbody's rows so new ones go in place instead of redrawing everything.
let shown = [];

function send(req) {
  if (!req) return;
  if (!wsSend({ t: 'log', ...req })) pager.unsent();
  renderMore();
}

function rangeNeedsMore() {
  if (!pager.more || !pager.list.length) return false;
  if (range.from != null) return pager.oldest.t >= range.from - TIME_SLACK;
  if (range.to != null) return pager.oldest.t > range.to - TIME_SLACK;
  return false;
}

const rangeDone = () => range.from != null && pager.list.length > 0 && !rangeNeedsMore();

const fill = () => rangeNeedsMore() && send(pager.back());

// A locked page's asks are refused, and each refusal writes a row; 'unlocked' loads.
const reload = () => {
  if (lockCovers(lockState())) return;
  send(pager.open());
  render();
  refreshUptime();
};
on('unlocked', reload);
on('hello', reload);

on('logPage', (m) => {
  const r = pager.receive(m);
  if (!r) return;
  showCounts(m);
  // Older entries go at the end newest first. In any other order the table is drawn one time when
  // reading back stops, not after every page.
  if (r.newest) render();
  else if (newestFirst()) appendRows(r.fresh.filter(passes));
  // Read on while a range is not covered or the filters leave fewer than a page. Opening or Load
  // older should not look like nothing happened.
  const req = rangeNeedsMore() ? pager.back() : pager.next(pager.list.filter(passes).length);
  if (req) return send(req);
  if (!r.newest && !newestFirst()) render();
  else renderMore();
});

on('logAdd', (m) => {
  if (!pager.started) return;
  showCounts(m);
  const { fresh, dropped } = pager.live(m);
  if (!fresh.length) return;
  const pass = fresh.filter(passes);
  if (newestFirst()) {
    tbody.prepend(...pass.map((e) => row(e, true)));
    shown.unshift(...pass);
  } else {
    for (const e of pass) insertRow(e);
  }
  dropRows(dropped);
  renderMore();
});

function dropRows(es) {
  if (!es.length) return;
  const gone = new Set(es.map(rowKey));
  for (let i = shown.length - 1; i >= 0; i--) {
    if (!gone.has(rowKey(shown[i]))) continue;
    tbody.children[i].remove();
    shown.splice(i, 1);
  }
}

on('logUnsaved', showCounts);

function showCounts(m) {
  const n = m.lost || 0;
  const note = $('log-lost');
  note.hidden = !n;
  note.textContent = n ? `${n} message${n === 1 ? '' : 's'} not saved since restart. See the server log.` : '';
}

const tbody = $('log-rows');

let timeFmt = null;
function fmtStamp(iso) {
  if (!timeFmt) {
    const pref = clockPref();
    const opts = { hour: '2-digit', minute: '2-digit', second: '2-digit', fractionalSecondDigits: 3 };
    if (pref !== 'locale') opts.hourCycle = pref === '12' ? 'h12' : 'h23';
    timeFmt = new Intl.DateTimeFormat([], opts);
  }
  const d = new Date(iso);
  const date = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
  return [el('span', 'sode__date', `${date} `), timeFmt.format(d)];
}

const EVENT_RESULT = {
  up: ['ok', 'Router up'],
  down: ['error', 'Router down'],
  changed: ['warn', 'Router changed'],
  connected: ['ok', 'Connected'],
  disconnected: ['idle', 'Disconnected'],
  sent: ['ok', 'Sent'],
  ok: ['ok', 'Done'],
  refused: ['error', 'Refused'],
  locked: ['warn', 'Locked'],
  error: ['error', 'Failed'],
  lost: ['warn', 'Lost'],
  start: ['ok', 'Started'],
  stop: ['idle', 'Stopped'],
  approved: ['ok', 'Approved'],
  denied: ['warn', 'Denied'],
  timeout: ['warn', 'No one answered'],
  cancelled: ['idle', 'Cancelled'],
};

function outcome(e) {
  if (isEvent(e)) {
    const [tone, text] =
      e.kind === 'server' && e.result === 'start' && e.err ? ['warn', 'Started with a problem'] : EVENT_RESULT[e.result] || ['idle', e.result];
    const s = statusText(tone, linkResult(text, e, S.routers));
    if (e.err) setTip(s, e.err);
    return s;
  }
  const tries = `${e.tries} ${e.tries === 1 ? 'try' : 'tries'}`;
  const [tone, text] = {
    ack: e.tries > 1 ? ['warn', `ACK after ${tries}`] : ['ok', e.ackMs ? `ACK in ${fmtMs(e.ackMs)}` : 'ACK'],
    nak: ['error', `NAK, gave up after ${tries}`],
    noack: ['error', `No ACK after ${tries}`],
    write: ['error', 'Write failed'],
    dropped: ['error', 'Not sent: link dropped'],
    unsent: ['error', 'Not sent'],
  }[e.result] || ['idle', e.result];
  const s = statusText(tone, text);
  if (e.err) setTip(s, e.err);
  return s;
}

const fmtMs = (ms) => (ms < 10 ? ms.toFixed(1) : String(Math.round(ms))) + ' ms';

function levelCell(e) {
  const l = routerData(e.router).levelBy.get(e.level);
  if (l) {
    const slot = levelSlot(l);
    slot.classList.add('sode-log__lvl');
    return slot;
  }
  return e.wire >= 0 ? el('span', 'bl-text-muted', `router level ${e.wire}`) : '';
}

// A router message's ends show its router prefix with two or more routers (B.12).
const side = (n, name, uid) => (n >= 0 ? labelNode(item(n, name || '', uid || '')) : '');

const saveFields = (s) =>
  el(
    'details',
    'sode-log__save',
    el('summary', null, saveSummary(s)),
    el(
      'ul',
      'sode-log__save-fields',
      ...(s.fields || []).map((f) => el('li', null, fieldText(f))),
      ...(s.interruptions || []).map((t) => el('li', null, `Interruption: ${t}`)),
    ),
  );

function row(e, fresh = false) {
  const why = WHY_LABEL[e.why] || e.why || '';
  const tr = el(
    'tr',
    fresh ? 'bl-enter' : null,
    el('td', 'bl-num sode-log__time', ...fmtStamp(e.time)),
    el('td', null, isEvent(e) ? '' : el('span', 'bl-text-muted', `0x${e.cmd.toString(16).toUpperCase().padStart(2, '0')} `), kindLabel(e)),
    el('td', null, levelCell(e)),
    el('td', 'sode-log__name', side(e.dst, e.dstName, e.router)),
    el('td', 'sode-log__name', side(e.src, e.srcName, e.router)),
    el(
      'td',
      'sode-log__why',
      why ? el('span', 'sode-log__why-text', why) : '',
      e.assistant ? aiBadge('sode-log__why-part') : '',
      e.by ? el('span', 'bl-text-muted sode-log__why-part', e.by) : '',
      e.note ? el('span', 'bl-text-muted sode-log__why-part', e.note) : '',
      addrText(e) ? el('span', 'bl-text-muted sode-log__why-part', addrText(e)) : '',
      e.kind === 'server' && e.err ? el('span', 'bl-text-muted sode-log__why-part', e.err) : '',
      e.save ? saveFields(e.save) : '',
    ),
    el('td', null, outcome(e)),
    el('td', 'bl-text-mono bl-text-muted sode-log__hex', e.hex),
  );
  // A problem row: the error strip down its first cell.
  if (problem(e)) {
    tr.classList.add('sode-log__row--problem');
    tr.firstChild.classList.add('sode-role', 'sode-role--error');
  }
  return tr;
}

// ---- sorting (logfilter.js): ties keep newest first. Rows without the column go last in both directions.

const SORT_KEY = 'sode-log-sort';
const SORTS = sortKeys();
let sort = { col: 'time', dir: 'desc' };
{
  const saved = readJSON(SORT_KEY);
  if (SORTS[saved?.col] && ['asc', 'desc'].includes(saved.dir)) sort = saved;
}
const newestFirst = () => newestOf(sort);

function order(x, y) {
  if (newestFirst()) return byNewest(x, y);
  const key = SORTS[sort.col];
  return cmpKeyed(sort, x, key(x), y, key(y));
}

function shownRows() {
  const rows = pager.list.filter(passes);
  return newestFirst() ? rows : sortRows(rows, sort, SORTS);
}

// Rows of a load: they enter, as a live row does.
function appendRows(es) {
  tbody.append(...es.map((e) => row(e, true)));
  shown.push(...es);
}

function insertRow(e) {
  let lo = 0,
    hi = shown.length;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (order(shown[mid], e) <= 0) lo = mid + 1;
    else hi = mid;
  }
  tbody.insertBefore(row(e, true), tbody.children[lo] || null);
  shown.splice(lo, 0, e);
}

function renderSort() {
  for (const th of document.querySelectorAll('th[data-sort]')) {
    th.setAttribute('aria-sort', th.dataset.sort !== sort.col ? 'none' : sort.dir === 'asc' ? 'ascending' : 'descending');
  }
}

function setSort(col) {
  sort = sort.col === col ? { col, dir: sort.dir === 'asc' ? 'desc' : 'asc' } : { col, dir: col === 'time' ? 'desc' : 'asc' };
  writeJSON(SORT_KEY, newestFirst() ? null : sort);
  renderSort();
  render();
}

for (const th of document.querySelectorAll('th[data-sort]')) {
  th.tabIndex = 0;
  th.addEventListener('click', () => setSort(th.dataset.sort));
  th.addEventListener('keydown', (e) => {
    if (e.key !== 'Enter' && e.key !== ' ') return;
    e.preventDefault();
    setSort(th.dataset.sort);
  });
}
renderSort();

function render() {
  shown = shownRows();
  tbody.replaceChildren(...shown.map((e) => row(e)));
  renderMore();
}

function renderMore() {
  const shown = tbody.childElementCount;
  $('log-count').textContent = pager.list.length
    ? `${shown.toLocaleString()} ${shown === 1 ? 'row' : 'rows'} shown, ${pager.total.toLocaleString()} in the log`
    : '';
  const older = $('log-older');
  const busy = pager.loading;
  const filling = busy && rangeNeedsMore();
  older.hidden = !pager.more || rangeDone();
  // Load older asks the server, so it stays off while the Server link is down (the Lost link banner says why).
  older.disabled = busy || S.wsState !== 'up';
  whyTip(older, !busy && S.wsState !== 'up' ? LINK_DOWN : '');
  // The day is the range fill's progress, so this label still changes while it loads.
  older.textContent = filling ? `Loading back to ${fmtDay(pager.oldest.t)}…` : 'Load older';
  loadingLook(older, busy);
  const empty = $('log-empty');
  empty.hidden = shown > 0 || busy;
  empty.textContent = !pager.list.length
    ? pager.more
      ? ''
      : 'Nothing sent yet.'
    : rangeDone() || !pager.more
      ? 'Nothing matches the filters.'
      : 'Nothing loaded matches the filters.';
}

// The server builds both files from the whole log (logdownload.js).
initDownloads((rows) => sortRows(rows.filter(passes), sort, SORTS));

const loadOlder = () => send(pager.older(pager.list.filter(passes).length));
$('log-older').addEventListener('click', loadOlder);
pullToLoad(window, $('log-older').parentElement, { hasMore: () => !$('log-older').hidden && !pager.loading, more: loadOlder }, () => true);

const fmtDay = (t) => {
  const d = new Date(t);
  const p = (n) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`;
};

// The axis is short so it fits the phone: the clock for a day or less, else the month and day too.
const fmtAxis = (span) => (t) => (span <= 86_400_000 ? fmtDay(t).slice(11) : fmtDay(t).slice(5));

// A change of any router's link state asks the uptime again.
let routerWas = null;
on('conn', () => {
  const now = linkList()
    .map((r) => `${r.uid}:${r.state}`)
    .join(' ');
  if (routerWas !== null && now !== routerWas) refreshUptime();
  routerWas = now;
  if (S.wsState !== 'up') pager.close();
  renderMore();
});
// Uptime graph: its chips set the log's time range (From = that long ago, no To) and move with the clock. With no chip
// and no times, the strip picks its window. The first reply picks the longest window that the record fills (fitPreset).
// This happens one time for each page load, so the pressed chip never changes on a refresh. Only the newest reply is
// drawn.

let chipOn = null;
// The window that the strip picked by itself; null until the first reply.
let autoPreset = null;
const autoOn = () => autoPreset || DEFAULT_PRESET;
// The strips ask again this often, so the newest bar keeps up with the clock and with each failed message.
const REFRESH_MS = 30_000;
// Slot mode: a bar was clicked and the log shows only its slot. The strip keeps its window (view)
// so neighbouring bars stay clickable; what was set before (prev) comes back with Back.
let slotMode = null;
let upLast = null;
// The router of each uptime request of the newest refresh, by its id.
const upWant = new Map();
let upId = 0;
const upBars = $('log-uptime-bars');
const upSum = $('log-uptime-sum');
const customTimes = () => range.from != null || range.to != null;
// A narrow strip (the phone) gets fewer, wider bars: at least 8 px each with the gap, so a finger can pick one.
const BAR_MIN_PX = 8;
const maxBars = () => Math.min(MAX_SLOTS, Math.floor(upBars.clientWidth / BAR_MIN_PX)) || MAX_SLOTS;
roveBars(upBars);

// One uptime line for each router: { head, bars, sum, name }, keyed by uptimeLineKeys. The first router's line
// uses #log-uptime-bars. With one router it has no head, and its summary is #log-uptime-sum. With two or more, each
// line has a head with the router's name and its own summary.
const upAxis = () => el('div', 'bl-hint bl-num sode-up__axis', ...['', '', ''].map(() => el('span')));
const firstLine = {
  head: $('log-uptime-first'),
  bars: upBars,
  axis: $('log-uptime-axis'),
  sum: el('span', 'bl-text-strong bl-num sode-log__up-sum'),
  name: 'Router',
};
let upLines = new Map([['', firstLine]]);
function syncUpLines() {
  const list = linkList();
  const many = list.length > 1;
  const keys = uptimeLineKeys(list);
  // After a reorder, the line of the router that is now first goes; the first line takes its key.
  for (const [key, l] of upLines) {
    if (l === firstLine || keys.slice(1).includes(key)) continue;
    l.head.remove();
    l.bars.remove();
    l.axis.remove();
    upLines.delete(key);
  }
  upLines = new Map([[keys[0], firstLine], ...[...upLines].filter(([, l]) => l !== firstLine)]);
  list.forEach((r, i) => {
    let l = upLines.get(keys[i]);
    if (!l) {
      const bars = el('div', 'sode-up__bars');
      bars.setAttribute('role', 'group');
      roveBars(bars);
      l = { head: el('div', 'sode-log__up-router'), bars, axis: upAxis(), sum: el('span', 'bl-text-strong bl-num sode-log__up-sum') };
      l.axis.setAttribute('aria-hidden', 'true');
      $('log-uptime-more').append(l.head, l.bars, l.axis);
      upLines.set(keys[i], l);
    }
    l.bars.dataset.router = r.uid;
    l.name = many ? routerName(r) : 'Router';
    l.head.hidden = !many;
    l.head.replaceChildren(el('span', 'bl-label sode__label', l.name), l.sum);
  });
  upSum.hidden = many;
}

function localStamp(t) {
  const d = new Date(t),
    p = (n) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}T${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`;
}

function initUptime() {
  const box = $('log-uptime-presets');
  const chips = PRESETS.map((p) => {
    const b = el('button', 'bl-btn sode-chip sode-log__chip', p.label);
    b.type = 'button';
    b.addEventListener('click', () => {
      const from = $('log-from');
      from.value = localStamp(Date.now() - p.span);
      $('log-to').value = '';
      leaveSlot();
      chipOn = p.id;
      from.dispatchEvent(new Event('change'));
    });
    return { id: p.id, b };
  });
  box.replaceChildren(...chips.map((c) => c.b));
  // In a bar's view the chip of the strip's range stays pressed.
  syncPresets = () => {
    const prev = slotMode?.prev;
    const on = chipOn || (prev ? prev.chip || (prev.from || prev.to ? null : autoOn()) : customTimes() ? null : autoOn());
    const max = maxBars();
    for (const c of chips) {
      c.b.setAttribute('aria-pressed', String(c.id === on));
      setTip(c.b, `Each bar is ${slotLabel(slotFor(0, PRESETS.find((p) => p.id === c.id).span, max))}`);
    }
  };
  syncPresets();
}
let syncPresets = () => {};

function refreshUptime() {
  barsAt = maxBars();
  if (!customTimes()) chipOn = null;
  syncPresets();
  const now = Date.now();
  const r = slotMode ? slotMode.view : chipOn ? rangeFor(chipOn, null, null, now) : rangeFor(autoOn(), range.from, range.to, now);
  syncUpLines();
  if (!r) {
    for (const l of upLines.values()) {
      l.bars.replaceChildren();
      for (const t of l.axis.children) t.textContent = '';
    }
    upSum.hidden = false;
    upSum.textContent = 'From is after To.';
    return;
  }
  // One request for each router; only the replies of the newest refresh are drawn.
  upWant.clear();
  for (const [key, l] of upLines) {
    const id = ++upId;
    upWant.set(id, key);
    if (!wsSend(uptimeAsk(id, key, r, slotFor(r.from, r.to, maxBars())))) return;
    if (!l.bars.childElementCount) (upSum.hidden ? l.sum : upSum).textContent = 'Loading…';
  }
}

function enterSlot(s) {
  const from = $('log-from'),
    to = $('log-to');
  const prev = slotMode ? slotMode.prev : { from: from.value, to: to.value, chip: chipOn, sort: { ...sort } };
  const view = slotMode ? slotMode.view : upLast;
  slotMode = { from: s.from, to: s.to, view, prev };
  chipOn = null;
  sort = { col: 'time', dir: 'desc' };
  writeJSON(SORT_KEY, null);
  renderSort();
  from.value = localStamp(s.from);
  to.value = localStamp(s.to - 1000); // To counts to the end of the second it shows
  from.dispatchEvent(new Event('change'));
  showSlot();
}

function leaveSlotBack() {
  const { prev } = slotMode;
  slotMode = null;
  chipOn = prev.chip;
  sort = prev.sort;
  writeJSON(SORT_KEY, newestFirst() ? null : sort);
  renderSort();
  $('log-from').value = prev.from;
  $('log-to').value = prev.to;
  $('log-from').dispatchEvent(new Event('change'));
  showSlot();
}

function leaveSlot() {
  if (!slotMode) return;
  slotMode = null;
  showSlot();
}

function showSlot() {
  const note = $('log-slot');
  note.hidden = !slotMode;
  if (!slotMode) return;
  const back = el('button', 'bl-btn', 'Show all bars');
  back.type = 'button';
  back.addEventListener('click', leaveSlotBack);
  note.replaceChildren(el('strong', null, 'One bar'), `${fmtDay(slotMode.from)} to ${fmtDay(slotMode.to)}`, back);
}

on('uptimeResult', (m) => {
  const l = upWant.has(m.id) && upLines.get(upWant.get(m.id));
  if (!l) return;
  const data = { start: m.start, trans: m.trans, counts: m.counts, from: m.from, to: m.to, slot: m.slot, now: m.now };
  // The first reply of the strip's own window picks it. A shorter one is asked for before anything is drawn.
  if (autoPreset == null && l === firstLine && !chipOn && !slotMode && !customTimes()) {
    autoPreset = fitPreset(recordStart(data), data.now);
    if (autoPreset !== DEFAULT_PRESET) return refreshUptime();
    syncPresets();
  }
  const text = fullSummary(data);
  upLast = { from: m.from, to: m.to };
  // A refresh replaces the bars; the focus stays on the bar in the same place.
  const at = [...l.bars.children].indexOf(document.activeElement);
  l.bars.replaceChildren(...uptimeBars(data, { fmt: fmtDay, pick: enterSlot, sel: slotMode?.from }));
  const now = [...l.bars.children];
  const again = now[at];
  if (again && !again.disabled) {
    for (const b of now) b.tabIndex = b === again ? 0 : -1;
    again.focus();
  }
  const label =
    slotMode || chipOn || !customTimes()
      ? slotMode
        ? `${fmtDay(m.from)} to ${fmtDay(m.to)}`
        : PRESETS.find((p) => p.id === (chipOn || autoOn())).label
      : `${fmtDay(m.from)} to ${fmtDay(m.to)}`;
  l.bars.setAttribute('aria-label', `${l.name} uptime, ${label}: ${text}`);
  axisLabels(data, fmtAxis(data.to - data.from)).forEach((t, i) => (l.axis.children[i].textContent = t));
  (upSum.hidden ? l.sum : upSum).textContent = text;
});

setInterval(() => lockCovers(lockState()) || refreshUptime(), REFRESH_MS);
// A resize or a turn of the phone changes how many bars fit, so the strip and the chip tips follow.
let barsAt = 0;
let resizeTimer = 0;
addEventListener('resize', () => {
  clearTimeout(resizeTimer);
  resizeTimer = setTimeout(() => {
    const n = maxBars();
    if (n === barsAt || lockCovers(lockState())) return;
    refreshUptime();
  }, 200);
});

initFilters();
initUptime();
// The address's range or times, set as a chip press or a typed time would set them; then the address shows the view.
if (fromUrl?.range) $('log-uptime-presets').children[PRESETS.findIndex((p) => p.id === fromUrl.range)].click();
else if (fromUrl?.from || fromUrl?.to) {
  $('log-from').value = fromUrl.from;
  $('log-to').value = fromUrl.to;
  $('log-from').dispatchEvent(new Event('change'));
} else syncUrl();
bigScrollAll();
showApprovalCards();
connect();
