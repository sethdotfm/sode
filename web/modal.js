// The one modal scaffold. Esc, a backdrop click and a Lock (closeShown in dialogkeys.js) all run onEsc.
import { el } from './core.js';
import { trapDialog } from './dialogkeys.js';
import { layout, onLayout } from './layout.js';
import { docsLink } from './docslink.js';

export const dialogAttrs = (titleId) => ({ role: 'dialog', 'aria-modal': 'true', 'aria-labelledby': titleId, tabIndex: -1 });

// barRoom keeps the room of the body's scroll bar at all times (base.css), so no field changes width when it shows.
// body is a list of nodes for a bl-modal__body (none: no body), or one node used as it is. A modal built per open calls
// remove() when it closes, so nothing it holds outlives it. docs is the topic of the header's Docs link (docsrules.js).
export function modal({
  titleId,
  title,
  cls = '',
  rootCls = '',
  rootId,
  dialogId,
  head = [],
  headCls = '',
  body = [],
  foot = [],
  onEsc,
  describedBy,
  barRoom = false,
  docs = '',
}) {
  const titleEl = el('span', { class: 'bl-modal__title', id: titleId }, title);
  // Cancel or Close first, the confirm last; a lone button goes right.
  const footer = el('div', `bl-modal__footer${foot.length === 1 && foot[0].matches('button') ? ' bl-modal__footer--end' : ''} sode-foot`, ...foot);
  // The footer of a phone is a touch region (kit GUIDE rule 9), at every Density.
  const size = () => (layout() === 'phone' ? footer.setAttribute('data-density', '3') : footer.removeAttribute('data-density'));
  size();
  const unsize = onLayout(size);
  const dialog = el(
    'div',
    { class: `bl-modal ${cls}`.trim(), id: dialogId, ...dialogAttrs(titleId), 'aria-describedby': describedBy },
    el('div', `bl-modal__header ${headCls}`.trim(), titleEl, ...head, ...(docs ? [docsLink(docs, title)] : [])),
    ...(Array.isArray(body)
      ? body.length
        ? [el('div', { class: 'bl-modal__body sode-modal-body', 'data-bigscroll-room': barRoom ? '' : null }, ...body)]
        : []
      : [body]),
    footer,
  );
  const root = el('div', { class: `bl-modal-backdrop sode__scrim ${rootCls}`.trim(), id: rootId, hidden: true }, dialog);
  document.body.append(root);
  const { show, hide } = trapDialog(root, dialog, onEsc);
  return {
    root,
    dialog,
    title: titleEl,
    show,
    hide,
    // A modal that fades out after a close (fadeOut) is already closed.
    shown: () => !root.hidden && !root.classList.contains('sode-fade-out'),
    remove() {
      unsize();
      hide();
      root.remove();
    },
  };
}

// Whether any modal is on screen. A key of the page behind it does nothing then. One that fades out is closed.
export const MODAL_OPEN = '.bl-modal-backdrop:not([hidden], .sode-fade-out, .sode-lock:not(.is-on))';
export const modalOpen = () => !!document.querySelector(MODAL_OPEN);

// A modal built for one answer and removed with it: close(v) resolves answer with v; Esc, the backdrop and a Lock
// give null. back gets focus again.
export function question({ back, ...opts }) {
  let done;
  const answer = new Promise((r) => (done = r));
  const m = modal({ ...opts, onEsc: () => close(null) });
  function close(v) {
    if (!m.root.isConnected) return;
    m.remove();
    if (back?.isConnected) back.focus({ preventScroll: true });
    done(v);
  }
  m.show();
  return { ...m, answer, close };
}

// A popup that closes fades out over --sode-motion-out (base.css .sode-fade-out), then hides. The fade is only a look:
// the caller takes its keys and focus away at once, so focus leaves the node now. With no motion (reduced motion, or no
// layout in the Node tests) it hides at once. A show before the fade ends calls stopFade first.
const fades = new WeakMap();
export function stopFade(node) {
  clearTimeout(fades.get(node));
  fades.delete(node);
  node.classList.remove('sode-fade-out');
}
export function fadeOut(node) {
  stopFade(node);
  const ms = parseFloat(globalThis.getComputedStyle?.(document.documentElement).getPropertyValue('--sode-motion-out')) || 0;
  if (node.contains(document.activeElement)) document.activeElement.blur();
  if (!ms) {
    node.hidden = true;
    return;
  }
  node.hidden = false;
  node.classList.add('sode-fade-out');
  fades.set(
    node,
    setTimeout(() => {
      stopFade(node);
      node.hidden = true;
    }, ms),
  );
}
