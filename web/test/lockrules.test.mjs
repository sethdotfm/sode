import test from 'node:test';
import assert from 'node:assert/strict';
import {
  padKey,
  padCap,
  sendDelay,
  sendable,
  idleDue,
  idleLock,
  pingDue,
  pageType,
  liftFrom,
  shouldFly,
  brandFrames,
  dots,
  actorUser,
  byText,
  wrongFeedback,
  WRONG_MS,
  churnKey,
  localIdleLock,
  pinFreeView,
  signInOffered,
  signInAsOffered,
  signOutOffered,
  MODE,
  PAGE_VIEW,
  viewBody,
  lockView,
  lockCovers,
  raiseLock,
  signedOut,
  tokenStale,
  lockDismissed,
  startSignIn,
  signInCancelled,
  lockArrived,
  startStepIn,
  stepInKept,
  padAsked,
  signInWon,
  chipShown,
  chipSignInShown,
  heldEnded,
  heldWho,
  wantsTab,
  hiToken,
  tokenHome,
  padOf,
  stepInWon,
} from '../lockrules.js';

test('padKey adds digits, deletes and clears, capped at the longest PIN', () => {
  assert.equal(padKey('', '1', [4]), '1');
  assert.equal(padKey('12', '3', [4]), '123');
  assert.equal(padKey('123', 'back', [4]), '12');
  assert.equal(padKey('', 'back', [4]), '');
  assert.equal(padKey('123', 'clear', [4]), '');
  assert.equal(padKey('1', 'x', [4]), '1');
  assert.equal(padKey('1', 'Enter', [4]), '1');
  assert.equal(padKey('1234', '5', [4]), '1234');
  assert.equal(padKey('1234', '5', [4, 6]), '12345');
  assert.equal(padKey('123456', '7', [4, 6]), '123456');
});

test('the pad also stops at the configured maxPinLen', () => {
  assert.equal(padCap([4, 10], 8), 8);
  assert.equal(padCap([4, 6], 8), 6);
  assert.equal(padCap([4], 0), 4);
  assert.equal(padKey('12345678', '9', [4, 10], 8), '12345678');
  assert.equal(padKey('1234567', '8', [4, 10], 8), '12345678');
});

test('sendDelay: only the longest length submits by itself', () => {
  assert.equal(sendDelay('123', [4]), null);
  assert.equal(sendDelay('1234', [4]), 0);
  assert.equal(sendDelay('12345', [4]), null);
  assert.equal(sendDelay('1234', [4, 6]), null); // a pause after four never sends
  assert.equal(sendDelay('123456', [4, 6]), 0);
  assert.equal(sendDelay('12345', [4, 6]), null);
  assert.equal(sendDelay('1234', []), null);
});

test('1234 and 12345: the five-digit user can always log in, the four-digit one uses the check key', () => {
  const lens = [4, 5];
  let pin = '';
  for (const k of '1234') pin = padKey(pin, k, lens);
  assert.equal(sendDelay(pin, lens), null);
  assert.equal(sendable(pin, lens), true);
  pin = padKey(pin, '5', lens);
  assert.equal(pin, '12345');
  assert.equal(sendDelay(pin, lens), 0);
});

test('sendable: only lengths some user has', () => {
  assert.equal(sendable('123', [4, 6]), false);
  assert.equal(sendable('1234', [4, 6]), true);
  assert.equal(sendable('12345', [4, 6]), false);
  assert.equal(sendable('', [4]), false);
});

test('idleDue', () => {
  assert.equal(idleDue(0, 10 * 60_000, 0), false);
  assert.equal(idleDue(0, 4 * 60_000 + 59_999, 5), false);
  assert.equal(idleDue(0, 5 * 60_000, 5), true);
  assert.equal(idleDue(1000, 5 * 60_000, 5), false);
});

test('pingDue: only signed in, not locked, active since the last ping, and 30 s apart', () => {
  const s = { locked: false, user: 'Ana' };
  assert.equal(pingDue(s, 0, 31_000, 31_000), true);
  assert.equal(pingDue(s, 0, 29_000, 29_000), false);
  assert.equal(pingDue(s, 10_000, 5_000, 60_000), false); // nothing since the last ping
  assert.equal(pingDue(s, 10_000, 20_000, 60_000), true);
  assert.equal(pingDue({ locked: true, user: '' }, 0, 40_000, 40_000), false);
  assert.equal(pingDue({ locked: false, user: '' }, 0, 40_000, 40_000), false);
});

test('idleLock: every signed-in user locks when idle, persistent ones and tab sign-ins included', () => {
  const t = 5 * 60_000;
  const user = { enforced: true, locked: false, user: 'Ana', persistent: false };
  assert.equal(idleLock(user, 0, t, 5), true);
  assert.equal(idleLock({ ...user, persistent: true }, 0, t, 5), true);
  assert.equal(idleLock({ ...user, locked: true }, 0, t, 5), false);
  assert.equal(idleLock({ ...user, enforced: false }, 0, t, 5), true);
  assert.equal(idleLock({ enforced: true, locked: false, user: '' }, 0, t, 5), false);
  assert.equal(idleLock(user, 0, t, 0), false);
  assert.equal(idleLock(user, 1000, t, 5), false);
});

test('idleLock: a user marked No auto-lock is skipped, and raising the Lock or signing out forgets the flag', () => {
  const t = 5 * 60_000;
  const user = { enforced: true, locked: false, user: 'Ana', noAutoLock: true };
  assert.equal(idleLock(user, 0, t, 5), false);
  assert.equal(idleLock({ ...user, noAutoLock: false }, 0, t, 5), true);
  assert.equal(raiseLock(user).noAutoLock, false);
  assert.equal(signedOut(user).noAutoLock, false);
});

test('pageType', () => {
  assert.equal(pageType('/'), 'main');
  assert.equal(pageType('/sode/'), 'main');
  assert.equal(pageType('/log'), 'log');
  assert.equal(pageType('/sode/log'), 'log');
  assert.equal(pageType('/log.html'), 'log');
  for (const p of ['/panels', '/panels/', '/panels/editor', '/panels/p-1a2b', '/sode/panels/editor', '/sode/panels']) {
    assert.equal(pageType(p), 'panel', p);
  }
  assert.equal(pageType('/panelsx'), 'main');
  assert.equal(pageType('/catalog'), 'main');
});

test('liftFrom moves the centred logo back over the page logo', () => {
  const from = { left: 10, top: 20, width: 100, height: 40 };
  const to = { left: 300, top: 400, width: 400, height: 160 };
  const t = liftFrom(from, to);
  assert.equal(t.scale, 0.25);
  assert.equal(t.x, 60 - 500);
  assert.equal(t.y, 40 - 480);
  assert.deepEqual(liftFrom(null, to), { x: 0, y: 0, scale: 1 });
  assert.deepEqual(liftFrom({ left: 0, top: 0, width: 0, height: 0 }, to), { x: 0, y: 0, scale: 1 });
});

test('shouldFly: only an unscrolled page with the whole logo in view', () => {
  const r = { top: 40, bottom: 80, width: 100 };
  assert.equal(shouldFly(r, 0, 800), true);
  assert.equal(shouldFly(r, 1, 800), false);
  assert.equal(shouldFly({ ...r, top: -1 }, 0, 800), false);
  assert.equal(shouldFly({ ...r, bottom: 801 }, 0, 800), false);
  assert.equal(shouldFly({ ...r, bottom: 800 }, 0, 800), true);
  assert.equal(shouldFly(null, 0, 800), false);
  assert.equal(shouldFly({ top: 0, bottom: 0, width: 0 }, 0, 800), false);
});

test('brandFrames: fresh frames every run, a fade when not flying, a slow tail out', () => {
  const t = { x: -10, y: -20, scale: 0.5 };
  const a = brandFrames('in', true, t),
    b = brandFrames('in', true, t);
  assert.notEqual(a, b);
  assert.notEqual(a[0], b[0]);
  assert.deepEqual(a, b);
  assert.equal(a[0].transform, 'translate(-10px, -20px) scale(0.5)');
  assert.equal(a[1].transform, 'none');
  assert.deepEqual(brandFrames('in', false, t), [{ opacity: 0 }, { opacity: 1 }]);
  assert.deepEqual(brandFrames('out', false, t), [{ opacity: 1 }, { opacity: 0 }]);
  const out = brandFrames('out', true, t);
  assert.equal(out.at(-1).opacity, 0);
  assert.equal(out.at(-1).offset, 1);
  assert.ok(out.some((f) => f.offset > 0 && f.offset < 1 && f.opacity === 1));
});

test('actorUser names configured users only, never an address', () => {
  const users = ['Ana', 'Bo'];
  assert.equal(actorUser('Ana', users), 'Ana');
  assert.equal(actorUser('10.0.0.1', users), '');
  assert.equal(actorUser('', users), '');
  assert.equal(actorUser(undefined, users), '');
  assert.equal(actorUser('Ana', []), '');
  assert.equal(actorUser('Ana', undefined), '');
});

test('dots', () => {
  assert.equal(dots(''), '');
  assert.equal(dots('123').length, 3);
});

test('wrongFeedback: Incorrect for a plain wrong PIN, server waits kept as text', () => {
  assert.deepEqual(wrongFeedback('wrong PIN'), { text: 'Incorrect', ms: WRONG_MS, note: '' });
  assert.deepEqual(wrongFeedback(''), { text: 'Incorrect', ms: WRONG_MS, note: '' });
  assert.deepEqual(wrongFeedback('wrong PIN; try again in 30 seconds'), { text: 'Incorrect', ms: WRONG_MS, note: 'Try again in 30 seconds' });
  const w = wrongFeedback('too many wrong PINs; try again in 25 seconds');
  assert.equal(w.text, 'Too many wrong PINs');
  assert.equal(w.note, 'Try again in 25 seconds');
  assert.equal(w.ms, 0);
  assert.equal(wrongFeedback('another PIN is being checked; try again').ms, 0);
});

test('churnKey: a letter, never the one before, never one that is easy to confuse', () => {
  let last = '';
  const seen = new Set();
  for (let i = 0; i < 2000; i++) {
    const k = churnKey(last);
    assert.match(k, /^[a-z]$/);
    assert.notEqual(k, last);
    assert.ok(!'ilo'.includes(k), k);
    seen.add(k);
    last = k;
  }
  assert.equal(seen.size, 23);
  // A roll that gives the last key again still moves on.
  const rolls = [0, 0, 0.5];
  assert.notEqual(
    churnKey('a', () => rolls.shift()),
    'a',
  );
});

test('localIdleLock: idle past the auto-lock minutes, only where no PIN lock is on and not already locked', () => {
  const idle = 5 * 60_000;
  assert.equal(localIdleLock({ enforced: false }, false, 0, idle, 5), true);
  assert.equal(localIdleLock({ enforced: false }, false, 0, idle - 1, 5), false);
  assert.equal(localIdleLock({ enforced: false }, false, 0, idle, 0), false);
  assert.equal(localIdleLock({ enforced: false }, true, 0, idle, 5), false);
  assert.equal(localIdleLock({ enforced: true }, false, 0, idle, 5), false);
  assert.equal(localIdleLock({ enforced: false, locked: true, held: true, user: '' }, false, 0, idle, 5), false); // a held Lock is not a letter Lock
});

test('pinFreeView: a Public panel skips the PIN pad but keeps the held Lock and the idle letter Lock', () => {
  const idle = 5 * 60_000;
  const locked = { enforced: true, locked: true, held: false, user: '' };
  assert.deepEqual(pinFreeView(locked, false), { enforced: true, locked: true });
  const free = { ...locked, ...pinFreeView(locked, true) };
  assert.equal(lockCovers(free), false);
  assert.equal(localIdleLock(free, false, 0, idle, 5), true);
  const held = { enforced: true, locked: true, held: true, user: '' };
  assert.equal(lockCovers({ ...held, ...pinFreeView(held, true) }), true);
  const signedIn = { enforced: true, locked: false, held: false, user: 'Ana' };
  assert.deepEqual(pinFreeView(signedIn, true), { enforced: false, locked: false });
});

test('tab signedIn: offered only with users, no lock and nobody in', () => {
  assert.equal(signInOffered({ enforced: false, user: '', lens: [4] }), true);
  assert.equal(signInOffered({ enforced: false, user: '', lens: [] }), false);
  assert.equal(signInOffered({ enforced: true, user: '', lens: [4] }), false);
  assert.equal(signInOffered({ enforced: false, user: 'Ana', lens: [4] }), false);
  assert.equal(signInOffered({ enforced: false, user: '' }), false);
});

test('tab signedIn: tokens', () => {
  assert.equal(wantsTab({ enforced: false }), true);
  assert.equal(wantsTab({ enforced: true }), false);
  assert.equal(hiToken('t', 'p'), 't');
  assert.equal(hiToken('', 'p'), 'p');
  assert.equal(hiToken(null, null), '');
  assert.equal(tokenHome({ tab: true }), 'tab');
  assert.equal(tokenHome({}), 'browser');
});

test('Lock: Sign in as is offered with users and no lock, signed in or not', () => {
  assert.equal(signInAsOffered({ enforced: false, user: '', lens: [4] }), true);
  assert.equal(signInAsOffered({ enforced: false, user: 'Ana', lens: [4] }), true);
  assert.equal(signInAsOffered({ enforced: false, user: '', lens: [] }), false);
  assert.equal(signInAsOffered({ enforced: true, user: '', lens: [4] }), false);
  assert.equal(signInAsOffered({ enforced: false }), false);
});

test('lock view: which body shows', () => {
  assert.equal(viewBody({ mode: 'lock', back: 'page' }, false), 'letter');
  assert.equal(viewBody({ mode: 'signIn', back: 'lock' }, false), 'pad');
  assert.equal(viewBody(PAGE_VIEW, true), 'pad');
  assert.equal(viewBody(PAGE_VIEW, false), '');
});

test('lock view: transitions', () => {
  const lock = lockView(PAGE_VIEW, false);
  assert.deepEqual(lock, { mode: 'lock', back: 'page' });
  assert.equal(lockView(PAGE_VIEW, true), PAGE_VIEW);
  assert.equal(lockDismissed(lock), PAGE_VIEW);
  assert.deepEqual(startSignIn(PAGE_VIEW, false), { mode: 'signIn', back: 'page' });
  assert.equal(startSignIn(lock, false), lock); // the Settings button never shows over the Lock
  assert.deepEqual(startSignIn(lock, true), { mode: 'signIn', back: 'lock' });
  assert.equal(startSignIn(PAGE_VIEW, true), PAGE_VIEW);
  const fromLock = startSignIn(lock, true);
  assert.equal(fromLock.back, 'lock'); // the caller reads this before cancelling
  assert.equal(signInCancelled(fromLock), PAGE_VIEW);
  assert.equal(signInCancelled(lock), lock);
  assert.deepEqual(lockView(fromLock, false), { mode: 'lock', back: 'page' }); // idle lock wins over a pad
  assert.equal(lockArrived(lock, true), PAGE_VIEW);
  assert.equal(lockArrived(lock, false), lock);
  assert.equal(lockArrived(fromLock, true), fromLock);
});

test('lock view: Step in uses the pad, Cancel and a Lock end it, other states keep it', () => {
  const step = startStepIn(PAGE_VIEW);
  assert.deepEqual(step, { mode: MODE.STEP_IN, back: 'page' });
  assert.equal(viewBody(step, false), 'pad');
  assert.equal(padAsked(step), true);
  assert.equal(padAsked(PAGE_VIEW), false);
  const lock = lockView(PAGE_VIEW, false);
  assert.equal(startStepIn(lock), lock);
  assert.equal(signInCancelled(step), PAGE_VIEW);
  assert.equal(lockArrived(step, true), PAGE_VIEW);
  assert.equal(lockArrived(step, false), step);
  assert.equal(signInWon(step, { enforced: false, unlocked: true, user: 'Bo' }), step); // only stepInKept closes it
  assert.equal(stepInKept(step, true), step); // a Settings save's lockState keeps a half-typed PIN
  assert.equal(stepInKept(step, false), PAGE_VIEW); // stepped in, phone layout or nobody left
  assert.equal(stepInKept(lock, false), lock);
});

test('lock view: a signedIn ends only with a real unlock or an enforced lock', () => {
  const signedIn = { mode: 'signIn', back: 'lock' };
  assert.equal(signInWon(signedIn, { enforced: false, unlocked: false, user: 'Ana' }), signedIn); // someone else's state
  assert.equal(signInWon(signedIn, { enforced: false, unlocked: true, user: '' }), signedIn);
  assert.equal(signInWon(signedIn, { enforced: false, unlocked: true, user: 'Ana' }), PAGE_VIEW);
  assert.equal(signInWon(signedIn, { enforced: true, unlocked: false, user: '' }), PAGE_VIEW);
  assert.equal(signInWon(PAGE_VIEW, { enforced: false, unlocked: true, user: 'Ana' }), PAGE_VIEW);
});

test('pad: Step in lists other users with a PIN, sends a stepIn and prefills nothing', () => {
  const step = startStepIn(PAGE_VIEW);
  const users = [
    { name: 'Ana', len: 4 },
    { name: 'Bo', len: 4 },
    { name: 'Cy', len: 0 },
  ];
  const s = { user: 'Ana', lens: [4, 0] };
  const p = padOf(step);
  assert.equal(p.send, 'stepIn');
  assert.equal(p.go, 'Step in');
  assert.deepEqual(
    p.users(s, users).map((u) => u.name),
    ['Bo'],
  );
  assert.equal(p.prefill(s, 'Bo', users), '');
  assert.equal(p.pickSends(s, users[2]), false);
  assert.equal(p.note, 'Step in: this tab only');
  assert.deepEqual([p.label, p.offLabel, p.offline, p.lapses], ['Step in', 'Step in, offline', 'Offline', true]);
});

test('pad: every other view signs in, lists every user and sends at once for a user with no PIN', () => {
  const users = [
    { name: 'Ana', len: 4 },
    { name: 'Cy', len: 0 },
  ];
  const s = { lens: [4, 0] };
  for (const v of [PAGE_VIEW, lockView(PAGE_VIEW, false), startSignIn(PAGE_VIEW, false)]) {
    const p = padOf(v);
    assert.equal(p.send, 'signIn');
    assert.equal(p.go, 'Sign in');
    assert.equal(p.users(s, users), users);
    assert.equal(p.prefill(s, 'ana', users), 'Ana');
    assert.equal(p.pickSends(s, users[1]), true);
    assert.equal(p.pickSends(s, users[0]), false);
    assert.deepEqual([p.note, p.label, p.offLabel, p.offline, p.lapses], ['', 'Locked', 'Offline, locked', 'Offline, locked', false]);
  }
});

test('stepInWon: only the Step in pad, and only when this tab becomes stepped in', () => {
  const step = startStepIn(PAGE_VIEW);
  assert.equal(stepInWon(step, false, true), true);
  assert.equal(stepInWon(step, true, true), false); // already stepped in before this state
  assert.equal(stepInWon(step, false, false), false);
  assert.equal(stepInWon(PAGE_VIEW, false, true), false);
});

test('Lock: the chip shows for a logged-in user under it only', () => {
  assert.equal(chipShown({ covered: true, letter: true, user: 'Ana' }), true);
  assert.equal(chipShown({ covered: true, letter: true, user: '' }), false);
  assert.equal(chipShown({ covered: false, letter: false, user: '' }), true);
  assert.equal(chipShown({ covered: true, letter: false, user: 'Ana' }), false);
  assert.equal(chipShown({ covered: true, letter: false, user: '', heldUser: 'Ana' }), true); // the held pad says whose it is
  assert.equal(chipShown({ covered: true, letter: false, user: '', heldUser: '' }), false);
});

test('Lock: the chip offers Sign in to a guest on the open page only', () => {
  const guest = { enforced: false, user: '', lens: [4] };
  assert.equal(chipSignInShown(guest, PAGE_VIEW, false), true);
  assert.equal(chipSignInShown({ ...guest, user: 'Ana' }, PAGE_VIEW, false), false); // Signed in as Ana instead
  assert.equal(chipSignInShown({ ...guest, lens: [] }, PAGE_VIEW, false), false); // no users
  assert.equal(chipSignInShown({ ...guest, enforced: true }, PAGE_VIEW, false), false);
  assert.equal(chipSignInShown(guest, PAGE_VIEW, true), false); // a lock from the server is up
  assert.equal(chipSignInShown(guest, lockView(PAGE_VIEW, false), false), false);
  assert.equal(chipSignInShown(guest, startSignIn(PAGE_VIEW, false), false), false);
});

test('Lock: Sign out offered only with a user and no PIN lock; the view stays Lock', () => {
  assert.equal(signOutOffered({ enforced: false, user: 'Ana', lens: [4] }), true);
  assert.equal(signOutOffered({ enforced: false, user: '', lens: [4] }), false);
  assert.equal(signOutOffered({ enforced: true, user: 'Ana', lens: [4] }), false);
  const v = lockView(PAGE_VIEW, false);
  // Sign out changes no view: lockArrived(false) and signInWon leave the Lock alone
  assert.deepEqual(lockArrived(v, false), v);
  assert.deepEqual(signInWon(v, { enforced: false, unlocked: false, user: '' }), v);
  assert.equal(signInAsOffered({ enforced: false, user: '', lens: [4] }), true);
});

test('a signed-in Lock is held by the server: a pad with no Cancel that only a PIN ends', () => {
  const user = { enforced: false, locked: false, held: false, user: 'Ana', role: 'administrator', trusted: true, persistent: true };
  assert.equal(lockCovers(user), false);
  const held = raiseLock(user);
  assert.deepEqual(held, { enforced: false, locked: true, held: true, user: '', role: '', trusted: false, persistent: false, noAutoLock: false });
  assert.equal(lockCovers(held), true);
  assert.equal(viewBody(PAGE_VIEW, lockCovers(held)), 'pad');
  assert.equal(lockCovers({ enforced: true, locked: true }), true);
  assert.equal(lockCovers({ enforced: false, locked: true }), false); // nobody signed in, no PIN lock: the letter Lock's turn
});

test('Sign out from the Lock clears it; an enforced lock then asks for a Sign in', () => {
  const held = { enforced: false, locked: true, held: true, user: '' };
  assert.deepEqual(signedOut(held), { enforced: false, locked: false, held: false, user: '', role: '', trusted: false, persistent: false, noAutoLock: false });
  assert.equal(lockCovers(signedOut({ ...held, enforced: true })), true);
});

test('a held Lock keeps the browser session token across a reload', () => {
  assert.equal(tokenStale({ hi: true, held: true }, ''), false);
  assert.equal(tokenStale({ hi: true }, ''), true);
  assert.equal(tokenStale({ hi: true }, 'Ana'), false);
  assert.equal(tokenStale({ held: false }, ''), false); // not the answer to hi
});

test('a held Lock cancels the letter Lock', () => {
  assert.equal(lockArrived({ mode: MODE.LOCK, back: 'page' }, true), PAGE_VIEW);
});

test('heldEnded: a held Lock that ends with nobody signed in was ended elsewhere; one that ends signed in was resumed', () => {
  assert.equal(heldEnded({ held: true }, { held: false, user: '' }), true);
  assert.equal(heldEnded({ held: true }, { held: false, user: 'Ana' }), false); // another tab's PIN resumed it
  assert.equal(heldEnded({ held: true }, { held: true, user: '' }), false);
  assert.equal(heldEnded({ held: false }, { held: false, user: '' }), false);
});

test('heldWho: this tab remembers whose Lock it is; a Lock that is gone forgets it', () => {
  assert.equal(heldWho('', { user: 'Ana' }, { held: true }), 'Ana'); // raised from another tab
  assert.equal(heldWho('Ana', { user: '' }, { held: true }), 'Ana'); // reload or a later state
  assert.equal(heldWho('Ana', { user: '' }, { held: false }), '');
  assert.equal(heldWho('', { user: '' }, { held: true }), '');
});

test('byText names the user and the panel page that made a take', () => {
  const users = ['Ana'];
  const fromPanel = { client: 'Ana (Panel wall)', actor: { kind: 'user', name: 'Ana', key: 'Panel wall' }, panel: 'Lobby Wall', instance: 'Front desk' };
  assert.equal(byText(fromPanel, users), 'by Ana on panel Lobby Wall, instance Front desk');
  assert.equal(byText({ ...fromPanel, instance: undefined }, users), 'by Ana on panel Lobby Wall');
  // The key of a panel is no user: nobody is signed in on that page.
  const client = { client: 'Ana (Panel wall)', actor: { kind: 'client', name: 'Panel wall' }, panel: 'Lobby Wall', instance: 'Front desk' };
  assert.equal(byText(client, users), 'by Guest on panel Lobby Wall, instance Front desk');
  // The page of a Public panel has its address as the instance, or its stand-in.
  for (const instance of ['192.0.2.1', 'fe80::1', 'a browser']) assert.equal(byText({ ...client, instance }, users), 'by Guest on panel Lobby Wall', instance);
  assert.equal(byText({ client: 'Ana' }, users), 'by Ana');
  // A Group shows what every take shares.
  assert.equal(byText({ entries: [fromPanel, fromPanel] }, users), 'by Ana on panel Lobby Wall, instance Front desk');
  assert.equal(byText({ entries: [fromPanel, { ...fromPanel, instance: 'Studio' }] }, users), 'by Ana on panel Lobby Wall');
  assert.equal(byText({ entries: [fromPanel, { client: 'Ana' }] }, users), 'by Ana');
});

test('byText says Guest for a browser with nobody signed in, and never its address', () => {
  const users = ['Ana'];
  for (const client of ['192.0.2.1', '::1', 'fe80::1%eth0', 'a browser']) assert.equal(byText({ client }, users), 'by Guest', client);
  assert.equal(byText({ client: 'Guest', actor: { kind: 'guest', name: 'Guest' } }, users), 'by Guest');
  // Guests in two browsers are one word. A Group of a user and a Guest names neither.
  assert.equal(byText({ entries: [{ client: '192.0.2.1' }, { client: '192.0.2.2' }] }, users), 'by Guest');
  assert.equal(byText({ entries: [{ client: '192.0.2.1' }, { client: 'Ana' }] }, users), '');
  // An External, a removed user and an API client are no Guest.
  for (const e of [{ ext: true }, { client: 'Bo' }, { client: 'Wall', actor: { kind: 'client', name: 'Wall' } }]) assert.equal(byText(e, users), '');
  // With no users, nobody can sign in, so nobody is signed out.
  assert.equal(byText({ client: '192.0.2.1' }, []), '');
});

test('byText names whose browser a step-in used, and the actor alone counts as the user', () => {
  const users = ['Ana', 'Bo'];
  const stepped = { client: 'Bo', browserOf: 'Ana' };
  assert.equal(byText(stepped, users), 'by Bo (browser of Ana)');
  assert.equal(byText({ client: 'Bo', browserOf: '192.0.2.1' }, users), 'by Bo (browser of 192.0.2.1)');
  assert.equal(byText({ client: 'Bo', browserOf: 'a browser' }, users), 'by Bo (stepped in)');
  assert.equal(actorUser(stepped.client, users), 'Bo');
  assert.equal(byText({ entries: [stepped, { client: 'Bo' }] }, users), 'by Bo');
});

test('lockoutMs falls back to 500 without a cfg and caps at the server limit', async () => {
  const { lockoutMs, LOCKOUT_MAX_MS } = await import('../lockrules.js');
  assert.equal(lockoutMs(undefined), 500);
  assert.equal(lockoutMs({}), 500);
  assert.equal(lockoutMs({ confirmLockoutMs: -1 }), 500);
  assert.equal(lockoutMs({ confirmLockoutMs: 0 }), 0);
  assert.equal(lockoutMs({ confirmLockoutMs: 750 }), 750);
  assert.equal(lockoutMs({ confirmLockoutMs: 1e9 }), LOCKOUT_MAX_MS);
});
