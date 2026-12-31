// The status details of the status bar, in two parts, one set per status root.
// - The hover box: hover or focus on the Server or Router status shows it. It gives the Server link and run time.
//   Then it gives one line per router with its uptime strip (Log rights), lost routers first (statusinforules.js
//   hoverRows). It never scrolls, since it closes when the pointer leaves it: past HOVER_ROWS routers, its last line
//   points to the router list. Kit tips hold text only, so this is its own element. It sits inside the status, so
//   the pointer can move onto it. The phone has no hover box.
// - The router list: a click or a press on the Routers icon or the Server status (connview.js) opens it. It stays open
//   until Escape, a click outside it or a second click on either. It gives the Server link and its run time, then one line
//   per router, lost routers first (routerlinkrules.js listRows). An open line shows what the hover box shows for that
//   router (routerFacts), so a click never shows less than a hover. Up to HOVER_ROWS routers, the lines start open. Each line has links to Router settings and the Communication Log. A
//   find box shows from FIND_FROM routers. The Degraded note's Show routers button opens the list with the bus event
//   'routerListOpen'.
import { el, S, on, emit, wsSend, linkList } from './core.js';
import { layout, onLayout } from './layout.js';
import { PRESETS, slotFor, fullSummary, shortSummary, uptimeAsk, fitPreset, recordStart } from './uptime.js';
import { uptimeBars, uptimeAxis } from './uptimebars.js';
import { logReadable, spanText, routerUpSince, hoverRows, moreText, errText, HOVER_ROWS } from './statusinforules.js';
import { listRows, FIND_FROM } from './routerlinkrules.js';
import { readTab, writeTab } from './store.js';
import { backupFailed } from './backupstatus.js';
import { failedText } from './backuprules.js';
import { fmtTime as fmtDateTime } from './device.js';

// An open box asks the uptime again this often, so a drop shows without a reopen.
const TICK_MS = 30_000;
// Above log.js's ids, which count up from 1, so the two uptimeResult readers on /log never take each other's reply.
const ID_BASE = 1_000_000_000;
// Router settings from a page other than Home: Home reads this after its hello and goes to that router's row.
const JUMP_KEY = 'sode-router-jump';
// The pointer crosses the gap between the status and the hover box in this time.
const LEAVE_MS = 200;

let access = null;
on('access', (m) => {
  access = m;
});
on('conn', () => {
  if (S.wsState !== 'up') access = null;
});
const admin = () => access?.role === 'administrator' && !access.locked;

let seq = 0;
let nextId = ID_BASE;
const boxes = new WeakMap();

// One router list per status root. open is the Routers button and server the Server button; each opens it. A paint
// can give them again.
export function statusInfo(root, open, server) {
  let b = boxes.get(root);
  if (!b) boxes.set(root, (b = makeBox(root)));
  b.trigger(open, server);
  return b;
}

const fmtTime = (t) => {
  const d = new Date(t);
  const p = (n) => String(n).padStart(2, '0');
  return `${p(d.getHours())}:${p(d.getMinutes())}`;
};

// api/health, not healthz: only it has uptimeSeconds. It answers 503 while the router is down, with the same body.
async function askHealth() {
  try {
    const r = await fetch('api/health', { cache: 'no-store' });
    const m = await r.json();
    return typeof m.uptimeSeconds === 'number' ? { secs: m.uptimeSeconds, at: Date.now() } : null;
  } catch {
    return null;
  }
}

// Settings > Routers with the router selected (settings.js showRouter). Home only.
const jumpTo = (uid) => emit('showRouter', uid);

function routerSettings(uid, e) {
  if (!document.getElementById('settings-view')) {
    writeTab(JUMP_KEY, uid);
    return; // the link opens Home at #settings
  }
  e.preventDefault();
  jumpTo(uid);
}

on('hello', () => {
  const uid = readTab(JUMP_KEY);
  if (uid == null || !document.getElementById('settings-view')) return;
  writeTab(JUMP_KEY, null);
  setTimeout(() => {
    jumpTo(uid);
  });
});

// The uptime strip of one router. x is a row of listRows, n the number of routers. full: the "link up for" line, the
// time axis and the long summary. The hover box leaves them out with two or more routers so that it never scrolls. No bar is a button
// here, so the strip is an image, and its label says what the summary line says.
function strip(data, x, n, full = true) {
  const nodes = [];
  const name = n === 1 ? 'Router' : `Router ${x.r.prefix}`;
  const span = PRESETS.find((p) => p.span === data.to - data.from)?.label || '24 hours';
  const up = full && x.r.link === 'up' ? routerUpSince(data) : null;
  if (up)
    nodes.push(
      el('div', 'sode-statusinfo__since', up.over ? `${name} link up for more than ${span}` : `${name} link up for ${spanText((data.now - up.since) / 1000)}`),
    );
  const text = fullSummary(data);
  const bars = el('div', 'sode-up__bars sode-up__bars--sm', ...uptimeBars(data, { fmt: fmtTime }));
  bars.dataset.router = x.r.uid;
  bars.setAttribute('role', 'img');
  bars.setAttribute('aria-label', `${name} uptime, last ${span}: ${text}`);
  const sum = el('div', 'bl-hint sode-statusinfo__sum', full ? `Last ${span}: ${text}` : shortSummary(data));
  nodes.push(bars, ...(full ? [uptimeAxis(data, fmtTime)] : []), sum);
  return el('div', 'sode-statusinfo__strip', ...nodes);
}

const row = (label, ...kids) =>
  el('div', 'sode-statusinfo__row', el('span', 'bl-text-muted sode-statusinfo__label', label), el('span', 'sode-statusinfo__value', ...kids));

// A router's link state: the kit's status, a dot and the word. Connected has no word color (rowState gives ''), and its
// dot is the grey ok lamp. Purple idle is only a state that is not known (dark cockpit).
function paintState(node, word, state) {
  const dot = el('span', `bl-dot bl-dot--${state || 'ok'}`);
  dot.setAttribute('aria-hidden', 'true');
  node.replaceChildren(dot, word);
  if (state) node.dataset.state = state;
  else delete node.dataset.state;
  return node;
}

const serverRows = (health) => {
  const srv = S.wsState === 'up' ? 'Connected' : S.wsState === 'connecting' ? 'Connecting' : 'Disconnected';
  const run = health ? spanText(health.secs + (Date.now() - health.at) / 1000) : S.wsState === 'up' ? 'Loading…' : 'Not known';
  const bad = backupFailed();
  const backup = bad && row('Backup', paintState(el('span', 'bl-status sode-statusinfo__backup'), el('span', null, failedText(bad, fmtDateTime)), 'warn'));
  return el('div', 'sode-statusinfo__rows', row('Server link', srv), row('Server run time', run), backup);
};

// Which routers are up, to tell a conn event that changes a strip from the others. A router that is down goes to
// connecting and back at each try, and that changes no strip.
const linkSig = () =>
  linkList()
    .map((r) => `${r.uid}:${r.link === 'up'}`)
    .join(' ');

const uptimeOf = (m) => ({ start: m.start, trans: m.trans, counts: m.counts, from: m.from, to: m.to, slot: m.slot, now: m.now });

// What the hover box and an open router list line both show for one router: its address, its error, what to do and
// its strip. The hover box never scrolls (bar.css), so it cuts the error to one line (cut). With two or more routers it
// also leaves out the address, the note, the "link up for" line and the time axis (compact). The list has them all.
function routerFacts(x, n, data, { cut = false, compact = false } = {}) {
  const kids = [];
  const facts = [];
  if (x.r.addr && !compact) facts.push(row('Address', el('span', 'bl-num', x.r.addr)));
  if (x.r.err) facts.push(row('Error', cut ? el('span', 'sode-statusinfo__err', errText(x.r.err)) : x.r.err));
  if (facts.length) kids.push(el('div', 'sode-statusinfo__rows', ...facts));
  if (x.note && !compact) kids.push(el('p', 'sode-routerlist__note', x.note));
  if (data && S.wsState === 'up') kids.push(strip(data, x, n, !compact));
  return kids;
}

// The window of each router by its UID, for the whole page. The first ask for a router is 24 hours. Its reply picks the
// window that the record fills (fitPreset). The hover box and the list share it, so both show one window.
const wins = new Map();

// The uptime asks of one box. A shorter window than the first ask is asked for before anything is drawn. take(m) gives
// { uid, data } to draw, or null when the reply is not this box's or a second ask went out.
function uptimeAsks() {
  const wants = new Map();
  let timer = 0;
  const ask = (uid) => {
    if (!logReadable(access, S.cfg?.locks)) return;
    const win = wins.get(uid);
    const span = PRESETS.find((p) => p.id === (win || '24h')).span;
    const now = Date.now();
    const id = ++nextId;
    wants.set(id, { uid, fit: !win });
    wsSend(uptimeAsk(id, uid, { from: now - span, to: now }, slotFor(now - span, now)));
  };
  return {
    ask: (uids) => {
      for (const uid of uids) ask(uid);
    },
    take(m) {
      const w = wants.get(m.id);
      if (!w) return null;
      wants.delete(m.id);
      const data = uptimeOf(m);
      if (w.fit) {
        // The other box can pick it while this ask is out.
        const win = wins.get(w.uid) ?? fitPreset(recordStart(data), data.now);
        wins.set(w.uid, win);
        if (win !== '24h') {
          ask(w.uid);
          return null;
        }
      }
      return { uid: w.uid, data };
    },
    // Many routers can change in one moment, and the server closes a page that sends too much (wsMsgsPerSec).
    soon(go) {
      clearTimeout(timer);
      timer = setTimeout(go, 200);
    },
    clear() {
      clearTimeout(timer);
      wants.clear();
    },
  };
}

function makeBox(root) {
  const pop = el('div', { class: 'bl-menu sode-statusinfo', id: `sode-statusinfo-${++seq}`, role: 'dialog', 'aria-label': 'Router list' });
  pop.hidden = true;
  const server = el('div', 'sode-statusinfo__rows');
  const find = el('input', {
    class: 'bl-input sode-routerlist__find',
    type: 'search',
    'aria-label': 'Find a router',
    placeholder: 'Find a router',
    autocomplete: 'off',
    spellcheck: false,
  });
  const list = el('ul', 'sode-routerlist');
  const none = el('p', 'bl-hint sode-routerlist__none', 'No router matches.');
  pop.append(server, find, el('hr', 'bl-divider sode-routerlist__rule'), list, none);
  root.append(pop);
  // The Routers button, the buttons that open the list, and the one that opened it, which gets the focus back.
  let routersBtn = null;
  const btns = new Set();
  let opener = null;
  const hover = makeHover(root, () => !pop.hidden);
  let health = null;
  let tick = 0;
  // The row of each router by its UID, the rows the user opened or closed, the uptime of each router and its asks.
  const rows = new Map();
  const toggled = new Map();
  const ups = new Map();
  const asks = uptimeAsks();
  let links = '';
  const isOpen = () => !pop.hidden;
  // A line starts open while the list is no longer than the hover box, so a click shows what a hover showed.
  const isOn = (uid, n) => toggled.get(uid) ?? n <= HOVER_ROWS;
  const askOpen = () => {
    const all = linkList();
    asks.ask(all.filter((r) => isOn(r.uid, all.length)).map((r) => r.uid));
  };

  const paintServer = () => server.replaceChildren(...serverRows(health).childNodes);

  function makeRow(uid) {
    const name = el('span', 'sode-routerlist__name');
    const state = el('span', 'bl-status sode-routerlist__state');
    const head = el('button', { class: 'bl-menu__item sode-routerlist__head', type: 'button' }, name, state);
    const body = el('div', { class: 'sode-routerlist__body', id: `${pop.id}-r${rows.size}` });
    head.setAttribute('aria-controls', body.id);
    head.addEventListener('click', () => {
      const on = !isOn(uid, linkList().length);
      toggled.set(uid, on);
      if (on) asks.ask([uid]);
      paint();
    });
    // The kit's divider under each router, and one over the list.
    const r = { li: el('li', 'sode-routerlist__item', head, body, el('hr', 'bl-divider sode-routerlist__rule')), head, name, state, body };
    r.li.dataset.router = uid;
    rows.set(uid, r);
    return r;
  }

  function paintBody(r, x, n) {
    const kids = routerFacts(x, n, ups.get(x.r.uid));
    const links = [];
    // Settings > Routers needs an Administrator and a computer (the phone has no Routers topic).
    if (admin() && layout() !== 'phone') {
      const a = el('a', { class: 'bl-btn bl-btn--sm', href: './#settings' }, 'Router settings');
      a.addEventListener('click', (e) => {
        close(false);
        routerSettings(x.r.uid, e);
      });
      links.push(a);
    }
    links.push(el('a', { class: 'bl-btn bl-btn--sm', href: 'log' }, 'Communication Log'));
    kids.push(el('div', 'sode-routerlist__links', ...links));
    r.body.replaceChildren(...kids);
  }

  function paint() {
    paintServer();
    const all = linkList();
    find.hidden = all.length < FIND_FROM;
    const shown = listRows(all, find.hidden ? '' : find.value);
    const want = shown.map((x) => {
      const r = rows.get(x.r.uid) || makeRow(x.r.uid);
      r.name.textContent = x.name;
      paintState(r.state, x.word, x.state);
      const on = isOn(x.r.uid, all.length);
      r.head.setAttribute('aria-expanded', String(on));
      r.body.hidden = !on;
      if (on) paintBody(r, x, all.length);
      return r.li;
    });
    // Put the rows in order. A moved row loses focus, so focus goes back after.
    const same = want.length === list.children.length && want.every((li, i) => list.children[i] === li);
    if (!same) {
      const had = document.activeElement;
      list.replaceChildren(...want);
      if (had && list.contains(had) && document.activeElement !== had) had.focus({ preventScroll: true });
    }
    none.hidden = want.length > 0;
  }

  function show(from = routersBtn) {
    if (isOpen()) return;
    opener = from;
    hover.listOpened();
    health = null;
    ups.clear();
    asks.clear();
    askHealth().then((h) => {
      health = h;
      if (isOpen()) paintServer();
    });
    // Uptime only for an open row.
    links = linkSig();
    askOpen();
    paint();
    pop.classList.remove('sode-statusinfo--start');
    pop.hidden = false;
    opener?.setAttribute('aria-expanded', 'true');
    // A status with no room on its left (the setup wizard's bar) opens the list rightward.
    if (pop.getBoundingClientRect().left < 0) pop.classList.add('sode-statusinfo--start');
    tick = setInterval(() => {
      askOpen();
      paint();
    }, TICK_MS);
    // The phone gets no focus in the find box, since that opens the on-screen keyboard over the list.
    (find.hidden || layout() === 'phone' ? list.querySelector('.sode-routerlist__head') : find)?.focus({ preventScroll: true });
  }

  // back: focus goes back to the button that opened the list.
  function close(back) {
    if (!isOpen()) return;
    clearInterval(tick);
    asks.clear();
    pop.hidden = true;
    opener?.setAttribute('aria-expanded', 'false');
    hover.listClosed(back);
    if (back) opener?.focus();
  }

  // Up and Down move between the find box and the rows.
  function step(e) {
    const stops = [find, ...list.querySelectorAll('.sode-routerlist__head')].filter((n) => !n.hidden);
    const i = stops.indexOf(document.activeElement);
    if (i < 0) return;
    e.preventDefault();
    stops[Math.max(0, Math.min(stops.length - 1, i + (e.key === 'ArrowDown' ? 1 : -1)))].focus();
  }

  pop.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') {
      e.preventDefault();
      e.stopPropagation();
      close(true);
    } else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') step(e);
  });
  find.addEventListener('input', paint);
  // A click outside the list and its button closes it, and focus stays where the click put it.
  document.addEventListener('pointerdown', (e) => {
    if (isOpen() && !pop.contains(e.target) && ![...btns].some((b) => b.contains(e.target))) close(false);
  });
  // Escape with focus outside the list closes it and still does its usual job.
  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape' && isOpen() && !pop.contains(document.activeElement)) close(false);
  });
  on('routerListOpen', () => {
    if (routersBtn?.getClientRects().length) show();
  });
  on('uptimeResult', (m) => {
    const got = isOpen() && asks.take(m);
    if (!got) return;
    ups.set(got.uid, got.data);
    paint();
  });
  on('conn', () => {
    if (!isOpen()) return;
    // A link that changed asks again, so its drop is in the strip at once.
    if (links !== (links = linkSig())) asks.soon(askOpen);
    paint();
  });
  on('access', () => {
    if (!isOpen()) return;
    if (!logReadable(access, S.cfg?.locks)) ups.clear();
    paint();
  });

  const toggle = (e) => (isOpen() ? close(false) : show(e.currentTarget));
  const add = (b) => {
    if (!b || btns.has(b)) return;
    btns.add(b);
    hover.describe(b);
    b.setAttribute('aria-controls', pop.id);
    b.setAttribute('aria-expanded', String(isOpen() && b === opener));
    b.addEventListener('click', toggle);
  };
  return {
    trigger(open, server) {
      if (open) routersBtn = open;
      add(open);
      add(server);
    },
  };
}

// The hover box of one status root. listOpen tells whether the router list is open: the two never show at one time.
function makeHover(root, listOpen) {
  const tip = el('div', { class: 'bl-menu sode-statusinfo sode-statusinfo--hover', id: `sode-statushover-${seq}`, role: 'tooltip' });
  tip.hidden = true;
  root.append(tip);
  const btns = new Set();
  let open = false;
  // Escape or the router list closed it: it stays closed until the pointer and the focus leave the status.
  let shut = false;
  let leaveTimer = 0;
  let tick = 0;
  let health = null;
  // The uptime of each router by its UID, and its asks.
  const ups = new Map();
  const asks = uptimeAsks();
  let links = '';
  const askShown = () => asks.ask(hoverRows(linkList()).rows.map((x) => x.r.uid));

  const phone = () => layout() === 'phone';
  const hovered = () => root.matches(':hover');
  // Focus by keyboard keeps it open. A click leaves focus on the Routers icon, and that must not hold it open.
  const keyFocus = () => root.matches(':focus-within') && !!document.activeElement?.matches(':focus-visible');

  function render() {
    const all = linkList();
    const { rows, more } = hoverRows(all);
    const parts = [serverRows(health)];
    for (const x of rows) {
      const state = paintState(el('span', 'bl-status sode-routerlist__state'), x.word, x.state);
      const facts = routerFacts(x, all.length, ups.get(x.r.uid), { cut: true, compact: all.length > 1 });
      const box = el('div', 'sode-statusinfo__router', el('div', 'sode-statusinfo__rows', row(x.name, state)), ...facts);
      box.dataset.router = x.r.uid;
      parts.push(box);
    }
    if (more) parts.push(el('p', 'bl-hint sode-statusinfo__more', moreText(more)));
    tip.replaceChildren(...parts);
  }

  function show() {
    clearTimeout(leaveTimer);
    if (open || shut || phone() || listOpen()) return;
    open = true;
    health = null;
    ups.clear();
    asks.clear();
    askHealth().then((h) => {
      health = h;
      if (open) render();
    });
    links = linkSig();
    askShown();
    render();
    tip.classList.remove('sode-statusinfo--start');
    tip.hidden = false;
    // A status with no room on its left (the setup wizard's bar) opens the box rightward.
    if (tip.getBoundingClientRect().left < 0) tip.classList.add('sode-statusinfo--start');
    tick = setInterval(() => {
      askShown();
      render();
    }, TICK_MS);
  }

  function close() {
    clearTimeout(leaveTimer);
    clearInterval(tick);
    open = false;
    asks.clear();
    tip.hidden = true;
  }

  function sync() {
    if (phone()) close();
    for (const b of btns) {
      if (phone()) b.removeAttribute('aria-describedby');
      else b.setAttribute('aria-describedby', tip.id);
    }
  }

  // Mouse only: a tap on a touch screen opens the router list, and the box would only flash before it.
  root.addEventListener('pointerenter', (e) => {
    if (e.pointerType === 'mouse') show();
  });
  root.addEventListener('pointerleave', (e) => {
    if (e.pointerType !== 'mouse' || keyFocus()) return;
    shut = false;
    clearTimeout(leaveTimer);
    leaveTimer = setTimeout(close, LEAVE_MS);
  });
  root.addEventListener('focusin', (e) => {
    if (!root.contains(e.relatedTarget)) shut = false;
    show();
  });
  root.addEventListener('focusout', (e) => {
    if (root.contains(e.relatedTarget) || hovered()) return;
    shut = false;
    close();
  });
  // Escape closes it from anywhere, since a hover opened it with the focus somewhere else. It still does its usual job.
  document.addEventListener('keydown', (e) => {
    if (e.key !== 'Escape' || !open) return;
    shut = true;
    close();
  });
  on('uptimeResult', (m) => {
    const got = open && asks.take(m);
    if (!got) return;
    ups.set(got.uid, got.data);
    render();
  });
  on('conn', () => {
    if (!open) return;
    if (links !== (links = linkSig())) asks.soon(askShown);
    render();
  });
  on('access', () => {
    if (!open) return;
    if (!logReadable(access, S.cfg?.locks)) ups.clear();
    render();
  });
  onLayout(sync);

  return {
    describe(b) {
      btns.add(b);
      sync();
    },
    listOpened() {
      shut = true;
      close();
    },
    // The focus that the list gives back to its button, or the pointer still on it, must not open the box.
    listClosed(back) {
      shut = back || hovered();
    },
  };
}
