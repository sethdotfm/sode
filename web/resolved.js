// The Resolved mark of a Failed take: its Retries confirmed every level that failed, so it needs no more attention. Pure,
// so Node tests it. As the Undone mark (undone.js), it reads the `retry` ids of all loaded entries.
import { confirmed } from './undone.js';

const DEPTH = 50; // a retry chain this long is not real; it guards a loop

// Answers Map(Failed entry id → the ids of the Retries that resolved it). A Retry of a Retry counts for each Failed take
// before it.
export function resolvedIndex(list) {
  const byId = new Map(list.map((e) => [e.id, e]));
  const back = new Map();
  for (const x of list) {
    const got = x.retry == null ? [] : confirmed(x);
    if (!got.length) continue;
    let cur = byId.get(x.retry);
    for (let i = 0; i < DEPTH && cur; i++) {
      if (!back.has(cur.id)) back.set(cur.id, { levels: new Set(), by: new Set() });
      const b = back.get(cur.id);
      got.forEach((u) => b.levels.add(u));
      b.by.add(x.id);
      cur = cur.retry == null ? null : byId.get(cur.retry);
    }
  }
  const out = new Map();
  for (const [id, b] of back) {
    const e = byId.get(id);
    if (!e.ok && (e.failed || e.levels).every((u) => b.levels.has(u)))
      out.set(
        id,
        [...b.by].sort((m, n) => m - n),
      );
  }
  return out;
}

// A take that still needs attention.
export const isOpenFailure = (e) => !e.ok && !e.resolved;
