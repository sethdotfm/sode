// Profile dialog (bus 'openProfile' {name}). Edit and Add open the Filters dialog or the preset editor on this Profile; 'profileSaved' redraws.
// A user's own Profile comes from profile.js; another's from fetchProfile (a Trusted user or higher).

import { el, S, on, emit, sentence } from './core.js';
import { btn, emptyBox } from './formbits.js';
import { trusted } from './trusted.js';
import { modal } from './modal.js';
import { fetchProfile, saveProfile, profile, profileName } from './profile.js';
import { prefFields, prefsWith, withParts, setSummary, presetSummary, without, canSeeProfiles, PROFILE_NOTICE } from './profilesrules.js';
import { focusBox } from './dialogkeys.js';
import { tone } from './tones.js';
import { guardNext } from './pressguard.js';

const err = el('div', { class: tone('error', 'note'), role: 'alert', hidden: true });
const note = el('span', { class: 'bl-hint sode__hint', role: 'status', 'aria-live': 'polite' });
const body = el('div', 'sode__profiles-body');
// Own profile only. paint() keeps it in body, so #account-broken stays in the page for brokencount.js between opens.
const brokenBox = el('div', { class: 'sode__broken-count', id: 'account-broken', hidden: true });
const swapBtn = btn('', 'Swap…', () => emit('openSwap', { mine: true }));
swapBtn.setAttribute('aria-haspopup', 'dialog');
const mineSec = el(
  'section',
  { class: 'sode__profiles-sec', hidden: true },
  el('h3', 'bl-section__title sode__profiles-h', 'Broken and Name moved'),
  brokenBox,
  el('div', 'sode__profiles-swap', swapBtn),
);
body.append(mineSec);
const dlg = modal({
  titleId: 'profiles-title',
  docs: 'profiles',
  title: 'Profile',
  cls: 'bl-modal--lg sode__filters sode__profiles-dlg',
  body: [body, err],
  foot: [note, btn('bl-btn--outline', 'Close', () => closeDialog())],
  onEsc() {
    if (armed) armed();
    else closeDialog();
  },
});
const { title, dialog } = dlg;

let isOpen = false;
let back = null;
let who = ''; // the user shown.
let prof = null; // their profile, as last read.
let token = 0; // answers to an older read are ignored.
let armed = null; // turns off the Remove that waits for its second press.
let saving = 0; // this dialog's own saves in flight

const own = () => !!who && who === profileName();
const setNote = (t) => {
  note.textContent = t;
};
function fail(text) {
  err.textContent = sentence(text);
  err.hidden = false;
}

function line(kind, i, name, summary) {
  const editEv = kind === 'filterSets' ? 'openFilterEditor' : 'openPresetEditor';
  const text = el('span', 'sode__profiles-item', el('strong', null, name), el('span', 'bl-hint sode__hint', summary));
  const ed = btn('bl-btn--sm', 'Edit', () => emit(editEv, { user: who, name, profile: prof }));
  const rm = btn('bl-btn--ghost bl-btn--sm sode__two-press', 'Remove', () => {
    // The next row's Remove can come under the pointer too.
    guardNext();
    if (armed === disarm) return doRemove(kind, i);
    armed?.();
    armed = disarm;
    look(true);
  });
  // Edit keeps its place, off, so the second press finds Confirm remove where the first one was.
  const look = (on) => {
    ed.disabled = on;
    rm.textContent = on ? 'Confirm remove' : 'Remove';
    rm.setAttribute('aria-label', `${rm.textContent} ${name}`);
    rm.classList.toggle('bl-btn--danger', on);
    rm.classList.toggle('bl-btn--ghost', !on);
  };
  const disarm = () => {
    armed = null;
    look(false);
  };
  look(false);
  rm.addEventListener('blur', () => armed === disarm && disarm());
  ed.setAttribute('aria-label', `Edit ${name}`);
  return el('li', 'bl-panel sode__profiles-row', text, ed, rm);
}

function prefLine(f) {
  const id = `profiles-pref-${f.key}`;
  const sel = el('select', 'bl-select');
  sel.id = id;
  for (const [v, t] of f.options) {
    const o = el('option', null, t);
    o.value = v;
    sel.append(o);
  }
  sel.value = f.value;
  sel.addEventListener('change', () => doSave({ prefs: prefsWith(prof.prefs, f.key, sel.value) }, 'Saved.'));
  const lab = el('label', null, f.label);
  lab.htmlFor = id;
  return el('div', 'bl-field sode__field', lab, el('span', 'bl-select-wrap', sel));
}

function listSection(heading, rows, empty, addText, ev) {
  const add = btn('', addText, () => emit(ev, { user: who, profile: prof }));
  return el(
    'section',
    'sode__profiles-sec',
    el('h3', 'bl-section__title sode__profiles-h', heading),
    rows.length ? el('ul', 'sode__profiles-list', ...rows) : emptyBox('sode__empty', empty, `Press ${addText} to make one.`),
    el('div', null, add),
  );
}

function paint() {
  armed = null;
  mineSec.hidden = !prof || !own();
  title.textContent = who ? `Profile: ${who}` : 'Profile';
  if (!prof) {
    body.replaceChildren(el('p', 'bl-hint sode__hint', `Reading ${who}'s profile…`), mineSec);
    return;
  }
  body.replaceChildren(
    el('p', 'bl-note', PROFILE_NOTICE),
    el(
      'section',
      'sode__profiles-sec sode__profiles-sec--prefs',
      el('h3', 'bl-section__title sode__profiles-h', 'User defaults'),
      el('p', 'bl-hint sode__hint', "Not set: Everyone's default applies."),
      el('div', 'bl-fields sode__fields', ...prefFields(prof.prefs).map(prefLine)),
    ),
    listSection(
      'Presets',
      prof.presets.map((p, i) => line('presets', i, String(p.name), presetSummary(p))),
      'No presets saved',
      'Add preset',
      'openPresetEditor',
    ),
    listSection(
      'Filter sets',
      prof.filterSets.map((s, i) => line('filterSets', i, String(s.name), setSummary(s))),
      'No filter sets saved',
      'Add filter set',
      'openFilterEditor',
    ),
    mineSec,
  );
}

async function load(name) {
  const mine = ++token;
  who = name;
  err.hidden = true;
  setNote('');
  if (own()) {
    // the cached copy, no round trip
    prof = profile();
    return paint();
  }
  prof = null;
  paint();
  const r = await fetchProfile(name);
  if (mine !== token || !isOpen) return;
  if (!r.ok) {
    fail(r.err || 'Profile not read.');
    return paint();
  }
  prof = r.profile;
  paint();
}

async function doSave(parts, done) {
  if (!prof) return;
  const mine = ++token;
  err.hidden = true;
  setNote('');
  // Apply now: a second change before this answer must build on it (only the latest answer is shown).
  const name = who;
  prof = withParts(prof, parts);
  saving++;
  const r = await saveProfile(parts, name).finally(() => {
    saving--;
  });
  if (mine !== token || !isOpen) return;
  if (!r.ok) {
    fail(r.err || 'Profile not saved.');
    if (own()) {
      prof = profile();
      return paint();
    }
    paint();
    return load(name).then(() => fail(r.err || 'Profile not saved.'));
  }
  prof = own() ? profile() : prof;
  setNote(done);
  paint();
}
const doRemove = (kind, i) => doSave({ [kind]: without(prof[kind], i) }, 'Removed.');

function openDialog(name) {
  if (!name) return;
  if (!isOpen) back = document.activeElement;
  isOpen = true;
  dlg.show();
  load(name);
  focusBox(dialog);
}

function closeDialog() {
  isOpen = false;
  token++;
  who = '';
  prof = null;
  armed = null;
  dlg.hide();
  if (back?.isConnected) back.focus();
}

on('openProfile', (m) => openDialog(String(m?.name || '')));
// An editor saved into this profile; this dialog's own saves are skipped.
on('profileSaved', (m) => {
  if (!isOpen || m?.name !== who || saving) return;
  err.hidden = true;
  if (own()) {
    prof = profile();
    setNote('Saved.');
    return paint();
  }
  load(who).then(() => setNote('Saved.'));
});
on('swapDone', (n) => {
  if (isOpen && own()) setNote(`Swap changed ${n} ${n === 1 ? 'item' : 'items'}.`);
});
on('locking', () => {
  if (isOpen) closeDialog();
});
on('profile', () => {
  if (isOpen && own()) {
    prof = profile();
    paint();
  }
});
for (const ev of ['access', 'conn', 'hello']) {
  on(ev, () => {
    if (isOpen && !own() && (!S.userNames?.includes(who) || !canSeeProfiles(S.userNames, trusted()))) closeDialog();
  });
}
