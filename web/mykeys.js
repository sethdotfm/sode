// My API keys. A key acts as its user and ends with a PIN change (ADR 0003). Sode shows it one time and does not keep it.

import { el, on, onMsg, wsSend, sentence, LINK_DOWN, showSlot } from './core.js';
import { modal } from './modal.js';
import { createReq, expiryFrom, keyNameProblem } from './keyrules.js';
import { keyRow, secretNode, copyRow } from './keyview.js';
import { btn, field, check } from './formbits.js';
import { ASSISTANT_SCOPES, ASSISTANT_DEFAULT, connectCommand, mcpAddress, scopesProblem } from './assistantrules.js';
import { pinShow, hidePin } from './pinshow.js';
import { focusBox } from './dialogkeys.js';
import { tone } from './tones.js';

const make = (id, type, auto) => el('input', { class: 'bl-input', id, type, autocomplete: auto, spellcheck: false });

const nameIn = make('mykey-name', 'text', 'off');
nameIn.placeholder = 'Panel 21';
const expIn = make('mykey-expires', 'date', 'off');
const pinIn = make('mykey-pin', 'password', 'current-password');
pinIn.inputMode = 'numeric';
const list = el('div', 'sode__key-list');
const shown = el('div');
const note = el('div', { class: `${tone('error', 'note')} sode__keys-note`, role: 'alert' });
const makeBtn = btn('bl-btn--ok', 'Make key');

// The command for Claude Code. It shows again with a new assistant key, since that is when the user needs it.
const address = mcpAddress(document.baseURI);
function commandNode(id) {
  const text = connectCommand(address);
  return el(
    'div',
    'sode__secret',
    el('span', 'bl-field__label sode__label', 'Command for Claude Code'),
    el(
      'span',
      'bl-hint sode__hint',
      'Make the key first. Then paste this command in a terminal and press Enter. The command waits for the key and does not show it. Paste the key and press Enter. On Windows, put the address and the key in the connector settings by hand.',
    ),
    ...copyRow(text, el('code', 'bl-code sode__command', text), { id, what: 'command' }),
  );
}

// An assistant key (ADR 0016). The scopes go back to the strict default when the dialog closes or makes a key.
const scopeChecks = ASSISTANT_SCOPES.map((s) => {
  const c = check(s.text);
  c.input.dataset.scope = s.id;
  return c;
});
const scopeGroup = el(
  'div',
  { hidden: true, id: 'mykey-assistant-scopes' },
  el(
    'div',
    'bl-field sode__field',
    el('span', { class: 'bl-field__label sode__label', id: 'mykey-scopes-label' }, 'Assistant scopes'),
    el('div', { class: 'sode__scopes', role: 'group', 'aria-labelledby': 'mykey-scopes-label' }, ...scopeChecks.map((c) => c.label)),
    el(
      'span',
      'bl-hint sode__hint',
      `Put the key and the MCP (Model Context Protocol) address ${address} in the connector settings of the AI app. Do not put the key in a chat. The Takes scope also needs Assistant takes in Settings > Access > API. No assistant key can set Protects or delete panels.`,
    ),
  ),
  commandNode('mykey-command-copy'),
);
const assistant = check('Assistant key (for an AI assistant)', { id: 'mykey-assistant', onChange: (on) => (scopeGroup.hidden = !on) });
const ticked = () => scopeChecks.filter((c) => c.input.checked).map((c) => c.input.dataset.scope);
function resetAssistant() {
  assistant.input.checked = false;
  scopeGroup.hidden = true;
  for (const c of scopeChecks) c.input.checked = ASSISTANT_DEFAULT.includes(c.input.dataset.scope);
}
resetAssistant();

const dlg = modal({
  titleId: 'mykeys-title',
  docs: 'apiKeys',
  title: 'My API keys',
  cls: 'bl-modal--md sode__filters sode__keys-dlg',
  barRoom: true,
  body: [
    el(
      'p',
      'bl-hint sode__hint',
      'A key lets another app act as you, with your rights and your Me presets. It stops working when you change your PIN. If a wall panel must work after PIN changes, give it an API client key (Settings > Manage users, API clients).',
    ),
    list,
    shown,
    el(
      'div',
      'sode__keys-new',
      field('mykey-name', 'Key name', nameIn),
      field('mykey-expires', 'Expires (optional)', expIn),
      field('mykey-pin', 'Your PIN', pinShow(pinIn)),
      assistant.label,
      scopeGroup,
    ),
  ],
  foot: [btn('bl-btn--outline', 'Close', () => closeKeys()), note, makeBtn],
  onEsc: () => closeKeys(),
});

let isOpen = false;
let back = null;
let seq = 0;
let forAssistant = false;
let listSeq = 0;
const say = (text) => {
  note.textContent = sentence(text);
  showSlot(note, !!text);
};

say('');

function load() {
  if (!wsSend({ t: 'keyListOwn', id: ++listSeq })) say(LINK_DOWN);
}

function closeKeys() {
  isOpen = false;
  shown.replaceChildren(); // the one-time key goes with the dialog
  for (const i of [nameIn, expIn, pinIn]) i.value = '';
  resetAssistant();
  hidePin(pinIn);
  say('');
  seq++;
  makeBtn.disabled = false;
  dlg.hide();
  if (back?.isConnected) back.focus({ preventScroll: true });
}

onMsg('keyListOwnResult', (m) => {
  if (m.id !== listSeq || !isOpen) return;
  if (!m.ok) return say('Sign in to see your keys.');
  const now = Date.now();
  list.replaceChildren(
    ...(m.keys.length
      ? m.keys.map((k) =>
          keyRow(k, now, () => {
            if (!wsSend({ t: 'keyRevoke', keyId: k.id, id: ++listSeq })) say(LINK_DOWN);
          }),
        )
      : [el('div', 'bl-empty sode__empty', el('p', 'bl-empty__msg', 'No API keys. Press Make key to make one.'))]),
  );
});
onMsg('keyRevokeResult', (m) => {
  if (!isOpen) return;
  if (!m.ok) say(m.err);
  load();
});

makeBtn.addEventListener('click', () => {
  say('');
  const problem = keyNameProblem(nameIn.value);
  if (problem) return say(problem);
  const scopes = assistant.input.checked ? ticked() : undefined;
  if (scopes && scopesProblem(scopes)) return say(scopesProblem(scopes));
  if (!pinIn.value) return say('Enter your PIN.');
  const exp = expiryFrom(expIn.value, Date.now());
  if (exp.error) return say(exp.error);
  const id = ++seq;
  if (!wsSend(createReq({ name: nameIn.value, pin: pinIn.value, expires: exp.ms, id, scopes }))) return say(LINK_DOWN);
  forAssistant = !!scopes;
  makeBtn.disabled = true;
});
onMsg('keyCreateResult', (m) => {
  if (m.id !== seq || !isOpen) return;
  makeBtn.disabled = false;
  pinIn.value = '';
  if (!m.ok) return say(m.err);
  nameIn.value = expIn.value = '';
  resetAssistant();
  shown.replaceChildren(secretNode(m.key), ...(forAssistant ? [commandNode('mykey-command-copy-new')] : []));
  load();
});

on('openKeys', () => {
  back = document.activeElement;
  isOpen = true;
  shown.replaceChildren();
  say('');
  load();
  dlg.show();
  focusBox(dlg.dialog);
});
on('wsclose', () => {
  if (isOpen && makeBtn.disabled) {
    makeBtn.disabled = false;
    say(LINK_DOWN);
  }
});
// A sign out forgets any key on show; a Lock closes it as Esc does.
on('access', (L) => isOpen && !L.user && closeKeys());
