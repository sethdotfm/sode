// A tip sits on a bl-tip-host wrapper around its control, never on the control. On the control it clashes with the
// guard, the spinner and the arrows. setTip(node, text, pos) puts the text on the wrapper of node. It makes the
// wrapper when node has none, so a caller keeps its own reference to the control. pos is 'top', 'start' or 'end',
// or 'top start' or 'top end'. A blank text clears the tip.
// A node with no parent yet waits. One observer wraps it when a tree that holds it joins the document. This module
// imports nothing, so core.js and every module can use it.
const WAIT = 'data-sode-tip-wait';
const waiting = new WeakMap();

export const hostOf = (node) => {
  const p = node.parentElement;
  return p && p.classList.contains('bl-tip-host') && p.childElementCount === 1 ? p : null;
};

const addPos = (host, pos) => pos && host.classList.add(...pos.split(' ').map((p) => `bl-tip--${p}`));

function wrap(node, text, pos) {
  const host = document.createElement('span');
  host.className = 'bl-tip-host sode-tip';
  host.dataset.blTip = text;
  addPos(host, pos);
  // A move takes the focus away, and a late wrap comes after a caller that focused the control after a redraw.
  const had = node.contains(document.activeElement) ? document.activeElement : null;
  node.replaceWith(host);
  host.append(node);
  if (had && document.activeElement !== had) had.focus({ preventScroll: true });
}

export function setTip(node, text, pos) {
  const t = text == null ? '' : String(text).trim() ? String(text) : '';
  const host = hostOf(node);
  if (host) {
    host.dataset.blTip = t;
    addPos(host, pos);
  } else if (node.parentNode) {
    if (t) wrap(node, t, pos);
  } else if (t) {
    waiting.set(node, { text: t, pos });
    node.setAttribute(WAIT, '');
  } else {
    waiting.delete(node);
    node.removeAttribute?.(WAIT);
  }
}

// The text of node's tip, or '' when it has none.
export function tipText(node) {
  return hostOf(node)?.dataset.blTip ?? waiting.get(node)?.text ?? '';
}

function wrapWaiting(root) {
  if (!(root instanceof Element)) return;
  for (const n of [root, ...root.querySelectorAll(`[${WAIT}]`)]) {
    const w = n.hasAttribute(WAIT) && waiting.get(n);
    if (!w || !n.parentNode) continue;
    n.removeAttribute(WAIT);
    waiting.delete(n);
    if (hostOf(n)) setTip(n, w.text, w.pos);
    else wrap(n, w.text, w.pos);
  }
}

if (typeof MutationObserver === 'function' && typeof document.documentElement?.nodeType === 'number') {
  new MutationObserver((rs) => {
    for (const r of rs) for (const n of r.addedNodes) wrapWaiting(n);
  }).observe(document.documentElement, { childList: true, subtree: true });
}
