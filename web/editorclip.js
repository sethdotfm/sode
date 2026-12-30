// The clipboard block's text in and out of the system clipboard; the block itself is gridclip.js. navigator.clipboard
// is missing on a plain HTTP address other than localhost (TLS is the user's proxy), so each way has a fallback.
import { typing } from './gridchords.js';

// The last block that this page put on the clipboard, for a paste when the browser gives no clipboard.
let kept = null;

// True when the text reached the clipboard. execCommand still works inside the key's user activation, and its copy
// event lets the page set the text with nothing selected.
export async function writeClip(text) {
  const ok = await write(text);
  if (ok) kept = text;
  return ok;
}
async function write(text) {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {}
  const put = (e) => {
    e.clipboardData.setData('text/plain', text);
    e.preventDefault();
  };
  document.addEventListener('copy', put);
  try {
    return document.execCommand('copy');
  } catch {
    return false;
  } finally {
    document.removeEventListener('copy', put);
  }
}

// Paste reads the browser's own paste event, which asks no permission and works over plain HTTP. So the paste chord
// leaves its key to the browser and calls key(). Sometimes no paste event follows in that task (Safari on an element
// that accepts no typing, a synthetic key). Then ask() reads instead. A Paste button calls ask() itself. It takes the
// kept block when the browser gives nothing. onText gets the text, or null when there is no text at all.
// stop() is for a root that goes away (the Live Editor's grid).
export function createPasteReader(root, onText) {
  let waiting = 0;
  let seq = 0;
  const onPaste = (e) => {
    const at = document.activeElement;
    if (!root.contains(at) || typing(at)) return;
    waiting = 0;
    e.preventDefault();
    onText(e.clipboardData?.getData('text/plain') ?? '');
  };
  document.addEventListener('paste', onPaste);
  async function ask() {
    let text = null;
    try {
      text = await navigator.clipboard.readText();
    } catch {}
    onText(text ?? kept);
  }
  return {
    ask,
    stop() {
      document.removeEventListener('paste', onPaste);
      waiting = 0;
    },
    key() {
      const id = ++seq;
      waiting = id;
      setTimeout(() => {
        if (waiting !== id) return;
        waiting = 0;
        ask();
      });
    },
  };
}
