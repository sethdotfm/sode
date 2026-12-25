// A press on a History row's button right after the rows moved is a press on the row that was there before. So for a second
// such a press does nothing. A row that is newly at the end of the list moves none.

export const ROWS_MOVED_MS = 1000;

// The key of each row that now has the place of another one, or that does another thing. Pure (node-tested). was, now: a
// { key, mark } for each row, top first. The first rows of all move none.
export const rowsMoved = (was, now) => (was.length ? was : now).flatMap((x, i) => (now[i] && now[i].mark !== x.mark ? [now[i].key] : []));

// A Group that grows, and a stack that takes a new change, keep their place but not what their buttons do.
export const rowMark = (r) => (r.f ? `f${r.f.group}:${r.f.entries.map((e) => e.id).join()}:${r.f.followers?.length || 0}` : `e${r.e.id}`);

const rowKey = (r) => (r.f ? `f${r.f.group}` : `e${r.e.id}`);

// Whether a press on the row of this key was for another row. Pure (node-tested). moves: { at, height, keys } of each
// redraw that moved a row, with the height of the list before it. A row that changes in its place and gets no taller
// leaves the rows under it as they are. So an External that repeats in one stack does not stop the whole list.
export const pressMoved = (moves, key, height, now) => moves.some((m) => now - m.at < ROWS_MOVED_MS && (m.height !== height || m.keys.includes(key)));

// list: the element that holds the rows. Call the answer with the rows of each redraw, before the draw. A click by key or
// from a script passes, and so does an open or a close, which sends nothing.
export function rowGuard(list) {
  let was = [];
  let moves = [];
  list.addEventListener(
    'click',
    (e) => {
      if (!e.isTrusted || !e.detail || !moves.length) return;
      const b = e.target.closest('button');
      if (!b || b.matches('.sode__hist-toggle')) return;
      if (!pressMoved(moves, b.closest('[data-key]')?.dataset.key, list.offsetHeight, performance.now())) return;
      e.preventDefault();
      e.stopImmediatePropagation();
    },
    true,
  );
  return (rows) => {
    const now = rows.map((r) => ({ key: rowKey(r), mark: rowMark(r) }));
    const keys = rowsMoved(was, now);
    const at = performance.now();
    moves = moves.filter((m) => at - m.at < ROWS_MOVED_MS);
    // A row that goes from the end leaves no key, and moves none.
    if (keys.length) moves.push({ at, height: list.offsetHeight, keys });
    was = now;
  };
}
