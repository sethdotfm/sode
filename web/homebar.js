// The main page's page header: the kit's app toolbar, the same bar as /panels and /log (panelsbar.js). It shows over
// the Home and the Settings view. Home and Settings switch the view in this page, so Settings' unsaved-edits rule still
// applies. The ids grid-open and settings-open are what other code and the browser checks press.
import { $, el, icon, emit, setTip } from './core.js';
import { keyLabel } from './keys.js';
import { barTitle, panelsBar } from './panelsbar.js';
import { showGrid } from './gridpopup.js';

function iconButton(cls, id, name, label) {
  const n = el('button', `bl-btn bl-btn--ghost bl-btn--icon ${cls}`, icon(name, false));
  n.type = 'button';
  n.id = id;
  n.setAttribute('aria-label', label);
  setTip(n, label);
  return n;
}

// In index.html, at the left of the patch boxes.
const grid = $('grid-open');
setTip(grid, `Grid popup (${keyLabel('ctrl+e')})`);
// The patch boxes keep focus, as for Take.
grid.addEventListener('mousedown', (e) => e.preventDefault());
grid.addEventListener('click', () => showGrid());

// Opening Settings again would refill the form and lose unsaved edits.
function settingsButton() {
  const n = iconButton('sode-bar__settings', 'settings-open', 'settings', 'Settings');
  n.addEventListener('click', () => {
    if (document.documentElement.dataset.view !== 'settings') emit('settingsOpen');
  });
  return n;
}

const bar = $('home-bar');
const tools = panelsBar(bar, { settings: settingsButton(), conn: $('conn') });
const home = tools.querySelector('.sode-bar__home');
home.addEventListener('click', (e) => {
  if (e.ctrlKey || e.metaKey || e.shiftKey || e.altKey) return;
  e.preventDefault();
  emit('homeKey');
});

const root = document.documentElement;
function paintView() {
  const settings = root.dataset.view === 'settings';
  barTitle(bar.querySelector('.sode-panels__title'), 'Sode', settings ? 'Settings' : '');
  for (const [n, now] of [
    [home, !settings],
    [$('settings-open'), settings],
  ])
    if (now) n.setAttribute('aria-current', 'page');
    else n.removeAttribute('aria-current');
}
new MutationObserver(paintView).observe(root, { attributes: true, attributeFilter: ['data-view'] });
paintView();
