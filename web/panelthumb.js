// A panel's picture on /panels and /panels/public: a small drawing of Page 1 or of the Grid (panels.css .sode-ov__thumb).
import { el } from './core.js';
import { thumbCells, thumbBlanks, gridThumb } from './panelsrules.js';
import { isGridPanel } from './gridpaneledges.js';
import { shapeFactor } from './cellshape.js';

export function thumb(p, small) {
  const box = el('div', `sode-ov__thumb${small ? ' sode-ov__thumb--sm' : ''}`);
  box.setAttribute('aria-hidden', 'true');
  const grid = isGridPanel(p);
  const g = grid ? gridThumb(p, small ? 'medium' : 'large') : null;
  const { rows, cols } = g || p;
  box.style.gridTemplate = `repeat(${rows}, minmax(0, 1fr)) / repeat(${cols}, minmax(0, 1fr))`;
  const wide = cols * shapeFactor(p);
  box.style.aspectRatio = `${wide} / ${rows}`;
  // A list picture is never higher than --sode-ov-thumb-h, so every row has one height.
  if (small && !grid) box.style.width = `min(var(--sode-ov-thumb-w, 6rem), var(--sode-ov-thumb-h) * ${wide} / ${rows})`;
  if (grid) {
    box.classList.add('sode-ov__thumb--grid');
    box.dataset.size = g.size;
  }
  const square = ({ r, c }, name) => {
    const i = el('i', name);
    i.style.gridArea = `${r} / ${c}`;
    box.append(i);
  };
  if (grid) {
    for (let r = 1; r <= rows; r++) for (let c = r === 1 ? 2 : 1; c <= cols; c++) square({ r, c }, 'sode-ov__field');
  } else for (const b of thumbBlanks(p)) square(b, 'sode-ov__blank');
  for (const c of g ? g.cells : thumbCells(p)) {
    const i = el('i', `sode-ov__k-${c.kind}`);
    i.style.gridArea = `${c.r} / ${c.c} / span ${c.rs} / span ${c.cs}`;
    box.append(i);
  }
  return box;
}
