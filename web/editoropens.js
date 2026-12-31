// The smart menu's Opens Page item (editormenu.js draws it): the Page that the selected Destination cells open, while
// Multiview is active. New Source Page makes one. The Cell tab's picker is editorpagetarget.js.
import { plural, selCells, setCells } from './gridmodel.js';
import { targetChoices } from './panelnav.js';
import { PAGE_MAX } from './panelpages.js';
import { addSourcePage } from './editorpagerules.js';
import { multiviewOn, inTakeMode } from './multiviewrules.js';

const pipsIn = (g) => selCells(g).filter((c) => c.kind === 'destination');

function newSourcePage(ed) {
  const pages = ed.pages();
  const { rows, cols } = ed.grid();
  const at = pipsIn(ed.grid());
  const list = addSourcePage(pages, ed.focus(), at, { rows, cols, take: inTakeMode(ed.fields()) });
  if (list === pages) return;
  ed.replacePages(list, { what: 'New Source Page', rows, cols, show: list.at(-1).id });
  ed.status(`Added Page ${list.length}. ${plural(at.length, 'cell')} ${at.length > 1 ? 'open' : 'opens'} it. Put the sources on it.`);
}

export function opensItems(ed, g) {
  const cells = multiviewOn(ed.fields()) ? pipsIn(g) : [];
  if (!cells.length) return [];
  const pages = ed.pages();
  const full = pages.length >= PAGE_MAX;
  return [
    {
      label: 'Opens Page',
      sub: [
        // First, since a long list of Pages scrolls.
        { label: 'New Source Page', disabled: full, hint: full ? `${PAGE_MAX} Pages at most` : '', run: () => newSourcePage(ed) },
        // A cell that opens its own Page goes nowhere, so that Page is not here. The Cell tab has it.
        ...targetChoices(pages)
          .filter((x) => x.value !== ed.focus())
          .map(({ value, text }) => ({
            label: text,
            current: cells.every((c) => c.page === value),
            run: () =>
              ed.setGrid(
                setCells(ed.grid(), pipsIn(ed.grid()), () => ({ page: value })),
                { what: 'cell edit' },
              ),
          })),
      ],
    },
  ];
}
