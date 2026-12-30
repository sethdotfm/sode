// A panel's picture on /panels and /panels/public: a small drawing of Page 1 or of the Grid (panels.css .sode-ov__thumb).
import { el } from './core.js';
import { thumbCells, gridThumb } from './panelsrules.js';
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
  for (let r = 1; r <= rows; r++) {
    for (let c = 1; c <= cols; c++) {
      if (grid && r === 1 && c === 1) continue;
      const i = el('i');
      i.style.gridArea = `${r} / ${c}`;
      box.append(i);
    }
  }
  for (const c of g ? g.cells : thumbCells(p)) {
    const i = el('i', `sode-ov__k-${c.kind}`);
    i.style.gridArea = `${c.r} / ${c.c} / span ${c.rs} / span ${c.cs}`;
    box.append(i);
  }
  // A Grid panel's counts are tiles in its two bars. A Buttons panel's size is the caption under the large picture only.
  for (const t of g ? g.tiles : []) {
    const i = el('i', `sode-ov__k-${t.kind} sode-ov__tile sode-ov__tile--${t.kind}${t.half ? ' sode-ov__tile--half' : ''}`, t.label);
    i.style.gridArea = `${t.r} / ${t.c} / span ${t.rs} / span ${t.cs}`;
    box.append(i);
  }
  return box;
}
