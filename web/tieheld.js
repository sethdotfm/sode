// The Protect that stops a route across routers, from the page's own state of now. The plan of the route (its path) is
// older than an open Confirm. Keep in step with refuseHeld on the server (tietake.go): a hop that sends and has a held
// level stops the whole route.
import { holdsAt } from './protects.js';
import { protectedText } from './protectrules.js';

// dst: the destination item, levels: the levels of the route. names: the tie lines of the path, one for each hop but
// the last. Gives { levels, text }, or null when nothing holds the route.
export function tieHeld(dst, levels, path, names) {
  const feeds = path.hops.slice(0, -1);
  for (const [i, h] of feeds.entries()) {
    const p = h.sends && holdsAt(h.dst.n, null, h.router);
    if (p && p.levels.length) return { levels, text: `${names[i]}: ${protectedText(p)}` };
  }
  const p = holdsAt(dst.n, levels, dst.router);
  return p.levels.length ? { levels, text: protectedText(p) } : null;
}
