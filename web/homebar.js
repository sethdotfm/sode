// The main page's page header: the kit's app toolbar, the same bar as /panels and /log (panelsbar.js). It shows over
// the Home and the Settings view. Home needs no Home link, so the Grid popup takes its place. Settings switches the view in this page, so
// Settings' unsaved-edits rule still applies. The ids grid-open and settings-open are what other code and the browser
// checks press.
import { $, el, icon, emit, setTip } from './core.js';
import { keyLabel } from './keys.js';
import { panelsBar } from './panelsbar.js';
import { showGrid } from './gridpopup.js';

function iconButton(cls, id, name, label) {
  const n = el('button', `bl-btn bl-btn--ghost bl-btn--icon ${cls}`, icon(name, false));
  n.type = 'button';
  n.id = id;
  n.setAttribute('aria-label', label);
  setTip(n, label);
  return n;
}

function gridButton() {
  const n = iconButton('sode-bar__grid', 'grid-open', 'sode-grid', 'Grid popup');
  n.setAttribute('aria-keyshortcuts', 'Control+E');
  setTip(n, `Grid popup (${keyLabel('ctrl+e')})`);
  // The patch boxes keep focus, as for Take.
  n.addEventListener('mousedown', (e) => e.preventDefault());
  n.addEventListener('click', () => showGrid());
  return n;
}

// Opening Settings again would refill the form and lose unsaved edits.
function settingsButton() {
  const n = iconButton('sode-bar__settings', 'settings-open', 'settings', 'Settings');
  n.addEventListener('click', () => {
    if (document.documentElement.dataset.view !== 'settings') emit('settingsOpen');
  });
  return n;
}

const bar = $('home-bar');
panelsBar(bar, { panels: true, first: gridButton(), settings: settingsButton(), conn: $('conn') });

// The bar is out of the page's flow, across the window's top (bar.css). The page starts under it (desktop.css), also
// when it wraps to more rows at a large Scale.
new ResizeObserver(() => {
  const h = bar.getBoundingClientRect().height;
  if (h) document.documentElement.style.setProperty('--sode-bar-h', `${h}px`);
}).observe(bar);
