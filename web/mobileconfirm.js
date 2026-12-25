// The phone's Confirm sheet: a bottom sheet with a slider to send. It is a dialog as the others are (trapDialog): Esc, a
// press beside it and a Lock close it, and Tab stays in it.
import { $, el } from './core.js';
import { planVerb, showResult, planBlocked, planNow, planStopped, stopWords, planSummary, sendTakes, VERBS } from './plans.js';
import { lockout } from './widgets.js';
import { trapDialog } from './dialogkeys.js';
import { NO_TAKE, onRouterChange, drawnAs, redrawBody } from './confirmlive.js';
import { tieTake } from './tieflow.js';
import { guardTieUndo } from './tieundo.js';

// reset() clears the composer after a send whose verb resets the boxes.
export function mobileConfirm(reset) {
  let pending = null; // { plan, text, lock }
  let back = null; // what had focus before the sheet opened
  const trap = trapDialog($('m-sheet'), $('m-sheet').firstElementChild, () => closeSheet());

  function openSheet(plan) {
    if (guardTieUndo(plan, openSheet)) return;
    const { block, prot, tie } = planBlocked(plan);
    if (block) return showResult(block.kind, block.title, block.text, null, block.topic);
    if (tie) return tieTake(plan, prot, { onSent: (p) => VERBS[p.verb].resets && reset(), confirm: showSheet });
    showSheet(plan);
  }

  // showSheet opens the sheet on plan. A take with tie routes opens it after its pickers (tieflow.js).
  function showSheet(plan) {
    const prot = planNow(plan);
    draw(plan, prot, summary(plan, prot));
    $('m-sheet-title').textContent = `Confirm ${planVerb(plan)}`;
    $('m-slide-label').textContent = `Slide to ${planVerb(plan)}`;
    handle.setAttribute('aria-label', `Slide to ${planVerb(plan)}`);
    if ($('m-sheet').hidden) back = document.activeElement;
    trap.show();
    handle.focus({ preventScroll: true });
  }

  // The sheet has no prompt line, so the reason that nothing goes comes first. The sheet grows at its top.
  function summary(plan, prot) {
    const why = stopWords(plan, prot);
    return [...(why ? [el('div', 'bl-text-strong', why)] : []), ...planSummary(plan, { prot })];
  }

  // draw puts nodes in the sheet, the slider back at its start, and starts the lockout.
  function draw(plan, prot, nodes) {
    pending?.lock.cancel(); // one replaced: its lockout must not unlock this one
    const text = drawnAs(nodes);
    $('m-sheet-body').replaceChildren(...nodes);
    drag = null;
    resetSlide(true);
    pending = { plan, text, lock: planStopped(plan, prot) ? NO_TAKE : lockout(() => $('m-slide').classList.remove('sode__slide--locked')) };
  }

  // The open sheet shows each change of the router (confirmlive.js). True when what it shows changed, so it is drawn again. The
  // sheet stands on the lower edge of the screen, so its slider stays in place.
  function changed() {
    if (!pending) return false;
    const { plan, text } = pending;
    const prot = planNow(plan);
    const nodes = summary(plan, prot);
    if (drawnAs(nodes) === text) return false;
    redrawBody($('m-sheet-body'), () => draw(plan, prot, nodes));
    return true;
  }
  onRouterChange(changed);

  function closeSheet() {
    pending?.lock.cancel();
    pending = null;
    drag = null; // a finger can still hold the slider
    resetSlide(true);
    trap.hide();
    // A text field would bring the phone's keyboard up.
    if (back?.isConnected && !back.matches('body, input')) back.focus({ preventScroll: true });
    back = null;
  }

  function confirmSheet() {
    if (!pending || changed()) return;
    const p = pending.plan;
    closeSheet();
    if (sendTakes(p) && VERBS[p.verb].resets) reset();
  }

  const handle = $('m-slide-handle');
  const track = $('m-slide');
  let drag = null;

  const maxX = () => track.clientWidth - handle.offsetWidth;

  function setSlide(x) {
    const pct = Math.round((x / maxX()) * 100);
    handle.style.transform = `translateX(${x}px)`;
    track.style.setProperty('--slide', `${x + handle.offsetWidth}px`);
    handle.setAttribute('aria-valuenow', String(pct));
  }

  function resetSlide(locked) {
    track.classList.toggle('sode__slide--locked', locked);
    track.classList.remove('sode__slide--drag');
    setSlide(0);
  }

  handle.addEventListener('pointerdown', (e) => {
    if (!pending || !pending.lock.ready()) return;
    drag = { x0: e.clientX };
    handle.setPointerCapture(e.pointerId);
    track.classList.add('sode__slide--drag');
  });
  handle.addEventListener('pointermove', (e) => {
    if (!drag) return;
    setSlide(Math.max(0, Math.min(maxX(), e.clientX - drag.x0)));
  });
  const release = (e) => {
    if (!drag) return;
    const x = Math.max(0, Math.min(maxX(), e.clientX - drag.x0));
    drag = null;
    track.classList.remove('sode__slide--drag');
    if (x >= maxX() * 0.9) {
      setSlide(maxX());
      confirmSheet();
    } else {
      setSlide(0);
    }
  };
  handle.addEventListener('pointerup', release);
  // The browser took the pointer: that is no answer.
  handle.addEventListener('pointercancel', () => {
    if (!drag) return;
    drag = null;
    resetSlide(false);
  });
  handle.addEventListener('keydown', (e) => {
    if (!pending || !pending.lock.ready()) return;
    if (e.key === 'ArrowRight' || e.key === 'End') {
      e.preventDefault();
      setSlide(maxX());
      confirmSheet();
    }
  });
  $('m-sheet-cancel').addEventListener('click', closeSheet);

  return { open: openSheet, close: closeSheet };
}
