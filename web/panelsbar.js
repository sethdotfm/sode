// The one page header of every page but a panel page: the main page (homebar.js), /panels, the panel editor (its
// Live Editor too) and /log. It is the kit's app toolbar across the window's top. Its parts are the kit's toolbar
// parts. They are the title, the Lock bar (lock.js puts it there), a rule, the icon links, the spacer, Inbox, a rule
// and the status. bar.css lays it out. Panel pages keep their own.
import { $, el, icon, on, emit, connState, renderDown, setTip } from './core.js';
import { connBox, paintConn } from './connview.js';
import { keyLabel, ariaKeys } from './keys.js';
import { HOME_CHORD } from './homekeyrules.js';
import { setOffline } from './windowstate.js';
import { guardNext } from './pressguard.js';
import { setTopic, downLink, PAGE } from './docslink.js';
import { PAGE_TOPICS } from './docsrules.js';
import { followPanels } from './panelshref.js';

// core.js's on() has no unsubscribe, so one subscription paints every bar's status. A page whose bar makes its own
// status also gets the Lost link banner, #conn-down, and the offline window state. Home draws its own banner
// (desktop.js, mobile.js).
const conns = new Set();
let banner = false;
on('conn', () => {
  for (const c of conns) paintConn(c);
  if (banner) paintDown();
});

function paintDown() {
  const box = $('conn-down');
  if (!box) return;
  const c = connState();
  renderDown(box, c, downLink);
  setOffline(!!c.down);
}

// A ghost icon link with its tip, as on the Grid head row.
export function iconLink(cls, name, label, href) {
  const n = el('a', `bl-btn bl-btn--ghost bl-btn--icon ${cls}`, icon(name, false));
  n.href = href;
  n.setAttribute('aria-label', label);
  setTip(n, label);
  return n;
}

// The Sode Panels logo, a link to /panels.
function panelsLink() {
  const logo = el('span', 'sode-logo sode-panels__logo');
  logo.setAttribute('aria-hidden', 'true');
  const n = el('a', 'bl-btn bl-btn--ghost bl-btn--icon sode-bar__panels', logo);
  followPanels(n);
  n.setAttribute('aria-label', 'Panels');
  setTip(n, 'Panels');
  if (PAGE === 'panels') n.setAttribute('aria-current', 'page');
  return n;
}

// A plain click on a link asks leave(href) first; false keeps the page. A click that opens a new tab or window leaves
// nothing, so it goes as usual.
function guard(a, leave) {
  a.addEventListener('click', (e) => {
    if (e.button !== 0 || e.ctrlKey || e.metaKey || e.shiftKey || e.altKey) return;
    if (leave(a.getAttribute('href'))) return;
    e.preventDefault();
    guardNext(e);
  });
}

// Home, with the Home key that presses it from any focus (homekey.js).
function homeLink() {
  const n = iconLink('sode-bar__home', 'house', 'Sode', './');
  setTip(n, `Sode (${keyLabel(HOME_CHORD)})`);
  n.setAttribute('aria-keyshortcuts', ariaKeys(HOME_CHORD));
  return n;
}

// The Palette, as Ctrl+Shift+P (palette.js).
const PALETTE_CHORD = 'ctrl+shift+p';
function paletteButton() {
  const n = el('button', 'bl-btn bl-btn--ghost bl-btn--icon sode-bar__palette', icon('terminal', false));
  n.type = 'button';
  n.setAttribute('aria-label', 'Palette');
  n.setAttribute('aria-keyshortcuts', ariaKeys(PALETTE_CHORD));
  setTip(n, `Palette (${keyLabel(PALETTE_CHORD)})`);
  n.addEventListener('click', () => emit('paletteButton'));
  return n;
}

// The page of the Docs about this page, in a new tab, so it needs no leave rule. Home's bar
// is over Settings too, so there it opens the front page.
function docsIcon() {
  const n = iconLink('sode-bar__docs', 'book-open', 'Docs', '');
  setTopic(n, (PAGE !== 'main' && PAGE_TOPICS[PAGE]) || 'front');
  n.target = '_blank';
  n.rel = 'noopener';
  n.setAttribute('aria-label', 'Docs (opens a new tab)');
  return n;
}

// The bar's buttons, in one order on every page, so each has one place: Home, Panels, Palette, Settings, Docs. settings
// is Home's own button, else a link (settings.js opens the view at #settings). leave is the page's unsaved-edits rule
// (paneleditor.js); it guards only the links made here. own false leaves out Palette and Settings, for a page that needs
// no sign-in (/panels/public).
export function barLinks({ leave = null, settings = null, own = true } = {}) {
  const link = (a) => {
    if (leave) guard(a, leave);
    return a;
  };
  return [
    link(homeLink()),
    link(panelsLink()),
    own && paletteButton(),
    own && (settings ?? link(iconLink('sode-bar__settings', 'settings', 'Settings', './#settings'))),
    PAGE !== 'panel' && docsIcon(),
  ].filter(Boolean);
}

// Sets a bar's title: the site name, a space, then the page name (Home has none). The name can be cut with an
// ellipsis, so the tip gives it in full.
export function barTitle(title, site, page = '') {
  const name = el('span', 'sode-bar__name', el('span', 'sode-bar__site', site));
  if (page) name.append(' ', el('span', 'sode-bar__page', page));
  title.replaceChildren(name);
  setTip(name, page ? `${site} ${page}` : site);
}

function rule(cls) {
  const n = el('span', `bl-toolbar__sep sode-bar__rule ${cls}`);
  n.setAttribute('aria-hidden', 'true');
  return n;
}

// Makes head (a header with its .sode-panels__title) the bar: the links go after the title and the status goes last.
// opts.conn is a status the head already holds (Home's #conn), which its page paints; without it the bar makes one.
// opts.status false: no status, for the public directory, whose readers have no use for it (paneldirectory.js).
export function panelsBar(head, opts = {}) {
  const title = head.querySelector('.sode-panels__title');
  // The ellipsis goes on an inner span, since the title's own overflow would cut its tip.
  barTitle(title, 'Sode', title.dataset.page);
  title.classList.add('bl-toolbar__title');
  head.querySelector('.sode-panels__spacer, .sode-log__spacer')?.classList.add('bl-toolbar__spacer');
  // bl-pagination has the kit's one look for the link of the open page (KIT-FEEDBACK.md).
  const tools = el('div', 'bl-toolbar__group bl-pagination sode-bar__tools', ...barLinks(opts));
  title.after(rule('sode-bar__rule--start'), tools);
  head.classList.add('bl-toolbar', 'sode-bar');
  let conn = opts.conn;
  if (!conn && opts.status !== false) {
    const box = connBox();
    conns.add(box);
    paintConn(box);
    head.append(box.root);
    conn = box.root;
    banner = true;
    paintDown();
  }
  const end = rule('sode-bar__rule--end');
  conn?.before(end);
  // The bar is out of the page's flow, across the window's top (bar.css). The page starts under it, also when it
  // wraps to more rows at a large Scale. When the status goes to a row of its own, the rule before it hides. It keeps
  // its room, so the wrap does not change.
  new ResizeObserver(() => {
    const h = head.getBoundingClientRect().height;
    if (h) document.documentElement.style.setProperty('--sode-bar-h', `${h}px`);
    if (conn) end.classList.toggle('sode-bar__rule--alone', !!end.offsetParent && end.getBoundingClientRect().bottom <= conn.getBoundingClientRect().top);
  }).observe(head);
  // The Lock bar joins the bar (lock.js).
  emit('barMade');
  return tools;
}
