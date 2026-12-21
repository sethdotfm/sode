// The Server and Router status with the router's address. The main page's top right (index.html #conn, desktop.js),
// the page bar (panelsbar.js) and the Grid panel's header (gridpanelheadview.js) draw this one block. The phone header
// (mobile.js) uses paintServer and paintRouters. The two statuses act the same: each is a button that opens the router
// list (statusinfo.js), and a hover on either shows the hover box.
import { el, connState, setDot, routerTitle, routerIcon, linkList } from './core.js';
import { statusInfo } from './statusinfo.js';
import { barMark } from './routerlinkrules.js';

// n is { root, srvDot, srvText, routers, addr }. Returns connState(), so a caller can act on a lost link.
export function paintConn(n) {
  const c = connState();
  const list = linkList();
  const srv = paintServer(n.srvDot, n.srvText, c);
  const open = paintRouters(n.routers, barMark(list));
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

// The Server status (dot and text in their bl-status) in a button that opens the router list, as the Routers icon is.
// The status moves into the button on the first paint, so the callers' nodes stay the same. c is connState(). Returns
// the button.
export function paintServer(dot, text, c) {
  setDot(dot, text, [c.ws[0], 'Server'], { base: 'server', label: c.ws[1] });
  const s = dot.parentElement;
  let open = s.parentElement;
  if (!open.classList.contains('sode__conn-srv')) {
    open = el('button', 'bl-btn bl-btn--ghost bl-btn--sm sode__conn-srv');
    open.type = 'button';
    s.replaceWith(open);
    open.append(s);
  }
  open.setAttribute('aria-label', `${c.ws[1]}. Router list`);
  return open;
}

// The one Routers icon in box, as a button that opens the router list (statusinfo.js). Kept in place between paints.
// mark is barMark(linkList()). Returns the button.
export function paintRouters(box, mark) {
  let open = box.querySelector(':scope > .sode__conn-open');
  if (!open) {
    const s = status('Router');
    open = el('button', 'bl-btn bl-btn--ghost bl-btn--sm sode__conn-open', s.box);
    open.type = 'button';
    box.replaceChildren(open);
  }
  const s = open.firstElementChild;
  setDot(s.firstElementChild, s.lastElementChild, [mark.state, mark.word], { base: routerIcon(), label: mark.aria });
  open.classList.toggle('sode__conn-open--down', mark.down > 0);
  // One router of several lost: the kit's conn chip in its error state, with the words. Every router lost is the
  // window's bl-state-offline (desktop.js), not this.
  open.classList.toggle('bl-conn', mark.down > 0);
  open.classList.toggle('bl-conn--error', mark.down > 0);
  open.setAttribute('aria-label', `${mark.aria}. Router list`);
  return open;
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
  const root = el('div', 'sode__conn', srv.box, routers, addr);
  return { root, srvDot: srv.dot, srvText: srv.text, routers, addr };
}
