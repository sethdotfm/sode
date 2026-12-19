// Links and QR codes made on a page opened as localhost are useless on a phone. This swaps in the address other
// devices use, typed one time and kept in this browser (`sode-share-host`). The rules are in sharehostrules.js.
import { el } from './core.js';
import { isLoopback, parseShareHost, shareBase } from './sharehostrules.js';

const KEY = 'sode-share-host';
function storedShareHost() {
  try {
    return localStorage.getItem(KEY) || '';
  } catch {
    return ''; // blocked storage only costs the memory of the address
  }
}

function keepShareHost(text) {
  try {
    if (text) localStorage.setItem(KEY, text);
    else localStorage.removeItem(KEY);
  } catch {
    // see storedShareHost
  }
}

export const linkBase = () => shareBase(document.baseURI, storedShareHost());

// A field above a link for a page opened as localhost, or null elsewhere. onChange runs after a valid address or a clear.
export function shareHostField(onChange) {
  if (!isLoopback(location.hostname)) return null;
  const input = el('input', 'bl-input');
  input.id = 'share-host';
  input.autocomplete = 'off';
  input.spellcheck = false;
  input.placeholder = '192.168.1.20:8080';
  input.value = storedShareHost();
  const note = el('span', 'bl-hint sode__hint');
  note.setAttribute('role', 'status');
  const show = () => {
    note.textContent = input.value && !parseShareHost(input.value, location.protocol) ? 'That is not an address another device can reach.' : '';
  };
  show();
  input.addEventListener('input', () => {
    show();
    if (input.value.trim() === '' || parseShareHost(input.value, location.protocol)) {
      keepShareHost(input.value.trim());
      onChange();
    }
  });
  return el(
    'div',
    'sode__field',
    Object.assign(el('label', null, 'Address of Sode for other devices'), { htmlFor: 'share-host' }),
    el('span', 'bl-hint sode__hint', 'The link and the QR code use this address. Empty uses the address of this page.'),
    input,
    note,
  );
}
