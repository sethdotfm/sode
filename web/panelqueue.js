// Instant mode: the presses made while a take is out (panelmodel.js pressQueued keeps them in st.queue). They go after a
// good answer, each route as it was pressed. After anything else they end, and the status line says that the last
// press was not sent. A route must never go out at a time when the person no longer waits for it. Pure.
import { start, valid, outsideRights } from './panelmodel.js';

// A queued press older than this is not sent.
export const QUEUE_MS = 5000;

const drop = (st, now) => ({
  ...st,
  queue: [],
  queuedAt: 0,
  error: { ...(st.answerFailed && st.error ? st.error : { code: 'unsent' }), unsent: true, at: now },
});

// While the take is still out: a lost link or an old press ends the queue. ready is the page's word that Sode answers.
export const expireQueue = (st, now, ready) => (st.queue.length && (!ready || now - st.queuedAt > QUEUE_MS) ? drop(st, now) : st);

// After the take's answer (st is finishTake's, finishUndo's or failTake's). null: nothing waits. started is what to
// send, or null when the queue ended.
export function startQueued(st, env, now, ready) {
  if (!st.queue.length) return null;
  const good = !st.answerFailed && ready && now - st.queuedAt <= QUEUE_MS && st.queue.every((x) => valid(st, env, x) && !outsideRights(env, x.src, x.dst));
  if (!good) return { state: drop(st, now), started: null };
  const state = { ...st, staged: st.queue, queue: [], queuedAt: 0, undoId: null };
  const started = start(state);
  // A refusal of a press made in the meantime stays on the status line for its time.
  return { state, started: { ...started, state: { ...started.state, error: st.error } } };
}
