// The Not saved banner for env-only mode (the hello's notSaved). Each layout draws its own copy.

import { S, on } from './core.js';
import { setTopic } from './manuallink.js';

// The page's own copy is sticky and in the flow, so --sode-down-h leaves it out. The fixed Settings sidebar
// (base.css .sode__toc) adds --sode-notsaved-h, so the banner never covers Settings search.
const page = document.querySelector('[data-notsaved]');
const publish = () => document.documentElement.style.setProperty('--sode-notsaved-h', `${page && !page.hidden ? page.offsetHeight : 0}px`);
if (page && typeof ResizeObserver !== 'undefined') new ResizeObserver(publish).observe(page);

on('hello', () => {
  for (const b of document.querySelectorAll('[data-notsaved]')) b.hidden = !S.notSaved;
  for (const a of document.querySelectorAll('[data-notsaved-fix]')) setTopic(a, 'fixNotSaved');
  publish();
});
