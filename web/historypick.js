// Pick mode for History (the preset editor's "Add from History..."): rows get check boxes, and a bar says what Add does.
// Mode 'boxes' is the same bar for the Add from Patch Boxes session (presetadd.js); the patch boxes stay live.
// Each layout asks picking()/pickBox() while it builds rows, redraws on 'pick' and calls bindPick(list) one time.
import { el, on, emit, S, icon, setTip, showSlot } from './core.js';
import { histRows } from './history.js';
import { presetAdd } from './presetadd.js';
import { isHop } from './tiehistoryrules.js';

// Keys: 'e<id>' (an entry, or a stacked row's newest) and 'f<group>' (a Group: all its entries).
export function indexRows(rows) {
  const m = new Map();
  const one = (e) => m.set(`e${e.id}`, { entries: [e], follows: e.follows || [] });
  for (const r of rows) {
    if (r.e) {
      one(r.e);
      continue;
    }
    const f = r.f;
    (f.shown || f.entries).forEach(one);
    (f.followers || []).forEach(one);
    m.set(`f${f.group}`, {
      entries: f.entries,
      follows: [...f.entries.flatMap((e) => e.follows || []), ...(f.followers || [])],
    });
  }
  return m;
}

// Picked keys as entries, oldest first, each one time; ok(e): a real source and an existing level. A hop entry of a tie
// take is part of the route of its destination entry, so it is no route here.
export function pickedEntries(index, keys, withFollows, ok = () => true) {
  const seen = new Map();
  for (const k of keys) {
    const x = index.get(k);
    if (!x) continue;
    for (const e of x.entries) seen.set(e.id, e);
    if (withFollows) for (const e of x.follows) seen.set(e.id, e);
  }
  return [...seen.values()].filter((e) => e.dst >= 0 && !isHop(e) && ok(e)).sort((a, b) => a.id - b.id);
}

const plural = (n) => `${n} route${n === 1 ? '' : 's'}`;
// count/addText/canAdd get the state and, in History, the routes ticked now (taken), worked out one time per redraw.
export const MODES = {
  history: {
    msg: (s) => `Choose entries for ${s.label ? `“${s.label}”` : 'the preset'}`,
    aria: 'Choose entries from History',
    follows: true,
    cancelText: 'Cancel',
    taken: (s) => pickedNow(s),
    count: (s, t) => `${s.picked.size} chosen, ${plural(t.length)}`,
    addText: (s, t) => (t.length ? `Add ${t.length}` : 'Add'),
    canAdd: (s, t) => t.length > 0,
    add(s) {
      const t = pickedNow(s);
      if (t.length) finish((x) => x.onAdd(t));
    },
    // Esc always cancels.
    escCancels: () => true,
  },
  // The preset editor's Add from Patch Boxes (presetadd.js): the bar shows while the session is active.
  boxes: {
    msg: () => `Add patches to ${presetAdd.label()}`,
    sub: 'Fill Source, Destination and Levels in the boxes, then Add (Enter).',
    aria: 'Add patches from the patch boxes',
    follows: false,
    cancelText: 'Done',
    // The patch boxes' Take reads Add in this mode (desktop.js, mobile.js), so the bar has no Add of its own.
    addShown: false,
    count: () => presetAdd.note(),
    // Esc still clears a box or closes its list first.
    escCancels: (e) => !(e.target instanceof HTMLInputElement && (e.target.value || e.target.getAttribute('aria-expanded') === 'true')),
  },
};

// { mode, label, ok(e), onAdd(takes), onCancel(), picked: Set of keys, follows }
let st = null;
export const picking = () => st?.mode === 'history';
export const isPicked = (key) => !!st?.picked.has(key);

const pickedNow = (s) => pickedEntries(indexRows(histRows(S.hist)), s.picked, s.follows, s.ok);

export function togglePick(key) {
  if (!st || !/^[ef]/.test(key)) return;
  if (st.picked.has(key)) st.picked.delete(key);
  else st.picked.add(key);
  update();
}

// opts: { label (the preset's name), ok(e), onAdd(takes), onCancel() }. Mode 'boxes' starts from the session.
export function startPick(opts) {
  if (st) return;
  st = { mode: 'history', ...opts, picked: new Set(), follows: false, note: '' };
  followsIn.checked = false;
  document.documentElement.dataset.sodePick = st.mode === 'boxes' ? 'boxes' : '';
  const chip = document.querySelector('.sode-lock__who');
  if (chip) chipSize?.observe(chip);
  update();
}

function finish(fn) {
  const s = st;
  if (!s) return;
  st = null;
  delete document.documentElement.dataset.sodePick;
  update();
  fn?.(s);
}
export const endPick = () => finish(null);
// Done in the boxes mode ends the session, and the session's event ends the bar.
const cancel = () => (st?.mode === 'boxes' ? presetAdd.done() : finish((s) => s.onCancel?.()));
on('presetAdd', () => {
  if (presetAdd.active() && !st) startPick({ mode: 'boxes' });
  else if (!presetAdd.active() && st?.mode === 'boxes') finish(null);
  else if (st?.mode === 'boxes') update();
});
const add = () => st && MODES[st.mode].add(st);

const msg = el('strong', 'bl-truncate sode__pickbar-msg');
const sub = el('span', 'bl-text-muted sode__pickbar-sub');
const count = el('span', 'sode__pickbar-note');
count.setAttribute('role', 'status');
const followsIn = el('input', 'bl-check__input');
followsIn.type = 'checkbox';
const followsBox = el('label', 'bl-check sode__pickbar-follows', followsIn, el('span', 'bl-check__label', 'Include External follow entries'));
setTip(followsBox, "Adds each chosen entry's External follow entries");
const addBtn = el('button', 'bl-btn bl-btn--ok sode__pickbar-add', 'Add');
addBtn.type = 'button';
const cancelBtn = el('button', 'bl-btn bl-btn--outline', 'Cancel');
cancelBtn.type = 'button';
// The page's Grid button hides while the bar shows, so the bar has its own (gridpopup.js opens on 'gridOpen').
const gridBtn = el('button', 'bl-btn sode__pickbar-grid', icon('sode-grid'), 'Switch to grid view');
gridBtn.type = 'button';
gridBtn.addEventListener('mousedown', (e) => e.preventDefault());
gridBtn.addEventListener('click', () => emit('gridOpen'));
// The kit's toolbar, as the page header it covers. The controls are at the right end, so the note at the left can grow
// and move no button. The hint and the note share one place, with room for the longer of the two.
const controls = el('div', 'bl-toolbar__group sode__pickbar-controls', followsBox, gridBtn, cancelBtn, addBtn);
const title = el('div', 'sode__pickbar-title', msg, el('div', 'sode__pickbar-status', sub, count));
const bar = el('div', 'bl-toolbar sode__pickbar', title, controls);
bar.setAttribute('role', 'region');
bar.setAttribute('aria-label', 'Choose entries from History');
bar.hidden = true;
document.body.append(bar);
// The phone makes the bar a row of its view (mobilehistory.js).
export const pickBar = bar;

followsIn.addEventListener('change', () => {
  if (st) {
    st.follows = followsIn.checked;
    update();
  }
});
addBtn.addEventListener('click', add);
cancelBtn.addEventListener('click', cancel);

function update() {
  bar.hidden = !st;
  if (st) {
    const m = MODES[st.mode];
    const t = m.taken?.(st) || [];
    msg.textContent = m.msg(st);
    sub.textContent = m.sub || '';
    bar.setAttribute('aria-label', m.aria);
    followsBox.hidden = !m.follows;
    cancelBtn.textContent = m.cancelText;
    clearChip();
    count.textContent = m.count(st, t);
    showSlot(sub, !count.textContent);
    addBtn.hidden = m.addShown === false;
    if (!addBtn.hidden) {
      addBtn.textContent = m.addText(st, t);
      addBtn.disabled = !m.canAdd(st, t);
    }
    gridBtn.hidden = st.mode !== 'boxes';
  }
  emit('pick');
}

// The title starts at the page content's left edge and the controls end at its right edge, as the boxes below them. The
// lock chip at the left can push the title further in, where it floats (lock.js dockChip: not in the page header).
function clearChip() {
  const chip = document.querySelector('body > .sode-lock__who');
  const r = chip && !chip.hidden ? chip.getBoundingClientRect() : null;
  const page = document.documentElement.dataset.layout === 'phone' ? null : document.getElementById('patch-view')?.getBoundingClientRect();
  const left = page?.width ? Math.floor(page.left) : 0;
  const past = r && r.width ? `${Math.ceil(r.right)}px + var(--bl-space-7)` : '0px';
  bar.style.paddingLeft = left || (r && r.width) ? `max(var(--bl-space-6), ${left}px, ${past})` : '';
  const right = page?.width ? Math.floor(bar.getBoundingClientRect().right - page.right) : 0;
  bar.style.paddingRight = right > 0 ? `max(var(--bl-space-6), ${right}px)` : '';
}
globalThis.addEventListener?.('resize', () => {
  if (st) clearChip();
});
// The chip moves when the Lock goes and grows on a sign-in, both while the bar can show.
document.addEventListener('transitionend', (e) => st && e.target.closest?.('.sode-lock__who') && clearChip());
const chipSize = globalThis.ResizeObserver ? new ResizeObserver(() => st && clearChip()) : null;

document.addEventListener(
  'keydown',
  (e) => {
    if (!st || e.key !== 'Escape') return;
    // While the Grid popup covers the bar, Esc closes the popup only (gridpopup.js).
    if (presetAdd.covered() || !MODES[st.mode].escCancels(e)) return;
    e.preventDefault();
    e.stopImmediatePropagation();
    cancel();
  },
  true,
);
on('locking', () => cancel());
on('wsclose', () => cancel());

export function pickBox(key) {
  const i = el('input', 'bl-check__input');
  i.type = 'checkbox';
  i.checked = isPicked(key);
  i.tabIndex = -1;
  return el('label', 'bl-check sode__pickbox', i, el('span', 'bl-check__label', 'Add'));
}

// A click ticks an entry or a Group, whatever it hit. The exception is the "N takes" disclosure, which still opens the Group.
export function bindPick(list) {
  list.addEventListener(
    'click',
    (e) => {
      if (!picking()) return;
      if (e.target.closest('.sode__hist-toggle')) return;
      const key = e.target.closest('[data-key]')?.dataset.key;
      if (!key || !/^[ef]/.test(key)) return;
      e.preventDefault();
      e.stopPropagation();
      togglePick(key);
    },
    true,
  );
}
