// The banner for a History file or a Communication Log that Sode cannot write (internal/app tellUnsaved, logWriter).
// Takes go on. It sits under the boxes, so a take that shows it moves no control. Each layout draws its own copy
// ([data-history-unsaved]). One banner says both, since on a phone there is no room for two.
import { S, el, icon, on, emit, onMsg } from './core.js';
import { fixLink } from './docslink.js';

const count = (n, one, many) => `${n} ${n === 1 ? one : many}`;

// hist and log are { n, err } or null. n is 0 when only router messages do not go in the log: they never wait.
export function unsavedWords(hist, log) {
  const waits = [hist?.n ? count(hist.n, 'entry', 'entries') : '', log?.n ? count(log.n, 'row', 'rows') : ''].filter(Boolean);
  const one = (hist?.n || 0) + (log?.n || 0) === 1;
  const what = waits.length
    ? `${waits.join(' and ')} ${one ? 'is' : 'are'} only in memory, and a restart loses ${one ? 'it' : 'them'}`
    : 'Router messages do not go in the log';
  return {
    title: hist && log ? 'History and Communication Log are not saved' : `${hist ? 'History' : 'Communication Log'} is not saved`,
    // Short: on a phone at Scale 150 it stands above the composer.
    text: `Takes still work. ${what} (${(hist || log).err}).`,
  };
}

function render() {
  const w = S.historyUnsaved || S.logUnsaved ? unsavedWords(S.historyUnsaved, S.logUnsaved) : null;
  for (const box of document.querySelectorAll('[data-history-unsaved]')) {
    box.hidden = !w;
    box.replaceChildren(
      ...(w
        ? [el('div', 'sode__banner-body', el('div', 'bl-alert__title', icon('triangle-alert'), ` ${w.title}`), el('div', null, w.text)), fixLink('fixHistory')]
        : []),
    );
  }
}

on('hello', render);
onMsg('historyUnsaved', (m) => {
  S.historyUnsaved = m.n ? { n: m.n, err: m.err } : null;
  render();
});
onMsg('logUnsaved', (m) => {
  S.logUnsaved = m.err ? { n: m.n, err: m.err } : null;
  render();
  emit('logUnsaved', m); // the count on /log
});
