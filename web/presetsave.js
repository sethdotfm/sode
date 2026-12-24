// Save as preset: one small dialog that saves the routes a place would take. It makes a new preset, or it saves in a preset
// that is there: it adds the routes to it or replaces its routes. The places are the phone
// (beside Go, mobile.js), the menu of a History row (desktophistory.js) and the Grid popup (gridpopup.js).
// Each gives the plan its Take, Redo or Go would confirm. The save goes the preset editor's way (presets.js), with the
// same store, checks and messages. So Rights, scopes and the server checks stay as they are. It sends no take, and the
// patch boxes keep their plan. The pure parts are presetsaverules.js.
import { el, routerOfItem, nameProblem, setTip, whyTip, commitLook, loadingLook } from './core.js';
import { btn, labeled, opt } from './formbits.js';
import { question } from './modal.js';
import { showResult, planPreview } from './plans.js';
import { profileName } from './profile.js';
import { scopeLabel, scopeOptions, presetScope } from './scopes.js';
import { globalSaver, profileSaver, scopeWriter } from './globalsave.js';
import { presetsIn, normPreset, presetProblem, presetsProblem, replacePreset, saveLocalPreset, deleteLocalPreset, saved } from './presetstore.js';
import { planItems, suggestName, intoPreset } from './presetsaverules.js';
import { NAME_MAX } from './exportfmt.js';
import { STORAGE_FULL } from './store.js';
import { newPresetId } from './presetref.js';
import { keyLabel } from './keys.js';
import { presetRef } from './presetref.js';
import { addToStrip, keyOfRef, NO_PLACE } from './presetorder.js';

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
  setNote,
});

// paintSaveButton: a place's Save as preset follows its Take. why is '' while there is something to save.
export function paintSaveButton(b, why) {
  b.disabled = !!why;
  if (!b.hasAttribute('data-sode-tip')) setTip(b, SAVE_TIP);
  whyTip(b, why);
}

// savePreset opens the dialog on plan, a take plan (plans.js). back gets focus when it closes.
export function savePreset(plan, back = document.activeElement) {
  shown?.q.close(null);
  const items = planItems(plan, routerOfItem);
  if (!items.length) return showResult('info', FAIL, 'There are no routes to save.');
  const hasUser = !!profileName();
  const scopeIn = el('select', { class: 'bl-select sode-presetsave__fill', id: 'preset-save-scope' });
  scopeIn.append(...scopeOptions(hasUser).map(([id, label]) => new Option(label, id)));
  scopeIn.value = presetScope(hasUser);
  // The page makes the id, so the strip order can name the preset when the save lands.
  const id = newPresetId();
  const nameIn = el('input', { class: 'bl-input sode-presetsave__fill', id: 'preset-save-name', maxLength: NAME_MAX, autocomplete: 'off', spellcheck: false });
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
  // Preset: a new one, or one of the scope that Save for shows. A preset that is there keeps its name, so Name is off.
  // Routes is on only for it. Each field keeps its place.
  const intoIn = el('select', { class: 'bl-select sode-presetsave__fill', id: 'preset-save-into' });
  const howIn = el(
    'select',
    { class: 'bl-select sode-presetsave__fill', id: 'preset-save-how' },
    opt('add', 'Add to its routes'),
    opt('replace', 'Replace its routes'),
  );
  const target = () => presetsIn(scopeIn.value).find((s) => s.id === intoIn.value);
  const fillInto = () => intoIn.replaceChildren(opt('', 'New preset'), ...presetsIn(scopeIn.value).map((s) => opt(s.id, s.name)));
  const paintInto = () => {
    const s = target();
    nameIn.disabled = !!s;
    howIn.disabled = !s;
    whyTip(nameIn, s ? 'The preset keeps its name.' : '');
    whyTip(howIn, s ? '' : 'Only for a preset that is there already.');
    nameIn.classList.remove('bl-input--invalid');
    setNote('');
  };
  let own = ''; // the name for a new preset, while Name shows the name of one that is there
  intoIn.addEventListener('change', () => {
    const s = target();
    if (!nameIn.disabled) own = nameIn.value;
    nameIn.value = s ? s.name : own;
    paintInto();
  });
  howIn.addEventListener('change', () => setNote(''));
  fillInto();
  paintInto();
  nameIn.addEventListener('input', () => {
    typed = true;
    nameIn.classList.remove('bl-input--invalid');
    setNote('');
  });
  scopeIn.addEventListener('change', () => {
    if (nameIn.disabled) nameIn.value = own;
    fillInto();
    paintInto();
    suggest();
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
        labeled('preset-save-scope', 'Save for', el('span', 'bl-select-wrap sode-presetsave__fill', scopeIn)),
        labeled('preset-save-into', 'Preset', el('span', 'bl-select-wrap sode-presetsave__fill', intoIn)),
        labeled('preset-save-how', 'Routes', el('span', 'bl-select-wrap sode-presetsave__fill', howIn)),
      ),
      ...planPreview(plan),
    ],
    foot: [btn('bl-btn--outline', 'Cancel', () => q.close(null), 'preset-save-cancel'), note, go],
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
    if (intoIn.value) return saveInto(scope);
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
      // A new preset goes on the strip at the end.
      const ref = presetRef(scope, id);
      const place = addToStrip(ref);
      q.close(s.name);
      const k = keyOfRef(ref);
      showResult('done', 'Preset saved', `${s.name}, for ${scopeLabel(scope)}${k ? `, on ${keyLabel(`alt+${k}`)}` : ''}.`);
      place.then((r) => {
        if (!r.ok) showResult('warn', 'Preset saved', `${s.name}, for ${scopeLabel(scope)}. ${NO_PLACE}`);
      });
    };
    if (scope === 'local') {
      if (!saveLocalPreset(s)) return setNote(STORAGE_FULL, true);
      return done();
    }
    saveIn(scope, next, done);
  }
  // Into the preset that Preset shows, as it is now: another page can have changed or removed it since the dialog opened.
  function saveInto(scope) {
    const was = target();
    if (!was) return setNote('This preset is not there now. Choose another one.', true);
    const got = intoPreset(was, items, howIn.value === 'replace');
    const next = got.err ? null : replacePreset(presetsIn(scope), got.preset, was.name);
    const bad = got.err || presetsProblem(next);
    if (bad) return setNote(bad, true);
    const done = () => {
      q.close(was.name);
      showResult(
        'done',
        'Preset saved',
        `${was.name}, for ${scopeLabel(scope)}. ${howIn.value === 'replace' ? 'Its routes were replaced.' : 'The routes were added.'}`,
      );
    };
    if (scope === 'local') {
      if (!saveLocalPreset(got.preset, was.name)) return setNote(STORAGE_FULL, true);
      return done();
    }
    saveIn(scope, next, done);
  }
  return q;
}
