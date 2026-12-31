// History's quick search boxes (kept in step across layouts) and the note under an empty list.

import { el, S, on, boxSearch, item, labelNode, routerData, routerKnown, sameEnd, icon, loadingLook, setTip } from './core.js';
import { setSearch, searchActive, searchMode, narrowed, switchSearchMode, searchRespectsFilters } from './history.js';
import { STEP_TIP, findStep, findModeSwitch } from './findmode.js';
import { findBoxAction } from './gridpanelkeys.js';
import { findNow, stepFind } from './historyfinder.js';
import { countText } from './historyfind.js';
import { layout } from './layout.js';
import { parseFilter } from './filter.js';
import { pickSet, activeStack } from './filterstore.js';
import { listHold } from './protects.js';
import { combobox } from './widgets.js';
import { typedEnds } from './tiehistoryrules.js';

// An empty list in a search: Sode still reads older History, or found nothing.
export function emptyNote(rows, fetching) {
  if (rows.length) return null;
  // Before the first hello the page does not know if History is empty.
  if (!S.hist.length && !S.cfg) return null;
  if (!S.hist.length)
    return el(
      'div',
      'bl-empty sode__filters-empty',
      el('span', 'bl-empty__title', 'History is empty'),
      el('span', 'bl-empty__msg', 'Each take and each External shows here.'),
    );
  // In Find the rows are all there, so an empty list is the filters' own.
  const searching = narrowed();
  if (searching && fetching) return el('div', 'bl-empty sode__filters-empty', el('span', 'bl-empty__msg', 'Searching…'));
  // A search says it all in one sentence: the clear button beside the boxes clears it, and the note stays empty.
  if (searching)
    return el(
      'div',
      'bl-empty sode__filters-empty',
      el('span', 'bl-empty__msg', searchRespectsFilters() ? 'No matches.' : 'No matches (filter sets not applied).'),
    );
  const clear = el('button', 'bl-btn', 'Clear filters');
  clear.type = 'button';
  clear.addEventListener('click', () => pickSet('all', 'All'));
  return el(
    'div',
    'bl-empty sode__filters-empty',
    el('span', 'bl-empty__msg', activeStack().length ? 'No matches in the stacked sets.' : 'No matches.'),
    el('span', 'bl-empty__actions', clear),
  );
}

// Names in History count too, so a renamed source is still found. Text that is a filter expression applies as typed.

const looksLikeExpr = (t) => /[,!/"']/.test(t) || /^\s*\d+\s*(-|\s(thru|through|to)\s)\s*\d+\s*$/i.test(t) || /^\s*not\s+['"/\d]/i.test(t);
const MENU = 50;

// What History logged beside the items of each router: another name (renamed) or a router that Sode does not have now.
// A Map of router UID to items; an unknown router's items go with the first router's. Built once per names/history change.
const loggedCache = { src: null, dst: null };
function logged(k) {
  const lists = S.routers.map((r) => routerData(r.uid)[k === 'src' ? 'srcs' : 'dsts']);
  const stamp = [S.hist, S.hist.length, ...lists];
  const c = loggedCache[k];
  if (c && c.stamp.length === stamp.length && c.stamp.every((x, i) => x === stamp[i])) return c.by;
  const by = buildLogged(k);
  loggedCache[k] = { stamp, by };
  return by;
}
function buildLogged(k) {
  const by = new Map();
  const seen = new Set();
  for (const e of S.hist) {
    const end = typedEnds(e)?.[k];
    // A Protect entry has no source (-1), so nothing to pick.
    if (!end || end.n < 0) continue;
    const uid = end.router || routerData('').uid;
    const key = `${uid}\u0000${end.n}\u0000${end.name}`;
    if (seen.has(key)) continue;
    seen.add(key);
    const known = routerKnown(uid);
    const now = known && routerData(uid)[k === 'src' ? 'srcBy' : 'dstBy'].get(end.n);
    if (now && (!end.name || now.name === end.name)) continue;
    const home = known ? uid : routerData('').uid;
    by.set(home, [...(by.get(home) || []), item(end.n, end.name, uid)]);
  }
  return by;
}

const searchBoxes = [...document.querySelectorAll('[data-search]')];
const sb = { src: { picks: [], text: '' }, dst: { picks: [], text: '' } };
const lists = [];

function menuOf(f) {
  return f.parentElement.querySelector('.sode__menu');
}

const exprOf = (k) => (looksLikeExpr(sb[k].text) ? sb[k].text : '');
const applySearch = () => setSearch({ src: exprOf('src'), dst: exprOf('dst'), srcPicks: [...sb.src.picks], dstPicks: [...sb.dst.picks] });

function clearSearch() {
  for (const k of ['src', 'dst']) Object.assign(sb[k], { picks: [], text: '' });
  for (const f of document.querySelectorAll('[data-search] input')) f.value = '';
  for (const cb of lists) cb.close();
  applySearch();
}

function pick(k, f, cb, it) {
  const st = sb[k];
  if (!st.picks.some((p) => sameEnd(p, it))) st.picks.push(it);
  st.text = '';
  f.value = '';
  cb.close();
  applySearch();
}

function unpick(k, i) {
  sb[k].picks.splice(i, 1);
  applySearch();
}

function typed(k, f, cb) {
  sb[k].text = f.value;
  cb.refresh();
  applySearch();
}

// The step a key asks for in a box. Its match list has the keys first: with an open list Enter picks from it and Ctrl+J
// and Ctrl+K move in it.
const STEP = { nextMatch: 1, prevMatch: -1 };
function findKey(e, cb) {
  const act = findBoxAction(e);
  if (act === 'mode') switchSearchMode();
  else if (STEP[act] && !cb.open) stepFind(STEP[act]);
  else return false;
  e.preventDefault();
  return true;
}

let lastBox = 'src';
for (const b of searchBoxes) {
  for (const k of ['src', 'dst']) {
    const f = b.querySelector(`[data-search-${k}]`);
    f.before(el('span', 'sode__search-chips'));
    const cb = combobox(f, menuOf(f), {
      source: (t) => (!t.trim() || looksLikeExpr(t) ? [] : boxSearch(k, t, { n: MENU, more: (uid) => logged(k).get(uid) || [], every: true })),
      onPick: (it) => pick(k, f, cb, it),
      held: k === 'dst' ? listHold : null,
    });
    lists.push(cb);
    f.addEventListener('input', () => typed(k, f, cb));
    f.addEventListener('focus', () => {
      lastBox = k;
      if (f.value && !looksLikeExpr(f.value)) typed(k, f, cb);
    });
    f.addEventListener('blur', () => cb.close());
    f.addEventListener('keydown', (e) => {
      const st = sb[k];
      if (findKey(e, cb) || cb.nav(e)) return;
      if (cb.open && (e.key === 'Enter' || e.key === '+' || (e.key === 'Tab' && !e.shiftKey))) {
        if (cb.accept() && e.key !== 'Tab') e.preventDefault();
        return;
      }
      if (e.key === 'Backspace' && !f.value && st.picks.length) {
        e.preventDefault();
        unpick(k, st.picks.length - 1);
        return;
      }
      if (e.key !== 'Escape') return;
      // Esc closes the list, then clears the typing, then leaves the box.
      e.preventDefault();
      e.stopPropagation();
      if (cb.open) cb.close();
      else if (f.value) {
        f.value = '';
        typed(k, f, cb);
      } else f.blur();
    });
  }
  // Clear leaves focus alone (no phone keyboard); the button greys out, so let focus go.
  b.querySelector('[data-search-clear]').addEventListener('click', (e) => {
    clearSearch();
    e.currentTarget.blur();
  });
}

// The count, the step buttons and the Find or Filter switch, one set for both boxes, since a match fits both.
const findBars = [...document.querySelectorAll('[data-search-find]')].map((host) => {
  // The phone's boxes keep the keyboard down, so no press there goes to a box.
  const toBox = () => layout() !== 'phone' && host.closest('[data-search]')?.querySelector(`[data-search-${lastBox}]`).focus({ preventScroll: true });
  const step = (dir) => () => {
    stepFind(dir);
    toBox();
  };
  const count = el('span', 'bl-hint bl-num sode__find-count');
  count.setAttribute('aria-live', 'polite');
  const prev = findStep(-1, 'chevron-up', STEP_TIP[-1], step(-1));
  const next = findStep(1, 'chevron-down', STEP_TIP[1], step(1));
  const mode = findModeSwitch(`${host.id}-mode`, switchSearchMode, toBox);
  host.append(mode.choice, count, prev, next, mode.node);
  next.classList.add('bl-btn--async'); // it shows the loading look (renderFind)
  return { count, prev, next, mode };
});

const NOUN = { src: 'Source', dst: 'Destination' };
const boxWord = (k) => (searchMode() === 'find' ? `Find a ${NOUN[k]}` : `Filter by ${NOUN[k]}`);
const boxName = (k) => (searchMode() === 'find' ? `Find a ${NOUN[k]} in History` : `Filter History by ${NOUN[k]}`);

function renderFind() {
  const now = findNow();
  const text = searchActive() ? countText(now) : '';
  for (const { count, prev, next, mode } of findBars) {
    if (count.textContent !== text) count.textContent = text;
    // Stays pressable while it reads older rows: a disabled button loses the focus and the tip.
    loadingLook(next, now.busy);
    prev.disabled = now.n === 0;
    next.disabled = now.n === 0 && !now.more;
    mode.set(searchMode());
  }
}

function renderSearch() {
  const on = searchActive();
  const note = on && !searchRespectsFilters() ? 'Filter sets not applied' : '';
  renderFind();
  for (const b of searchBoxes) {
    for (const k of ['src', 'dst']) {
      const st = sb[k];
      const f = b.querySelector(`[data-search-${k}]`);
      f.placeholder = boxWord(k);
      f.setAttribute('aria-label', boxName(k));
      if (document.activeElement !== f && f.value !== st.text) f.value = st.text;
      const err = looksLikeExpr(st.text) ? parseFilter(st.text).error : null;
      f.classList.toggle('bl-input--invalid', !!err);
      f.title = err || '';
      f.previousElementSibling.replaceChildren(
        ...st.picks.map((it, i) => {
          const x = el('button', 'bl-chip__remove sode__chip-x', icon('x'));
          x.type = 'button';
          x.tabIndex = -1;
          x.setAttribute('aria-label', `Remove ${it.label}`);
          x.addEventListener('mousedown', (e) => e.preventDefault());
          x.addEventListener('click', () => unpick(k, i));
          return el('span', `sode-chip sode-chip--${k} sode__search-chip`, el('span', 'bl-truncate', labelNode(it)), x);
        }),
      );
    }
    b.querySelector('[data-search-clear]').disabled = !on && !['src', 'dst'].some((k) => sb[k].text || sb[k].picks.length);
    const hint = b.querySelector('[data-search-note]');
    hint.textContent = note;
    setTip(hint, note && `${note}: this search looks past them. Change it in Settings > Preferences.`);
  }
}
on('search', renderSearch);
on('history', () => {
  if (searchActive()) renderSearch();
});
on('find', renderFind);
renderSearch();
