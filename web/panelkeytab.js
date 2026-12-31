// The Link with key tab of the Share modal (panelshare.js). Server side: internal/app/panelkey.go.
import { el, icon, commitLook, whyTip } from './core.js';
import { btn, check, field } from './formbits.js';
import { confirmBox } from './confirmbox.js';
import { qrNode, secretNode } from './keyview.js';
import { question } from './modal.js';
import {
  MODES,
  CONFIRM_TEXT,
  SESSION_WARNING,
  SESSION_NEXT,
  PUBLIC_KEY_NOTE,
  PUBLIC_NEXT,
  keyTabMuted,
  maskLink,
  makeAction,
  confirmKind,
  instanceCheck,
  INSTANCE_MAX,
  keyRow,
  parseNetworks,
  networksText,
  networksChanged,
} from './panelkeyrules.js';
import { linkFor } from './panellink.js';
import { linkBase, shareHostField } from './sharehost.js';
import { linkRow } from './panellinkrow.js';
import { isPublic } from './panelsrules.js';

const COPIED_MS = 2000;
const REFRESH_MS = 5000; // how often the list asks again, so Online follows the instances
const FAIL = Symbol('failed'); // a call that said why in the note

export function keyTab({ panel, api }) {
  const root = el('div', 'sode-ov__keytab');
  const tab = { id: 'key', text: 'Link with key', panel: root };
  if (keyTabMuted(panel)) {
    // Greyed, still readable: a Session panel has no key, and a Public panel's plain link needs none.
    tab.muted = true;
    const pub = isPublic(panel);
    root.append(
      el('p', 'bl-hint sode__hint', pub ? PUBLIC_KEY_NOTE : SESSION_WARNING),
      linkRow(panel),
      el('p', 'bl-hint sode__hint', pub ? PUBLIC_NEXT : SESSION_NEXT),
    );
    return tab;
  }

  let mode = 'key';
  let kioskLink = false;
  let keys = [];
  let max = 20;
  let made = null; // {name, secret, mode, link}: held only while this modal is open
  let revealed = false;
  let busy = false;

  const note = el('p', 'bl-hint sode__hint');
  note.setAttribute('role', 'status');
  const say = (text) => {
    note.textContent = text;
  };

  const status = el('p', 'bl-hint sode__hint');
  const list = el('ul', 'sode-ov__keys');
  const modes = el('div', 'bl-btn-group sode-ov__keymodes');
  modes.setAttribute('role', 'radiogroup');
  modes.setAttribute('aria-label', 'Kind of link');
  const actions = el('div', 'sode-ov__keyrow');
  const guard = confirmBox(root);
  guard.node.classList.add('bl-panel');
  const linkBox = el('div', 'sode-ov__keylink');
  const nameIn = el('input', 'bl-input');
  nameIn.id = 'key-instance';
  nameIn.autocomplete = 'off';
  nameIn.maxLength = INSTANCE_MAX;
  nameIn.addEventListener('input', () => {
    guard.cancel();
    paintTop();
  });
  const nameBox = field('key-instance', 'Instance name', nameIn, 'A name for this instance, for example Lobby tablet.');
  const check1 = () => instanceCheck(nameIn.value, keys, max);

  function paintList() {
    const now = Date.now();
    list.replaceChildren(
      ...keys.map((k) => {
        const row = keyRow(k, now);
        const rotate = btn('bl-btn--sm', 'Rotate', () => {
          nameIn.value = k.name;
          mode = 'key';
          paintTop();
          ask('rotate', () => makeLink(k.name, false));
        });
        rotate.hidden = !!k.setup;
        rotate.disabled = busy;
        const revoke = btn('bl-btn--sm', 'Revoke', () => ask('revoke', () => revokeKey(k.name)));
        revoke.disabled = busy;
        rotate.setAttribute('aria-label', `Rotate ${k.name}`);
        revoke.setAttribute('aria-label', `Revoke ${k.name}`);
        return el(
          'li',
          'bl-panel sode-ov__keyitem',
          el('span', 'sode-ov__keyname', el('strong', null, k.name), el('span', 'bl-text-muted sode-ov__muted', ` ${row.state.text}`)),
          el('span', 'bl-text-muted sode-ov__muted', `${row.created}. ${row.used}.`),
          el('span', 'sode-ov__keyrow', rotate, revoke),
        );
      }),
    );
  }

  function paintTop() {
    status.replaceChildren(`${keys.length} instances of ${max} at most`);
    modes.replaceChildren(
      ...MODES.flatMap(([m, text]) => {
        const r = el('input', 'bl-btn-check');
        r.type = 'radio';
        r.name = 'key-mode';
        r.id = `key-mode-${m}`;
        r.dataset.mode = m;
        r.checked = mode === m;
        const l = el('label', 'bl-btn sode-ov__keymode', text);
        l.htmlFor = r.id;
        return [r, l];
      }),
    );
    const c = check1();
    const act = makeAction(mode, c.held);
    const make = btn(c.held && mode === 'key' ? '' : 'bl-btn--ok', act.label, () =>
      act.confirm ? ask(confirmKind(mode, 'make'), () => makeLink(c.name, mode === 'setup')) : makeLink(c.name, mode === 'setup'),
    );
    make.disabled = busy || !!c.error;
    // With a name the hint beside it says why; with none, the tip does.
    whyTip(make, !busy && c.error && !nameIn.value ? c.error : '');
    actions.replaceChildren(make);
    if (c.error && nameIn.value) actions.append(el('span', 'bl-hint sode__hint', c.error));
    panel.hasKey = keys.some((k) => !k.setup);
  }

  modes.addEventListener('change', (e) => {
    mode = e.target.dataset.mode;
    guard.cancel();
    say('');
    paintTop();
    modes.querySelector(`[data-mode="${mode}"]`).focus();
  });

  function ask(kind, run) {
    const verb = kind === 'revoke' ? 'Revoke' : kind === 'setup' ? 'Replace the key' : 'Rotate';
    // Each one stops the old key for good, so it is the kit's cannot-undo button.
    guard.ask(CONFIRM_TEXT, verb, 'bl-btn--danger').then((ok) => (ok ? run() : paintTop()));
  }

  async function call(path, init) {
    busy = true;
    paintTop();
    paintList();
    say('');
    try {
      return await api(path, init);
    } catch (e) {
      say(e.message);
      return FAIL;
    } finally {
      busy = false;
      paintTop();
      paintList();
      syncNets();
    }
  }
  async function loadKeys() {
    try {
      const res = await api(`api/v1/panels/${panel.id}/keys`);
      keys = res.keys;
      max = res.max;
    } catch (e) {
      say(e.message);
    }
    paintTop();
    paintList();
  }
  const timer = setInterval(() => (root.isConnected ? !busy && loadKeys() : clearInterval(timer)), REFRESH_MS);

  const buildLink = (kiosk = false) => linkFor(panel, { [made.mode === 'setup' ? 'setup' : 'key']: made.secret, instance: made.name, kiosk, base: linkBase() });
  async function makeLink(name, setup) {
    const res = await call(`api/v1/panels/${panel.id}/key`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ instance: name, setup }),
    });
    if (res === FAIL) return;
    made = { name: res.instance, secret: res.key || res.setup, mode: setup ? 'setup' : 'key' };
    made.link = buildLink(kioskLink);
    revealed = false;
    await loadKeys();
    paintLink();
    if (!setup) showKey(made.name, res.key);
    say(setup ? `${made.name}: old key ended. Open the link on that device.` : res.rotated ? `${made.name} rotated.` : `Link made for ${made.name}.`);
  }
  async function revokeKey(name) {
    if ((await call(`api/v1/panels/${panel.id}/key?instance=${encodeURIComponent(name)}`, { method: 'DELETE' })) === FAIL) return;
    if (made?.name.toLowerCase() === name.toLowerCase()) made = null;
    await loadKeys();
    paintLink();
    say(`Revoked ${name}.`);
  }

  // Removed on close, so the secret lives no longer than the modal; a Lock closes it too.
  function showKey(name, secret) {
    const closeBtn = btn('bl-btn--outline', 'Close', () => q.close(null));
    const q = question({
      back: document.activeElement,
      titleId: 'key-show-title',
      title: `API key for ${name}`,
      cls: 'bl-modal--md sode-ov__keyshow',
      body: [
        el('p', 'bl-hint sode__hint', 'The link already holds this key. Use the key on its own where an app asks for one, in an Authorization: Bearer header.'),
        secretNode(secret),
      ],
      foot: [closeBtn],
    });
    closeBtn.focus();
  }

  function paintLink() {
    linkBox.replaceChildren();
    if (!made) return;
    const input = el('input', 'bl-input bl-text-mono sode__secret-key');
    input.readOnly = true;
    input.spellcheck = false;
    input.value = revealed ? made.link : maskLink(made.link);
    input.setAttribute('aria-label', made.mode === 'setup' ? `Setup link for ${made.name}` : `Link for ${made.name}`);
    input.addEventListener('focus', () => revealed && input.select());
    const reveal = check('Show link', {
      checked: revealed,
      onChange: (on) => {
        revealed = on;
        paintLink();
      },
    });
    const copy = el('button', 'bl-btn', icon('copy'), 'Copy link');
    copy.type = 'button';
    copy.addEventListener('click', async () => {
      try {
        await navigator.clipboard.writeText(made.link);
        say('Copied.');
        setTimeout(() => say(''), COPIED_MS);
      } catch {
        revealed = true;
        paintLink();
        linkBox.querySelector('.sode__secret-key').select();
        say('Copy failed. The link is selected: copy it by hand.');
      }
    });
    const view = el('div', 'bl-btn-group');
    view.setAttribute('role', 'radiogroup');
    view.setAttribute('aria-label', 'How the link opens');
    view.replaceChildren(
      ...[
        ['regular', 'Regular'],
        ['kiosk', 'Kiosk'],
      ].flatMap(([v, text]) => {
        const r = el('input', 'bl-btn-check');
        r.type = 'radio';
        r.name = 'key-view';
        r.id = `key-view-${v}`;
        r.dataset.view = v;
        r.checked = (v === 'kiosk') === kioskLink;
        const l = el('label', 'bl-btn', text);
        l.htmlFor = r.id;
        return [r, l];
      }),
    );
    view.addEventListener('change', (e) => {
      kioskLink = e.target.dataset.view === 'kiosk';
      made.link = buildLink(kioskLink);
      paintLink();
      linkBox.querySelector(`[data-view="${kioskLink ? 'kiosk' : 'regular'}"]`).focus();
    });
    const host = shareHostField(() => {
      made.link = buildLink(kioskLink);
      paintLink();
    });
    linkBox.append(
      el('p', 'bl-hint sode__hint', `Link for ${made.name}. Shown one time.`),
      el('div', 'sode__secret-row', input, reveal.label),
      view,
      el('div', 'sode-ov__keyrow', copy),
      ...(host ? [host] : []),
    );
    if (revealed) {
      const qr = qrNode(made.link);
      linkBox.append(qr || el('p', 'bl-hint sode__hint', 'Too long for a QR code.'));
    }
  }

  const nets = el('textarea', 'bl-textarea');
  nets.id = 'key-networks';
  nets.rows = 2;
  nets.spellcheck = false;
  nets.placeholder = '192.168.1.0/24';
  nets.value = networksText(panel.clientNetworks);
  const netSave = btn('', 'Save networks', async () => {
    const res = await call(`api/v1/panels/${panel.id}/networks`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ networks: parseNetworks(nets.value) }),
    });
    if (res === FAIL) return;
    panel.clientNetworks = res.networks;
    nets.value = networksText(res.networks);
    syncNets();
    say(res.networks.length ? 'Saved. Every key works only from these networks.' : 'Saved. Keys work from any address.');
  });
  // Amber only while the list has edits to save (kit GUIDE.md: bl-btn--commit applies unsaved changes).
  const syncNets = () => {
    const changed = networksChanged(panel.clientNetworks, nets.value);
    netSave.disabled = busy || !changed;
    whyTip(netSave, !busy && !changed ? 'No changes to save.' : '');
    commitLook(netSave, changed);
  };
  nets.addEventListener('input', syncNets);
  const netBox = el(
    'div',
    'sode-ov__keynets',
    Object.assign(el('label', null, 'Allowed networks'), { htmlFor: 'key-networks' }),
    el('span', 'bl-hint sode__hint', 'One on each line. Empty lets all addresses in.'),
    nets,
    netSave,
  );

  root.append(status, list, el('h3', 'sode-side__h', 'New link'), nameBox, modes, actions, guard.node, linkBox, netBox, note);
  paintTop();
  paintList();
  syncNets();
  loadKeys();
  return tab;
}
