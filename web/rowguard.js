// A press on a History row's button right after the rows moved is a press on the row that was there before. So for a second
// such a press does nothing. A row that is newly at the end of the list moves none.

export const ROWS_MOVED_MS = 1000;

// Pure (node-tested). was, now: one string for each row, top first.
export const rowsMoved = (was, now) => was.length > 0 && was.some((x, i) => now[i] !== x);

// A Group that grows, and a stack that takes a new change, keep their place but not what their buttons do.
export const rowMark = (r) => (r.f ? `f${r.f.group}:${r.f.entries.map((e) => e.id).join()}:${r.f.followers?.length || 0}` : `e${r.e.id}`);

// list: the element that holds the rows. Call the answer with the rows of each redraw. A click by key or from a script
// passes, and so does an open or a close, which sends nothing.
export function rowGuard(list) {
  let was = [];
  let until = 0;
  list.addEventListener(
    'click',
    (e) => {
      if (!e.isTrusted || !e.detail || performance.now() >= until) return;
      const b = e.target.closest('button');
      if (!b || b.matches('.sode__hist-toggle')) return;
      e.preventDefault();
      e.stopImmediatePropagation();
    },
    true,
  );
  return (rows) => {
    const now = rows.map(rowMark);
    if (rowsMoved(was, now)) until = performance.now() + ROWS_MOVED_MS;
    was = now;
  };
}
