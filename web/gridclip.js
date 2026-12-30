// The editor's clipboard block: what Cmd or Ctrl+C writes and Cmd or Ctrl+V reads. Pure (test/gridclip.test.mjs);
// editorclip.js moves the text in and out of the system clipboard.
//
// A block is { sode: CLIP_MARK, version, panel, rows, cols, cells }. It holds the copied rectangle's size and its
// cells as stored (gridmodel.js), with r and c counted from the rectangle's top left. panel is the panel copied from ('' when
// unsaved), since an uploaded image belongs to that panel's artwork store.
import { rectOf, selCells, plural, noRouter, ROWS_MAX, COLS_MAX } from './gridmodel.js';
import { KINDS, PRESET_SCOPES } from './panelrules.js';
import { artOf, ART_B_CHOICES, LABEL_POS } from './panellook.js';
import { SHOW_PARTS } from './pagecells.js';
import { FONT_MIN, FONT_MAX } from './sidebarrules.js';
import { CELL_TONES } from './cellcolor.js';
import { isHex } from './hexcolor.js';

export const CLIP_MARK = 'sode-panel-cells';
export const CLIP_VERSION = 1;
// Far past any real block (24 by 24 cells), so a stray paste of a huge text is refused before parsing.
const TEXT_MAX = 1_000_000;

const posInt = (v) => Number.isInteger(v) && v >= 1;
export const overlap = (a, b) => !(a.r + a.rs - 1 < b.r || b.r + b.rs - 1 < a.r || a.c + a.cs - 1 < b.c || b.c + b.cs - 1 < a.c);
// The editor modules import plural from here.
export { plural };

// A clipboard is text anyone can write, so each field gets the checks of the Cell tab and the server. Keep in step with
// CAPTION_MAX (editorcell.js), pageIDRe (internal/app/panelpagelist.go) and dstNumberMax (internal/app/panelfixed.go).
const CAPTION_MAX = 40;
const NUMBER_MAX = 0xffff;
const LEVEL_MAX = 256;
const NAME_MAX = 200;
const PAGE_ID = /^[A-Za-z0-9_-]{1,16}$/;
// A router UID or a preset id. The server makes 16 hex digits (config.RandomHexID); a config file can hold other ids.
const REF_ID = /^[A-Za-z0-9_-]{0,64}$/;
const refId = (v) => typeof v === 'string' && REF_ID.test(v);
const str = (max) => (v) => typeof v === 'string' && v.length <= max;
// Keep in step with mcpCellKeys in internal/app/mcppanels.go (TestCellKeysMatchTheClipboard).
const CELL_FIELDS = {
  r: posInt,
  c: posInt,
  rs: posInt,
  cs: posInt,
  kind: (v) => KINDS.includes(v),
  router: refId,
  n: (v) => Number.isInteger(v) && v >= 0 && v <= NUMBER_MAX,
  levels: (v) => Array.isArray(v) && v.length <= LEVEL_MAX && v.every((l) => Number.isInteger(l) && l >= 1 && l <= LEVEL_MAX),
  caption: str(CAPTION_MAX),
  scope: (v) => PRESET_SCOPES.includes(v),
  name: str(NAME_MAX),
  id: refId,
  page: (v) => v === '' || (typeof v === 'string' && PAGE_ID.test(v)),
  show: (v, kind) => Array.isArray(v) && v.every((x, i) => SHOW_PARTS[kind]?.includes(x) && v.indexOf(x) === i),
  art: (v) => !!artOf({ art: v }),
  artB: (v) => ART_B_CHOICES.includes(v),
  hideText: (v) => typeof v === 'boolean',
  labelPos: (v) => LABEL_POS.includes(v),
  showId: (v) => typeof v === 'boolean',
  fontSize: (v) => Number.isInteger(v) && v >= FONT_MIN && v <= FONT_MAX,
  color: isHex,
  tone: (v) => CELL_TONES.includes(v),
};

// A copy of the cell with only known fields, or null when any known field has the wrong shape.
function cleanCell(c) {
  if (!c || typeof c !== 'object' || Array.isArray(c)) return null;
  const out = {};
  for (const [k, ok] of Object.entries(CELL_FIELDS)) {
    if (!(k in c) || c[k] === undefined) continue;
    if (!ok(c[k], c.kind)) return null;
    out[k] = c[k];
  }
  return out;
}

// null when nothing is selected or the selection holds no cell.
export function copyBlock(g, panel) {
  const q = rectOf(g);
  const cells = selCells(g);
  if (!q || !cells.length) return null;
  return {
    sode: CLIP_MARK,
    version: CLIP_VERSION,
    panel: panel || '',
    rows: q.r2 - q.r1 + 1,
    cols: q.c2 - q.c1 + 1,
    cells: cells.map((c) => ({ ...structuredClone(c), r: c.r - q.r1 + 1, c: c.c - q.c1 + 1 })),
  };
}

export const blockText = (block) => JSON.stringify(block);

// The block in text, or null for anything else. One bad cell refuses the whole block, so a paste is all or nothing.
export function readBlock(text) {
  if (typeof text !== 'string' || !text || text.length > TEXT_MAX) return null;
  let b;
  try {
    b = JSON.parse(text);
  } catch {
    return null;
  }
  if (!b || typeof b !== 'object' || Array.isArray(b) || b.sode !== CLIP_MARK || b.version !== CLIP_VERSION) return null;
  if (typeof b.panel !== 'string' || !posInt(b.rows) || !posInt(b.cols) || b.rows > ROWS_MAX || b.cols > COLS_MAX) return null;
  if (!Array.isArray(b.cells) || !b.cells.length || b.cells.length > b.rows * b.cols) return null;
  const seen = [];
  for (const raw of b.cells) {
    const c = cleanCell(raw);
    if (!c || !c.kind || ![c.r, c.c, c.rs, c.cs].every(posInt) || c.r + c.rs - 1 > b.rows || c.c + c.cs - 1 > b.cols) return null;
    if (seen.some((x) => overlap(x, c))) return null;
    seen.push(c);
  }
  return { sode: b.sode, version: b.version, panel: b.panel, rows: b.rows, cols: b.cols, cells: seen };
}

// Where a paste lands and what it places, before anything changes. at is the selection's top left.
// Across panels an uploaded image is dropped, and so is the target of a Go to Page cell or a pip. Each belongs to the panel copied from (ADR 0007). An unsaved panel has no images, and its Pages count as the same panel.
// fixed: Destination cells are skipped. many: Sode has two or more routers, so the note counts the cells that need one before a save. fits false: a placed cell runs past the edge (outside counts them), and the grid must not change.
export function pastePlan(g, block, { panel = '', fixed = false, many = false } = {}) {
  const q = rectOf(g);
  if (!q) return null;
  const at = { r: q.r1, c: q.c1 };
  const samePanel = block.panel === panel;
  let lostArt = 0;
  let lostTargets = 0;
  let lostPips = 0;
  let skippedDests = 0;
  const placed = [];
  for (const cell of block.cells) {
    if (fixed && cell.kind === 'destination') {
      skippedDests++;
      continue;
    }
    const c = { ...structuredClone(cell), r: cell.r + at.r - 1, c: cell.c + at.c - 1 };
    const a = artOf(c);
    if ((!samePanel || !panel) && a?.id && !a.lib) {
      delete c.art;
      lostArt++;
    }
    if (!samePanel && c.page) {
      if (c.kind === 'goToPage') lostTargets++;
      if (c.kind === 'destination') lostPips++;
      delete c.page;
    }
    placed.push(c);
  }
  const outside = placed.filter((c) => c.r + c.rs - 1 > g.rows || c.c + c.cs - 1 > g.cols).length;
  return { at, rows: block.rows, cols: block.cols, placed, fits: outside === 0, outside, lostArt, lostTargets, lostPips, skippedDests, many };
}

// One paste as one new grid, so an undo step can wrap it. placed holds absolute cells inside the grid. A cell
// already there that shares a square with one of them goes whole, and the rest stay. So a blank square in the
// block leaves the grid's square as it was. The selection becomes the area the placed cells cover.
export function applyPaste(g, placed) {
  if (!placed.length) return g;
  const cells = [...g.cells.filter((x) => !placed.some((p) => overlap(x, p))), ...placed];
  const r1 = Math.min(...placed.map((p) => p.r));
  const c1 = Math.min(...placed.map((p) => p.c));
  const r2 = Math.max(...placed.map((p) => p.r + p.rs - 1));
  const c2 = Math.max(...placed.map((p) => p.c + p.cs - 1));
  return { ...g, cells, sel: { anchor: { r: r1, c: c1 }, head: { r: r2, c: c2 } } };
}

// The status line for a plan, applied or not.
export function pasteNote(plan) {
  if (!plan.fits) return `Nothing pasted: ${plural(plan.outside, 'cell')} past the grid edge.`;
  const parts = [plan.placed.length ? `Pasted ${plural(plan.placed.length, 'cell')}.` : 'Nothing pasted.'];
  if (plan.lostArt)
    parts.push(
      `${plural(plan.lostArt, 'cell')} lost ${plan.lostArt === 1 ? 'its' : 'their'} uploaded image, since images stay with the panel they were added to.`,
    );
  if (plan.lostTargets) parts.push(`${plural(plan.lostTargets, 'Go to Page cell')} unassigned (the Page is on another panel).`);
  if (plan.lostPips) parts.push(`${plural(plan.lostPips, 'Destination cell')} lost Opens Page (the Page is on another panel).`);
  if (plan.skippedDests) parts.push(`Skipped ${plural(plan.skippedDests, 'Destination cell')}: Fixed destination is on.`);
  const bare = plan.many ? plan.placed.filter(noRouter).length : 0;
  if (bare) parts.push(`${plural(bare, 'cell')} ${bare === 1 ? 'has' : 'have'} no router. Choose the item again before you save.`);
  return parts.join(' ');
}
