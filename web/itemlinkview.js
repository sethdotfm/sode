import { el, S } from './core.js';
import { labeled } from './widgets.js';
import { qrNode } from './keyview.js';
import { linkBase } from './sharehost.js';
import { presetLink } from './itemlink.js';

const COPIED_MS = 2000;

export function itemLinkBox() {
  const input = el('input', 'bl-input sode-well sode__code');
  input.readOnly = true;
  input.spellcheck = false;
  input.setAttribute('aria-label', 'Item link');
  input.addEventListener('focus', () => input.select());
  const status = el('span', 'bl-status');
  status.setAttribute('role', 'status');
  const copy = el('button', 'bl-btn bl-btn--outline sode-btn--fill', 'Copy link');
  copy.type = 'button';
  const qrBox = el('div', 'sode__itemlink-qr');
  const box = el('div', 'sode__itemlink', el('div', 'sode__itemlink-row', labeled('Item link', input), copy, status), qrBox);
  box.hidden = true;
  let timer = 0;
  const copiedOff = () => {
    clearTimeout(timer);
    copy.classList.remove('sode-btn--primary');
    copy.classList.add('bl-btn--outline', 'sode-btn--fill');
    copy.textContent = 'Copy link';
    copy.style.minWidth = '';
  };
  copy.addEventListener('click', async () => {
    try {
      await navigator.clipboard.writeText(input.value);
    } catch {
      input.select();
      copiedOff();
      return status.replaceChildren('Copy failed: link selected.');
    }
    status.replaceChildren();
    clearTimeout(timer);
    copy.style.minWidth = `${copy.offsetWidth}px`; // keeps Copy link's width
    copy.classList.remove('bl-btn--outline', 'sode-btn--fill');
    copy.classList.add('sode-btn--primary');
    copy.textContent = 'Copied';
    timer = setTimeout(copiedOff, COPIED_MS);
  });
  return {
    box,
    // A preset of this install; This browser presets have no Item link.
    showPreset(id) {
      // The main page has no <base>, so its base URI holds the address's own query and fragment.
      input.value = presetLink(new URL('./', linkBase()).href, id, S.installUid);
      const qr = qrNode(input.value, 'QR code of the Item link');
      qrBox.replaceChildren(qr || el('p', 'sode__hint', 'Too long for a QR code.'));
      status.replaceChildren();
      copiedOff();
      box.hidden = false;
      input.select();
    },
  };
}
