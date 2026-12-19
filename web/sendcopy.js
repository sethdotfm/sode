// The Send dialog (Send a copy, GLOSSARY.md): presets, filter sets and panels go to one or more named users as one card
// each. The server reads Me and Everyone items itself; This browser items go whole (inboxrules.js sendBody).

import { el, S, routerData, whyTip } from './core.js';
import { btn } from './formbits.js';
import { modal } from './modal.js';
import { layout } from './layout.js';
import { desktopOnly } from './desktoponly.js';
import { ask, inboxUser } from './inbox.js';
import { sendBody } from './inboxrules.js';
import { focusBox } from './dialogkeys.js';

const people = el('div', { class: 'sode-send__people', role: 'group', 'aria-label': 'Send to' });
const note = el('span', { class: 'bl-hint sode__hint', id: 'send-note', role: 'status' });
const sendBtn = btn('bl-btn--ok', 'Send', () => send(), 'send-go');
let dlg = null;
const ui = () =>
  (dlg ||= modal({
    titleId: 'send-title',
    title: 'Send a copy',
    cls: 'bl-modal--sm sode-send',
    body: [el('span', 'bl-label sode__label', 'Send to'), people],
    // base.css .sode__foot-end: Send hides on the phone, and Close is then on the right alone.
    foot: [
      note,
      el(
        'span',
        'sode__foot-end',
        btn('', 'Close', () => close()),
        sendBtn,
      ),
    ],
    onEsc: () => close(),
  }));
let items = null;
let back = null;
let busy = false;

const picked = () => [...people.querySelectorAll('input:checked')].map((b) => b.value);
const paintSend = () => {
  const none = !picked().length;
  sendBtn.disabled = busy || none;
  whyTip(sendBtn, !busy && none ? 'Tick at least one user.' : '');
};
const setNote = (t, error = false) => {
  note.textContent = t;
  note.classList.toggle('sode__error-text', error);
};

async function send() {
  const to = picked();
  if (busy || !to.length) return;
  busy = sendBtn.disabled = true;
  setNote('Sending…');
  const r = await ask({ t: 'inboxSend', inbox: sendBody(routerData('').uid, to, items) });
  busy = false;
  paintSend();
  if (!r.ok) return setNote(r.err, true);
  setNote(`Sent to ${to.join(', ')}.`);
  for (const b of people.querySelectorAll('input')) b.checked = false;
  paintSend();
}

// list: { presets, filterSets, panels }, each entry with a name; name says what goes.
export function sendCopy(list, name) {
  ui();
  items = list;
  back = document.activeElement;
  setNote('');
  dlg.title.textContent = `Send a copy of ${name}`;
  const desk = layout() !== 'phone';
  sendBtn.hidden = !desk;
  const names = (S.users || []).map((u) => u.name).filter((n) => n.toLowerCase() !== inboxUser().toLowerCase());
  people.replaceChildren(
    ...(desk
      ? names.map((n) => {
          const b = el('input', { class: 'bl-check__input', type: 'checkbox', value: n });
          b.addEventListener('change', paintSend);
          return el('label', 'bl-check', b, el('span', 'bl-check__label', n));
        })
      : [desktopOnly('send a copy')]),
  );
  if (desk && !names.length) people.append(el('p', 'bl-hint sode__hint', 'No other users'));
  paintSend();
  dlg.show();
  const first = people.querySelector('input');
  if (first) first.focus();
  else focusBox(dlg.dialog);
}

function close() {
  items = null;
  dlg?.hide();
  if (back?.isConnected) back.focus();
}
