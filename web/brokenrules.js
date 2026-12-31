// The server's marks last until the next name read, so a mark counts only while the item still holds that reference. Pure (Node-tested).
import { PANEL_STATES } from './statewords.js';
import { parseFilter, filterText } from './filter.js';

const SIDE = { source: 'src', destination: 'dst' };
const upper = (s) => s[0].toUpperCase() + s.slice(1);
const same = (a, b) =>
  String(a ?? '')
    .trim()
    .toLowerCase() ===
  String(b ?? '')
    .trim()
    .toLowerCase();

// A blank router on one of the two is not checked.
const sameRouter = (a, b) => !a || !b || a === b;

function holds(it, m) {
  const { n, router } = m?.ref || {};
  const dstRouter = it.dstRouter || it.router;
  switch (m?.kind) {
    case 'source':
      return it.src === n && sameRouter(it.router, router);
    case 'destination':
      return it.dsts.includes(n) && sameRouter(dstRouter, router);
    case 'level':
      return it.levels.includes(n) && (sameRouter(it.router, router) || sameRouter(dstRouter, router));
    case 'router':
      return (it.router || '') === (m.ref.router || '');
    case 'tie':
      return (it.ties || []).includes(m.tie);
    default:
      return true;
  }
}

const list = (x) => (Array.isArray(x) ? x.filter((m) => m && typeof m === 'object' && m.ref) : []);

// {broken, moved}: the preset's marks that still apply. Kinds the page cannot place (an import's skipped preset) stay.
export function presetMarks(p) {
  const keep = (m) => (['source', 'destination', 'level', 'router', 'tie'].includes(m.kind) ? (p.items || []).some((it) => holds(it, m)) : true);
  return { broken: list(p.broken).filter(keep), moved: list(p.moved).filter(keep) };
}

function terms(text) {
  const r = parseFilter(String(text ?? ''));
  const out = { nums: new Set(), exact: [] };
  for (const t of r.rules || []) {
    if (t.not) continue;
    if (t.kind === 'num') out.nums.add(t.a);
    if (t.kind === 'exact') out.exact.push(t.text);
  }
  return out;
}

// A filter set entry (filterstore.js: {f, broken}). offsetOf(uid): a router's numberOffset, since the text holds shown
// numbers.
export function filterSetMarks(s, offsetOf) {
  const by = { source: terms(s.f?.src), destination: terms(s.f?.dst) };
  const keep = (m) => {
    const t = by[m.kind];
    if (!t) return true;
    return m.ref.n >= 0 ? t.nums.has(m.ref.n + offsetOf(m.ref.router)) : t.exact.some((x) => same(x, m.ref.name));
  };
  return { broken: list(s.broken).filter(keep), moved: [] };
}

// A panel's source or destination cell: the status of the panel's mark on its number (panelstore.go keeps the marks).
export function cellStatus(panel, cell) {
  if (cell?.kind !== 'source' && cell?.kind !== 'destination') return '';
  const on = (l) => list(l).some((m) => m.kind === cell.kind && m.ref.n === cell.n);
  return on(panel?.broken) ? 'broken' : on(panel?.moved) ? 'moved' : '';
}

// Replace term (filter editor): a Broken number or exact term, offered with the name that a name read found in its place.

const isMarkTerm = (t, m, offsetOf) =>
  !t.not && (m.ref.n >= 0 ? t.kind === 'num' && t.a === m.ref.n + offsetOf(m.ref.router) : t.kind === 'exact' && same(t.text, m.ref.name));

// The text with the first positive term for mark m replaced by next: digits make a number term, else an exact term.
export function replaceTerm(text, m, offsetOf, next) {
  const r = parseFilter(String(text ?? ''));
  const v = String(next ?? '').trim();
  if (!r.rules || !v) return text;
  const i = r.rules.findIndex((t) => isMarkTerm(t, m, offsetOf));
  if (i < 0) return text;
  r.rules[i] = /^\d+$/.test(v) ? { not: false, kind: 'num', a: Number(v) } : { not: false, kind: 'exact', text: v };
  return filterText(r.rules);
}

// now: the new name a name read found, or ''.
export function replaceRows(s, offsetOf) {
  const rows = [];
  for (const m of filterSetMarks(s, offsetOf).broken) {
    const side = SIDE[m.kind];
    if (!side) continue;
    const t = (parseFilter(String(s.f?.[side] ?? '')).rules || []).find((x) => isMarkTerm(x, m, offsetOf));
    if (t) rows.push({ side, mark: m, term: filterText([t]), now: String(m.now || '') });
  }
  return rows;
}

// role: the lockState Role, '' under a Lock (policy.go refuses brokenCount then). Everyone's count is Administrator only.
export const countAsks = (role, me) => ({ all: role === 'administrator', mine: !!role && !!me });

export const statusOf = (m) => (m.broken.length ? 'broken' : m.moved.length ? 'moved' : '');
export const STATUS_TEXT = { broken: PANEL_STATES.broken.word, moved: PANEL_STATES.moved.word };

export function leftOutLines(marks, offsetOf) {
  return marks.map((m) => {
    const r = m.ref || {};
    const name = String(r.name || '').trim();
    switch (m.kind) {
      case 'router':
        return 'Its router is not in Sode';
      case 'level':
        return `Level ${r.n}: not on the router now`;
      case 'preset':
        return name ? `Preset "${name}": not in Sode` : 'A preset: not in Sode';
      case 'tie':
        // A preset's route across routers names a tie line that an Administrator deleted (docs/tielines-design.md).
        return 'A tie line of a route across routers: not in Sode';
      case 'source':
      case 'destination':
        return r.n >= 0
          ? `${upper(m.kind)} ${r.n + offsetOf(r.router)}${name ? ` ${name}` : ''}: not on the router now`
          : `${upper(m.kind)} "${name}": no ${m.kind} has this name now`;
      default:
        return `${upper(String(m.kind || 'part'))}: missing`;
    }
  });
}

// A dismissed entry stays dismissed while its marks stay the same, for the page's lifetime.

const sig = (marks) =>
  marks
    .map((m) => `${m.kind}:${m.ref.router || ''}:${m.ref.n}:${m.ref.name || ''}:${m.tie || ''}`)
    .sort()
    .join('|');

export const newBannerState = () => new Map(); // key -> {sig, dismissed}

// item: {key, broken, moved}, its marks as presetMarks or filterSetMarks gives them.
export function useItem(st, item) {
  if (!item.broken.length) return;
  const s = sig(item.broken);
  const was = st.get(item.key);
  if (was?.dismissed && was.sig === s) return;
  st.set(item.key, { sig: s, dismissed: false });
}

export function dismissItem(st, key) {
  const was = st.get(key);
  if (was) was.dismissed = true;
}

// A gone or fixed item leaves the state, so a later break is new.
export function bannerItems(st, now) {
  const out = [];
  for (const [key, v] of st) {
    const it = now.get(key);
    if (!it || !it.broken.length) {
      st.delete(key);
      continue;
    }
    if (!v.dismissed) out.push(it);
  }
  return out;
}

// This browser's items (no server marks): the same rules against the page's names. They keep a gone number's old
// name, so this check cannot see a gone number. It finds Name moved for presets and, for filter sets, an exact term
// that no name matches.

const at = (map, name, not) => {
  for (const [n, v] of map) if (n !== not && same(v, name)) return true;
  return false;
};

// names: a Map of router UID to {src, dst}, each a Map of number to name. router: the UID of an item that names none.
export function localPresetMarks(p, names, router) {
  const moved = [];
  const check = (kind, n, stored, r) => {
    const map = names.get(r)?.[SIDE[kind]];
    const now = map?.get(n);
    if (!stored || now == null || same(now, stored) || !at(map, stored, n)) return;
    if (!moved.some((m) => m.kind === kind && m.ref.n === n && m.ref.router === r)) moved.push({ kind, ref: { router: r, n, name: stored } });
  };
  for (const it of p.items || []) {
    const r = it.router || router;
    check('source', it.src, it.srcName, r);
    for (const d of it.dsts) check('destination', d, it.dstNames?.[d], it.dstRouter || r);
  }
  return { broken: [], moved };
}

// As the server checks a set (brokencheck.go filterSet): its own router, or every router for a set with none. A router
// with no names yet proves nothing.
export function localFilterMarks(s, names) {
  const uids = s.f?.router ? [s.f.router] : [...names.keys()];
  const broken = [];
  for (const [kind, text] of [
    ['source', s.f?.src],
    ['destination', s.f?.dst],
  ]) {
    const maps = uids.map((uid) => names.get(uid)?.[SIDE[kind]]);
    if (!maps.length || maps.some((map) => !map?.size)) continue;
    for (const name of terms(text).exact) {
      if (!maps.some((map) => at(map, name, null))) broken.push({ kind, ref: { router: uids.length === 1 ? uids[0] : '', n: -1, name } });
    }
  }
  return { broken, moved: [] };
}
