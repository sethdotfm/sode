// A Public panel page whose key could not be renewed (docs/panels-design.md). The page waits on its keyless stream for a public line (panelrun.js).
import { icon } from './core.js';
import { PUBLIC_STOPPED } from './panelkeyrules.js';

export function showStopped(ui) {
  ui.main.classList.add('sode-panels--stopped');
  for (const n of [ui.grid, ui.levels]) {
    if (!n) continue;
    n.inert = true;
    n.classList.add('bl-state-standby');
  }
  ui.note.setAttribute('role', 'status');
  ui.note.dataset.stopped = '';
  ui.note.replaceChildren(icon('circle-pause'), ` ${PUBLIC_STOPPED}`);
  ui.note.hidden = false;
}
