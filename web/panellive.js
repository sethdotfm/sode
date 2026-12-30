// Polled because a browser cannot send Bearer on an event stream. Calls apply(panel) when panelupdate.js says so.
import { el, showSlot } from './core.js';
import { guardNext, guardAll } from './pressguard.js';
import { createUpdate, noticeRev, snooze, canSnooze, applyNow, updateStep, applied, bannerLine, revOf, sameDrawn } from './panelupdate.js';

const CHECK_MS = 5000;

// get(path) reads JSON with the panel's key; state() is { staged, busy }; ui is { update, updateText, snooze, applyNow, bar }.
// Returns a function that stops the watch; its seen(panel) marks a copy as shown.
export function watchPanel({ id, panel, get, state, apply, ui }) {
  let u = createUpdate(revOf(panel));
  let shown = panel; // the copy on screen
  let checking = false;
  let barAt = 0; // the deadline the bar on screen counts to

  // The bar is the main page's result countdown (sode__banner-bar in base.css): one compositor animation per
  // deadline, joined part way when the first tick comes late. No bar while staged routes or a take hold the copy.
  const showBar = (s) => {
    const counting = s.step === 'banner' && !s.wait;
    ui.bar.hidden = !counting;
    if (!counting) {
      barAt = 0;
      ui.bar.replaceChildren();
      return;
    }
    if (barAt === s.deadline) return;
    barAt = s.deadline;
    const bar = el('div', 'bl-progress__bar bl-progress__bar--warn sode__banner-bar');
    bar.style.animationDuration = `${s.totalMs}ms`;
    bar.style.animationDelay = `-${s.totalMs - s.leftMs}ms`;
    ui.bar.replaceChildren(bar);
  };

  const show = (s) => {
    const text = s.step === 'banner' ? bannerLine(s) : '';
    ui.update.hidden = !text;
    ui.updateText.textContent = text;
    showSlot(ui.snooze, canSnooze(u));
    showBar(s);
  };

  let latest = null; // the changed copy fetched, applied when the rules allow
  let floor = -Infinity; // the rev of a copy marked seen; an older one is ignored

  const now = () => updateStep(u, { ...state(), atOnce: latest?.settings?.updateNow === true }, Date.now());

  function tick() {
    if (!latest) return;
    const s = now();
    if (s.step === 'apply') {
      const fresh = latest;
      latest = null;
      u = applied(u, revOf(fresh));
      shown = fresh;
      show(s);
      // With no countdown before it, a cell can come under a finger on its way down.
      if (fresh.settings?.updateNow === true) guardAll();
      apply(fresh);
    } else show(s);
  }

  async function check() {
    if (checking) return;
    checking = true;
    try {
      const p = await get(`api/v1/panels/${id}`);
      if (!(p?.rev < floor)) {
        const rev = revOf(p);
        // A user's new name in Share moves rev, and the page draws none of it.
        u = rev !== undefined && rev !== u.seen && sameDrawn(shown, p) ? applied(u, rev) : noticeRev(u, rev, Date.now());
        latest = u.since ? p : null;
      }
    } catch {
      // A failed read leaves the panel as it is; the next check tries again.
    }
    checking = false;
    tick();
  }

  ui.snooze.addEventListener('click', () => {
    u = snooze(u, Date.now());
    tick();
  });
  ui.applyNow.addEventListener('click', (e) => {
    // The new copy can put a cell under the pointer.
    guardNext(e);
    u = applyNow(u, Date.now());
    tick();
  });
  const timers = [setInterval(check, CHECK_MS), setInterval(tick, 1000)];
  const stop = () => timers.forEach(clearInterval);
  // The editor's live test saved this copy itself and already shows it, so no banner asks for it. A read that left
  // before the save can still bring the older rev, which is not news either.
  stop.seen = (p) => {
    const rev = revOf(p);
    if (rev === undefined) return;
    u = applied(u, rev);
    shown = p;
    floor = p.rev;
    latest = null;
    show(now());
  };
  return stop;
}
