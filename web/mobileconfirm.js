// The phone's Confirm sheet: a bottom sheet with a slider to send. It is a dialog as the others are (trapDialog): Esc, a
// press beside it and a Lock close it, and Tab stays in it.
import { $, el } from './core.js';
import {
  planVerb,
  planTakes,
  showResult,
  planBlocked,
  planNow,
  planStopped,
  stopWords,
  planSummary,
  planRoutes,
  PREVIEW_DRAW,
  sendTakes,
  VERBS,
} from './plans.js';
import { takeWord } from './gridpanelphone.js';
import { lockout } from './widgets.js';
import { slider } from './slide.js';
import { trapDialog } from './dialogkeys.js';
import { NO_TAKE, onRouterChange, drawnAs, redrawBody, changeNote } from './confirmlive.js';
import { tieTake } from './tieflow.js';
import { guardTieUndo } from './tieundo.js';

// reset() clears the composer after a send whose verb resets the boxes.
export function mobileConfirm(reset) {
  let pending = null; // { plan, text, lock }
  let back = null; // what had focus before the sheet opened
  const note = changeNote();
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
    note.reset();
    draw(plan, prot, summary(plan, prot));
    $('m-sheet-title').textContent = `Confirm ${planVerb(plan)}`;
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
    $('m-sheet-body').replaceChildren(...nodes, ...[note.node(planRoutes(plan, prot), PREVIEW_DRAW.words)].filter(Boolean));
    const n = planTakes(plan, prot);
    const label = `Slide to ${n ? takeWord(n).toLowerCase() : planVerb(plan)}`;
    $('m-slide-label').textContent = label;
    handle.setAttribute('aria-label', label);
    slide.reset(true);
    pending = { plan, text, lock: planStopped(plan, prot) ? NO_TAKE : lockout(slide.enable) };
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
    slide.reset(true);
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
  const slide = slider({ track: $('m-slide'), handle, ready: () => !!pending?.lock.ready(), done: confirmSheet });
  $('m-sheet-cancel').addEventListener('click', closeSheet);

  return { open: openSheet, close: closeSheet };
}
