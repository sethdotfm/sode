// Desktop confirm dialog (#confirm): churning key, lockout, Esc. The page wires its keys and decides what a close or send does.
// The caller supplies the plan with its wording and summary, so a page without the plan module can use it.

import { $, el, on, commitLook } from './core.js';
import { lockout } from './lockout.js';
import { churnKey } from './lockrules.js';
import { focusBox } from './dialogkeys.js';

// verb(plan) is the word for the title and button; summary(plan, { prot, spaceHint }) the body nodes; prompt(key, plan)
// the foot's nodes. spaceHint: the
// undo's follows box says Space ticks it. enter(): Enter also confirms. cfg(): settings with confirmLockoutMs, else
// S.cfg. viaKeys: answered from the keyboard. refocus: a close puts focus back where it was. onOpen(body) runs after the
// body is drawn.
// The open confirm, which a Lock closes.
let shown = null;
on('locking', () => shown?.close());
// The Palette closes an open confirm before it opens.
export const closeOpenConfirm = () => shown?.close();
// The Grid popup leaves its keys to an open confirm.
export const confirmShown = () => shown != null;

export function keyConfirm({
  prompt,
  verb: verbOf,
  summary,
  enter = () => false,
  cfg = () => undefined,
  spaceHint = false,
  refocus = false,
  onTake,
  onClose,
  onOpen,
}) {
  let cur = null; // { plan, prot, key, lock }
  let lastKey = '';
  let back = null; // what had focus before the dialog opened

  function end() {
    const c = cur;
    c?.lock.cancel();
    cur = null;
    if (shown === api) shown = null;
    const a = document.activeElement;
    const inside = !a || a === document.body || $('confirm').contains(a);
    $('confirm').hidden = true;
    // A hidden dialog drops focus to body; the caller's onTake or onClose can still move it.
    if (refocus && inside && back?.isConnected) back.focus({ preventScroll: true });
    back = null;
    return c;
  }

  const api = {
    isOpen: () => cur != null,

    open(plan, prot) {
      cur?.lock.cancel(); // one replaced: its lockout must not unlock this one
      const a = document.activeElement;
      if (!cur && a && a !== document.body && !$('confirm').contains(a)) back = a;
      const key = churnKey(lastKey);
      lastKey = key;
      // The letter is bold text in the sentence; its key cap is on the button.
      const keyEl = el('strong', null, key.toUpperCase());
      const cap = el('kbd', 'sode__key sode__key--locked', key.toUpperCase());
      const verb = verbOf(plan);
      $('confirm-title').textContent = `Confirm ${verb}`;
      $('confirm-body').replaceChildren(...summary(plan, { prot, spaceHint }), el('div', 'sode__prompt', ...prompt(keyEl, plan)));
      onOpen?.($('confirm-body'));
      $('confirm-ok').replaceChildren(`${verb[0].toUpperCase()}${verb.slice(1)} `, cap);
      $('confirm-ok').setAttribute('aria-keyshortcuts', key.toUpperCase());
      $('confirm-ok').disabled = true;
      commitLook($('confirm-ok'));
      $('confirm').hidden = false;
      shown = api;
      // The dialog takes the keys (the letter, Enter, Esc).
      focusBox($('confirm-dialog'));
      cur = {
        plan,
        prot,
        key,
        lock: lockout(() => {
          cap.classList.remove('sode__key--locked');
          $('confirm-ok').disabled = false;
          commitLook($('confirm-ok'));
        }, cfg()),
      };
    },

    close(viaKeys = false) {
      const c = end();
      onClose(c?.plan, viaKeys);
    },

    take(viaKeys = false) {
      if (!cur?.lock.ready()) return;
      const c = end();
      onTake(c.plan, viaKeys, c.prot);
    },

    key(e) {
      e.preventDefault();
      e.stopPropagation();
      if (!cur) return;
      if (e.key === 'Escape') return api.close(true);
      if (e.repeat || e.ctrlKey || e.metaKey || e.altKey) return;
      if (e.key === ' ' && cur.plan.extra) {
        $('confirm-body').querySelector('.sode__plan-extra input')?.click();
        return;
      }
      if (e.key.toLowerCase() === cur.key || (e.key === 'Enter' && enter())) api.take(true);
    },
  };

  $('confirm-cancel').addEventListener('click', () => api.close());
  $('confirm-ok').addEventListener('click', () => api.take());
  return api;
}
