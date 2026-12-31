// The lock screen. The server decides everything (`lockState`) and refuses what a locked
// connection asks for. This module shows the pad and locks again when idle or on Ctrl+L. A
// persistent user gets a session token kept here and sent in `hi`, so a reload does not sign them
// out. The Lock keeps the token, and a sign-out revokes it. Off unless the server says this page type is locked.
// With no PIN lock, a Lock with nobody signed in (churning letter, behind the confirm lockout) can still go up. It
// guards against keyboard mashing. It is page-local state, and a reload clears it.

import { el, icon, S, on, emit, onMsg, wsSend, LINK_DOWN } from './core.js';
import { heldUserKept, keepHeldUser, lastUser, keepLastUser, startHandshake, keepSignInToken, forgetTokens, forgetSignIn, onSessionToken } from './signin.js';
import {
  padKey,
  idleLock,
  pingDue,
  OUT_FACTOR,
  pageType,
  dots,
  wrongFeedback,
  padCap,
  churnKey,
  localIdleLock,
  signInOffered,
  asksName,
  padLens,
  canSend,
  padDelay,
  signInMsg,
  signInAsOffered,
  signOutOffered,
  MODE,
  PAGE_VIEW,
  viewBody,
  lockView,
  lockCovers,
  raiseLock,
  signedOut,
  tokenStale,
  lockDismissed,
  startSignIn,
  signInCancelled,
  lockArrived,
  signInWon,
  chipShown,
  chipSignInShown,
  heldEnded,
  heldWho,
  prefillName,
  focusName,
  pinFreeView,
  padAsked,
  startStepIn,
  stepInKept,
  padOf,
  stepInWon,
} from './lockrules.js';
import { lockout } from './lockout.js';
import { closeShown, giveFocus, settleFocus } from './dialogkeys.js';
import { chord, isLetter } from './keys.js';
import { dialogAttrs } from './modal.js';
import { stepLock, noteStepState, steppedIn, sendStepIn, stepOut } from './stepin.js';
import { stepActive, stepInOffered } from './stepinrules.js';
import { createOwed } from './owed.js';
import { createIdleShare } from './idleshare.js';
import { buildChip } from './lockchip.js';
import { askSignOut } from './signoutask.js';
import { layout, onLayout } from './layout.js';
import { namePicker } from './namepick.js';
import { listedUser } from './namepickrules.js';
import { motionMs, moveBrand, fitBrand } from './lockbrand.js';
import { tone } from './tones.js';
import { docsLink, PAGE } from './docslink.js';

let heldUser = heldUserKept();
const page = pageType(location.pathname);

{
  const css = document.createElement('link');
  css.rel = 'stylesheet';
  css.href = new URL('lock.css', import.meta.url).href;
  document.head.append(css);
}

const L = {
  enforced: false,
  locked: false,
  held: false,
  user: '',
  role: '',
  trusted: false,
  persistent: false,
  noAutoLock: false,
  pinNeeded: false,
  lens: [],
};
// Not enumerable, so the {...L} copies that go back through Object.assign(L, ...) do not hit a getter-only prop.
Object.defineProperty(L, 'heldNoPin', { get: () => L.held && listedUser(S.users, heldUser)?.len === 0 });
export const lockState = () => ({ ...L });

startHandshake(page);
onSessionToken(() => !!L.user);

let root = null;
let brand, modeLine, dotsEl, pinInput, said, msg, state, chip, checkKey, goWord;
let nameField, nameInput, picker;
let padBody, letterBody, letterKey, letterBtn, letterNote, signInAsBtn, signOutBtn, letterFoot;
const owed = createOwed(wsSend); // a Lock the server has not got yet
let unlocked = false; // the lockState after a userSignIn ends a sign-in
let V = PAGE_VIEW;
let covering = false;
let cancelBtn;
let letterLock = null;
let lastLetter = '';
let lastPin = '';
let seq = 0;
let trying = null; // { id, name, pin }: the try that the server has not answered yet
let timer = 0;
let inerted = [];
let hideTimer = 0;
let help = null; // the Docs link
let helpTimer = 0;
let pinFree = false; // a Public panel's page, told by panelrun.js
let lastState = null;
let offlineLine, offlineText;
const DOTS = 'bl-text-strong bl-num sode-lock__dots';

// Offline wins over the Lock: html[data-conn="down"] (desktop.js, panelrun.js) gives the Lock the kit's offline frame
// and turns its own frame red (lock.css). The Lock names both states.
function sayOffline() {
  if (!root) return;
  const off = document.documentElement.dataset.conn === 'down';
  const p = pad();
  offlineLine.hidden = !off;
  offlineText.textContent = p.offline;
  // The kit's offline frame goes on the Lock while it is up: it covers the window and its frame.
  root.classList.toggle('bl-state-offline', off);
  root.setAttribute('aria-label', off ? p.offLabel : p.label);
}

const pad = () => padOf(V);
const SEND = {
  signIn: (user, pin, id) => wsSend(signInMsg(L, { pin, id, user })),
  stepIn: (user, pin, id) => sendStepIn(user?.name || '', pin, id),
};
const stepping = () => V.mode === MODE.STEP_IN;
const stepOpen = () => stepInOffered({ locked: L.locked, phone: layout() === 'phone', stepped: steppedIn(), user: L.user, users: S.users });

function build() {
  if (root) return;
  brand = el('h1', 'sode-lock__brand', 'Sode');
  offlineText = el('span', null, 'Offline, locked');
  offlineLine = el('p', 'bl-status sode-lock__offline', el('span', { class: tone('error', 'dot'), 'aria-hidden': 'true' }), offlineText);
  modeLine = el('p', 'bl-text-strong sode-lock__mode');
  modeLine.hidden = true;
  state = el('p', 'bl-text-muted sode-lock__state', 'Locked');
  dotsEl = el('div', DOTS);
  dotsEl.setAttribute('aria-hidden', 'true');
  // Over the dots at their full size, with its own text transparent (lock.css). Its keys are the pad's, so a phone opens no
  // keyboard over them.
  pinInput = el('input', { class: 'sode-lock__pin-input', id: 'lock-pin', type: 'password', inputMode: 'none', autocomplete: 'current-password' });
  pinInput.setAttribute('aria-describedby', 'lock-pin-state lock-pin-said lock-pin-msg');
  pinInput.addEventListener('input', typed);
  state.id = 'lock-pin-state';
  state.setAttribute('role', 'status');
  // The words that take the place of the dots, for a screen reader. They stay until the next digit.
  said = el('p', { class: 'bl-sr-only', id: 'lock-pin-said', role: 'alert' });
  const pinLabel = Object.assign(el('label', 'bl-sr-only', 'PIN'), { htmlFor: 'lock-pin' });
  const pinField = el('div', 'sode-lock__pinfield', pinLabel, dotsEl, pinInput, said);
  msg = el('p', 'bl-note sode-lock__msg');
  msg.id = 'lock-pin-msg';
  msg.setAttribute('role', 'status');
  msg.setAttribute('aria-live', 'polite');

  const digits = el('div', 'sode-lock__pad');
  // A pointer on a key leaves the focus in the PIN field.
  digits.addEventListener('mousedown', (e) => {
    e.preventDefault();
    focusPin();
  });
  const key = (label, k, cls = '') => {
    const b = el('button', `bl-btn sode-lock__key ${cls}`, label);
    b.type = 'button';
    b.dataset.key = k;
    b.addEventListener('click', () => press(k));
    return b;
  };
  // The word follows the pad (Sign in or Step in, set in showLock).
  goWord = el('span', null, padOf(PAGE_VIEW).go);
  checkKey = el('button', 'bl-btn sode-lock__key bl-btn--ok sode-lock__key--word sode-lock__key--go', icon('check'), goWord);
  checkKey.type = 'submit';
  checkKey.dataset.key = 'enter';
  checkKey.disabled = true;
  // Cancel shares the last row with the Sign in key, so a sign-in adds no row to the Lock.
  cancelBtn = el('button', 'bl-btn bl-btn--outline sode-lock__key sode-lock__key--word sode-lock__cancel', 'Cancel');
  cancelBtn.type = 'button';
  cancelBtn.hidden = true;
  cancelBtn.addEventListener('click', cancelSignIn);
  digits.append(
    ...['1', '2', '3', '4', '5', '6', '7', '8', '9'].map((d) => key(d, d)),
    key('Clear', 'clear', 'sode-lock__key--word'),
    key('0', '0'),
    key('Delete', 'back', 'sode-lock__key--word'),
    cancelBtn,
    checkKey,
  );
  picker = namePicker({
    id: 'lock-name',
    users: () => pad().users(L, S.users),
    onInput: () => {
      clearFeedback();
      say('');
      sendWhenFull();
    },
    onPick: () => {
      focusPin();
      if (!pad().pickSends(L, who())) return;
      setPin('');
      sendPin();
    },
  });
  nameInput = picker.input;
  nameField = el('div', 'bl-field sode-lock__namefield', Object.assign(el('label', null, 'Name'), { htmlFor: 'lock-name' }), picker.root);
  nameField.hidden = true;
  // Entry order: who, then the PIN (its dots, count and messages right above the keys), then the keys. The name sits
  // on the pad, so name and digits are typed in one place.
  // The name stays out of the form. With a user name beside the PIN, Chrome asks its leak service about the PIN, and its
  // warning takes all input from the page.
  const pinForm = el('form', 'sode-lock__pinform', pinField, state, msg, digits);
  padBody = el('div', 'sode-lock__body', nameField, pinForm);
  pinForm.addEventListener('submit', (e) => {
    e.preventDefault();
    press('enter');
  });

  letterKey = el('kbd', 'sode__key sode__key--locked');
  letterBtn = el('button', 'bl-btn sode__letter-go', 'Dismiss');
  letterBtn.type = 'button';
  letterBtn.addEventListener('click', dismissLocalLock);
  letterNote = el('p', 'bl-note sode-lock__msg');
  letterNote.setAttribute('role', 'status');
  letterNote.setAttribute('aria-live', 'polite');
  signInAsBtn = el('button', 'bl-btn bl-btn--ghost bl-btn--sm', 'Sign in as…');
  signInAsBtn.type = 'button';
  signInAsBtn.hidden = true;
  signInAsBtn.addEventListener('click', signInFromLock);
  signOutBtn = el('button', 'bl-btn bl-btn--ghost bl-btn--sm', 'Sign out');
  signOutBtn.type = 'button';
  signOutBtn.hidden = true;
  signOutBtn.addEventListener('click', signOutFromFoot);
  letterBody = el('div', 'sode-lock__body', el('p', 'bl-text-strong sode-lock__letter-line', 'Press ', letterKey, ' to dismiss'), letterBtn, letterNote);
  letterBody.hidden = true;
  letterFoot = el('div', 'sode-lock__foot', signOutBtn, signInAsBtn);
  letterFoot.hidden = true;
  // The pre-refresh Lock: no dialog box (lock.css). The foot is the column's last row, in flow, so it cannot land on the pad.
  // In the corner, so it takes no height from the keys. A panel page has none: a wall panel must not leave its page.
  help = PAGE === 'panel' ? null : docsLink('fixLocked', 'the Lock and PINs');
  // A focus that stays on the link would send the next Enter to it, not to the PIN.
  help?.addEventListener('click', focusPin);
  root = el(
    'div',
    { class: 'bl-modal-backdrop sode-lock', ...dialogAttrs(), 'aria-label': 'Locked', hidden: true },
    el('div', 'sode-lock__main', brand, modeLine, offlineLine, padBody, letterBody, letterFoot),
    help,
  );
  document.body.append(root);
  sayOffline();
  new MutationObserver(sayOffline).observe(document.documentElement, { attributes: true, attributeFilter: ['data-conn'] });

  chip = buildChip({
    lock: localLock,
    signIn: () => emit('login'),
    signOut: endSignIn,
    stepIn: () => emit('stepInOpen'),
    stepOut,
    home: page === 'main',
    stepped: steppedIn,
    stepOffered: stepOpen,
  });
  document.body.append(chip.root);
  on('barMade', dockChip);
}

// The Lock bar is a group of the page header, after the icon links, while no Lock covers the page. So the name in it moves
// no icon. The header is the kit toolbar of panelsbar.js, or a Buttons panel's own (panelfull.js). Under a Lock it goes to
// the body, where lock.css puts it inside the overlay's border. A page with no such header (a Grid panel, or a panel with
// no title bar) keeps it on the body, where it floats (lock.css).
// While a Lock holds it, an empty box of its size keeps its place, so the rest of the header does not move. It is back in
// its place in the first frame of the way out, so no control of the header moves under the pointer.
let chipRoom = null;
function dockChip() {
  if (!chip) return;
  const locked = document.documentElement.hasAttribute('data-sode-lock');
  const spot = locked ? null : document.querySelector('.sode-bar > .sode-bar__tools, .sode-panels__head--chip > .sode-panels__home');
  const root = chip.root;
  if (!locked) {
    chipRoom?.remove();
    chipRoom = null;
  }
  if (spot) {
    if (spot.nextElementSibling !== root) spot.after(root);
    root.classList.remove('sode-lock__who--held');
  } else if (root.parentElement !== document.body) {
    const r = locked ? root.getBoundingClientRect() : null;
    if (r?.width) {
      chipRoom = el('span', 'sode-bar__chip-room');
      chipRoom.setAttribute('aria-hidden', 'true');
      chipRoom.style.width = `${r.width}px`;
      chipRoom.style.height = `${r.height}px`;
      root.before(chipRoom);
      // On the screen it stays where it was in the header (lock.css); a header scrolled off the top leaves it floating.
      const held = r.top >= 0;
      root.classList.toggle('sode-lock__who--held', held);
      if (held) {
        root.style.setProperty('--sode-who-left', `${r.left}px`);
        root.style.setProperty('--sode-who-top', `${r.top}px`);
      }
    }
    document.body.append(root);
  }
}

function say(text, bad = false) {
  if (!root) return;
  msg.textContent = text;
  // Always a note, so its box keeps one height whether it says something or not.
  msg.className = `${tone(bad ? 'error' : 'info', 'note')} sode-lock__msg`;
}

function render() {
  V = stepInKept(V, stepOpen());
  const covered = viewBody(V, lockCovers(L)) !== '';
  const who = L.held ? heldUser : '';
  const showChip = chipShown({ covered, letter: V.mode === MODE.LOCK, user: L.user, heldUser: who });
  if (covered) showLock();
  else hideLock();
  build();
  chip.update(L, showChip, V.mode === MODE.LOCK || L.held, L.user || who, chipSignInShown(L, V, covered));
  document.documentElement.toggleAttribute('data-sode-chip', !!showChip);
  dockChip();
  if (showChip) placeChip();
}

function placeChip() {
  const head = document.querySelector('.sode-m__head');
  const b = head?.getBoundingClientRect();
  if (b?.width) document.documentElement.style.setProperty('--sode-head-h', `${b.bottom}px`);
}
// Not a window resize: the header also changes height when it wraps, as a status word shows at a large Scale.
const mHead = document.querySelector('.sode-m__head');
if (mHead) {
  new ResizeObserver(() => {
    if (chip && !chip.root.hidden) placeChip();
  }).observe(mHead);
}

let scrolled = null;
let keptOpen = false;

function showLock() {
  build();
  const body = viewBody(V, lockCovers(L));
  const swapped = padBody.hidden !== (body !== 'pad');
  padBody.hidden = body !== 'pad';
  cancelBtn.hidden = !padAsked(V);
  goWord.textContent = pad().go;
  modeLine.textContent = pad().note;
  modeLine.hidden = !pad().note;
  nameField.hidden = !asksName(L);
  paint();
  letterBody.hidden = body !== 'letter';
  signOutBtn.hidden = !(L.held || signOutOffered(L));
  signInAsBtn.hidden = L.held || !signInAsOffered(L);
  letterFoot.hidden = !L.held && (body !== 'letter' || (signOutBtn.hidden && signInAsBtn.hidden));
  sayOffline();
  clearTimeout(hideTimer);
  if (!root.hidden && root.classList.contains('is-on')) {
    welcoming = false;
    // A Lock came over a sign-in or Step in pad that kept Settings open.
    if (keptOpen && !padAsked(V)) {
      keptOpen = false;
      closeModals();
    }
    // The part that had the focus is gone.
    if (swapped) focusPad();
    return;
  }
  setPin('');
  picker.set(pad().prefill(L, lastUser(), S.users));
  welcoming = false;
  clearFeedback();
  say('');
  // The page keeps its scroll; focus moves must not scroll it (desktop.js leaves its
  // focus-scroll alone while this is set).
  scrolled = { x: window.scrollX, y: window.scrollY };
  document.documentElement.dataset.sodeLock = 'on';
  setHand(true);
  root.hidden = false;
  fitBrand(root, brand);
  moveBrand(brand, 'in');
  void root.offsetWidth;
  root.classList.add('is-on');
  holdHelp();
  document.documentElement.dataset.sodeLockOn = 'on';
  chip?.setLocked(true);
  // A sign-in or Step in from Settings keeps it open: Cancel goes back to it.
  keptOpen = padAsked(V);
  if (!keptOpen) closeModals();
  inerted = [];
  for (const c of document.body.children) inert(c);
  watch ||= new MutationObserver((list) => {
    for (const r of list) for (const n of r.addedNodes) inert(n);
  });
  watch.observe(document.body, { childList: true });
  const had = document.activeElement;
  if (had && had !== document.body && !root.contains(had)) before = had;
  had?.blur?.();
  focusPad();
}

function focusPad() {
  if (focusName(L, nameValue()) && V.mode !== MODE.LOCK) nameInput.focus({ preventScroll: true });
  else focusPin();
}

// The Lock with a letter to press has no PIN field.
function focusPin() {
  (padBody.hidden ? root : pinInput).focus({ preventScroll: true });
}

const refit = () => {
  if (root && !root.hidden) fitBrand(root, brand);
};
addEventListener('resize', refit);
onLayout(refit);
// The phone layout offers no Step in.
onLayout(() => {
  if (pad().lapses) render();
});

function setHand(on) {
  if (covering === on) return;
  covering = on;
  emit('lockcover', { on });
}

let watch = null;
let before = null;
function inert(c) {
  if (c.nodeType !== 1 || c === root || c === chip?.root || ['SCRIPT', 'LINK', 'STYLE'].includes(c.tagName) || c.inert) return;
  if (c.previousElementSibling === root && c.classList.contains('sode-bigscroll')) return; // the Lock's own bar
  c.inert = true;
  inerted.push(c);
}

// A module that needs more than Esc on a Lock listens for 'locking' (Settings exits; an unsaved form keeps its
// warning, covered). Every other trapDialog dialog closes as on Esc.
function closeModals() {
  for (const d of document.querySelectorAll('dialog[open]')) d.close();
  emit('locking');
  closeShown();
}

// The Docs link takes no press until it shows, and for 400 ms after that: the press can be for what the Lock covers.
function holdHelp() {
  if (!help) return;
  help.inert = true;
  clearTimeout(helpTimer);
  helpTimer = setTimeout(() => (help.inert = false), motionMs() + 400);
}

function hideLock() {
  // A lockState while the Lock fades must not take the focus again: the person types by now.
  if (!root || root.hidden || !root.classList.contains('is-on')) return;
  watch?.disconnect();
  clearTimeout(timer);
  for (const c of inerted) c.inert = false;
  inerted = [];
  root.classList.remove('is-on');
  delete document.documentElement.dataset.sodeLockOn;
  chip?.setLocked(false);
  setPin('');
  // Digits typed on the way out must not start a new try.
  if (root.contains(document.activeElement)) document.activeElement.blur();
  // The way out is slower (OUT_FACTOR). It is only a look: the page takes each press and key from here on. The root is
  // hidden after the site name's flight is over.
  moveBrand(brand, 'out');
  clearTimeout(hideTimer);
  hideTimer = setTimeout(
    () => {
      root.hidden = true;
      for (const a of brand.getAnimations()) a.cancel();
    },
    motionMs() * OUT_FACTOR + 100,
  );
  // Signed in from the chip: the page is what the person came for.
  const opener = before;
  giveFocus(L.user && chip?.root.contains(opener) ? null : opener);
  before = null;
  // After the focus, which must not scroll the page (desktop.js).
  delete document.documentElement.dataset.sodeLock;
  dockChip();
  setHand(false);
  settleFocus(opener); // the chip moved, which drops the focus
  if (scrolled && (window.scrollX !== scrolled.x || window.scrollY !== scrolled.y)) window.scrollTo({ left: scrolled.x, top: scrolled.y, behavior: 'instant' });
}

let fbTimer = 0;
let welcoming = false;
let settle = null; // the rest of a lockState that came before the answer to the PIN

// Fade in; a wrong PIN also shakes (restarts each time). Reduced motion: only the text.
function feedback(text, kind, ms = 0, shake = false) {
  clearTimeout(fbTimer);
  // The words carry the status; a wrong PIN also gets the kit's error dot.
  dotsEl.className = `${DOTS} bl-status is-text is-${kind}`;
  dotsEl.replaceChildren(...(kind === 'bad' ? [el('span', { class: tone('error', 'dot'), 'aria-hidden': 'true' })] : []), text);
  said.textContent = text;
  markPin(kind === 'bad');
  if (motionMs() && dotsEl.animate) {
    for (const a of dotsEl.getAnimations()) a.cancel();
    dotsEl.animate([{ opacity: 0 }, { opacity: 1 }], { duration: 200 });
    if (shake) {
      dotsEl.animate(
        [
          { transform: 'translateX(0)' },
          { transform: 'translateX(-0.6rem)' },
          { transform: 'translateX(0.6rem)' },
          { transform: 'translateX(-0.4rem)' },
          { transform: 'translateX(0.4rem)' },
          { transform: 'translateX(0)' },
        ],
        { duration: 400, easing: 'ease-in-out' },
      );
    }
  }
  if (ms) fbTimer = setTimeout(showDots, ms);
}

const markPin = (bad) => pinInput.setAttribute('aria-invalid', String(bad));

function clearFeedback() {
  if (!dotsEl) return;
  said.textContent = '';
  markPin(false);
  showDots();
}

function showDots() {
  clearTimeout(fbTimer);
  for (const a of dotsEl.getAnimations()) a.cancel();
  dotsEl.className = DOTS;
  paint();
}

function paint() {
  if (welcoming) return; // the words stay while the Lock fades
  const pin = pinNow();
  dotsEl.textContent = dots(pin);
  // With no Name box (a held user), the empty line says whose PIN the pad asks for, so the dialog is not blank.
  const held = !pin && !asksName(L) ? who()?.name : '';
  state.textContent = pin ? `${pin.length} ${pin.length === 1 ? 'digit' : 'digits'} entered` : held ? `Enter the PIN for ${held}` : '';
  checkKey.disabled = !canSend(L, pin, who());
}

const nameValue = () => nameInput?.value ?? '';
const who = () => listedUser(S.users, asksName(L) ? nameValue() : heldUser);

const pinNow = () => pinInput?.value ?? '';
function setPin(v) {
  lastPin = v;
  // A write moves the caret, so only a change is written.
  if (pinInput && pinInput.value !== v) pinInput.value = v;
}

function press(k) {
  clearTimeout(timer);
  if (welcoming) return;
  if (k === 'enter') {
    clearFeedback();
    if (canSend(L, pinNow(), who())) sendPin();
    else if (asksName(L) && !nameValue().trim()) say('Enter your name.', true);
    else if (asksName(L) && !who()) say('Unknown name.', true);
    else refusePin(pinNow() ? 'Wrong number of digits.' : 'Enter your PIN.');
    return;
  }
  setPin(padKey(pinNow(), k, padLens(L, who()), S.cfg?.maxPinLen || 0));
  entered();
}

// Typing, a paste or a fill in the field itself.
function typed() {
  if (welcoming) return setPin('');
  const was = lastPin;
  const now = pinInput.value.replace(/\D/g, '');
  const cap = padCap(padLens(L, who()), S.cfg?.maxPinLen || 0);
  setPin(now.length > cap ? was : now);
  entered();
  // A PIN that is too long is not cut: its first digits can be a PIN that nobody typed.
  if (now.length > cap && was.length < cap) refusePin('Wrong number of digits.');
}

function entered() {
  clearFeedback();
  if (pinNow()) say('');
  sendWhenFull();
}

function refusePin(text) {
  say(text, true);
  markPin(true);
}

// Only the longest length goes on its own: it is possible that a pause after a shorter PIN is the start of a longer one.
function sendWhenFull() {
  clearTimeout(timer);
  const wait = padDelay(L, pinNow(), who());
  if (wait != null && pinNow()) timer = setTimeout(sendPin, wait);
}

// The pad sends a full PIN on its own, and Enter can come while the server checks it. A second send would replace the
// first answer, and a wrong PIN would count as two tries.
function sendPin() {
  const name = who()?.name;
  const pin = pinNow();
  if (trying && trying.pin === pin && trying.name === name) return;
  const id = ++seq;
  const sent = SEND[pad().send](who(), pin, id);
  if (!sent) return say(LINK_DOWN, true);
  trying = { id, name, pin };
  // A password manager can fill the Name box last, and its list would stay open over the keys.
  picker.close();
  say('Checking…');
}

function refused(err) {
  setPin('');
  const w = wrongFeedback(err);
  clearFeedback();
  feedback(w.text, 'bad', w.ms, true);
  say(w.note, !!w.note);
}

const answered = (m) => {
  if (m.id === trying?.id) trying = null;
};
on('wsclose', () => {
  trying = null;
  settle?.();
});

onMsg('userSignInResult', (m) => {
  answered(m);
  if (m.id !== seq) return;
  if (m.ok) {
    if (asksName(L)) keepLastUser(who()?.name);
    setPin('');
    unlocked = true;
    say('');
    keepSignInToken(m);
    settle?.();
    return;
  }
  settle?.();
  refused(m.err);
});

// The step-in's lockState comes before its result and closes the pad (stepInKept), so only a refusal is left here.
on('stepInResult', (m) => {
  answered(m);
  if (m.id !== seq || !stepping() || m.ok) return;
  refused(m.err);
});

on('stepInOpen', () => {
  if (!stepOpen()) return;
  V = startStepIn(V);
  if (!stepping()) return;
  setPin('');
  clearTimeout(timer);
  render();
});

onMsg('lockState', (m) => {
  const wasStepped = steppedIn();
  noteStepState(m);
  if (owed.arrived(m)) return;
  const waited = !!settle; // this state takes the place of the one that waits
  settle = null;
  const stepWon = stepInWon(V, wasStepped, steppedIn());
  const was = waited || lockCovers(L) || V.mode === MODE.SIGN_IN || stepWon;
  const ended = heldEnded(L, m);
  heldUser = heldWho(heldUser, L, m);
  keepHeldUser(heldUser);
  lastState = m;
  L.held = !!m.held;
  L.user = m.user || '';
  L.trusted = !!m.trusted;
  L.role = m.role || '';
  L.persistent = !!m.persistent;
  L.noAutoLock = !!m.noAutoLock;
  L.pinNeeded = !!m.pinNeeded;
  L.lens = m.lens || [];
  applyCover(m);
  // The Lock ended without this tab's PIN: it stays covered, as after a sign-out from the Lock with nobody signed in.
  if (ended && !L.enforced) localLock();
  // Only the answer to our `hi` says whether the token was honored; a state sent for another
  // reason says nothing. A token the server no longer honors is forgotten.
  if (tokenStale(m, L.user)) forgetTokens();
  if (was && !L.locked && L.user && root?.classList.contains('is-on')) {
    clearTimeout(timer);
    say('');
    feedback(`Welcome, ${L.user}`, 'ok');
    welcoming = true;
  }
  const done = () => {
    settle = null;
    // A sign-in that worked ends the Lock with nobody signed in for good; other states say nothing about this pad.
    V = signInWon(V, { enforced: L.enforced, unlocked, user: L.user });
    unlocked = false;
    render();
    emit('access', { ...L });
    if (was && !stepWon && !lockCovers(L)) emit('unlocked');
  };
  // The page hears of the user only when the pad is closed, so this waits for the answer, which comes right after.
  if (welcoming && trying && !stepWon) settle = done;
  else done();
});

// enforced and locked from m, as a Public panel's page sees them. A lock that covers ends the Lock with nobody signed in.
function applyCover(m) {
  Object.assign(L, pinFreeView(m, pinFree));
  if (lockCovers(L) && letterLock) {
    letterLock.lock.cancel();
    letterLock = null;
  }
  V = lockArrived(V, lockCovers(L));
}

// The panel page says whether it runs as a Public panel; the last lockState is read again.
on('publicPanel', ({ on: free }) => {
  if (pinFree === !!free) return;
  pinFree = !!free;
  if (!lastState) return;
  applyCover(lastState);
  render();
  emit('access', { ...L });
});

on('hello', () => {
  if (!picker) return;
  picker.refresh();
  if (!root.hidden && !nameValue()) picker.set(pad().prefill(L, lastUser(), S.users));
  paint();
  // A hello can leave nobody to step in as.
  if (pad().lapses) render();
});

on('logout', () => signOutNow());

on('stepEnded', (m) => {
  if (!m.note) return;
  build();
  say(m.note, true);
});

on('login', () => {
  if (!signInOffered(L) || V.mode !== MODE.PAGE) return;
  V = startSignIn(V, false);
  render();
});

function cancelSignIn() {
  if (!padAsked(V)) return;
  const back = V.back === 'lock';
  V = signInCancelled(V);
  clearTimeout(timer);
  clearFeedback();
  if (back && !L.enforced) localLock();
  else render();
}

function localLock() {
  if (L.user) return lockNow();
  if (letterLock || L.enforced || lockCovers(L) || !S.cfg) return;
  build();
  V = lockView(V, false);
  const key = churnKey(lastLetter);
  lastLetter = key;
  letterKey.textContent = key.toUpperCase();
  letterKey.classList.add('sode__key--locked');
  letterBtn.disabled = true;
  letterNote.textContent = 'Wait a moment…';
  letterLock = {
    key,
    lock: lockout(() => {
      letterKey.classList.remove('sode__key--locked');
      letterBtn.disabled = false;
      letterNote.textContent = '';
    }),
  };
  render();
}

function dismissLocalLock() {
  if (!letterLock?.lock.ready()) return;
  letterLock.lock.cancel();
  letterLock = null;
  V = lockDismissed();
  render();
}

// "Sign in as…": ends the Lock with nobody signed in and begins a sign-in. Cancel returns to
// it. That Lock sends nothing to the server, so a tab sign-in stays in until this one succeeds.
function signInFromLock() {
  if (!letterLock || !signInAsOffered(L)) return;
  letterLock.lock.cancel();
  letterLock = null;
  V = startSignIn(V, true);
  if (!nameValue()) picker.set(prefillName(L, lastUser(), S.users));
  setPin('');
  clearTimeout(timer);
  clearFeedback();
  say('');
  render();
}

// From the held Lock, or under the Lock with nobody signed in, with someone signed in: the session ends.
function signOutFromFoot() {
  if (L.held || (V.mode === MODE.LOCK && signOutOffered(L))) signOutNow();
}

on('localLock', localLock);

// The Lock keeps the session: the server holds it, so a reload or another tab shows the pad
// until this user's PIN resumes it. The token stays for that.
function lockNow() {
  if (!L.user || stepLock()) return;
  setPin('');
  clearTimeout(timer);
  heldUser = L.user;
  keepHeldUser(heldUser);
  Object.assign(L, raiseLock(L));
  render();
  // The access event first: it drops the page's session key and stops its reads on the way (sessionkey.js). Sent
  // after, the Lock can reach Sode before such a read, which then ends in a 401.
  emit('access', { ...L });
  owed.owe();
}

// Sign out ends the session: the server ends the sign-in and revokes the token, so a reload cannot undo it.
function signOutNow() {
  if (!L.user && !L.held) return;
  forgetSignIn();
  heldUser = '';
  wsSend({ t: 'userSignOut' });
  setPin('');
  clearTimeout(timer);
  clearFeedback();
  const wasHeld = L.held;
  Object.assign(L, signedOut(L));
  if (wasHeld && !L.enforced) localLock();
  else render();
  emit('access', { ...L });
}

// Stepped in, Sign out steps out, as the server's userSignOut does; signOutNow would show the tab signed out until the
// lockState came.
function endSignIn() {
  if (steppedIn()) stepOut();
  else signOutNow();
}

// Capture phase on the window, before each key handler of the page's modules, whatever the order they load in.
window.addEventListener(
  'keydown',
  (e) => {
    const up = !!root && !root.hidden && root.classList.contains('is-on');
    // The page behind must not see a key (not a take, not Ctrl+Z). A chord is kept from the page but left to the browser.
    if (up || V.mode === MODE.LOCK) e.stopPropagation();
    if (V.mode === MODE.LOCK) {
      if (e.ctrlKey || e.metaKey || e.altKey || e.repeat) return;
      if (e.key === 'Tab' || ((e.key === 'Enter' || e.key === ' ') && e.target.closest?.('button, a'))) return;
      e.preventDefault();
      if (isLetter(e, letterLock.key) || (S.cfg?.confirmEnter && e.key === 'Enter')) dismissLocalLock();
      return;
    }
    if (up) {
      if (e.key === 'F1') e.preventDefault(); // the browser's own help would cover the Lock
      if (e.ctrlKey || e.metaKey || e.altKey) return;
      // Keep the pad's keys out of the name box; Enter in the list moves on to the PIN.
      if (e.target === nameInput && picker.key(e)) {
        e.preventDefault();
        return;
      }
      if (padAsked(V) && e.key === 'Escape') {
        e.preventDefault();
        cancelSignIn();
        return;
      }
      if (e.target === nameInput) return;
      // The field takes its own digits (typed).
      if (e.target === pinInput && /^([0-9]|Backspace)$/.test(e.key)) return;
      const k = /^[0-9]$/.test(e.key) ? e.key : e.key === 'Backspace' ? 'back' : e.key === 'Escape' ? 'clear' : e.key === 'Enter' ? 'enter' : null;
      if (k === 'enter' && e.target.closest?.('button, a')) return;
      // An Enter held on the Docs link gives the focus back, so its repeats must not send the PIN.
      if (k === 'enter' && e.repeat) return e.preventDefault();
      if (k) {
        e.preventDefault();
        press(k);
      }
      return;
    }
    // A kiosk hides the Lock bar, so its sign-out key is off too.
    if (chord(e) === 'ctrl+shift+l' && !e.repeat && L.user && !document.documentElement.hasAttribute('data-sode-kiosk')) {
      e.preventDefault();
      e.stopPropagation();
      chip?.closeMenu();
      askSignOut({ user: L.user, stepped: steppedIn() }, endSignIn);
      return;
    }
    if (chord(e) === 'ctrl+l' && !e.repeat) {
      if (L.user) {
        e.preventDefault();
        e.stopPropagation();
        lockNow();
      } else if (!L.enforced && S.cfg) {
        e.preventDefault();
        e.stopPropagation();
        localLock();
      }
    }
  },
  true,
);

const idle = createIdleShare(typeof BroadcastChannel === 'function' ? new BroadcastChannel('sode-activity') : null);
let ownActive = Date.now(); // this tab's own input, which alone feeds a step-in
const touch = () => {
  ownActive = Date.now();
  idle.touch();
};
for (const ev of ['pointerdown', 'keydown', 'wheel', 'touchstart']) window.addEventListener(ev, touch, { capture: true, passive: true });
document.addEventListener('pointermove', touch, { passive: true });
let lastPing = 0;
setInterval(() => {
  const minutes = S.cfg?.autoLockMinutes || 0;
  const stepped = steppedIn();
  if (pingDue(L, lastPing, stepActive(stepped, idle.lastActive(), ownActive), Date.now()) && wsSend({ t: 'activity' })) lastPing = Date.now();
  // The server ends an idle step-in and decides whether the original locks (internal/app/stepin.go).
  if (stepped) return;
  if (idleLock(L, idle.lastActive(), Date.now(), minutes)) lockNow();
  else if (S.cfg && localIdleLock(L, !!letterLock, idle.lastActive(), Date.now(), minutes)) localLock();
}, 5000);
