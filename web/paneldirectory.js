// The public directory (/panels/public): a tile for each Public panel that this page can open. It has no sign-in and no
// key (ADR 0008 addendum), and it never edits.
import { $, el, on, emit, S } from './core.js';
import { matches } from './panelsrules.js';
import { withChips, noMatchText } from './panelchips.js';
import { chipRow, panelTags, holdHeight, letGo } from './panelchiprow.js';
import { thumb } from './panelthumb.js';
import { pathFor } from './panellink.js';

const POLL_MS = 30000;
const D = { panels: [], body: '', loaded: false, find: '' };
let chips = null;

// The note is the error of the last read, else how many of the listed panels show.
let failed = '';
function note(shown) {
  const all = D.panels.length;
  const count = !all ? '' : shown < all ? `${shown} of ${all} panels` : `${all} ${all === 1 ? 'panel' : 'panels'}`;
  const n = $('public-note');
  if (n.textContent !== (failed || count)) n.textContent = failed || count;
}

// By name, with Panel 2 before Panel 10.
const byName = (a, b) => a.name.localeCompare(b.name, undefined, { numeric: true, sensitivity: 'base' });
const shownPanels = () => withChips(D.panels, chips.pressed()).filter((p) => matches(p, D.find));

function tile(p) {
  const a = el('a', 'bl-btn bl-btn--ghost sode-pub__tile', thumb(p, true), el('strong', 'sode-pub__name', p.name), panelTags(p) || '');
  a.href = pathFor(p);
  a.dataset.id = p.id;
  return el('li', 'bl-panel', a);
}

function empty() {
  if (!D.loaded) return null;
  if (!D.panels.length) {
    const off = S.cfg?.publicPanels === false;
    const text = off ? 'Public panels are off. An Administrator can allow them in Settings > Access.' : 'No public panels to show.';
    return el('div', 'bl-empty', el('p', 'bl-empty__msg', text));
  }
  const clear = el('button', 'bl-btn', 'Clear');
  clear.type = 'button';
  clear.addEventListener('click', () => {
    D.find = $('public-find').value = '';
    chips.clear();
    draw();
    $('public-find').focus();
  });
  return el('div', 'bl-empty', el('p', 'bl-empty__msg', noMatchText(D.find, chips.pressed())), el('div', 'bl-empty__actions', clear));
}

function draw() {
  chips.show(D.panels);
  const box = $('public-list');
  const had = box.contains(document.activeElement) ? document.activeElement.dataset.id : '';
  const shown = shownPanels();
  note(shown.length);
  const grid = shown.length ? el('ul', 'sode-pub__grid', ...shown.map(tile)) : empty();
  // Safari drops the list role from a list with no markers.
  if (shown.length) grid.setAttribute('role', 'list');
  box.replaceChildren(...(grid ? [grid] : []));
  if (had) box.querySelector(`[data-id="${had}"]`)?.focus({ preventScroll: true });
}

// A failed read keeps the tiles, since each one still opens its panel when Sode is back.
async function load() {
  try {
    const r = await fetch('api/v1/public-panels', { cache: 'no-store' });
    if (!r.ok) throw new Error(r.status === 429 ? 'Too many requests from this address. Sode tries again soon.' : `Sode answered ${r.status}.`);
    const body = await r.text();
    failed = '';
    if (D.loaded && body === D.body) return note(shownPanels().length);
    Object.assign(D, { panels: JSON.parse(body).panels.sort(byName), body, loaded: true });
    draw();
  } catch (e) {
    failed = `Public panels could not be loaded. ${e instanceof TypeError ? 'Sode does not answer.' : e.message}`;
    note(0);
  }
}

export function runDirectory() {
  // The page itself is public, so the Panel pages lock asks for no PIN here. Each other panel page still asks.
  emit('publicPanel', { on: true });
  chips = chipRow($('public-chips'), () => {
    holdHeight($('public-list'));
    draw();
  });
  $('public-find').addEventListener('input', (e) => {
    D.find = e.target.value;
    letGo($('public-list'));
    draw();
  });
  $('public-find').addEventListener('keydown', (e) => {
    const first = e.key === 'Enter' && document.querySelector('.sode-pub__tile');
    if (!first) return;
    // As on /panels: Enter goes to the panel, and the next Enter opens it.
    e.preventDefault();
    first.focus();
  });
  // A hello comes after a reconnect and after a config change, which can turn Public panels off.
  on('hello', () => {
    if (D.loaded && !D.panels.length) draw();
    load();
  });
  document.addEventListener('visibilitychange', () => document.hidden || load());
  setInterval(() => document.hidden || load(), POLL_MS);
  load();
}
