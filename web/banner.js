// Result banner. Each layout draws its own copy (data-rid); one timer per result, and dismissing collapses every copy.

import { el, S, icon, emit, setTip } from './core.js';
import { tone } from './tones.js';
import { fixLink } from './manuallink.js';
import { guardNext } from './pressguard.js';

let seq = 0;

// r: { kind, title, text, track }; text is a string or a function building nodes. Kind 'ok' is a Take that succeeded and
// 'done' any other success; both are neutral (G7) and go away by themselves. 'info' is neutral. Colors: tones.js.
export function setResult(r) {
  const res = (S.result = { ...r, id: ++seq });
  const ms = dismissMs(res.kind, S.cfg?.resultDismissSeconds || 0);
  if (ms) setTimeout(() => dismissResult(res), ms);
  emit('result', res);
}

// topic: the manual topic of How to fix this, or '' for no link.
export const showResult = (kind, title, text, track = null, topic = '') => setResult({ kind, title, text, track, topic });

export const dismissMs = (kind, secs) => ((kind === 'ok' || kind === 'done') && secs > 0 ? secs * 1000 : 0);

// Also the Grid panel page's banner (gridpanelheadview.js), for a result whose cause has cleared.
export function dismissResult(r) {
  if (S.result === r) S.result = null;
  for (const wrap of document.querySelectorAll(`.sode__banner[data-rid="${r.id}"]`)) {
    const done = () => wrap.remove();
    wrap.classList.add('sode__banner--out');
    wrap.addEventListener(
      'transitionend',
      (e) => {
        if (e.target === wrap) done();
      },
      { once: true },
    );
    setTimeout(done, 400); // a hidden copy never transitions
  }
}

export function resultNode(r) {
  const wrap = el('div', 'sode__banner');
  wrap.dataset.rid = String(r.id);
  const close = el('button', 'bl-btn bl-btn--ghost bl-btn--icon bl-btn--sm sode__banner-x', icon('x'));
  close.type = 'button';
  close.setAttribute('aria-label', 'Dismiss');
  setTip(close, 'Dismiss');
  close.addEventListener('click', () => {
    guardNext(); // what is under the banner takes no second press
    dismissResult(r);
  });
  const alert = el(
    'div',
    tone(r.kind, 'alert'),
    el('div', 'sode__banner-body', el('div', 'bl-alert__title sode__banner-title', r.title), typeof r.text === 'function' ? r.text() : r.text),
    r.topic ? fixLink(r.topic) : null,
    close,
  );
  wrap.append(el('div', 'sode__banner-in', alert));
  const ms = dismissMs(r.kind, S.cfg?.resultDismissSeconds || 0);
  if (ms) {
    const bar = el('div', `${tone(r.kind, 'progress')} sode__banner-bar`);
    bar.style.animationDuration = `${ms}ms`;
    alert.append(el('div', 'bl-progress sode__banner-time', bar));
  }
  return wrap;
}
