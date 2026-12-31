// Undo in the phone's History head: the newest take that this person made in this browser, as Ctrl+Z does it. Rows come and
// go under a finger, so this button has its own place, and only the person's own takes change what it undoes.
import { $, S, on, needsLink, setLinkDisabled, setOff, linked } from './core.js';
import { undoStep } from './undostep.js';
import { ownTakes, redoSteps } from './stepback.js';
import { actorUser } from './lockrules.js';
import { profileName } from './profile.js';
import { picking } from './historypick.js';

const FRESH_MS = 1000; // a tap this soon after the target changed was meant for the one before

export function phoneUndo(sheetFor) {
  const b = needsLink($('m-undo'));
  let own = null; // what the person did, as far as the last paint knows
  let target = null; // the keys that the button undoes
  let since = 0;

  // The tab can hold takes of a person who was signed in before.
  const byMe = (x) => actorUser(x.actor?.kind === 'user' ? x.actor.name : x.client, S.userNames) === (profileName() || '');

  // The step, only while it is still the one that the button had.
  function live() {
    const step = undoStep(byMe);
    const keys = step && step.plan.stepIds.join();
    const did = JSON.stringify([ownTakes(), redoSteps(), profileName()]);
    if (did !== own || !target) {
      if (keys !== target) since = performance.now();
      target = keys;
      own = did;
    }
    return keys && keys === target ? step : null;
  }

  function paint() {
    const step = picking() ? null : live();
    setOff(b, step ? '' : picking() ? 'Undo is off while you pick rows for a preset' : 'Nothing of yours to undo');
    if (step) setLinkDisabled(b, !linked());
    b.setAttribute('aria-label', step ? step.label : 'Undo');
  }

  b.addEventListener('click', (e) => {
    const step = live();
    if (!step || (e.isTrusted && performance.now() - since < FRESH_MS)) return;
    sheetFor(step.plan);
  });
  // `result` too: a take is this tab's own only after its row came in.
  for (const ev of ['history', 'result', 'access', 'profile', 'names', 'pick', 'hello', 'conn']) on(ev, paint);
  paint();
}
