// The Presets dialog: every preset in one place (docs/agents/presets.md, Presets dialog). The list with its search is on
// the left, the selected preset on the right. The list is in the person's strip order (striplist.js); a drag or
// Alt+Up/Down moves one. The preset shows Name and Save for, then its routes in the take Confirm's table
// (presetroutes.js), edited in place. One Add routes menu adds from the patch boxes, from History or as text
// (presetadders.js). The footer has Close, Delete, Duplicate, Item link, Send a copy, Save and Take. Save stays open.
// No press moves or resizes a button: each keeps its slot and is disabled while it has nothing to do.
// With unsaved changes, a move to another preset, New or a close warns once in the note; a second try discards them.
// The phone stacks it: the list, then the selected preset with Back. More, Ctrl+G, the Broken banner's Edit, an Item link
// and the Palette open it with the bus event 'presetsOpen'. 'openPresetEditor' opens it on one preset of another user's
// profile (editortargets.js), with no list.

import { el, on, emit, icon, nameProblem, setTip, whyTip, commitLook, loadingLook } from './core.js';
import { btn, emptyBox, labeled } from './formbits.js';
import { chord, listStep, keyLabel } from './keys.js';
import { parseLevels } from './levelview.js';
import { presetPlan, planBlocked, planTakes } from './plans.js';
import { takeWord } from './gridpanelphone.js';
import { fire, fillBoxes } from './presets.js';
import { globalSaver, profileSaver, scopeWriter } from './globalsave.js';
import { profileName, editTarget } from './profile.js';
import { browserPresets, profilePresets } from './editortargets.js';
import { layout, onLayout } from './layout.js';
import { modal } from './modal.js';
import { itemLinkBox } from './itemlinkview.js';
import { NAME_MAX } from './exportfmt.js';
import { scopeLabel, scopeOptions, presetScope } from './scopes.js';
import { carryNames, newPresetId } from './presetref.js';
import { presetRef } from './presetref.js';
import { stripOrder, keyOfRef, moveOnStrip, addToStrip, movedTo, NO_PLACE } from './presetorder.js';
import { stripList } from './striplist.js';
import { statusBadge, presetStatus } from './brokenview.js';
import { inboxUser } from './inbox.js';
import { sendCopy } from './sendcopy.js';
import { focusBox, giveFocus } from './dialogkeys.js';
import { menuButton } from './menubutton.js';
import { routesView } from './presetroutes.js';
import { presetAdders } from './presetadders.js';
import { suggestName } from './presetsaverules.js';
import { freeName, unsavedGate, listMove, presetRows, NEW_NAME } from './presetdialogrules.js';
import {
  allPresets,
  presetNamesRead,
  presetsIn,
  findPreset,
  normPreset,
  storedPreset,
  presetProblem,
  presetsProblem,
  replacePreset,
  saveLocalPreset,
  deleteLocalPreset,
  saved,
  rankPresets,
} from './presetstore.js';
import { STORAGE_FULL } from './store.js';
import { guardNext } from './pressguard.js';

const UNSAVED = 'Unsaved changes. Do it again to discard them, or Save.';
const READ_ONLY = 'Only a Trusted user or an Administrator can change a preset for Everyone. Duplicate makes a copy that you can change.';

let role = '';
on('access', (a) => {
  role = a.role || '';
  if (open) paint();
});

// The list: New, the search and the presets.
const newBtn = btn('sode-presets__new', [icon('plus'), 'New preset'], () => newPreset(), 'presets-new');
const search = el('input', {
  class: 'bl-input',
  id: 'presets-search',
  type: 'search',
  placeholder: 'Search presets',
  autocomplete: 'off',
  spellcheck: false,
  'aria-label': 'Search presets',
  role: 'combobox',
  'aria-controls': 'presets-list',
  'aria-expanded': 'true',
  'aria-autocomplete': 'list',
});
const listEl = el('div', { class: 'sode-presets__list', id: 'presets-list', role: 'listbox', 'aria-label': 'Presets' });
const side = el('div', 'sode-presets__side', newBtn, search, listEl);
const strip = stripList({
  listEl,
  idPrefix: 'presets-opt-',
  pick: (ref) => {
    const r = shownRows.find((x) => x.ref === ref);
    if (r) pickRow(r);
    if (search.offsetParent && !dialog.contains(document.activeElement)) search.focus({ preventScroll: true });
  },
  move: (from, to) =>
    moveOnStrip(from, to).then((r) => {
      if (!r.ok && open) setNote(r.err, true);
    }),
});

// The selected preset.
const backBtn = btn('bl-btn--ghost sode-presets__back', [icon('chevron-left'), 'Back'], () => showView('list'), 'presets-back');
const nameIn = el('input', { class: 'bl-input', id: 'presets-name', maxLength: NAME_MAX, autocomplete: 'off', spellcheck: false });
const scopeIn = el('select', { class: 'bl-select', id: 'presets-scope' });
const scopeOpts = () => scopeOptions(!!profileName()).map(([id, label]) => new Option(label, id));
const startScope = () => presetScope(!!profileName());
scopeIn.append(...scopeOpts());
const scopeWrap = labeled('presets-scope', 'Save for', el('span', 'bl-select-wrap', scopeIn));
const fields = el('div', 'sode__filters-set sode-presets__fields', labeled('presets-name', 'Name', nameIn), scopeWrap);
const noteEl = el('span', { class: 'bl-hint sode__hint sode-presets__note', id: 'presets-note', 'aria-live': 'polite' });
const routes = routesView({ note: setNote, changed: () => routesChanged(), readOnly: () => readOnly() });
const adders = presetAdders({
  label: () => cur?.name || '',
  items: () => routes.items(),
  add: (items) => routes.add(items),
  hide: () => dlg.hide(),
  // The session ended: the dialog comes back, if it is still open. false: it is closed.
  show() {
    if (!open) return false;
    dlg.show();
    focusBox(dialog);
    return true;
  },
  note: setNote,
});
const addMenu = menuButton(
  'Add routes',
  [
    { id: 'boxes', text: 'From patch boxes…', run: () => adders.fromBoxes() },
    { id: 'history', text: 'From History…', run: () => adders.fromHistory() },
    { id: 'type', text: 'Type a route', run: () => routes.addTyped() },
  ],
  { cls: 'sode-presets__add' },
);
addMenu.button.id = 'presets-add';
const linkUI = itemLinkBox();
const emptyMain = emptyBox('bl-panel sode-presets__none', 'No presets yet', 'Press New preset.');
const editBox = el(
  'div',
  'sode-presets__preset',
  fields,
  el('div', 'sode-presets__tools', addMenu.wrap),
  el('div', 'sode-presets__scroll', routes.node, linkUI.box),
);
const main = el('div', 'sode-presets__main', backBtn, emptyMain, editBox);
const more = el('div', { class: 'sode-presets__more', 'data-density': '3' });

// The footer.
const delBtn = btn('bl-btn--danger sode-presets__delete', 'Delete', () => deleteClick(), 'presets-delete');
const dupBtn = btn('', 'Duplicate', () => duplicate(), 'presets-duplicate');
setTip(dupBtn, 'Save a copy for you, with the routes shown here');
// Only presets on the server have an Item link: a This browser preset is in no other browser.
const linkBtn = btn('', 'Item link', () => cur?.id && linkUI.showPreset(cur.id), 'presets-link');
const sendBtn = btn(
  '',
  'Send a copy…',
  () => {
    const p = savedCur();
    if (p) sendCopy({ presets: [p] }, p.name);
  },
  'presets-send',
);
const closeBtn = btn('bl-btn--outline', 'Close', () => close(), 'presets-close');
// Amber is Take's alone here (owner): Save sends nothing. The Not saved badge and the note say what is unsaved.
const takeBtn = btn('sode-presets__take', 'Take', () => takeSel(false), 'presets-take');
commitLook(takeBtn, true);
const saveBtn = btn('bl-btn--async', 'Save', () => save(), 'presets-save');

const dlg = modal({
  titleId: 'presets-title',
  docs: 'presets',
  title: 'Presets',
  cls: 'bl-modal--lg sode-presets',
  rootId: 'presets',
  body: el('div', 'bl-modal__body sode-presets__body', side, main),
  foot: [noteEl, closeBtn, delBtn, dupBtn, linkBtn, sendBtn, saveBtn, takeBtn],
  onEsc() {
    if (search.value && target.own) {
      search.value = '';
      drawList();
      search.focus();
    } else close();
  },
  describedBy: 'presets-note',
});
const { dialog, title: titleEl } = dlg;
// A phone's footer has Close, Save and Take only, in reach of a thumb. The other actions are under the preset's routes.
function placeActs() {
  const acts = [delBtn, dupBtn, linkBtn, sendBtn];
  if (layout() === 'phone') {
    more.append(...acts);
    editBox.append(more);
  } else {
    saveBtn.before(...acts);
    more.remove();
  }
  if (open) drawList();
}

const saver = globalSaver({
  t: 'presets',
  resultT: 'presetsResult',
  setNote,
  isOpen: () => open,
  failTitle: 'Preset not saved',
  render: () => paint(),
});
const profSaver = profileSaver({ setNote, isOpen: () => open, failTitle: 'Preset not saved', render: () => paint() });
const browser = browserPresets({
  list: (scope) => presetsIn(scope),
  note: () => '',
  save: saveHere,
  onClose() {
    profSaver.close();
    saver.close();
  },
});
let target = browser;
const tgtSaver = profileSaver({
  target: () => target.edit,
  setNote,
  isOpen: () => open && !!target.edit,
  failTitle: 'Preset not saved',
  render: () => paint(),
});
const { saveIn, removeIn } = scopeWriter({
  global: saver,
  user: profSaver,
  target: () => target.saver,
  key: 'presets',
  listOf: (scope) => presetsIn(scope).map(saved),
  same: (a, b) => a.toLowerCase() === b.toLowerCase(),
  dropLocal: deleteLocalPreset,
  setNote,
});

let open = false,
  back = null;
// cur: the preset on the right, or null. id stays through a rename and a move. from is where it is saved ('' while
// new), and scope is what Save for says. old is its saved name, was its saved items (for carryNames), broken its marks.
let cur = null;
let dirty = false,
  deleting = false,
  // The name of a new preset follows its routes until the person types one.
  named = false;
const gate = unsavedGate();
let shownRows = [];

function setNote(text, error = false) {
  noteEl.textContent = text;
  noteEl.classList.toggle('sode__error-text', error);
}
const touch = () => {
  dirty = true;
  deleting = false;
  gate.edited();
  paint();
};
const busy = () => saver.busy() || profSaver.busy() || tgtSaver.busy();
const savedCur = () => (cur?.old ? findPreset(cur.from, cur.old) : null);
const canGlobal = () => role === 'administrator' || role === 'trusted';
// An Everyone preset is read-only below a Trusted user (the server refuses the save).
const readOnly = () => !!cur && target.own && cur.from === 'global' && !canGlobal();
const keyOf = (s) => keyOfRef(presetRef(s.scope, s.id));
const isNew = () => !!cur && !cur.old;
const selRef = () => (!cur ? '' : isNew() ? 'new' : `${cur.from}:${cur.id}`);

// --- The list ---------------------------------------------------------------------------------------------------

function drawList() {
  const searching = !!search.value.trim();
  const ranked = rankPresets(allPresets(), search.value);
  shownRows = presetRows(ranked, { keyOf, order: stripOrder(), searching }).map((r) => ({ ...r, s: ranked.find((x) => x.scope === r.scope && x.id === r.id) }));
  if (isNew()) shownRows.unshift({ ref: 'new', key: 0, name: cur.name || NEW_NAME, scope: cur.scope, draft: true });
  const at = selRef();
  const row = strip.draw(
    shownRows.map((r) => ({
      ref: r.ref,
      draft: r.draft,
      body: [
        r.draft ? '' : el('span', 'sode-presets__key', r.key ? el('kbd', { 'aria-label': keyLabel(`alt+${r.key}`) }, String(r.key)) : ''),
        el('strong', `${layout() === 'phone' ? '' : 'bl-truncate '}sode-presets__name`, r.name),
        r.draft ? el('span', 'bl-badge sode-presets__badge', 'Not saved') : statusBadge(presetStatus(r.s).status) || '',
        el('span', 'bl-menu__hint sode-presets__scope', scopeLabel(r.scope)),
      ],
    })),
    at,
    !searching,
  );
  if (!shownRows.length && allPresets().length) listEl.append(el('p', 'bl-hint sode__hint sode-presets__nomatch', 'No preset matches.'));
  if (row) {
    search.setAttribute('aria-activedescendant', row.id);
    row.scrollIntoView({ block: 'nearest' });
  } else search.removeAttribute('aria-activedescendant');
}

// The first try to leave unsaved changes.
function warnUnsaved() {
  guardNext();
  setNote(UNSAVED, true);
}

function pickRow(r) {
  if (r.ref === selRef()) return showView('preset');
  if (!gate.pass(dirty)) return warnUnsaved();
  load(r.s);
  showView('preset');
}

function moveSel(step) {
  if (!shownRows.length) return;
  const at = shownRows.findIndex((r) => r.ref === selRef());
  const r = shownRows[listMove(at, step, shownRows.length)];
  if (r.ref === selRef()) return;
  if (!gate.pass(dirty)) return warnUnsaved();
  if (r.draft) return;
  load(r.s);
}

// Enter takes the selected preset through the take Confirm; Shift+Enter fills the boxes. Each closes the dialog.
function takeSel(fill) {
  const p = savedCur();
  if (!p) return setNote(isNew() ? 'Save the preset first.' : 'Select a preset first.', true);
  if (!gate.pass(dirty)) return warnUnsaved();
  closeNow();
  if (fill) fillBoxes(p.scope, p.name);
  else fire(p.scope, p.name);
}

// Take counts the routes that it would send now.
function paintTakes() {
  const p = savedCur();
  const plan = p && presetNamesRead(p) && presetPlan(p, parseLevels('') || []);
  takeBtn.textContent = takeWord(plan ? planTakes(plan, planBlocked(plan).prot) : 0);
}

// The search keeps focus; the list moves under it (combobox with listbox).
// A press on a row that moves must not stop its drag, so that row gives focus back to the search after the click.
listEl.addEventListener('mousedown', (e) => {
  if (!e.target.closest('button, [draggable="true"]')) e.preventDefault();
});
search.addEventListener('input', () => {
  // A clean preset follows the search to its first match; unsaved changes keep theirs.
  drawList();
  const first = shownRows.find((r) => !r.draft);
  if (first && !dirty && first.ref !== selRef()) load(first.s);
});
side.addEventListener('keydown', (e) => {
  const c = chord(e);
  // Alt+Up/Down moves the selected preset.
  if ((c === 'alt+up' || c === 'alt+down') && strip.nudge(selRef(), c === 'alt+up' ? -1 : 1, !search.value.trim())) {
    e.preventDefault();
    return;
  }
  const step = { down: 1, up: -1 }[c] || listStep(e);
  if (step) {
    e.preventDefault();
    moveSel(step);
  } else if ((c === 'enter' || c === 'shift+enter') && e.target === search && !e.isComposing) {
    e.preventDefault();
    takeSel(c === 'shift+enter');
  }
});
// Enter in the Name field saves.
nameIn.addEventListener('keydown', (e) => {
  if (e.key === 'Enter' && !e.isComposing) {
    e.preventDefault();
    if (dirty) save();
  }
});

// --- The selected preset --------------------------------------------------------------------------------------------

function load(s) {
  linkUI.box.hidden = true;
  deleting = false;
  dirty = false;
  named = !!s;
  cur = s ? { id: s.id, scope: s.scope, from: s.scope, old: s.name, name: s.name, was: s.items, broken: s.broken || [] } : null;
  if (cur) {
    nameIn.value = cur.name;
    scopeIn.replaceChildren(...scopeOpts());
    scopeIn.value = [...scopeIn.options].some((o) => o.value === cur.scope) ? cur.scope : 'local';
    routes.set(s.items, cur);
  }
  setNote(cur && readOnly() ? READ_ONLY : '');
  paint();
}

// New: an empty preset on Mine, and the Add routes menu open.
function newPreset() {
  if (!gate.pass(dirty)) return warnUnsaved();
  const scope = startScope();
  const id = newPresetId();
  cur = {
    id,
    scope,
    from: '',
    old: '',
    name: freeName(
      NEW_NAME,
      presetsIn(scope).map((s) => s.name),
    ),
    was: [],
    broken: [],
  };
  dirty = false;
  named = false;
  deleting = false;
  linkUI.box.hidden = true;
  nameIn.value = cur.name;
  scopeIn.replaceChildren(...scopeOpts());
  scopeIn.value = scope;
  routes.set([], cur);
  setNote('');
  showView('preset');
  paint();
  addMenu.open(0);
}

// A new preset is named after its routes (suggestName), until a name is typed.
function routesChanged() {
  if (isNew() && !named) {
    const items = routes.items();
    const taken = presetsIn(cur.scope).map((s) => s.name);
    cur.name = items.length ? suggestName(presetPlan({ ...cur, items }, parseLevels('') || []), taken) : freeName(NEW_NAME, taken);
    nameIn.value = cur.name;
    routes.setName(cur.name);
  }
  touch();
}

nameIn.addEventListener('input', () => {
  cur.name = nameIn.value;
  named = true;
  routes.setName(cur.name);
  touch();
  setNote('');
});
scopeIn.addEventListener('change', () => {
  cur.scope = scopeIn.value;
  touch();
  setNote(isNew() || cur.scope === cur.from ? '' : `Save moves it from ${scopeLabel(cur.from)} to ${scopeLabel(cur.scope)}.`);
});

// What shows, and what is on, follows cur, the Rights and the target.
function paint() {
  if (!open) return;
  const own = target.own;
  const has = !!cur;
  const ro = readOnly();
  dialog.dataset.mode = own ? 'own' : 'profile';
  side.hidden = !own;
  emptyMain.hidden = has;
  editBox.hidden = !has;
  titleEl.textContent = own ? 'Presets' : target.title;
  scopeWrap.hidden = !own;
  for (const c of [nameIn, scopeIn, addMenu.button]) {
    c.disabled = ro;
    whyTip(c, ro ? READ_ONLY : '');
  }
  const onServer = has && !isNew() && (cur.from === 'global' || cur.from === 'user');
  // Only the target and the sign-in hide a button, since no press here changes them.
  for (const b of [delBtn, dupBtn, linkBtn, takeBtn]) b.hidden = !own;
  sendBtn.hidden = !own || !inboxUser();
  const none = !has ? 'Select a preset first.' : isNew() ? 'Save the preset first.' : '';
  const off = (b, why) => {
    b.disabled = !!why;
    whyTip(b, why);
  };
  off(delBtn, none || (ro ? READ_ONLY : ''));
  delBtn.textContent = deleting ? 'Confirm delete' : 'Delete';
  off(dupBtn, none);
  off(linkBtn, none || (onServer ? '' : 'Only a preset for Everyone or Me has an Item link.'));
  off(sendBtn, none);
  off(takeBtn, none);
  paintTakes();
  commitLook(takeBtn);
  const b = busy();
  saveBtn.disabled = !has || ro || b || !dirty;
  loadingLook(saveBtn, b);
  if (own) drawList();
}

// Phone: the list or the preset. The desktop shows both.
function showView(v) {
  dialog.dataset.view = v;
  if (v === 'list') search.focus({ preventScroll: true });
}

// --- Save, Duplicate, Delete ------------------------------------------------------------------------------------------

// The preset as name, in list: { s, next } or { err }. dupes: names it must not have; replace: the entry it overwrites.
function build(name, list, { dupes, old, replace, id = cur.id }) {
  if (!routes.apply()) return { err: noteEl.textContent || 'A row does not read as a route.' };
  const s = normPreset({ id, name, items: carryNames(routes.items(), cur.was) });
  const err = nameProblem(s.name, dupes, { noun: 'preset', old }) || presetProblem(s);
  if (err) return { err };
  const next = replacePreset(list, s, replace);
  const tooMuch = presetsProblem(next);
  return tooMuch ? { err: tooMuch } : { s, next };
}

function save() {
  if (!cur || busy() || readOnly()) return;
  const moving = !isNew() && cur.scope !== cur.from;
  const list = target.list(cur.scope);
  const old = moving ? '' : cur.old;
  const b = build(cur.name, list, { dupes: list.map((x) => x.name), old, replace: old });
  if (b.err) return setNote(b.err, true);
  target.save(b, moving);
}

// Saves the built preset into This browser, Everyone's or Me, and moves it when the scope changed. It stays open.
function saveHere(b, moving) {
  const from = cur.from,
    was = cur.old,
    to = cur.scope,
    fresh = !was,
    id = cur.id;
  // Copy first, remove after: a refused or lost save never loses the preset.
  const landed = () => {
    if (!moving) return finish();
    removeIn(from, was, finish);
  };
  const finish = () => {
    const place = moving ? movedTo(presetRef(from, id), presetRef(to, id)) : fresh ? addToStrip(presetRef(to, id)) : null;
    dirty = false;
    const now = presetsIn(to).find((s) => s.id === id) || findPreset(to, b.s.name);
    if (now && cur?.id === id) load(now);
    setNote(`Saved for ${scopeLabel(to)}.`);
    // The preset is saved, so only its place on the strip can fail now.
    place?.then((r) => {
      if (!r.ok && open && cur?.id === id) setNote(`Saved for ${scopeLabel(to)}. ${NO_PLACE}`, true);
    });
  };
  if (to === 'local') {
    if (!saveLocalPreset(b.s, moving ? '' : cur.old)) return setNote(STORAGE_FULL, true);
    return landed();
  }
  saveIn(to, b.next, landed);
}

// Another user's profile: the dialog closes when the save lands.
function saveThere(b) {
  saveIn(cur.scope, b.next, () => {
    dirty = false;
    closeNow();
  });
}

// Duplicate: a copy named "<name> 2" on Mine, with the routes shown here. The preset keeps what it had saved.
function duplicate() {
  if (!cur || busy()) return;
  const dest = startScope();
  const list = presetsIn(dest);
  const name = freeName(
    cur.name || NEW_NAME,
    list.map((x) => x.name),
    2,
  );
  const id = newPresetId();
  const b = build(name, list, { dupes: list.map((x) => x.name), id });
  if (b.err) return setNote(b.err, true);
  const landed = () => {
    const now = presetsIn(dest).find((s) => s.id === id) || findPreset(dest, name);
    dirty = false;
    if (now) load(now);
    setNote(`Saved a copy for ${scopeLabel(dest)}: ${name}.`);
  };
  if (dest === 'local') {
    if (!saveLocalPreset(b.s)) return setNote(STORAGE_FULL, true);
    return landed();
  }
  saveIn(dest, b.next, landed);
}

function deleteClick() {
  if (!cur?.old || readOnly()) return;
  if (!deleting) {
    guardNext();
    deleting = true;
    paint();
    return;
  }
  deleting = false;
  const name = cur.old;
  removeIn(cur.from, name, () => {
    dirty = false;
    selectFirst();
    setNote(`Deleted ${name}.`);
  });
}

// The first row of the list.
function firstPreset() {
  const r = presetRows(allPresets(), { keyOf, order: stripOrder(), searching: false })[0];
  return (r && allPresets().find((x) => x.scope === r.scope && x.id === r.id)) || null;
}

function selectFirst() {
  load(firstPreset());
}

// --- Open and close ---------------------------------------------------------------------------------------------------

// at: { scope, id } or { scope, name } selects that preset; else the first.
function openDialog(at = null) {
  if (open) {
    if (!at) return;
    const s = findAt(at);
    if (s && gate.pass(dirty)) load(s);
    return;
  }
  back = document.activeElement;
  target = browser;
  open = true;
  search.value = '';
  const s = at && findAt(at);
  load(s || firstPreset());
  showView(s ? 'preset' : 'list');
  dlg.show();
  search.focus();
}
const findAt = (at) => (at.id ? allPresets().find((s) => s.scope === at.scope && s.id === at.id) : at.name ? findPreset(at.scope, at.name) : null);

function close() {
  if (!gate.pass(dirty)) return warnUnsaved();
  closeNow();
}

function closeNow() {
  if (!open) return;
  open = false;
  addMenu.close(false);
  dlg.hide();
  target.close();
  target = browser;
  dirty = false;
  // A save draws the strip again, with a new More.
  giveFocus(back?.isConnected ? back : [...document.querySelectorAll('.sode__presets-all')].find((n) => n.offsetParent));
}

on('presetsOpen', (at) => openDialog(at || null));
on('editPresetAt', (m) => openDialog({ scope: m.scope, id: m.id, name: m.name }));
on('openPresetEditor', (m) => {
  const t = editTarget(m, 'presets');
  if (!t) return;
  if (open) closeNow();
  target = profilePresets(t, { save: saveThere, saver: tgtSaver });
  back = document.activeElement;
  open = true;
  const found = t.found ? { scope: 'user', ...storedPreset(t.found) } : null;
  if (found) load(found);
  else {
    cur = { id: newPresetId(), scope: 'user', from: '', old: '', name: '', was: [], broken: [] };
    nameIn.value = '';
    named = true;
    dirty = false;
    routes.set([], cur);
    setNote('');
    paint();
  }
  showView('preset');
  dlg.show();
  focusBox(dialog);
});

// The lists changed: the list redraws. A clean preset shows what is saved now; one that is gone gives way to the first.
function listsChanged() {
  if (!open || !target.own) return;
  // Opened before the lists came: the first preset.
  if (!cur) return selectFirst();
  if (cur && !isNew() && !dirty && !routes.editing()) {
    const now = allPresets().find((s) => s.scope === cur.from && s.id === cur.id);
    if (!now) return selectFirst();
    if (JSON.stringify(saved(now)) !== JSON.stringify(saved({ ...cur, name: cur.old, items: routes.items() }))) {
      const note = noteEl.textContent;
      load(now);
      setNote(note);
      return;
    }
  }
  paint();
}
for (const ev of ['presets', 'profile', 'presetOrder']) on(ev, listsChanged);

// A lock closes the dialog without the unsaved-changes warning (the page is covered).
// The Palette does not open over unsaved edits.
on('unsavedAsk', (a) => {
  if (open && dirty) a.unsaved = true;
});
on('tally', () => open && paintTakes());
on('locking', () => {
  if (open) closeNow();
});

// For a test and the Palette: open the dialog on a preset by name.
export const openPresets = (scope = '', name = '') => emit('presetsOpen', scope ? { scope, name } : null);

placeActs();
onLayout(placeActs);
