// Re-read router names, from the Palette and from Settings. The banner says when the routers answered and what changed,
// or which did not answer. The server ends a read when the names stop or after its 10 s timeout. Then it sends names
// for a change, else namesChecked, for each router. With namesChecked, namesAt stays the same when the router did not
// answer.
import { S, on, wsSend, routerData, isDefaultRouter } from './core.js';
import { showResult } from './banner.js';
import { namesChange, changeText } from './rereadrules.js';

// Longer than the server's timeout, so the server's answer normally comes first.
const WAIT_MS = 15_000;

// wait: routerData UID → the names and namesAt at the press, until that router answers.
let pending = null;

const namesOf = (uid) => ({ srcs: routerData(uid).srcs, dsts: routerData(uid).dsts });
const prefixList = (uids) =>
  uids
    .map((u) => routerData(u).prefix)
    .filter(Boolean)
    .join(', ');

function finish() {
  clearTimeout(pending.timer);
  const { changes, totals, quiet } = pending;
  pending = null;
  if (quiet.length) {
    const many = S.routers.length > 1 && prefixList(quiet);
    const title = many ? `Router ${many} did not answer` : 'The router did not answer';
    return showResult('warn', title, 'The names did not change. Check the router connection, then try again.');
  }
  const sum = (k) => changes.reduce((n, c) => n + c[k], 0);
  const total = { srcs: totals.reduce((n, t) => n + t.srcs, 0), dsts: totals.reduce((n, t) => n + t.dsts, 0) };
  const changed = { srcs: sum('srcs'), dsts: sum('dsts') };
  showResult('done', changed.srcs || changed.dsts ? 'Router names updated' : 'Router names re-read', changeText(changed, total));
}

export function rereadNames() {
  if (!wsSend({ t: 'rereadNames' })) return false;
  if (pending) clearTimeout(pending.timer);
  // The server reads the names of every router (RefreshNames).
  const uids = S.routers.length ? S.routers.map((r) => r.uid) : [''];
  const wait = new Map(uids.map((u) => [u, { at: routerData(u).namesAt, before: namesOf(u) }]));
  pending = { wait, changes: [], totals: [], quiet: [], timer: setTimeout(timedOut, WAIT_MS) };
  showResult('info', 'Re-reading router names…', '');
  return true;
}

function timedOut() {
  if (!pending) return;
  pending.quiet.push(...pending.wait.keys());
  finish();
}

// Each answer names its router. A reply of the first router can name it by its UID or blank.
on('namesFrom', (uid) => {
  if (!pending) return;
  const key = pending.wait.has(uid) ? uid : isDefaultRouter(routerData(uid)) && pending.wait.has('') ? '' : uid;
  const was = pending.wait.get(key);
  if (!was) return;
  pending.wait.delete(key);
  const now = namesOf(key);
  const got = now.srcs !== was.before.srcs || now.dsts !== was.before.dsts;
  if (got || routerData(key).namesAt !== was.at) {
    pending.changes.push(got ? namesChange(was.before, now) : { srcs: 0, dsts: 0 });
    pending.totals.push({ srcs: now.srcs.length, dsts: now.dsts.length });
  } else pending.quiet.push(key);
  if (!pending.wait.size) finish();
});
