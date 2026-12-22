import test from 'node:test';
import assert from 'node:assert/strict';
import {
  slots,
  summary,
  fullSummary,
  shortSummary,
  recordedText,
  recordStart,
  fitPreset,
  axisLabels,
  spanWords,
  drops,
  slotFor,
  slotText,
  rangeFor,
  presetId,
  slotLabel,
  PRESETS,
  MAX_SLOTS,
  uptimeAsk,
  uptimeLineKeys,
} from '../uptime.js';

const MIN = 60_000,
  HOUR = 60 * MIN,
  DAY = 24 * HOUR;
const colors = (d) => slots(d).map((s) => s.color);
// 4 hours in 1-hour slots; `now` is the end.
const base = (over) => ({ start: 'up', trans: [], counts: [], from: 0, to: 4 * HOUR, slot: HOUR, now: 4 * HOUR, ...over });

test('up all the time is green', () => {
  assert.deepEqual(colors(base()), ['ok', 'ok', 'ok', 'ok']);
});

test('down for a whole slot is red, part of one is yellow', () => {
  const d = base({
    trans: [
      { t: HOUR + 30 * MIN, s: 'down' },
      { t: 3 * HOUR, s: 'up' },
    ],
  });
  // 0 ok, 1 half down, 2 down, 3 up
  assert.deepEqual(colors(d), ['ok', 'warn', 'error', 'ok']);
  assert.equal(slots(d)[1].upMs, 30 * MIN);
});

test('failed or slow messages make an up slot yellow', () => {
  const d = base({
    counts: [
      { i: 1, bad: 2, slow: 0 },
      { i: 2, bad: 0, slow: 1 },
    ],
  });
  assert.deepEqual(colors(d), ['ok', 'warn', 'warn', 'ok']);
});

test('nothing recorded yet is grey; the record starting mid-slot counts from there', () => {
  const d = base({ start: '', trans: [{ t: HOUR + 30 * MIN, s: 'up' }] });
  assert.deepEqual(colors(d), ['none', 'ok', 'ok', 'ok']);
  assert.equal(slots(d)[1].knownMs, 30 * MIN);
});

test('time to come is not drawn as down', () => {
  const d = base({ now: 2 * HOUR + 10 * MIN, trans: [{ t: 2 * HOUR + 5 * MIN, s: 'down' }] });
  assert.deepEqual(colors(d), ['ok', 'ok', 'warn', 'future']);
  assert.equal(slots(d)[2].knownMs, 10 * MIN);
});

test('state carries across slots with no change in them', () => {
  const d = base({ start: 'down', trans: [{ t: 3 * HOUR, s: 'up' }] });
  assert.deepEqual(colors(d), ['error', 'error', 'error', 'ok']);
});

test('Sode being off counts as down', () => {
  const d = base({
    trans: [
      { t: HOUR, s: 'off' },
      { t: 3 * HOUR, s: 'down' },
      { t: 3 * HOUR + 1, s: 'up' },
    ],
  });
  assert.deepEqual(colors(d).slice(0, 3), ['ok', 'error', 'error']);
});

test('summary: rounds down, counts drops, and always has text', () => {
  assert.equal(summary(base()), '100% up in the recorded time, no drops');
  const d = base({
    trans: [
      { t: HOUR, s: 'down' },
      { t: HOUR + 36 * 1000, s: 'up' },
    ],
    counts: [{ i: 0, bad: 3, slow: 2 }],
  });
  assert.equal(summary(d), '99.7% up in the recorded time, 1 drop, 3 failed, 2 slow');
  assert.equal(summary(base({ start: '' })), 'No record for this time');
});

test('drops counts up-to-not-up changes only', () => {
  const d = base({
    trans: [
      { t: 1, s: 'down' },
      { t: 2, s: 'off' },
      { t: 3, s: 'up' },
      { t: 4, s: 'down' },
    ],
  });
  assert.equal(drops(d), 2);
});

test('slot length: 24 h is 15 min slots, 7 days 1 h, and rows never pass MAX_SLOTS', () => {
  assert.equal(slotFor(0, DAY), 15 * MIN);
  assert.equal(slotFor(0, 7 * DAY), HOUR);
  for (const days of [0.001, 0.5, 3, 30, 200, 400, 5000]) {
    const slot = slotFor(0, days * DAY);
    assert.ok(Math.ceil((days * DAY) / slot) <= MAX_SLOTS, `${days} days → ${slot}`);
  }
});

test('every preset fits in MAX_SLOTS, and the day and week keep their slots', () => {
  for (const p of PRESETS) assert.ok(Math.ceil(p.span / slotFor(0, p.span)) <= MAX_SLOTS, p.id);
  assert.equal(slotFor(0, HOUR), MIN);
});

test('range: the preset back from now, or the times chosen', () => {
  const now = 100 * DAY;
  assert.deepEqual(rangeFor('7d', null, null, now), { custom: false, from: now - 7 * DAY, to: now });
  assert.deepEqual(rangeFor('nonsense', null, null, now), { custom: false, from: now - DAY, to: now });
  assert.deepEqual(rangeFor('1h', now - 3 * DAY, null, now), { custom: true, from: now - 3 * DAY, to: now });
  assert.deepEqual(rangeFor('1h', null, now - DAY, now), { custom: true, from: now - 8 * DAY, to: now - DAY });
  assert.equal(rangeFor('1h', now, now - DAY, now), null);
  assert.equal(presetId('30d'), '30d');
  assert.equal(presetId(null), '24h');
});

test('slot text says why, with the time', () => {
  const fmt = (t) => `t${t / MIN}`;
  const [ok, warn] = slots(base({ trans: [{ t: HOUR + 30 * MIN, s: 'down' }], counts: [{ i: 1, bad: 1, slow: 0 }] }));
  assert.equal(slotText(ok, fmt), 't0 to t60: router up');
  assert.match(slotText(warn, fmt), /router up 50% of the time, 1 message failed or needed a retry/);
});

test('slot text names what is up: an instance on the panels page', () => {
  const fmt = (t) => `t${t / MIN}`;
  const words = { up: 'online', down: 'offline' };
  const [ok, part] = slots(base({ trans: [{ t: HOUR + 30 * MIN, s: 'down' }] }));
  assert.equal(slotText(ok, fmt, words), 't0 to t60: online');
  assert.match(slotText(part, fmt, words), /: online 50% of the time$/);
  const [down] = slots(base({ start: 'down' }));
  assert.match(slotText(down, fmt, words), /: offline$/);
});

test('slot text says the date once when the slot ends on its start day', () => {
  const day = (t) => (t < HOUR ? '2026-11-27 23:30' : t < 2 * HOUR ? '2026-11-27 23:45' : '2026-11-28 00:15');
  const s = { from: 0, to: HOUR + 1, color: 'none' };
  assert.equal(slotText(s, day), '2026-11-27 23:30 to 23:45: no record');
  assert.equal(slotText({ ...s, to: 2 * HOUR }, day), '2026-11-27 23:30 to 2026-11-28 00:15: no record');
  assert.equal(
    slotText({ ...s, color: 'future' }, (t) => (t ? '21:56' : '21:41')),
    '21:41 to 21:56: not yet',
  );
});

test('a narrow strip gets fewer, longer bars', () => {
  assert.equal(slotFor(0, DAY), 15 * MIN);
  assert.equal(slotFor(0, DAY, 41), HOUR);
  assert.equal(slotFor(0, 30 * DAY, 41), DAY);
  assert.equal(slotFor(0, 365 * DAY, 41), 9 * DAY);
  assert.equal(slotLabel(30 * MIN), '30 min');
});

test('an uptime ask names its router, the first router too', () => {
  const r = { from: 0, to: DAY };
  assert.deepEqual(uptimeAsk(7, 'a0a0a0a0', r, HOUR), { t: 'uptime', id: 7, router: 'a0a0a0a0', from: 0, to: DAY, slot: HOUR });
});

test('every uptime line on /log is keyed by its router UID', () => {
  assert.deepEqual(uptimeLineKeys([{ uid: 'a0a0a0a0' }, { uid: 'b0b0b0b0' }]), ['a0a0a0a0', 'b0b0b0b0']);
  assert.deepEqual(uptimeLineKeys([]), ['']);
});

test('spanWords: whole minutes, hours, and days from 48 hours', () => {
  assert.equal(spanWords(45 * MIN + 59_000), '45 min');
  assert.equal(spanWords(2 * HOUR + 24 * MIN), '2 h 24 min');
  assert.equal(spanWords(DAY), '24 h');
  assert.equal(spanWords(30 * HOUR), '30 h');
  assert.equal(spanWords(7 * DAY), '7 d');
  assert.equal(spanWords(24 * HOUR - MIN), '23 h 59 min');
  assert.equal(spanWords(3 * DAY + 4 * HOUR + 5 * MIN), '3 d 4 h');
  assert.equal(spanWords(0), '0 min');
  assert.equal(spanWords(20_000), 'under 1 min');
});

test('recordedText counts only the time with a record', () => {
  const d = base({ start: '', trans: [{ t: HOUR + 36 * MIN, s: 'up' }] });
  assert.equal(recordedText(d), 'Recorded 2 h 24 min of 4 h');
  assert.equal(fullSummary(d), 'Recorded 2 h 24 min of 4 h. 100% up in the recorded time, no drops');
  assert.equal(fullSummary(base({ start: '' })), 'No record for this time');
  assert.equal(shortSummary(d), 'Recorded 2 h 24 min of 4 h, 100% up, no drops');
  assert.equal(shortSummary(base({ start: '' })), 'No record for this time');
});

test('recordStart: from when a state was known at from, else the first change, else null', () => {
  assert.equal(recordStart(base()), 0);
  assert.equal(recordStart(base({ start: '', trans: [{ t: 5, s: 'up' }] })), 5);
  assert.equal(recordStart(base({ start: '' })), null);
});

test('fitPreset: the longest auto window that the record fills, never past 24 hours', () => {
  const now = 10 * DAY;
  assert.equal(fitPreset(null, now), '24h');
  assert.equal(fitPreset(now - 20 * MIN, now), '1h');
  assert.equal(fitPreset(now - 2 * HOUR - 24 * MIN, now), '1h');
  assert.equal(fitPreset(now - 6 * HOUR, now), '6h');
  assert.equal(fitPreset(now - 23 * HOUR, now), '6h');
  assert.equal(fitPreset(now - 9 * DAY, now), '24h');
});

test('axisLabels: start, middle, and now at the live end, else the end time', () => {
  const fmt = (t) => String(t / HOUR);
  assert.deepEqual(axisLabels(base(), fmt), ['0', '2', 'now']);
  assert.deepEqual(axisLabels(base({ now: 9 * HOUR }), fmt), ['0', '2', '4']);
  assert.deepEqual(axisLabels(base({ now: 4 * HOUR + 30_000 }), fmt), ['0', '2', 'now']);
});
