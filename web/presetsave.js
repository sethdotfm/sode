// Save as preset: one small dialog that saves the routes a place would take as a new preset. The places are the main
// page (beside Take, desktop.js and mobile.js), a History Group (desktophistory.js) and the Grid popup (gridpopup.js).
// Each gives the plan its Take, Redo or Go would confirm. The save goes the preset editor's way (presets.js), with the
// same store, checks and messages. So Rights, scopes and the server checks stay as they are. It sends no take, and the
// patch boxes keep their plan. The pure parts are presetsaverules.js.
import { el, icon, routerOfItem, nameProblem, setTip, whyTip, commitLook, loadingLook } from './core.js';
import { btn, labeled } from './formbits.js';
import { question } from './modal.js';
import { showResult, planPreview } from './plans.js';
import { profileName } from './profile.js';
import { scopeLabel, scopeOptions, presetScope } from './scopes.js';
import { globalSaver, profileSaver, scopeWriter } from './globalsave.js';
import { presetsIn, normPreset, presetProblem, presetsProblem, replacePreset, saveLocalPreset, deleteLocalPreset, saved } from './presetstore.js';
import { planItems, suggestName } from './presetsaverules.js';
import { NAME_MAX } from './exportfmt.js';
import { newPresetId } from './presetref.js';
import { keyLabel } from './keys.js';
import { presetRef } from './presetkeyrules.js';
import { keyField } from './presetkeyfield.js';

export const SAVE_WORD = 'Save as preset';
const SAVE_TIP = 'Save these routes as a preset. Nothing goes to the router.';

let shown = null; // { q, note }
const setNote = (text, error = false) => {
  if (!shown) return;
  shown.note.textContent = text;
  shown.note.classList.toggle('sode__error-text', error);
};
const isOpen = () => !!shown;
const FAIL = 'Preset not saved';
// Save is off while a save is on its way, with the kit's pending look and aria-busy until the server answers. A
// refused or lost save keeps the dialog open with the reason in its note. Save is amber only while it is live
// (docs/color-roles.md, Buttons).
const render = () => {
  if (!shown) return;
  const busy = global.busy() || user.busy();
  shown.go.disabled = busy;
  loadingLook(shown.go, busy);
  commitLook(shown.go);
};
const global = globalSaver({ t: 'presets', resultT: 'presetsResult', setNote, isOpen, failTitle: FAIL, render });
const user = profileSaver({ setNote, isOpen, failTitle: FAIL, render });
const { saveIn } = scopeWriter({
  global,
  user,
  key: 'presets',
  listOf: (scope) => presetsIn(scope).map(saved),
  same: (a, b) => a.toLowerCase() === b.toLowerCase(),
  dropLocal: deleteLocalPreset,
});

// paintSaveButton: a place's Save as preset follows its Take. why is '' while there is something to save.
export function paintSaveButton(b, why) {
  b.disabled = !!why;
  if (!b.hasAttribute('data-sode-tip')) setTip(b, SAVE_TIP);
  whyTip(b, why);
}

// saveButton: the icon button of a History Group, for the routes its Redo or Retry takes (plan, historyrows.js).
export function saveButton(plan) {
  const b = el('button', { class: 'bl-btn bl-btn--icon sode__hist-save', type: 'button', 'aria-label': SAVE_WORD }, icon('save'));
  setTip(b, 'Save the routes of this take as a preset. Nothing goes to the router.', 'end');
  paintSaveButton(b, plan.items.length ? '' : 'Nothing to save: this take has no route to take again.');
  b.addEventListener('click', () => savePreset(plan, b));
  return b;
}

// savePreset opens the dialog on plan, a take plan (plans.js). back gets focus when it closes.
export function savePreset(plan, back = document.activeElement) {
  shown?.q.close(null);
  const items = planItems(plan, routerOfItem);
  if (!items.length) return showResult('info', FAIL, 'There are no routes to save.');
  const hasUser = !!profileName();
  const scopeIn = el('select', { class: 'bl-select', id: 'preset-save-scope' });
  scopeIn.append(...scopeOptions(hasUser).map(([id, label]) => new Option(label, id)));
  scopeIn.value = presetScope(hasUser);
  // The page makes the id, so the Key field can name the preset before the save lands.
  const id = newPresetId();
  const key = keyField('preset-save-key');
  key.load(scopeIn.value, presetRef(scopeIn.value, id));
  key.sel.addEventListener('change', () => setNote(key.note()));
  const nameIn = el('input', { class: 'bl-input', id: 'preset-save-name', maxLength: NAME_MAX, autocomplete: 'off', spellcheck: false });
  // The suggested name is free in the scope that Save for shows; a change of scope keeps a typed name.
  let typed = false;
  const suggest = () => {
    if (!typed)
      nameIn.value = suggestName(
        plan,
        presetsIn(scopeIn.value).map((s) => s.name),
      );
  };
  suggest();
  nameIn.addEventListener('input', () => {
    typed = true;
    nameIn.classList.remove('bl-input--invalid');
    setNote('');
  });
  scopeIn.addEventListener('change', () => {
    suggest();
    key.load(scopeIn.value, presetRef(scopeIn.value, id), { keep: true });
    setNote(key.note());
  });
  const note = el('span', { class: 'bl-hint sode__hint', id: 'preset-save-note', 'aria-live': 'polite' });
  const go = commitLook(
    btn('bl-btn--commit bl-btn--async', 'Save', () => save(), 'preset-save-go'),
    true,
  );
  const q = question({
    back,
    titleId: 'preset-save-title',
    title: SAVE_WORD,
    cls: 'bl-modal--md sode-presetsave',
    rootId: 'preset-save',
    describedBy: 'preset-save-note',
    body: [
      el(
        'div',
        'sode__filters-set',
        labeled('preset-save-name', 'Name', nameIn),
        labeled('preset-save-scope', 'Save for', el('span', 'bl-select-wrap', scopeIn)),
        labeled('preset-save-key', 'Key', el('span', 'bl-select-wrap', key.sel)),
      ),
      ...planPreview(plan),
    ],
    foot: [note, btn('bl-btn--outline', 'Cancel', () => q.close(null), 'preset-save-cancel'), go],
  });
  // Enter saves from anywhere in the dialog. On a button it presses that button, so Enter on Cancel cancels.
  q.root.addEventListener('keydown', (e) => {
    if (e.key !== 'Enter' || e.isComposing || e.target.closest?.('button')) return;
    e.preventDefault();
    save();
  });
  const mine = (shown = { q, note, go });
  q.answer.then(() => {
    if (shown === mine) shown = null;
  });
  nameIn.focus();
  nameIn.select();

  function save() {
    if (go.disabled) return;
    const scope = scopeIn.value;
    const list = presetsIn(scope);
    const s = normPreset({ id, name: nameIn.value, items });
    const err =
      nameProblem(
        s.name,
        list.map((x) => x.name),
        { noun: 'preset' },
      ) || presetProblem(s);
    const next = err ? null : replacePreset(list, s);
    const bad = err || presetsProblem(next);
    if (bad) {
      nameIn.classList.add('bl-input--invalid');
      setNote(bad, true);
      nameIn.focus();
      return;
    }
    const done = () => {
      key.apply(scope, presetRef(scope, id));
      q.close(s.name);
      const k = +key.sel.value;
      showResult('done', 'Preset saved', `${s.name}, for ${scopeLabel(scope)}${k ? `, on ${keyLabel(`alt+${k}`)}` : ''}.`);
    };
    if (scope === 'local') {
      saveLocalPreset(s);
      return done();
    }
    saveIn(scope, next, done);
  }
  return q;
}
