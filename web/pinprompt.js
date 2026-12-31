// The PIN prompts (Step in, Approval, PIN recheck): an optional name, a PIN and an error line. Enter in the PIN sends.
import { el, S, on, sentence, LINK_DOWN, commitLook, showSlot } from './core.js';
import { btn } from './formbits.js';
import { namePicker } from './namepick.js';
import { modal } from './modal.js';
import { pinShow, hidePin } from './pinshow.js';
import { tone } from './tones.js';

// name: {placeholder, label, missing} adds a name picker. send(pin, name) returns false when it could not send; the
// caller then calls fail or close. onClose(sent) runs on every close. dropCloses: a socket drop loses the answer.
export function pinPrompt({ id, title, go: goText, name, pin: pinProps, extra = [], send, onClose = () => {}, dropCloses = false }) {
  let back = null;
  let open = false;
  const picker = name && namePicker({ id: `${id}-name`, users: () => S.users || [], onInput: () => {}, onPick: () => pin.focus() });
  if (picker) {
    picker.input.placeholder = name.placeholder;
    picker.input.setAttribute('aria-label', name.label);
    // Esc closes the name list, not the popup.
    picker.input.addEventListener('keydown', (e) => {
      if (!picker.key(e)) return;
      e.preventDefault();
      e.stopPropagation();
    });
  }
  const pin = el('input', { class: 'bl-input', type: 'password', inputMode: 'numeric', id: `${id}-pin`, autocomplete: 'off', ...pinProps });
  const why = el('p', { class: 'sode__pinprompt-why', hidden: true });
  const err = el('div', { class: `${tone('error', 'note')} sode__pinprompt-err`, role: 'alert' });
  const go = btn('bl-btn--ok', goText, submit, `${id}-go`);
  const m = modal({
    titleId: `${id}-title`,
    title,
    cls: 'bl-modal--sm sode__filters sode__pinprompt',
    body: [why, ...(picker ? [picker.root] : []), pinShow(pin), err, ...extra],
    foot: [btn('bl-btn--outline', 'Cancel', () => close(false), `${id}-cancel`), go],
    onEsc: () => close(false),
  });
  // A refusal stays until the next digit.
  pin.addEventListener('input', () => showSlot(err, false));
  pin.addEventListener('keydown', (e) => {
    if (e.key !== 'Enter') return;
    e.preventDefault();
    submit();
  });

  showSlot(err, false);

  function close(ok) {
    if (!open) return;
    open = false;
    m.hide();
    pin.value = '';
    hidePin(pin);
    showSlot(err, false);
    go.disabled = false;
    commitLook(go);
    if (back?.isConnected) back.focus({ preventScroll: true });
    back = null;
    onClose(ok);
  }

  // The answer to a send clears the PIN, so Enter cannot send a wrong one again. A missing name keeps it.
  function fail(text, field = pin) {
    if (!open) return;
    go.disabled = false;
    commitLook(go);
    err.textContent = sentence(text);
    showSlot(err, true);
    field.focus();
    if (field === pin) pin.value = '';
  }

  function submit() {
    if (go.disabled) return;
    const who = picker ? picker.value().trim() : '';
    if (picker && !who) return fail(name.missing, picker.input);
    if (!pin.value) return pin.focus();
    showSlot(err, false);
    if (!send(pin.value, who)) return fail(LINK_DOWN);
    go.disabled = true;
    commitLook(go);
  }

  if (dropCloses)
    on('conn', () => {
      if (S.wsState !== 'up') close(false);
    });

  return {
    // label: the button's words for this ask, else the go text. applies: the button saves unsaved changes, so it is
    // the kit's amber commit; else it finishes a task in green (kit GUIDE.md).
    open(text = '', label = goText, applies = false) {
      go.textContent = label;
      go.classList.toggle('bl-btn--ok', !applies);
      commitLook(go, applies);
      back ||= document.activeElement;
      open = true;
      why.textContent = text;
      why.hidden = !text;
      showSlot(err, false);
      picker?.set('');
      m.show();
      (picker ? picker.input : pin).focus();
    },
    close,
    fail,
    shown: () => open,
    err,
  };
}
