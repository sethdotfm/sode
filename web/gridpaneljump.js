// Jumps on a Grid panel. Pure. c is a cursor (gridpanelcursor.js), axes is gridAxes, env is envFrom's (panelrules.js).
// A result is { c } (the new cursor), { why, ... } for a note, or null when the key does nothing there.

// g: from a crosspoint or the Destination bar, along the row to its current source. The order is the levels in the Levels
// box, lowest first, then the other levels, so a breakaway has each of its sources in turn. A cursor on one of them goes
// to the next, and to the first after the last. from, when set, is the source to go on from in place of the cursor's.
// full is the panel's sources before a Filter, so a source the Filter hides is not called off the panel. A source that
// does not show is passed over while another one shows.
export function sourceJump(c, axes, env, levels, full = axes.srcs, from = null) {
  if (c.i < 0) return null;
  if (!levels.length) return { why: 'levels' };
  const dst = axes.dsts[c.i];
  const row = env.tally.get(dst) || new Map();
  const up = (a, b) => a - b;
  const box = [...levels].sort(up);
  const rest = [...row.keys()].filter((l) => !box.includes(l)).sort(up);
  const srcs = [...new Set([...box, ...rest].map((l) => row.get(l)).filter((s) => s >= 0))];
  if (!srcs.length) return { why: 'none', dst, level: box[0] };
  const shown = srcs.filter((s) => axes.srcs.includes(s));
  if (!shown.length) return { why: full.includes(srcs[0]) ? 'filtered' : 'other', dst, src: srcs[0] };
  const src = shown[(shown.indexOf(from ?? axes.srcs[c.j]) + 1) % shown.length];
  return { c: { i: c.i, j: axes.srcs.indexOf(src) } };
}

// G: down the source's column to the next destination that has it on any level, back to the top after the last.
export function holderJump(c, axes, env) {
  if (c.j < 0) return null;
  const src = axes.srcs[c.j];
  const n = axes.dsts.length;
  for (let k = 1; k <= n; k++) {
    const i = (((c.i + k) % n) + n) % n;
    const row = env.tally.get(axes.dsts[i]);
    if (row && [...row.values()].includes(src)) return { c: { i, j: c.j } };
  }
  return { why: 'unused', src };
}

// levels is GET /tally's, for the level label.
export function jumpText(r, names, levels) {
  switch (r?.why) {
    case 'levels':
      return 'Levels box is empty';
    case 'none':
      return `${names.destination(r.dst)} has no source on level ${levels.find((l) => l.level === r.level)?.label ?? r.level}`;
    case 'other':
      return `${names.source(r.src)} on ${names.destination(r.dst)} is not on this panel`;
    case 'filtered':
      return `${names.source(r.src)} on ${names.destination(r.dst)} is hidden by the Filter`;
    case 'unused':
      return `No destination on this panel has ${names.source(r.src)}`;
    default:
      return '';
  }
}
