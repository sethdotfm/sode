// The round outer corners of a block of level swatches on the main page (owner, 2026-12-30). The block wraps in a
// narrow window, so the squares at its outside depend on the columns that fit. A square has data-corner for its
// outer corners, and sodeparts.css rounds those.

// The outer corners of n squares in rows of cols, one text for each: "tl bl", or '' for none. tall: the first square is
// two rows high.
export function outerCorners(n, cols, tall) {
  const cells = [];
  const at = new Map();
  for (let i = 0, slot = 0; i < n; i++, slot++) {
    if (tall && slot === cols) slot++; // under the tall square
    const [r, c] = [Math.floor(slot / cols), slot % cols];
    const end = tall && !i ? r + 1 : r;
    cells.push({ r, c, end });
    for (let k = r; k <= end; k++) at.set(`${k},${c}`, i);
  }
  const free = (r, c) => !at.has(`${r},${c}`);
  return cells.map(({ r, c, end }) =>
    [
      free(r - 1, c) && free(r, c - 1) && 'tl',
      free(r - 1, c) && free(r, c + 1) && 'tr',
      free(end + 1, c) && free(end, c - 1) && 'bl',
      free(end + 1, c) && free(end, c + 1) && 'br',
    ]
      .filter(Boolean)
      .join(' '),
  );
}

// The columns that show now. A block that does not show has no grid, so it counts as not wrapped.
function shapeOf(block) {
  const n = block.children.length;
  const style = getComputedStyle(block);
  const cols = block.getClientRects().length ? style.gridTemplateColumns.split(' ').length : 0;
  if (!cols) return outerCorners(n, Math.ceil(n / 2), n % 2 === 1);
  return outerCorners(n, cols, n > 1 && getComputedStyle(block.firstElementChild).gridRowStart === 'span 2');
}
function paint(blocks) {
  // Every read is before the first write, so the browser lays the page out one time.
  const shapes = blocks.map(shapeOf);
  blocks.forEach((b, k) =>
    [...b.children].forEach((n, i) => {
      const c = shapes[k][i];
      if ((n.dataset.corner ?? '') === c) return;
      if (c) n.dataset.corner = c;
      else delete n.dataset.corner;
    }),
  );
}
const paintIn = (host) => paint(host.querySelector(':scope > .sode__lpick') ? [host] : [...host.querySelectorAll('.sode__bar:not(.sode__bar--all)')]);
const seen = new WeakSet();
let sizes = null;

// Rounds the block in host (the level picks), or each level strip in it, now and when the size of host changes. Call it
// again when the squares are new.
export function roundLevels(host) {
  paintIn(host);
  if (seen.has(host) || typeof ResizeObserver === 'undefined') return;
  seen.add(host);
  sizes ??= new ResizeObserver((all) => all.forEach((e) => paintIn(e.target)));
  sizes.observe(host);
}
