// The lock screen's pure rules. No DOM, so Node tests them.

import { stepInUsers } from './stepinrules.js';

// maxLen: the configured longest PIN (0 = none given, 12 is the hard limit).
export const padCap = (lens, maxLen = 0) => Math.min(Math.max(...lens, 0), maxLen > 0 ? maxLen : 12);

export function padKey(pin, key, lens, maxLen = 0) {
  if (key === 'clear') return '';
  if (key === 'back') return pin.slice(0, -1);
  if (/^[0-9]$/.test(key) && pin.length < padCap(lens, maxLen)) return pin + key;
  return pin;
}

export const sendable = (pin, lens) => lens.includes(pin.length);

// The pad auto-sends only at the LONGEST length in use. A shorter PIN can be the start of a
// longer one. A pause after four digits must never send the 4-digit PIN of someone whose PIN
// has five. Shorter PINs go with the check key or Enter (sendable).
export function sendDelay(pin, lens) {
  if (!lens.length) return null;
  return pin.length === Math.max(...lens) ? 0 : null;
}

// '' for an address, an ext/found entry, or a removed user. Never returns an address.
export function actorUser(client, names) {
  return client && names?.includes(client) ? client : '';
}

// browserOf: the original user or the address, for a take made while stepped in. The server puts A_BROWSER in the place of
// an address for all but an Administrator (historyaddr.go).
const A_BROWSER = 'a browser';

// An IPv4 or an IPv6 address, as the server gives it in client.
const ADDRESS = /^(\d+\.){3}\d+$|^[\da-f]*:[\da-f]*:[\da-f:.]*(%.+)?$/i;

const isAddr = (s) => s === A_BROWSER || ADDRESS.test(s || '');

// makerOf: the user who made the entry, else Guest for a person who was not signed in, else ''. With no users nobody can
// sign in, so there is no Guest to tell apart.
function makerOf(e, users) {
  const user = actorUser(e.actor?.kind === 'user' ? e.actor.name : e.client, users);
  if (user || !users?.length) return user;
  // A panel page with no user has the key of the panel (a client).
  const guest = e.actor ? e.actor.kind === 'guest' || !!(e.panel && e.actor.kind === 'client') : isAddr(e.client);
  return guest ? 'Guest' : '';
}

export function byText(x, users) {
  const list = x.entries || [x];
  const shared = (f) => {
    const all = new Set(list.map(f));
    return all.size === 1 ? [...all][0] : '';
  };
  const name = shared((e) => makerOf(e, users));
  const of = name ? shared((e) => e.browserOf || '') : '';
  const panel = shared((e) => e.panel || '');
  // A Public panel's page has its address as the instance (panelHeaders in apiauth.go), which is no name to show.
  const instance = panel ? shared((e) => (isAddr(e.instance) ? '' : e.instance || '')) : '';
  const where = panel ? `on panel ${panel}${instance ? `, instance ${instance}` : ''}` : '';
  const step = of && (of === A_BROWSER ? ' (stepped in)' : ` (browser of ${of})`);
  return [name && `by ${name}${step}`, where].filter(Boolean).join(' ');
}

export const idleDue = (lastActive, now, minutes) => minutes > 0 && now - lastActive >= minutes * 60_000;

// s is the lock state ({locked, user}). Anyone signed in gets the server-held Lock, persistent
// users and tab sign-ins included; it never signs them out. A user marked No auto-lock is skipped
// (the server tells only that user, in lockState); the Lock button still works for them.
export const idleLock = (s, lastActive, now, minutes) => !!(!s.locked && s.user && !s.noAutoLock) && idleDue(lastActive, now, minutes);

// The `activity` ping keeps the server's idle clock (internal/app/idle.go) behind this page's. A locked
// or signed-out page sends none: the server would ignore it.
const PING_MS = 30_000;
export const pingDue = (s, lastPing, lastActive, now) => !!(!s.locked && s.user) && lastActive > lastPing && now - lastPing >= PING_MS;

// A held Lock has no user in the browser's state but is not a letter Lock: the pad stays.
export const localIdleLock = (s, letterUp, lastActive, now, minutes) => !s.enforced && !s.locked && !s.user && !letterUp && idleDue(lastActive, now, minutes);

// A Public panel's page skips the page lock's PIN pad (docs/panels-design.md). The server still
// counts it locked, so it sends no names; a held Lock and the idle letter Lock still apply.
export const pinFreeView = (m, pinFree) => (pinFree ? { enforced: false, locked: !!m.held } : { enforced: !!m.enforced, locked: !!m.locked });

export function pageType(pathname) {
  if (/\/log(\.html)?\/?$/.test(pathname)) return 'log';
  // The panels page, the editor and a panel itself share one lock.
  if (/\/panels(\/[^/]*)?$/.test(pathname)) return 'panel';
  return 'main';
}

export function liftFrom(from, to) {
  if (!from || !from.width || !to || !to.width) return { x: 0, y: 0, scale: 1 };
  return {
    x: from.left + from.width / 2 - (to.left + to.width / 2),
    y: from.top + from.height / 2 - (to.top + to.height / 2),
    scale: from.width / to.width,
  };
}

// Not when the page is scrolled or the logo is not fully in view. A flight from or to off screen
// would look broken, so the overlay only fades.
export function shouldFly(rect, scrollY, innerHeight) {
  if (!rect || !rect.width || scrollY > 0) return false;
  return rect.top >= 0 && rect.bottom <= innerHeight;
}

// New objects every call so a run never shares anything with the last. t is liftFrom's result;
// fly false = plain fade. 'out' holds full opacity first so nothing snaps off at the end.
export function brandFrames(dir, fly, t) {
  const at = `translate(${t.x}px, ${t.y}px) scale(${t.scale})`;
  if (!fly) return dir === 'in' ? [{ opacity: 0 }, { opacity: 1 }] : [{ opacity: 1 }, { opacity: 0 }];
  return dir === 'in'
    ? [
        { transform: at, opacity: 1 },
        { transform: 'none', opacity: 1 },
      ]
    : [
        { transform: 'none', opacity: 1, offset: 0 },
        { opacity: 1, offset: 0.55 },
        { transform: at, opacity: 0, offset: 1 },
      ];
}

// The Lock's way out is this many times its way in (lock.css --sode-lock-out).
export const OUT_FACTOR = 1.5;

export const WRONG_MS = 1000;
export const WELCOME_MS = 600;

const cap = (s) => s.charAt(0).toUpperCase() + s.slice(1);

// Plain wrong PIN: "Incorrect" for WRONG_MS, then the dots. A wait ("try again in 30 seconds") is the `note`
// under the field. A long wait in the field would wrap and move the pad. "Too many wrong PINs" stays in
// the field until the next key (ms 0), and so does any other refusal. Always text, never color alone.
export function wrongFeedback(err) {
  const e = String(err || '').trim();
  const m = /^wrong pin(?:[;.]\s*(.*))?$/i.exec(e);
  const many = /^too many wrong pins(?:[;.]\s*(.*))?$/i.exec(e);
  if (many) return { text: 'Too many wrong PINs', ms: 0, note: many[1] ? cap(many[1]) : '' };
  if (!e || m) return { text: 'Incorrect', ms: WRONG_MS, note: m?.[1] ? cap(m[1]) : '' };
  return { text: cap(e), ms: 0, note: '' };
}

export const dots = (pin) => '●'.repeat(pin.length);

// The confirm lockout in ms. Pages without a hello have no cfg, so 500. 10000 is the cap Config.Validate
// enforces (internal/config/config.go); the explicit comparison is also what CodeQL takes as a bound.
export const LOCKOUT_MAX_MS = 10000;
export function lockoutMs(cfg) {
  const ms = cfg?.confirmLockoutMs;
  if (typeof ms !== 'number' || !(ms >= 0)) return 500;
  return ms <= LOCKOUT_MAX_MS ? ms : LOCKOUT_MAX_MS;
}

// Random key never equal to the one before, so the answer cannot be a habit. No i or l (easy to
// confuse), no o.
const CHURN_KEYS = 'abcdefghjkmnpqrstuvwxyz';
export function churnKey(last = '', rnd = Math.random) {
  let key;
  do key = CHURN_KEYS[Math.floor(rnd() * CHURN_KEYS.length)];
  while (key === last);
  return key;
}

// Tab sign-in: users exist, this page has no PIN lock, nobody is signed in. The pad it opens can
// be dismissed.
export const signInOffered = (s) => !s.enforced && !s.user && (s.lens?.length || 0) > 0;

// The server then keeps the user in for this tab only. A page with a lock never asks; its idle
// timer stays in charge.
export const wantsTab = (s) => !s.enforced;

// This tab's own (sessionStorage) wins over the browser's persistent one (localStorage); either
// can be empty.
export const hiToken = (tab, persistent) => tab || persistent || '';

export const tokenHome = (m) => (m.tab ? 'tab' : 'browser');

// Under a held Lock the server knows the holder, so a `user` that names someone else is a wrong try.
export const asksName = (s) => !s.held || !!s.heldNoPin;

// Names are public, so the pad waits only for the picked user's length; len 0 = no PIN.
export const padLens = (s, user) => (user ? [user.len || 0] : s.lens || []);

export const sendsOnPick = (s, user) => asksName(s) && user?.len === 0;

// A user with a PIN acts with their own Role, so role decides who can remove theirs.
export function pinForm(me, role) {
  const has = !me || me.len > 0;
  return { current: has, remove: !!me && has && role === 'standard', save: has ? 'Change PIN' : 'Set PIN' };
}

// The name to ask to set a PIN now, else ''. asked: the user already asked on this page.
export const pinNeededAsk = (s, asked) => (s.user && s.pinNeeded && s.user !== asked ? s.user : '');

export const canSend = (s, pin, user) => sendable(pin, padLens(s, user)) && (!asksName(s) || !!user);

// A pad that auto-sends waits for the name, so a full PIN typed first is not lost as a wrong try.
export const padDelay = (s, pin, user) => (asksName(s) && !user ? null : sendDelay(pin, padLens(s, user)));

export const signInMsg = (s, { pin, id, user }) => ({
  t: 'userSignIn',
  ...(asksName(s) ? { user: user?.name || '' } : {}),
  pin,
  id,
  tab: wantsTab(s),
});

export const signInAsOffered = (s) => !s.enforced && (s.lens?.length || 0) > 0;

// One value {mode, back}. mode is one of MODE. PAGE: a lock from the server can still cover it
// (see viewBody). LOCK: the Lock with nobody signed in. SIGN_IN: a pad by request, dismissable.
// STEP_IN: the same pad sends a stepIn (stepin.js), dismissable, and the page under it stays as it is.
// back: where Cancel / Esc of a sign-in returns to ('page' or 'lock'). Pure; lock.js does the DOM.
export const MODE = Object.freeze({ PAGE: 'page', LOCK: 'lock', SIGN_IN: 'signIn', STEP_IN: 'stepIn' });
export const PAGE_VIEW = Object.freeze({ mode: MODE.PAGE, back: 'page' });

export const padAsked = (v) => v.mode === MODE.SIGN_IN || v.mode === MODE.STEP_IN;

export const viewBody = (v, covered) => (v.mode === MODE.LOCK ? 'letter' : covered || padAsked(v) ? 'pad' : '');

export const lockCovers = (s) => !!s.locked && !!(s.enforced || s.held);

// The Lock of a signed-in session keeps the session (ADR 0001). Until the server's state
// arrives the page already shows the pad.
export const raiseLock = (s) => ({ ...s, locked: true, held: true, user: '', role: '', trusted: false, persistent: false, noAutoLock: false });

export const signedOut = (s) => ({ ...s, locked: !!s.enforced, held: false, user: '', role: '', trusted: false, persistent: false, noAutoLock: false });

// Only the answer to our hi says whether the token was honored. A held Lock is the session
// still alive and waiting for its PIN, so its token stays.
export const tokenStale = (m, user) => !!m.hi && !user && !m.held;

// Nothing with an enforced lock on; wins over a sign-in pad.
export const lockView = (v, enforced) => (enforced ? v : { mode: MODE.LOCK, back: 'page' });

export const lockDismissed = () => PAGE_VIEW;

export const startSignIn = (v, fromLock) =>
  fromLock ? (v.mode === MODE.LOCK ? { mode: MODE.SIGN_IN, back: 'lock' } : v) : v.mode === MODE.PAGE ? { mode: MODE.SIGN_IN, back: 'page' } : v;

// The view stays LOCK so the page stays covered; "Sign in as…" remains when users exist.
export const signOutOffered = (s) => !s.enforced && !!s.user;

export const signInCancelled = (v) => (padAsked(v) ? PAGE_VIEW : v);

// covered: a lock from the server is up (lockCovers). Its pad replaces a Step in.
export const lockArrived = (v, covered) => (covered && (v.mode === MODE.LOCK || v.mode === MODE.STEP_IN) ? PAGE_VIEW : v);

export const startStepIn = (v) => (v.mode === MODE.PAGE ? { mode: MODE.STEP_IN, back: 'page' } : v);

// The Step in pad closes once the step-in is in, or when Step in is no longer offered (stepInOffered). Any other
// lockState, such as one after a Settings save, keeps a half-typed PIN.
export const stepInKept = (v, offered) => (v.mode === MODE.STEP_IN && !offered ? PAGE_VIEW : v);

// A sign-in ends only with an enforced lock or a real unlock. Any other state (someone else saved
// settings, a token catch-up) says nothing about the pad.
export const signInWon = (v, { enforced, unlocked, user }) => (v.mode === MODE.SIGN_IN && (enforced || (unlocked && user)) ? PAGE_VIEW : v);

// heldUser: whose held Lock this tab shows (the server's held state carries no name).
export const chipShown = ({ covered, letter, user, heldUser = '' }) => (letter ? !!user : !covered || !!heldUser);

// The chip's Sign in button: a guest on the page with nothing over it. Its words are the guest state on Home (the kit: status
// always with text). It opens the same pad as Settings > My user > Sign in (bus `login`).
export const chipSignInShown = (s, v, covered) => v.mode === MODE.PAGE && !covered && signInOffered(s);

// The server fills `user` only for a session that is signed in and not locked. So if a held Lock
// ends with no user, a sign out, a removed user or a changed PIN ended it. With a user, it was resumed.
export const heldEnded = (prev, next) => !!prev.held && !next.held && !next.user;

// This tab's own memory of whose Lock is up. It starts from the user the tab had when the Lock
// came. sessionStorage keeps it across reloads, and the tab forgets it when the Lock is gone.
export const heldWho = (kept, prev, next) => (next.held ? prev.user || kept : '');

export const prefillName = (s, last, users) => (asksName(s) && last ? users?.find((u) => u.name.toLowerCase() === last.toLowerCase())?.name || '' : '');

// The pad gets the keys when the box already holds a name.
export const focusName = (s, name) => asksName(s) && !name.trim();

// What the pad does in a view: one entry for Step in, one for every other pad (the Lock's and a sign-in's). lock.js
// reads these and has no mode checks of its own. send: the message kind lock.js sends. go: the word on the last key.
// note: the line under the site name ('' = none). label and offLabel: the overlay's name, online and offline. offline:
// the offline line. users: the names the box lists. prefill: the name the box starts with. pickSends: a pick sends at once (a user with no PIN).
// lapses: the pad can stop being offered while it shows, so a hello or a layout change looks again (stepInKept).
const PADS = Object.freeze({
  signIn: Object.freeze({
    send: 'signIn',
    go: 'Sign in',
    note: '',
    label: 'Locked',
    offLabel: 'Offline, locked',
    offline: 'Offline, locked',
    users: (s, users) => users,
    prefill: prefillName,
    pickSends: sendsOnPick,
    lapses: false,
  }),
  stepIn: Object.freeze({
    send: 'stepIn',
    go: 'Step in',
    note: 'Step in: this tab only',
    label: 'Step in',
    offLabel: 'Step in, offline',
    offline: 'Offline',
    users: (s, users) => stepInUsers(users, s.user),
    prefill: () => '',
    pickSends: () => false,
    lapses: true,
  }),
});
export const padOf = (v) => (v.mode === MODE.STEP_IN ? PADS.stepIn : PADS.signIn);

// The lockState that ends a Step in pad: this tab was not stepped in before it and is now.
export const stepInWon = (v, wasStepped, stepped) => v.mode === MODE.STEP_IN && !wasStepped && stepped;
