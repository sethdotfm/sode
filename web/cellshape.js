// Cell shape: the shape of one grid square of a Buttons panel. Pure. Every picture of a grid asks here.
// panelnav.js and panelrules.js must not import it (a cycle through multiviewrules.js).
import { multiviewOn } from './multiviewrules.js';
import { isGridPanel } from './gridpaneledges.js';

// Stored value and label. Keep in step with cellShapes in internal/app/panelstore.go.
export const CELL_SHAPES = [
  ['16:9', '16:9'],
  ['4:3', '4:3'],
  ['square', 'Square'],
];
// Keep in step with newCellShape there.
export const NEW_SHAPE = '16:9';

const FACTOR = new Map([
  ['16:9', 16 / 9],
  ['4:3', 4 / 3],
  ['square', 1],
]);

// A panel saved before this setting has no value and keeps its square cells, so an update never reshapes it.
export function cellShapeOf(panel) {
  if (isGridPanel(panel)) return 'square';
  const stored = panel?.settings?.cellShape;
  if (FACTOR.has(stored)) return stored;
  return multiviewOn(panel) ? '16:9' : 'square';
}

// Width over height.
export const shapeFactor = (panel) => FACTOR.get(cellShapeOf(panel));
