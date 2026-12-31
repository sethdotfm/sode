// A client gets a copy of the user's Rights, stays capped by them and goes with the user. Its keys outlive the user's PIN.

import { el, on, onMsg, wsSend, sentence, LINK_DOWN, showSlot } from './core.js';
import { modal } from './modal.js';
import { expiryFrom, keyNameProblem } from './keyrules.js';
import { keyRow, secretNode } from './keyview.js';
import { btn, field, opt } from './formbits.js';
import { pinShow, hidePin } from './pinshow.js';
import { OWN_SCOPES, clientNameProblem, saveReq, keyReq } from './myclientrules.js';
import { focusBox } from './dialogkeys.js';
import { tone } from './tones.js';
import { guardNext } from './pressguard.js';

const input = (id, type, auto) => el('input', { class: 'bl-input', id, type, autocomplete: auto, spellcheck: false });

const nameIn = input('myclient-name', 'text', 'off');
nameIn.placeholder = 'Desk app';
const scopeBox = el('div', { class: 'sode__scopes', role: 'group', 'aria-labelledby': 'myclient-scopes-label' });
for (const s of OWN_SCOPES) {
  const box = el('input', 'bl-check__input');
  box.type = 'checkbox';
  box.dataset.scope = s.id;
  scopeBox.append(el('label', 'bl-check', box, el('span', 'bl-check__label', s.text)));
}
const addBtn = btn('', 'Make API client');

const who = el('select', 'bl-select');
who.id = 'myclient-key-for';
const keyName = input('myclient-key-name', 'text', 'off');
keyName.placeholder = 'Wall';
const keyExp = input('myclient-key-expires', 'date', 'off');
const pinIn = input('myclient-pin', 'password', 'current-password');
pinIn.inputMode = 'numeric';
const keyBtn = btn('bl-btn--ok', 'Make key');
// A key needs a client: the key fields wait until there is one.
const keyFirst = el('p', 'bl-hint sode__hint sode__keys-first', 'Make an API client first.');
const keyBox = el(
  'div',
  { class: 'sode__keys-new', hidden: true },
  field('myclient-key-for', 'For', el('span', 'bl-select-wrap', who)),
  field('myclient-key-name', 'Key name', keyName),
  field('myclient-key-expires', 'Expires (optional)', keyExp),
  field('myclient-pin', 'Your PIN', pinShow(pinIn)),
  el('div', null, keyBtn),
);

const list = el('div', 'sode__key-list');
const shown = el('div');
const note = el('div', { class: `${tone('error', 'note')} sode__keys-note`, role: 'alert' });

const dlg = modal({
  titleId: 'myclients-title',
  docs: 'apiKeys',
  title: 'My API clients',
  cls: 'bl-modal--md sode__filters sode__keys-dlg',
  barRoom: true,
  body: [
    list,
    shown,
    el('h3', 'bl-section__title sode__profiles-h', 'Make an API client'),
    el(
      'div',
      'sode__keys-new',
      field('myclient-name', 'Name', nameIn),
      el('div', 'bl-field sode__field', el('span', { class: 'bl-field__label sode__field-label', id: 'myclient-scopes-label' }, 'API scopes'), scopeBox),
      el('div', null, addBtn),
    ),
    el('h3', 'bl-section__title sode__profiles-h', 'Make a key'),
    keyFirst,
    keyBox,
  ],
  foot: [note, btn('bl-btn--outline', 'Close', () => closeClients())],
  onEsc: () => closeClients(),
});

let isOpen = false;
let back = null;
let saveSeq = 0;
let keySeq = 0;
let listSeq = 0;
let mine = [];
const say = (text) => {
  note.textContent = sentence(text);
  showSlot(note, !!text);
};
say('');
const send = (m) => wsSend(m) || (say(LINK_DOWN), false);
const load = () => send({ t: 'myClients', id: ++listSeq });

function closeClients() {
  isOpen = false;
  shown.replaceChildren(); // the one-time key goes with the dialog
  for (const i of [nameIn, keyName, keyExp, pinIn]) i.value = '';
  hidePin(pinIn);
  say('');
  saveSeq++;
  keySeq++;
  addBtn.disabled = keyBtn.disabled = false;
  dlg.hide();
  if (back?.isConnected) back.focus({ preventScroll: true });
}

const scopeText = (ids) =>
  OWN_SCOPES.filter((s) => ids.includes(s.id))
    .map((s) => s.text)
    .join(', ') || 'No scopes';

// Remove deletes the client and its keys at once, so it asks two times, as Revoke does (keyview.js).
function removeBtn(onRemove) {
  const rm = btn('bl-btn--ghost bl-btn--sm sode__two-press', 'Remove');
  rm.addEventListener('click', (e) => {
    if (!rm.dataset.armed) {
      guardNext(e);
      rm.dataset.armed = '1';
      rm.textContent = 'Confirm remove';
      rm.classList.replace('bl-btn--ghost', 'bl-btn--danger');
      return;
    }
    rm.disabled = true;
    onRemove();
  });
  rm.addEventListener('blur', () => {
    rm.dataset.armed = '';
    rm.textContent = 'Remove';
    rm.classList.replace('bl-btn--danger', 'bl-btn--ghost');
  });
  return rm;
}

onMsg('myClientsResult', (m) => {
  if (m.id !== listSeq || !isOpen) return;
  if (!m.ok) return say(m.err || 'Sign in to see your API clients.');
  mine = m.clients.map((c) => c.name);
  const keep = who.value;
  who.replaceChildren(...mine.map((n) => opt(n, n)));
  if (mine.includes(keep)) who.value = keep;
  keyBtn.disabled = !mine.length;
  keyBox.hidden = !mine.length;
  keyFirst.hidden = !!mine.length;
  const now = Date.now();
  list.replaceChildren(
    ...(m.clients.length
      ? m.clients.flatMap((c) => [
          el(
            'div',
            'sode__keys-owner',
            el('strong', null, c.name),
            el('span', 'bl-hint sode__hint', scopeText(c.scopes)),
            removeBtn(() => send({ t: 'myClientDelete', id: ++listSeq, name: c.name })),
          ),
          ...m.keys
            .filter((k) => k.owner.name.toLowerCase() === c.name.toLowerCase())
            .map((k) => keyRow(k, now, () => send({ t: 'myClientKeyRevoke', keyId: k.id, id: ++listSeq }))),
        ])
      : [el('div', 'bl-empty sode__empty', el('p', 'bl-empty__msg', 'No API clients. Press Make API client to make one.'))]),
  );
});
for (const t of ['myClientDeleteResult', 'myClientKeyRevokeResult'])
  onMsg(t, (m) => {
    if (!isOpen) return;
    if (!m.ok) say(m.err);
    load();
  });

addBtn.addEventListener('click', () => {
  say('');
  const problem = clientNameProblem(nameIn.value, mine);
  if (problem) return say(problem);
  const scopes = [...scopeBox.querySelectorAll('input:checked')].map((i) => i.dataset.scope);
  if (send(saveReq({ name: nameIn.value, scopes, id: ++saveSeq }))) addBtn.disabled = true;
});
onMsg('myClientSaveResult', (m) => {
  if (m.id !== saveSeq || !isOpen) return;
  addBtn.disabled = false;
  if (!m.ok) return say(m.err);
  nameIn.value = '';
  for (const i of scopeBox.querySelectorAll('input')) i.checked = false;
  load();
});

keyBtn.addEventListener('click', () => {
  say('');
  if (!who.value) return;
  const problem = keyNameProblem(keyName.value);
  if (problem) return say(problem);
  if (!pinIn.value) return say('Enter your PIN.');
  const exp = expiryFrom(keyExp.value, Date.now());
  if (exp.error) return say(exp.error);
  if (send(keyReq({ client: who.value, name: keyName.value, pin: pinIn.value, expires: exp.ms, id: ++keySeq }))) keyBtn.disabled = true;
});
onMsg('myClientKeyResult', (m) => {
  if (m.id !== keySeq || !isOpen) return;
  keyBtn.disabled = false;
  pinIn.value = '';
  if (!m.ok) return say(m.err);
  keyName.value = keyExp.value = '';
  shown.replaceChildren(secretNode(m.key));
  load();
});

on('openClients', () => {
  back = document.activeElement;
  isOpen = true;
  shown.replaceChildren();
  say('');
  load();
  dlg.show();
  focusBox(dlg.dialog);
});
on('wsclose', () => {
  if (!isOpen || !(addBtn.disabled || keyBtn.disabled)) return;
  addBtn.disabled = keyBtn.disabled = false;
  say(LINK_DOWN);
});
on('access', (L) => isOpen && !L.user && closeClients());
