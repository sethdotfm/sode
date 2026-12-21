// Settings > Routers > Tie lines: suggestions (pure rules, Node-tested). Sode suggests a tie line where a destination on
// one router has the same name as a source on another router (trimmed, case ignored). A suggestion is only a hint: an
// Administrator accepts it, and nothing but the saved list of tie lines reaches a take (docs/tielines-design.md).

import { MAX_TIE_NAME } from './tielinerules.js';

const fold = (s) =>
  String(s || '')
    .trim()
    .toLowerCase();

export const endsKey = (from, to) => `${from.router}/${from.n}/${to.router}/${to.n}`;

// Each group shows at most this many suggestions. Two routers with 50 spare ends of one name give 2500 matches. A list
// that long helps nobody, and an accept or a dismissal shows the next one.
export const SUGGEST_MAX = 20;

const byNumber = (list) => [...list].sort((x, y) => x[0] - y[0]);

// routers: [{uid, dst: [[n, name]], src: [[n, name]]}]. Gives every suggestion, {key, from, to, name}. A pair that a
// tie line already has, or that is in dismissed (a set of keys), gives none. A blank name matches nothing. The order is
// the router order, then the destination and source numbers, so the same names always give the same list.
export function suggest(routers, tieLines, dismissed) {
  const have = new Set(tieLines.map((t) => endsKey(t.from, t.to)));
  const out = [];
  for (const a of routers) {
    for (const b of routers) {
      if (a.uid === b.uid) continue;
      const srcs = new Map();
      for (const [n, name] of byNumber(b.src)) {
        const k = fold(name);
        if (k) (srcs.get(k) || srcs.set(k, []).get(k)).push([n, String(name).trim()]);
      }
      for (const [dn, dname] of byNumber(a.dst)) {
        for (const [sn, sname] of srcs.get(fold(dname)) || []) {
          const from = { router: a.uid, n: dn };
          const to = { router: b.uid, n: sn };
          const key = endsKey(from, to);
          if (!have.has(key) && !dismissed.has(key)) out.push({ key, from, to, name: sname });
        }
      }
    }
  }
  return out;
}

// The suggestions of suggest() in groups by link direction (from router > to router), in the same order. A group is
// {key, from, to, all, total, shown, more}. all has every suggestion of the group. shown has at most SUGGEST_MAX rows,
// and more counts the suggestions that do not show. places (placesOf the groups shown before) keeps the rows still. A
// row that stays keeps its place. The first suggestion that did not show takes the place of one that went. So after an
// Accept or a Dismiss the next one comes under the pointer. A place with no suggestion left to fill it is null (an
// empty row). A group that showed before keeps its place with total 0. So the rows below never move. When no
// group has a suggestion, there are no groups.
export function suggestGroups(all, places = new Map()) {
  const by = new Map([...places].map(([key, p]) => [key, { key, from: p.from, to: p.to, all: [] }]));
  for (const s of all) {
    const key = `${s.from.router}>${s.to.router}`;
    if (!by.has(key)) by.set(key, { key, from: s.from.router, to: s.to.router, all: [] });
    by.get(key).all.push(s);
  }
  const out = [...by.values()].map((g) => {
    const at = new Map(g.all.map((s) => [s.key, s]));
    const slots = (places.get(g.key)?.keys || []).map((k) => at.get(k) || null);
    const kept = new Set(slots.filter(Boolean).map((s) => s.key));
    const fresh = g.all.filter((s) => !kept.has(s.key));
    const rows = slots.map((s) => s || fresh.shift() || null);
    while (rows.length < SUGGEST_MAX && fresh.length) rows.push(fresh.shift());
    const shown = rows.slice(0, SUGGEST_MAX);
    return { ...g, total: g.all.length, shown, more: g.all.length - shown.filter(Boolean).length };
  });
  return out.some((g) => g.total) ? out : [];
}

// The places of the rows that show, for the next suggestGroups: {from, to, keys} by group, null for an empty row.
export const placesOf = (groups) => new Map(groups.map((g) => [g.key, { from: g.from, to: g.to, keys: g.shown.map((s) => s?.key ?? null) }]));

// One string for what the list shows. text(s) adds what a row shows beside the suggestion (the end names). The same
// string means that the list need not be built again.
export function suggestSig(groups, text = () => '') {
  return JSON.stringify(groups.map((g) => [g.key, g.total, g.shown.map((s) => s && [s.key, s.name, text(s)])]));
}

// The tie lines with one more for each accepted suggestion, each with its own name (acceptName).
export function acceptMany(tieLines, picks) {
  const out = [...tieLines];
  for (const s of picks) out.push({ id: '', name: acceptName(s.name, out), from: s.from, to: s.to });
  return out;
}

// A Tie line name for an accepted suggestion: the source name, with a number added when another tie line has it.
export function acceptName(name, tieLines) {
  const used = new Set(tieLines.map((t) => fold(t.name)));
  const cut = (s) => [...s].slice(0, MAX_TIE_NAME).join('');
  let out = cut(name);
  for (let i = 2; used.has(fold(out)); i++) {
    const tail = ` ${i}`;
    out = cut(name).slice(0, MAX_TIE_NAME - tail.length) + tail;
  }
  return out;
}
