// Settings view, shared by both layouts. Lives at #settings so Back and reload work. Server
// settings save together and the view stays open; This browser choices are per browser and apply
// at once. Fields: settingsform.js; save: settingssave.js; search: settingsfind.js.

import { $, S, on, emit, onMsg, wsSend, sentence, LINK_DOWN } from './core.js';
import { initDeviceSettings } from './devicesettings.js';
import { showResult } from './plans.js';
import { layout, onLayout } from './layout.js';
import { initToc } from './settingstoc.js';
import { fillAbout } from './about.js';
import { askRecheck } from './recheck.js';
import { askApproval } from './approval.js';
import { form, isOpen, fillForm, fillGlobalDefaults, renderHiddenNote } from './settingsform.js';
import { initSave, dirty, markClean, warnUnsaved, unwarn, showSaveErr, frameSaveState } from './settingssave.js';
import { initFind } from './settingsfind.js';
import { selectRouter, selectedRouter, searchRouters } from './settingsrouterdetail.js';
import './settingsrouterlist.js';
import { initRoles } from './settingsroles.js';
import { docsLinks } from './settingsdocs.js';
import './mykeys.js';
import './myclients.js';
import './users.js';
import './apisettings.js';
import './accesspreset.js';
import './setupagain.js';
import './profiles.js';
import { loadBackups } from './scheduledbackup.js';
import './ownexport.js';
import './swap.js';
import './settingsprotects.js';
import './settingstielines.js';
import { askBrokenCounts } from './brokencount.js';
import { guardNext } from './pressguard.js';

const root = document.documentElement;

function showView() {
  const want = location.hash === '#settings' && S.cfg;
  if (want && !isOpen()) openSettings();
  else if (!want && isOpen()) {
    if (warnUnsaved()) history.pushState(null, '', '#settings');
    else closeSettings();
  }
}

function exitSettings() {
  if (warnUnsaved()) guardNext();
  else closeSettings();
}

// Bus 'settingsClose' {discard}: another module closes Settings when the form would be stale
// (for example, after a config import).
on('settingsClose', (m) => {
  if (!isOpen()) return;
  if (m?.discard) {
    unwarn();
    closeSettings();
  } else exitSettings();
});

// The phone's sections save at once, so Exit and Save show there only for edits made in the desktop layout.
const fitSaveBar = () => {
  form.querySelector('.sode__savebar').hidden = layout() === 'phone' && !dirty();
};
onLayout(fitSaveBar);

function openSettings() {
  if (!S.cfg) return;
  showPage(-1);
  if (location.hash !== '#settings') history.pushState(null, '', '#settings');
  fillForm();
  showRouters();
  renderPrefs();
  fillGlobalDefaults();
  resetClear();
  $('settings-err').hidden = true;
  root.dataset.view = 'settings';
  roles.apply();
  loadBackups();
  renderHiddenNote();
  window.scrollTo({ top: 0, behavior: 'instant' });
  markSection();
  markClean(false);
  fitSaveBar();
  if (layout() === 'desktop') $('settings-find').focus({ preventScroll: true });
}

function closeSettings() {
  if (location.hash === '#settings') history.replaceState(null, '', location.pathname + location.search);
  delete root.dataset.view;
  frameSaveState();
  if (layout() === 'desktop') $('src').focus();
}

// Set after the search index is built; a my-default button added later rebuilds it.
let reindex = () => {};
const { renderPrefs } = initDeviceSettings({ form, reindex: () => reindex() });

fillAbout($('settings-foot'), { id: 'open-log' });

// Every section is in index.html, so the table of contents sees them all at load.
const sections = [...form.querySelectorAll(':scope > fieldset.sode__group')];
const toc = initToc({ form, sections, toc: $('settings-toc'), isOpen, pickRouter: (uid) => selectRouter(uid) });
const { showPage, markSection } = toc;
const roles = initRoles({ form, sections, toc, isOpen });
docsLinks(sections);

// The sidebar's router entries and the search follow the router list (settingsrouterdetail.js).
function showRouters() {
  askBrokenCounts();
  toc.setRouters(searchRouters(), selectedRouter());
  reindex();
}
on('routerRows', () => {
  toc.setRouters(searchRouters(), selectedRouter());
  reindex();
});

// showRouter (bus): Settings > Routers with router uid selected. The status bar's router list, the Broken lists' Swap…
// and a Protects group with Protect off send it. A blank or unknown UID is the first router.
on('showRouter', (uid) => {
  if (!isOpen()) openSettings();
  selectRouter(uid || '');
  toc.goSection('routers');
  requestAnimationFrame(() => document.querySelector('#routers-list [aria-selected="true"]')?.focus({ preventScroll: true }));
});

function resetClear() {
  $('clear-history').disabled = false;
  $('clear-step2').hidden = true;
}
$('clear-history').addEventListener('click', () => {
  $('clear-history').disabled = true;
  $('clear-step2').hidden = false;
  $('clear-cancel').focus();
});
$('clear-cancel').addEventListener('click', resetClear);
// The banner comes with the server's `historyCleared`, not when the request goes out (it is possible
// that the server refuses it). `clearing` is when the request went out (0: none); an answer older than the grace
// below is not ours.
let clearing = 0;
const CLEAR_GRACE_MS = 5000;
const clearPending = () => Date.now() - clearing < CLEAR_GRACE_MS;
let clearAnswer = null; // the Approval popup of a clear sent with an Approval
let myRole = '';
function sendClear(approval = null, answer = null) {
  clearing = Date.now();
  if (!wsSend({ t: 'clearHistory', ...(approval && { approval }) })) {
    clearing = 0;
    if (!answer) showSaveErr(LINK_DOWN);
    return false;
  }
  clearAnswer = answer;
  resetClear();
  return true;
}
on('access', (a) => {
  myRole = a.role || '';
});
$('clear-confirm').addEventListener('click', () => sendClear());
on('historyCleared', () => {
  if (!clearPending()) return;
  clearing = 0;
  clearAnswer?.done();
  clearAnswer = null;
  showResult('done', 'History cleared for everyone', '');
});
// A refusal asks a PIN recheck and sends the clear again; below an Administrator it asks an Approval.
onMsg('clearHistoryResult', (m) => {
  if (m.ok || !clearPending()) return;
  clearing = 0;
  const answer = clearAnswer;
  clearAnswer = null;
  if (answer && m.approval) return void answer.fail(m.err);
  answer?.done();
  if (!answer && !m.locked && myRole && myRole !== 'administrator') {
    askApproval('Clearing History', 'an Administrator', (ap, ans) => sendClear(ap, ans), {
      action: () => ({ t: 'clearHistory' }),
      // The server clears when approved; the grace then covers its historyCleared.
      onEnd: (end) => {
        if (end === 'approved') clearing = Date.now();
      },
    });
    return;
  }
  if (m.recheck) {
    askRecheck('Clearing History').then((ok) => ok && sendClear());
    return;
  }
  showSaveErr(sentence(m.err));
});
on('wsclose', () => {
  clearing = 0;
});

// Bus 'settingsOpen': Home's Settings button (homebar.js), Ctrl+, and the Palette. A bus event, so none of them imports
// this module and its load order stays as main.js has it.
on('settingsOpen', openSettings);
$('m-settings').addEventListener('click', openSettings);
$('settings-exit').addEventListener('click', exitSettings);
$('settings-back').addEventListener('click', () => {
  if (!toc.back()) exitSettings();
});

initSave(toc);
document.addEventListener('keydown', (e) => {
  if (isOpen() && e.key === 'Escape') {
    e.preventDefault();
    exitSettings();
  }
});
window.addEventListener('popstate', showView);

// The Broken banner's and the Broken lists' Swap…: Swap stages into this page's one Save, so Settings opens first.
on('swapAt', (m) => {
  emit('showRouter', m.router || '');
  emit('openSwap', { mine: false, side: m.side, from: m.from, router: m.router || '' });
});

on('hello', () => {
  if (isOpen()) showRouters();
  showView();
});

reindex = initFind({ sections, toc, routers: { list: searchRouters, select: selectRouter, selected: selectedRouter } });
