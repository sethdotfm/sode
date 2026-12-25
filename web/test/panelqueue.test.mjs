import test from 'node:test';
import assert from 'node:assert/strict';
import {
  createState,
  pressDestination,
  pressSource,
  pressPreset,
  pressUndo,
  startInstant,
  startTake,
  finishTake,
  failTake,
  finishUndo,
  applyTally,
  clear,
} from '../panelmodel.js';
import { sourceState, destinationState, currentSource, errorOf } from '../panelmodel.js';
import { startQueued, expireQueue, QUEUE_MS } from '../panelqueue.js';
import { errorText, presetKey, namesFrom } from '../panelrules.js';

const tally = (rows) => new Map(Object.entries(rows).map(([d, ls]) => [Number(d), new Map(Object.entries(ls).map(([l, s]) => [Number(l), s]))]));
const env = (over = {}) => ({ levels: [1, 2], tally: tally({ 0: { 1: 5, 2: 5 }, 1: { 1: 6, 2: 6 } }), protectedDsts: new Set(), ...over });
const D = (n, levels) => ({ kind: 'destination', n, levels });
const S = (n, levels) => ({ kind: 'source', n, levels });
const T0 = 1000;
const ok = (...routes) => ({ results: routes.map(([src, dst]) => ({ src, dst, result: 'connected' })) });
const bad = (src, dst) => ({ results: [{ src, dst, result: 'failed', error: 'no confirmation' }] });
// An Instant panel on destination 0 with source 2 on its way.
const flying = (e = env(), settings = {}) =>
  startInstant(pressSource(pressDestination(createState({ mode: 'instant', ...settings }), D(0)), S(2), e, T0), e).state;
const goes = (st, e = env(), now = T0 + 100, ready = true) => startQueued(st, e, now, ready);

test('Instant mode: a Source press while a take is out is sent when the take is answered', () => {
  const e = env();
  let st = pressSource(flying(e), S(3), e, T0 + 50);
  assert.equal(startInstant(st, e), null);
  assert.equal(sourceState(st, 3, e), 'pending');
  assert.equal(sourceState(st, 2, e), 'idle');
  st = finishTake(st, ok([2, 0]), T0 + 100);
  const next = goes(st, e);
  assert.deepEqual(next.started.routes, [{ src: 3, dst: 0, levels: [1, 2] }]);
  assert.equal(next.started.state.busy, true);
  const done = finishTake(next.started.state, ok([3, 0]), T0 + 200);
  assert.deepEqual([done.busy, done.staged, goes(done, e, T0 + 200)], [false, [], null]);
});

test('only the newest press for a destination waits, and presses for other destinations wait too', () => {
  const e = env();
  let st = pressSource(pressSource(flying(e), S(3), e, T0), S(4), e, T0);
  st = pressSource(pressDestination(st, D(1)), S(7), e, T0);
  const { routes } = goes(finishTake(st, ok([2, 0]), T0 + 100), e).started;
  assert.deepEqual(
    routes.map((r) => [r.src, r.dst]),
    [
      [4, 0],
      [7, 1],
    ],
  );
});

test('the source from before the take is not taken for the current one: a press on it goes back', () => {
  const e = env(); // destination 0 has source 5 until the tally answers
  let st = pressSource(flying(e), S(5), e, T0);
  assert.equal(sourceState(st, 5, e), 'pending');
  st = applyTally(st, e);
  assert.deepEqual(goes(finishTake(st, ok([2, 0]), T0 + 100), e).started.routes, [{ src: 5, dst: 0, levels: [1, 2] }]);
  // With Fixed destination too.
  const fixed = (n) => startInstant(pressSource(createState({ mode: 'instant', fixedDests: [{ n: 0 }, { n: 1 }] }), S(n), e, T0), e).state;
  st = pressSource(fixed(2), S(5), e, T0);
  assert.deepEqual(
    goes(finishTake(st, ok([2, 0], [2, 1]), T0 + 100), e).started.routes.map((r) => [r.src, r.dst]),
    [
      [5, 0],
      [5, 1],
    ],
  );
});

test('a press on the source that is already on its way ends what waits for that destination', () => {
  const e = env();
  const st = pressSource(pressSource(flying(e), S(3), e, T0), S(2), e, T0);
  assert.equal(goes(finishTake(st, ok([2, 0]), T0 + 100), e), null);
});

test('the same source on other levels is another route, and it goes', () => {
  const e = env();
  const st = pressSource(flying(e), S(2, [1]), e, T0);
  assert.deepEqual(goes(finishTake(st, ok([2, 0]), T0 + 100), e).started.routes, [{ src: 2, dst: 0, levels: [1] }]);
});

test('Clear and a second press on the destination drop what waits', () => {
  const e = env();
  const st = pressSource(flying(e), S(3), e, T0);
  assert.equal(destinationState(st, 0), 'staged');
  assert.equal(goes(finishTake(clear(st), ok([2, 0]), T0 + 100), e), null);
  assert.equal(goes(finishTake(pressDestination(st, D(0)), ok([2, 0]), T0 + 100), e), null);
});

test('nothing waits past a failure, a refusal, no answer, a lost link or a late answer, and the page says so', () => {
  const e = env();
  const st = pressSource(flying(e), S(3), e, T0);
  const names = namesFrom({ sources: [], destinations: [] });
  const dropped = (what, end, over = {}) => {
    const now = over.now ?? T0 + 100;
    const r = startQueued(end, over.env ?? e, now, over.ready ?? true);
    assert.equal(r.started, null, what);
    assert.equal(r.state.queue.length, 0, what);
    assert.match(errorText(errorOf(r.state, now), names), /last press was not sent/i, what);
    return r.state;
  };
  const failed = dropped('a failed route', finishTake(st, bad(2, 0), T0 + 100));
  assert.deepEqual(
    failed.staged.map((x) => x.src),
    [2],
  );
  const refused = dropped('a refusal', failTake(st, 'locked', 'DST 1 is locked', T0 + 100));
  assert.match(errorText(refused.error, names), /^DST 1 is locked\. /);
  dropped('no answer', failTake(st, 'network', 'Sode did not answer. Take not confirmed.', T0 + 100));
  const good = finishTake(st, ok([2, 0]), T0 + 100);
  dropped('a lost link', good, { ready: false });
  dropped('a late answer', good, { now: T0 + QUEUE_MS + 1 });
  dropped('a Protect since the press', good, { env: env({ protectedDsts: new Set([0]) }) });
  dropped('Rights since the press', good, { env: env({ rights: { sources: [{ n: 2 }], dsts: 'all', levels: 'all', presets: 'all' } }) });
});

test('what waits ends while the take is still out when the link goes or the press gets old', () => {
  const e = env();
  const st = pressSource(flying(e), S(3), e, T0);
  assert.equal(expireQueue(st, T0 + 10, true), st);
  for (const out of [expireQueue(st, T0 + 10, false), expireQueue(st, T0 + QUEUE_MS + 1, true)]) {
    assert.deepEqual([out.queue.length, out.busy, out.error.code], [0, true, 'unsent']);
    assert.equal(sourceState(out, 2, e), 'pending');
    assert.equal(goes(finishTake(out, ok([2, 0]), T0 + 9000), e, T0 + 9000), null);
  }
  const idle = createState({ mode: 'instant' });
  assert.equal(expireQueue(idle, T0, false), idle);
});

test('a refused press while a take is out ends only what waits for its destination', () => {
  const e = env();
  let st = pressSource(flying(e), S(3), e, T0);
  st = pressSource(pressDestination(st, D(1)), S(7), e, T0);
  st = pressSource(st, S(8), env({ protectedDsts: new Set([1]) }), T0);
  assert.equal(st.error.code, 'protected');
  assert.deepEqual(
    st.queue.map((x) => x.dst),
    [0],
  );
});

test('a Preset press waits too, and an Undo press while a take is out does nothing', () => {
  const e = env({ presets: new Map([[presetKey('everyone', 'News'), [{ src: 8, dsts: [0, 1] }]]]) });
  let st = pressPreset(flying(e), { kind: 'preset', scope: 'everyone', name: 'News' }, e, T0);
  assert.equal(pressUndo(st, { id: 1, allowed: true, routes: [{ src: 5, dst: 0, levels: [1] }] }, e, T0), st);
  st = finishTake(st, ok([2, 0]), T0 + 100);
  assert.deepEqual(
    goes(st, e).started.routes.map((r) => [r.src, r.dst]),
    [
      [8, 0],
      [8, 1],
    ],
  );
});

test('a press while an undo is out keeps the undo and goes after it', () => {
  const e = env();
  const undo = { id: 9, allowed: true, routes: [{ src: 6, dst: 0, levels: [1, 2] }] };
  const out = startInstant(pressUndo(createState({ mode: 'instant' }), undo, e, T0), e);
  assert.equal(out.undoId, 9);
  const st = pressSource(out.state, S(3), e, T0);
  assert.equal(st.undoId, 9);
  assert.deepEqual(goes(finishUndo(st, ok([6, 0]), T0 + 100), e).started.routes, [{ src: 3, dst: 0, levels: [1, 2] }]);
});

test('Take mode has no queue: a press while a take is out stays staged for the next Take', () => {
  const e = env();
  const st = startTake(pressSource(pressDestination(createState(), D(0)), S(2), e, T0), e).state;
  const next = finishTake(pressSource(st, S(3), e, T0), ok([2, 0]), T0 + 100);
  assert.equal(goes(next, e), null);
  assert.deepEqual(
    next.staged.map((x) => x.src),
    [3],
  );
  assert.equal(currentSource(e, next), 5);
});
