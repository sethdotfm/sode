// The phone's History rows. A tap opens a row: its levels, its changes and its actions. A swipe to the left shows Undo and
// one to the right Redo (Retry for failed takes). A row moves when another comes in, so its
// buttons then ignore a press for a moment (rowguard.js). The Undo that shows at all times is phoneundo.js.
import { $, el, on, labelNode, toggle, routerData, commitLook } from './core.js';
import { levelBar } from './levelview.js';
import { levelWords } from './mobilenow.js';
import { filterCount, activeStack } from './filterstore.js';
import { viaWordMark } from './viaview.js';
import { fmtTime } from './device.js';
import {
  searchActive,
  entryNote,
  undoneBadge,
  historyPager,
  statusNode,
  failedClass,
  groupBars,
  setFoot,
  stackBefore,
  routeNote,
  followNames,
} from './history.js';
import { layout } from './layout.js';
import { endShow } from './routes.js';
import { emptyNote } from './searchbox.js';
import { findNow } from './historyfinder.js';
import { paintFound, showFound } from './historyfound.js';
import { stickTools } from './historystick.js';
import { rowView, disclosureAria, followersHead } from './historyrows.js';
import { picking, isPicked, pickBox, bindPick, pickBar } from './historypick.js';
import { rowGuard } from './rowguard.js';
import { phoneUndo } from './phoneundo.js';
import { byLabel, disclosure, undoButton, againButton, putBackButtons, hopRows, arrivals, stackSteps, clickToToggle, pullToLoad } from './widgets.js';

const REVEAL = 96;
const OPEN = 'sode-m__recent-row--open';
const OPEN_R = 'sode-m__recent-row--open-r';

let swiped = null; // { key, cls } of the row that a swipe holds open, so a redraw keeps it

export function closeSwipes(except) {
  if (swiped && swiped.key !== except?.dataset.key) swiped = null;
  for (const r of document.querySelectorAll(`.${OPEN}, .${OPEN_R}`)) {
    if (r === except) continue;
    r.classList.remove(OPEN, OPEN_R);
    r.querySelector('.sode-m__recent-face').style.transform = '';
  }
}

const clamp = (note, cut) => {
  if (cut) note?.classList.add('bl-clamp-2');
  return note;
};

// r: rowView's route. A lead (a Protect chip) stands where the source is, with no arrow. The ends are the route-end
// chips of the desktop History (owner: one chip style everywhere); they only show, as the card takes the press.
const end = (k, x) => endShow(k, typeof x === 'string' ? x : x instanceof Node ? x : labelNode(x));
// cut: a closed row says a long note in two lines.
const routeNodes = (r, cut) => [
  ...(r.lead ? [r.lead, ' '] : [end('src', r.src), ...(r.via ? [' ', viaWordMark(r.via)] : []), ' → ']),
  end('dst', r.dst),
  clamp(routeNote(r.notes), cut),
];

// sheetFor(plan) opens the Confirm sheet; pickSrc(item) puts a source in the composer.
export function mobileHistory({ sheetFor, pickSrc }) {
  const arrived = arrivals();

  const openGroups = new Set();
  const openFollowers = new Set();
  const openEntries = new Set();

  const undoBtn = (plan, label, text = 'Undo') => commitLook(undoButton(plan, label, sheetFor, { text, cls: 'bl-btn bl-btn--commit sode-m__undo' }), true);
  const redoBtn = (plan, label) => commitLook(againButton(plan, label, sheetFor, { cls: 'bl-btn bl-btn--commit sode-m__redo' }), true);

  // The first line of a card: when, the levels in words, the status and the button that opens the card.
  const topLine = (time, levels, status, key, disc) =>
    el(
      'div',
      'sode-m__recent-top',
      el('span', 'bl-num bl-text-muted sode__hist-time', fmtTime(time)),
      el('span', 'bl-text-muted sode-m__recent-levels', levels),
      el('span', 'sode-m__recent-status', status, ...(picking() ? [pickBox(key)] : []), disc),
    );

  // The person has a line of their own, so a long name cuts no levels.
  const byLine = (by) => (by ? el('div', 'bl-text-muted sode-m__recent-by', by) : null);

  // The actions of an open card. The Confirm sheet still asks before each one.
  const actionRow = (acts) =>
    el(
      'div',
      'sode-m__recent-acts',
      undoButton(acts.undo.plan, acts.undo.label, sheetFor, { text: acts.undo.text, cls: 'bl-btn' }),
      againButton(acts.again.plan, acts.again.label, sheetFor, { cls: 'bl-btn' }),
      ...putBackButtons(acts.putBack, sheetFor, 'bl-btn'),
    );
  function historyRow(e) {
    const view = rowView({ e });
    const acts = view.actions(e);
    const undo = undoBtn(acts.undo.plan, acts.undo.label, acts.undo.text);
    const status = statusNode({ e });
    const retry = redoBtn(acts.again.plan, acts.again.label);
    const open = openEntries.has(e.id) && !picking();
    const detailId = `m-detail-${e.id}`;
    // A stacked row also opens to its changes; a tie take to its hops (what each tie line carried before).
    const hops = !e.chain && e.hops?.length;
    const what = e.chain ? 'Changes' : hops ? 'Hops' : '';
    const disc = disclosure(open, what, detailId, () => {
      toggle(openEntries, e.id);
      renderHistory();
    });
    disc.setAttribute('aria-label', `${what || 'Levels'} and actions of ${view.route(e).dst.label || 'this row'}`);
    const levels = e.levels.filter((u) => routerData(e.router).levelBy.has(u));
    let detail = null;
    if (open) {
      const steps = e.chain ? stackSteps(e, { restore: sheetFor, pickSrc }) : hops ? hopRows(e) : [];
      detail = el(
        'div',
        'sode-m__detail',
        levelBar(levels, e.router),
        steps.length ? el('div', 'sode-m__changes', ...steps) : null,
        e.follows ? el('div', 'bl-hint sode__hint', followNames(e)) : null,
        actionRow(acts),
      );
      detail.id = detailId;
    }
    const face = el(
      'div',
      'bl-panel sode-m__recent-face' + failedClass({ e }),
      topLine(e.time, levels.length ? levelWords(levels, e.router) : '', status, `e${e.id}`, disc),
      byLine(byLabel(e)),
      el(
        'div',
        'sode-m__recent-route',
        ...(e.chain ? [el('span', 'bl-text-muted sode__hist-note', stackBefore(e).text), ' to '] : []),
        ...routeNodes(view.route(e), !open),
        clamp(entryNote(e), !open),
        undoneBadge(e.undone),
      ),
      // A failed tie take that changed a tie line: Put back must not wait for a tap.
      ...(picking() || open ? [] : putBackButtons(acts.putBack, sheetFor)),
      detail,
    );
    clickToToggle(face, disc, '.sode-m__detail');
    const row = el(
      'li',
      'sode-m__recent-row' + (arrived.entry(e) ? ' bl-enter' : '') + (isPicked(`e${e.id}`) ? ' sode-m__recent-row--picked' : ''),
      undo,
      ...(retry ? [retry] : []),
      face,
    );
    row.dataset.key = `e${e.id}`;
    swipeable(row, face, !!retry);
    return row;
  }

  // A Group: open it for the actions on all of it and for each take.
  function groupRows(f) {
    const open = openGroups.has(f.group);
    const kidsId = `m-folder-${f.group}`;
    const view = rowView({ f });
    const acts = view.actions(f);
    const undo = undoBtn(acts.undo.plan, acts.undo.label, acts.undo.text);
    const retry = redoBtn(acts.again.plan, acts.again.label);
    const disc = disclosure(open, `${f.shown.length}`, kidsId, () => {
      toggle(openGroups, f.group);
      renderHistory();
    });
    disc.setAttribute('aria-label', disclosureAria(open, f.shown.length, view.noun));
    const title = routeNodes(view.route(f), !open);
    const bars = groupBars(f);
    const many = bars.length > 1;
    const prefix = (b) => routerData(b.router).prefix;
    const words = bars.filter((b) => b.levels.length).map((b) => (many ? `${prefix(b)}: ` : '') + levelWords(b.levels, b.router));
    const grids = bars.map((b) => levelBar(b.levels, b.router));
    const grid = many ? el('div', 'sode__hist-bars', ...bars.flatMap((b, i) => [el('span', 'bl-label sode__label', prefix(b)), grids[i]])) : grids[0];

    const face = el(
      'div',
      'bl-panel sode-m__recent-face' + failedClass({ f }),
      topLine(f.entries[0].time, words.join(', '), statusNode({ f }), `f${f.group}`, disc),
      byLine(byLabel(f)),
      el('div', 'sode-m__recent-route', ...title, undoneBadge(f.undone)),
      ...(picking() || open ? [] : putBackButtons(acts.putBack, sheetFor)),
      open && !picking() ? el('div', 'sode-m__detail', grid, actionRow(acts)) : null,
    );
    clickToToggle(face, disc, '.sode-m__detail');
    const row = el(
      'li',
      'sode-m__recent-row' + (arrived.group(f, open) ? ' bl-enter' : '') + (isPicked(`f${f.group}`) ? ' sode-m__recent-row--picked' : ''),
      undo,
      ...(retry ? [retry] : []),
      face,
    );
    row.dataset.key = `f${f.group}`;
    swipeable(row, face, !!retry);
    if (!open) return [row];
    const kids = el('li', 'sode-m__recent-kids', el('ul', 'sode-m__recent-list', ...f.shown.map((e) => historyRow(e)), ...followerRows(f)));
    kids.id = kidsId;
    return [row, kids];
  }

  function followerRows(f) {
    if (!f.followers?.length) return [];
    const open = openFollowers.has(f.group);
    const { count, aria, kidsId } = followersHead(f, open, 'm');
    const disc = disclosure(open, count, kidsId, () => {
      toggle(openFollowers, f.group);
      renderHistory();
    });
    disc.setAttribute('aria-label', aria);
    const face = el(
      'div',
      'bl-panel sode-m__recent-face',
      el('div', 'sode-m__recent-top', el('strong', null, 'External follow entries'), el('span', 'sode-m__recent-status', disc)),
    );
    clickToToggle(face, disc);
    const head = el('li', 'sode-m__recent-row', face);
    if (!open) return [head];
    const kids = el('li', 'sode-m__recent-kids', el('ul', 'sode-m__recent-list', ...f.followers.map((e) => historyRow(e))));
    kids.id = kidsId;
    return [head, kids];
  }

  function swipeable(row, face, canRedo = false) {
    let x0 = null,
      y0 = 0,
      dx = 0,
      base = 0,
      horiz = null;
    const set = (x) => {
      face.style.transform = `translateX(${x}px)`;
    };
    const rest = () => (row.classList.contains(OPEN) ? -REVEAL : row.classList.contains(OPEN_R) ? REVEAL : 0);
    face.addEventListener('pointerdown', (e) => {
      if (picking()) return;
      x0 = e.clientX;
      y0 = e.clientY;
      dx = 0;
      horiz = null;
      delete face.dataset.noTap; // a drag does not always end in a click
      base = rest();
    });
    face.addEventListener('pointermove', (e) => {
      if (x0 == null) return;
      const mx = e.clientX - x0,
        my = e.clientY - y0;
      if (horiz == null && Math.abs(mx) + Math.abs(my) > 8) {
        horiz = Math.abs(mx) > Math.abs(my);
        if (horiz) face.setPointerCapture(e.pointerId);
      }
      if (!horiz) return;
      dx = mx;
      face.classList.add('sode-m__recent-face--drag');
      set(Math.min(canRedo ? REVEAL * 1.3 : 0, Math.max(-REVEAL * 1.3, base + dx)));
    });
    const end = () => {
      if (x0 == null) return;
      face.classList.remove('sode-m__recent-face--drag');
      const at = base + dx;
      const side = !horiz ? 0 : at < -REVEAL / 2 ? -1 : canRedo && at > REVEAL / 2 ? 1 : 0;
      if (horiz || base) face.dataset.noTap = '1';
      if (!horiz && base) {
        closeSwipes();
        x0 = null;
        return;
      }
      if (horiz) {
        closeSwipes(row);
        row.classList.toggle(OPEN, side < 0);
        row.classList.toggle(OPEN_R, side > 0);
        swiped = side ? { key: row.dataset.key, cls: side < 0 ? OPEN : OPEN_R } : null;
      }
      set(rest());
      x0 = null;
    };
    face.addEventListener('pointerup', end);
    face.addEventListener('pointercancel', end);
  }

  const pager = historyPager(5, () => layout() === 'phone');
  pullToLoad($('m-thread'), $('m-recent-more'), pager, () => layout() === 'phone' && !$('m-recent').hidden);

  bindPick($('m-recent-list'));
  // The pick bar sits under the header and pushes the thread down; on other layouts it floats over the page
  // (history.css).
  function placeBar() {
    if (layout() !== 'phone') return void (pickBar.parentNode !== document.body && document.body.append(pickBar));
    if (pickBar.previousElementSibling !== $('m-result')) $('m-result').after(pickBar);
  }
  on('pick', () => {
    placeBar();
    renderHistory();
  });

  // The filters fold behind one button, which says in words that a filter is on.
  const fold = $('m-filters');
  fold.addEventListener('click', () => {
    const open = $('m-filterbox').hidden;
    $('m-filterbox').hidden = $('m-history-find').hidden = !open;
    fold.setAttribute('aria-expanded', String(open));
  });
  function paintFold() {
    const on = searchActive() || activeStack().length > 0 || filterCount() > 0;
    fold.replaceChildren(on ? 'Filters on' : 'Filters');
    fold.classList.toggle('bl-btn--selected', on);
  }
  for (const ev of ['search', 'filters', 'history', 'hello']) on(ev, paintFold);
  paintFold();

  const list = $('m-recent-list');
  const OPENED = `.sode-m__detail, .${OPEN}, .${OPEN_R}`;
  const guard = rowGuard(list, {
    draw: () => renderHistory(),
    isOpen(key) {
      if (!key) return !!list.querySelector(OPENED);
      const row = list.querySelector(`[data-key="${CSS.escape(key)}"]`);
      return !!row && (row.matches(OPENED) || !!row.querySelector(OPENED));
    },
  });
  // The row of the person's own take shows at once, and a cleared History goes at once.
  on('result', (r) => r.kind !== 'info' && guard.free());
  on('historyCleared', guard.free);
  phoneUndo(sheetFor);

  // The marks of a search (historyfound.js): a badge, as the kit has a selected look only for a table row. toMatch waits
  // for a draw that has the row, since a finger on the list holds one back.
  const show = stickTools($('m-history-find'));
  let toMatch = false;
  let keep = null;
  const badge = (row, on, current) => {
    const face = row.querySelector(':scope > .sode-m__recent-face');
    face.querySelector('.sode-m__found')?.remove();
    if (on || current) face.querySelector('.sode-m__recent-route')?.append(el('span', 'bl-badge sode-m__found', current ? 'Current match' : 'Match'));
  };
  function paintFind() {
    const now = findNow();
    paintFound(list, now, badge);
    if (toMatch && showFound(list, now, show, keep)) toMatch = false;
  }
  on('find', (go, draw, typed) => {
    if (layout() !== 'phone') return;
    const { key, row } = findNow();
    toMatch = !!go && row >= 0;
    if (go) keep = typed && document.activeElement?.closest('#m-filterbox') ? document.activeElement : null;
    if (toMatch) pager.reveal(row);
    if (toMatch && (draw || !list.querySelector(`[data-key="${CSS.escape(key)}"]`))) renderHistory();
    else paintFind();
  });

  function renderHistory() {
    if (guard.busy()) return;
    const rows = guard.rows(pager.list());
    list.replaceChildren(
      ...rows.flatMap((r) => {
        const made = r.f ? groupRows(r.f) : [historyRow(r.e)];
        if (pager.enters(r)) made[0].classList.add('bl-enter');
        return made;
      }),
    );
    const back = swiped && [...list.children].find((n) => n.dataset.key === swiped.key);
    if (back) {
      back.classList.add(swiped.cls);
      back.querySelector('.sode-m__recent-face').style.transform = `translateX(${swiped.cls === OPEN ? -REVEAL : REVEAL}px)`;
    }
    paintFind();
    setFoot($('m-recent-more'), [emptyNote(rows, pager.fetching()), pager.button()]);
  }

  return { pager, placeBar, renderHistory };
}
