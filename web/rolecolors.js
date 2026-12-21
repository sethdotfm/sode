// Role colors on every page. Each saved color goes on <html> as --sode-<kind>-c, -hover and -ink, with a
// data-sode-<kind> mark. sodecolors.css maps them onto the kit's tokens (ADR 0014 addendum, 2026-12-20). A blank color
// takes the mark away, so the kit's own color shows. The last colors are kept for the next load, so a Take does not
// show the kit's color before the hello.

import { on } from './core.js';
import { readJSON, writeJSON } from './store.js';
import { ROLE_KINDS, roleColorVars } from './rolecolorrules.js';

const CACHE = 'sode-role-colors';
const root = document.documentElement;

function apply(cfg) {
  // The Node tests' page stub has no style.
  if (!root?.style?.setProperty) return;
  const vars = roleColorVars(cfg);
  for (const { kind } of ROLE_KINDS) {
    const v = vars[kind];
    for (const part of ['c', 'hover', 'ink']) {
      if (v) root.style.setProperty(`--sode-${kind}-${part}`, v[part]);
      else root.style.removeProperty(`--sode-${kind}-${part}`);
    }
    root.toggleAttribute(`data-sode-${kind}`, !!v);
  }
}

apply(readJSON(CACHE));
on('helloCfg', (cfg) => {
  const saved = Object.fromEntries(ROLE_KINDS.map(({ key }) => [key, cfg?.[key] || '']));
  writeJSON(CACHE, saved);
  apply(saved);
});
