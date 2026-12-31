// F1 opens the Docs in a new tab. The topic is that of the open dialog, else of the part with the focus, else of the
// page. On a panel page F1 does nothing, since a wall panel must not leave its page. The browser's own help would cover it.
import { chord } from './keys.js';
import { MODAL_OPEN } from './modal.js';
import { tone } from './tones.js';
import { pageRefusal } from './palette.js';
import { docsHref, PAGE_TOPICS } from './docsrules.js';
import { openDocs, canOffer, PAGE } from './docslink.js';

const shown = (n) => n.getClientRects().length > 0;
// Home's parts, first match first.
const PARTS = [
  ['#lvl', 'levels'],
  ['[data-presets]', 'presetStrip'],
  ['[data-search], [data-search-find]', 'historyFind'],
  ['.sode__history', 'history'],
];

export function topicHere() {
  // The newest dialog is last in the page (bringToFront in dialogkeys.js).
  const dialogs = [...document.querySelectorAll(`${MODAL_OPEN} a[data-docs]`)].filter(shown);
  if (dialogs.length) return dialogs.at(-1).getAttribute('href');
  if (document.getElementById('grid-pop')?.hidden === false) return docsHref('gridPopup');
  const at = document.activeElement;
  const section = at?.closest?.('fieldset[data-section]')?.querySelector(':scope > legend a[data-docs]');
  if (section) return section.getAttribute('href');
  if (document.documentElement.dataset.view === 'settings') return docsHref('preferences');
  // In Keyboard mode, the row at the cursor. A Failed row has the red words of tones.js.
  const row = document.querySelector('.sode__hist-row--cur.sode-cursor');
  if (row) return docsHref(row.querySelector(`.${tone('failed', 'text')}`) ? 'fixFailed' : 'keyboardMode');
  const part = PARTS.find(([sel]) => at?.closest?.(sel));
  return docsHref(part ? part[1] : PAGE_TOPICS[PAGE] || 'front');
}

// A Take confirm keeps its keys: a new tab over it would hide it. The Tie line picker sends nothing on its own.
const confirming = () => ['confirm', 'm-sheet', 'tieconfirm'].some((id) => document.getElementById(id)?.hidden === false);

document.addEventListener(
  'keydown',
  (e) => {
    if (chord(e) !== 'f1') return;
    e.preventDefault();
    if (PAGE === 'panel' || e.repeat || pageRefusal() || confirming() || !canOffer()) return;
    openDocs(topicHere());
  },
  true,
);
