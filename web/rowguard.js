// A press on a History row's button right after the rows moved is a press on the row that was there before. So for a second
// such a press does nothing. A row that is newly at the end of the list moves none.
//
// While a person aims at a row, the rows hold still: new ones wait, but not older ones at the end. So on a busy router a press still works. Only a move
// after the person aimed stops it.

export const ROWS_MOVED_MS = 1000;
// The longest time that History is old.
export const HOLD_MS = 5000;
// A person who is on a row this long, and it did not move, means that row.
export const AIM_MS = 400;

const MODIFIERS = ['Shift', 'Control', 'Alt', 'Meta'];

// The key of each row that now has the place of another one, or that does another thing. Pure (node-tested). was, now: a
// { key, mark } for each row, top first. The first rows of all move none.
export const rowsMoved = (was, now) => (was.length ? was : now).flatMap((x, i) => (now[i] && now[i].mark !== x.mark ? [now[i].key] : []));

// A Group that grows, and a stack that takes a new change, keep their place but not what their buttons do.
export const rowMark = (r) => (r.f ? `f${r.f.group}:${r.f.entries.map((e) => e.id).join()}:${r.f.followers?.length || 0}` : `e${r.e.id}`);

const rowKey = (r) => (r.f ? `f${r.f.group}` : `e${r.e.id}`);
const marked = (r) => ({ key: rowKey(r), mark: rowMark(r) });

// The rows that next has after the last row of shown. A load adds them at the end, so they move no row and a hold lets
// them in. A list of the same length had no load. Pure (node-tested).
export function olderRows(shown, next) {
  if (next.length <= shown.length) return [];
  const have = new Set(shown.map(rowKey));
  const last = next.findLastIndex((r) => have.has(rowKey(r)));
  return last < 0 ? [] : next.slice(last + 1);
}

// Whether a press on the row of this key was for another row. Pure (node-tested). moves: { at, height, keys } of each
// redraw that moved a row, with the height of the list before it. A row that changes in its place and gets no taller
// leaves the rows under it as they are. So an External that repeats in one stack does not stop the whole list.
export const pressMoved = (moves, key, height, now) => moves.some((m) => now - m.at < ROWS_MOVED_MS && (m.height !== height || m.keys.includes(key)));

// Whether the person aimed at the row of this key, so a move before that does not count. Pure (node-tested).
// aim: { key, at, wait } or null. key: null for all rows. wait: 0 for a row that the person opened.
export const aimed = (aim, moves, key, now) => !!aim && (aim.key === null || aim.key === key) && now - aim.at >= aim.wait && !moves.some((m) => m.at > aim.at);

// list: the element that holds the rows. draw() draws them. isOpen(key): the row shows its actions, by a swipe or a tap;
// with no key, any row does. A click by key or from a script passes, and so does an open or a close, which sends nothing.
//
// Answer: busy() at the start of a draw is true while a press is under way, and the draw then comes later. rows(list) gives
// the rows to draw: those of now, or the held ones. free() ends the hold.
export function rowGuard(list, { draw, isOpen = () => false }) {
  let was = [];
  let moves = [];
  let shown = [];
  let from = 0; // the start of the hold, 0 for none
  let cap = 0;
  let waits = false;
  let aim = null;
  let press = null; // { key, open, mouse } of the press that is down
  let over = false; // free() came during a press
  let up = 0;
  let spot = '';

  const now = () => performance.now();
  // The desktop's open details are a table row of their own, right after the row that they belong to.
  const keyOf = (n) => (n.closest?.('[data-key]') || n.closest?.('tr')?.previousElementSibling)?.dataset.key;

  function hold() {
    if (from) return;
    from = now();
    cap = setTimeout(release, HOLD_MS);
  }
  function release() {
    clearTimeout(cap);
    clearTimeout(up);
    from = 0;
    aim = press = null;
    over = false;
    if (waits) draw();
  }

  list.addEventListener('pointerdown', (e) => {
    clearTimeout(up);
    const key = keyOf(e.target);
    press = { key, open: !!key && isOpen(key), mouse: e.pointerType === 'mouse' };
    hold();
  });
  // The press ended and its click, if any, has run.
  function lift() {
    const p = press;
    press = null;
    if (!p) return;
    if (over) return release();
    if (p.mouse && aim) return void (waits && draw());
    if (p.key && !p.open && isOpen(p.key)) aim = { key: p.key, at: now(), wait: 0 };
    else if (!aim && isOpen()) aim = { key: null, at: now(), wait: AIM_MS };
    if (!aim) release();
  }
  // The click of a press comes after its pointerup.
  for (const ev of ['pointerup', 'pointercancel']) document.addEventListener(ev, () => press && (up = setTimeout(lift, 80)), true);

  // A mouse aims at the button under it. After a layout change the browser sends a move with no new place, which is no aim.
  document.addEventListener(
    'pointermove',
    (e) => {
      if (e.pointerType !== 'mouse' || press) return;
      const at = `${e.clientX},${e.clientY}`;
      const still = at === spot;
      spot = at;
      const b = list.contains(e.target) && e.target.closest('button');
      const key = b && keyOf(b);
      if (key && aim?.key === key) return;
      if (!key || still) return void (from && release());
      hold();
      aim = { key, at: now(), wait: AIM_MS };
    },
    true,
  );
  document.documentElement.addEventListener('pointerleave', (e) => e.pointerType === 'mouse' && from && release());
  document.addEventListener('keydown', (e) => from && !press && !MODIFIERS.includes(e.key) && release(), true);

  document.addEventListener(
    'click',
    (e) => {
      if (!e.isTrusted) return;
      if (!list.contains(e.target)) return void (from && setTimeout(release, 0));
      clearTimeout(up);
      const b = e.target.closest('button');
      const key = b && keyOf(b);
      const t = now();
      if (b && e.detail && !b.matches('.sode__hist-toggle') && pressMoved(moves, key, list.offsetHeight, t) && !aimed(aim, moves, key, t)) {
        e.preventDefault();
        e.stopImmediatePropagation();
        // The next press is an aimed one, if it is no part of this one.
        hold();
        aim = { key, at: t, wait: AIM_MS };
      }
      // The press can redraw the list itself.
      const p = press;
      press = null;
      up = setTimeout(() => {
        press = p;
        lift();
      }, 0);
    },
    true,
  );

  return {
    busy: () => !!press && (waits = true),
    free() {
      if (press) over = true;
      else if (from) release();
    },
    rows(next) {
      if (from && shown.length) {
        waits = true;
        const older = olderRows(shown, next);
        if (older.length) {
          shown = [...shown, ...older];
          was = [...was, ...older.map(marked)];
        }
        return shown;
      }
      const marks = next.map(marked);
      const keys = rowsMoved(was, marks);
      const at = now();
      moves = moves.filter((m) => at - m.at < ROWS_MOVED_MS);
      // A row that goes from the end leaves no key, and moves none.
      if (keys.length) moves.push({ at, height: list.offsetHeight, keys });
      was = marks;
      shown = next;
      waits = false;
      return next;
    },
  };
}
