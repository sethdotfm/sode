// The failed scheduled backup (internal/app/schedbackup.go) in the Server status. Only an Administrator sees it, since
// another person can do nothing about it.
import { S, on, onMsg, emit } from './core.js';

let admin = false;
on('access', (m) => {
  const was = admin;
  admin = m.role === 'administrator' && !m.locked;
  if (was !== admin && S.backupFailed) emit('conn');
});
onMsg('backupStatus', (m) => {
  S.backupFailed = m.failed || null;
  emit('conn');
  emit('backupStatus');
});

// { at, why }, or null.
export const backupFailed = () => (admin && S.wsState === 'up' ? S.backupFailed : null);
