// Leaving unsaved changes in the panel editor: one question for the picker, the links of the page header and the
// browser's Back and Forward. A reload, a closed tab, and Back to a page before the editor get the browser's own
// prompt. A page cannot put its own question there.
import { el } from './core.js';
import { btn } from './formbits.js';
import { question } from './modal.js';
import { guardNext } from './pressguard.js';
import { editorTarget } from './editorrules.js';

let shown = null;

// Answers 'save', 'drop' or null (Stay, Escape, the backdrop or the Lock). name is '' for a new panel that was never
// saved. Stay has the focus.
export function askLeave(name, back) {
  shown?.close(null);
  // The next question can open with its button in the same place, so a second press does nothing.
  const answer = (v) => () => {
    guardNext();
    q.close(v);
  };
  const stay = btn('bl-btn--outline', 'Stay', answer(null), 'ed-leave-stay');
  const q = (shown = question({
    back,
    titleId: 'ed-leave-title',
    cls: 'bl-modal--md',
    title: 'Save your changes?',
    rootId: 'ed-leave',
    describedBy: 'ed-leave-body',
    body: el(
      'div',
      { class: 'bl-modal__body', id: 'ed-leave-body' },
      el(
        'p',
        null,
        name
          ? `${name} has changes that are not saved. If you leave without saving, they are lost.`
          : 'This new panel is not saved. If you leave without saving, it is lost.',
      ),
    ),
    foot: [
      stay,
      btn('bl-btn--danger', 'Leave without saving', answer('drop'), 'ed-leave-drop'),
      btn('bl-btn--commit', 'Save and leave', answer('save'), 'ed-leave-save'),
    ],
  }));
  stay.focus();
  return q.answer;
}

// ed is the editor. clean() is true with nothing to lose. name() is the panel's name, '' for a new one. saving() is the
// save that runs, or null. save() answers '' when stored. gone() is true when the editor lets go of the panel. url() is
// the address of the open panel, and open(id, push) opens a panel.
export function createLeave(ed) {
  let asking = false;
  let letGo = false; // the user answered, so the browser does not ask a second time

  // True when the open panel can go. A save that runs, or that waits for an answer, ends first.
  async function may() {
    if (asking) return false;
    asking = true;
    try {
      if (ed.saving()) await ed.saving();
      // An edit made while the save ran is a new unsaved change.
      while (!ed.clean()) {
        const v = await askLeave(ed.name(), document.activeElement);
        if (!v || ed.gone()) return false;
        if (v === 'drop') return true;
        if (await ed.save()) return false;
      }
      return !ed.gone();
    } finally {
      asking = false;
    }
  }

  // Each history entry of the editor holds its place, so a step can be undone by the same number of entries.
  let at = history.state?.ed ?? 0;
  history.replaceState({ ...history.state, ed: at }, '');
  let step = null; // { to, done } while a step of this module runs
  const go = (to) =>
    new Promise((done) => {
      const by = to - history.state.ed;
      if (!by) return done(); // go(0) is a reload
      step = { to, done };
      history.go(by);
    });

  function push(url) {
    at += 1;
    history.pushState({ ed: at }, '', url);
  }

  // The address goes back to the open panel before the question. So a save, a reload and Stay all find it there.
  window.addEventListener('popstate', async () => {
    const to = history.state?.ed;
    if (step) {
      // Back pressed again before the step ended.
      if (to !== undefined && to !== step.to) return history.go(step.to - to);
      const { done } = step;
      step = null;
      return done();
    }
    const id = editorTarget(location.search).id;
    if (ed.clean()) {
      at = to ?? at;
      return ed.open(id, false);
    }
    if (to === undefined) push(ed.url());
    else await go(at);
    if (!(await may())) return;
    if (to === undefined) return ed.open(id, true);
    await go(to);
    at = to;
    ed.open(id, false);
  });
  window.addEventListener('pageshow', () => (letGo = false));
  window.addEventListener('beforeunload', (e) => {
    if (!letGo && !ed.gone() && !ed.clean()) e.preventDefault();
  });

  return {
    may,
    push,
    replace: (url) => history.replaceState({ ed: at }, '', url),
    // The rule of a page header link (panelsbar.js): true lets the press go on. Else the question decides.
    link(href) {
      if (ed.clean()) return (letGo = true);
      may().then((ok) => {
        if (!ok) return;
        letGo = true;
        location.assign(new URL(href, document.baseURI));
      });
      return false;
    },
  };
}
