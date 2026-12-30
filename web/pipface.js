// What a pip shows (ADR 0017): its own name, its current source, what is staged and its states. Pure. ctx is paintGrid's.
import { sourcesOfDestination, pendingRoutes, resultShown } from './panelmodel.js';
import { pipTarget } from './multiviewrules.js';
import { pagesOf, pageLabel } from './panelpages.js';
import { artOf, artBOf, withDefault } from './panellook.js';
import { routerN } from './routerids.js';

const hasArt = (cell) => !!artOf(cell) || !!artBOf(cell);

// src is the one current source, or -1. source is blank until the tally has the destination: no answer is not "No source".
export function pipFace(cell, { st, env, names, now, panel }) {
  const srcs = sourcesOfDestination(st, env, cell);
  const known = !!env.tally.get(cell.n)?.size;
  const staged = pendingRoutes(st).find((x) => x.dst === cell.n);
  const pages = pagesOf(panel);
  const to = pages.findIndex((p) => p.id === pipTarget(panel, cell));
  return {
    id: cell.showId === true ? names.id(cell) : '',
    name: names.of(cell),
    src: srcs.length === 1 ? srcs[0] : -1,
    source: srcs.length > 1 ? 'Mixed sources' : srcs.length ? names.source(srcs[0]) : known ? 'No source' : '',
    mixed: srcs.length > 1 ? srcs.map(names.source) : [],
    staged: staged ? names.source(staged.src) : '',
    viewed: st.view?.dst === cell.n,
    held: env.protectedDsts.has(cell.n),
    result: resultShown(st, cell.n, now),
    opens: to < 0 ? '' : pageLabel(pages[to], to),
  };
}

const sourcesText = (f) => [
  f.mixed.length ? `mixed sources ${f.mixed.join(' and ')}` : f.src >= 0 ? `current source ${f.source}` : lower(f.source),
  f.staged && `staged source ${f.staged}`,
];

const lower = (s) => s && s[0].toLowerCase() + s.slice(1);

// The pip's accessible name. It takes the place of the cell's words and of the labels of its icons, so it has every state.
export function pipLabel(f, { down = false, status = '' } = {}) {
  const result = f.result && lower(f.result.result === 'failed' ? f.result.text : f.result.word);
  return [
    f.id ? `${f.id} ${f.name}` : f.name,
    ...sourcesText(f),
    f.viewed && 'viewed',
    f.held && 'protected',
    down && 'router down',
    lower(status),
    result,
    f.opens && `opens Page ${f.opens}`,
  ]
    .filter(Boolean)
    .join(', ');
}

// Back to Multiview's accessible name: a low cell shows an arrow for its words.
export const backLabel = (words, f) => [words, f.name, ...sourcesText(f), f.held && 'protected'].filter(Boolean).join(', ');

// The cell that a pip's artwork is drawn from, or null. The artwork is the source's: what a Source cell sets for it, on the
// pip's Source Page first, else its Default artwork. With neither, it is the artwork that the pip's own cell sets. Hide text
// is the pip's own, and it applies only to artwork that names the source. defaults is a defaultsBy Map, and uidOf(n) the UID
// of the router of item number n.
export function pipArt(panel, cell, src, defaults, uidOf = () => '') {
  if (src >= 0) {
    const pages = pagesOf(panel);
    const near = [...pages.filter((p) => p.id === cell.page), ...pages.filter((p) => p.id !== cell.page)];
    const own = near.flatMap((p) => p.cells || []).find((c) => c.kind === 'source' && c.n === src && hasArt(c));
    const drawn = own || withDefault({ kind: 'source', router: uidOf(src), n: routerN(src) }, defaults);
    if (hasArt(drawn)) return { art: drawn.art, artB: drawn.artB, hideText: cell.hideText === true };
  }
  return hasArt(cell) ? { art: cell.art, artB: cell.artB, hideText: false } : null;
}
