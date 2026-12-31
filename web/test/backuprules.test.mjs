import test from 'node:test';
import assert from 'node:assert/strict';
import { offersBackup, lastBackupText, stateText } from '../backuprules.js';

const pinRow = { key: 'pinWait', critical: true };
const hidden = { key: 'hiddenDsts', critical: false };
const isCritical = (r) => r.critical;
const admin = 'administrator';
const guestDown = { text: 'Guest role goes down' };

test('a Critical save offers a backup', () => {
  assert.equal(offersBackup({ saves: [hidden, pinRow], isCritical, interruptions: [], role: admin }), true);
});

test('a save with Interruptions offers a backup, also when nothing ends', () => {
  assert.equal(offersBackup({ saves: [hidden], isCritical, interruptions: [guestDown], role: admin }), true);
});

test('when Sode did not send the Interruptions, the backup is offered', () => {
  assert.equal(offersBackup({ saves: [hidden], isCritical, interruptions: null, role: admin }), true);
});

test('a plain save offers no backup', () => {
  assert.equal(offersBackup({ saves: [hidden], isCritical, interruptions: [], role: admin }), false);
});

test('a Critical change that stays unsaved offers no backup', () => {
  assert.equal(offersBackup({ saves: [], isCritical, interruptions: [], role: admin }), false);
});

test('only an Administrator can download a backup, so only an Administrator is offered one', () => {
  assert.equal(offersBackup({ saves: [pinRow], isCritical, interruptions: [guestDown], role: 'trusted' }), false);
  assert.equal(offersBackup({ saves: [pinRow], isCritical, interruptions: [guestDown], role: '' }), false);
});

test('Last backup says when, or never', () => {
  const now = Date.parse('2026-11-18T12:00:00Z');
  assert.equal(lastBackupText(null, now), 'Last backup: never in this browser');
  assert.equal(lastBackupText('2026-11-18T09:00:00Z', now), 'Last backup: 3 hours ago in this browser');
  assert.equal(lastBackupText('not a time', now), 'Last backup: never in this browser');
  assert.equal(lastBackupText(null, now, '2026-11-18T09:00:00Z'), 'Last backup: never in this browser. Last Scheduled backup: 3 hours ago');
});

test('the scheduled backup line gives the last good one, and a failure with what comes next', () => {
  const fmt = (t) => `<${t}>`;
  const files = [{ at: 'b' }, { at: 'a' }];
  const failed = { at: 'c', why: 'the disk is full' };
  assert.equal(stateText({ files, failed: null, on: true }, fmt), 'Last good backup: <b>.');
  assert.equal(stateText({ files: [], failed: null, on: true }, fmt), 'There is no backup yet.');
  assert.equal(stateText({ files, failed, on: true }, fmt), 'Failed <c>: the disk is full. Sode tries again each hour. Last good backup: <b>.');
  assert.equal(stateText({ files, failed: null, on: false }, fmt), 'The scheduled backup is off. Last good backup: <b>.');
});
