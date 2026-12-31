// A panel page's Offline cover, and the wait at open. A page that opened while Sode was down (the service worker's
// copy, sw.js) shows the cover and asks again every 2 s. So it goes live as soon as Sode answers, with no reload.
import { offlineOf } from './panelrules.js';
import { limitFetch, READ_LIMIT_MS } from './fetchlimit.js';
import { setOffline } from './windowstate.js';
import { fixLink, keptOffline } from './manuallink.js';
import { guardAll } from './pressguard.js';
import { closeOpenConfirm } from './keyconfirm.js';
import { focusBox } from './dialogkeys.js';

const WAIT_MS = 2000;
// The cover can come under a finger that taps the cells, so its link does nothing for longer than others.
const COVER_GUARD_MS = 1000;

function paintHelp(ui, o) {
  if (!ui.offlineHelp) return;
  const was = ui.offlineHelp.firstElementChild;
  if (o && !was) {
    ui.offlineHelp.append(fixLink('fixPanelOffline', '', COVER_GUARD_MS));
  } else if (!o) was?.remove();
  ui.offlineHelp.hidden = !o || (o.server && !keptOffline());
}

// What each shown cover holds: { nodes, focus }, the parts it made inert and the control that had the focus.
const under = new WeakMap();

// The cover takes the keys too. The focus waits on its box and goes back to its control after it.
function cover(ui) {
  const box = ui.offline.firstElementChild;
  const at = document.activeElement;
  const held = under.get(ui.offline) || { nodes: [], focus: null };
  under.set(ui.offline, held);
  // Each poll comes here, so a part that came under the cover later is found.
  const nodes = [...ui.main.children].filter((n) => n !== ui.offline && !n.inert);
  const had = nodes.some((n) => n.contains(at));
  for (const n of nodes) n.inert = true;
  held.nodes.push(...nodes);
  if (!had) return;
  held.focus = at;
  box.tabIndex = -1;
  focusBox(box, { preventScroll: true });
}

function uncover(ui) {
  const held = under.get(ui.offline);
  if (!held) return;
  under.delete(ui.offline);
  for (const n of held.nodes) n.inert = false;
  const at = document.activeElement;
  if (!at || at === document.body || ui.offline.contains(at)) held.focus?.focus({ preventScroll: true });
}

// o: offlineOf's words, or null for online. The kit's scrim covers the grid so nobody mistakes a stale grid for a working one.
export function paintOffline(ui, o) {
  // A press on the cover's button or link must not land on a crosspoint as the cover goes.
  if (!o && !ui.offline.hidden) guardAll();
  ui.main.classList.toggle('sode-panels--offline', !!o);
  // A Confirm is over the cover, so its Take could still be pressed. The staged routes stay, as on Cancel.
  if (o) closeOpenConfirm();
  if (!o) uncover(ui);
  ui.offline.hidden = !o;
  if (o) ui.offlineDetail.textContent = o.detail;
  paintHelp(ui, o);
  if (o) cover(ui);
  setOffline(!!o);
}

// healthz is open to every caller and the worker never keeps it, so an answer means Sode itself is up. A proxy's 5xx
// while Sode is down is no answer.
export async function waitForSode(ui, stopped, ask = () => limitFetch(fetch)('healthz', { cache: 'no-store', limitMs: READ_LIMIT_MS })) {
  let shown = false;
  while (!stopped()) {
    try {
      if ((await ask()).ok) break;
    } catch {
      // No contact: ask again.
    }
    if (!shown) paintOffline(ui, offlineOf({ failed: true, routerUp: true }));
    shown = true;
    await new Promise((done) => setTimeout(done, WAIT_MS));
  }
  if (shown) paintOffline(ui, null);
}
