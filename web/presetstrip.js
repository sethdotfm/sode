// The Presets strip above History in both layouts ([data-presets]). It has a chip for each of the first nine presets
// on the strip, in the person's strip order (presetorder.js stripChips). Then More opens the Presets dialog (Ctrl+G).
// A preset outside the person's Rights takes no place. Each chip shows its digit, and Alt+1-9
// (presetkeys.js) open the same presets. The person drags the order in the dialog.
//
// A chip asks for the preset's take Confirm (fire), and with Shift it fills the boxes (fillBoxes).

import { el, on, emit, icon, setTip } from './core.js';
import { keyLabel, ariaKeys } from './keys.js';
import { presetPlan, planBlocked, takePreview } from './plans.js';
import { previewModel } from './previewrules.js';
import { parseLevels } from './levelview.js';
import { presetNamesRead } from './presetstore.js';
import { stripChips } from './presetorder.js';
import { fire, fillBoxes } from './presets.js';
import { statusBadge, presetStatus } from './brokenview.js';
import { onMyRights } from './editorrights.js';

// The key's chip as it is now: { key, preset, ref } or null.
export const chipAt = (key) => stripChips().find((c) => c.key === key) || null;

// fill: Shift-click or Alt+Shift+1-9. Nothing happens on a key with no chip.
export function openKey(key, fill = false) {
  const c = chipAt(key);
  if (!c) return;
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
  if (!presetNamesRead(c.preset)) return `${head}\nRouter names not read yet.`;
  const plan = presetPlan(c.preset, parseLevels('') || []);
  const m = previewModel(takePreview(plan, planBlocked(plan).prot));
  const rows = m.rows.slice(0, TIP_ROWS).map(rowLine);
  if (m.rows.length > TIP_ROWS) rows.push(`${m.rows.length - TIP_ROWS} more`);
  return [head, m.head, ...rows].join('\n');
}

// phone: a name that has no room ends in an ellipsis.
function chip(c, phone) {
  const b = el(
    'button',
    {
      type: 'button',
      // sode-chip--preset: the Preset color as its role strip, when one is set (sodecolors.css).
      class: 'bl-btn sode-chip sode__set sode-chip--preset',
      'data-preset-key': c.key,
      'aria-keyshortcuts': ariaKeys(`alt+${c.key}`),
    },
    el('kbd', { class: 'sode__chip-key', 'aria-hidden': 'true' }, String(c.key)),
    phone ? el('span', 'bl-truncate', c.preset.name) : c.preset.name,
  );
  const broken = statusBadge(presetStatus(c.preset).status);
  if (broken) b.append(broken);
  // Names change (a re-read, a late load): the tip is worked out when the pointer or focus arrives.
  const tip = () => setTip(b, previewTip(chipAt(c.key) || c));
  b.addEventListener('pointerenter', tip);
  b.addEventListener('focus', tip);
  b.addEventListener('click', (e) => openKey(c.key, e.shiftKey));
  return b;
}

// The person's presets come after the sign-in, before myRights.
let known = false;
onMyRights((rights) => {
  if (known || !rights) return;
  known = true;
  renderStrips();
});

export function renderStrips() {
  const chips = stripChips();
  for (const box of document.querySelectorAll('[data-presets]')) {
    // More is outside the run, which scrolls sideways: a narrow window never hides it.
    const more = el('button', { type: 'button', class: 'bl-btn sode__chipbtn sode__presets-all', 'aria-haspopup': 'dialog' }, icon('list'), 'More');
    setTip(more, document.documentElement.dataset.blLayout === 'phone' ? '' : `Presets (${keyLabel('mod+g')})`);
    more.addEventListener('click', () => emit('presetsOpen'));
    // The main page's strip is a section with the kit's rule and title, as History is under it. The phone keeps the kit's
    // caption.
    const phone = !box.closest('#patch-view');
    const head = !phone ? el('h2', 'bl-section__title sode__label', 'Presets') : el('span', 'bl-label sode__label', 'Presets');
    // One line at each width: a second line would move More when the first preset comes.
    const none = phone ? 'No presets yet.' : 'No presets yet. Press More to make one.';
    const empty = el('p', 'bl-empty sode__sets-empty', el('span', 'bl-empty__msg', known ? none : '\u00a0'));
    const run = el('div', 'sode__sets-run', ...chips.map((c) => chip(c, phone)));
    box.replaceChildren(head, el('div', 'sode__sets', chips.length ? run : empty, more));
  }
}

for (const ev of ['presetOrder', 'names']) on(ev, renderStrips);
renderStrips();
