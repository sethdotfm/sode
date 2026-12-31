// Desktop confirm dialog (#confirm): churning key, lockout, Esc. The page wires its keys and decides what a close or send does.
// The caller supplies the plan with its wording and summary, so a page without the plan module can use it.

import { $, el, on, commitLook } from './core.js';
import { lockout } from './lockout.js';
import { churnKey } from './lockrules.js';
import { takeWord } from './gridpanelphone.js';
import { isLetter } from './keys.js';
import { focusBox, settleFocus, trapTab } from './dialogkeys.js';
import { NO_TAKE, onRouterChange, drawnAs, pinFoot, unpin, redrawBody, changeNote } from './confirmlive.js';

// verb(plan) is the word for the title and button. count(plan, prot) is how many routes a take sends. summary(plan,
// { prot, spaceHint }) gives the body nodes, prompt(key, plan) the foot's. spaceHint: the undo's follows box says Space
// ticks it. enter(): Enter also confirms. cfg(): settings with confirmLockoutMs, else
// S.cfg. viaKeys: answered from the keyboard. refocus: a close puts focus back where it was. onOpen(body) runs after the
// body is drawn. now(plan), if given, reads the names of the plan again and gives its prot of now. With it the open
// confirm shows each change of the router (confirmlive.js). polled: the page polls and has no router events, so it calls
// refresh() after each read. routes(plan, prot): the preview's routes, and words(levels, row) names their levels, for the
// words of a change (changeNote). stopped(plan, prot): Take stays off. stopText(plan, prot): why, in the room of the prompt.
// The open confirm, which a Lock closes.
let shown = null;
on('locking', () => shown?.close());
// The Palette closes an open confirm before it opens.
export const closeOpenConfirm = () => shown?.close();
// The Grid popup leaves its keys to an open confirm.
export const confirmShown = () => shown != null;

// The keys that the browser does in the open confirm: Tab, Enter and Space on a focused button, and the scroll keys in the
// table. A held Enter would press a button many times, so it is not one of them.
const SCROLL = ['ArrowUp', 'ArrowDown', 'ArrowLeft', 'ArrowRight', 'PageUp', 'PageDown', 'Home', 'End'];
function browserKey(e) {
  if (e.ctrlKey || e.metaKey || e.altKey) return false;
  if (e.key === 'Tab') {
    trapTab($('confirm-dialog'), e);
    return true;
  }
  const on = (sel) => !!e.target?.closest?.(`#confirm ${sel}`);
  if (SCROLL.includes(e.key)) return on('.sode-preview__scroll');
  return (e.key === ' ' || (e.key === 'Enter' && !e.repeat)) && on('button');
}

export function keyConfirm({
  prompt,
  verb: verbOf,
  count = () => 0,
  summary,
  enter = () => false,
  cfg = () => undefined,
  spaceHint = false,
  refocus = false,
  onTake,
  onClose,
  onOpen,
  now = null,
  polled = false,
  routes = () => [],
  words,
  stopped = () => false,
  stopText = () => '',
}) {
  let cur = null; // { plan, prot, text, key, lock }
  let lastKey = '';
  const note = changeNote();
  let back = null; // what had focus before the dialog opened

  function end() {
    const c = cur;
    c?.lock.cancel();
    cur = null;
    if (shown === api) shown = null;
    const a = document.activeElement;
    const inside = !a || a === document.body || $('confirm').contains(a);
    $('confirm').hidden = true;
    if (now) unpin($('confirm-dialog'));
    // A hidden dialog drops focus to body; the caller's onTake or onClose can still move it.
    if (refocus && inside && back?.isConnected) back.focus({ preventScroll: true });
    settleFocus(back);
    back = null;
    return c;
  }

  // draw puts nodes and a new letter in the dialog and starts the lockout.
  function draw(plan, prot, nodes) {
    cur?.lock.cancel(); // one replaced: its lockout must not unlock this one
    const text = now && drawnAs(nodes);
    const key = churnKey(lastKey);
    lastKey = key;
    // The letter is bold text in the sentence; its key cap is on the button.
    const keyEl = el('strong', null, key.toUpperCase());
    const cap = el('kbd', 'sode__key sode__key--locked', key.toUpperCase());
    const verb = verbOf(plan);
    const off = stopped(plan, prot);
    $('confirm-title').textContent = `Confirm ${verb}`;
    $('confirm-dialog').toggleAttribute('data-after-picker', !!plan.afterPicker);
    $('confirm-body').replaceChildren(...nodes, ...[now && note.node(routes(plan, prot), words)].filter(Boolean));
    // Not in the body, which scrolls: the sentence is always in view, beside the buttons.
    $('confirm-prompt').replaceChildren(...(off ? [[stopText(plan, prot), 'Press Esc to cancel.'].filter(Boolean).join(' ')] : prompt(keyEl, plan)));
    onOpen?.($('confirm-body'));
    $('confirm-ok').replaceChildren(verb === 'take' ? takeWord(count(plan, prot)) : `${verb[0].toUpperCase()}${verb.slice(1)}`, ' ', cap);
    $('confirm-ok').setAttribute('aria-keyshortcuts', key.toUpperCase());
    $('confirm-ok').disabled = true;
    commitLook($('confirm-ok'));
    cur = {
      plan,
      prot,
      text,
      key,
      lock: off
        ? NO_TAKE
        : lockout(() => {
            cap.classList.remove('sode__key--locked');
            $('confirm-ok').disabled = false;
            commitLook($('confirm-ok'));
          }, cfg()),
    };
  }

  // True when what the confirm shows changed, so it is drawn again.
  function changed() {
    if (!cur || !now) return false;
    const { plan } = cur;
    const prot = now(plan);
    const nodes = summary(plan, { prot, spaceHint });
    if (drawnAs(nodes) === cur.text) return false;
    const onTakeButton = document.activeElement === $('confirm-ok');
    pinFoot($('confirm-dialog'));
    const kept = redrawBody($('confirm-body'), () => draw(plan, prot, nodes));
    if (onTakeButton || !kept) focusBox($('confirm-dialog'));
    return true;
  }
  if (now && !polled) onRouterChange(changed);

  const api = {
    isOpen: () => cur != null,
    refresh: changed,

    open(plan, prot) {
      const a = document.activeElement;
      if (!cur && a && a !== document.body && !$('confirm').contains(a)) back = a;
      if (now) prot = now(plan);
      note.reset();
      draw(plan, prot, summary(plan, { prot, spaceHint }));
      $('confirm').hidden = false;
      shown = api;
      // The dialog takes the keys (the letter, Enter, Esc).
      focusBox($('confirm-dialog'));
    },

    close(viaKeys = false) {
      const c = end();
      onClose(c?.plan, viaKeys);
    },

    take(viaKeys = false) {
      if (!cur?.lock.ready() || changed()) return;
      const c = end();
      onTake(c.plan, viaKeys, c.prot);
    },

    key(e) {
      e.stopPropagation();
      if (cur && browserKey(e)) return;
      e.preventDefault();
      if (!cur) return;
      if (e.key === 'Escape') return api.close(true);
      if (e.repeat || e.ctrlKey || e.metaKey || e.altKey) return;
      if (e.key === ' ' && cur.plan.extra) {
        $('confirm-body').querySelector('.sode__plan-extra input')?.click();
        return;
      }
      if (isLetter(e, cur.key) || (e.key === 'Enter' && enter())) api.take(true);
    },
  };

  $('confirm-cancel').addEventListener('click', () => api.close());
  $('confirm-ok').addEventListener('click', () => api.take());
  return api;
}
