// One preset item as the text a person types: Source, Destinations and Levels. The Presets dialog edits a row of its
// table in place with these (presetroutes.js). parseRow reads the text back into an item. The store and its checks are
// presetstore.js.

import { S, search, srcItem, dstItem, routerData, routerOfItem, numText } from './core.js';
import { levelInput, parseLevels } from './levelview.js';
import { readSide } from './presetstore.js';
import { across } from './presetref.js';
import { pickRoute } from './tiepicker.js';
import { pickState, storedState, tieIdsOf, otherRoutePicked } from './tiepickrules.js';

export const SRC_EXAMPLE = '12 or Cam 1';
export const DST_EXAMPLE = '12, 20-24, Monitor 1';
export const blankRow = () => ({ src: '', dsts: '', levels: '' });

// A row keeps the routers of its item, so a bare number stays on them. A row across routers also keeps its tie lines
// and the two routers that they join (tieFor). A change of either router drops them.
const at = (u) => routerOfItem({ router: u });
export function rowFromItem(it) {
  const dr = it.dstRouter || it.router;
  return {
    src: numText(srcItem(it.src, '', at(it.router))),
    dsts: it.dsts.map((n) => numText(dstItem(n, '', at(dr)))).join(', '),
    // Levels are those of the destinations' router, as parseRow reads them.
    levels: it.levels.length ? levelInput(it.levels, undefined, at(dr)) : '',
    router: it.router || '',
    dstRouter: dr || '',
    ties: across(it) ? [...(it.ties || [])] : [],
    tieFor: across(it) ? `${it.router} ${dr}` : '',
  };
}

// The levels example of a row: the first router's levels, first to last.
export const levelRange = (ls) => (ls.length ? `${ls[0].label}-${ls[ls.length - 1].label}` : '');

// The routers a row can name, the first one first: { uid, prefix, off }.
const rowRouters = () =>
  (S.routers.length ? S.routers : [routerData('')]).map((r) => ({
    uid: r.uid,
    prefix: r.prefix || '',
    off: routerData(r.uid).off,
  }));
const lookup = (side) => (t, uid) => search(routerData(uid)[side], t, 1)[0]?.n ?? null;
const tieName = (id) => (S.cfg?.tieLines || []).find((t) => t.id === id)?.name || 'a tie line that Sode no longer has';
export function parseRow(r) {
  const routers = rowRouters();
  const s = readSide(r.src, { routers, at: r.router || routers[0].uid, lookup: lookup('srcs') });
  const d = readSide(r.dsts, { routers, at: r.dstRouter || s.router, lookup: lookup('dsts') });
  let levels = [],
    badLevels = false;
  if (r.levels.trim()) {
    const l = parseLevels(r.levels, false, at(d.router));
    if (l) levels = l;
    else badLevels = true;
  }
  const bad = [...s.bad.map((t) => `source “${t}”`), ...d.bad.map((t) => `destination “${t}”`), ...(badLevels ? ['levels'] : [])];
  if (s.ns.length > 1) bad.push('more than one source');
  if (d.mixed) bad.push('destinations on two routers');
  const crossing = s.router !== d.router;
  const ties = crossing && r.tieFor === `${s.router} ${d.router}` ? r.ties || [] : [];
  const item = { src: s.ns.length === 1 ? s.ns[0] : -1, dsts: d.ns, levels, router: s.router, ...(crossing ? { dstRouter: d.router, ties } : {}) };
  const known = routerData(at(s.router)).srcBy.has(item.src) && item.dsts.every((n) => routerData(at(d.router)).dstBy.has(n));
  const via = !crossing ? '' : ties.length ? `, Via ${ties.map(tieName).join(', ')}` : ', choose the tie lines';
  const text = bad.length
    ? `Not understood: ${bad.join(', ')}`
    : !item.dsts.length && item.src < 0
      ? ''
      : `${item.src >= 0 ? srcItem(item.src, '', at(s.router)).label : '?'} → ${item.dsts.map((n) => dstItem(n, '', at(d.router)).label).join(', ') || '?'}${via}${known ? '' : ' (not on the router now)'}`;
  return { item, text, error: bad.length > 0, known };
}

// chooseTies opens the Tie line picker for item, a route across routers, on its tie lines if it has them. done(ties)
// gets the chosen tie line ids. A preset stores saved tie lines only, so an Other route is refused: refused(text).
export function chooseTies(item, { done, refused, onClose = () => {} }) {
  const ref = (u, n) => ({ router: u, n });
  pickRoute({
    routes: () => [{ src: ref(item.router, item.src), dst: ref(item.dstRouter, item.dsts[0]), levels: item.levels }],
    state: item.ties?.length ? (route) => storedState(route, item.ties) : pickState,
    head: 'Tie lines for the preset',
    final: true,
    use: 'Use',
    onPick: (st) => {
      if (otherRoutePicked(st)) {
        refused('A preset stores saved tie lines only. Choose a saved tie line, or save the Other route in Settings first.');
        return onClose();
      }
      done(tieIdsOf(st));
    },
    onClose,
  });
}
