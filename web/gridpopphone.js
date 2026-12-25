// The Grid popup on the phone layout (gridpopup.js, gridpopup.css). A row over the grid has Search, the levels in words
// and Close. Search and the levels each open their part under the row, one at a time. A bar under the grid has what is
// picked or staged, Clear and Take, in reach of a thumb. A refusal is over that bar, so no crosspoint moves.
import { el, icon } from './core.js';
import { keepFocusInView } from './layout.js';
import { levelsButton } from './gridpanelheadview.js';

// parts: { band, finds, levels, grid, note, rows, done, close }, nodes of the popup. foot is the host of the body's
// Take and Clear (gridpaneltake.js). place(phone) puts each node where the layout has it.
export function popPhone({ band, finds, levels, grid, note, rows, done, close }) {
  const search = el('button', { class: 'bl-btn sode-gridpop__search', type: 'button', 'aria-label': 'Search' }, icon('search', false));
  search.append(el('span', 'sode-gridpop__search-word', 'Search'));
  const lv = levelsButton();
  // Only one part is open, so the grid keeps the most rows.
  let open = '';
  const show = (part) => {
    open = part;
    drawer.hidden = !part;
    finds.hidden = part !== 'finds';
    drawer.toggleAttribute('data-levels', part === 'levels');
    search.setAttribute('aria-expanded', String(part === 'finds'));
    lv.node.setAttribute('aria-expanded', String(part === 'levels'));
  };
  search.addEventListener('click', () => show(open === 'finds' ? '' : 'finds'));
  lv.node.addEventListener('click', () => show(open === 'levels' ? '' : 'levels'));
  const drawer = el('div', { class: 'sode-gridpop__drawer', 'data-density': '3', hidden: true });
  keepFocusInView(drawer);
  // The search box last used, for the low screen over the keyboard (gridpopup.css).
  finds.addEventListener('focusin', (e) => {
    const kind = e.target.closest('[data-kind]')?.dataset.kind;
    if (kind) drawer.dataset.find = kind;
  });
  const foot = el('div', { class: 'sode-gridpop__foot', 'data-density': '3' });
  grid.after(foot);
  const home = [finds, note, rows, done].map((n) => [n, n.nextSibling]);
  let was = null;
  return {
    foot,
    paintLevels: lv.paint,
    place(phone) {
      if (phone === was) return;
      was = phone;
      if (phone) {
        band.dataset.density = '3';
        band.prepend(search, lv.node);
        band.after(drawer);
        drawer.append(finds, levels);
        grid.after(note);
        foot.prepend(rows);
        foot.append(done);
        show(open);
        return;
      }
      delete band.dataset.density;
      search.remove();
      lv.node.remove();
      drawer.remove();
      finds.hidden = false;
      // Last first, since the next sibling of one can be another.
      for (const [n, next] of [...home].reverse()) band.insertBefore(n, next?.parentNode === band ? next : close);
      finds.after(levels);
    },
  };
}
