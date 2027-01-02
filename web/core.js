// Imports only tooltip.js, sprite.js, fuzzy.js, buildrules.js, routerprefix.js, routerlinkrules.js and leaveguard.js, so
// no import cycle occurs.

import './tooltip.js';
import { iconHref, adoptIcons } from './sprite.js';
import { fuzzyScore } from './fuzzy.js';
import { searchText, prefixOf, typedPrefix, labelPrefix, bareRouter, routerQuery, routerSuggest } from './routerprefix.js';
import { buildChanged } from './buildrules.js';
import { selfReload } from './leaveguard.js';
import { propRefusal, tagRefusal } from './elrules.js';
import { routerLinks, wholeState, lost, routerName, LINK_WORDS, lostTitle } from './routerlinkrules.js';

// A tip is data-sode-tip on the control itself; tooltip.js draws it. pos is 'top', 'start' or 'end', or 'top start' or
// 'top end' (data-sode-tip-pos); a call with no pos keeps the side the control has. A blank text clears the tip, so no
// empty bubble shows.
export function setTip(node, text, pos) {
  const t = text == null ? '' : String(text).trim() ? String(text) : '';
  if (!t) return void node.removeAttribute?.('data-sode-tip');
  if (node.getAttribute?.('data-sode-tip') !== t) node.setAttribute('data-sode-tip', t);
  if (pos) node.setAttribute('data-sode-tip-pos', pos);
}

// A send or a pending answer with no Server link.
export const LINK_DOWN = LINK_WORDS.server;

export const $ = (id) => document.getElementById(id);

// A line that hides when empty; an unchanged text is not written again (a redraw each second must not restart a
// screen reader).
export function showNote(n, text) {
  if (n.textContent !== text) n.textContent = text;
  n.hidden = !text;
}

// The text of a Settings label without the Access preset badge that the Save path puts in it (settingssave.js).
export function labelText(node) {
  if (!node) return undefined;
  if (!node.querySelector('.sode__preset-mark')) return node.textContent;
  const copy = node.cloneNode(true);
  for (const m of copy.querySelectorAll('.sode__preset-mark')) m.remove();
  return copy.textContent;
}

// props is a class string or an object; a key the element has as a property is set as one, any other as an attribute.
// The key tip sets the element's tip (setTip), and tipPos ('top', 'start' or 'end') sets its side.
// Kids are appended, so text stays text. elrules.js refuses a bad tag and HTML, handler and javascript: keys.
export function el(tag, props, ...kids) {
  // The pattern sits here, not only in elrules.js, so CodeQL sees the guard in front of createElement.
  if (typeof tag !== 'string' || !/^[a-z][a-z0-9-]*$/.test(tag)) throw new TypeError(tagRefusal(tag));
  const e = document.createElement(tag);
  const tipping = {};
  if (typeof props === 'string') e.className = props;
  else if (props)
    for (const [k, v] of Object.entries(props)) {
      if (v == null) continue;
      if (k === 'tip' || k === 'tipPos') {
        tipping[k] = v;
        continue;
      }
      const no = propRefusal(k, v);
      if (no) throw new TypeError(no);
      if (k === 'class') e.className = v;
      else if (k in e) e[k] = v;
      else if (v !== false) e.setAttribute(k, v === true ? '' : v);
    }
  for (const k of kids) if (k != null) e.append(k);
  if (tipping.tip != null) setTip(e, tipping.tip, tipping.tipPos);
  return e;
}

export const S = {
  cfg: null,
  configPath: '',
  version: '',
  installUid: '', // from the hello; Item links name it
  noAdministrator: false, // users and no Administrator: the page shows the recovery banner
  notSaved: false,
  backupFailed: null, // { at, why } after a scheduled backup that was not made (backupstatus.js)
  historyUnsaved: null, // { n, err } while the History file does not take entries (historyunsaved.js).
  logUnsaved: null, // The same for the Communication Log.
  setup: null, // setupwizard.js
  levelDefaults: [],
  wsState: 'connecting',
  wsLost: false,
  wsErr: '',
  ws: null,
  hist: [],
  histMore: false,
  histLoading: false,
  result: null,
  newId: null,
  prevNumbering: null,
  myRights: null,
  users: [], // the hello's sign-in list, [{name, len}]; len 0 is no PIN
  userNames: [],
  // Every router, the first one first: each with its uid and settings (ROUTER_SETTINGS), as the hello's routers list
  // sends them. Read one router's names, tally, levels and link with routerData.
  routers: [],
};

// The state of every router, by the UID of the hello's routers list, the default router first. Before the first hello
// it holds one record under a blank UID. A hello fills the default router's record in place, so a reference to it stays
// good. Tests set its fields (off, numbering, defaultLevels) through routerData('').
const routerMap = new Map([['', newRouter({})]]);

// routerData is the one accessor for the names, tally, Via rows, Protects, levels (with numbering and default levels)
// and link of one router. Blank, or a UID that the hello did not list, is the default router (the first of S.routers);
// routerKnown tells the two apart. Tests set the fields of routerData('') to give the default router names.
export const routerData = (uid) => (uid && routerMap.get(uid)) || routerMap.get(S.routers[0]?.uid || '');

// isDefaultRouter: rt (a routerData record) is the default router's.
export const isDefaultRouter = (rt) => rt === routerData('');

// otherRouter gives the record of a router after the default router, or null for the default router or an unknown UID.
const otherRouter = (uid) => {
  const rt = uid && routerMap.get(uid);
  return rt && !isDefaultRouter(rt) ? rt : null;
};

// routerKnown: the hello lists this router. Blank is the first router. Before a hello, nothing can be sent, so every
// UID counts.
export const routerKnown = (uid) => !uid || !S.routers.length || S.routers.some((r) => r.uid === uid);

// The UID that a take sends for an item's router, the default router's too. So a reorder of the routers cannot move
// the take to another router. A UID that the hello no longer lists stays, so the server refuses it and nothing goes to
// another router. An item with no UID is on the default router: blank only before the first hello.
export const routerOfItem = (it) => it?.router || routerData('').uid || '';
// itemsKnown: every item is on a router that the hello lists.
export const itemsKnown = (...its) => its.every((it) => routerKnown(routerOfItem(it)));

// Each router's Via rows, the first router first, as `[[uid, via]]` (viarules.js fedThrough). uid is the router's own
// UID.
export const viaByRouter = () => [...routerMap.values()].map((r) => [r.uid, r.via]);

// sameEnd: the same number on the same router.
export const sameEnd = (a, b) => !!a && !!b && a.n === b.n && routerOfItem(a) === routerOfItem(b);

// The prefixes of every router, the first one first.
const prefixes = () => (S.routers.length ? S.routers.map((r) => r.prefix) : [routerData('').prefix]);
const many = () => S.routers.length > 1;

// routerNamed is the router that the start of the text names, as a routerData UID. That is a prefix with digits (A.23,
// A23, typedPrefix), or a prefix or router title before a name (B.cam, Truck cam, routerQuery). It is blank for the
// first router, and null when the text names no router.
export function routerNamed(q) {
  const p = typedPrefix(q, prefixes()) || routerQuery(q, S.routers)?.prefix;
  if (!p) return null;
  const rt = [...routerMap.values()].find((r) => r.prefix === p);
  if (!rt) return null;
  return isDefaultRouter(rt) ? '' : rt.uid;
}
// The router whose prefix the text starts with, as a routerData UID: blank for none or the first router.
export const routerOfText = (q) => routerNamed(q) || '';
// queryRest is the text after the router part that routerNamed reads, or all of q when it names no router.
export function queryRest(q) {
  if (typedPrefix(q, prefixes())) return prefixOf(q).text;
  return routerQuery(q, S.routers)?.text ?? q;
}
// routerHints are the routers that typed text could start to name (routerSuggest), as menu rows: picking one puts
// "C." in the box. num is blank, so numText shows "C.".
export const routerHints = (q) =>
  routerSuggest(q, S.routers).map((r) => ({
    hint: true,
    uid: r.uid,
    prefix: r.prefix,
    num: '',
    name: r.title || `Router ${r.prefix}`,
    label: `${r.prefix}.`,
  }));

function newRouter(r) {
  return {
    uid: r.uid || '',
    prefix: r.prefix || '',
    title: r.title || '',
    off: r.numberOffset ?? 0,
    levels: r.levels || [],
    levelBy: new Map((r.levels || []).map((l) => [l.ui, l])),
    numbering: r.levelNumbering || '1',
    defaultLevels: r.defaultLevels || '',
    srcs: [],
    dsts: [],
    srcBy: new Map(),
    dstBy: new Map(),
    tally: new Map(),
    via: new Map(),
    namesAt: null,
    namesSavedAt: null, // the hello's savedAt: names from the saved names table, until a read.
    prot: new Map(), // the Protects (protectsOf): dst → Map(level → {dev, kind}), from the router
    protBy: new Map(), // Sode's record of them: dst → {by, device, levels}
    protectDevice: r.protectDevice || 0, // Sode's device number on the router.
    protectAt: r.protectAt || null, // while the link is not up: when it went down, the age of the Protect rows.
    link: null,
    addr: '',
    err: '',
    never: false, // the link was not up one time since the start or the last address change (server's status)
  };
}

// The settings of a router in the hello's routers list, by the attribute of its one Save key router/<uid>/<attribute>.
// levels is the level list there; its length is the levels setting. Keep in step with helloRouter in
// internal/app/messages.go.
export const ROUTER_SETTINGS = Object.freeze([
  'prefix',
  'title',
  'address',
  'matrix',
  'levels',
  'levelWireOffset',
  'levelNumbering',
  'defaultLevels',
  'numberOffset',
  'nameRereadSeconds',
  'nameLength',
  'nameRequests',
  'tallyResyncSeconds',
  'fireMode',
  'salvoGroup',
  'protectDevice',
]);

// The value of one setting of router r of S.routers, as its one Save key holds it.
export const routerSetting = (r, attr) => (attr === 'levels' ? (r?.levels || []).length : r?.[attr]);

// The hello's routers list: one record for each router in routerMap. S.routers comes first: with two or more routers,
// the items of the default router show its prefix too.
function setRouters(list) {
  S.routers = list.map((r) => ({
    ...Object.fromEntries(ROUTER_SETTINGS.map((k) => [k, r[k]])),
    uid: r.uid,
    prefix: r.prefix || '',
    title: r.title || '',
    address: r.address || '',
    matrix: r.matrix || 0,
  }));
  const lead = [...routerMap.values()][0];
  routerMap.clear();
  const { link, addr, err, never } = lead;
  // The default router's link fields stay. So the hello's status keeps the last error of an unchanged address, as a
  // status message does.
  Object.assign(lead, newRouter(list[0] || {}), { link, addr, err, never });
  routerMap.set(lead.uid, lead);
  fillRouter(lead, list[0] || {});
  for (const r of list.slice(1)) {
    const st = newRouter(r);
    routerMap.set(st.uid, st);
    fillRouter(st, r);
  }
}

function fillRouter(st, r) {
  setNames(r.srcs || [], r.dsts || [], st);
  st.namesAt = r.at ?? null;
  st.namesSavedAt = r.savedAt || null;
  applyTally(r.tally || [], st.tally);
  st.via = viaMap(r.via);
  setRouterStatus(st, r.status || {});
  applyProtect(r.protected || [], st);
  applyProtectBy(st, r.protectBy);
}

// protectsOf gives the Protects of one router (a routerData UID; blank is the default router). prot is dst →
// Map(level → {dev, kind}). by is Sode's record, dst → {by, device, levels}. device is Sode's device number on the
// router.
export function protectsOf(uid = '') {
  const rt = routerData(uid);
  return { prot: rt.prot, by: rt.protBy, device: rt.protectDevice };
}

// err is the last error, kept while the link connects again. A new address or an up link clears it.
function setRouterStatus(st, m) {
  if ((m.addr || '') !== st.addr) st.err = '';
  st.link = m.router || null;
  st.addr = m.addr || '';
  st.never = !!m.never;
  if (m.err) st.err = m.err;
  else if (st.link === 'up') st.err = '';
}

export function toggle(set, k) {
  if (set.has(k)) set.delete(k);
  else set.add(k);
}

const listeners = {};
// Returns a function that removes fn, for a module that can stop (a panel run).
export const on = (ev, fn) => {
  (listeners[ev] ||= []).push(fn);
  return () => {
    const l = listeners[ev];
    const i = l.indexOf(fn);
    if (i >= 0) l.splice(i, 1);
  };
};
// The removal waits a microtask: one inside emit would skip the next listener.
export const once = (ev, fn) => {
  const off = on(ev, (...a) => {
    queueMicrotask(off);
    fn(...a);
  });
};
// Runs before earlier listeners: for a module that must refresh its memo before views read it.
export const onFirst = (ev, fn) => {
  (listeners[ev] ||= []).unshift(fn);
};
export const emit = (ev, ...args) => {
  for (const fn of listeners[ev] || []) fn(...args);
};

// A Map, so a message type such as "constructor" never reaches an Object.prototype method.
const handlers = new Map();
export const onMsg = (t, fn) => {
  if (handlers.has(t)) throw new Error(`onMsg('${t}') is already handled`);
  handlers.set(t, fn);
};

// The number offset of the default router.
export const off = () => routerData('').off;

// Every item has router, the UID of its router (none before the first hello). An item of a router after the first has
// prefix, and its label shows the prefix (B.23). num stays the number alone, so a search of that router's list matches
// it. With two or more routers, an item of the first router has prefix too (A.23).
// An item of a router that the hello does not list keeps that UID in router and shows no prefix.
export function item(n, name, uid = '') {
  const rt = otherRouter(uid);
  if (n < 0) return { n, name: '', num: 'nothing', lname: '', label: 'nothing', ...(uid && { router: uid }) }; // nothing routed
  const gone = !routerKnown(uid);
  const num = String(n + (rt ? rt.off : off()));
  const prefix = rt ? rt.prefix : many() && !gone ? S.routers[0].prefix : '';
  const shown = prefix ? `${prefix}.${num}` : num;
  const it = { n, name, num, lname: name.toLowerCase(), label: name ? `${shown} ${name}` : shown };
  const router = rt || gone ? uid : routerData('').uid;
  if (router) it.router = router;
  if (prefix) it.prefix = prefix;
  return it;
}
const listed = (uid, side) => (routerKnown(uid) ? routerData(uid)[side] : null);
export const srcItem = (n, name = '', uid = '') => listed(uid, 'srcBy')?.get(n) || item(n, name, uid);
export const dstItem = (n, name = '', uid = '') => listed(uid, 'dstBy')?.get(n) || item(n, name, uid);
export const srcLabel = (n, uid = '') => srcItem(n, '', uid).label;
// The number as shown: with its router prefix when there are two or more routers (B.23).
export const numText = (it) => (it.prefix ? `${it.prefix}.${it.num}` : it.num);
// Number is muted and fixed-width so it cannot run into a name starting with a digit.
export const labelNode = (it) => el('span', 'sode__lbl', el('span', 'sode__lbl-n', numText(it)), ...(it.name ? [' ', it.name] : []));
export const dstLabel = (n, uid = '') => dstItem(n, '', uid).label;
// endSrcLabel: the label of a source end { router, n } of any router, as a Via row's origin names it.
export const endSrcLabel = (e) => srcLabel(e.n, routerOfItem(e));
export const tallyText = (s, uid = '') => (s == null ? 'unknown' : s < 0 ? 'nothing' : srcLabel(s, uid));

let retry = 1000;

// Browsers cannot see ping frames; the server sends {"t":"ping"} about every 5s. A socket quiet for
// STALE_MS is dead even if OPEN; nothing is sent into one quiet for FRESH_MS.
// ws.lastRx is when anything last arrived.
const STALE_MS = 15000;
const FRESH_MS = 7000;
const quiet = (ws) => Date.now() - ws.lastRx;

// A dead link's close event can be long in coming, so report the loss now, one time.
function drop(ws) {
  const lost = ws.onclose;
  ws.onclose = ws.onmessage = null;
  try {
    ws.close();
  } catch {
    /* already closed */
  }
  lost?.({ stale: true });
}

export function connect() {
  const url = new URL('ws', document.baseURI);
  url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:';
  // The page's first socket is open already (early.js).
  const early = globalThis.sodeSocket;
  delete globalThis.sodeSocket;
  const ws = early ? early.ws : new WebSocket(url);
  S.ws = ws;
  S.wsState = 'connecting';
  emit('conn');
  const watch = setInterval(() => {
    if (ws.readyState === WebSocket.OPEN && quiet(ws) > STALE_MS) drop(ws);
  }, 1000);
  // at is when the event came, for one that early.js kept.
  const onopen = (e, at = Date.now()) => {
    ws.lastRx = at;
    retry = 1000;
    S.wsState = 'up';
    S.wsLost = false;
    emit('conn');
  };
  const onclose = (e) => {
    clearInterval(watch);
    // The why for the Lost link banner. A browser gives no more than the close code: 1006 is a drop with no close frame.
    S.wsErr = `${location.host}: ` + (e?.stale ? `no data for ${STALE_MS / 1000} s` : `connection closed (code ${e?.code}${e?.reason ? `, ${e.reason}` : ''})`);
    S.ws = null;
    S.wsState = 'down';
    S.wsLost = true;
    S.histLoading = false;
    emit('wsclose');
    emit('conn');
    setTimeout(connect, retry);
    retry = Math.min(retry * 2, 10000);
  };
  const onmessage = (e, at = Date.now()) => {
    ws.lastRx = at;
    handle(JSON.parse(e.data));
  };
  const wire = () => Object.assign(ws, { onopen, onclose, onmessage });
  if (!early) return wire();
  // In a later task, as a socket's own events are: the entry module has then run to its end. early.js keeps what comes
  // until then. A socket that closed before this goes through onclose too, so the page knows that it started offline.
  setTimeout(() => {
    wire();
    for (const [at, e] of early.kept) {
      try {
        ws[`on${e.type}`]?.(e, at);
      } catch (err) {
        // One bad message must not lose the ones after it.
        reportError(err);
      }
    }
  });
}

export function wsSend(m) {
  const ws = S.ws;
  if (!ws || ws.readyState !== WebSocket.OPEN) return false;
  if (quiet(ws) > FRESH_MS) {
    drop(ws);
    return false;
  }
  ws.send(JSON.stringify(m));
  return true;
}

// One message and its answer of type resultT, matched by id. msg keeps its literal t at the call site: the policy
// test reads the types from the source. With no link, or when the socket closes first, it answers { ok: false, err }.
// sent marks the second case: the server can still run the message, so its result is not known.
const waiting = new Map();
const asked = new Set();
let askSeq = 0;
export function request(resultT, msg) {
  if (!asked.has(resultT)) {
    asked.add(resultT);
    onMsg(resultT, (m) => {
      const done = waiting.get(m.id);
      waiting.delete(m.id);
      done?.(m);
    });
  }
  const id = ++askSeq;
  return new Promise((resolve) => {
    if (!wsSend({ ...msg, id })) return resolve({ ok: false, err: LINK_DOWN });
    waiting.set(id, resolve);
  });
}
on('wsclose', () => {
  for (const done of waiting.values()) done({ ok: false, err: LINK_DOWN, sent: true });
  waiting.clear();
});

function handle(m) {
  switch (m.t) {
    case 'hello':
      // This page's code is from the old build, and the new server can send messages it does not know.
      if (buildChanged(S.version, m.version)) {
        selfReload();
        return;
      }
      // The prefix changed while this socket was down, so the reload message never came.
      if (routerData('').prefix && m.routers?.[0]?.prefix && routerData('').prefix !== m.routers[0].prefix) {
        selfReload();
        return;
      }
      S.prevNumbering = S.cfg && { mode: routerData('').numbering, max: routerData('').levels.length };
      S.cfg = m.cfg;
      S.versions = m.versions || {};
      emit('helloCfg', m.cfg);
      S.configPath = m.configPath;
      S.version = m.version || '';
      S.installUid = m.installUid || '';
      S.users = m.users || [];
      S.userNames = S.users.map((u) => u.name);
      S.noAdministrator = !!m.noAdministrator;
      S.notSaved = !!m.notSaved;
      S.historyUnsaved = m.historyUnsaved || null;
      S.logUnsaved = m.logUnsaved || null;
      S.backupFailed = m.backupFailed || null;
      S.setup = m.setup || null;
      S.levelDefaults = m.levelDefaults || [];
      setRouters(m.routers || []);
      S.hist = m.history || [];
      S.histMore = m.more;
      // A page asked for before this snapshot is for a replaced list and is ignored (takePage):
      // do not wait for it.
      S.histLoading = false;
      emit('helloData');
      emit('hello');
      emit('conn');
      break;
    // tally, names and status name their router; one with no routerUid is from a server with one router.
    // namesFrom names the router that answered (rereadnames.js), apart from 'names', whose listeners take no argument.
    case 'names': {
      // A late message of a removed router must not land on the first router.
      if (!routerKnown(m.routerUid)) break;
      const rt = routerData(m.routerUid);
      setNames(m.srcs, m.dsts, rt);
      rt.namesAt = m.at;
      emit('names');
      emit('namesFrom', rt.uid);
      break;
    }
    case 'namesChecked': {
      // A late message of a removed router must not land on the first router.
      if (!routerKnown(m.routerUid)) break;
      const rt = routerData(m.routerUid);
      rt.namesAt = m.at;
      emit('namesChecked');
      emit('namesFrom', rt.uid);
      break;
    }
    case 'tally': {
      // A late message of a removed router must not land on the first router.
      if (!routerKnown(m.routerUid)) break;
      const rt = routerData(m.routerUid);
      applyTally(m.u, rt.tally);
      // Panel pages keep one tally feed for each router that the panel uses (panelrun.js).
      emit('tallyRows', m.u, rt.uid);
      emit('tally');
      break;
    }
    case 'viaRows': {
      // A late message of a removed router must not land on the first router.
      if (!routerKnown(m.routerUid)) break;
      // The whole set of one router (internal/app/pagevia.go).
      routerData(m.routerUid).via = viaMap(m.rows);
      emit('viaRows');
      emit('tally');
      break;
    }
    case 'protected': {
      // A late message of a removed router must not land on the first router.
      if (!routerKnown(m.routerUid)) break;
      const rt = routerData(m.routerUid);
      applyProtect(m.u, rt);
      if (m.by) applyProtectBy(rt, m.by);
      emit('protectedRows', rt.uid);
      emit('tally');
      break;
    }
    case 'status': {
      // A late message of a removed router must not land on the first router.
      if (!routerKnown(m.routerUid)) break;
      setRouterStatus(routerData(m.routerUid), m);
      emit('conn');
      break;
    }
    case 'ping':
      break;
    case 'reload':
      selfReload();
      break;
    case 'logPage':
    case 'uptimeResult':
    case 'logAdd':
      emit(m.t, m);
      break;
    default: {
      const fn = handlers.get(m.t);
      if (typeof fn === 'function') fn(m);
    }
  }
}

// to: the state of one router (routerData).
function setNames(srcs, dsts, to) {
  to.srcs = srcs.map(([n, name]) => item(n, name, to.uid));
  to.dsts = dsts.map(([n, name]) => item(n, name, to.uid));
  to.srcBy = new Map(to.srcs.map((i) => [i.n, i]));
  to.dstBy = new Map(to.dsts.map((i) => [i.n, i]));
}

// The Via rows of one router by dst and level.
function viaMap(rows = []) {
  const out = new Map();
  for (const r of rows || []) {
    if (!out.has(r.dst)) out.set(r.dst, new Map());
    out.get(r.dst).set(r.level, r);
  }
  return out;
}

function applyTally(list, tally) {
  for (const [d, l, s] of list) {
    let t = tally.get(d);
    if (!t) tally.set(d, (t = new Map()));
    t.set(l, s);
  }
}

// [dst, level, device, kind]; device -1 clears. A row with no kind is a Protect. rt is a routerData record.
function applyProtect(list, rt) {
  const { prot } = rt;
  for (const [d, l, dev, kind = 1] of list) {
    let t = prot.get(d);
    if (dev < 0) {
      if (t) t.delete(l);
      if (t && !t.size) prot.delete(d);
      continue;
    }
    if (!t) prot.set(d, (t = new Map()));
    t.set(l, { dev, kind });
  }
}

const byDst = (list) => new Map((list || []).map((r) => [r.dst, r]));

function applyProtectBy(rt, list) {
  rt.protBy = byDst(list);
}

export function connState() {
  const ws = { up: ['ok', 'Server connected'], connecting: ['warn', 'Server connecting'], down: ['error', 'Server disconnected'] }[S.wsState];
  const list = linkList();
  // rt: the first router's link.
  const { state: dot, word } = list[0];
  const whole = S.wsState === 'up' ? wholeState(list) : '';
  const lead = routerData('');
  let down = null;
  if (S.wsLost) {
    down = { title: lostTitle(LINK_WORDS.server), err: S.wsErr, links: [false, null], routers: list.length > 1 ? list : undefined };
  } else if (list.length === 1 && S.wsState === 'up' && lead.link === 'down' && !lead.addr && !S.setup) {
    down = { title: 'No router set', text: 'Set the router address in Settings.' };
  } else if (list.length === 1 && whole === 'down') {
    down = { title: lostTitle(LINK_WORDS.router), err: lead.err, links: [true, false] };
  } else if (whole === 'down') {
    // Sode is Down: one hop for each router.
    const err = list.map((r) => (r.err ? `${routerName(r)}: ${r.err}` : '')).filter(Boolean);
    down = { title: lostTitle(LINK_WORDS.every), err: err.join('\n'), links: [true, false], routers: list };
  }
  // ok: every link up. degraded: the lost routers while Sode is Degraded, with no banner.
  return {
    ws,
    rt: [dot, `Router ${word}`],
    down,
    degraded: !down && whole === 'degraded' ? list.filter(lost) : [],
    ok: ws[0] === 'ok' && !down && list.every((r) => r.state === 'ok'),
  };
}

// The Router link of every router, in config order (routerlinkrules.js).
export const linkList = () => routerLinks(S, routerData);

export function routerTitle() {
  const show = S.cfg?.routerShow || 'address';
  if (show === 'none') return ['', false];
  const { title, addr } = routerData('');
  if (show === 'name' && title) return [title, true];
  return [addr, false];
}

// The video router's icon in the status and the Lost link banner. Lucide's `router` is a Wi-Fi router, which the
// SW-P-08 matrix is not. The owner picked Lucide's `server-nas` (lucide-static 1.56.0). The kit's sprite is an older
// Lucide without it, so sodeicons.svg holds a copy.
export const routerIcon = () => 'sode-server-nas';

// The page starts below a fixed banner (the desktop one; the phone's has its own column):
// publish the fixed, showing banner's height as --sode-down-h.
const banners = new Set();
let downObs;
function publishDownHeight() {
  let h = 0;
  for (const b of banners) {
    // The exact height: offsetHeight rounds, and a page placed by it could start a fraction of a pixel under the banner.
    if (!b.hidden && getComputedStyle(b).position === 'fixed') h = Math.max(h, b.getBoundingClientRect().height);
  }
  document.documentElement.style.setProperty('--sode-down-h', `${h}px`);
}
// The phone shows only the head of "Lost link: …" while a field has the focus (mobile.css).
function downTitle(title) {
  const [head, ...rest] = title.split(': ');
  return el('span', null, head, rest.length ? el('span', 'sode__down-rest', `: ${rest.join(': ')}`) : null);
}
// Redraw only when content changes: each redraw would re-announce the alert.
export function renderDown(box, c, linkOf = () => null) {
  box.hidden = !c.down;
  if (typeof ResizeObserver !== 'undefined' && typeof document !== 'undefined' && !banners.has(box)) {
    downObs ??= new ResizeObserver(publishDownHeight);
    // The phone banner is fixed only while the Lock is up (mobile.css): re-measure when that flips.
    if (!banners.size) new MutationObserver(publishDownHeight).observe(document.documentElement, { attributes: true, attributeFilter: ['data-sode-lock'] });
    banners.add(box);
    downObs.observe(box);
  }
  if (downObs) publishDownHeight();
  // A router's link goes to connecting and back at each try. The banner does not show it, and a new draw takes the focus
  // and the press from its link.
  const key = c.down ? JSON.stringify([c.down, routerData('').addr, routerData('').title], (k, v) => (k === 'link' ? undefined : v)) : '';
  if (box.dataset.key === key) return;
  box.dataset.key = key;
  if (!c.down) return box.replaceChildren();
  const { title, text, err, links, routers } = c.down;
  // links[k] is the wire into node k + 1: true ok, false lost, null unknown (past a lost link).
  const wire = (ok) => {
    const [tone, word] = ok === true ? ['ok', 'ok'] : ok === false ? ['error', 'lost'] : ['idle', 'unknown'];
    return el('span', `sode__down-link sode__down-link--${tone}`, el('span', 'sode__down-word', icon(STATE_GLYPH[tone], false), word));
  };
  // The icon and the name are one item, so the icon stays on the line of the name when the node wraps.
  const node = (glyph, ok, name, ...more) =>
    el(
      'span',
      'sode__down-node' + (ok === false ? ' sode__down-node--down' : ok === null ? ' sode__down-node--unknown' : ''),
      el('span', 'sode__down-name', icon(glyph, false), name),
      ...more,
    );
  // With more than one router, the last wire leads to a node for each router. One wire cannot say which routers are
  // lost, so while the Server link is up, each node says the state of its router.
  const own = routers && links?.[0] === true;
  const routerNodes = (routers || [routerData('')]).map((r) =>
    node(
      routerIcon(),
      links?.[1],
      `${routerName(r)} `,
      el('span', 'bl-text-mono', r.addr || '?'),
      own ? el('span', 'sode__down-word', icon(STATE_GLYPH[r.state] || STATE_GLYPH.idle, false), r.word) : null,
    ),
  );
  box.replaceChildren(
    ...[
      el('div', 'sode__down-head', el('div', 'sode__down-title', icon('unplug', false), downTitle(title)), linkOf(c.down)),
      links &&
        el(
          'div',
          'sode__down-map',
          node('monitor', true, 'This browser'),
          // A wire and the node it leads to wrap as one, so a line never starts with a loose wire.
          el('span', 'sode__down-hop', wire(links[0]), node('server', links[0], 'Sode server')),
          el('span', 'sode__down-hop', wire(links[1]), ...routerNodes),
        ),
      text && el('div', null, text),
      err && el('div', 'sode__down-why', el('span', null, 'Reason'), el('span', 'bl-text-mono', err)),
    ].filter(Boolean),
  );
}

export const sentence = (t) => {
  const s = String(t || '').trim();
  return s && s[0].toUpperCase() + s.slice(1) + (/[.!?…]$/.test(s) ? '' : '.');
};

// names: names already in use (any case). old: the name being edited, which is allowed to change case.
// reserved: a name that no item is allowed to have.
export function nameProblem(name, names, { noun = 'item', old = '', max = 32, reserved = '' } = {}) {
  const n = name.trim();
  if (!n) return 'Name required.';
  if ([...n].length > max) return `Names are at most ${max} characters.`;
  if (reserved && n.toLowerCase() === reserved.toLowerCase()) return `“${n}” is already in use.`;
  if (names.some((x) => x.toLowerCase() === n.toLowerCase() && x.toLowerCase() !== old.toLowerCase())) {
    return `There is already a ${noun} named “${n}”.`;
  }
  return '';
}

// linked: the Server link and one or more Router links are up. While Sode is Degraded a take can still go to a router
// that is up; planBlocked refuses a route to a router with no link. firstLinked: the default router's link is up.
export const linked = () => !!S.ws && S.wsState === 'up' && linkList().some((r) => r.link === 'up');
export const firstLinked = () => !!S.ws && S.wsState === 'up' && routerData('').link === 'up';

// needsLink buttons look disabled through a class and aria-disabled, not the disabled attribute, so a
// focused button keeps focus; a press still goes through planBlocked.
// why: the reason in place of the link's.
export function setLinkDisabled(b, off, why = '') {
  b.classList.toggle('disabled', off);
  b.setAttribute('aria-disabled', String(off));
  if (b.hasAttribute('data-commit')) commitLook(b);
  whyTip(b, off ? why || linkWhy() : '');
}
// Why a control is off, said in its tip. data-sode-tip-live keeps the control's own tip until why is '' again.
export function whyTip(b, why) {
  if (why) {
    if (!b.hasAttribute('data-sode-tip-live')) b.setAttribute('data-sode-tip-live', b.getAttribute('data-sode-tip') || '');
    setTip(b, why);
  } else if (b.hasAttribute('data-sode-tip-live')) {
    setTip(b, b.getAttribute('data-sode-tip-live'));
    b.removeAttribute('data-sode-tip-live');
  }
}
// Off for a reason that a person can act on ('' is on). Not the disabled attribute: the focus reaches the control, and a
// press shows the reason and does nothing else (tooltip.js).
export function setOff(b, why) {
  b.toggleAttribute('data-sode-off', !!why);
  b.classList.toggle('disabled', !!why);
  for (const [k, v] of [
    ['aria-disabled', 'true'],
    ['aria-description', why],
  ])
    if (why) b.setAttribute(k, v);
    else b.removeAttribute(k);
  whyTip(b, why);
}
export const linkWhy = () => (!S.ws || S.wsState !== 'up' ? LINK_WORDS.server : linkList().length > 1 ? LINK_WORDS.every : LINK_WORDS.router);

// The kit's pending look (GUIDE.md rule 2): the label stays, and bl-btn--async on the button keeps its size.
export function loadingLook(b, on) {
  b.classList.toggle('bl-btn--loading', on);
  if (on) b.setAttribute('aria-busy', 'true');
  else b.removeAttribute('aria-busy');
}

// A part that comes and goes on a press keeps its room (AGENTS.md, Buttons stay in place). The kit's [hidden] gives the
// room away, so base.css has [data-slot-off] in its place.
export const showSlot = (node, on) => node.toggleAttribute('data-slot-off', !on);

// docs/color-roles.md: bl-btn--commit is never on a disabled button (the kit keeps its amber rim). data-commit holds
// the wish; call again after each change to disabled. want undefined keeps the wish.
export function commitLook(b, want) {
  if (!b) return b;
  if (want !== undefined) b.toggleAttribute('data-commit', !!want);
  b.classList.toggle('bl-btn--commit', b.hasAttribute('data-commit') && !b.disabled && !b.classList.contains('disabled'));
  return b;
}
export function needsLink(b) {
  b.dataset.needsLink = '';
  setLinkDisabled(b, !linked());
  return b;
}
on('conn', () => {
  for (const b of document.querySelectorAll('[data-needs-link]')) setLinkDisabled(b, !linked());
});

// The Server and Router status (.sode__state, bar.css): the link's icon (base) and a state glyph after it. A healthy,
// idle or info state has no color (dark cockpit); warn and error take the kit's icon color of the state. The glyph
// tells the state apart by its shape, also in greyscale. data-state is one of STATE_GLYPH's keys; the HTML leaves it
// out until the first paint. label is the spoken name with the state; count shows after the glyph, so it stays where
// the words hide. The icons are made only on a change: panel pages repaint often.
const STATE_GLYPH = { ok: 'circle-check', warn: 'loader-circle', caution: 'triangle-alert', error: 'circle-x', idle: 'circle-minus', info: 'circle-dot' };
const STATE_COLOR = { warn: 'bl-icon--warn', caution: 'bl-icon--warn', error: 'bl-icon--error' };
// The mark of a link state, the same in the header, the router list and Settings > Routers.
export function stateMark(state) {
  const glyph = icon(STATE_GLYPH[state]);
  if (STATE_COLOR[state]) glyph.classList.add(STATE_COLOR[state]);
  return glyph;
}
export function setDot(dotEl, textEl, [state, text], { base, label = text, count = '' } = {}) {
  if (dotEl.dataset.base !== base) {
    dotEl.dataset.base = base;
    delete dotEl.dataset.state;
    dotEl.replaceChildren(icon(base, false), el('span', 'sode__state-badge'), el('span', 'bl-num sode__state-count'));
    dotEl.removeAttribute('aria-hidden');
    dotEl.setAttribute('role', 'img');
  }
  if (dotEl.dataset.state !== state) {
    dotEl.dataset.state = state;
    dotEl.children[1].replaceChildren(stateMark(state));
    const own = dotEl.firstElementChild.classList;
    own.remove(...Object.values(STATE_COLOR));
    if (STATE_COLOR[state]) own.add(STATE_COLOR[state]);
  }
  if (dotEl.children[2].textContent !== count) dotEl.children[2].textContent = count;
  if (dotEl.getAttribute('aria-label') !== label) dotEl.setAttribute('aria-label', label);
  textEl.textContent = text;
}

// [score, item, rank] for each item of list that matches q (trimmed, lower case).
// names: the names only, never the numbers.
function scored(list, q, rank = 0, bonus = 0, names = false) {
  const out = [];
  for (const it of list) {
    const s = fuzzyScore(names ? { num: '', lname: it.lname } : it, q);
    if (s >= 0) out.push([s + bonus, it, rank]);
  }
  return out;
}
function best(out, n) {
  out.sort((a, b) => b[0] - a[0] || a[2] - b[2] || a[1].n - b[1].n);
  const top = out.slice(0, n).map((x) => x[1]);
  top.total = out.length; // how many matched before the cut
  return top;
}

// A.23 searches 23.
export function search(list, q, n = 8) {
  const { prefix } = routerData('');
  q = searchText(q, prefix, [], [prefix]);
  q = q?.trim().toLowerCase();
  if (!q) return [];
  return best(scored(list, q), n);
}

// boxSearch gives the matches of a patch box (kind 'src' or 'dst') across the routers. A router prefix with digits
// (B.42, B42) searches that router's numbers, and those matches always come first. Without the dot, the name matches
// of the whole text come after them, so "B42 MON" still shows. A bare number searches def, the default router of the
// box (a routerData UID). Other text searches the names of every router; on a tie, def comes first. keep drops items.
// An edited label of a pick ("A.23 cam", from "A.23 Cam 1") searches its router for the number and the rest ("23 cam").
// A prefix or router title before a name (B.cam, B cam, Truck cam) searches that router first, then every router.
// A router with nothing after it ("B.") gives all its items in number order, past n, as a list to browse (combobox).
// For the History search, more(uid) adds items to a router's list, and every makes a bare number search every router.
// name is a router (a routerData UID): the text is a name on it that a person edits (boxpick.js). Then digits and
// prefixes in the text are part of the name. That router's matches come first, then those of the others.
export function boxSearch(kind, text, { def = '', n = 8, keep = () => true, more = () => [], every = false, name = null } = {}) {
  const q = text.trim().toLowerCase();
  if (!q) return [];
  const listOf = (rt) => [...(kind === 'src' ? rt.srcs : rt.dsts), ...more(rt.uid)].filter(keep);
  if (name != null) {
    const home = routerData(name);
    return best(
      [...routerMap.values()].flatMap((rt) => (rt === home ? scored(listOf(rt), q, 0, 10000, true) : scored(listOf(rt), q, 1, 0, true))),
      n,
    );
  }
  const bare = bareRouter(text, S.routers);
  if (bare) {
    const all = listOf([...routerMap.values()].find((rt) => rt.prefix === bare)).sort((a, b) => a.n - b.n);
    return Object.assign(all, { total: all.length, browse: true });
  }
  const lp = labelPrefix(text, prefixes());
  const p = lp ? { ...lp, text: lp.text.toLowerCase() } : prefixOf(text);
  if (lp || typedPrefix(text, prefixes())) {
    const uid = routerNamed(lp ? `${lp.prefix}.${lp.num}` : text);
    if (uid == null) return Object.assign([], { total: 0 });
    const first = scored(listOf(routerData(uid)), p.text, 0, 10000);
    if (p.dot) return best(first, n);
    const seen = new Set(first.map((x) => x[1]));
    return best([...first, ...everyRouter(listOf, q, def).filter((x) => !seen.has(x[1]))], n);
  }
  const rq = routerQuery(text, S.routers);
  if (rq) {
    // Matches on the named router first, then the name matches of the whole text, so "B CAM 1" on A still shows.
    const rest = rq.text.toLowerCase();
    const first = scored(listOf(routerData(routerNamed(text))), rest, 0, 10000);
    const seen = new Set(first.map((x) => x[1]));
    return best([...first, ...everyRouter(listOf, q, def).filter((x) => !seen.has(x[1]))], n);
  }
  if ((/^\d+$/.test(q) && !every) || !many()) return search(listOf(routerData(def)), text, n);
  return best(everyRouter(listOf, q, def), n);
}
// The matches of q on every router; def ranks first on a tie.
function everyRouter(listOf, q, def) {
  const home = routerData(def);
  return [...routerMap.values()].flatMap((rt) => scored(listOf(rt), q, rt === home ? 0 : 1));
}
// The kit's red icon, for a failure that the words next to it name.
export function errorIcon(name) {
  const svg = icon(name);
  svg.classList.add('bl-icon--error');
  return svg;
}

export function icon(name, sm = true) {
  const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
  svg.setAttribute('class', sm ? 'bl-icon bl-icon--sm' : 'bl-icon');
  svg.setAttribute('viewBox', '0 0 24 24');
  svg.setAttribute('aria-hidden', 'true');
  const use = document.createElementNS('http://www.w3.org/2000/svg', 'use');
  use.setAttribute('href', iconHref(name));
  svg.append(use);
  return svg;
}

export const chevron = (open) => icon(open ? 'chevron-down' : 'chevron-right');

// Enter never submits the page. (An inline onsubmit would break the CSP, see http.go.)
if (typeof document !== 'undefined') {
  adoptIcons();
  document.addEventListener('submit', (e) => {
    if (e.target.matches?.('.sode__boxes, .sode-log__filters')) e.preventDefault();
  });
}
