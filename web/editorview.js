// Draws the editor's grid from the grid model and turns pointer and arrow keys into select calls. Holds no
// grid state: paint is called after every change. Squares that a merged cell covers are not drawn.
import { el, icon, setTip } from './core.js';
import { cellAt, rectOf, isUnassigned } from './gridmodel.js';
import { kindLabel } from './editorrules.js';
import { artNode, paintLabel, HEADING_CLASS } from './panelview.js';
import { cellScale, withDefault } from './panellook.js';
import { goToState, navText } from './panelnav.js';
import { isPip } from './multiviewrules.js';
import { defaultsOn } from './panelpages.js';
import { opensNoPage } from './multiviewwarnings.js';
import { shapeFactor } from './cellshape.js';
import { PAGE_KINDS, pageCellText, isHeading } from './pagecells.js';
import { CATEGORY_ICON, findIcon } from './findrules.js';
import { paintCellColor } from './cellcolor.js';
import { fitNames } from './namefit.js';

// A cell's text in the editor: the caption, else the router name, else what is still to be chosen. pages is the
// panel's Page list, for a Go to Page cell's target; page is the id of the Page the cell sits on.
function cellText(cell, names, pages = [], page = '') {
  if (isHeading(cell)) {
    const t = pageCellText(cell, { pages, page });
    return [t.heading || 'Add heading text', ...t.lines].join('\n');
  }
  if (cell.caption) return cell.caption;
  // One part on each line, as the panel page shows them (panels.css keeps the line breaks).
  if (PAGE_KINDS.includes(cell.kind)) return pageCellText(cell, { pages, page }).lines.join('\n') || kindLabel(cell.kind);
  if (cell.kind === 'goToPage') {
    const s = goToState(pages, cell);
    return s === 'unassigned' ? 'Choose a Page' : s === 'missing' ? 'Page deleted' : navText(cell, pages);
  }
  if (['nextPage', 'previousPage', 'backToMultiview'].includes(cell.kind)) return kindLabel(cell.kind);
  if (['take', 'clear', 'undo', 'panelName', 'instanceName'].includes(cell.kind)) return kindLabel(cell.kind);
  if (cell.kind === 'current') return 'Currently';
  if (cell.kind === 'preset') return cell.name || 'Choose a preset';
  if (!Number.isInteger(cell.n)) return `Choose a ${kindLabel(cell.kind).toLowerCase()}`;
  return names.of(cell);
}

// host is the grid element. on.select(r, c, extend) and on.key(event) go to the page. Pointer handling is
// delegated, so a repaint during a drag does not end it.
// A square is the kit part its cell will be on the panel page (panelview.js), so the editor draws the panel as it shows.
const SQ_CLASS = {
  source: 'bl-btn bl-xpt bl-xpt--source',
  destination: 'bl-btn bl-xpt bl-xpt--dest',
  take: 'bl-btn bl-btn--commit',
};
const squareClass = (cell) => {
  if (!cell) return 'bl-btn bl-btn--outline';
  return isHeading(cell) ? `bl-btn bl-btn--ghost ${HEADING_CLASS}` : SQ_CLASS[cell.kind] || 'bl-btn';
};

export function createEditorGrid(host, on) {
  host.tabIndex = 0;
  host.setAttribute('role', 'grid');
  host.setAttribute('aria-multiselectable', 'true');
  let dragging = false;
  let last = '';
  let anchor = null; // the square that the selection started on

  const squareAt = (x, y) => {
    const n = document.elementFromPoint(x, y)?.closest('[data-r]');
    return n && host.contains(n) ? { r: Number(n.dataset.r), c: Number(n.dataset.c) } : null;
  };
  host.addEventListener('pointerdown', (e) => {
    if (e.button !== 0) return;
    const q = squareAt(e.clientX, e.clientY);
    if (!q) return;
    dragging = true;
    document.body.dataset.edDrag = '1'; // the menu sits over neighbouring squares and would swallow the drag
    last = `${q.r},${q.c}`;
    on.select(q.r, q.c, e.shiftKey);
  });
  host.addEventListener('pointermove', (e) => {
    if (!dragging) return;
    const q = squareAt(e.clientX, e.clientY);
    if (!q || `${q.r},${q.c}` === last) return;
    last = `${q.r},${q.c}`;
    on.select(q.r, q.c, true);
  });
  const stop = () => {
    dragging = false;
    delete document.body.dataset.edDrag;
  };
  document.addEventListener('pointerup', stop);
  document.addEventListener('pointercancel', stop);
  host.addEventListener('keydown', (e) => on.key(e));

  return {
    // art is createArt's answer for the panel, for cells with uploaded artwork; defaults is Default artwork by item.
    // panel has the fields and pages that multiviewrules.js reads. A Go to Page cell or a pip whose Page was deleted is
    // dashed like an unassigned one. page is the id of the Page drawn, for Page Name and Info cells.
    paint(g, names, { readOnly = false, art: artSource = null, defaults = null, panel = null, page = '' } = {}) {
      const pages = panel?.pages || [];
      const shownDefaults = defaultsOn(
        pages.find((p) => p.id === page),
        defaults,
      );
      const lost = (cell) => (cell.kind === 'goToPage' || isPip(panel, cell)) && goToState(pages, cell) === 'missing';
      host.replaceChildren();
      host.style.gridTemplate = `repeat(${g.rows}, minmax(0, 1fr)) / repeat(${g.cols}, minmax(0, 1fr))`;
      const shape = shapeFactor(panel);
      host.toggleAttribute('data-cell-shape', shape !== 1);
      host.style.aspectRatio = `${g.cols * shape} / ${g.rows}`;
      // On .sode-ed__fit too, which keeps the grid's room in one column (panels.css).
      for (const n of [host, host.parentElement]) {
        n.style.setProperty('--sode-cols', g.cols);
        n.style.setProperty('--sode-rows', g.rows);
        n.style.setProperty('--sode-shape', shape);
      }
      host.dataset.readonly = readOnly ? '1' : '';
      const q = rectOf(g);
      anchor = null;
      const inSel = (r, c, rs = 1, cs = 1) => !!q && !(r + rs - 1 < q.r1 || r > q.r2 || c + cs - 1 < q.c1 || c > q.c2);
      for (let r = 1; r <= g.rows; r++) {
        for (let c = 1; c <= g.cols; c++) {
          const cell = cellAt(g, r, c);
          if (cell && (cell.r !== r || cell.c !== c)) continue;
          const rs = cell?.rs || 1;
          const cs = cell?.cs || 1;
          // An empty square is the kit's outline button: its edge shows where a cell can go.
          const b = el('div', `sode-ed__sq ${squareClass(cell)}`);
          b.dataset.r = String(r);
          b.dataset.c = String(c);
          b.style.gridArea = `${r} / ${c} / span ${rs} / span ${cs}`;
          b.setAttribute('role', 'gridcell');
          // The selection is what the next edit acts on, so it has the accent (llms.txt: one accent), not the latch.
          const sel = inSel(r, c, rs, cs);
          b.setAttribute('aria-selected', String(sel));
          if (sel) b.classList.add('is-sel');
          const a = g.sel?.anchor;
          if (a && a.r >= r && a.r < r + rs && a.c >= c && a.c < c + cs) anchor = b;
          if (cell) {
            b.classList.add('has-cell', `sode-ed__sq--${cell.kind}`);
            const noPage = readOnly ? '' : opensNoPage(panel, page, cell);
            if (isUnassigned(cell) || lost(cell)) b.classList.add('is-unassigned', 'bl-state-standby');
            if (rs * cs > 1) b.classList.add('is-merged');
            // A pip never shows its destination's Default artwork, and Hide text never hides its name (pipface.js).
            const pip = isPip(panel, cell);
            const drawn = pip ? cell : withDefault(cell, shownDefaults);
            const art = artNode(drawn, artSource);
            if (art) b.append(art);
            if (cell.fontSize) b.style.setProperty('--cell-fs', cellScale(cell));
            paintCellColor(b, cell);
            const id = names.id(cell);
            if (!pip) paintLabel(b, drawn, !!id);
            // The mark of a cell that opens no Page takes the place of the kind's icon, so it covers no words.
            const kind = icon(noPage ? 'file-question' : isHeading(cell) ? findIcon('heading') : CATEGORY_ICON[cell.kind] || 'square-dashed');
            kind.classList.add('sode-ed__kind');
            if (noPage) kind.classList.add('sode-ed__nopage');
            if (id) kind.classList.add('sode-ed__idicon');
            b.append(id ? el('span', 'bl-num sode-ed__id', kind, id) : kind, el('span', 'bl-clamp-3 sode-ed__text', cellText(cell, names, pages, page)));
            if (noPage) {
              const words = `${noPage} Choose Opens Page in its menu.`;
              // A selection has the smart menu beside it, and a tip there would cover its items.
              if (!g.sel) setTip(b, words);
              b.append(el('span', 'bl-sr-only', words));
            }
          }
          b._fresh = !!cell;
          host.append(b);
        }
      }
      const squares = [...host.querySelectorAll('.has-cell')];
      fitNames(host, squares, () => true);
      // A selection has the smart menu beside it, and a tip there would cover its items.
      if (g.sel) for (const b of squares) if (b._cutTip) b.removeAttribute('data-sode-tip');
    },
    // The selection's box on screen, for the smart menu to sit beside, with the box of the square it started on.
    selectionBox() {
      const sel = [...host.querySelectorAll('.is-sel')];
      if (!sel.length) return null;
      const rects = sel.map((n) => n.getBoundingClientRect());
      return {
        left: Math.min(...rects.map((x) => x.left)),
        top: Math.min(...rects.map((x) => x.top)),
        right: Math.max(...rects.map((x) => x.right)),
        bottom: Math.max(...rects.map((x) => x.bottom)),
        anchor: anchor?.getBoundingClientRect() ?? null,
      };
    },
  };
}
