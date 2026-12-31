// The smart menu's own parts for a Buttons panel (editormenu.js draws them): its row of actions, and the cell type.
import { selCells, setKind, canMerge, merge, canUnmerge, unmerge } from './gridmodel.js';
import { kindChoices } from './editorrules.js';

const NO_CELL = 'the selected squares hold no cell.';

// commands are the page's own, which the keys run too. Paste stays on, since the page cannot know what the clipboard has.
export function menuActs(grid, commands, setGrid) {
  const g = grid();
  const why = selCells(g).length ? '' : NO_CELL;
  return [
    // One action that toggles, so Ctrl+M merges a group and unmerges a merged square.
    canUnmerge(g)
      ? { id: 'merge', chord: 'm', label: 'Unmerge', icon: 'split', run: () => setGrid(unmerge(grid()), { what: 'unmerge' }) }
      : {
          id: 'merge',
          chord: 'm',
          label: 'Merge',
          icon: 'combine',
          why: canMerge(g) ? '' : 'select two or more squares.',
          run: () => setGrid(merge(grid()), { what: 'merge' }),
        },
    { id: 'cut', keys: 'mod+x', label: 'Cut', icon: 'scissors', why, run: () => commands.cut() },
    { id: 'copy', keys: 'mod+c', label: 'Copy', icon: 'copy', why, run: () => commands.copy() },
    { id: 'paste', keys: 'mod+v', label: 'Paste', icon: 'clipboard-paste', run: () => commands.pasteAsk() },
    { id: 'delete', keys: 'delete', label: 'Delete', icon: 'trash-2', why, run: () => commands.delete() },
  ];
}

// grid() is the editor's grid, read again when an item runs. on is kindChoices' { fixed, multiview }. sections are
// addMenuSection's (grid) => items.
export function menuItems(grid, on, sections, setGrid) {
  const g = grid();
  const cells = selCells(g);
  const items = [
    {
      label: 'Type',
      sub: kindChoices(on).map(({ kind, label, disabled, hint }) => ({
        label,
        disabled,
        hint,
        current: kind === '' ? !cells.length : cells.length > 0 && cells.every((c) => c.kind === kind),
        run: () => setGrid(setKind(grid(), kind), { what: 'type change' }),
      })),
    },
  ];
  for (const section of sections) items.push(...section(g));
  return items;
}
