// Hover tooltips: every data-sode-tip (setTip in core.js), and the full text of ellipsis-cut text. core.js and /log load
// it for its side effects.

// Sode draws each tip in one fixed element on document.body, where only the window can cut it. The kit's CSS tip sits
// in a wrapper around the control, and a box that clips (a modal, a scroller) cuts it off (KIT-FEEDBACK.md). placeTip
// keeps the tip inside the window and off its control's field. data-sode-tip-pos gives the tip's side and edge: 'top',
// 'start', 'end', 'top start' or 'top end'. CSS gives a wider tip with --sode-tip-w, and hides a tip with
// --sode-tip: off.
const tip = document.createElement('div');
tip.className = 'bl-tip sode__tip';
tip.hidden = true;
tip.setAttribute('aria-hidden', 'true');
document.body.append(tip);
let tipFor = null,
  used = null, // The control that was pressed. Its tip stays closed until the pointer comes again.
  pressed = [-9, -9], // The place of that press. Chrome sends a mouseover with no move when a dialog comes or goes.
  keyMove = false, // A key moved the focus. A closed dialog gives the focus back too, and that shows no tip.
  heldUntil = 0, // A press on a control that is off holds its tip this long, on a touch screen too.
  frame = 0,
  last = '';

// The tip's place in the window: under its element (over it when up), centred or lined up with one edge (align
// 'start' or 'end'). It goes on the first side with room that keeps it off avoid (see fieldBox). Else it goes on the
// first side with room. With room on neither, it goes to the side with more room. It always stays a gap inside the
// window. r is the element's box; w and h the tip's size.
export function placeTip({ r, w, h, vw, vh, align = 'center', up = false, gap = 4, avoid = null }) {
  const x = align === 'start' ? r.left : align === 'end' ? r.right - w : r.left + (r.width - w) / 2;
  const left = Math.max(gap, Math.min(x, vw - gap - w));
  const below = r.bottom + gap,
    above = r.top - gap - h;
  const sides = up ? [above, below] : [below, above];
  const fits = (top) => top >= gap && top + h <= vh - gap;
  const clear = (top) => !avoid || left + w <= avoid.left || left >= avoid.right || top + h <= avoid.top || top >= avoid.bottom;
  const top = sides.find((t) => fits(t) && clear(t)) ?? sides.find(fits) ?? (r.top > vh - r.bottom ? above : below);
  return { left, top: Math.max(gap, Math.min(top, vh - gap - h)) };
}

// The box that a tip must not cover. data-sode-tip-avoid can name it by id, for a list that the control works on. Else
// it is the parts of the element's field that do not hold the element. A field is a label and its box, a main page box
// under its head, or a wizard section under its heading. Null when there is no field.
const FIELD = '.sode__field, .sode__box, .sode-setup__section';
function fieldBox(t) {
  const keep = t.dataset.sodeTipAvoid && document.getElementById(t.dataset.sodeTipAvoid);
  if (keep) {
    const q = keep.getBoundingClientRect();
    return q.width && q.height ? q : null;
  }
  const f = t.closest(FIELD);
  if (!f) return null;
  const rs = [...f.children]
    .filter((c) => !c.contains(t))
    .map((c) => c.getBoundingClientRect())
    .filter((q) => q.width && q.height);
  if (!rs.length) return null;
  return {
    left: Math.min(...rs.map((q) => q.left)),
    top: Math.min(...rs.map((q) => q.top)),
    right: Math.max(...rs.map((q) => q.right)),
    bottom: Math.max(...rs.map((q) => q.bottom)),
  };
}

// What a tip asks for: null when a rule hides it. Else its side and edge and its width.
function tipLook(t) {
  const cs = getComputedStyle(t);
  if (cs.getPropertyValue('--sode-tip').trim() === 'off') return null;
  const pos = (t.dataset.sodeTipPos || '').split(' ');
  return {
    up: pos.includes('top'),
    align: pos.includes('end') ? 'end' : pos.includes('start') ? 'start' : 'center',
    width: cs.getPropertyValue('--sode-tip-w').trim(),
  };
}

const gapPx = () => parseFloat(getComputedStyle(document.documentElement).fontSize) / 4; // --bl-space-2

function paintTip(text) {
  const look = tipLook(tipFor);
  if (!look || !text.trim()) return void (tip.hidden = true);
  tip.textContent = text;
  // A tip of more than one line (a preset chip's preview) keeps its line breaks.
  tip.classList.toggle('sode__tip--lines', text.includes('\n'));
  tip.style.width = look.width;
  tip.hidden = false;
  const gap = gapPx();
  const { left, top } = placeTip({
    r: tipFor.getBoundingClientRect(),
    w: tip.offsetWidth,
    h: tip.offsetHeight,
    vw: innerWidth,
    vh: innerHeight,
    gap,
    avoid: fieldBox(tipFor),
    ...look,
  });
  tip.style.left = `${left}px`;
  tip.style.top = `${top}px`;
}

// Closes the tip now. A control calls it when it opens a menu over the place of its own tip (the Lock menu).
export function hideTip() {
  tip.hidden = true;
  tipFor = null;
  heldUntil = 0;
  cancelAnimationFrame(frame);
}

// A tip shows while its element is under the pointer or has keyboard focus, and moves and changes with it. So while
// the tip shows, each frame checks those, the text (a data-sode-tip that changes) and the element's place.
function follow() {
  if (!tipFor) return;
  const wanted = performance.now() < heldUntil || (!touchOnly.matches && (tipFor.matches(focusOrHover) || tipFor.control?.matches(':focus-visible')));
  if (!tipFor.isConnected || !wanted) return hideTip();
  const r = tipFor.getBoundingClientRect();
  const now = `${tipFor.dataset.sodeTip}|${r.left}|${r.top}|${r.width}|${r.height}|${innerWidth}|${innerHeight}`;
  if (now !== last) {
    last = now;
    paintTip(tipFor.dataset.sodeTip ?? '');
  }
  frame = requestAnimationFrame(follow);
}

const focusOrHover = ':hover, :focus-visible, :has(:focus-visible)';

function showTip(t) {
  if (t === tipFor) return;
  cancelAnimationFrame(frame);
  tipFor = t;
  last = '';
  follow();
}

// A control that is off with its reason: setOff or whyTip in core.js.
const isOff = (n) => n.matches('[data-sode-off], :disabled[data-sode-tip-live]');
const OFF_MS = 4000;
function sayOff(e) {
  const n = e.target instanceof Element && e.target.closest('[data-sode-tip]');
  if (!n || !isOff(n)) return;
  if (n !== tipFor) hideTip();
  heldUntil = performance.now() + OFF_MS;
  showTip(n);
}
// A disabled button gets no click, so its reason comes on the pointer.
document.addEventListener('pointerup', sayOff, true);
document.addEventListener(
  'click',
  (e) => {
    if (!(e.target instanceof Element && e.target.closest('[data-sode-off]'))) return;
    e.preventDefault();
    e.stopImmediatePropagation();
    sayOff(e);
  },
  true,
);

// Cut-off text shows in full on hover; so does data-hint where CSS sets --sode-hint: visible. Elements with their own title
// keep it. A data-sode-tip that holds the whole text already says it, so that text does not show two times.
const cutTip = document.createElement('div');
cutTip.className = 'bl-tip';
cutTip.hidden = true;
cutTip.setAttribute('aria-hidden', 'true');
document.body.append(cutTip);
let cutFor = null;
const hideCutTip = () => {
  cutTip.hidden = true;
  cutFor = null;
};

function cutOff(n) {
  for (; n instanceof HTMLElement; n = n.parentElement) {
    const cs = getComputedStyle(n);
    if (n.dataset.hint && cs.getPropertyValue('--sode-hint').trim() === 'visible') return { n, text: n.dataset.hint };
    if (cs.textOverflow !== 'ellipsis' || cs.overflowX === 'visible') continue;
    // A pixel's slack: Chrome rounds an input's scrollWidth up past text that fits.
    if (n.title || n.scrollWidth <= n.clientWidth + 1) return null;
    const text = (n instanceof HTMLInputElement ? n.value : n.textContent).replace(/\s+/g, ' ').trim();
    if (!text || n.closest('[data-sode-tip]')?.dataset.sodeTip.includes(text)) return null;
    return { n, text };
  }
  return null;
}

// Under its text, or over it without room there. When the data-sode-tip tip shows on that side, it goes past that tip.
function placeCutTip(n) {
  const gap = 4,
    w = cutTip.offsetWidth,
    h = cutTip.offsetHeight,
    r = n.getBoundingClientRect(),
    o = tip.hidden ? null : tip.getBoundingClientRect();
  let below = r.bottom + gap,
    above = r.top - gap - h;
  if (o && o.top >= r.bottom - 1) below = o.bottom + gap;
  if (o && o.bottom <= r.top + 1) above = o.top - gap - h;
  cutTip.style.left = `${Math.max(gap, Math.min(r.left, innerWidth - w - gap))}px`;
  cutTip.style.top = `${Math.max(gap, below + h <= innerHeight ? below : above)}px`;
}

// A touch screen gets no tip, since a tap leaves :hover on the button. A focus tip shows only for keyboard focus.
const touchOnly = globalThis.matchMedia?.('(hover: none)') ?? { matches: false }; // (no matchMedia in the Node tests)

document.addEventListener('mouseover', (e) => {
  if (touchOnly.matches) return;
  const t = e.target instanceof Element && e.target.closest('[data-sode-tip]');
  // By place too: a page can put a new button where the pressed one was.
  const still = Math.hypot(e.clientX - pressed[0], e.clientY - pressed[1]) <= 2;
  if (!still) {
    pressed = [-9, -9];
    if (t !== used) used = null;
  }
  if (t && t !== used && !still) showTip(t);
  else if (tipFor && t !== tipFor && !tipFor.matches(':focus-visible, :has(:focus-visible)')) hideTip();
  const c = cutOff(e.target);
  if (!c) return hideCutTip();
  if (c.n === cutFor) return;
  cutFor = c.n;
  cutTip.textContent = c.text;
  cutTip.hidden = false;
  placeCutTip(c.n);
});
document.addEventListener('mouseout', (e) => {
  if (!e.relatedTarget) hideCutTip();
});
document.addEventListener('focusin', (e) => {
  // A control outside its label (a radio beside its button label, as the kit's checked style needs) shows the
  // label's tip.
  const t =
    !touchOnly.matches &&
    e.target instanceof Element &&
    e.target.matches(':focus-visible') &&
    (e.target.closest('[data-sode-tip]') || e.target.labels?.[0]?.closest('[data-sode-tip]'));
  if (t && keyMove) showTip(t);
});
document.addEventListener('focusout', hideCutTip);
const MOVE_KEYS = new Set(['Tab', 'ArrowUp', 'ArrowDown', 'ArrowLeft', 'ArrowRight', 'Home', 'End']);
for (const type of ['pointerdown', 'keydown'])
  document.addEventListener(
    type,
    (e) => {
      keyMove = MOVE_KEYS.has(e.key);
      if (type === 'pointerdown') pressed = [e.clientX, e.clientY];
      if (tipFor && heldUntil) return hideTip();
      if (!tipFor || isOff(tipFor) || !(e.target instanceof Node) || !(tipFor.contains(e.target) || tipFor.control === e.target)) return;
      used = tipFor;
      hideTip();
    },
    true,
  );
for (const t of ['scroll', 'pointerdown', 'keydown']) document.addEventListener(t, hideCutTip, true);
