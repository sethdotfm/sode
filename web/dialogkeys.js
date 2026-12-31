// Dialog Esc handling; no imports, shared by widgets.js and the lock chip.
// Only the newest open dialog handles Esc; open-ness is read from root's `hidden` at Esc time, so a dialog hidden elsewhere is skipped.
const stack = []; // { root, onEsc, order }
let shows = 0;
let listening = false;

// A held Esc is one Esc. Each step that Esc does needs a new press, so a held key does not close a Confirm and then clear
// the boxes behind it. This comes before every other key handler of the page.
globalThis.window?.addEventListener?.(
  'keydown',
  (e) => {
    if (e.key !== 'Escape' || !e.repeat) return;
    e.preventDefault();
    e.stopImmediatePropagation();
  },
  true,
);

export function topDialog(entries) {
  let top = null;
  for (const e of entries) {
    if (e.root.hidden || !e.root.isConnected) continue;
    if (!top || e.order > top.order) top = e;
  }
  return top;
}

// A dialog box takes focus for its keys. focusVisible false keeps the kit's accent ring off the whole box, where it
// would read as selected. Focus and Enter stay where the caller puts them.
export const focusBox = (box, opts) => box.focus({ ...opts, focusVisible: false });

// The focus never falls to the page body, where a key does nothing. home() is the page's best place, for a control that
// is off or gone when its dialog closes. A phone has none, since a text field brings its keyboard up.
let home = () => null;
export const focusHome = (fn) => (home = fn);
const usable = (n) => !!n?.isConnected && !n.disabled && n !== document.body && n.getClientRects?.().length !== 0;
export function giveFocus(back) {
  const to = [back, home()].find(usable);
  to?.focus({ preventScroll: true });
}

// After the caller's own code: a take can turn the opener off, and that code can move the focus itself.
export function settleFocus(back) {
  queueMicrotask(() => {
    if (usable(document.activeElement) || document.documentElement.dataset.sodeLock) return;
    const top = topDialog(stack);
    if (top && !(usable(back) && top.root.contains(back))) focusBox(top.dialog);
    else giveFocus(back);
  });
}

// Close only when mousedown and mouseup both hit the backdrop: a press released inside, or a selection dragged out, fires click on root.
export function backdropClose(downTarget, upTarget, root) {
  return downTarget === root && upTarget === root;
}

// A press on root itself, as on a modal's backdrop (backdropClose). Shared by trapDialog and the Grid popup, whose keys
// must come after the grid's own.
export function onBackdropPress(root, fn) {
  let down = null;
  let up = null;
  root.addEventListener('mousedown', (e) => {
    down = e.target;
    up = null;
  });
  root.addEventListener('mouseup', (e) => {
    up = e.target;
  });
  root.addEventListener('click', (e) => {
    const d = down;
    const u = up;
    down = up = null;
    if (e.target === root && backdropClose(d, u, root)) fn();
  });
}

// Scrims share one z-index, so moving root last in its parent puts it in front; no-op if already last (keeps focus and scroll).
export function bringToFront(root) {
  const parent = root.parentNode;
  if (!parent || parent.lastElementChild === root) return;
  const had = root.contains(document.activeElement) ? document.activeElement : null;
  parent.appendChild(root);
  if (had && document.activeElement !== had) had.focus({ preventScroll: true });
}

function listen() {
  if (listening) return;
  listening = true;
  // Capture, so it runs before page key handlers. Only keys outside the top dialog are captured;
  // inside, a field's own Esc still comes first.
  document.addEventListener(
    'keydown',
    (e) => {
      if (e.key !== 'Escape') return;
      const top = topDialog(stack);
      if (!top || top.root.contains(e.target)) return;
      e.preventDefault();
      e.stopImmediatePropagation();
      top.onEsc();
    },
    true,
  );
}

// How many dialogs the Esc stack holds, for the tests.
export const heldDialogs = () => stack.length;

// A Lock closes every shown dialog as Esc would; one whose Esc only steps back is hidden as well.
export function closeShown() {
  for (const e of stack.slice()) {
    if (e.root.hidden || !e.root.isConnected) continue;
    e.onEsc();
    e.root.hidden = true;
  }
}

// The Home key over unsaved edits (homeview.js): each shown dialog gets its own Esc, newest first, and is not hidden
// after it. So a dialog with edits stays and warns, as on Esc. True when a dialog still shows.
export function escShown() {
  for (const e of stack.slice().sort((a, b) => b.order - a.order)) {
    if (e.root.hidden || !e.root.isConnected) continue;
    e.onEsc();
  }
  return dialogShown();
}
export const dialogShown = () => topDialog(stack) !== null;

// Tab from the last control of dialog goes to the first one, and Shift+Tab the other way. A scroll region and a slider
// count too (tabindex 0).
export function trapTab(dialog, e) {
  const all = [...dialog.querySelectorAll('a[href], button, input, select, [tabindex="0"]')].filter((x) => !x.disabled && x.offsetParent);
  const first = all[0],
    last = all[all.length - 1];
  const outside = !dialog.contains(document.activeElement); // a press on the backdrop took the focus
  if (e.shiftKey && (outside || document.activeElement === first || document.activeElement === dialog)) {
    e.preventDefault();
    last.focus();
  } else if (!e.shiftKey && (outside || document.activeElement === last)) {
    e.preventDefault();
    first.focus();
  }
}

// Stopped at root so the layouts' own keys do not act behind it. The stack holds a dialog only while it is shown.
// A modal built per open is removed from the page on close, and a held root would keep its whole tree alive.
export function trapDialog(root, dialog, onEsc) {
  const entry = { root, dialog, onEsc, order: 0 };
  let back = null; // What had the focus before the dialog.
  // A control of the dialog that goes off or away while it has the focus gives it to the dialog.
  const watch = globalThis.MutationObserver && new MutationObserver(() => topDialog(stack) === entry && settleFocus(dialog));
  stack.push(entry);
  listen();
  onBackdropPress(root, onEsc);
  root.addEventListener('keydown', (e) => {
    e.stopPropagation();
    if (e.key === 'Escape') {
      e.preventDefault();
      onEsc();
      return;
    }
    if (e.key === 'Tab') trapTab(dialog, e);
  });
  return {
    show() {
      const at = document.activeElement;
      if (at && at !== document.body && !root.contains(at)) back = at;
      root.hidden = false;
      bringToFront(root);
      entry.order = ++shows;
      if (!stack.includes(entry)) stack.push(entry);
      watch?.observe(dialog, { subtree: true, childList: true, attributeFilter: ['disabled', 'hidden'] });
    },
    hide() {
      root.hidden = true;
      const i = stack.indexOf(entry);
      if (i >= 0) stack.splice(i, 1);
      watch?.disconnect();
      settleFocus(back);
      back = null;
    },
  };
}
