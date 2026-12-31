// A panel page has no data-inbox, so no button and no toast. The phone keeps Decline only.

import { el, icon, on, whyTip } from './core.js';
import { modal } from './modal.js';
import { makeTabs } from './tabs.js';
import { btn } from './formbits.js';
import { missingList, planRow, keepFocus } from './transfertree.js';
import { layout } from './layout.js';
import { desktopOnly } from './desktoponly.js';
import { inbox, ask, showToasts } from './inbox.js';
import { choicesFor } from './importrules.js';
import * as R from './inboxrules.js';
import { focusBox } from './dialogkeys.js';

const CAT_TEXT = { presets: 'Presets', filterSets: 'Filter sets', panels: 'Panels' };
const when = (ms) => new Date(ms).toLocaleDateString(undefined, { day: 'numeric', month: 'short' });

let signedIn = false;
const buttons = [];

function headButton(slot) {
  const count = el('span', 'bl-badge sode-inbox__count');
  const b = el('button', 'bl-btn bl-btn--ghost sode-inbox__btn', icon('inbox', false), el('span', 'sode-inbox__word', 'Inbox'), count);
  b.type = 'button';
  b.dataset.inboxButton = '';
  b.addEventListener('click', () => openDialog());
  buttons.push({ b, count, slot });
  return b;
}

// The slot hides with its button, so a page header's rule beside it goes too (bar.css). An Inbox with nothing to do
// hides the button too; the Palette's Inbox row still opens it.
function drawButtons() {
  const n = inbox.cards.length;
  const shown = signedIn && R.buttonShown(inbox);
  for (const { b, count, slot } of buttons) {
    slot.hidden = b.hidden = !shown;
    count.textContent = String(n);
    count.hidden = !n;
    b.setAttribute('aria-label', R.countLabel(n));
  }
}

const cardList = el('div', { class: 'sode-inbox__list', id: 'inbox-cards' });
const sentList = el('div', { class: 'sode-inbox__list', id: 'inbox-sent' });
const inboxPanel = el('div', null, cardList);
const sentPanel = el('div', null, sentList);
const review = el('div', { class: 'sode-inbox__review', hidden: true });
const phoneNote = el('div');
const note = el('span', { class: 'bl-hint sode__hint', id: 'inbox-note', role: 'status' });
const acceptBtn = btn('', 'Accept', () => accept(), 'inbox-accept');
const backBtn = btn('', 'Back', () => endReview());
acceptBtn.hidden = backBtn.hidden = true;
// base.css .sode__foot-end: Close is on the right alone and left of Back and Accept in a review.
const footActs = el(
  'span',
  'sode__foot-end',
  btn('', 'Close', () => close()),
  backBtn,
  acceptBtn,
);
const tabs = makeTabs([
  { id: 'inbox-tab', text: 'Inbox', panel: inboxPanel },
  { id: 'sent-tab', text: 'Sent', panel: sentPanel },
]);

let open = false;
let back = null;
let reviewing = null; // { card, plan, pick }
let busy = false;
const phone = () => layout() === 'phone';

const setNote = (t, error = false) => {
  note.textContent = t;
  note.classList.toggle('sode__error-text', error);
};

async function answer(m, ok) {
  if (busy) return;
  busy = true;
  setNote('');
  const r = await ask(m);
  busy = false;
  if (r.ok) setNote(ok);
  else setNote(r.err, true);
  drawLists();
}

function cardRow(c) {
  const acts = el('span', 'sode-inbox__acts');
  if (!phone()) acts.append(btn('bl-btn--sm', 'Accept…', () => startReview(c)));
  const decline = btn('bl-btn--sm', 'Decline', () => answer({ t: 'inboxDecline', inbox: { card: c.id } }, 'Declined.'));
  decline.dataset.decline = c.id;
  acts.append(decline);
  const row = el(
    'div',
    'sode-inbox__row',
    el(
      'div',
      'sode-inbox__what',
      el('strong', null, R.fromText(c)),
      el('span', 'bl-hint sode__hint', `${R.itemsText(c.items || [])} · sent ${when(c.at)} · expires ${when(c.expires)}`),
    ),
    acts,
  );
  row.dataset.card = c.id;
  if (c.items?.length) row.append(el('span', 'bl-hint sode__hint sode-inbox__names', c.items.map((it) => it.name).join(', ')));
  return row;
}

function sentRow(c) {
  const acts = el('span', 'sode-inbox__acts', el('span', 'bl-badge sode-inbox__state', R.stateText(c)));
  if (c.state === 'waiting' && !phone()) acts.append(btn('bl-btn--sm', 'Withdraw', () => answer({ t: 'inboxWithdraw', inbox: { card: c.id } }, 'Withdrawn.')));
  const row = el(
    'div',
    'sode-inbox__row',
    el(
      'div',
      'sode-inbox__what',
      el('strong', null, `To ${c.to}`),
      el('span', 'bl-hint sode__hint', `${c.count} ${c.count === 1 ? 'item' : 'items'} · sent ${when(c.at)}`),
    ),
    acts,
  );
  row.dataset.sent = c.id;
  return row;
}

function drawLists() {
  if (!open || reviewing) return;
  const cards = inbox.cards.map(cardRow);
  cardList.replaceChildren(...(cards.length ? cards : [el('p', 'bl-hint sode__hint', 'Inbox is empty')]));
  // Newest first, as the server sends them oldest first.
  const sent = [...inbox.sent].reverse().map(sentRow);
  sentList.replaceChildren(...(sent.length ? sent : [el('p', 'bl-hint sode__hint', 'None sent (30 days)')]));
  phoneNote.replaceChildren(phone() ? desktopOnly('accept a copy or withdraw one') : '');
}

async function startReview(c) {
  if (busy) return;
  busy = true;
  setNote('Checking…');
  const r = await ask({ t: 'inboxReview', inbox: { card: c.id, plan: { pick: {}, choices: {} } } });
  busy = false;
  if (!open) return;
  if (!r.ok) return setNote(r.err, true);
  setNote('');
  reviewing = { card: c, plan: r.plan, pick: R.acceptPick(r.plan) };
  drawReview();
}

function itemRow(cat, c, it, i) {
  const { pick } = reviewing;
  const ticked = pick.items[cat].has(it.key);
  const redraw = () => drawReview();
  return planRow({
    cat,
    it,
    ticked,
    disabled: !!c.refused || !!it.refused,
    onTick: (on) => {
      if (on) pick.items[cat].add(it.key);
      else pick.items[cat].delete(it.key);
      redraw();
    },
    broken: !!it.broken?.length,
    // The server's As is for its own choice, Rename; another choice keeps no new name.
    hint: it.refused || it.note || (it.as && (!it.clash || pick.choices[cat][it.key] === 'rename') ? `As ${it.as}` : ''),
    choice: ticked &&
      pick.choices[cat][it.key] && {
        id: `inbox-choice-${cat}-${i}`,
        options: choicesFor(cat),
        value: pick.choices[cat][it.key],
        onPick: (v) => {
          pick.choices[cat][it.key] = v;
          redraw();
        },
        lead: `You have ${it.clash}. `,
      },
    missing: it.broken?.length ? missingList(it.broken) : '',
  });
}

function drawReview() {
  const { card, plan, pick } = reviewing;
  const rows = [];
  for (const cat of R.CARD_CATS) {
    const c = plan.categories[cat];
    if (!c) continue;
    rows.push(
      el('div', 'sode__xi-head', el('strong', null, CAT_TEXT[cat]), el('span', `bl-hint sode__hint${c.refused ? ' sode__error-text' : ''}`, c.refused || '')),
    );
    rows.push(el('div', 'sode__xi-items', ...c.items.map((it, i) => itemRow(cat, c, it, i))));
  }
  keepFocus(review, () => review.replaceChildren(el('p', null, R.fromText(card)), el('div', 'sode__xi-cats', ...rows)));
  showReview(true);
  acceptBtn.disabled = !R.pickedCount(pick);
  whyTip(acceptBtn, acceptBtn.disabled ? 'Tick at least one item to accept.' : '');
}

function showReview(on) {
  dlg.title.textContent = on ? 'Accept a copy?' : 'Inbox';
  tabs.node.hidden = on;
  review.hidden = !on;
  acceptBtn.hidden = backBtn.hidden = !on;
  if (on) inboxPanel.hidden = sentPanel.hidden = true;
  else tabs.select(tabs.current());
}

function endReview() {
  reviewing = null;
  showReview(false);
  drawLists();
}

async function accept() {
  if (!reviewing || busy) return;
  busy = acceptBtn.disabled = true;
  setNote('Accepting…');
  const r = await ask({ t: 'inboxAccept', inbox: { card: reviewing.card.id, plan: R.acceptReq(reviewing.pick) } });
  busy = acceptBtn.disabled = false;
  if (!r.ok) return setNote(r.err, true);
  const failed = Object.keys(r.failed || {}).length;
  endReview();
  setNote(failed ? `Accepted. ${failed === 1 ? '1 panel was' : `${failed} panels were`} not written.` : 'Accepted.');
}

export function openDialog() {
  if (!signedIn) return;
  if (!open) back = document.activeElement;
  open = true;
  reviewing = null;
  showReview(false);
  tabs.select('inbox-tab');
  setNote('');
  drawLists();
  ask({ t: 'inboxList' });
  dlg.show();
  focusBox(dlg.dialog);
}

function close() {
  open = false;
  reviewing = null;
  dlg.hide();
  // The Inbox button hides when its last card goes, and a hidden button takes no focus.
  if (back?.isConnected && !back.closest('[hidden]')) back.focus();
}

let dlg = null;
const slots = document.querySelectorAll('[data-inbox]');
if (slots.length) {
  dlg = modal({
    titleId: 'inbox-title',
    manual: 'presetsSend',
    title: 'Inbox',
    cls: 'bl-modal--md sode-inbox',
    body: el('div', 'bl-modal__body sode-inbox__body', tabs.node, phoneNote, inboxPanel, sentPanel, review),
    foot: [note, footActs],
    onEsc: close,
  });
  for (const s of slots) s.append(headButton(s));
  showToasts(openDialog);
  on('openInbox', () => openDialog());
  drawButtons();
  on('inbox', () => {
    drawButtons();
    drawLists();
  });
  on('access', (L) => {
    signedIn = !!L.user;
    drawButtons();
    if (!signedIn && open) close();
  });
}
