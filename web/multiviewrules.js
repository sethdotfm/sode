// Multiview (ADR 0017): whether it is active, which cells are pips, what a Page is for and where Back to Multiview goes.
// Pure. Every module asks here, and none of this is stored. panelnav.js and panelrules.js must not import it (a cycle).
import { fixedDestsOf } from './panelrules.js';
import { pagesOf } from './panelpages.js';
import { goToState } from './panelnav.js';
import { isGridPanel } from './gridpaneledges.js';

// Fixed destination wins when a panel has both, since a Push can store both.
export const multiviewOn = (panel) => panel?.settings?.multiview === true && !isGridPanel(panel) && !fixedDestsOf(panel).length;

const targeted = (cell) => cell.kind === 'destination' && typeof cell.page === 'string' && cell.page !== '';

// A pip whose Page was deleted or disabled is still a pip, so the panel page can grey it.
export const isPip = (panel, cell) => multiviewOn(panel) && targeted(cell);

// The Page that a press on the pip opens, or null: no pip, or its Page is deleted or disabled.
export function pipTarget(panel, cell) {
  if (!isPip(panel, cell)) return null;
  return ['ok', 'empty'].includes(goToState(pagesOf(panel), cell)) ? cell.page : null;
}

const holdsPip = (page) => (page.cells || []).some(targeted);

export function pageRole(panel, id) {
  if (!multiviewOn(panel)) return { multiview: false, source: false };
  const pages = pagesOf(panel);
  const page = pages.find((p) => p.id === id);
  return { multiview: !!page && holdsPip(page), source: !!page && pages.some((p) => (p.cells || []).some((c) => targeted(c) && c.page === id)) };
}

// current is the Page shown, and from is the Multiview Page of the last pip press ('' for none). Never current: on a
// chain of Multiview Pages, a second Back would otherwise go nowhere. null when there is no other Page to return to.
export function backTarget(panel, current, from) {
  if (!multiviewOn(panel)) return null;
  const open = pagesOf(panel).filter((p) => p.enabled !== false && p.id !== current);
  const first = pageRole(panel, current).multiview ? null : open[0];
  return (open.find((p) => p.id === from) || open.find(holdsPip) || first)?.id ?? null;
}
