// The Via nodes of the main page (docs/tielines-design.md, Via). The Via mark goes after a source that tie lines feed.
// A mixed chain also shows its level pie. The words are viarules.js's.
import { el, endSrcLabel, routerOfItem, setTip } from './core.js';
import { viaWord, viaText, pieGroups } from './viarules.js';
import { levelBar } from './levelview.js';

// viaMark: "Via TIE 3, TIE 9" as the tie line's Sode chip (VIA), "(mixed)" added for a mixed chain. The tip has the full chain.
export const VIA = 'sode-chip sode-chip--tie sode-via';
export function viaMark(row) {
  const m = el('span', VIA, el('span', 'bl-truncate', `${viaWord(row)}${row.mixed ? ' (mixed)' : ''}`));
  setTip(m, viaText(row, endSrcLabel));
  return m;
}

// viaWordMark: the Via mark of words that are made already (a History row's "Via TIE 3").
export const viaWordMark = (text) => el('span', VIA, el('span', 'bl-truncate', text));

// pieRows: the level pie of a mixed chain, one row for each origin upstream of the nearest tie line. Each row has the
// levels of that router that carry the origin.
export function pieRows(row, srcEnd) {
  if (!row.mixed) return [];
  const up = routerOfItem({ router: row.levelsRouter });
  return pieGroups(row).map((g) =>
    el('div', 'sode__route sode-via__pie', levelBar(g.levels, up), srcEnd(g.origin, g.origin ? endSrcLabel(g.origin) : 'nothing')),
  );
}
