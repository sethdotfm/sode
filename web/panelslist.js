// The panels page (/panels): a list on the left, the chosen panel on the right. Calls go over /api/v1
// with the user's session key. The server decides what a user can see and change (canEdit).
import { $, el, icon, on, setTip } from './core.js';
import { sizeText } from './gridmodel.js';
import { sessionFetch, jsonCall, startSession, signInAgain, onSessionKey } from './sessionkey.js';
import { paintOnline, paintOpenNow, openNow, watchBox, sameControl, MON_POLL_MS } from './panelsmon.js';
import {
  groupPanels,
  actionsFor,
  deleteStep,
  gridSize,
  actsText,
  actsShort,
  shareLabel,
  launchHref,
  editHref,
  listKey,
  stepPanel,
  afterWatch,
  emptyText,
} from './panelsrules.js';
import { resultStep, mac, keyLabel, ariaKeys } from './keys.js';
import { openShare } from './panelshare.js';
import { openPush } from './panelpush.js';
import { artLeftOut, SIGN_IN_ENDED } from './panelrules.js';
import { openAssign, askName } from './panelassign.js';
import { clashOf, renameRefusal } from './panelassignrules.js';
import { isGridPanel } from './gridpaneledges.js';
import { sendCopy } from './sendcopy.js';
import { layout, onLayout } from './layout.js';
import { desktopOnly } from './desktoponly.js';
import { statusBadge, panelStatus } from './brokenbadge.js';
import { guardNext } from './pressguard.js';
import { thumb } from './panelthumb.js';
import { withChips, noMatchText } from './panelchips.js';
import { chipRow, panelTags, holdHeight, letGo } from './panelchiprow.js';
import { liveChange, monitorOf, watchesOf } from './panelslive.js';

const DISARM_MS = 5000;
const S = { panels: [], cur: '', stay: false, armed: '', filter: '', me: '', trusted: false, loaded: false, gone: '' };
let disarm = 0;
// A read that began before a change of this page is older than the page, so it is dropped.
let edits = 0;
let polling = false;
// An action on an alert (panelwatch.js) changes the watches in Sode, so then the next read brings them.
let watchesOld = false;
let watchCalls = 0;
let pressing = false;
// Only the newest full read counts, and none counts for a user who left.
let loads = 0;
let failed = false;
// The list belongs to the user who loaded it: a sign-out or another user clears it, and the next key loads again.
let keyed = false;
let shownFor = null;
let chips = null;

const say = (text) => {
  const n = $('panels-note');
  n.textContent = text;
  n.hidden = !text;
};

const api = jsonCall(sessionFetch, { failed: (s) => `Sode answered ${s}` });

const groups = () => groupPanels(withChips(S.panels, chips.pressed()), S.me, S.trusted, S.filter);
const shownIds = () => groups().flatMap((g) => g.panels.map((p) => p.id));

const mine = (p) => p.owner.toLowerCase() === S.me.toLowerCase();
const owner = (p) => (mine(p) ? 'You' : p.owner);

function row(p) {
  const b = el('button', 'bl-menu__item sode-ov__item');
  b.type = 'button';
  b.dataset.id = p.id;
  b.setAttribute('aria-current', String(p.id === S.cur));
  // The open panel is the one the page acts on: the accent bar (sodeparts.css), as docs/color-roles.md says.
  b.classList.toggle('sode-cursor', p.id === S.cur);
  const online = el('span', 'sode-ov__online');
  online.dataset.online = p.id;
  const sub = `${owner(p)} · ${actsShort(p)}`;
  const who = el(
    'span',
    'sode-ov__who',
    el('strong', { class: 'sode-ov__line', title: p.name }, p.name),
    el('span', { class: 'bl-text-muted sode-ov__muted sode-ov__line', title: sub }, sub),
  );
  const badge = statusBadge(panelStatus(p));
  if (badge) who.append(badge);
  b.append(thumb(p, true), who, online);
  return b;
}

function list() {
  const nav = $('panels-list');
  const all = groups();
  nav.replaceChildren();
  for (const g of all) {
    nav.append(el('h2', 'bl-label sode-ov__group', g.title));
    for (const p of g.panels) nav.append(row(p));
  }
  if (all.length) return;
  const text = S.panels.length ? noMatchText(S.filter, chips.pressed()) : emptyText(S.loaded);
  if (!text) return;
  // The kit's empty state: its words, and Clear under them for a Find or chips with no hits.
  const empty = el('div', 'bl-empty sode-ov__empty', el('p', 'bl-empty__msg', text));
  if (S.loaded && S.panels.length) {
    const clear = el('button', 'bl-btn', 'Clear');
    clear.type = 'button';
    clear.dataset.clearFind = '';
    clear.addEventListener('click', () => {
      const find = $('panels-find');
      find.value = '';
      S.filter = '';
      chips.clear();
      draw();
      find.focus();
    });
    empty.append(el('div', 'bl-empty__actions', clear));
  }
  nav.append(empty);
}

function button(label, ico, cls, act, id) {
  const b = el('button', `bl-btn ${cls}`, icon(ico), ` ${label}`);
  b.type = 'button';
  b.dataset.act = act;
  b.dataset.id = id;
  return b;
}

function link(label, ico, cls, href, key) {
  const a = el('a', `bl-btn ${cls}`.trim(), icon(ico), ` ${label}`);
  a.href = href;
  if (key) {
    setTip(a, `${label} (${keyLabel(key)})`);
    a.setAttribute('aria-keyshortcuts', ariaKeys(key));
  }
  return a;
}

function detail(p) {
  const box = $('panels-detail');
  box.replaceChildren();
  if (!p && S.gone) box.append(el('p', 'bl-hint', `${S.gone} was deleted, or it is no longer shared with you.`));
  if (!p) return;
  // The phone keeps Launch and Open now (docs/panels-design.md, Phone and touch).
  const phone = layout() === 'phone';
  const acts = phone ? [] : actionsFor(p);
  const main = el('div', 'sode-ov__acts-main');
  main.append(link('Launch', 'play', '', launchHref(p.id), 'mod+enter'));
  if (acts.includes('edit')) main.append(link('Edit', 'pencil', '', editHref(p.id), 'mod+e'));
  if (acts.includes('copy')) main.append(button('Save a copy', 'copy', '', 'copy', p.id));
  if (acts.includes('delete')) {
    const armed = S.armed === p.id;
    main.append(button(armed ? 'Press again to delete' : 'Delete', 'trash-2', `${armed ? 'bl-btn--danger' : 'bl-btn--ghost'} sode-ov__delete`, 'delete', p.id));
  }
  const more = el('div', 'sode-ov__acts-more');
  if (acts.includes('push')) more.append(button('Push to panels', 'send', '', 'push', p.id));
  if (!phone && S.me) more.append(button('Send a copy', 'forward', '', 'send', p.id));
  if (!phone && (S.trusted || p.canEdit)) more.append(button('Assign to', 'monitor-smartphone', '', 'assign', p.id));
  if (acts.includes('share')) more.append(button('Share', 'share-2', '', 'share', p.id));
  const bar = el('div', 'sode-ov__acts', main, more.childElementCount ? more : null);
  const kv = el(
    'dl',
    'sode-ov__kv',
    el('dt', 'bl-text-muted', 'Owner'),
    el('dd', '', owner(p) + (p.canEdit ? '' : ' (you cannot edit this panel)')),
    el('dt', 'bl-text-muted', 'Acts as'),
    el('dd', '', actsText(p)),
    el('dt', 'bl-text-muted', 'Shared with'),
    el('dd', '', shareLabel(p.share, mine(p))),
  );
  box.append(
    el('h1', 'bl-text-strong sode-ov__title', p.name, statusBadge(panelStatus(p)) || ''),
    el(
      'div',
      'sode-ov__big',
      el('div', '', thumb(p), el('p', 'bl-hint', isGridPanel(p) ? gridSize(p) : sizeText(p.rows, p.cols)), panelTags(p)),
      el(
        'div',
        'sode-ov__pane',
        bar,
        phone ? desktopOnly('edit, share, assign or delete panels and manage their keys') : null,
        kv,
        watchBox(p, setWatch),
        openNow(p, openHandlers()),
      ),
    ),
  );
}

function draw() {
  $('panels-new').hidden = layout() === 'phone';
  chips.show(S.panels);
  const ids = shownIds();
  if (!S.gone && !(S.stay && S.panels.some((p) => p.id === S.cur)) && !ids.includes(S.cur)) S.cur = ids[0] || '';
  list();
  redetail();
  paintOnline(S.panels);
}

// A redraw of box replaces the focused control in it, so focus goes to the new one.
function keepFocus(box, redraw) {
  const f = document.activeElement;
  const same = box.contains(f) && sameControl(f);
  redraw();
  if (same) box.querySelector(same)?.focus({ preventScroll: true });
}
const redetail = () => keepFocus($('panels-detail'), () => detail(S.panels.find((p) => p.id === S.cur)));

// In a narrow window the list is above the open panel. A row that comes in there would push the panel's buttons away
// from the pointer, so the page scrolls by as much. The list keeps its height when a row goes, since the page cannot
// scroll up past its start. With the open panel out of view, the first row in view keeps its place.
function keepPlace(redraw) {
  const nav = $('panels-list');
  const seen = (n) => n.getBoundingClientRect().bottom > 0 && n.getBoundingClientRect().top < innerHeight;
  const box = $('panels-detail');
  const row = seen(box) ? null : [...nav.querySelectorAll('.sode-ov__item')].find(seen)?.dataset.id;
  const at = () => (row ? nav.querySelector(`[data-id="${CSS.escape(row)}"]`) : box)?.getBoundingClientRect().top;
  const was = at();
  holdHeight(nav);
  redraw();
  const now = at();
  if (now !== undefined && now !== was) window.scrollBy({ top: now - was, behavior: 'instant' });
}

const dialogOpen = () => [...document.querySelectorAll('[role="dialog"]')].some((d) => d.getClientRects().length);
// A redraw now would lose a click, or the button that a dialog gives the focus back to.
const busy = () => pressing || dialogOpen();

// Changes that other people saved, from the poll. The open panel stays open, also when Find no longer lists it: a
// change from elsewhere never puts another panel's buttons under the pointer. A held press, a dialog or a name field waits
// for the next poll.
function applyLive(next) {
  const c = liveChange(S.panels, next, S.cur);
  if (!c.list || busy() || document.activeElement?.matches('#panels-detail input[type="text"]')) return;
  if (c.open === 'gone') {
    S.gone = S.panels.find((p) => p.id === S.cur).name;
    S.armed = '';
  } else if (c.open === 'changed') S.gone = '';
  S.panels = c.panels;
  if (!S.cur) return draw();
  // The next redraw must not choose again either: a press on Delete draws, and it is for this panel.
  S.stay = true;
  keepPlace(() => {
    chips.show(S.panels);
    keepFocus($('panels-list'), list);
  });
  if (c.open !== 'same') redetail();
}

function paintWatches() {
  const p = S.panels.find((x) => x.id === S.cur);
  const box = $('panels-watch');
  if (p && box && !watchCalls) box.checked = !!p.watching;
  if (!busy()) paintOpenNow(p, openHandlers());
}

async function setWatch(id, on, instance = '') {
  watchCalls++;
  try {
    await api(`api/v1/panels/${id}/watch${instance ? `?instance=${encodeURIComponent(instance)}` : ''}`, { method: on ? 'POST' : 'DELETE' });
    edits++;
    const p = S.panels.find((x) => x.id === id);
    if (!p) return;
    Object.assign(p, afterWatch(p, instance, on));
  } catch (e) {
    say(e.message);
    draw();
  } finally {
    watchCalls--;
    // The box of the panel counts for each instance. A redraw while the press was out drew the old value.
    paintWatches();
  }
}

// A hide only changes this user's view; the next read brings the counts that leave it out.
async function setHide(id, instance, on) {
  try {
    await api(`api/v1/panels/${id}/instances/hide?instance=${encodeURIComponent(instance)}`, { method: on ? 'POST' : 'DELETE' });
    edits++;
    const p = S.panels.find((x) => x.id === id);
    if (p) {
      const name = instance.toLowerCase();
      p.hiddenInstances = (p.hiddenInstances || []).filter((d) => d !== name).concat(on ? [name] : []);
    }
    draw();
    refreshOnline();
  } catch (e) {
    say(e.message);
  }
}

// Renames the instance's device name: the page hears it down its stream (POST .../instances/rename). Answers null after
// it is sent, or after a clash is handed to the name dialog, else renameRefusal's {why}. keyless names a keyless
// page by its id; it has no watch and no name check.
async function rename(id, instance, name, keyless = '') {
  const p = S.panels.find((x) => x.id === id);
  try {
    await api(`api/v1/panels/${id}/instances/rename`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(keyless ? { keyless, name } : { instance, name }),
    });
    edits++;
    // The server moved the watch with the name; the poll does not carry watches.
    for (const k of ['watchingInstances', 'leftOutInstances']) if (p) p[k] = (p[k] || []).map((d) => (d === instance.toLowerCase() ? name.toLowerCase() : d));
    refreshOnline();
    return null;
  } catch (e) {
    const suggest = clashOf(e);
    if (suggest === null) return renameRefusal(e);
    askName(p || { name: 'This panel' }, name, suggest, (chosen) => rename(id, instance, chosen).then((r) => r && say(r.why)), 'rename');
    return null;
  }
}

// Reload from the Open now list: target is {instance}, {keyless} or {all: true}. The page reloads on its own.
async function reload(id, target) {
  try {
    await api(`api/v1/panels/${id}/instances/reload`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(target) });
    refreshOnline();
  } catch (e) {
    say(e.message);
  }
}

const openHandlers = () => ({ setWatch, setHide, rename, reload, trusted: S.trusted });

// Online marks and the Open now list change without a redraw, so a button that a person presses is not rebuilt.
async function refreshOnline() {
  if (!keyed || document.hidden || polling) return;
  if (!S.loaded) return void (failed && load());
  const began = edits;
  polling = true;
  try {
    const next = (await api('api/v1/panels')).panels;
    if (began !== edits) return;
    if (failed) say('');
    failed = false;
    applyLive(next);
    const watches = watchesOld && !watchCalls;
    if (watches) watchesOld = false;
    for (const p of next) {
      const old = S.panels.find((x) => x.id === p.id);
      if (old) Object.assign(old, monitorOf(p), watches ? watchesOf(p) : {});
    }
    paintOnline(S.panels);
    paintWatches();
  } catch {
    // The banner says when Sode is not there, and the next poll reads again.
  } finally {
    polling = false;
  }
}

async function load(pick) {
  shownFor = S.me;
  const turn = ++loads;
  edits++;
  failed = false;
  try {
    const next = (await api('api/v1/panels')).panels;
    if (turn !== loads) return;
    edits++;
    if (pick) S.cur = pick;
    const was = S.panels.find((p) => p.id === S.cur);
    S.gone = !S.cur || next.some((p) => p.id === S.cur) ? '' : was?.name || S.gone;
    S.panels = next;
    S.loaded = true;
    say('');
  } catch (e) {
    if (turn !== loads) return;
    failed = true;
    say(`Panels could not be loaded. ${e.message}`);
  }
  draw();
}

async function act(kind, id, e) {
  edits++;
  try {
    if (kind === 'delete') {
      const step = deleteStep(S.armed, id);
      S.armed = step.armed;
      if (step.armed) guardNext(e);
      clearTimeout(disarm);
      if (step.armed) disarm = setTimeout(() => ((S.armed = ''), draw()), DISARM_MS);
      if (!step.go) return draw();
      await api(`api/v1/panels/${id}`, { method: 'DELETE' });
      S.cur = '';
      return load();
    }
    if (kind === 'share') {
      const p = S.panels.find((x) => x.id === id);
      // The redraw replaces the Share button, so focus goes to the new one.
      if (p) openShare(p, { api, onSaved: (saved) => load(saved.id).then(() => document.querySelector('#panels-detail [data-act="share"]')?.focus()) });
      return;
    }
    if (kind === 'push') {
      const p = S.panels.find((x) => x.id === id);
      if (p) openPush(p, { api, panels: S.panels, me: S.me, trusted: S.trusted, onDone: () => load(id) });
      return;
    }
    if (kind === 'send') {
      const p = S.panels.find((x) => x.id === id);
      if (p) sendCopy({ panels: [p] }, p.name);
      return;
    }
    if (kind === 'assign') {
      const p = S.panels.find((x) => x.id === id);
      if (p) openAssign(p, { api, panels: () => S.panels, onDone: refreshOnline });
      return;
    }
    if (kind === 'copy') {
      const made = await api(`api/v1/panels/${id}/copy`, { method: 'POST' });
      await load(made.id);
      if (!failed) say(artLeftOut(made.artSkipped));
      return;
    }
  } catch (e) {
    S.armed = '';
    say(e.message);
    draw();
  }
}

// A pick or a Find word chooses the open panel again. A chip press does not: it leaves the open panel and its buttons as they
// are, also when the list no longer has that panel.
function choose(id) {
  S.cur = id;
  S.gone = '';
  S.stay = false;
  S.armed = '';
  draw();
}

// From a panel that the list does not have, a step goes to the first one.
function move(step) {
  const ids = shownIds();
  choose(ids.includes(S.cur) ? stepPanel(ids, S.cur, step) : ids[0] || S.cur);
  document.querySelector('.sode-ov__item[aria-current="true"]')?.scrollIntoView({ block: 'nearest' });
}

export function runPanelsList() {
  chips = chipRow($('panels-chips'), () => {
    S.stay = true;
    holdHeight($('panels-list'));
    list();
    paintOnline(S.panels);
  });
  $('panels-new').hidden = layout() === 'phone';
  $('panels-signin').addEventListener('click', signInAgain);
  $('panels-find').addEventListener('input', (e) => {
    S.filter = e.target.value;
    S.stay = false;
    S.gone = '';
    letGo($('panels-list'));
    draw();
  });
  $('panels-find').addEventListener('keydown', (e) => {
    const ids = shownIds();
    const step = resultStep(e, ids.length > 0);
    if (step) {
      e.preventDefault();
      move(step);
    } else if (e.key === 'Enter' && ids.length) {
      // The highlighted panel is already the chosen one; Enter hands the keyboard to Launch, so the next Enter opens it.
      e.preventDefault();
      if (!ids.includes(S.cur)) choose(ids[0]);
      document.querySelector('#panels-detail a[href]')?.focus();
    }
  });
  document.addEventListener('keydown', (e) => {
    // The Lock's dialog stays in the page while hidden, so only a rendered one counts.
    if (dialogOpen()) return;
    const what = listKey(e, mac);
    if (!what) return;
    if (what === 'next' || what === 'prev') {
      e.preventDefault();
      return move(what === 'next' ? 1 : -1);
    }
    const p = S.panels.find((x) => x.id === S.cur);
    if (!p || (what === 'edit' && (layout() === 'phone' || !actionsFor(p).includes('edit')))) return;
    e.preventDefault();
    location.href = what === 'edit' ? editHref(p.id) : launchHref(p.id);
  });
  $('panels-new').addEventListener('click', () => {
    location.href = 'panels/editor';
  });
  document.querySelector('.sode-ov').addEventListener('click', (e) => {
    const pick = e.target.closest('[data-id].sode-ov__item');
    if (pick) return choose(pick.dataset.id);
    const b = e.target.closest('[data-act]');
    if (b) act(b.dataset.act, b.dataset.id, e);
  });
  on('access', (a) => {
    S.me = a.user || '';
    S.trusted = !!a.trusted && !!a.user;
    if (shownFor === null || shownFor === S.me) return;
    shownFor = null;
    loads++;
    edits++;
    failed = false;
    Object.assign(S, { panels: [], cur: '', armed: '', loaded: false, gone: '' });
    draw();
    if (keyed && S.me) load();
  });
  on('panelAlerts', () => {
    watchesOld = true;
    edits++;
    refreshOnline();
  });
  onSessionKey((k, step) => {
    keyed = !!k;
    $('panels-signin').hidden = step !== 'sign-in';
    if (k) {
      if (shownFor === null) load();
    } else if (step === 'ended') say(SIGN_IN_ENDED);
    else if (step === 'sign-in') say('Sign in to see your panels.');
    else if (step === 'no-users') say('Panels need a user, and Sode has none.');
  });
  onLayout(draw);
  setInterval(refreshOnline, MON_POLL_MS);
  // A hidden page does not poll, so it reads as soon as it shows again.
  document.addEventListener('visibilitychange', refreshOnline);
  // A redraw between the down and the up of a press loses the click.
  document.addEventListener('pointerdown', () => (pressing = true), true);
  for (const t of ['pointerup', 'pointercancel']) document.addEventListener(t, () => setTimeout(() => (pressing = false)), true);
  startSession();
}
