// A panel page's Offline cover, and the wait at open. A page that opened while Sode was down (the service worker's
// copy, sw.js) shows the cover and asks again every 2 s. So it goes live as soon as Sode answers, with no reload.
import { offlineOf } from './panelrules.js';
import { limitFetch, READ_LIMIT_MS } from './fetchlimit.js';
import { setOffline } from './windowstate.js';
import { fixLink, keptOffline } from './manuallink.js';
import { guardAll } from './pressguard.js';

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

// o: offlineOf's words, or null for online. The kit's scrim covers the grid so nobody mistakes a stale grid for a working one.
export function paintOffline(ui, o) {
  // A press on the cover's button or link must not land on a crosspoint as the cover goes.
  if (!o && !ui.offline.hidden) guardAll();
  ui.main.classList.toggle('sode-panels--offline', !!o);
  ui.offline.hidden = !o;
  if (o) ui.offlineDetail.textContent = o.detail;
  paintHelp(ui, o);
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
