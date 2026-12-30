// The Panel and Cell tabs' level picker, in the main page's look. No stored subset lights every level.
import { el, routerData, routerKnown } from './core.js';
import { plural } from './gridmodel.js';
import { bigScroll } from './bigscroll.js';
import { levelPicks } from './levelbox.js';
import { levelsToggle, levelsShown, levelLocked, levelsPatch } from './sidebarrules.js';

const uisOf = (router) => routerData(router).levels.map((l) => l.ui);

// levels as levels of router: those it has. undefined, which is every level, when none or all are left. A router whose
// levels are not known keeps the list.
export function fitLevels(router, levels) {
  const all = routerKnown(router) ? uisOf(router) : [];
  return all.length && levels ? levelsPatch(all, levels) : levels;
}

// Whether router has none of these levels. Then fitLevels leaves the cell with every level, and the editor says so.
export const noneFit = (router, levels) => routerKnown(router) && !!levels?.length && !uisOf(router).some((l) => levels.includes(l));
export const allLevelsNote = (n) =>
  n ? `${plural(n, 'cell')} now ${n === 1 ? 'uses' : 'use'} all levels: the router has none of the levels that you chose.` : '';

// opts: {ed, onPatch(levels | undefined)}. draw(stored, router) shows the levels of router, the first one when blank. It
// repaints only when what is shown changed.
export function createLevelBoxes({ ed, onPatch }) {
  const grid = el('div', 'sode__levels');
  grid.setAttribute('role', 'group');
  grid.setAttribute('aria-label', 'Pick levels');
  const allBtn = el('button', 'bl-btn bl-btn--sm sode__all', el('span', null, 'Select'), el('span', null, 'All'));
  allBtn.type = 'button';
  const node = el('div', 'sode__picker', grid, allBtn);
  let shown = '';
  let stored;
  let at = '';
  const nums = () => uisOf(at);
  allBtn.addEventListener('click', () => onPatch(levelsPatch(nums(), nums())));
  return {
    node,
    reset: () => (shown = ''),
    draw(now, router = '') {
      stored = now;
      at = router;
      bigScroll(grid, 'x', 'little'); // waits until the picker is in the page
      const all = nums();
      const on = levelsShown(all, stored);
      const key = `${all.join(',')}|${routerData(at)
        .levels.map((l) => l.label)
        .join(',')}|${on.join(',')}|${ed.readOnly()}`;
      if (key === shown) return;
      shown = key;
      const odd = all.length % 2;
      grid.classList.toggle('sode__levels--odd', !!odd); // a first level of 0 or V stands alone on the left, as on the main page
      grid.style.setProperty('--sode-bar-cols', Math.floor(all.length / 2) + odd);
      const picks = levelPicks(routerData(at).levels, (ui) => onPatch(levelsToggle(all, stored, ui, !on.includes(ui))));
      for (const b of picks) {
        b.tabIndex = 0; // levelPicks leaves them out of the tab order for the main page's keyboard mode
        const ui = +b.dataset.ui;
        b.setAttribute('aria-pressed', String(on.includes(ui)));
        b.disabled = ed.readOnly() || levelLocked(all, stored, ui);
      }
      grid.replaceChildren(...picks);
      allBtn.disabled = ed.readOnly() || on.length === all.length;
    },
  };
}
