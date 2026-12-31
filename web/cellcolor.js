// A display cell's own color (editor Cell tab > Color; docs/panels-design.md, Cell color). Only the display kinds
// (SHOW_KINDS), which a press does not act on, take one. The panel page and the editor square put it on the node, and
// sodecolors.css draws it, so the editor shows what the panel will. No Role color applies to these kinds, so a cell's
// own color always wins.
import { SHOW_KINDS } from './panelrules.js';
import { isHeading } from './pagecells.js';
import { inkOn } from './rolecolorrules.js';
import { isHex } from './hexcolor.js';

// Keep in step with checkCellColors in internal/app/panelpagelist.go.
export const CELL_TONES = ['muted', 'solid'];

// { c, tone, ink } or null for the kit look. A Heading has no color: words make the groups. A solid fill is the same in both themes, so its ink is worked out here
// (the role colors' ink). A muted fill mixes into the theme's control fill, so sodecolors.css works out its ink.
export function cellColorOf(cell) {
  if (!SHOW_KINDS.includes(cell?.kind) || isHeading(cell) || !isHex(cell.color)) return null;
  const c = cell.color.toLowerCase();
  const tone = cell.tone === 'solid' ? 'solid' : 'muted';
  return { c, tone, ink: tone === 'solid' ? inkOn(c) : null };
}

// The cell fields for the Cell tab's choice. Muted is the default, so it is not stored; no color takes the tone with it.
export function colorPatch({ color = '', tone = 'muted' }) {
  const c = isHex(color) ? color.toLowerCase() : undefined;
  return { color: c, tone: c && tone === 'solid' ? 'solid' : undefined };
}

// Puts the cell's color on a freshly built node (panelview.js buildGrid, editorview.js paint).
export function paintCellColor(node, cell) {
  const v = cellColorOf(cell);
  if (!v) return;
  node.dataset.tone = v.tone;
  node.style.setProperty('--sode-cell-c', v.c);
  if (v.ink) node.style.setProperty('--sode-cell-ink', v.ink);
}
