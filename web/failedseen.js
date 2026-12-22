// The Failed takes that a person has seen. A click on the Failed badge of a row takes the red strip and wash off the row.
// The badge stays. A second click brings them back. Per browser. The key has the time too, since the ids start again
// after History is cleared.
import { readJSON, writeJSON } from './store.js';

const KEY = 'sode-failed-seen';
const MAX = 500;
const keyOf = (e) => `${e.id} ${e.time}`;

const load = () => {
  const list = readJSON(KEY, []);
  return new Set(Array.isArray(list) ? list : []);
};
let seen = load();

export const isSeen = (e) => seen.has(keyOf(e));

// Marks all the entries seen, or none of them when all are.
export function toggleSeen(entries) {
  seen = load(); // another tab can have changed it
  const all = entries.every(isSeen);
  for (const e of entries) {
    seen.delete(keyOf(e));
    if (!all) seen.add(keyOf(e));
  }
  writeJSON(KEY, [...seen].slice(-MAX));
}
