// What a phone has to tell now: the result of a take, and the notes on what Sode did not save. At rest the result lies over
// the end of the thread, so it moves no control. While a composer field has the focus, the page has no room for a banner.
// The most urgent one is then one line of words (docs/agents/web-layout.md, Phone main page).
import { $, el, S, on } from './core.js';
import { resultNode } from './banner.js';
import { tone } from './tones.js';

const words = (n) => n?.textContent.trim() || '';

// Most urgent first. Each is { kind, text } or null.
const NEWS = [
  // A take that worked is no news: the matches need the room.
  () => ['error', 'warn'].includes(S.result?.kind) && !$('m-result').querySelector('.sode__banner--out') && { kind: S.result.kind, text: S.result.title },
  () => note('[data-history-unsaved]', 'error', '.bl-alert__title'),
  () => note('[data-notsaved]', 'warn', '.bl-grow'),
  () => note('[data-broken]', 'warn', '.bl-alert__title'),
];
function note(sel, kind, part) {
  const box = $('mobile-view').querySelector(sel);
  return !box.hidden && { kind, text: words(box.querySelector(part)).split('. ')[0] };
}

export const newsNow = () => {
  for (const f of NEWS) {
    const n = f();
    if (n) return n;
  }
  return null;
};

// onChange: the page's own line over Take says it on the Levels step.
export function phoneNews(onChange) {
  const view = $('mobile-view');
  const box = $('m-result');
  const line = $('m-news');

  function paint() {
    const n = newsNow();
    line.className = n ? `${tone(n.kind, 'alert')} sode-m__news` : 'sode-m__news';
    if (words(line) !== (n?.text || '')) line.replaceChildren(...(n ? [el('strong', null, n.text)] : []));
    line.hidden = !n;
    onChange();
  }

  // Over the Currently card, else over the composer, else over the picks: the first place with room for all of it.
  function place() {
    if (!box.firstElementChild) return;
    const all = view.getBoundingClientRect();
    const top = view.querySelector('.sode-m__stage').getBoundingClientRect().top;
    const over = ['m-now', 'm-pin', 'm-bar'].map((id) => $(id).getBoundingClientRect()).filter((r) => r.height);
    const need = box.scrollHeight;
    const at = over.find((r) => r.top - top >= need) || over[over.length - 1];
    if (!at) return; // the phone view does not show
    box.style.setProperty('--sode-m-result-bottom', `${all.bottom - at.top}px`);
    box.style.setProperty('--sode-m-result-max', `${at.top - view.querySelector('.sode-m__head').getBoundingClientRect().bottom}px`);
  }

  on('result', (r) => {
    box.replaceChildren(resultNode(r));
    place();
    paint();
  });
  const sizes = new ResizeObserver(place);
  for (const n of [view, box, $('m-now'), $('m-pin'), $('m-picker'), $('m-bar')]) sizes.observe(n);
  // The notes draw themselves, and the result fades out before it goes.
  const seen = new MutationObserver(paint);
  for (const n of [box, ...['[data-history-unsaved]', '[data-notsaved]', '[data-broken]'].map((s) => view.querySelector(s))])
    seen.observe(n, { attributes: true, attributeFilter: ['hidden', 'class'], childList: true, subtree: true });
  paint();
}
