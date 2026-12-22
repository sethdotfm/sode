// Uptime graph (/log, and each instance on /panels): turns the server's link record (state at range start, changes, per-slot bad counts) into colored slots. Pure, no imports.

const MIN = 60_000,
  HOUR = 60 * MIN,
  DAY = 24 * HOUR;
const SLOTS = [MIN, 5 * MIN, 15 * MIN, 30 * MIN, HOUR, 3 * HOUR, 6 * HOUR, 12 * HOUR, DAY, 7 * DAY];
// The most slots a row has: 24h is 96 × 15 min, 7 days 168 × 1 h.
export const MAX_SLOTS = 200;
export const PRESETS = [
  { id: '1h', label: '1 hour', span: HOUR },
  { id: '6h', label: '6 hours', span: 6 * HOUR },
  { id: '24h', label: '24 hours', span: DAY },
  { id: '7d', label: '7 days', span: 7 * DAY },
  { id: '30d', label: '30 days', span: 30 * DAY },
];
export const DEFAULT_PRESET = '24h';
export const presetId = (id) => (PRESETS.some((p) => p.id === id) ? id : DEFAULT_PRESET);

export function slotLabel(ms) {
  const [n, unit] = ms % HOUR === 0 ? [ms / HOUR, 'hour'] : ms % MIN === 0 ? [ms / MIN, 'min'] : [ms / 1000, 'sec'];
  return `${n} ${unit}${unit === 'hour' && n !== 1 ? 's' : ''}`;
}

// max is the most bars the strip has room for (fewer on a narrow strip).
export function slotFor(from, to, max = MAX_SLOTS) {
  const span = Math.max(to - from, MIN);
  return SLOTS.find((s) => span / s <= max) || Math.ceil(span / max / DAY) * DAY;
}

// Slot colors are statuses: ok, warn, error; none is no record, future is time not come yet.
// data: { start, trans: [{t, s}], counts: [{i, bad, slow}], from, to, slot, now }
export function slots(data) {
  const { trans = [], counts = [], from, to, slot, now } = data;
  const n = Math.max(0, Math.ceil((to - from) / slot));
  const byIndex = new Map(counts.map((c) => [c.i, c]));
  const out = [];
  let k = 0; // next transition to apply
  let state = data.start || '';
  for (let i = 0; i < n; i++) {
    const a = from + i * slot;
    const b = Math.min(a + slot, to);
    const end = Math.min(b, now);
    const c = byIndex.get(i) || { bad: 0, slow: 0 };
    const s = { from: a, to: b, upMs: 0, knownMs: 0, bad: c.bad, slow: c.slow, color: 'future' };
    if (end > a) {
      while (k < trans.length && trans[k].t <= a) state = trans[k++].s;
      let at = a,
        cur = state,
        j = k;
      const span = (until) => {
        if (cur) s.knownMs += until - at;
        if (cur === 'up') s.upMs += until - at;
        at = until;
      };
      for (; j < trans.length && trans[j].t < end; j++) {
        span(trans[j].t);
        cur = trans[j].s;
      }
      span(end);
      s.color = !s.knownMs ? 'none' : !s.upMs ? 'error' : s.upMs < s.knownMs || s.bad || s.slow ? 'warn' : 'ok';
    }
    out.push(s);
  }
  return out;
}

export function drops(data) {
  let prev = data.start || '';
  let n = 0;
  for (const t of data.trans || []) {
    if (prev === 'up' && t.s !== 'up') n++;
    prev = t.s;
  }
  return n;
}

// Counts recorded time only (the bar shows unrecorded time too). Rounds down, so it only reads 100% when nothing was down.
export function summary(data) {
  const ss = slots(data);
  const known = ss.reduce((t, s) => t + s.knownMs, 0);
  if (!known) return 'No record for this time';
  const up = ss.reduce((t, s) => t + s.upMs, 0);
  const pct = up === known ? '100' : (Math.floor((up / known) * 1000) / 10).toFixed(1);
  const d = drops(data),
    bad = ss.reduce((t, s) => t + s.bad, 0),
    slow = ss.reduce((t, s) => t + s.slow, 0);
  const parts = [`${pct}% up in the recorded time`, d ? `${d} ${d === 1 ? 'drop' : 'drops'}` : 'no drops'];
  if (bad) parts.push(`${bad} failed`);
  if (slow) parts.push(`${slow} slow`);
  return parts.join(', ');
}

// Time in whole minutes as the uptime strip shows it: "45 min", "2 h 24 min", "24 h", "3 d 4 h". Days start at 48 hours,
// so the 24-hour window reads in hours as its chip does.
export function spanWords(ms) {
  const m = Math.floor(ms / MIN);
  const d = m >= 2880 ? Math.floor(m / 1440) : 0,
    h = Math.floor((m - d * 1440) / 60),
    mm = m % 60;
  if (d) return h ? `${d} d ${h} h` : `${d} d`;
  if (h) return mm ? `${h} h ${mm} min` : `${h} h`;
  return ms > 0 && !mm ? 'under 1 min' : `${mm} min`;
}

// How much of the strip's time has a record, beside the bars: "Recorded 2 h 24 min of 24 h".
export function recordedText(data) {
  const known = slots(data).reduce((t, s) => t + s.knownMs, 0);
  return `Recorded ${spanWords(known)} of ${spanWords(data.to - data.from)}`;
}

// The bar's summary in one line: the recorded time, then summary(). The strip's aria-label says the same.
export const fullSummary = (data) => {
  const text = summary(data);
  return text === 'No record for this time' ? text : `${recordedText(data)}. ${text}`;
};

// The same in one short line, for a box with many strips: "Recorded 2 h 24 min of 24 h, 99.8% up, 1 drop".
export function shortSummary(data) {
  const text = summary(data);
  if (text === 'No record for this time') return text;
  return `${recordedText(data)}, ${text.replace(' in the recorded time', '')}`;
}

// When the record of a reply starts: its from when a state was known at from, else the first change. null: no record.
export function recordStart(data) {
  if (data.start) return data.from;
  return data.trans?.length ? data.trans[0].t : null;
}

// The windows that the strip picks by itself, shortest first. Longer ones are only by hand: a 7-day default would make
// each bar an hour wide and hide a short drop.
const AUTO = ['1h', '6h', '24h'];

// The longest window that the record fills, so no-record purple does not fill most of the strip. A record shorter than
// the shortest window gets the shortest; no record at all gets the default.
export function fitPreset(start, now) {
  if (start == null) return DEFAULT_PRESET;
  const have = now - start;
  const fits = AUTO.filter((id) => PRESETS.find((p) => p.id === id).span <= have);
  return fits.at(-1) || AUTO[0];
}

// The time axis under a strip: its start, its middle and its end. The end is "now" when the strip runs to now. The page
// asks up to its own clock and the server answers a little later with its own, so a minute counts as now.
export function axisLabels(data, fmt) {
  const mid = data.from + (data.to - data.from) / 2;
  return [fmt(data.from), fmt(mid), data.now - data.to < MIN ? 'now' : fmt(data.to)];
}

// words name the thing that is up: the router on /log, an instance on /panels.
const ROUTER_WORDS = { up: 'router up', down: 'router down' };

export function slotText(s, fmt, words = ROUTER_WORDS) {
  // The end drops its date when it is the start's ("2026-11-27 21:56 to 22:11").
  const a = fmt(s.from),
    b = fmt(s.to);
  const when = `${a} to ${a.length > 11 && a.slice(0, 11) === b.slice(0, 11) ? b.slice(11) : b}`;
  if (s.color === 'future') return `${when}: not yet`;
  if (s.color === 'none') return `${when}: no record`;
  const pct = Math.floor((s.upMs / s.knownMs) * 1000) / 10;
  const bits = [s.upMs === s.knownMs ? words.up : s.upMs ? `${words.up} ${pct}% of the time` : words.down];
  if (s.bad) bits.push(`${s.bad} ${s.bad === 1 ? 'message' : 'messages'} failed or needed a retry`);
  if (s.slow) bits.push(`${s.slow} slow ${s.slow === 1 ? 'ACK' : 'ACKs'}`);
  return `${when}: ${bits.join(', ')}`;
}

// From alone runs to now; To alone starts a week before; else the preset back from now. null if From is after To.
export function rangeFor(preset, rangeFrom, rangeTo, now) {
  if (rangeFrom == null && rangeTo == null) return { custom: false, from: now - PRESETS.find((p) => p.id === presetId(preset)).span, to: now };
  const to = rangeTo ?? now;
  const from = rangeFrom ?? to - 7 * DAY;
  return from < to ? { custom: true, from, to } : null;
}

// One uptime ask for one router. It always names the router UID, the first router's too: with two or more routers
// the server refuses an ask with no router.
export const uptimeAsk = (id, uid, r, slot) => ({ t: 'uptime', id, router: uid, from: r.from, to: r.to, slot });

// The key of each uptime line on /log is the router UID that its ask sends, in router order. Before the hello names
// the routers, the one line of the page has the key ''.
export const uptimeLineKeys = (list) => (list.length ? list.map((r) => r.uid) : ['']);
