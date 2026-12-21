// The window state of the kit (bl-state-offline, bl-state-commit, bl-state-busy) on the window frame (.sode__frame in
// index.html, base.css). Several can be on; the kit's CSS shows the one with the highest priority. Each caller also
// says its state in words: the Lost link banner, "Unsaved changes" and "Saving" in the Settings save bar.

// Literal class names, so the color checks (web/test/colorroles.test.mjs) see each one.
const CLASS = { offline: 'bl-state-offline', commit: 'bl-state-commit', busy: 'bl-state-busy' };

export function setWindowState(state, on) {
  document.querySelector('.sode__frame')?.classList.toggle(CLASS[state], !!on);
}

// The lost link on every page: data-conn on <html>, and the frame where the page has one. The Lock reads data-conn:
// offline wins over its colors (lock.css). The caller says it in words.
export function setOffline(down) {
  document.documentElement.dataset.conn = down ? 'down' : 'up';
  setWindowState('offline', down);
}
