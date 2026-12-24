// The user key of a Session-mode panel. The page trades its signed-in session for a key over
// the socket and sends it as a Bearer header to /api/v1. The server ends the key with the session.
// Held in memory only: a reload asks again and a sign-out drops it. lock.js owns the PIN pad.
import { on, emit, onMsg, wsSend } from './core.js';
import { sessionStep, sessionKeyReq, keyFrom, renewable, withKey, guardFetch, resendable } from './sessionkeyrules.js';
import { limitFetch } from './fetchlimit.js';
import { askRecheck } from './recheck.js';

export { jsonCall } from './sessionkeyrules.js';

let key = '';
let access = null;
let started = false;
let prompted = false; // the PIN pad rises one time per sign-out; a cancel is not re-asked.
let asking = false; // one request at a time: each answer is a new key, and the session holds at most 16.
let seq = 0;
let keyName = '';
let waiting = [];
const watchers = [];
const reads = new Set(); // AbortControllers of the reads on the way, stopped when the key drops (resendable)

export const sessionKey = () => key;
export const onSessionKey = (fn) => watchers.push(fn);
// Names the key this page asks for, before startSession.
export const nameSessionKey = (name) => {
  keyName = name;
};

function setKey(k) {
  if (k === key) return;
  key = k;
  if (k) {
    for (const r of waiting) r(k);
    waiting = [];
  } else for (const c of reads) c.abort();
  for (const fn of watchers) fn(k);
}

function drive() {
  if (ended) return 'ended';
  if (!started || !access) return 'idle';
  const step = sessionStep(access, key);
  if (step === 'sign-in' && !prompted) {
    prompted = true;
    emit('login');
  } else if (step === 'request' && !asking) {
    asking = true;
    wsSend(sessionKeyReq(++seq, keyName));
  }
  return step;
}

// Call after the page knows the panel runs as the signed-in user. The access message often comes while the page still
// opens, so the watchers hear the step here too. Without it, a page shows no note and no Sign in button.
export function startSession() {
  started = true;
  const step = drive();
  if (step !== 'idle') for (const fn of watchers) fn(key, step);
}

// Raises the PIN pad again after a cancel.
export function signInAgain() {
  prompted = false;
  drive();
}

on('access', (a) => {
  access = a;
  if (!a.user || a.locked || ended) setKey('');
  if (a.user) prompted = false;
  const step = drive();
  for (const fn of watchers) fn(key, step);
});

// A refusal reaches the watchers as step 'refused' with Sode's reason, so a page can say why it has no key.
onMsg('sessionKeyResult', (m) => {
  asking = false;
  if (ended) return;
  setKey(keyFrom(m));
  if (!m.ok) for (const fn of watchers) fn('', 'refused', m.err || '');
});
on('wsclose', () => {
  asking = false;
});

const signedOut = () =>
  new Response(JSON.stringify({ error: { code: 'signed_out', message: 'Not signed in. Nothing was sent. Sign in and press again.' } }), {
    status: 401,
    headers: { 'Content-Type': 'application/json' },
  });

async function recheckAsked(res) {
  const code = (
    await res
      .clone()
      .json()
      .catch(() => ({}))
  )?.error?.code;
  return code === 'recheck' && askRecheck('Making a key');
}

const keyReady = () => (key ? Promise.resolve(key) : new Promise((r) => waiting.push(r)));

// Every call shares one Retry-After wait; the page's own stop is `ended` below.
const send = guardFetch(limitFetch(fetch));
let worked = ''; // the last key Sode accepted.
let ended = null; // the final answer, after a fresh key was refused too.

// The first call to see key k refused drops it and asks for a fresh one, while signed in; the rest wait for it.
// Signed out, every call waits for the sign-in instead. Neither waits on the network.
function renew(k) {
  if (key !== k) return;
  setKey('');
  if (!access?.user || access.locked || asking) return;
  asking = true;
  wsSend(sessionKeyReq(++seq, keyName));
}

// send, but a read stops when the key drops and gives null. The caller's own signal still stops it with an AbortError.
async function sendRead(path, init) {
  if (!resendable(init)) return send(path, init);
  const ctl = new AbortController();
  const signal = init.signal ? AbortSignal.any([init.signal, ctl.signal]) : ctl.signal;
  reads.add(ctl);
  try {
    return await send(path, { ...init, signal });
  } catch (e) {
    if (ctl.signal.aborted && !init.signal?.aborted) return null;
    throw e;
  } finally {
    reads.delete(ctl);
  }
}

// fetch with the session key. A refused key is renewed one time. A fresh key that is refused before it ever
// worked ends the page's calls for good. So a page never loops on a key Sode keeps ending.
// init.limitMs: the longest time for one answer (fetchlimit.js); the wait for a sign-in does not count.
// init.noWait: with no key now, answer 401 `signed_out` instead of waiting. A take must not wait for the next sign-in
// and then go out under it: it is possible that the sign-in is someone else's.
export async function sessionFetch(path, init = {}) {
  const { noWait, ...rest } = init;
  init = rest;
  let rechecked = false;
  for (let tries = 0; ; ) {
    if (ended) return ended.clone();
    if (noWait && !key) return signedOut();
    const k = await keyReady();
    if (ended) return ended.clone();
    const res = await sendRead(path, withKey(init, k));
    if (!res) continue; // the key dropped on the way: wait for the next one and send again
    if (res.status !== 401) {
      if (res.ok) worked = k;
      // A panel key or setup link outlives the session, so Sode asks a PIN recheck first (lastingKeyFail).
      if (res.status === 403 && !rechecked && (await recheckAsked(res))) {
        rechecked = true;
        continue;
      }
      return res;
    }
    const code = (
      await res
        .clone()
        .json()
        .catch(() => ({}))
    )?.error?.code;
    if (!renewable(res.status, code)) return res;
    if (tries > 0 && (worked !== k || tries > 2)) {
      ended = res.clone();
      key = ''; // watchers clear their note for any key, so none is allowed to reach them now
      for (const fn of watchers) fn('', 'ended');
      return res;
    }
    renew(k);
    tries++;
  }
}
