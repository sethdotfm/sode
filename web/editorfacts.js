// The read-only block that says what the selected cells hold: ID, Name, Type and Text, or the count and the range of
// IDs. The rows are cellfacts.js. fixed keeps the room of every row on one line each, so what is under the block never
// moves, and a long value ends in an ellipsis with its full text in a tooltip.
import { el, setTip } from './core.js';
import { cellFacts, FACT_ROWS } from './cellfacts.js';

export function createFacts(ed, { fixed = false } = {}) {
  const node = el('dl', `bl-kv bl-kv--inline sode-facts${fixed ? ' sode-facts--fixed' : ''}`);
  if (fixed) node.style.setProperty('--sode-fact-rows', FACT_ROWS);
  let shown = '';
  return {
    node,
    // The same rows leave the nodes as they are.
    update(cells) {
      const rows = cellFacts(cells, { names: ed.names(), pages: ed.pages() });
      const key = JSON.stringify(rows);
      if (key === shown) return;
      shown = key;
      node.replaceChildren(
        ...rows.map(([k, v]) => {
          const val = el('dd', `bl-kv__val${fixed ? ' bl-truncate' : ''}`, v);
          if (fixed) setTip(val, v);
          return el('div', 'bl-kv__item', el('dt', 'bl-kv__key', k), val);
        }),
      );
    },
  };
}
