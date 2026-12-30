// Capture status in the Grid popup (GLOSSARY.md): what the picked names have now, as routes that a preset can keep. Pure.
// The routes of a name come from gridpanelnow.js, as in Add to preset. This adds the real source behind a tie line, and the
// reason for each part that a preset cannot keep. All numbers are item numbers (routerids.js).
import { dstNow, srcNow } from './gridpanelnow.js';
import { viaNames } from './viarules.js';
import { acrossRouters } from './routerids.js';

// The tally with the real source in the place of a tie line's own end. So a picked source also finds what it feeds through
// tie lines. A mixed row counts for its first source, and then the capture leaves it out by name.
function realTally({ tally, via, idOf }) {
  const real = new Map(tally);
  for (const [dst, rows] of via) {
    const row = new Map(tally.get(dst));
    for (const [level, v] of rows) if (v.origin) row.set(level, idOf(v.origin));
    real.set(dst, row);
  }
  return real;
}

// Destinations by the levels they have, since the Levels box can give other levels on another router.
function byLevels(dsts, levelsOf) {
  const by = new Map();
  for (const d of dsts) {
    const levels = levelsOf(d);
    const k = levels.join();
    if (!by.has(k)) by.set(k, { levels, dsts: [] });
    by.get(k).dsts.push(d);
  }
  return [...by.values()];
}

// The real source of src on dst and level: `{ src, ties, via }`, or { why } when a preset cannot keep it. A tie line's own
// end never counts as the source.
function realOf(dst, level, src, w) {
  const row = w.via.get(dst)?.get(level);
  if (!row) return w.tieEnd(src) ? { why: 'tieUnknown' } : w.srcs.has(src) ? { src } : { why: 'rights' };
  const via = viaNames(row);
  if (row.mixed) return { why: 'tieMixed', via };
  if (row.nothing) return { why: 'tieNothing', via };
  if (row.unknown || row.loop) return { why: 'tieUnknown', via };
  // With Hidden Rights the server gives no origin that the user cannot see.
  const real = row.origin && w.idOf(row.origin);
  if (real == null || !w.srcs.has(real)) return { why: 'rights' };
  // A preset item on one router has no tie lines (presetref.js).
  if (!acrossRouters(real, dst)) return { src: real };
  if (!row.via.every((v) => w.tieSaved(v.id))) return { why: 'tieOnce', via };
  return { src: real, ties: row.via.map((v) => v.id), via };
}

// captureOf: what the picks { srcs, dsts } have now. A picked destination gives its routes. A picked source gives the
// destinations and the levels that it feeds. Each destination comes one time. w is the grid's state:
//   levelsOf(dst): the levels of the Levels box on the router of dst. `tally` and `via` are envFrom's (panelrules.js).
//   srcs: the Set of sources in the user's Rights. dsts: the grid's destinations in order. up(dst): its router is connected.
//   idOf(end): the item number of an end { router, n }. tieEnd(src): a tie line ends on that source.
//   tieSaved(id): the tie line is in the settings.
// Gives `{ routes: [{ dst, src, levels, ties?, via? }], out: [{ dst or src, levels, why, via? }] }`.
export function captureOf(picks, w) {
  const want = new Map(picks.dsts.map((d) => [d, new Set(w.levelsOf(d))]));
  const out = [];
  if (picks.srcs.length) {
    const real = realTally(w);
    const groups = byLevels(w.dsts, w.levelsOf);
    for (const s of picks.srcs) {
      const items = groups.flatMap((g) => [w.tally, real].flatMap((t) => srcNow(t, s, g.levels, g.dsts).items));
      if (!items.length) out.push({ src: s, levels: [], why: 'feeds' });
      for (const it of items)
        for (const d of it.dsts) {
          if (!want.has(d)) want.set(d, new Set());
          it.levels.forEach((l) => want.get(d).add(l));
        }
    }
  }
  const routes = [];
  for (const [dst, set] of want) {
    const levels = [...set].sort((a, b) => a - b);
    const mine = new Map();
    const left = new Map();
    const leave = (level, why, via) => {
      const k = `${why} ${via || ''}`;
      if (!left.has(k)) left.set(k, { dst, levels: [], why, ...(via ? { via } : {}) });
      if (level != null) left.get(k).levels.push(level);
    };
    if (!levels.length) leave(null, 'levels');
    else if (!w.up(dst)) levels.forEach((l) => leave(l, 'down'));
    else {
      const srcAt = new Map(dstNow(w.tally, dst, levels).items.flatMap((it) => it.levels.map((l) => [l, it.src])));
      for (const l of levels) {
        if (!srcAt.has(l)) {
          leave(l, w.tally.get(dst)?.get(l) == null ? 'unknown' : 'nothing');
          continue;
        }
        const r = realOf(dst, l, srcAt.get(l), w);
        if (r.why) {
          leave(l, r.why, r.via);
          continue;
        }
        const k = [r.src, ...(r.ties || [])].join();
        if (!mine.has(k)) mine.set(k, { dst, src: r.src, levels: [], ...(r.ties ? { ties: r.ties, via: r.via } : {}) });
        mine.get(k).levels.push(l);
      }
    }
    routes.push(...mine.values());
    out.push(...left.values());
  }
  return { routes, out };
}

const many = (n, one) => `${n} ${one}${n === 1 ? '' : 's'}`;

// "10 destinations, 12 routes to save, 2 left out" in the popup's bar.
export function captureWords({ routes, out }) {
  if (!routes.length) return out.length ? 'Nothing to save' : 'Pick destinations or sources to save';
  const dsts = new Set(routes.map((r) => r.dst)).size;
  return `${many(dsts, 'destination')}, ${many(routes.length, 'route')} to save${out.length ? `, ${out.length} left out` : ''}`;
}

const REASON = {
  nothing: () => 'nothing is routed',
  unknown: () => 'Sode does not know its source now',
  down: (o, names) => `${names.router(o.dst)} is not connected`,
  rights: () => 'its source is outside your Rights',
  levels: () => 'its router has none of the levels in the Levels box',
  feeds: () => 'it feeds no destination on these levels',
  tieUnknown: (o) => `the source of ${o.via || 'its tie line'} is not known`,
  tieNothing: (o) => `nothing is routed Via ${o.via}`,
  tieMixed: (o) => `${o.via} has more than one source`,
  tieOnce: (o) => `it goes Via ${o.via}, which is not a saved tie line`,
};

// The reason of a left-out part, as a sentence for the dialog's table. names is { destination, source, router }.
export function captureReason(o, names) {
  const t = REASON[o.why](o, names);
  return o.dst == null ? `${names.source(o.src)}: ${t}` : t[0].toUpperCase() + t.slice(1);
}

// Why Save as preset is off, or ''.
export function captureWhy({ routes, out }, names) {
  if (routes.length) return '';
  if (!out.length) return 'Nothing to save: pick destinations or sources first.';
  const [o] = out;
  const name = o.dst == null ? names.source(o.src) : names.destination(o.dst);
  const more = out.length - 1;
  return `Nothing to save. ${name}: ${REASON[o.why](o, names)}.${more ? ` ${more} more ${more === 1 ? 'is' : 'are'} left out.` : ''}`;
}
