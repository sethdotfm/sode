// The Presets strip above History in both layouts ([data-presets]). It has a chip for each Preset key (GLOSSARY.md)
// that has a preset, in key order. Then More opens the Presets popup (Ctrl+G). The person's own key wins, per key
// (presetkeystore.js stripChips). Each chip always shows its digit. Alt+1-9 (presetkeys.js) open the same presets.
//
// A chip asks for the preset's take Confirm (fire), and with Shift it fills the boxes (fillBoxes). A chip outside the
// Rights shows No access and opens the Palette on its why (explainRow), with Step in or Approval.

import { el, on, emit, icon, setTip, routerData } from './core.js';
import { keyLabel, ariaKeys } from './keys.js';
import { presetPlan, planBlocked, takePreview } from './plans.js';
import { previewModel } from './previewrules.js';
import { parseLevels } from './levelview.js';
import { paletteRows, explainRow } from './palette.js';
import { stripChips, presetOfRef } from './presetkeystore.js';
import { fire, fillBoxes } from './presets.js';
import { statusBadge, presetStatus } from './brokenview.js';
import { tone } from './tones.js';

const NO_ACCESS = 'No access';

// The Palette row of a reference: its why for No access.
const rowOf = (ref) => paletteRows().find((r) => r.key === ref);

// The key's chip as it is now: { key, preset (the preset), state } or null.
export function chipAt(key) {
  const c = stripChips()[key - 1];
  const p = c && presetOfRef(c.preset);
  return p ? { key, state: c.state, preset: p, ref: c.preset } : null;
}

// fill: Shift-click or Alt+Shift+1-9. Nothing happens on a key with no chip.
export function openKey(key, fill = false) {
  const c = chipAt(key);
  if (!c) return;
  if (c.state === 'noAccess') {
    if (fill) return;
    const row = rowOf(c.ref);
    return row && explainRow(row);
  }
  if (fill) fillBoxes(c.preset.scope, c.preset.name);
  else fire(c.preset.scope, c.preset.name);
}

// The chip tip is the preview table as lines of text: the name, the head line, then a line for each row.
const TIP_ROWS = 8;
const text = (x) => (x == null ? '' : typeof x === 'string' ? x : x.textContent || '');
const names = (groups) => (groups || []).map((g) => text(g.show)).join(', ');
function rowLine(r) {
  const dst = r.dst?.label || text(r.dstShow);
  if (r.state === 'out') return `${dst}: left out, ${r.reason}`;
  if (r.state === 'there') return `${dst}: already has ${names(r.will)}`;
  return `${dst}: ${names(r.now) || 'not known'}, will get ${names(r.will)}`;
}
function previewTip(c) {
  const head = `${c.preset.name} (${keyLabel(`alt+${c.key}`)})`;
  if (c.state === 'noAccess') return `${head}\n${NO_ACCESS}: ${rowOf(c.ref)?.access?.why || 'outside your Rights'}`;
  if (!routerData('').srcBy.size) return `${head}\nRouter names not read yet.`;
  const plan = presetPlan(c.preset, parseLevels('') || []);
  const m = previewModel(takePreview(plan, planBlocked(plan).prot));
  const rows = m.rows.slice(0, TIP_ROWS).map(rowLine);
  if (m.rows.length > TIP_ROWS) rows.push(`${m.rows.length - TIP_ROWS} more`);
  return [head, m.head, ...rows].join('\n');
}

function chip(c) {
  const off = c.state === 'noAccess';
  const b = el(
    'button',
    {
      type: 'button',
      // sode-chip--preset: the Preset color as its role strip, when one is set (sodecolors.css).
      class: `bl-btn sode-chip sode__set sode-chip--preset${off ? ' bl-text-disabled sode__set--off' : ''}`,
      'data-preset-key': c.key,
      'data-state': c.state,
      'aria-keyshortcuts': ariaKeys(`alt+${c.key}`),
    },
    el('kbd', { class: 'sode__chip-key', 'aria-hidden': 'true' }, String(c.key)),
    c.preset.name,
  );
  if (off) b.append(el('span', `${tone('info', 'badge')} sode__status-badge`, NO_ACCESS));
  const broken = statusBadge(presetStatus(c.preset).status);
  if (broken) b.append(broken);
  // Names change (a re-read, a late load): the tip is worked out when the pointer or focus arrives.
  const tip = () => setTip(b, previewTip(chipAt(c.key) || c));
  b.addEventListener('pointerenter', tip);
  b.addEventListener('focus', tip);
  b.addEventListener('click', (e) => openKey(c.key, e.shiftKey));
  return b;
}

export function renderStrips() {
  const chips = stripChips()
    .map((c) => c && chipAt(c.key))
    .filter(Boolean);
  for (const box of document.querySelectorAll('[data-presets]')) {
    // More is outside the run, which scrolls sideways: a narrow window never hides it.
    const more = el('button', { type: 'button', class: 'bl-btn sode__chipbtn sode__presets-all', 'aria-haspopup': 'dialog' }, icon('list'), 'More');
    setTip(more, document.documentElement.dataset.blLayout === 'phone' ? '' : `All presets (${keyLabel('mod+g')})`);
    more.addEventListener('click', () => emit('presetPopup'));
    // The main page's strip is a section with the kit's rule and title, as History is under it. The phone keeps the kit's
    // caption.
    const head = box.closest('#patch-view') ? el('h2', 'bl-section__title sode__label', 'Presets') : el('span', 'bl-label sode__label', 'Presets');
    const empty = el('p', 'bl-empty sode__sets-empty', el('span', 'bl-empty__msg', 'No preset keys. Save a preset to give it a key.'));
    const run = el('div', 'sode__sets-run', ...chips.map(chip));
    box.replaceChildren(head, el('div', 'sode__sets', chips.length ? run : empty, more));
  }
}

for (const ev of ['presetKeys', 'presets', 'names', 'access']) on(ev, renderStrips);
renderStrips();
