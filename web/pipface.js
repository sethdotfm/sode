// What a pip shows (ADR 0017): its own name, its current source and its artwork. Pure. ctx is paintGrid's. Its state is
// paneltile.js's.
import { sourcesOfDestination } from './panelmodel.js';
import { pipTarget } from './multiviewrules.js';
import { pagesOf, pageLabel } from './panelpages.js';
import { artOf, artBOf, withDefault } from './panellook.js';
import { routerN } from './routerids.js';

const hasArt = (cell) => !!artOf(cell) || !!artBOf(cell);

// src is the one current source, or -1. source is blank until the tally has the destination: no answer is not "No source".
export function pipFace(cell, { st, env, names, panel }) {
  const srcs = sourcesOfDestination(st, env, cell);
  const known = !!env.tally.get(cell.n)?.size;
  const pages = pagesOf(panel);
  const to = pages.findIndex((p) => p.id === pipTarget(panel, cell));
  return {
    id: cell.showId === true ? names.id(cell) : '',
    name: names.of(cell),
    src: srcs.length === 1 ? srcs[0] : -1,
    source: srcs.length > 1 ? 'Mixed sources' : srcs.length ? names.source(srcs[0]) : known ? 'No source' : '',
    mixed: srcs.length > 1 ? srcs.map(names.source) : [],
    held: env.protectedDsts.has(cell.n),
    opens: to < 0 ? '' : pageLabel(pages[to], to),
  };
}

export const lower = (s) => s && s[0].toLowerCase() + s.slice(1);

const sourcesText = (f) => (f.mixed.length ? `mixed sources ${f.mixed.join(' and ')}` : f.src >= 0 ? `current source ${f.source}` : lower(f.source));

// The pip's accessible name. It takes the place of the cell's words. state is the words of its strip. A protected pip says
// so also under another state, since the strip shows one.
export function pipLabel(f, { state = '', status = '' } = {}) {
  return [
    f.id ? `${f.id} ${f.name}` : f.name,
    sourcesText(f),
    state,
    f.held && state !== 'protected' && 'protected',
    lower(status),
    f.opens && `opens Page ${f.opens}`,
  ]
    .filter(Boolean)
    .join(', ');
}

// The artwork a pip draws, or null (docs/panels-design.md, Multiview, has the order). Hide text applies only to artwork that
// names the source. defaults is a defaultsBy Map, and uidOf(n) the UID of the router of item number n.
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
