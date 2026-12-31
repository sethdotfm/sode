// A suggestion, never a step of the save (docs/agents/settings-saves.md, The one Save). Pure (Node-tested).

import { ago } from './keyrules.js';
import { sizeText } from './exportrules.js';

// exportSession needs an Administrator (policy.go), so the server refuses another Role's download. interruptions null: Sode did not answer.
export function offersBackup({ saves, isCritical, interruptions, role }) {
  if (role !== 'administrator' || !saves.length) return false;
  return saves.some(isCritical) || !interruptions || interruptions.length > 0;
}

// iso: the last full backup from this browser, or null. nightly: the last scheduled backup, or null.
export function lastBackupText(iso, now, nightly = null) {
  const t = Date.parse(iso || '');
  const here = `Last backup: ${Number.isNaN(t) ? 'never' : ago(t, now)} in this browser`;
  return nightly ? `${here}. Last Scheduled backup: ${ago(Date.parse(nightly), now)}` : here;
}

// The scheduled backup (internal/app/schedbackup.go). fmt gives a time in the clock of the browser.
export const failedText = ({ at, why }, fmt) => `Failed ${fmt(at)}: ${why}`;

export const backupWord = (f, fmt) => `${fmt(f.at)}, ${sizeText(f.size)}`;

// at: the time and the time zone of the server, "03:00 UTC".
export const scheduleText = (at) =>
  `Sode makes a backup${at ? ` at ${at}` : ''} and keeps it in its data directory. The file has the settings, routers, panels, presets, API clients and users with their PIN hashes. It has no History and no logs.`;

// The line under the list. files: the good backups, newest first.
export function stateText({ files, failed, on }, fmt) {
  const last = files.length ? `Last good backup: ${fmt(files[0].at)}.` : 'There is no backup yet.';
  if (!on) return `The scheduled backup is off. ${last}`;
  return failed ? `${failedText(failed, fmt)}. Sode tries again each hour. ${last}` : last;
}
