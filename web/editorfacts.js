// The read-only words that say what the selected cells hold (rules in cellfacts.js). The Cell tab has a block, and the smart
// menu has one line at its top.
import { el } from './core.js';
import { cellFacts } from './cellfacts.js';

export function createFacts(ed) {
  const node = el('dl', 'bl-kv bl-kv--inline sode-facts');
  let shown = '';
  return {
    node,
    // The same rows leave the nodes as they are.
    update(cells) {
      const rows = cellFacts(cells, { names: ed.names(), pages: ed.pages() });
      const key = JSON.stringify(rows);
      if (key === shown) return;
      shown = key;
      node.replaceChildren(...rows.map(([k, v]) => el('div', 'bl-kv__item', el('dt', 'bl-kv__key', k), el('dd', 'bl-kv__val', v))));
    },
  };
}

// line is [main, more], such as factsLine's. A line that does not fit ends in an ellipsis, and tooltip.js shows it all.
export function createFactsLine() {
  const main = el('span', 'bl-text-strong');
  const more = el('span');
  return {
    node: el('p', 'bl-truncate', main, more),
    update([a, b]) {
      main.textContent = a;
      more.textContent = b ? `, ${b}` : '';
    },
  };
}
