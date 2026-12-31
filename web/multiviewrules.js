// Multiview (ADR 0017): whether it is active, which cells are pips, what a Page is for and where Back to Multiview goes.
// Pure. Every module asks here, and none of this is stored. panelnav.js and panelrules.js must not import it (a cycle).
import { fixedDestsOf } from './panelrules.js';
import { pagesOf } from './panelpages.js';
import { goToState, landingPage } from './panelnav.js';
import { isGridPanel } from './gridpaneledges.js';

// Fixed destination wins when a panel has both, since a Push can store both.
export const multiviewOn = (panel) => panel?.settings?.multiview === true && !isGridPanel(panel) && !fixedDestsOf(panel).length;

// An unset mode is Take mode, so its Pages need a Take cell.
export const inTakeMode = (panel) => panel?.settings?.mode !== 'instant';

const targeted = (cell) => cell.kind === 'destination' && typeof cell.page === 'string' && cell.page !== '';

// A pip whose Page was deleted or disabled is still a pip, so the panel page can grey it.
export const isPip = (panel, cell) => multiviewOn(panel) && targeted(cell);

// The first pip of a destination, on any Page.
export const pipOf = (panel, dst) =>
  pagesOf(panel)
    .flatMap((p) => p.cells || [])
    .find((c) => c.n === dst && isPip(panel, c));

// The Page that a press on the pip opens, or null: no pip, or its Page is deleted or disabled.
export function pipTarget(panel, cell) {
  if (!isPip(panel, cell)) return null;
  return ['ok', 'empty'].includes(goToState(pagesOf(panel), cell)) ? cell.page : null;
}

export const holdsPip = (page) => (page.cells || []).some(targeted);

export function pageRole(panel, id) {
  if (!multiviewOn(panel)) return { multiview: false, source: false };
  const pages = pagesOf(panel);
  const page = pages.find((p) => p.id === id);
  return { multiview: !!page && holdsPip(page), source: !!page && pages.some((p) => (p.cells || []).some((c) => targeted(c) && c.page === id)) };
}

// The Page that a press on Back to Multiview opens, or null (greyed). current is the Page shown. trail is the Pages of the
// pip presses that led here, the newest last (panelmodel.js). With none of them left, it is always the same first Page and
// never a way out of that Page, so repeated presses end there.
export function backTarget(panel, current, trail = []) {
  if (!multiviewOn(panel)) return null;
  const open = pagesOf(panel).filter((p) => p.enabled !== false);
  const came = trail.findLast((id) => id !== current && open.some((p) => p.id === id));
  if (came !== undefined) return came;
  const first = open.find(holdsPip) || open[0];
  return first && first.id !== current ? first.id : null;
}

// The Page to open with no pip viewed (a load, or a live update that took the Page or the pip away). want is the kept
// Page and from is the Page of the last pip press ('' for none). A Source Page has no pip to act on then, so a Multiview Page opens in its place.
// Unlike Back, it can answer the kept Page, so a second reload does not move on.
export function openingPage(panel, want, from) {
  const pages = pagesOf(panel);
  const page = landingPage(pages, want);
  if (!pageRole(panel, page).source) return page;
  const open = pages.filter((p) => p.enabled !== false);
  const multiviews = open.filter(holdsPip);
  const to = multiviews.find((p) => p.id === from) || multiviews[0] || open.find((p) => !pageRole(panel, p.id).source);
  return to?.id ?? page;
}
