// Settings > Server > Scheduled backup: the list of the backups, Download and Restore. The two settings are plain form
// fields. A restore is an import, so it goes through the Import tab with its review and its PIN.
import { $, el, on, S, whyTip, loadingLook } from './core.js';
import { fmtDateTime } from './device.js';
import { isOpen } from './settingsform.js';
import { getBackups, fetchBackup, saveFile, wholeFile, noteBackup } from './exportcalls.js';
import { savedText } from './exportrules.js';
import { backupWord, scheduleText, stateText } from './backuprules.js';
import { emptyBox } from './formbits.js';
import { tone } from './tones.js';
import { openImport } from './exportdialog.js';

const pick = $('backup-pick');
const note = $('backup-note');
const acts = [$('backup-download'), $('backup-restore')];
let admin = false;
let got = null; // { at, files } of the server
let busy = null; // the pressed button
let reading = new AbortController(); // ends with the sign-in: a read that is still on its way then gets a 401

function setNote(text, error = false) {
  note.replaceChildren(el('div', error ? tone('refused', 'note') : 'bl-hint sode__hint', text));
}

function paint() {
  const files = got?.files || [];
  const why = S.notSaved ? 'Sode has no config file, so it makes no backups.' : got && !files.length ? 'There is no backup yet.' : '';
  for (const f of [$('cfg-scheduled-backup'), $('cfg-backup-keep')]) f.disabled = !!S.notSaved;
  $('backup-when').textContent = S.notSaved ? why : scheduleText(got?.at);
  pick.disabled = !files.length;
  for (const b of acts) {
    // The pressed button stays on: a disabled button drops the focus.
    b.disabled = !files.length || (!!busy && b !== busy);
    loadingLook(b, b === busy);
    whyTip(b, busy ? '' : why);
  }
}

// The newest good backup of the night, or null before the list came.
export const lastNightly = () => got?.files[0]?.at || null;

async function saveNightly(res) {
  const at = got.files.find((f) => f.name === pick.value)?.at;
  const saved = await saveFile(res);
  noteBackup(at);
  return saved;
}

export async function loadBackups() {
  paint();
  if (!isOpen() || !admin || S.notSaved) return;
  const { signal } = reading;
  try {
    got = await getBackups(signal);
  } catch (e) {
    if (signal.aborted) return;
    return setNote(e.message, true);
  }
  const was = pick.value;
  pick.replaceChildren(
    ...(got.files.length
      ? got.files.map((f) => Object.assign(el('option', null, backupWord(f, fmtDateTime)), { value: f.name }))
      : [el('option', null, 'No backup yet')]),
  );
  if (got.files.some((f) => f.name === was)) pick.value = was;
  sayState();
  paint();
}

// The resting line: what the last nights gave.
function sayState() {
  if (!got.files.length && !S.backupFailed && S.cfg.scheduledBackup)
    note.replaceChildren(emptyBox('sode__empty', 'No backups yet', `Sode makes the first one${got.at ? ` at ${got.at}` : ' at the set time'}.`));
  else setNote(stateText({ files: got.files, failed: S.backupFailed, on: S.cfg.scheduledBackup }, fmtDateTime), !!S.backupFailed);
}

async function run(b, what, use) {
  if (busy) return;
  busy = b;
  paint();
  setNote('Reading the backup…');
  try {
    const text = await use(await fetchBackup(pick.value, what));
    if (text) setNote(text);
    else sayState();
  } catch (e) {
    if (e.message) setNote(e.message, true);
    else sayState();
  }
  busy = null;
  paint();
}

acts[0].addEventListener('click', () => run(acts[0], 'Download', async (res) => savedText(await saveNightly(res))));
acts[1].addEventListener('click', () => {
  const name = pick.value;
  run(acts[1], 'Restore', async (res) => openImport(new File([await wholeFile(res)], name, { type: 'application/zip' })));
});

on('access', (m) => {
  const was = admin;
  admin = m.role === 'administrator' && !m.locked;
  if (was && !admin) {
    reading.abort();
    reading = new AbortController();
  }
  if (admin && !was) loadBackups();
});
on('backupStatus', loadBackups);
on('hello', loadBackups);
