// The dialog for a save that would undo a change made elsewhere: save my version, load the new copy, or go back to the
// edits. The rules are in editorchangedrules.js.
import { el } from './core.js';
import { btn } from './formbits.js';
import { question } from './modal.js';
import { partWords } from './editorchangedrules.js';

let shown = null;

// Answers 'mine', 'new' or null (Cancel, Escape, the backdrop or the Lock). parts are the ones that both sides changed.
export function askChanged(parts, back) {
  shown?.close(null);
  const answer = (v) => () => q.close(v);
  const cancel = btn('bl-btn--outline', 'Cancel', answer(null), 'ed-changed-cancel');
  const q = (shown = question({
    back,
    titleId: 'ed-changed-title',
    cls: 'bl-modal--md',
    title: 'This panel changed elsewhere',
    rootId: 'ed-changed',
    describedBy: 'ed-changed-body',
    body: el(
      'div',
      { class: 'bl-modal__body', id: 'ed-changed-body' },
      el('p', null, 'Another save changed the same parts as you did. Nothing is saved yet.'),
      el('p', null, el('strong', null, 'Changed by both: '), el('span', { id: 'ed-changed-parts' }, partWords(parts))),
      el('p', 'bl-hint sode__hint', 'Save my version puts your changes in place of the other ones. The other parts stay as they are in the new copy.'),
      el('p', 'bl-hint sode__hint', 'Load new copy drops all of your unsaved changes.'),
    ),
    foot: [
      cancel,
      btn('bl-btn--danger', 'Load new copy', answer('new'), 'ed-changed-new'),
      btn('bl-btn--commit', 'Save my version', answer('mine'), 'ed-changed-mine'),
    ],
  }));
  cancel.focus();
  return q.answer;
}
