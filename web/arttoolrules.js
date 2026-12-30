// The Artwork tool in the editor's smart menu, pure: what one choice does to the selected cells. The page side is
// editorarttool.js. Only a cell's own `art`, `artB`, `hideText` and
// `labelPos` change; Default artwork is never written.
import { rectOf, squareOrder, cellAt, setCell } from './gridmodel.js';
import { ART_B_CHOICES, LABEL_POS, defaultFor, labelOf, withDefault } from './panellook.js';
import { plural } from './gridclip.js';

// Icon B runs end at 16 for digits and Z for letters, never wrapping (panellook.js ART_B_CHOICES).
const runEnd = (i) => (i <= ART_B_CHOICES.indexOf('16') ? ART_B_CHOICES.indexOf('16') : ART_B_CHOICES.length - 1);

// The patch one choice gives each target in turn, for the smart menu, the Cell tab and a Grid panel's rows alike.
// choice is { a }, { b } or { clear: true }. a is Icon A, an `art` value. b is Icon B, the glyph the first target
// gets; each next target gets the next glyph. An undefined a or b clears it. The function gives null past the end of an Icon
// B run. null when the choice is no choice or an unknown glyph.
export function artRun(choice) {
  if (!choice) return null;
  if (choice.clear) return () => ({ art: undefined, artB: undefined, hideText: undefined, labelPos: undefined });
  if ('b' in choice) {
    if (choice.b === undefined) return () => ({ artB: undefined });
    let next = ART_B_CHOICES.indexOf(choice.b);
    if (next < 0) return null;
    const end = runEnd(next);
    return () => (next > end ? null : { artB: ART_B_CHOICES[next++] });
  }
  return 'a' in choice ? () => ({ art: choice.a }) : null;
}

export const LABEL_CHOICES = ['hide', ...LABEL_POS];

// One Label choice on a cell. Hide keeps the stored place, so the label comes back to it. A choice of a place shows a
// hidden label, and hideText false is stored only against a default, which could hide it (panellook.js withDefault).
function labelPatch(cell, label, defaults) {
  if (label === 'hide') return { hideText: true };
  return { hideText: defaultFor(cell, defaults) ? false : undefined, labelPos: label };
}

// The Label that every cell with artwork shows, 'mixed' when they differ, '' when no cell has artwork.
export function sharedLabel(cells, defaults) {
  const seen = new Set(cells.map((c) => labelOf(withDefault(c, defaults))).filter(Boolean));
  return seen.size > 1 ? 'mixed' : [...seen][0] || '';
}

// A choice of artRun, or { label } with one of LABEL_CHOICES. order is one of gridmodel's FILL_ORDERS, and defaults is
// Default artwork by item. Slots are { r, c, patch } for each cell in the selection, top left square first. empty counts
// squares with no cell, left counts cells past the last glyph and noArt the cells with no artwork that a Label choice
// skips. null when there is nothing to plan. New artwork on a cell that showed none puts the label below it.
export function artToolPlan(g, choice, order = 'across', defaults = null) {
  const q = rectOf(g);
  const label = choice && 'label' in choice ? choice.label : null;
  const run = label === null ? artRun(choice) : null;
  if (!q || (label === null ? !run : !LABEL_CHOICES.includes(label))) return null;
  const adds = label === null && !choice.clear && !!(choice.a ?? choice.b);
  const slots = [];
  let empty = 0;
  let left = 0;
  let noArt = 0;
  for (const [r, c] of squareOrder(q, order)) {
    const cell = cellAt(g, r, c);
    if (!cell) {
      empty++;
      continue;
    }
    if (cell.r !== r || cell.c !== c) continue; // a merged cell's other squares
    const has = !!labelOf(withDefault(cell, defaults));
    if (label !== null) {
      if (has) slots.push({ r, c, patch: labelPatch(cell, label, defaults) });
      else noArt++;
      continue;
    }
    const patch = run();
    if (!patch) left++;
    else slots.push({ r, c, patch: adds && !has && !cell.labelPos ? { ...patch, labelPos: 'bottom' } : patch });
  }
  return { slots, empty, left, noArt };
}

// What an Icon B run could not reach; unit is 'cell' or 'row'. '' when it reached every target.
export const leftNote = (left, unit) => (left ? `${plural(left, unit)} left without Icon B.` : '');

export function applyArtTool(g, plan) {
  if (!plan) return g;
  return plan.slots.reduce((out, s) => setCell(out, s, s.patch), g);
}
