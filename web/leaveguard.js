// The browser's prompt before a page with staged routes goes. Sode keeps no copy of them, since a stored route can go
// out on old facts. A reload that Sode starts does not ask, and a kiosk screen never asks: no person can answer there.
// Imports nothing (core.js reads it).
const holders = new Set();
let own = false; // for one leave: a different guard of the page can still stop that one

// staged() is true while the caller holds routes that a leave drops. Returns a function that removes it.
export function askWhileStaged(staged) {
  holders.add(staged);
  return () => holders.delete(staged);
}

globalThis.window?.addEventListener?.('beforeunload', (e) => {
  const asks = !own && !document.documentElement.hasAttribute('data-sode-kiosk') && [...holders].some((staged) => staged());
  own = false;
  if (asks) e.preventDefault();
});

export function selfReload() {
  own = true;
  globalThis.location?.reload();
}

export function selfOpen(url) {
  own = true;
  location.replace(url);
}
