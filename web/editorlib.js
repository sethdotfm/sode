// Tiles draw through the panel's createArt, so their blob URLs go when the panel does.
import { el, on, S, setTip, whyTip } from './core.js';
import { btn, emptyBox } from './formbits.js';
import { modal } from './modal.js';
import { sessionFetch, jsonCall } from './sessionkey.js';
import { prepareArt } from './artcompress.js';
import { artImage } from './panelview.js';
import { churnKey, lockoutMs } from './lockrules.js';
import { isLetter } from './keys.js';
import { libNameOf, libNameProblem, libDeleteText, libRescanText, pickerSections, LIB_TYPES } from './iconlibrules.js';

const send = jsonCall(sessionFetch, { down: 'Sode did not answer, so the icon was not uploaded.', failed: (s) => `The icon was not uploaded (${s}).` });
const read = jsonCall(sessionFetch, { down: 'Sode did not answer, so the Icon library was not read.', failed: (s) => `The Icon library was not read (${s}).` });
const change = jsonCall(sessionFetch, {
  down: 'Sode did not answer, so the Icon library was not changed.',
  failed: (s) => `The Icon library was not changed (${s}).`,
});

let trusted = false;
const repaints = new Set();
on('access', (a) => {
  trusted = !!a.trusted && !!a.user;
  for (const fn of repaints) fn();
});

// The body is JSON; readAsDataURL, since spreading 2 MB into btoa throws.
const base64 = (blob) =>
  new Promise((done, fail) => {
    const r = new FileReader();
    r.onload = () => done(String(r.result).slice(String(r.result).indexOf(',') + 1));
    r.onerror = () => fail(new Error('The file could not be read.'));
    r.readAsDataURL(blob);
  });

// set(value) picks for the cell; gone() says a delete happened. update(value) repaints; filter(text) applies the
// picker's search.
export function createLibSection({ ed, set, gone = () => {} }) {
  let icons = [];
  let text = '';
  let value = '';
  let drawnWith; // the createArt the tiles were drawn with
  const grid = el('div', 'sode-side__icons sode-side__lib');
  grid.id = 'ed-lib-icons';
  grid.setAttribute('role', 'group');
  grid.setAttribute('aria-label', 'Uploaded icons');
  // The dialog's own tiles choose the icon to rename or delete.
  const chooseGrid = el('div', 'sode-side__icons sode-side__lib');
  chooseGrid.id = 'ed-lib-manage-icons';
  chooseGrid.setAttribute('role', 'group');
  chooseGrid.setAttribute('aria-label', 'Icons to rename or delete');
  const empty = el('div');
  const note = el('p', 'bl-hint sode__hint');
  note.setAttribute('role', 'status');
  const name = el('input', 'bl-input sode-side__find');
  name.id = 'ed-lib-name';
  name.autocomplete = 'off';
  name.placeholder = 'Icon name';
  name.setAttribute('aria-label', 'Name for the uploaded icon');
  const file = el('input');
  file.type = 'file';
  file.accept = LIB_TYPES.join(',');
  file.hidden = true;
  // Full size, as high as the name box beside it.
  const up = btn('', 'Upload', () => file.click());
  up.id = 'ed-lib-upload';

  let chosen = ''; // the icon id Rename and Delete act on
  let confirming = null; // {key, ready, lock, go}
  const rescan = btn('bl-btn--ghost bl-btn--sm', 'Rescan', () => doRescan());
  rescan.id = 'ed-lib-rescan';
  setTip(rescan, 'Add the files in icons/drop-in beside the config');
  const rename = el('input', 'bl-input sode-side__find');
  rename.id = 'ed-lib-rename-name';
  rename.autocomplete = 'off';
  rename.setAttribute('aria-label', 'New name for the icon');
  const renameBtn = btn('', 'Rename', () => doRename());
  renameBtn.id = 'ed-lib-rename';
  const del = btn('', 'Delete', () => askDelete());
  del.id = 'ed-lib-delete';
  const manageRow = el('div', 'sode-side__row', rename, renameBtn, del);
  const manageSec = el('div', 'sode-side__lib-sec', el('span', 'bl-label sode-side__col-h', 'Rename or delete'), chooseGrid, manageRow);
  const confirmBox = el('div', 'bl-panel sode-side__lib-confirm');
  confirmBox.id = 'ed-lib-confirm';
  confirmBox.tabIndex = -1;
  confirmBox.hidden = true;
  // Stopped here so the letter, Enter or Esc never reach the grid's keys or the picker.
  confirmBox.addEventListener('keydown', (e) => {
    if (!confirming || e.ctrlKey || e.metaKey || e.altKey) return;
    if (e.key === 'Escape') cancelAsk();
    else if (isLetter(e, confirming.key) || (S.cfg?.confirmEnter && e.key === 'Enter')) confirming.go();
    else return;
    e.preventDefault();
    e.stopPropagation();
  });

  const libEmpty = emptyBox('', 'No uploaded icons yet', '');
  const open = btn('bl-btn--ghost bl-btn--sm', 'Icon library', () => openDialog());
  open.id = 'ed-lib-open';
  open.setAttribute('aria-haspopup', 'dialog');
  const node = el(
    'div',
    'sode-side__lib-sec',
    el('div', 'sode-side__lib-head', el('span', 'bl-label sode-side__picker-h', 'Uploaded icons'), open),
    grid,
    empty,
  );

  const dlg = modal({
    titleId: 'ed-lib-title',
    cls: 'bl-modal--md',
    title: 'Icon library',
    rootId: 'ed-lib-dialog',
    head: [rescan],
    body: el('div', 'bl-modal__body sode-side__lib-sec', el('div', 'sode-side__row', name, up), libEmpty, manageSec, confirmBox, note, file),
    foot: [btn('bl-btn--outline', 'Close', () => closeDialog(), 'ed-lib-close')],
    onEsc: () => closeDialog(),
  });
  let back = null; // focus goes back here on close
  function openDialog() {
    back = document.activeElement;
    chosen = '';
    note.textContent = '';
    dlg.show();
    paint();
    name.focus();
  }
  function closeDialog() {
    if (!dlg.shown()) return;
    cancelAsk();
    dlg.hide();
    if (back?.isConnected) back.focus({ preventScroll: true });
  }

  function paint() {
    const art = ed.art();
    drawnWith = art;
    if (!icons.some((ic) => ic.id === chosen)) chosen = '';
    const tiles = pickerSections(icons, [], text)[0].tiles;
    const tile = (t, choose) => {
      const b = btn('bl-btn--ghost bl-btn--icon', '', () => {
        if (!choose) return set(t.value);
        chosen = t.id;
        rename.value = t.name;
        cancelAsk();
        paint();
      });
      b.dataset.lib = t.id;
      setTip(b, t.name);
      b.setAttribute('aria-label', t.name);
      b.setAttribute('aria-pressed', String(choose ? chosen === t.id : value === t.value));
      b.disabled = !choose && ed.readOnly();
      b.append(art ? artImage('sode-side__lib-img', art, t.value, true) : el('span', 'bl-num bl-text-strong sode-side__glyph', [...t.name][0]));
      return b;
    };
    grid.replaceChildren(...tiles.map((t) => tile(t, false)));
    grid.hidden = !tiles.length;
    empty.hidden = !!tiles.length;
    empty.replaceChildren(
      icons.length
        ? emptyBox('sode__empty', 'No matches', 'Clear the search to see each uploaded icon.')
        : emptyBox('sode__empty', 'No uploaded icons yet', 'Press Icon library to upload one.'),
    );
    // The dialog lists every icon: the picker's search does not apply there.
    chooseGrid.replaceChildren(...(trusted && dlg.shown() ? pickerSections(icons, [], '')[0].tiles.map((t) => tile(t, true)) : []));
    manageSec.hidden = !trusted || !icons.length;
    libEmpty.hidden = !!icons.length;
    libEmpty.lastChild.textContent = trusted
      ? 'Type a name, then Upload an image. Rescan adds the files in icons/drop-in beside the config.'
      : 'Type a name, then Upload an image.';
    rescan.hidden = !trusted;
    manageRow.hidden = !chosen;
  }
  repaints.add(paint);

  function cancelAsk() {
    if (confirming) clearTimeout(confirming.lock);
    confirming = null;
    confirmBox.hidden = true;
    confirmBox.replaceChildren();
  }

  async function doRescan() {
    note.textContent = 'Rescanning.';
    rescan.disabled = true;
    try {
      note.textContent = libRescanText(await change('api/v1/icon-library/rescan', { method: 'POST' }));
      await load();
    } catch (e) {
      note.textContent = e.message;
    } finally {
      rescan.disabled = false;
    }
  }

  async function doRename() {
    const ic = icons.find((x) => x.id === chosen);
    const n = rename.value.trim();
    const problem = libNameProblem(n);
    if (!ic || problem) return void (note.textContent = problem);
    try {
      const got = await change(`api/v1/icon-library/${ic.id}`, {
        method: 'PATCH',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ name: n }),
      });
      note.textContent = got.name === n ? `Renamed to ${got.name}.` : `Renamed to ${got.name}, since ${n} is already in use.`;
      await load();
    } catch (e) {
      note.textContent = e.message;
    }
  }

  // The count is read as the Confirm opens, so it is never one from before another editor's save.
  async function askDelete() {
    const ic = icons.find((x) => x.id === chosen);
    if (!ic) return;
    cancelAsk();
    const uses = await change(`api/v1/icon-library/${ic.id}/uses`).catch(() => null);
    if (chosen !== ic.id || !dlg.shown()) return;
    const key = churnKey();
    const keyEl = el('kbd', 'sode__key sode__key--locked', key.toUpperCase());
    const ok = btn('bl-btn--danger sode__confirm-ok', `Delete (${key.toUpperCase()})`, () => c.go());
    ok.id = 'ed-lib-delete-ok';
    ok.disabled = true;
    const cancel = btn('bl-btn--outline bl-btn--sm', 'Cancel', () => cancelAsk());
    const c = { key, ready: false, lock: 0 };
    c.lock = setTimeout(() => {
      c.ready = true;
      keyEl.classList.remove('sode__key--locked');
      ok.disabled = false;
    }, lockoutMs(S.cfg));
    c.go = async () => {
      if (!c.ready || confirming !== c) return;
      cancelAsk();
      try {
        await change(`api/v1/icon-library/${ic.id}`, { method: 'DELETE' });
        note.textContent = `Deleted ${ic.name}.`;
        chosen = '';
        ed.art()?.forget(`lib:${ic.id}`);
        gone();
        ed.refresh();
        await load();
      } catch (e) {
        note.textContent = e.message;
      }
    };
    confirming = c;
    confirmBox.replaceChildren(el('p', null, libDeleteText(ic.name, uses)), el('div', 'sode__prompt', 'Press', keyEl, 'to confirm', ok, cancel));
    confirmBox.hidden = false;
    confirmBox.focus();
  }

  async function load() {
    try {
      icons = (await read('api/v1/icon-library'))?.icons || [];
    } catch (e) {
      note.textContent = e.message;
    }
    paint();
  }

  file.addEventListener('change', async () => {
    const f = file.files[0];
    file.value = '';
    if (!f) return;
    if (!LIB_TYPES.includes(f.type)) {
      note.textContent = 'A library icon is a PNG or SVG image.';
      return;
    }
    const n = name.value.trim() || libNameOf(f.name);
    const problem = libNameProblem(n);
    if (problem) {
      note.textContent = problem;
      return;
    }
    note.textContent = 'Uploading.';
    try {
      const { blob, problem: tooBig } = await prepareArt(f);
      if (tooBig) {
        note.textContent = tooBig;
        return;
      }
      const body = { name: n, data: await base64(blob) };
      const ic = await send('api/v1/icon-library', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
      name.value = '';
      note.textContent = ic.name === n ? `Added ${ic.name}.` : `Added as ${ic.name}, since ${n} is already in use.`;
      await load();
      set(`lib:${ic.id}`);
    } catch (e) {
      note.textContent = e.message;
    }
  });

  return {
    node,
    load,
    filter(t) {
      text = t;
      paint();
    },
    update(v) {
      const ro = ed.readOnly();
      up.disabled = ro;
      whyTip(up, ro ? 'You cannot edit this panel.' : '');
      name.disabled = ro;
      if (v === value && drawnWith === ed.art()) {
        for (const b of grid.children) b.disabled = ro;
        return;
      }
      value = v;
      paint();
    },
  };
}
