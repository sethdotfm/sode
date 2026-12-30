// The elements runPanel (panelrun.js) draws into. The panel page has them as ids in panel.html; the editor's
// live test builds the same shape inside #ed-live-view, so the one runtime serves both.
import { $, el, setTip, commitLook } from './core.js';
import { btn } from './formbits.js';
import { dialogAttrs } from './modal.js';
import { initScreen } from './panelfull.js';
import { tone } from './tones.js';

export function pageUi() {
  return {
    main: document.querySelector('.sode-panels'),
    head: document.querySelector('.sode-panels__head'),
    title: $('panel-title'),
    note: $('panels-note'),
    toPanels: $('panel-open-panels'),
    signin: $('panels-signin'),
    device: $('panel-device'),
    name: $('panel-instance'),
    status: $('panel-status'),
    update: $('panel-update'),
    updateText: $('panel-update-text'),
    snooze: $('panel-snooze'),
    applyNow: $('panel-apply'),
    bar: $('panel-update-bar'),
    grid: $('panel-grid'),
    ends: $('panel-ends'),
    offline: $('panel-offline'),
    offlineDetail: $('panel-offline-detail'),
    offlineHelp: $('panel-offline-help'),
    full: $('panel-full'),
    screen: $('panel-screen'),
    kiosk: $('panel-kiosk'),
    home: $('panel-home'),
    levels: $('panel-levels'),
  };
}

// Fills host with a live panel; onBack goes back to the editor. A Grid panel also gets panel.html's instance name, Levels box
// and take confirm, made again for each run because keyconfirm.js never removes its listeners.
// top is the Live Editor's bar (editorlive.js), which gets Back to the editor. edit: a Grid panel's { bar, open, aside,
// onPicks, leave, topBar } (editorlive.js). Its bar goes over the band, and Full screen goes in the editor's page header
// (topBar); stopScreen ends that button.
export function liveUi(host, onBack, edit, top) {
  const back = el('button', 'bl-btn bl-btn--lg', 'Back to the editor');
  back.id = 'ed-live-back';
  back.type = 'button';
  back.addEventListener('click', onBack);
  const title = el('h2', 'sode-panels__title');
  const name = el('span');
  name.hidden = true;
  const head = el('div', 'sode-panels__head', title, name, el('span', 'sode-panels__spacer'));
  if (edit) edit.open.before(back);
  else top.append(back);
  // A Buttons panel's title would repeat the panel picker over it, and the bar says what runs.
  head.hidden = !edit;
  const note = el('p', 'bl-hint sode__hint sode-panel__note');
  const status = el('p', `${tone('error', 'note')} sode-panel__status`);
  status.setAttribute('role', 'status');
  const updateText = el('span');
  const snooze = el('button', 'bl-btn bl-btn--sm', 'Snooze 60 s');
  snooze.type = 'button';
  const applyNow = el('button', 'bl-btn bl-btn--sm', 'Apply now');
  applyNow.type = 'button';
  const bar = el('div', 'bl-progress sode__banner-time');
  const update = el(
    'div',
    'sode-panel__update',
    el(
      'div',
      `${tone('warn', 'alert')} sode-panel__update-alert`,
      el('div', 'sode__banner-body', el('div', 'bl-alert__title sode__banner-title', 'Panel changed'), updateText),
      snooze,
      applyNow,
    ),
    bar,
  );
  update.setAttribute('role', 'status');
  const grid = el('div', 'sode-panel__grid');
  // The cover of the panel page (panel.html), over the live panel only. A Grid panel's band holds Back to the editor and is
  // under the cover, so the cover has a second one.
  const offlineDetail = el('p', 'bl-empty__msg sode-panel__offline-detail');
  const offlineTitle = el('p', 'bl-empty__title sode-panel__offline-title', el('span', tone('error', 'badge'), 'Offline'));
  const offline = el(
    'div',
    'bl-modal-backdrop bl-state-offline sode-panel__offline',
    el(
      'div',
      'bl-panel bl-empty sode-panel__offline-box',
      offlineTitle,
      offlineDetail,
      edit ? el('div', 'bl-empty__actions', btn('', 'Back to the editor', onBack)) : '',
    ),
  );
  offline.setAttribute('role', 'alert');
  for (const n of [status, update, bar, offline]) n.hidden = true;
  const screen = edit ? el('button', 'bl-btn bl-btn--ghost bl-btn--icon') : null;
  if (screen) {
    screen.type = 'button';
    screen.id = 'ed-live-screen';
  }
  const stopScreen = screen ? initScreen(screen) : () => {};
  note.hidden = true;
  const levels = levelsBox();
  // A Grid panel's list drawer sits beside the grid, under the band, so the grid narrows and Take stays in reach. A
  // Buttons panel's grid fits the room left under the bar (panels.css .sode-live__fit).
  const field = edit ? el('div', 'sode-live__row', grid, edit.aside) : el('div', 'sode-live__fit', grid);
  const main = el('div', 'sode-live', head, el('div', 'sode-panel__foot', note, status, update), levels, field, offline, takeConfirm());
  host.replaceChildren(top, main);
  return {
    main,
    head,
    title,
    name,
    home: null,
    note,
    status,
    update,
    updateText,
    snooze,
    applyNow,
    bar,
    grid,
    offline,
    offlineDetail,
    back,
    levels,
    aside: edit?.aside,
    onPicks: edit?.onPicks,
    screen,
    stopScreen,
    liveBar: edit?.bar,
    topBar: edit?.topBar,
    leave: edit?.leave,
    // The Live Editor's keys and its hold on the run's picks (editorlivemenu.js); the panel page has neither.
    editKey: edit?.editKey,
    useRun: edit && ((r) => edit.useRun(r, grid)),
  };
}

// Keep in step with #panel-levels in panel.html. Only a Grid panel and the Grid popup show it (gridpanellevelbox.js).
export function levelsBox() {
  const input = el('input', 'bl-input sode__input');
  Object.assign(input, { id: 'panel-lvl', spellcheck: false, autocomplete: 'off' });
  input.setAttribute('aria-keyshortcuts', 'f');
  const pick = el('div', 'sode__levels');
  pick.id = 'panel-lvl-pick';
  pick.setAttribute('role', 'group');
  pick.setAttribute('aria-label', 'Pick levels');
  const all = el('button', 'bl-btn bl-btn--sm sode__all', el('span', null, 'Select'), el('span', null, 'All'));
  Object.assign(all, { type: 'button', id: 'panel-lvl-all', tabIndex: -1 });
  const label = el('label', 'bl-label sode__label', 'Levels');
  label.htmlFor = 'panel-lvl';
  const box = el('div', 'sode__box sode__box--levels sode-gridpanel__levels', el('div', 'sode__box-head', label), input, el('div', 'sode__picker', pick, all));
  setTip(all, 'All levels, or none');
  box.id = 'panel-levels';
  box.hidden = true;
  return box;
}

// Keep in step with #confirm in panel.html; the ids are keyconfirm.js's.
function takeConfirm() {
  const dialog = el(
    'div',
    { class: 'bl-modal bl-modal--md', id: 'confirm-dialog', ...dialogAttrs('confirm-title') },
    el('div', 'bl-modal__header', el('span', { class: 'bl-modal__title', id: 'confirm-title' }, 'Confirm take')),
    el('div', { class: 'bl-modal__body sode__confirm', id: 'confirm-body' }),
    el(
      'div',
      'bl-modal__footer sode-foot',
      btn('bl-btn--outline', 'Cancel', null, 'confirm-cancel'),
      commitLook(btn('bl-btn--commit', 'Take', null, 'confirm-ok'), true),
    ),
  );
  return el('div', { class: 'bl-modal-backdrop sode__scrim', id: 'confirm', hidden: true }, dialog);
}
