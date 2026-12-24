// The banner for a History file that Sode cannot write (internal/app tellUnsaved). Takes go on. It sits under the
// boxes, so a take that shows it moves no control. Each layout draws its own copy ([data-history-unsaved]).
import { S, el, icon, on, onMsg } from './core.js';

export function unsavedText({ n, err }) {
  const count = n === 1 ? '1 entry is' : `${n} entries are`;
  const lost = n === 1 ? 'that entry' : 'those entries';
  return `Sode cannot write the History file: ${err}. ${count} only in memory, and a restart loses ${lost}. Takes still work, and Sode tries to write again every 10 seconds.`;
}

function render() {
  const u = S.historyUnsaved;
  for (const box of document.querySelectorAll('[data-history-unsaved]')) {
    box.hidden = !u;
    box.replaceChildren(
      ...(u
        ? [el('div', 'sode__banner-body', el('div', 'bl-alert__title', icon('triangle-alert'), ' History is not saved'), el('div', null, unsavedText(u)))]
        : []),
    );
  }
}

on('hello', render);
onMsg('historyUnsaved', (m) => {
  S.historyUnsaved = m.n ? { n: m.n, err: m.err } : null;
  render();
});
