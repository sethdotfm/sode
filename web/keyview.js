// DOM pieces shared by the key lists: one key's row, the one-time key display with Copy and a QR code.
// Nothing here is stored. Rules: keyrules.js. QR encoder: qr.js.

import { el, icon } from './core.js';
import { keyFacts } from './keyrules.js';
import { scopesText } from './assistantrules.js';
import { aiBadge } from './aibadge.js';
import { qrMatrix, qrPath } from './qr.js';
import { tone } from './tones.js';
import { guardNext } from './pressguard.js';

const SVG = 'http://www.w3.org/2000/svg';

// Black on white in both themes, set as attributes and not tokens. A camera needs the contrast,
// and the quiet zone must stay light under a dark page.
export function qrNode(text, label = 'QR code of the key') {
  let m;
  try {
    m = qrMatrix(text);
  } catch {
    return null;
  }
  const { d, box } = qrPath(m);
  const svg = document.createElementNS(SVG, 'svg');
  svg.setAttribute('viewBox', `0 0 ${box} ${box}`);
  svg.setAttribute('class', 'sode__qr');
  svg.setAttribute('role', 'img');
  svg.setAttribute('aria-label', label);
  svg.setAttribute('shape-rendering', 'crispEdges');
  const bg = document.createElementNS(SVG, 'rect');
  for (const [k, v] of [
    ['width', box],
    ['height', box],
    ['fill', '#ffffff'],
  ])
    bg.setAttribute(k, v);
  const path = document.createElementNS(SVG, 'path');
  path.setAttribute('d', d);
  path.setAttribute('fill', '#000000');
  svg.append(bg, path);
  return svg;
}

async function copyText(text, field) {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    if (field.select) field.select();
    else getSelection().selectAllChildren(field);
    try {
      return document.execCommand('copy');
    } catch {
      return false;
    }
  }
}

// field with its Copy button. The result has its own line, which keeps its room, so Copy does not move.
export function copyRow(text, field, { id, what }) {
  const say = el('span', { class: 'bl-hint sode__hint', role: 'status' }, '\u00a0');
  const copy = el('button', { class: 'bl-btn bl-btn--sm', type: 'button', id }, icon('copy'), 'Copy');
  copy.addEventListener('click', async () => {
    say.textContent = (await copyText(text, field)) ? 'Copied.' : `Copy failed: ${what} selected.`;
  });
  return [el('div', 'sode__secret-row', field, copy), say];
}

// The key, shown one time. Nothing keeps it: drop the node and it is gone.
export function secretNode(secret) {
  const field = el('input', 'bl-input bl-text-mono sode__secret-key');
  field.readOnly = true;
  field.value = secret;
  field.spellcheck = false;
  field.setAttribute('aria-label', 'API key');
  field.addEventListener('focus', () => field.select());
  const qr = qrNode(secret);
  return el(
    'div',
    'sode__secret',
    el('p', tone('warn', 'note'), 'Copy this key now. Sode does not show it again.'),
    ...copyRow(secret, field, { what: 'key' }),
    ...(qr ? [qr] : []),
  );
}

// One key. onRevoke is armed by a first press, as the Remove button of a user is.
export function keyRow(k, now, onRevoke) {
  const f = keyFacts(k, now);
  const rm = el('button', 'bl-btn bl-btn--ghost bl-btn--sm sode__two-press', 'Revoke');
  rm.type = 'button';
  const disarm = () => {
    rm.dataset.armed = '';
    rm.textContent = 'Revoke';
    rm.classList.remove('bl-btn--danger');
    rm.classList.add('bl-btn--ghost');
  };
  rm.addEventListener('click', (e) => {
    if (!rm.dataset.armed) {
      guardNext(e);
      rm.dataset.armed = '1';
      rm.textContent = 'Confirm revoke';
      rm.classList.replace('bl-btn--ghost', 'bl-btn--danger');
      return;
    }
    rm.disabled = true;
    onRevoke(k);
  });
  rm.addEventListener('blur', disarm);
  const facts = `Created ${f.created}, ${f.used}, ${f.expires}.`;
  const name = k.assistant
    ? el('span', 'sode__key-name', el('strong', null, f.name), aiBadge('', 'Assistant key, for an AI assistant'))
    : el('strong', null, f.name);
  return el(
    'div',
    'sode__key-row',
    el(
      'div',
      'sode__key-main',
      name,
      el('span', f.expired ? 'bl-hint sode__hint sode__error-text' : 'bl-hint sode__hint', facts),
      k.assistant ? el('span', 'bl-hint sode__hint', `Scopes: ${scopesText(k.scopes)}.`) : null,
    ),
    rm,
  );
}
