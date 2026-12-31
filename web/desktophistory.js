// Desktop History list: rows, Groups, External follows, the pager and keyboard mode (single keys on the list).

import { $, el, S, on, emit, tallyText, labelNode, toggle, srcItem, routerData, setTip } from './core.js';
import { listStep, pickOrAdd } from './keys.js';
import { levelBar, levelsShown, levelsPhrase, oneLevel } from './levelview.js';
import { srcRow, endShow, endButton } from './routes.js';
import { viaWordMark } from './viaview.js';
import { timeNodes, hideHistoryOn } from './device.js';
import { historyPager, beforeGroups, entryNote, undoneBadge, statusNode, failedClass, groupBars, groupIds, routeNote, setFoot } from './history.js';
import { planEmpty, showResult } from './plans.js';
import { forwardStep, redoSteps, keepRedo } from './stepback.js';
import { undoStep, rowOf, planOf } from './undostep.js';
import { rowGuard } from './rowguard.js';
import { layout } from './layout.js';
import { openFilters } from './filters.js';
import { emptyNote } from './searchbox.js';
import { findNow } from './historyfinder.js';
import { paintFound, showFound } from './historyfound.js';
import { stickTools } from './historystick.js';
import { rowView, rowActions, disclosureAria, followersHead } from './historyrows.js';
import { isPicked, picking, pickBox, togglePick, bindPick } from './historypick.js';
import { SAVE_WORD, savePreset } from './presetsave.js';
import { moreButton, moreOpen } from './menubutton.js';
import {
  byLabel,
  disclosure,
  undoButton,
  againButton,
  putBackButtons,
  hopRows,
  stackSteps,
  stackFrom,
  followBoxes,
  failureRows,
  clickToToggle,
  pullToLoad,
  arrivals,
} from './widgets.js';

// Undo, Redo and Put back are at the full control height, so they follow Density as the other controls do.
const ACT = 'bl-btn';

// History is the kit's table (index.html #history). Each item of the list is a <tbody>. It holds the row of a take or
// a Group, then its open details and the takes of an open Group. The columns: id, time, levels, route, status, Before,
// actions.
const COLS = 7;
// cells: a <td>, or [class, ...children], for each column; the class goes on the cell.
const tableRow = (cls, cells) => el('tr', cls, ...cells.map((c) => (c instanceof Node ? c : el('td', c[0], ...c.slice(1)))));
// Column heads for sighted users only: aria-hidden keeps each row's words as they were, and a head is no tab stop.
// Status spans the Before column too, so its head does not make the column wider than "OK".
const HEADS = ['#', 'Time', 'Levels', 'Route', 'Status', ''];
const histHead = el(
  'thead',
  { 'aria-hidden': 'true' },
  el(
    'tr',
    null,
    ...HEADS.map((t, i) => {
      const th = el('th', i < 2 ? 'bl-num' : null, t);
      if (t === 'Status') th.colSpan = 2;
      return th;
    }),
  ),
);
// An open row's details: a row of its own, one cell across the table.
function detailRow(node) {
  const td = el('td', 'sode__hist-detail', node);
  td.colSpan = COLS;
  return el('tr', 'sode__hist-open', td);
}

// From desktop.js: select(k, item), focusBox(input), openConfirm(plan), focusSearch(k), openKeys() (built after this),
// boxes, active() and protect(set), the route view's Protect key (false when it offers none). levels is the Levels box:
// router() and fill(list). The module owns the list state: expanded rows, open Groups and External follows, the arrival
// marks, the keyboard cursor.
export function desktopHistory({ select, addEnd, focusBox, openConfirm, focusSearch, openKeys, boxes, active, levels, protect }) {
  const expanded = new Set();
  const openGroups = new Set();
  const openFollowers = new Set();
  const arrived = arrivals();

  // The level grid of a row or a Before line, as a button that puts its levels in the Levels box. It is a tab stop, since
  // it has no key of its own. of: where the levels come from ("#12", "Before #12"). Levels belong to a router, and the
  // Levels box has those of the plan's destination. So the grid of another router is off, and its tip says why.
  function gridOf(list, uid, of) {
    const bar = levelBar(list, uid);
    if (!list.length || oneLevel(uid) || !levelsShown()) return bar;
    const b = el('button', 'bl-btn bl-btn--ghost sode__bar-pick', bar);
    b.type = 'button';
    b.dataset.router = routerData(uid).uid;
    const on = S.routers.length > 1 ? ` on router ${routerData(uid).prefix}` : '';
    b.setAttribute('aria-label', `Put ${levelsPhrase(list, uid)}${on} of ${of} in the Levels box`);
    paintGrid(b);
    b.addEventListener('mousedown', (e) => e.preventDefault());
    b.addEventListener('click', () => {
      if (b.getAttribute('aria-disabled') === 'true') return;
      levels.fill(list);
    });
    return b;
  }
  // aria-disabled, not disabled: the levels stay easy to read, and the focus still reaches the reason.
  function paintGrid(b) {
    const off = b.dataset.router !== levels.router();
    const [own, now] = [b.dataset.router, levels.router()].map((u) => routerData(u).prefix);
    const why = off ? `The Levels box has the levels of router ${now}. To use these levels, first choose a destination on router ${own}.` : '';
    b.setAttribute('aria-disabled', String(off));
    setTip(b, why || 'Use these levels');
    if (why) b.setAttribute('aria-description', why);
    else b.removeAttribute('aria-description');
  }
  // The Levels box went to another router.
  const paintGrids = () => histList.querySelectorAll('.sode__bar-pick').forEach(paintGrid);

  // kid: a take inside an open Group. Returns its rows: the take, then its open details.
  function histRow(e, kid = false) {
    const view = rowView({ e });
    const r = view.route(e);
    const dst = r.dst;
    const known = e.levels.filter((u) => routerData(e.router).levelBy.has(u));

    const acts = view.actions(e);
    const btn = undoButton(acts.undo.plan, acts.undo.label, openConfirm, { text: acts.undo.text, tip: acts.undo.tip, cls: ACT });
    const retry = retryButton(acts.again);

    const open = expanded.has(e.id);
    const detailId = `hist-before-${e.id}`;
    const groups = beforeGroups(e);
    const disc = disclosure(open, e.chain ? `${e.chain.length}` : view.disc(e, groups), detailId, () => {
      toggle(expanded, e.id);
      renderHistory();
    });
    if (e.chain) disc.setAttribute('aria-label', disclosureAria(open, e.chain.length, 'changes'));

    const ids = e.chain ? `#${e.chain.at(-1).id}–#${e.id}` : `#${e.id}`;
    const row = tableRow(
      'sode__hist-row' + (kid ? ' sode__hist-row--kid' : '') + (arrived.entry(e) ? ' bl-enter' : '') + failedClass({ e }) + curClass(`e${e.id}`),
      [
        ['bl-num bl-text-muted sode__hist-id', ids],
        histTime(e.time),
        ['sode__hist-bar', gridOf(known, e.router, ids)],
        [
          null,
          el(
            'span',
            'sode__hist-route sode__hist-route--boxes',
            ...(e.chain ? stackFrom(e, useRowSrc) : []),
            ...routeNodes(r),
            entryNote(e),
            undoneBadge(e.undone),
            byLabel(e),
          ),
        ],
        [null, statusNode({ e })],
        [null, disc],
        [
          null,
          el(
            'span',
            'sode__hist-actions',
            ...(picking() ? [pickBox(`e${e.id}`)] : [...putBackButtons(acts.putBack, openConfirm, ACT), retry, btn, moreOf(`#${e.id}`, acts.again)]),
          ),
        ],
      ],
    );
    row.dataset.key = `e${e.id}`;
    picked(row, `e${e.id}`);
    clickToToggle(row, disc);
    const rows = [row];
    if (open) {
      const bar = (list, uid, of = `Before #${e.chain ? e.chain.at(-1).id : e.id}`) => gridOf(list, uid, of);
      const detail = el(
        'div',
        'sode__hist-before sode__hist-bar',
        ...(e.chain
          ? [
              el('div', 'bl-label sode__label', `Changes on ${dst.label}`),
              ...stackSteps(e, { restore: openConfirm, pickSrc: useRowSrc, pickDst: useRowDst, addDst: addEnd, bar }),
            ]
          : [
              el('div', 'bl-label sode__label', view.detail(e, dst, groups)),
              ...groups.map((g) => srcRow(g.levels, tallyText(g.src, e.router), g.src, (n) => useRowSrc(srcItem(n, '', e.router)), e.router, bar)),
              ...hopRows(e, bar),
            ]),
        ...failureRows(e),
        ...(e.follows && !e.chain ? [el('div', 'sode__route', followBoxes(e.follows, e.levels, useRowDst, addEnd, e.router))] : []),
      );
      detail.id = detailId;
      rows.push(detailRow(detail));
    }
    return rows;
  }

  // Retry of a Failed take stays on the row. Redo is in the row's menu.
  const retryButton = (again) => (again.plan.verb === 'retry' ? againButton(again.plan, again.label, openConfirm, { cls: ACT }) : null);

  // The three dots menu of a row: Redo, and Save as preset of the routes that its Redo or Retry takes. name: the row's
  // number, for the button's name.
  function moreOf(name, { plan, label }) {
    const none = plan.items.length ? '' : 'This row has no route to take again.';
    const redo = {
      id: 'redo',
      text: 'Redo',
      ic: 'redo-2',
      label,
      tip: 'Send the routes of this row again',
      why: none,
      link: true,
      run: () => openConfirm(plan),
    };
    const save = {
      id: 'save',
      text: SAVE_WORD,
      ic: 'save',
      tip: 'Save the routes of this row in a preset. Nothing goes to the router.',
      why: none,
      run: (back) => savePreset(plan, back),
    };
    return moreButton(`More actions for ${name}`, plan.verb === 'retry' ? [save] : [redo, save], { cls: 'sode__hist-more-btn', none, onClose: drawWaiting });
  }
  // A draw while a row's menu is open waits for its close, so no row moves under the menu. The draw makes new buttons, so
  // the focus goes to the new one of its row.
  let waiting = false;
  function drawWaiting() {
    if (!waiting) return;
    requestAnimationFrame(() => {
      if (!waiting || moreOpen()) return;
      const had = document.activeElement?.closest?.('.sode__hist-more-btn')?.closest('[data-key]')?.dataset.key;
      renderHistory();
      if (had) histList.querySelector(`[data-key="${CSS.escape(had)}"] .sode__hist-more-btn`)?.focus({ preventScroll: true });
    });
  }

  // A preset's pick of a row: the kit's selected row, and its Add box ticked.
  function picked(row, key) {
    const on = isPicked(key);
    row.classList.toggle('sode__hist-row--picked', on);
    if (on) row.setAttribute('aria-selected', 'true');
    else row.removeAttribute('aria-selected');
  }

  // r: rowView's route. A lead (a Protect chip) stands where the source box is, with no arrow.
  const words = (x) => (typeof x === 'string' ? document.createTextNode(x) : x);
  // The arrow is held to the part before it, so a line never starts with an arrow when the route wraps.
  const routeNodes = (r) => [
    ...(r.lead ? [r.lead] : routeFrom(routeBox('src', words(r.src)), r.via && viaWordMark(r.via), el('span', 'sode__arrow', '→'))),
    routeBox('dst', words(r.dst), r.many),
    routeNote(r.notes),
  ];
  const routeFrom = (src, via, arrow) => (via ? [src, el('span', 'sode__hist-from', via, arrow)] : [el('span', 'sode__hist-from', src, arrow)]);
  // all: the Group's destinations; a chip that names several adds them all, with any click.
  function routeBox(k, it, all) {
    if (it instanceof Node && all?.length) {
      const b = endButton(k, it);
      b.type = 'button';
      b.tabIndex = -1;
      setTip(b, 'Add all as destinations');
      b.addEventListener('mousedown', (e) => e.preventDefault());
      pickOrAdd(
        b,
        () => all.forEach(addEnd),
        () => all.forEach(addEnd),
      );
      return b;
    }
    if (it instanceof Node) return endShow(k, it);
    const b = endButton(k, labelNode(it));
    b.type = 'button';
    b.tabIndex = -1;
    setTip(b, `Use as ${k === 'src' ? 'source' : 'destination'}`);
    b.addEventListener('mousedown', (e) => e.preventDefault());
    pickOrAdd(b, () => useEnd(k, it), k === 'dst' && (() => addEnd(it)));
    return b;
  }

  function useEnd(k, it) {
    select(k, it);
    focusBox(k === 'src' ? boxes.dst.input : boxes.src.input);
  }
  const useRowSrc = (it) => useEnd('src', it);
  const useRowDst = (it) => useEnd('dst', it);

  function groupRow(f) {
    const open = openGroups.has(f.group);
    const kidsId = `hist-folder-${f.group}`;
    const view = rowView({ f });
    const acts = view.actions(f);
    const undo = undoButton(acts.undo.plan, acts.undo.label, openConfirm, { text: acts.undo.text, tip: acts.undo.tip, cls: ACT });
    const retry = retryButton(acts.again);

    const disc = disclosure(open, `${f.shown.length}`, kidsId, () => {
      toggle(openGroups, f.group);
      autoOpen.delete(f.group); // opened by hand: stays open
      renderHistory();
    });
    disc.setAttribute('aria-label', disclosureAria(open, f.shown.length, view.noun));

    const row = tableRow('sode__hist-row' + (arrived.group(f, open) ? ' bl-enter' : '') + failedClass({ f }) + curClass(`f${f.group}`), [
      ['bl-num bl-text-muted sode__hist-id', groupIds(f)],
      histTime(f.entries[0].time),
      ['sode__hist-bar', groupGrids(f)],
      [null, el('span', 'sode__hist-route sode__hist-route--boxes', ...routeNodes(view.route(f)), undoneBadge(f.undone), byLabel(f))],
      [null, statusNode({ f })],
      [null, disc],
      [
        null,
        el(
          'span',
          'sode__hist-actions',
          ...(picking() ? [pickBox(`f${f.group}`)] : [...putBackButtons(acts.putBack, openConfirm, ACT), retry, undo, moreOf(groupIds(f), acts.again)]),
        ),
      ],
    ]);
    row.dataset.key = `f${f.group}`;
    picked(row, `f${f.group}`);
    clickToToggle(row, disc);
    // The Group's tbody is the element its disclosure opens and closes.
    const body = el('tbody', 'sode__hist-group', row);
    body.id = kidsId;
    if (open) body.append(...f.shown.flatMap((e) => histRow(e, true)), ...followerRows(f));
    return body;
  }

  // One grid for each router of the Group. With two or more, each has its router's prefix.
  function groupGrids(f) {
    const bars = groupBars(f);
    const grids = bars.map((b) => gridOf(b.levels, b.router, groupIds(f)));
    if (bars.length === 1) return grids[0];
    return el('span', 'sode__hist-bars', ...bars.flatMap((b, i) => [el('span', 'bl-label sode__label', routerData(b.router).prefix), grids[i]]));
  }

  // External follows: Externals that seem to follow the confirm. A keyboard cursor stop, as a Group is (key w<group>).
  function followerRows(f) {
    if (!f.followers?.length) return [];
    const open = openFollowers.has(f.group);
    const { count, aria, kidsId } = followersHead(f, open, 'hist');
    const key = `w${f.group}`;
    const disc = disclosure(open, count, kidsId, () => {
      toggle(openFollowers, f.group);
      renderHistory();
    });
    disc.setAttribute('aria-label', aria);
    const head = tableRow('sode__hist-row sode__hist-row--kid' + curClass(key), [
      ['sode__hist-id'],
      ['sode__hist-time'],
      [null],
      ['sode__hist-route', 'External follow entries'],
      [null],
      [null, disc],
      [null, el('span', 'sode__hist-actions')],
    ]);
    head.dataset.key = key;
    head.id = kidsId;
    clickToToggle(head, disc);
    // Its disclosure controls the head row, as the follower rows come after it in the Group's tbody.
    return [head, ...(open ? f.followers.flatMap((e) => histRow(e, true)) : [])];
  }

  function histTime(iso) {
    const t = el('td', 'bl-num bl-text-muted sode__hist-time', ...timeNodes(iso));
    t.dataset.hint = t.textContent;
    return t;
  }

  // The keyboard cursor's row: the one cursor look (sodeparts.css) while the list has the keys (paintCur).
  const curClass = (key) => (key === cursor ? ' sode__hist-row--cur' + (keyMode() ? ' sode-cursor' : '') : '');
  function paintCur() {
    for (const n of histList.querySelectorAll('.sode__hist-row.sode-cursor')) n.classList.remove('sode-cursor');
    if (keyMode()) histList.querySelector('.sode__hist-row--cur')?.classList.add('sode-cursor');
  }

  const pager = historyPager(10, () => layout() === 'desktop');
  pullToLoad(window, $('history-more'), pager, () => active() && !document.querySelector('dialog[open]'));

  // scroll: only when the cursor moved; other redraws leave the page where it is.
  function renderHistory(scroll = false) {
    waiting = moreOpen();
    if (waiting || guard.busy()) return;
    const list = guard.rows(pager.list());
    if (cursor && !stops(list).some((x) => x.key === cursor)) {
      // Its row left the page: drop the cursor and close the Groups it opened.
      cursor = null;
      for (const g of autoOpen) openGroups.delete(g);
      autoOpen.clear();
    }
    // No head over an empty list: Chrome then keeps it a layout table, as before the head.
    const bodies = list.map((r) => {
      const body = r.f ? groupRow(r.f) : el('tbody', null, ...histRow(r.e));
      if (pager.enters(r)) body.firstChild.classList.add('bl-enter');
      return body;
    });
    histList.replaceChildren(...(list.length ? [histHead] : []), ...bodies);
    setFoot($('history-more'), [emptyNote(list, pager.fetching()), pager.button()]);
    paintFind();
    if (scroll === true && keyMode()) histList.querySelector('.sode__hist-row--cur')?.scrollIntoView({ block: 'nearest' });
  }

  // The marks of a search (historyfound.js). toMatch waits for a draw that has the row, since an open menu holds one back.
  const show = stickTools($('patch-view').querySelector('.sode__recent-tools'));
  let toMatch = false;
  function paintFind() {
    const now = findNow();
    paintFound(histList, now, (row, on) => row.classList.toggle('bl-selected', on));
    paintCur();
    if (toMatch && showFound(histList, now, show)) toMatch = false;
  }
  on('find', (go, draw) => {
    if (layout() !== 'desktop') return;
    const { key, row } = findNow();
    toMatch = !!go && row >= 0;
    if (!toMatch) return paintFind();
    pager.reveal(row);
    cursor = key;
    if (!draw && histList.querySelector(`[data-key="${CSS.escape(key)}"]`)) paintFind();
    else renderHistory();
  });

  // Keyboard mode: focus on the History list, where single keys act. Cursor is 'e<id>' on a take, 'f<group>' on a
  // Group. Keyboard entry only; any click leaves it.

  let cursor = null;
  const autoOpen = new Set();
  const histList = $('history');
  const guard = rowGuard(histList, { draw: () => renderHistory() });
  // The row of the person's own take shows at once, and a cleared History goes at once.
  on('result', (r) => r.kind !== 'info' && guard.free());
  on('historyCleared', guard.free);
  bindPick(histList);
  on('pick', () => renderHistory());
  let keysOn = false;
  function setKeys(on) {
    keysOn = on;
    histList.classList.toggle('sode__hist--keys', on);
    document.documentElement.toggleAttribute('data-keys-on', on);
    paintCur();
  }
  histList.addEventListener('blur', () => {
    document.documentElement.removeAttribute('data-keys-on');
    paintCur();
  });
  histList.addEventListener('focus', paintCur);
  const keyMode = () => keysOn && document.activeElement === histList;
  // Keep in step with the Hide History rule in desktop.css: a pick from History (data-sode-pick="") shows it.
  const historyShown = () => !hideHistoryOn() || document.documentElement.dataset.sodePick === '';
  // Hide History turned on in keyboard mode: History is gone, so the focus goes back to Source.
  on('prefs', () => {
    if (historyShown() || !histArea(document.activeElement)) return;
    setKeys(false);
    focusBox(boxes.src.input);
  });
  document.addEventListener(
    'pointerdown',
    (e) => {
      setKeys(false);
      // A click on a row moves the hidden cursor there, so the next key starts on it.
      const row = histList.contains(e.target) && e.target.closest('[data-key]');
      if (row) cursor = row.dataset.key;
    },
    true,
  );

  // top: the index of the row (or of its Group) in the pager's list.
  function stops(list = pager.list()) {
    const out = [];
    list.forEach((r, top) => {
      if (r.e) return out.push({ key: `e${r.e.id}`, e: r.e, top });
      out.push({ key: `f${r.f.group}`, f: r.f, top });
      if (!openGroups.has(r.f.group)) return;
      for (const e of r.f.shown) out.push({ key: `e${e.id}`, e, top, in: r.f });
      if (!r.f.followers?.length) return;
      out.push({ key: `w${r.f.group}`, head: r.f, top, in: r.f });
      if (openFollowers.has(r.f.group)) for (const e of r.f.followers) out.push({ key: `e${e.id}`, e, top, in: r.f, follower: true });
    });
    return out;
  }
  const curStop = (list = stops()) => list.find((x) => x.key === cursor);

  // still: the page does not scroll to the row.
  function moveTo(s, still = false) {
    const group = s.f?.group ?? s.in?.group;
    let redraw = false;
    for (const g of autoOpen) {
      if (g !== group) {
        openGroups.delete(g);
        autoOpen.delete(g);
        redraw = true;
      }
    }
    if (s.f && !openGroups.has(s.f.group)) {
      openGroups.add(s.f.group);
      autoOpen.add(s.f.group);
      redraw = true;
    }
    const row = (key) => key && histList.querySelector(`[data-key="${CSS.escape(key)}"]`);
    const from = row(cursor),
      to = row(s.key);
    cursor = s.key;
    if (redraw || !to) return renderHistory(!still);
    from?.classList.remove('sode__hist-row--cur');
    to.classList.add('sode__hist-row--cur');
    paintCur();
    if (keyMode() && !still) to.scrollIntoView({ block: 'nearest' });
  }

  function loadMore() {
    if (pager.hasMore() && !S.histLoading) pager.more();
  }

  function step(d) {
    const list = stops();
    const i = list.findIndex((x) => x.key === cursor);
    if (i < 0) return list.length && moveTo(list[d > 0 ? 0 : list.length - 1]);
    const next = list[i + d];
    if (!next) return d > 0 && loadMore();
    moveTo(next);
    if (d < 0 && next.f && list[i].in?.group !== next.f.group && autoOpen.has(next.f.group)) {
      const kids = stops().filter((x) => x.in?.group === next.f.group);
      moveTo(kids[kids.length - 1]);
    }
  }

  function latest() {
    const first = stops()[0];
    if (first) moveTo(first);
  }

  function nextGroup() {
    const list = stops();
    const s = curStop(list);
    const next = list.find((x) => x.f && (!s || x.top > s.top));
    if (next) moveTo(next);
    else loadMore();
  }

  function open(on) {
    const s = curStop();
    if (!s) return;
    if (s.head) {
      if (on) openFollowers.add(s.head.group);
      else if (openFollowers.has(s.head.group)) openFollowers.delete(s.head.group);
      else return moveTo(stops().find((x) => x.key === `f${s.in.group}`));
    } else if (s.e) {
      if (on) expanded.add(s.e.id);
      else if (expanded.has(s.e.id)) expanded.delete(s.e.id);
      else if (s.follower) return moveTo(stops().find((x) => x.key === `w${s.in.group}`));
      else if (s.in) return moveTo(stops().find((x) => x.key === `f${s.in.group}`));
    } else if (on) {
      openGroups.add(s.f.group);
      autoOpen.delete(s.f.group);
    } else {
      openGroups.delete(s.f.group);
      autoOpen.delete(s.f.group);
    }
    renderHistory();
  }

  function retryCur() {
    const s = curStop();
    if (!s) return;
    const plan = rowActions(s.f ? { f: s.f } : { e: s.e }).again.plan;
    if (plan.items.length) openConfirm(plan);
    else showResult('info', 'Nothing to redo', 'This row has no source or level to take again.');
  }
  // Hide History has no keyboard mode, so no caller starts it while History is hidden.
  function enterKeys(key) {
    if (!historyShown()) return;
    setKeys(true);
    histList.focus({ preventScroll: true });
    const list = stops();
    const to = (key && list.find((x) => x.key === key)) || list.find((x) => x.key === cursor) || list[0];
    if (to) moveTo(to, true);
    else renderHistory();
    toHistory();
  }
  // Keyboard mode puts History at the top of the window, or its cursor row on the screen when that is further down. It
  // only scrolls down here. A focus on a box scrolls back up (desktop.js). With History at the top already, only a
  // cursor row out of view scrolls.
  const calm = matchMedia('(prefers-reduced-motion: reduce)');
  function toHistory() {
    const row = histList.querySelector('.sode__hist-row--cur');
    const low = row ? row.getBoundingClientRect().bottom - document.documentElement.clientHeight : 0;
    const by = Math.max(histList.closest('.sode__history').getBoundingClientRect().top, low);
    if (by > 0) window.scrollBy({ top: by, behavior: calm.matches ? 'auto' : 'smooth' });
    else row?.scrollIntoView({ block: 'nearest' });
  }

  const BOXES = { s: 'src', d: 'dst', f: 'lvl' };

  function onListKey(e) {
    const jk = { 1: 'j', [-1]: 'k' }[listStep(e)] || '';
    if (!jk && (e.ctrlKey || e.metaKey || e.altKey)) return false;
    const k = jk || e.key;
    if (BOXES[k] && (k !== 'f' || levelsShown())) {
      focusBox($(BOXES[k]));
      return true;
    }
    if (k === ',') {
      emit('settingsOpen');
      return true;
    }
    if (k === '/') {
      openFilters();
      return true;
    }
    if (k === 'S' || k === 'D') {
      focusSearch(k === 'S' ? 'src' : 'dst');
      return true;
    }
    if (k === '?') {
      openKeys();
      return true;
    }
    if (k === 'p') {
      emit('presetStrip');
      return true;
    }
    // x Protects the route view's destination, Shift+x frees Sode's Protect; only in Keyboard mode.
    if ((k === 'x' || k === 'X') && keyMode()) return protect(k === 'x');
    if (k === 'Escape') {
      focusBox(boxes.src.input);
      return true;
    }
    // While takes are picked for a preset, Space/Enter ticks the row and nothing else acts.
    if (picking()) {
      if (keyMode() && (k === ' ' || k === 'Enter')) {
        if (cursor) togglePick(cursor);
        return true;
      }
      if (k === 'u' || k === 'r') return true;
    }
    const act = {
      j: () => step(1),
      ArrowDown: () => (e.shiftKey ? nextGroup() : step(1)),
      k: () => step(-1),
      ArrowUp: () => (e.shiftKey ? latest() : step(-1)),
      J: nextGroup,
      K: latest,
      l: () => open(true),
      ArrowRight: () => open(true),
      Enter: () => open(!e.shiftKey),
      h: () => open(false),
      ArrowLeft: () => open(false),
      u: () => {
        const s = curStop();
        if (s && (s.f || s.e)) undoRow(s.f ? { f: s.f } : { e: s.e });
      },
      r: retryCur,
    }[k];
    if (!act) return false;
    // From the page itself, arrows keep scrolling; only letters start keyboard mode.
    if (!keyMode() && k.startsWith('Arrow')) return false;
    if (!keyMode()) enterKeys();
    else act();
    return true;
  }
  // Ctrl+Z: undo the newest take this tab sent that nothing has put back yet (a whole Group), one further back each press
  // (backStep in stepback.js). Externals and other browsers' takes are never a step, whatever the filters show.
  // A take whose Undo has nothing to send is passed over, as the panel Undo cell does.
  function undoLast() {
    const step = undoStep();
    if (!step) return showResult('info', 'Nothing to undo', 'No take from this browser is left to undo.');
    openConfirm(step.plan);
  }

  // Ctrl+Shift+Z: redo the newest take that Ctrl+Z undid in this tab, as the row's Redo does.
  function redoLast() {
    const { entries, keep } = forwardStep(S.hist, redoSteps());
    keepRedo(keep);
    if (!entries) return showResult('info', 'Nothing to redo', 'No take from this browser is left to redo.');
    const row = rowOf(entries);
    const plan = planOf(row, 'again');
    if (planEmpty(plan)) return showResult('warn', 'Nothing to redo', rowView(row).empty(row.f || row.e));
    openConfirm({ ...plan, step: 'forward' });
  }

  function undoRow(row) {
    const view = rowView(row);
    const x = row.f || row.e;
    const plan = view.actions(x).undo.plan;
    if (planEmpty(plan)) return showResult('warn', 'Nothing to undo', view.empty(x));
    openConfirm(plan);
  }

  // The Palette's Undo and Redo rows, and the Grid popup.
  on('undoLast', undoLast);
  on('redoLast', redoLast);

  function histArea(n) {
    return !!n && (histList.contains(n) || $('history-more').contains(n));
  }

  return { renderHistory, paintGrids, enterKeys, keyMode, historyShown, histList, histArea, onListKey, undoLast, redoLast, pager, useEnd };
}
