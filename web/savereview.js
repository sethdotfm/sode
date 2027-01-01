// Steps: review, Save and reconnect confirm, PIN recheck. Nothing is sent before the last step
// (docs/agents/settings-saves.md). The confirm comes before the PIN, so nothing asks again after the PIN.

import { $, el, commitLook, whyTip } from './core.js';
import { btn } from './formbits.js';
import { modal } from './modal.js';
import { askRecheck } from './recheck.js';
import { groupRows, saveLabel } from './savereviewrules.js';
import { saveStopsLabel, endsSomething, NO_RETURN } from './interruptionrules.js';
import { savedText } from './exportrules.js';
import { offersBackup, lastBackupText } from './backuprules.js';
import { downloadBackup, lastBackup } from './exportcalls.js';
import { lastNightly } from './scheduledbackup.js';
import { tone } from './tones.js';

let ui = null;
let step = null; // the open run's handlers: { esc }

function build() {
  if (ui) return;
  const body = el('div', 'bl-modal__body');
  const back = btn('bl-btn--outline', '', null, 'review-back');
  const go = btn('bl-btn--commit', '', null, 'review-save');
  const dlg = modal({ titleId: 'review-title', title: '', cls: 'bl-modal--md', dialogId: 'review', body, foot: [back, go], onEsc: () => step?.esc() });
  ui = { title: dlg.title, body, back, go, dlg };
}

function relabel(b, text, fn) {
  b.textContent = text;
  b.onclick = fn;
}

// by(row): who staged it, or null when every row is the saver's own.
function table(groups, { label, show, notes, by }) {
  const cols = by ? 5 : 4;
  const tbody = el('tbody');
  for (const t of groups) {
    const head = el('th', 'sode__review-topic', t.topic);
    head.colSpan = cols;
    tbody.append(el('tr', null, head));
    for (const s of t.sections) {
      // A section with the topic's name (Routers in Routers) shows once.
      if (s.section.toLowerCase() !== t.topic.toLowerCase()) {
        const sec = el('th', 'bl-label sode__label', s.section);
        sec.colSpan = cols;
        tbody.append(el('tr', null, sec));
      }
      for (const r of s.rows) {
        const row = el(
          'tr',
          null,
          el('td', null, label(r)),
          ...(by ? [el('td', null, by(r))] : []),
          el('td', 'sode__review-was', show(r, r.was)),
          el('td', null, show(r, r.now)),
          el('td', null, ...notes(r)),
        );
        tbody.append(row);
      }
    }
  }
  const head = el('tr', null, el('th', null, 'Setting'), ...(by ? [el('th', null, 'Staged by')] : []), el('th', null, 'Was'), el('th', null, 'Now'), el('th'));
  return el('table', 'bl-table bl-table--compact', el('thead', null, head), tbody);
}

const badge = (kind, text) => el('span', tone(kind, 'badge'), text);

// list: the server's Interruptions, or null when it did not answer.
function interruptionsBlock(list) {
  if (list && !list.length) return [];
  const head = el('h3', 'bl-label sode__label', 'Interruptions');
  if (!list) return [head, el('div', tone('warn', 'note'), 'Interruptions not loaded. Save checks them again.')];
  const out = [head, el('ul', 'sode__review-stops', ...list.map((x) => el('li', null, x.text)))];
  if (endsSomething(list)) out.push(el('div', tone('warn', 'note'), NO_RETURN));
  return out;
}

// The backup offer (backuprules.js). toExport: ends the review, then opens Export & Import.
function backupBlock(toExport) {
  const last = el('span', 'bl-hint sode__hint', lastBackupText(lastBackup(), Date.now(), lastNightly()));
  const status = el('span', 'bl-hint sode__hint');
  status.id = 'review-backup-note';
  status.setAttribute('role', 'status');
  status.setAttribute('aria-live', 'polite');
  const get = el('button', 'bl-btn bl-btn--sm', 'Download a backup');
  get.type = 'button';
  get.id = 'review-backup';
  get.onclick = async () => {
    get.disabled = true;
    status.textContent = 'Making the file…';
    status.classList.remove('sode__error-text');
    try {
      const got = await downloadBackup({ hide: () => ui.dlg.hide(), show: () => ui.dlg.show() });
      status.textContent = savedText(got);
      status.classList.toggle('sode__error-text', !!got.leftOut);
      last.textContent = lastBackupText(lastBackup(), Date.now(), lastNightly());
    } catch (e) {
      status.textContent = e.message;
      status.classList.add('sode__error-text');
    } finally {
      get.disabled = false;
    }
  };
  const link = el('button', 'bl-btn bl-btn--ghost bl-btn--sm', 'Export & Import');
  link.type = 'button';
  link.id = 'review-export';
  link.onclick = toExport;
  return [el('h3', 'bl-label sode__label', 'Backup'), el('div', 'sode__review-backup', get, link, last), status];
}

// unseen: counts the Role cannot see (stagedrules.js), not in rows. interruptions: null when the server did not
// answer. question(saves): the Save and reconnect question {title, lines} for the rows that save
// (savereviewrules.js reconnectQuestion). Resolves false when the person goes back.
export function reviewSave({
  rows,
  kept,
  place,
  label,
  show,
  critical,
  reconnects,
  question,
  recheckNeeded,
  by = null,
  unseen = [],
  interruptions = [],
  criticalAction = critical,
  role = '',
  preset = () => '',
}) {
  build();
  step?.esc();
  const saves = rows.filter((r) => !kept(r));
  const notes = (r) =>
    [
      preset(r) && badge('info', preset(r)),
      kept(r) && badge('warn', `Stays unsaved: ${kept(r)}`),
      reconnects(r) && badge('warn', 'Reconnects the router'),
    ].filter(Boolean);
  let confirmed = false;
  const back = document.activeElement;
  return new Promise((resolve) => {
    const end = (send) => {
      step = null;
      ui.dlg.hide();
      if (back?.isConnected) back.focus({ preventScroll: true });
      resolve(send);
    };

    function review() {
      step = { esc: () => end(false) };
      confirmed = false;
      const n = rows.length + unseen.length;
      ui.title.textContent = `Review ${n} ${n === 1 ? 'change' : 'changes'}`;
      const counts = unseen.map((t) => el('div', tone('warn', 'note'), `${t}. They stay unsaved.`));
      ui.body.replaceChildren(
        ...counts,
        ...(rows.length ? [table(groupRows(rows, place), { label, show, notes, by })] : []),
        ...interruptionsBlock(interruptions),
        ...(offersBackup({ saves, isCritical: criticalAction, interruptions, role })
          ? backupBlock(() => {
              end(false);
              $('xi-open')?.click();
            })
          : []),
      );
      relabel(ui.back, 'Keep editing', () => end(false));
      const keep = rows.length - saves.length;
      relabel(ui.go, saveStopsLabel(saves.length, keep, interruptions, saveLabel(saves.length, keep)), next);
      ui.go.className = 'bl-btn bl-btn--commit';
      ui.go.disabled = !saves.length;
      whyTip(ui.go, saves.length ? '' : 'Every change stays unsaved. Each row says why.');
      commitLook(ui.go, true);
      ui.dlg.show();
      ui.go.focus();
    }

    async function next() {
      if (!confirmed && saves.some(reconnects)) return confirmReconnect();
      if (recheckNeeded && saves.some(critical)) {
        ui.dlg.hide();
        if (!(await askRecheck('Saving these changes', 'Save', true))) return review();
      }
      end(true);
    }

    function confirmReconnect() {
      step = { esc: review };
      const q = question(saves);
      const many = q.lines.length > 1;
      ui.title.textContent = q.title;
      const list = q.lines.length ? [el('ul', 'sode__review-stops', ...q.lines.map((t) => el('li', null, t)))] : [];
      const note = many ? 'Takes on these routers stop until each router answers.' : 'Takes stop until the router answers.';
      ui.body.replaceChildren(...list, el('div', tone('warn', 'note'), `${note} A take in progress fails.`));
      relabel(ui.back, 'Back', review);
      relabel(ui.go, 'Save and reconnect', () => {
        confirmed = true;
        next();
      });
      ui.go.className = 'bl-btn bl-btn--commit';
      ui.go.disabled = false;
      commitLook(ui.go, true);
      ui.dlg.show();
      ui.go.focus();
    }

    review();
  });
}
