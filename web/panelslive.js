// Live changes on the panels page: what a fresh read of GET /api/v1/panels changes in the list on the page. Pure.

// The fields that move while a panel's saved layout stays: refreshOnline paints them without a redraw. The watch
// fields keep the page's own value, since a read that left before a press on Notify me still has the old one.
const MONITOR = ['online', 'instances', 'keyless', 'instancesOnline', 'instancesKnown', 'instancesLost', 'hiddenInstances'];
const WATCH = ['watching', 'watchingInstances', 'leftOutInstances'];
const MOVING = new Set([...MONITOR, ...WATCH]);

const still = (p) => JSON.stringify(p, (k, v) => (MOVING.has(k) ? undefined : v));
const pickFields = (p, keys) => Object.fromEntries(keys.map((k) => [k, p[k]]));

export const monitorOf = (p) => pickFields(p, MONITOR);
export const watchesOf = (p) => pickFields(p, WATCH);

// list is true when a row, its place or its picture is not the same. open says the same of the open panel (cur): 'same',
// 'changed' or 'gone' (deleted, or no longer shared with this user).
export function liveChange(old, next, cur) {
  const had = new Map(old.map((p) => [p.id, p]));
  const moved = old.length !== next.length || next.some((p, i) => p.id !== old[i].id);
  const changed = new Set(next.filter((p) => !had.has(p.id) || still(had.get(p.id)) !== still(p)).map((p) => p.id));
  const panels = next.map((p) => (had.has(p.id) ? { ...p, ...pickFields(had.get(p.id), WATCH) } : p));
  const gone = had.has(cur) && !next.some((p) => p.id === cur);
  return { panels, list: moved || changed.size > 0, open: gone ? 'gone' : changed.has(cur) ? 'changed' : 'same' };
}
