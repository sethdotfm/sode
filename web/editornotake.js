// The question before a save of a panel on which users can stage a route and cannot take it (needsTake in
// editorsaverules.js).
import { el } from './core.js';
import { btn } from './formbits.js';
import { question } from './modal.js';
import { guardNext } from './pressguard.js';
import { INSTANT_WORD } from './sidebarrules.js';

let shown = null;

// Answers true for Save anyway, else null (Cancel, Escape, the backdrop or the Lock). Cancel has the focus.
export function askNoTake(back) {
  shown?.close(null);
  const answer = (v) => () => {
    guardNext();
    q.close(v);
  };
  const cancel = btn('bl-btn--outline', 'Cancel', answer(null), 'ed-notake-cancel');
  const q = (shown = question({
    back,
    titleId: 'ed-notake-title',
    cls: 'bl-modal--md',
    title: 'No Take button',
    rootId: 'ed-notake',
    describedBy: 'ed-notake-body',
    body: el(
      'div',
      { class: 'bl-modal__body', id: 'ed-notake-body' },
      el('p', null, 'This panel has no Take button. Users can stage a route but cannot take it.'),
      el('p', 'bl-hint sode__hint', `Add a Take cell to a Page, or set Mode to ${INSTANT_WORD} in the Panel tab.`),
    ),
    foot: [cancel, btn('bl-btn--commit', 'Save anyway', answer(true), 'ed-notake-save')],
  }));
  cancel.focus();
  return q.answer;
}
