// The Server and Router status with the router's address. The main page's top right (index.html #conn, desktop.js),
// the page bar (panelsbar.js) and the Grid panel's header (gridpanelheadview.js) draw this one block. The phone header
// (mobile.js) uses paintServer and paintRouters. The two statuses act the same: each is a button that opens the router
// list (statusinfo.js), and a hover on either shows the hover box.
import { el, S, connState, setDot, routerTitle, routerIcon, linkList, showSlot } from './core.js';
import { statusInfo } from './statusinfo.js';
import { barMark } from './routerlinkrules.js';
import { backupFailed } from './backupstatus.js';

// n is { root, srvDot, srvText, routers, addr }. Returns connState(), so a caller can act on a lost link.
export function paintConn(n) {
  const c = connState();
  const list = linkList();
  const srv = paintServer(n.srvDot, n.srvText, c);
  const open = paintRouters(n.routers, barMark(list));
  // Setup with no router address yet: no router, so no state. Its room stays, so Server does not move.
  showSlot(n.routers, !S.setup || !!list[0].addr);
  // Status label (statusLabel of the first router, one setting for the bar) picks the text beside the icon. It names
  // one router, so it shows only while there is one router.
  const [label, isName] = list.length === 1 ? routerTitle() : ['', false];
  n.addr.textContent = label;
  n.addr.classList.toggle('sode__conn-addr--name', isName);
  n.root.classList.toggle('sode__conn--ok', c.ok);
  n.root.classList.toggle('sode__conn--degraded', c.degraded.length > 0);
  statusInfo(n.root, open, srv);
  return c;
}

// The Server status: a button (index.html, connBox) that opens the router list, as the Routers icon does. c is
// connState(). Returns the button.
export function paintServer(dot, text, c) {
  const [state, label] = backupFailed() ? ['caution', `${c.ws[1]}. The last backup failed`] : c.ws;
  setDot(dot, text, [state, 'Server'], { base: 'server', label });
  const open = dot.closest('.sode__conn-srv');
  listLabel(open, label);
  return open;
}

// The one Routers icon in box, as a button that opens the router list (statusinfo.js). Kept in place between paints.
// mark is barMark(linkList()). small is the phone header: an icon, with the words for a screen reader only. Returns the
// button.
export function paintRouters(box, mark, small = false) {
  let open = box.querySelector(':scope > .sode__conn-open');
  if (!open) {
    const s = status('Router');
    open = listButton('sode__conn-open', s.box);
    open.classList.toggle('bl-btn--icon', small);
    s.text.classList.toggle('bl-sr-only', small);
    box.replaceChildren(open);
  }
  const s = open.firstElementChild;
  setDot(s.firstElementChild, s.lastElementChild, [mark.state, mark.word], { base: routerIcon(), label: mark.aria });
  open.classList.toggle('sode__conn-open--down', mark.down > 0);
  // One router of several lost: the kit's conn chip in its error state, with the words. Every router lost is the
  // window's bl-state-offline (desktop.js), not this.
  open.classList.toggle('bl-conn', mark.down > 0);
  open.classList.toggle('bl-conn--error', mark.down > 0);
  listLabel(open, mark.aria);
  return open;
}

// The Server and Routers buttons: kit ghost buttons that open the router list. The label is the state, then what
// the button opens.
function listButton(cls, ...kids) {
  const b = el('button', `bl-btn bl-btn--ghost ${cls}`, ...kids);
  b.type = 'button';
  return b;
}

function listLabel(b, state) {
  b.setAttribute('aria-label', `${state}. Router list`);
}

// The Server word is bold, as the Router word is in its button: the two links have one weight.
function status(word) {
  const dot = el('span', 'sode__state');
  const text = el(word === 'Server' ? 'b' : 'span', null, word);
  return { box: el('span', 'bl-status', dot, text), dot, text };
}

// The block made in code, with index.html's markup and classes, for a page whose HTML has none.
export function connBox() {
  const srv = status('Server');
  const routers = el('span', 'sode__conn-routers', status('Router').box);
  const addr = el('span', 'sode__conn-addr');
  const root = el('div', 'sode__conn', listButton('sode__conn-srv', srv.box), routers, addr);
  return { root, srvDot: srv.dot, srvText: srv.text, routers, addr };
}
