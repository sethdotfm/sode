// The catalogue of Palette rows: everything a person can use, with a check of their Rights and Role. Pure (no DOM, no
// storage), so Node tests build it. The Palette (palette.js) lists the rows. Palette pins and the Presets strip order use the same keys.
//
// catalogue(src) gives Row[]. The fields of src:
// - page: 'main', 'log', 'panels', 'editor', 'directory' or 'panel', the page the Palette is on (pageOf).
// - presets: [{ scope, id, name }]. The scope is 'global' (Everyone), 'user' (Me) or 'local' (This browser).
// - filterSets: [{ scope, id, name }]. The scope 'all' is the built-in All, id All. A row key holds the hidden id.
// - panels: [{ id, name, type }], the panels that the browser's own sign-in reaches (palettePanels).
// - settings: [{ section, sectionTitle, topic, id, label, button }], from the Settings form (palettesettings.js). button
//   is the button's id, or '' for a setting.
// - who: { role, user, rights, locks, users, phone, stepped }. This is the browser's own sign-in, never a panel key.
//   It holds lockState's role and user, myRights, and the hello's cfg.locks and users. protectDevice is Sode's device
//   number for Protects (0 is off).
// - hideHistory: 'on' or 'off', the resolved Hide History pref. It gives that row its label.
// - keyList: true when this page has its own key list (Home and a Grid panel page). Keyboard shortcuts opens it here,
//   else it opens Home and says so.
// - docs: false where the page cannot offer the Docs (docsrules.js docsOffered).
//
// The fields of a Row:
// - key: stable text that names the row, '<kind>:<target>'. Last picks and Palette pins keep it. rowByKey finds it.
// - kind: 'action', 'preset', 'page', 'panel', 'filterSet', 'setting' or 'settingsButton'.
// - cat: a CATEGORIES id (paletterules.js).
// - target: what the row opens. An action has { id }, a preset { scope, id, name }, a page or panel { href }.
//   A filter set has { scope, name }, a setting { section, sectionTitle, id }. A Settings button also has button (its
//   id) and mode (buttonMode).
// - home: true when the row runs on Home. Another page sends it to Home first (palette.js).
// - here: true for the row of the page that the Palette is on (Home on Home).
// - danger: true for a Settings button that deletes or resets something (BUTTONS_DANGER).
// - access: { ok, lock, why, offer }. When ok is false, the row is grey and why says why.
//   offer lists what can still get it: 'stepIn' (v2's Step in) or 'approval' (its Save asks for v2's Approval).
//   lock: the page asks for a sign-in first, and the row leads there.
// - alias: true for a Settings button that does the same as an action (Sign out). It is that action under the Settings
//   key, so a pin of the button keeps working. The Palette lists only the action (paletteView).
import { allowed } from './rightsrules.js';
import { sectionView, SECTION_ROLES, ROLE_WHO } from './settingsrolerules.js';
import { stepInOffered } from './stepinrules.js';
import { protectRight } from './protectrules.js';

const SCOPE_WORD = { global: 'Everyone', user: 'Me', local: 'This browser', all: '' };

// The page under the app's root path (rel has no leading slash): '' Home, 'log', 'panels', 'panels/editor' or a panel.
export function pageOf(rel) {
  const p = String(rel || '').replace(/^\/+|\/+$/g, '');
  if (!p) return 'main';
  if (p === 'log') return 'log';
  if (p === 'panels') return 'panels';
  if (p === 'panels/editor') return 'editor';
  if (p === 'panels/public') return 'directory';
  if (p.startsWith('panels/')) return 'panel';
  return 'main';
}

// Actions that Sode already has. home: runs on Home. desktop: the phone layout has no such control. Re-read needs only
// the socket, so it runs on every page.
export const ACTIONS = Object.freeze([
  { id: 'reread', label: 'Re-read router names', icon: 'refresh-cw', words: ['refresh', 'names', 'reload'] },
  { id: 'presets', label: 'Presets', icon: 'list', home: true, words: ['presets dialog', 'all presets', 'edit presets', 'fire'] },
  { id: 'filters', label: 'Filters', icon: 'filter', home: true, words: ['history', 'filter sets'] },
  // The Protect picker (protectpick.js): pick destinations to protect or clear, then the Confirm. protect: needs the
  // Protect right.
  {
    id: 'protect',
    label: 'Protect',
    icon: 'shield',
    home: true,
    protect: true,
    words: ['protect destinations', 'shield', 'free protect', 'free protects', 'clear protect', 'unprotect'],
  },
  { id: 'theme', label: 'Dark or light theme', icon: 'moon', words: ['theme', 'dark', 'light', 'colour', 'color'] },
  { id: 'scale', label: 'Next scale step', icon: 'zoom-in', words: ['scale', 'size', 'bigger', 'smaller', 'zoom', 'text size'] },
  // labelOn: the label while src.hideHistory is 'on'. The key stays one, so a pin keeps working.
  {
    id: 'hideHistory',
    label: 'Hide History',
    labelOn: 'Show History',
    icon: 'history',
    desktop: true,
    words: ['hide history', 'show history', 'history', 'centre', 'center', 'middle'],
  },
  { id: 'density', label: 'Next density step', icon: 'rows-3', words: ['density', 'spacing', 'control size', 'smaller controls'] },
  { id: 'shortcuts', label: 'Keyboard shortcuts', icon: 'keyboard', home: true, desktop: true, words: ['keys', 'help', 'shortcut list'] },
  // user: any signed-in user, stepped in too (signedIn leaves out a stepped-in user). noPanel: a panel page has no Inbox (inboxdialog.js).
  { id: 'inbox', label: 'Inbox', icon: 'inbox', user: true, noPanel: true, words: ['copies', 'send a copy', 'cards', 'accept', 'decline'] },
  { id: 'lock', label: 'Lock', icon: 'lock', words: ['lock screen', 'away'] },
  { id: 'signIn', label: 'Sign in', icon: 'key-round', signedOut: true, words: ['pin', 'user', 'log in', 'login'] },
  // Signed in, a search for sign in finds the ways to change the user: Sign out and Step in.
  {
    id: 'signOut',
    label: 'Sign out',
    icon: 'door-open',
    signedIn: true,
    words: ['log out', 'logout', 'user', 'leave', 'sign in', 'log in', 'login', 'switch user'],
  },
  { id: 'stepIn', label: 'Step in', icon: 'user', home: true, desktop: true, words: ['step in', 'pin', 'user', 'sign in', 'log in', 'login', 'switch user'] },
  { id: 'stepOut', label: 'Step out', icon: 'door-open', stepped: true, words: ['step out', 'user', 'back'] },
  // Last: a second press on the Actions category must not reach a row that sends a take.
  { id: 'undo', label: 'Undo the last take from this tab', icon: 'undo-2', home: true, desktop: true, words: ['undo', 'back'] },
  { id: 'redo', label: 'Redo the last undone take from this tab', icon: 'redo-2', home: true, desktop: true, words: ['redo', 'forward'] },
]);

// The Settings buttons that do the same as an action. Settings > My user shows each one only when its action applies.
export const BUTTON_ACTIONS = Object.freeze({
  'account-login': 'signIn',
  'account-logout': 'signOut',
  'account-stepin': 'stepIn',
  'account-stepout': 'stepOut',
  'lock-btn': 'lock',
  'router-names-reread': 'reread',
});
// A Palette row presses these buttons where the Palette is (on Home), with no Settings view. Each one opens its own
// dialog, which works over any view.
const BUTTONS_RUN = new Set(['account-pin', 'account-keys', 'account-clients', 'account-profile', 'account-copy', 'account-transfer', 'xi-open']);
// These open Settings at the button and then press it, since what they do shows in the Settings view. Clear History and
// Clear Sode's Protects show an inline confirm. A my default button changes the value next to it. Manage users, Apply
// an Access preset, Run setup again and Add router stage edits for Settings' one Save.
const BUTTONS_IN_SETTINGS = new Set(['clear-history', 'protects-clear-all', 'cfg-apply-preset', 'users-manage', 'setup-again-open', 'router-add']);
// Only a signed-in user has these, and only a user with a PIN has API keys and API clients (devicesettings.js).
const BUTTONS_SIGNED_IN = new Set(['account-pin', 'account-keys', 'account-clients', 'account-profile', 'account-copy', 'account-transfer']);
const BUTTONS_PIN = new Set(['account-keys', 'account-clients']);
// Buttons that delete or reset something that a Save cannot give back, or that start setup again. Their rows are danger
// rows (isDanger in paletterules.js): last in a search and never the row that Enter picks first.
const BUTTONS_DANGER = new Set(['clear-history', 'protects-clear-all', 'setup-again-open']);

// What a Palette row of a Settings button does. 'action': an ACTIONS row does it. 'run': press it here. 'settings':
// open Settings at it, then press it. 'locate': open Settings at it (a button that no list names).
export function buttonMode(id) {
  if (BUTTON_ACTIONS[id]) return 'action';
  if (BUTTONS_RUN.has(id)) return 'run';
  if (BUTTONS_IN_SETTINGS.has(id) || /^my-default-/.test(id)) return 'settings';
  return 'locate';
}

// Whether the browser's own sign-in on this page has the action at all.
function actionApplies(a, who, page) {
  if (a.noPanel && page === 'panel') return false;
  if (a.desktop && who.phone) return false;
  if (a.signedOut && (who.user || !(who.users || []).some((u) => u.len > 0))) return false;
  if (a.signedIn && (!who.user || who.stepped)) return false;
  if (a.stepped && !who.stepped) return false;
  if (a.user && !who.user) return false;
  if (a.id === 'stepIn' && !stepOffer(who).length) return false;
  return true;
}

function buttonShown(id, who) {
  if (BUTTONS_SIGNED_IN.has(id) && !who.user) return false;
  return !(BUTTONS_PIN.has(id) && (who.users || []).find((u) => u.name.toLowerCase() === who.user.toLowerCase())?.len === 0);
}

const OK = Object.freeze({ ok: true, lock: false, why: '', offer: [] });

const stepOffer = (who) => (stepInOffered({ locked: false, phone: !!who.phone, stepped: !!who.stepped, user: who.user, users: who.users }) ? ['stepIn'] : []);

// A page with its lock on asks a Guest for a sign-in first. The row is not grey: it leads to that sign-in.
const pageLock = (who, gate) => (who.locks?.[gate] && !who.user ? { ...OK, lock: true, why: 'Sign in on this page to open it.' } : OK);

function settingAccess(section, who) {
  const view = sectionView(section, who.role || '', false);
  if (view === 'edit') return OK;
  const t = SECTION_ROLES[section];
  const by = ROLE_WHO[t?.edit] || 'a higher Role';
  if (view === 'read')
    return { ok: false, lock: false, why: `Outside your Role. A change here needs Approval from ${by}.`, offer: ['approval', ...stepOffer(who)] };
  return { ok: false, lock: false, why: `Outside your Role. Only ${by} can see this.`, offer: stepOffer(who) };
}

function protectAccess(who) {
  if (!protectRight(who.rights, who.role, who.users)) return { ok: false, lock: false, why: 'Outside your Rights: Protect.', offer: stepOffer(who) };
  if (!(who.protectDevice > 0)) return { ok: false, lock: false, why: "Set Sode's device number in Settings > Routers > Protects first.", offer: [] };
  return OK;
}

const presetAccess = (p, who) =>
  allowed(who.rights, 'presets', p.id) ? OK : { ok: false, lock: false, why: `Outside your Rights: preset ${p.name}.`, offer: stepOffer(who) };

export function catalogue(src) {
  const who = src.who || {};
  const rows = [];
  const add = (row) => rows.push({ hint: '', words: [], icon: '', home: false, access: OK, ...row });

  // On Home the row does what the Home key does (palettehome.js): it closes what is open and puts the cursor in Source.
  // The empty Palette lists it only on the other pages (here).
  add({
    key: 'page:home',
    kind: 'page',
    cat: 'pages',
    label: 'Home',
    icon: 'house',
    target: { href: './' },
    home: src.page === 'main',
    here: src.page === 'main',
    access: pageLock(who, 'main'),
    words: ['main', 'patch'],
  });

  for (const a of ACTIONS) {
    if (!actionApplies(a, who, src.page)) continue;
    const own = a.id === 'shortcuts' && src.page !== 'main' && src.keyList;
    const hint = a.home && !own && src.page !== 'main' ? 'Opens Home' : '';
    add({
      key: `action:${a.id}`,
      kind: 'action',
      cat: 'actions',
      label: a.labelOn && src[a.id] === 'on' ? a.labelOn : a.label,
      icon: a.icon,
      words: a.words,
      home: !!a.home && !own,
      hint,
      target: { id: a.id },
      ...(a.protect ? { access: protectAccess(who) } : {}),
    });
  }

  for (const p of src.presets || []) {
    add({
      key: `preset:${p.scope}:${p.id}`,
      kind: 'preset',
      cat: 'presets',
      label: p.name,
      hint: SCOPE_WORD[p.scope] || '',
      icon: 'zap',
      words: ['preset'],
      home: true,
      target: { scope: p.scope, id: p.id, name: p.name },
      access: presetAccess(p, who),
    });
  }

  add({
    key: 'page:settings',
    kind: 'page',
    cat: 'pages',
    label: 'Settings',
    icon: 'settings',
    home: true,
    target: { href: './' },
    access: pageLock(who, 'main'),
  });
  add({
    key: 'page:log',
    kind: 'page',
    cat: 'pages',
    label: 'Communication Log',
    icon: 'scroll-text',
    target: { href: 'log' },
    access: pageLock(who, 'log'),
    words: ['log'],
  });
  add({ key: 'page:panels', kind: 'page', cat: 'pages', label: 'Panels', icon: 'layout-grid', target: { href: 'panels' }, access: pageLock(who, 'panel') });
  // No page lock: it opens with no sign-in.
  add({ key: 'page:public', kind: 'page', cat: 'pages', label: 'Public panels', icon: 'globe', target: { href: 'panels/public' }, words: ['directory'] });
  // No page lock, and no router state in it: the Docs open with no sign-in, in a new tab (palette.js). A search also
  // finds its headings (palettedocs.js).
  if (src.docs !== false)
    add({
      key: 'page:manual',
      kind: 'page',
      cat: 'pages',
      label: 'Docs',
      words: ['manual'],
      icon: 'book-open',
      target: { href: 'docs/' },
      words: ['help', 'docs', 'documentation', 'guide', 'how to'],
    });
  if (!who.phone)
    add({
      key: 'page:editor',
      kind: 'page',
      cat: 'pages',
      label: 'Panel editor',
      icon: 'pencil',
      target: { href: 'panels/editor' },
      access: pageLock(who, 'panel'),
      words: ['edit panels'],
    });

  for (const p of src.panels || []) {
    add({
      key: `panel:${p.id}`,
      kind: 'panel',
      cat: 'panels',
      label: p.name,
      hint: p.type === 'grid' ? 'Grid panel' : 'Buttons panel',
      icon: p.type === 'grid' ? 'sode-grid' : 'layout-grid',
      words: ['panel'],
      target: { href: `panels/${encodeURIComponent(p.id)}`, id: p.id },
      access: pageLock(who, 'panel'),
    });
  }

  for (const s of src.filterSets || []) {
    add({
      key: `filterSet:${s.scope}:${s.id}`,
      kind: 'filterSet',
      cat: 'filterSets',
      label: s.scope === 'all' ? 'All (no filter set)' : s.name,
      hint: SCOPE_WORD[s.scope] || '',
      icon: 'filter',
      words: ['filter set', 'history'],
      home: true,
      target: { scope: s.scope, id: s.id },
    });
  }

  for (const s of src.settings || []) {
    if (who.phone && sectionView(s.section, who.role || '', true) === 'hidden') continue;
    const key = `setting:${s.section}/${s.id}`;
    const hint = [s.topic, s.sectionTitle].filter(Boolean).join(' › ');
    const mode = s.button ? buttonMode(s.button) : '';
    if (mode === 'action') {
      const a = rowByKey(rows, `action:${BUTTON_ACTIONS[s.button]}`);
      if (a) add({ ...a, key, hint, alias: true });
      continue;
    }
    if (s.button && !buttonShown(s.button, who)) continue;
    const acts = mode === 'run' || mode === 'settings';
    add({
      key,
      kind: s.button ? 'settingsButton' : 'setting',
      cat: 'settings',
      label: s.label,
      hint,
      icon: acts ? 'mouse-pointer-click' : 'settings',
      home: true,
      danger: BUTTONS_DANGER.has(s.button),
      target: { section: s.section, sectionTitle: s.sectionTitle, id: s.id, ...(s.button ? { button: s.button, mode } : {}) },
      access: settingAccess(s.section, who),
    });
  }
  return rows;
}

// Settings keys from before Settings > Routers had one detail view for every router. A pin that holds one
// finds the setting at its new place, under its old key, so unpinning it still works.
const RENAMED = {
  'router-matrix/cfg-router': 'routers/cfg-rt-address',
  'router-matrix/cfg-routername': 'routers/cfg-rt-title',
  'router-matrix/cfg-routershow': 'routers/cfg-routershow',
  'router-matrix/cfg-matrix': 'routers/cfg-rt-matrix',
  'router-matrix/cfg-levels': 'routers/cfg-rt-levels',
  'router-matrix/cfg-offset': 'routers/cfg-rt-levelWireOffset',
  'router-matrix/cfg-lvlnum': 'routers/cfg-rt-lvlnum',
  'router-matrix/cfg-numoff': 'routers/cfg-rt-numberOffset',
  'router-names/cfg-namerefresh': 'routers/cfg-rt-nameRereadSeconds',
  'router-names/cfg-namelen': 'routers/cfg-rt-nameLength',
  'router-names/cfg-namereq': 'routers/cfg-rt-nameRequests',
  'router-names/names-refresh': 'routers/router-names-reread',
  'takes/cfg-default': 'routers/cfg-rt-defaultLevels',
  'takes/cfg-resync': 'routers/cfg-rt-tallyResyncSeconds',
  'takes/cfg-firemode': 'routers/cfg-rt-fireMode',
  'takes/cfg-salvogroup': 'routers/cfg-rt-salvoGroup',
  'protects/cfg-protectdevice': 'routers/cfg-rt-protectDevice',
};
// settingKeyNow: the key a Settings row has now. The fields of one router (cfg-rt-<uid>-<attribute>, cfg-rl-<uid>-<attribute>)
// are the one field of the detail view.
export function settingKeyNow(key) {
  const m = key.match(/^setting:(.+)$/);
  if (!m) return key;
  if (RENAMED[m[1]]) return `setting:${RENAMED[m[1]]}`;
  const r = m[1].match(/^(?:routers|router-levels)\/cfg-r[tl]-[^-]+-([A-Za-z]+)$/);
  return r ? `setting:routers/cfg-rt-${r[1]}` : key;
}

export function rowByKey(rows, key) {
  const row = rows.find((r) => r.key === key);
  if (row) return row;
  const now = settingKeyNow(key);
  const moved = now !== key && rows.find((r) => r.key === now);
  return moved ? { ...moved, key } : null;
}
