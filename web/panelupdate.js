// When an open panel accepts a changed copy of itself. The server moves the panel's rev on each change that a save
// could undo (a saved edit, a Push, a new user name in Share). The page polls it and asks this module what to do. No DOM and no
// clock, so the rules test directly (test/panelupdate.test.mjs). Every function returns a new state.
export const COUNT_MS = 10000;
export const SNOOZE_MS = 60000;

// seen: the rev on screen. since: when a newer one was first noticed (0 = none). from and deadline bound the
// countdown that is running. force: Snooze or Apply now was pressed, so staged routes no longer hold the copy.
// snoozed: the one Snooze this copy gets was used.
export const createUpdate = (rev) => ({ seen: rev, since: 0, from: 0, deadline: 0, force: false, snoozed: false });

// What the page compares: the panel's rev and the Default artwork its read carries, since a changed default moves no
// panel rev. undefined for a server without rev.
export const revOf = (p) => (typeof p?.rev === 'number' ? `${p.rev}|${JSON.stringify(p.artDefaults || [])}` : undefined);

// What a panel read carries and the page does not draw. A copy that differs only here is no news.
const NOT_DRAWN = new Set([
  'rev',
  'owner',
  'share',
  'art',
  'client',
  'clientRights',
  'clientNetworks',
  'hasKey',
  'canEdit',
  'hideFromDirectory',
  'broken',
  'moved',
  'instances',
  'keyless',
  'online',
  'watching',
  'watchingInstances',
  'leftOutInstances',
  'instancesOnline',
  'instancesKnown',
  'instancesLost',
  'hiddenInstances',
  // Every read hands these to the page at once (panelrun.js).
  'rights',
  'confirm',
]);
const drawnOf = (p) =>
  JSON.stringify(
    Object.entries(p)
      .filter(([k, v]) => !NOT_DRAWN.has(k) && v !== undefined)
      .sort(([a], [b]) => (a < b ? -1 : 1)),
  );
export const sameDrawn = (a, b) => !!a && !!b && drawnOf(a) === drawnOf(b);

// A server without rev sends none: nothing ever differs then.
export function noticeRev(u, rev, now) {
  if ((typeof rev !== 'number' && typeof rev !== 'string') || rev === u.seen) return u;
  return u.since ? u : { ...u, since: now, from: now, deadline: now + COUNT_MS };
}

// Snooze leaves the banner up and counts 60 s down. A press of it is the person's word that the copy can come
// then, staged routes or not. An open page snoozes one time; an apply starts a fresh state, so the next update gets one again.
export const canSnooze = (u) => !u.snoozed;
export const snooze = (u, now) => (u.snoozed ? u : { ...u, from: now, deadline: now + SNOOZE_MS, force: true, snoozed: true });

export const applyNow = (u, now) => ({ ...u, from: now, deadline: now, force: true });

export const applied = (u, rev) => createUpdate(rev);

// state: { staged: routes are staged, busy: a take is in flight, atOnce: the new copy's setting updateNow }. Staged routes belong to the old copy and are
// lost on apply, so the plain countdown holds for them; a forced one does not. A take in flight is never cut
// short: the copy comes after it answers. A viewed destination alone is carried over (panelmodel.carryView).
// Steps: none, banner or apply. A banner has leftMs and totalMs for the bar, and deadline keys the bar. wait names
// what holds it, and drops says staged routes go when it applies.
// atOnce skips the countdown and nothing else. A Snooze over staged routes was a word for its own time, so it runs on.
export function updateStep(u, state, now) {
  if (!u.since) return { step: 'none' };
  const leftMs = Math.max(0, u.deadline - now);
  const banner = (wait) => ({ step: 'banner', leftMs, totalMs: u.deadline - u.from, deadline: u.deadline, wait, drops: u.force && !!state.staged });
  if (leftMs > 0 && (!state.atOnce || (u.force && state.staged))) return banner('');
  if (state.busy) return banner('busy');
  if (state.staged && !u.force) return banner('staged');
  return { step: 'apply' };
}

export function bannerLine(s) {
  if (s.wait === 'busy') return 'Applies after the take.';
  if (s.wait === 'staged') return 'Applies after you take or clear.';
  const secs = Math.ceil(s.leftMs / 1000);
  return s.drops ? `Applies in ${secs} s. Drops staged routes.` : `Applies in ${secs} s.`;
}
