// The token stays in memory, so sign-in storage does not change.

import { el, on, request } from './core.js';
import { PREFS } from './prefs.js';
import { ownPref } from './device.js';
import { localSets } from './filterstore.js';
import { localPresets } from './presetstore.js';
import { localPins } from './pinstore.js';
import { readStr, writeStr } from './store.js';
import { askRecheck } from './recheck.js';
import { backupBody, fileNameOf } from './exportrules.js';

const SESSION_HEADER = 'X-Sode-Session'; // sessionHeader in internal/app/exportroute.go
const LAST_BACKUP = 'sode-last-backup'; // ISO time (docs/persisted-names.md)

let token = null; // null: not asked yet; '' with no users

// This browser: its own preferences as top-level keys, with its filter sets, presets and Palette pins
// (browser.yaml in internal/app/testdata/export-v1).
export function browserValues() {
  const out = {};
  for (const n of Object.keys(PREFS)) if (ownPref(n)) out[n] = ownPref(n);
  return { ...out, filterSets: localSets(), presets: localPresets(), palettePins: localPins() };
}

async function session() {
  if (token !== null) return token;
  const m = await request('exportSessionResult', { t: 'exportSession' });
  if (!m.ok) throw new Error(m.err || 'Sode refused the export.');
  token = m.token || '';
  return token;
}

export async function call(path, init = {}) {
  const tok = await session();
  const headers = { ...init.headers };
  if (tok) headers[SESSION_HEADER] = tok;
  const res = await fetch(path, { ...init, headers, cache: 'no-store' });
  if (!res.ok) {
    const err = await res.json().catch(() => null);
    const code = err?.error?.code || '';
    // Ask for a new session next time; a refused Critical import keeps its session.
    if (res.status === 401 || (res.status === 403 && code !== 'recheck')) token = null;
    throw Object.assign(new Error(err?.error?.message || err?.message || `Sode answered ${res.status}.`), { code });
  }
  return res;
}

export const post = (path, b) => call(path, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(b) });

// PIN hashes in an export need a fresh PIN recheck (serveExport). around {hide, show}: the dialog that the
// recheck popup replaces while it is open. Cancel is no failure, so its error has no words.
async function rechecked(ask, around, what, go) {
  try {
    return await ask();
  } catch (e) {
    if (e.code !== 'recheck') throw e;
    around?.hide();
    const ok = await askRecheck(what, go);
    around?.show();
    if (!ok) throw new Error('');
    return ask();
  }
}

// The server cuts the connection when it cannot complete the file (serveExport), and the browser then says only
// "network error".
export async function wholeFile(res) {
  try {
    return await res.blob();
  } catch {
    throw new Error('The download stopped before its end. Try again. The Communication Log can say why.');
  }
}

// Resolves { name, size, leftOut } of the saved zip. leftOut: what the file does not hold (leftOutHeader in
// internal/app/exportroute.go), or ''. path: api/own/export for My user's own items.
export async function downloadZip(b, path = 'api/export', around = null) {
  return saveFile(await rechecked(() => post(path, b), around, 'Exporting PINs', 'Export'));
}

export async function saveFile(res) {
  const blob = await wholeFile(res);
  const a = el('a');
  a.href = URL.createObjectURL(blob);
  a.download = fileNameOf(res.headers.get('Content-Disposition'), new Date().toISOString().slice(0, 10));
  document.body.append(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(a.href), 0);
  return { name: a.download, size: blob.size, leftOut: decodeURIComponent(res.headers.get('X-Sode-Left-Out') || '') };
}

export async function downloadBackup(around = null) {
  const got = await downloadZip(backupBody(browserValues()), 'api/export', around);
  noteBackup(new Date().toISOString());
  return got;
}

// at: when the server made the file. An older file than the last one does not take its place.
export const noteBackup = (at) => {
  if (at && !(Date.parse(lastBackup()) > Date.parse(at))) writeStr(LAST_BACKUP, at);
};

export const lastBackup = () => readStr(LAST_BACKUP);

// A sign-in as someone else, or a sign-out, ends what the token stood for. So can a saved config (a new hello): an
// access preset ends sign-ins. This runs before the readers of a hello, which import this module (scheduledbackup.js).
const forget = () => {
  token = null;
};
on('access', forget);
on('hello', forget);

// The scheduled backups (internal/app/schedbackup.go).
export const getBackups = async (signal) => (await call('api/backups', { signal })).json();
// go: the button's words in the PIN recheck.
export const fetchBackup = (name, go) => rechecked(() => call(`api/backups/${encodeURIComponent(name)}`), null, 'A backup with PIN hashes', go);
