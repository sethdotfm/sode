// Widgets both layouts build the same way; each layout passes its own elements.

import { byText } from './lockrules.js';
import { byAssistant } from './assistantrules.js';
import { aiBadge } from './aibadge.js';
import { el, S, needsLink, numText, srcItem, dstItem, tallyText, chevron, icon, routerData, setTip, setOff } from './core.js';
import { viaMark } from './viaview.js';
import { listStep, addClick, pickOrAdd, keyLabel } from './keys.js';
import { levelBar, levelText } from './levelview.js';
import { srcRow, srcEnd, endShow, endButton, onWords, lastKnown } from './routes.js';
import { fmtClock } from './device.js';
import { windowAround, growEdge } from './listwindow.js';
import { beforeGroups, failureGroups, stackBefore } from './history.js';
import { restorePlan, planEmpty } from './plans.js';
import { hopsBefore } from './tiehistoryrules.js';

const PAGE = 8;
let boxSeq = 0;

// input: the text box, or a function giving it for a list shared by several. press: 'mousedown'
// picks and keeps focus; 'click' stops pointerdown (keeps a phone's keyboard up) and picks on
// click so a scroll does not pick. reverse: drawn bottom-up, ↑ moves to the next match. foot:
// hidden element for the count line. add: + button on every row; canAdd() says whether the list
// has them now. The array from source can have a note: one line over the rows, also with no rows. With all set,
// every row is selected, and Enter, Tab and accept give them all to onPickAll. With browse set, it opens as browse()
// does: no row is picked before a move. addTip: the row +'s tip. held(it): the badge of
// a protected destination, or null.
export function combobox(
  input,
  menu,
  {
    source,
    onPick,
    add,
    canAdd = () => true,
    press = 'mousedown',
    cls = 'bl-menu__item',
    hiCls = 'active',
    reverse = false,
    foot = null,
    onRender = null,
    outside = null,
    held = null,
    onPickAll = null,
    addTip = 'Add and keep searching',
  },
) {
  const box = typeof input === 'function' ? input : () => input;
  const pre = `${(typeof input !== 'function' && input.id) || `cb${++boxSeq}`}-opt-`;
  let matches = [];
  let hi = 0;
  let last = null;
  // A list opened by focus (browse): Enter and Tab must not pick its first row. Typed text,
  // a row click or a highlight move clears this flag.
  let browsing = false;
  // Opened by browse() at all: such a list is long, so only a window of it is drawn
  // (listwindow.js).
  let browsed = false;
  let win = { lo: 0, hi: 0 };
  let rows = [];
  let note = '';
  let all = false;

  function addButton(it) {
    const b = el('button', 'bl-btn bl-btn--ghost bl-btn--icon sode__menu-add', icon('plus', false));
    b.type = 'button';
    b.tabIndex = -1;
    setTip(b, addTip);
    b.setAttribute('aria-label', `Add ${it.name}`);
    // pointerdown too: the phone's rows pick on click and keep the keyboard up.
    for (const t of ['mousedown', 'pointerdown'])
      b.addEventListener(t, (e) => {
        e.preventDefault();
        e.stopPropagation();
      });
    b.addEventListener('click', (e) => {
      e.stopPropagation();
      add(it);
    });
    return b;
  }

  function placeFoot() {
    if (!foot) return;
    const long = !menu.hidden && matches.length > PAGE;
    foot.hidden = !long;
    if (!long) return;
    const total = matches.total > matches.length ? `${matches.length}+` : matches.length;
    foot.replaceChildren(el('span', null, `${total} matches`), el('span', 'sode__menu-keys', `↑ ↓ or ${keyLabel('mod+j')} ${keyLabel('mod+k')}`));
  }

  function render() {
    const open = matches.length > 0 || !!note;
    const input = box();
    if (last && last !== input) {
      last.setAttribute('aria-expanded', 'false');
      last.removeAttribute('aria-activedescendant');
    }
    last = input;
    menu.hidden = !open;
    onRender?.(open);
    input.setAttribute('aria-expanded', String(open));
    if (!open) {
      rows = [];
      input.removeAttribute('aria-activedescendant');
      placeFoot();
      return;
    }
    if (!browsed) win = { lo: 0, hi: matches.length };
    rows = rowsFor(win.lo, win.hi);
    menu.replaceChildren(...(note ? [el('li', 'sode__menu-note', note)] : []), ...rows);
    menu.setAttribute('aria-multiselectable', String(all));
    placeFoot();
    if (browsing || all) input.removeAttribute('aria-activedescendant');
    else input.setAttribute('aria-activedescendant', pre + hi);
  }

  // Rows carry no listeners: one pair on the menu reads data-i, so a window of rows costs little.
  function rowsFor(from, to) {
    const out = [];
    for (let i = from; i < to; i++) {
      const it = matches[i];
      const on = all || (i === hi && !browsing);
      const li = el('li', cls + (on ? ` ${hiCls} sode-cursor` : ''), el('span', 'sode__num', numText(it)), it.name);
      li.id = pre + i;
      li.dataset.i = String(i);
      li.setAttribute('role', 'option');
      li.setAttribute('aria-selected', String(on));
      // Greyed, still pickable: the plan then says why the server would refuse it.
      if (outside?.(it)) {
        li.classList.add('sode__menu-off');
        li.append(el('span', 'sode__menu-tag', 'Outside rights'));
      }
      const hold = !it.hint && held?.(it);
      if (hold) li.append(el('span', 'sode__menu-tag', hold));
      if (it.hint) li.append(el('span', 'sode__menu-tag', 'Router'));
      else if (add && canAdd()) li.append(addButton(it));
      out.push(li);
    }
    return out;
  }

  const rowOf = (e) => {
    const li = e.target?.closest?.('[role="option"]');
    return li && menu.contains(li) ? +li.dataset.i : -1;
  };
  if (press === 'click') {
    menu.addEventListener('pointerdown', (e) => {
      if (rowOf(e) >= 0) e.preventDefault();
    });
    menu.addEventListener('click', (e) => {
      const i = rowOf(e);
      if (i >= 0) choose(i);
    });
  } else {
    menu.addEventListener('mousedown', (e) => {
      const i = rowOf(e);
      if (i >= 0) {
        e.preventDefault();
        // Ctrl-click on a row does what its + does.
        if (add && canAdd() && !matches[i].hint && addClick(e)) add(matches[i]);
        else choose(i);
      }
    });
    // A Mac's Ctrl-click also opens the context menu.
    menu.addEventListener('contextmenu', (e) => {
      if (add && canAdd() && rowOf(e) >= 0 && addClick(e)) e.preventDefault();
    });
  }
  menu.addEventListener('scroll', () => {
    if (!browsed || !matches.length) return;
    // A bottom-up list (column-reverse) counts its scroll from the bottom, in negative numbers.
    const from = Math.abs(menu.scrollTop);
    const below = from + menu.clientHeight >= menu.scrollHeight - 40;
    if (!below && from > 40) return;
    const next = growEdge(win, matches.length, below);
    if (next === win) return;
    const was = menu.scrollHeight;
    const added = below ? rowsFor(win.hi, next.hi) : rowsFor(next.lo, win.lo);
    if (below) {
      menu.append(...added);
      rows.push(...added);
    } else {
      menu.prepend(...added);
      rows.unshift(...added);
      menu.scrollTop += (menu.scrollHeight - was) * (reverse ? -1 : 1);
    }
    win = next;
  });

  // Rows are not redrawn (the list keeps its scroll) unless a windowed list has to draw the row
  // first.
  function move(to) {
    browsing = false;
    if (browsed && (to < win.lo || to >= win.hi)) {
      hi = to;
      win = windowAround(matches.length, to);
      render();
      rows[hi - win.lo].scrollIntoView({ block: 'nearest' });
      return;
    }
    rows[hi - win.lo]?.classList.remove(...hiCls.split(' '), 'sode-cursor');
    rows[hi - win.lo]?.setAttribute('aria-selected', 'false');
    hi = to;
    const row = rows[hi - win.lo];
    row.classList.add(...hiCls.split(' '), 'sode-cursor');
    row.setAttribute('aria-selected', 'true');
    row.scrollIntoView({ block: 'nearest' });
    box().setAttribute('aria-activedescendant', pre + hi);
  }

  function accept() {
    if (all && onPickAll) {
      onPickAll(matches);
      return true;
    }
    const it = matches[hi];
    if (!it || browsing) return false;
    onPick(it);
    // A hint row (a router, desktop.js) only completes the text: the caller keeps focus in the box.
    return it.hint ? 'hint' : true;
  }
  function choose(i) {
    hi = i;
    browsing = false;
    onPick(matches[i]);
  }

  // keepMoved: a browse list replaced by a fresh one (names changed) that the user already
  // moved through stays one that Enter can pick from.
  function show(items, at, isBrowse, keepMoved = false) {
    matches = items;
    note = items.note || '';
    all = !!items.all && items.length > 0;
    browsed = isBrowse && items.length > 0;
    browsing = browsed && !keepMoved;
    hi = at;
    if (browsed) win = windowAround(items.length, at);
    render();
  }

  // A row by what it names, since new names make new items.
  const rowId = (it) => (it.hint ? `hint ${it.prefix}` : `${it.router || ''} ${it.n}`);

  return {
    // keep: the source's items changed and the typed text did not, so the highlight and the scroll stay.
    refresh(keep = false) {
      const was = keep && matches[hi] && rowId(matches[hi]);
      const top = menu.scrollTop;
      // start: the row Enter picks first; rows before it are hints (desktop.js router rows).
      const items = source(box().value);
      if (items.browse) {
        if (!keep) menu.scrollTop = 0;
        return this.browse(items, keep ? matches[hi]?.n : undefined, { keepMoved: keep });
      }
      const at = was ? items.findIndex((it) => rowId(it) === was) : -1;
      show(items, at < 0 ? items.start || 0 : at, false);
      menu.scrollTop = at < 0 ? 0 : top;
      if (at >= 0) rows[hi - win.lo]?.scrollIntoView({ block: 'nearest' });
    },
    browse(items, n, { keepMoved = false } = {}) {
      show(
        items,
        Math.max(
          0,
          items.findIndex((it) => it.n === n),
        ),
        true,
        keepMoved && browsed && !browsing,
      );
      rows[hi - win.lo]?.scrollIntoView({ block: 'nearest' });
    },
    close() {
      show([], 0, false);
    },
    // The open list after an add: the same rows without those that gone() finds. It is a browse list, so Enter with an
    // empty box picks no row. False with no row left.
    drop(gone) {
      const left = matches.filter((it) => !it.hint && !gone(it));
      if (!left.length) return false;
      const at = matches.slice(0, hi).filter((it) => left.includes(it)).length;
      const top = menu.scrollTop;
      const { total = matches.length } = matches;
      const drawn = browsed ? matches.slice(win.lo, win.hi).filter((it) => left.includes(it)).length : left.length;
      const lo = browsed ? matches.slice(0, win.lo).filter((it) => left.includes(it)).length : 0;
      matches = Object.assign(left, { total: total - (matches.length - left.length) });
      note = '';
      all = false;
      browsed = browsing = true;
      hi = Math.min(at, left.length - 1);
      win = { lo, hi: lo + drawn };
      render();
      menu.scrollTop = top;
      return true;
    },
    accept,
    // What accept() would pick, with nothing picked: every row of a typed list, else the row Enter takes.
    picks: () => (all ? [...matches] : matches[hi] && !browsing ? [matches[hi]] : []),
    current: () => matches[hi],
    get open() {
      return matches.length > 0 || !!note;
    },
    get note() {
      return note;
    },
    get moved() {
      return browsed && !browsing;
    },
    // Also swallows the keys with the list closed, so neither the browser's J/K shortcuts nor
    // macOS's Ctrl+K act.
    nav(e) {
      const ctrlJK = { 1: 'ArrowDown', [-1]: 'ArrowUp' }[listStep(e)];
      const key = ctrlJK || e.key;
      if (!matches.length || !['ArrowDown', 'ArrowUp', 'PageDown', 'PageUp'].includes(key)) {
        if (ctrlJK) e.preventDefault();
        return !!ctrlJK;
      }
      e.preventDefault();
      // A multiselection has no one row to move to: what shows is what Enter adds.
      if (all) return true;
      const n = matches.length;
      const fwd = (key === 'ArrowDown' || key === 'PageDown') !== reverse;
      const step = key === 'ArrowDown' || key === 'ArrowUp';
      if (browsing && step && fwd) move(hi);
      else if (step) move(fwd ? (hi + 1) % n : (hi + n - 1) % n);
      else move(fwd ? Math.min(n - 1, hi + PAGE) : Math.max(0, hi - PAGE));
      return true;
    },
  };
}

export function disclosure(open, label, controls, onToggle) {
  const b = el('button', 'bl-btn bl-btn--ghost bl-btn--sm sode__hist-toggle', chevron(open), label);
  b.type = 'button';
  b.setAttribute('aria-expanded', String(open));
  b.setAttribute('aria-controls', controls);
  b.addEventListener('click', onToggle);
  return b;
}

// The label wraps the control, so a click on the words focuses it.
export const labeled = (text, control, cls = '') => el('label', `sode__fld ${cls}`.trim(), el('span', 'bl-label sode__label', text), control);

// A click on the row presses toggle. Not a click on a control, inside skip, on a nested row, or one that selected text.
// data-no-tap (a swipe ended) skips one click.
export function clickToToggle(row, toggle, skip) {
  row.addEventListener('click', (e) => {
    if (row.dataset.noTap) {
      delete row.dataset.noTap;
      return;
    }
    const t = e.target;
    if (t.closest('button, a, input, select, textarea') || (skip && t.closest(skip))) return;
    if (t.closest('.sode__hist-row, .sode-m__recent-face') !== row) return;
    if (String(getSelection()).trim()) return;
    toggle.click();
  });
  row.classList.add('sode--tap');
}

const UNDO_TIP = 'Restore the Before source';
export const UNDO_TIP_ALL = 'Restore the Before sources';
export function undoButton(plan, label, onClick, { text = 'Undo', cls = 'bl-btn bl-btn--sm', tip = UNDO_TIP, why = '' } = {}) {
  const b = el('button', cls, icon('undo-2'), text);
  b.type = 'button';
  setTip(b, tip, 'end');
  if (why) setOff(b, why);
  else if (planEmpty(plan)) {
    b.disabled = true;
    setTip(b, 'Nothing to undo', 'end');
  } else needsLink(b);
  b.setAttribute('aria-label', label);
  b.addEventListener('click', () => !why && onClick(plan));
  return b;
}

// The open row of a tie take: what each tie line carried before, upstream first (hopsBefore). The heading matches a
// take's "Before #12, on MON 6".
export const hopRows = (e, bar = levelBar) =>
  hopsBefore(e).flatMap((h) =>
    h.entry == null
      ? [el('div', 'bl-label sode__label', `${h.name} already carried the source`)]
      : [
          el('div', 'bl-label sode__label', `Before #${h.entry}, on ${h.name}`),
          ...h.groups.map((g) => srcRow(g.levels, tallyText(g.src, h.router), null, null, h.router, bar)),
        ],
  );

// Put back (historyrows.js putBacks): one button for each tie line that a failed tie take changed.
export function putBackButtons(list, onClick, cls = 'bl-btn bl-btn--sm') {
  return (list || []).map((p) => {
    const b = el('button', cls, icon('undo-2'), p.text);
    b.type = 'button';
    setTip(b, 'Send what the tie line carried before, if it still carries what the take set', 'end');
    b.setAttribute('aria-label', p.label);
    needsLink(b);
    b.addEventListener('click', () => onClick(p.plan));
    return b;
  });
}

// Retry (failed) or Redo (other) by plan.verb. null with nothing to offer.
export function againButton(plan, label, onClick, { cls = 'bl-btn bl-btn--sm' } = {}) {
  if (!plan.items.length) return null;
  const redo = plan.verb !== 'retry';
  const b = el('button', cls, redo ? icon('redo-2') : null, redo ? 'Redo' : 'Retry');
  b.type = 'button';
  const many = plan.items.length > 1;
  setTip(b, redo ? `Send ${many ? 'these changes' : 'this change'} again` : `Send the Failed ${many ? 'routes' : 'route'} again`, 'end');
  needsLink(b);
  b.setAttribute('aria-label', label);
  b.addEventListener('click', () => onClick(plan));
  return b;
}

// A live entry (S.newId) animates in one time; one per layout, since each draws its own rows.
export function arrivals() {
  const seen = new Set();
  return {
    entry(e) {
      if (e.id !== S.newId || seen.has(e.id)) return false;
      seen.add(e.id);
      return true;
    },
    // A group animates if closed; either way it uses up the arrival of the take inside, so
    // when it opens, it does not replay it.
    group(f, open) {
      const has = f.entries.some((e) => e.id === S.newId);
      const fresh = has && !seen.has(`g${f.group}`);
      if (fresh) seen.add(`g${f.group}`);
      if (!open && has) seen.add(S.newId);
      return fresh && !open;
    },
  };
}

// One row per outcome ("still on CAM 2", "no answer"); [] if unknown. The phone has no such
// card: its row's note says it in full.
export function failureRows(e) {
  const why = failureGroups(e);
  if (!why.length) return [];
  const [lost, unsent] = [why.filter((g) => !g.unsent), why.filter((g) => g.unsent)];
  // A reason is a sentence, so it wraps and is not cut off as a source is.
  return [
    ...(lost.length ? [el('div', 'bl-label sode__label', 'Not confirmed'), ...lost.map((g) => srcRow(g.levels, g.text))] : []),
    ...(unsent.length
      ? [el('div', 'bl-label sode__label', 'Not sent'), ...unsent.map((g) => el('div', 'sode__route', levelBar(g.levels, e.router), el('span', null, g.text)))]
      : []),
  ];
}

// A press on a source of a stacked row gives the source on the router of the row.
const pickSrcOf = (e, onPickSrc) => onPickSrc && ((n) => onPickSrc(srcItem(n, '', e.router)));

// A stacked row's face: what the destination had before its first change, then "to" before the
// row's own source (after the last change). Several sources across levels show as a count.
export function stackFrom(e, onPickSrc) {
  const before = stackBefore(e);
  const chip = srcEnd(before.src, before.text, pickSrcOf(e, onPickSrc));
  chip.classList.add('bl-text-muted', 'sode__end--before');
  return [chip, el('span', 'bl-text-muted sode__hist-note sode__stack-to', 'to')];
}

// Stacked row timeline, newest first. Every change but the newest has Restore. restore(plan)
// confirms; pickSrc(item) / pickDst(item), if given, make each source / followed destination a
// button. addDst(item) is the Ctrl-click on a followed destination.

export function stackSteps(e, { restore: onRestore, pickSrc: onPickSrc, pickDst: onPickDst, addDst: onAddDst, bar = levelBar }) {
  const uid = e.router || '';
  const lv = (ls) => ls.filter((u) => routerData(uid).levelBy.has(u));
  const step = (time, levels, text, btn, follows = null, src = null, of = undefined, who = null) =>
    el(
      'div',
      'sode__route sode__step',
      el('span', 'bl-num bl-text-muted sode__step-time', time),
      bar(levels, uid, of),
      el('span', 'sode__step-what', srcEnd(src, text, pickSrcOf(e, onPickSrc)), who, follows),
      btn,
    );
  const restore = (then, at) => {
    const label = srcItem(at.src, at.srcName, uid).label;
    const plan = restorePlan(then, at);
    const b = el('button', 'bl-btn bl-btn--sm', 'Restore');
    b.type = 'button';
    if (planEmpty(plan)) b.disabled = true;
    else needsLink(b);
    b.setAttribute('aria-label', `Restore ${label}, as at ${fmtClock(at.time)}`);
    b.addEventListener('click', () => onRestore(plan));
    return b;
  };
  return [
    ...e.chain.map((c, i) =>
      step(
        fmtClock(c.time),
        lv(c.levels),
        srcItem(c.src, c.srcName, uid).label,
        i === 0 ? null : restore(e.chain[i - 1], c),
        followBoxes(
          (e.follows || []).filter((f) => f.follow === c.id),
          c.levels,
          onPickDst,
          onAddDst,
          uid,
        ),
        c.src,
        `#${c.id}`,
        byLabel(c),
      ),
    ),
    ...beforeGroups(e).map((g, i) => step(i === 0 ? 'Before' : '', g.levels, tallyText(g.src, uid), null, null, g.src)),
  ];
}

// "External follow:" with each follow's destination, levels shown where they differ. Null if none.
// onPickDst(item) makes each fill the Destination box; onAddDst(item) is the Ctrl-click that adds it. uid is the router
// of the entry, which its follows share.
export function followBoxes(follows, levels, onPickDst, onAddDst, uid = '') {
  if (!follows?.length) return null;
  const lv = (ls) => ls.filter((u) => routerData(uid).levelBy.has(u));
  const same = (ls) => lv(ls).join() === lv(levels).join();
  return el(
    'span',
    'sode__follows',
    el('span', 'bl-text-muted sode__hist-note', 'External follow:'),
    ...follows.map((f) => {
      const it = dstItem(f.dst, f.dstName, uid);
      const note = same(f.levels) ? null : el('span', 'bl-text-muted sode__hist-note', ` (${levelText(lv(f.levels), uid)})`);
      if (!onPickDst) return endShow('dst', it.label, note);
      const b = endButton('dst', it.label, note);
      b.type = 'button';
      b.tabIndex = -1;
      setTip(b, 'Use as destination');
      b.addEventListener('mousedown', (e) => e.preventDefault());
      pickOrAdd(b, () => onPickDst(it), onAddDst && (() => onAddDst(it)));
      return b;
    }),
  );
}

// A pull past the end of scroller presses Load more. That is a touch dragged PULL px up and let go,
// or WHEEL of wheel scroll at the bottom. Each load starts the sum again, and so does a pause of IDLE_MS, which is long
// enough for slow wheel clicks to add up. box's --sode-pull runs 0..1. when(): this layout is the one showing.
const PULL = 140,
  WHEEL = 700,
  IDLE_MS = 1500;
export function pullToLoad(scroller, box, pager, when) {
  const el0 = () => (scroller === window ? document.scrollingElement : scroller);
  const atEnd = () => {
    const s = el0();
    return s.scrollTop + s.clientHeight >= s.scrollHeight - 2;
  };
  let drawing = false; // the rows of the last load are not on the page yet
  const ready = () => when() && !drawing && pager.hasMore() && !S.histLoading && !!box.querySelector('button');
  const show = (p) => box.style.setProperty('--sode-pull', String(Math.max(0, Math.min(1, p))));
  const fire = () => {
    show(0);
    pager.more();
    drawing = true;
    requestAnimationFrame(() => (drawing = false)); // after the draw that more() asked for
  };

  let sum = 0,
    idle = 0;
  scroller.addEventListener(
    'wheel',
    (e) => {
      clearTimeout(idle);
      if (e.deltaY <= 0 || !atEnd() || !ready()) {
        sum = 0;
        show(0);
        return;
      }
      sum += e.deltaY * (e.deltaMode === 1 ? 16 : e.deltaMode === 2 ? el0().clientHeight : 1);
      if (sum >= WHEEL) {
        sum = 0;
        fire();
        return;
      }
      show(sum / WHEEL);
      idle = setTimeout(() => {
        sum = 0;
        show(0);
      }, IDLE_MS);
    },
    { passive: true },
  );

  let y0 = null,
    pulled = 0;
  scroller.addEventListener(
    'touchstart',
    (e) => {
      y0 = e.touches.length === 1 && atEnd() && ready() ? e.touches[0].clientY : null;
      pulled = 0;
    },
    { passive: true },
  );
  scroller.addEventListener(
    'touchmove',
    (e) => {
      if (y0 == null) return;
      pulled = (y0 - e.touches[0].clientY) / PULL;
      show(pulled);
    },
    { passive: true },
  );
  const end = () => {
    if (y0 != null && pulled >= 1 && ready()) fire();
    else show(0);
    y0 = null;
  };
  scroller.addEventListener('touchend', end);
  scroller.addEventListener('touchcancel', () => {
    y0 = null;
    show(0);
  });
}

// First two as chips, all when open, toggle for the rest. onPick(d) uses one as the destination.
// fed: destination items. One that a tie line feeds has `via` (its Via row) and shows the Via mark.
// uid: the router of the source.
export function feeding(fed, { open, onToggle, onPick, hold = 'mousedown', uid = '' }) {
  const chip = (d) => {
    const c = el('button', 'bl-btn sode-chip sode-chip--dst', el('span', 'bl-truncate', d.label), ...(d.via ? [' ', viaMark(d.via)] : []));
    c.type = 'button';
    setTip(c, 'Use as destination');
    c.addEventListener(hold, (e) => e.preventDefault());
    c.addEventListener('click', () => onPick(d));
    return c;
  };
  const shown = open ? fed : fed.slice(0, 2);
  const out = el(
    'div',
    'sode__feed',
    el('div', 'sode__under-head', el('span', 'bl-label sode__label', onWords(fed.length)), lastKnown(uid)),
    fed.length ? el('div', 'sode__chips', ...shown.map(chip)) : null,
  );
  if (fed.length > 2) {
    const more = el('button', 'bl-btn bl-btn--ghost bl-btn--sm', open ? 'Show less' : `and ${fed.length - 2} others`);
    more.type = 'button';
    more.setAttribute('aria-expanded', String(open));
    more.addEventListener(hold, (e) => e.preventDefault());
    more.addEventListener('click', onToggle);
    out.append(more);
  }
  return out;
}

export { lockout } from './lockout.js';

export { trapDialog } from './dialogkeys.js';

// Who made a take: a configured user (never an address; ext and found entries have none) and the panel page.
// An assistant key's take also gets the AI badge.
export function byLabel(x) {
  const text = byText(x, S.userNames);
  const ai = byAssistant(x) ? aiBadge('sode__hist-ai') : null;
  return text || ai ? el('span', 'bl-hint sode__hist-by', text || null, ai) : null;
}
