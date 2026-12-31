// Puts the names of the cells of a Buttons panel and of its editor on their lines (namefitrules.js). It does this again when
// the grid has a new size. The size that CSS gives is the largest one; --sode-name-fs takes its place (panels.css, sodeparts.css).
import { el } from './core.js';
import { fitName } from './namefitrules.js';

const NAMES = '.sode-panel__text, .sode-tile__cut, .sode-tile__name, .sode-ed__text';
const FLOOR_REM = 0.75;
const TINY = 0.75; // the part of the floor that two lines in a low cell can go down to

const canvas = globalThis.document?.createElement('canvas').getContext('2d');
let widths = new Map();
function wideIn(css) {
  const font = `${css.fontWeight} 100px ${css.fontFamily}`;
  return (text) => {
    const key = `${font} ${text}`;
    if (!widths.has(key)) {
      if (widths.size > 5000) widths = new Map();
      canvas.font = font;
      widths.set(key, canvas.measureText(text).width / 100);
    }
    return widths.get(key);
  };
}
// The bar under the grid of a phone: its buttons have one text size.
const inBar = (b) => !!b.closest('.sode-panel__ends');
function oneSize(bar, fixed, floor, fits) {
  const from = Math.max(...bar.flatMap((b) => fits.get(b).map((x) => x.base || 0)));
  for (const b of bar) fits.set(b, measure(b, fixed(b), floor, from));
  const size = Math.min(
    ...bar.flatMap((b) =>
      fits
        .get(b)
        .filter((x) => x.n.localName !== 'small')
        .map((x) => x.fit.size),
    ),
  );
  for (const b of bar) for (const x of fits.get(b)) if (x.n.localName !== 'small') x.fit.size = size;
}
const px = (v) => parseFloat(v) || 0;
const high = (n) => (n && getComputedStyle(n).position !== 'absolute' ? n.offsetHeight : 0);

// Large text is in .sode-tile__main, which has its size, and with an icon on Back.
const sizeNode = (n) => (n.classList.contains('sode-tile__cut') ? n.parentElement : n);

function reset(n) {
  n._full ??= n.textContent;
  if (n.firstElementChild) n.textContent = n._full;
  n.hidden = false;
  n.removeAttribute('role');
  n.removeAttribute('aria-label');
  sizeNode(n).style.removeProperty('--sode-name-fs');
}

// What each name of a cell gets. Only reads. fixed: the cell keeps its height, so its names share that.
// base: the size to start from, in place of the one from CSS.
function measure(b, fixed, rem, from = 0) {
  const names = [...b.querySelectorAll(NAMES)].filter((n) => !n._full.includes('\n'));
  if (!b.clientWidth || b.dataset.hideText || !names.length) return [];
  const box = getComputedStyle(b);
  // A Text size or a Font size under 100% is a choice of the panel's author, so it lowers the floor.
  const chosen = (k) => px(box.getPropertyValue(k)) || 1;
  const rem1 = rem * Math.min(1, chosen('--panel-fs') * chosen('--cell-fs'));
  const words = b.querySelector(':scope > .sode-tile__words');
  const pad = getComputedStyle(words || names[0]);
  const w = b.clientWidth - px(box.paddingLeft) - px(box.paddingRight) - px(pad.paddingLeft) - px(pad.paddingRight);
  const gap = px(box.rowGap);
  const art = b.dataset.labelPos && b.querySelector(':scope > .sode-panel__art') ? 0.6 : 1;
  // The strip, an ID, an icon or the step of a guard has its room first.
  const others = [...(words || b).querySelectorAll(':scope > :not(.sode-panel__art, .sode-panel__status-mark, .sode-panel__mark, .bl-sr-only)')].filter(
    (n) => !names.includes(n) && !names.some((x) => n.contains(x)),
  );
  const row = !words && box.flexDirection === 'row';
  let left = Infinity;
  if (fixed)
    left =
      (words ? b.clientHeight - high(b.querySelector(':scope > .sode-tile__state')) : b.clientHeight - px(box.paddingTop) - px(box.paddingBottom)) * art -
      (row ? 0 : others.reduce((sum, n) => sum + high(n) + gap, 0));
  const beside = row ? others.reduce((sum, n) => sum + n.offsetWidth + gap, 0) : 0;
  const out = [];
  // The small line is the source that is on now, so both lines go under the floor before it goes away.
  const floor = names.length > 1 ? Math.min(rem1, Math.max(left / 2.5, rem1 * TINY)) : rem1;
  const low = left < 2 * floor && names.length > 1;
  // The small line is at the floor where the large name needs the room for its two lines.
  const tight = left < 4 * 1.25 * floor;
  // The small lines first; the large name has the rest.
  const small = (n) => n.localName === 'small' || n.classList.contains('sode-tile__name');
  for (const n of names.toSorted((a, z) => small(z) - small(a))) {
    const own = sizeNode(n);
    const css = getComputedStyle(own);
    if (low && n.localName === 'small') {
      out.push({ n, low });
      continue;
    }
    if (css.display === 'none' || getComputedStyle(n).display === 'none') continue;
    const css0 = px(css.fontSize);
    const base = tight && small(n) ? floor : from || css0;
    const lead = px(css.lineHeight) / css0 || 1.25;
    const ask = {
      w: w - beside,
      h: small(n) ? left * 0.4 : left,
      base,
      floor,
      lead,
      lines: n.classList.contains('sode-tile__name') ? 1 : 2,
      extra: own.classList.contains('sode-tile__back') ? 1.2 : 0,
      space: px(css.letterSpacing),
      wide: wideIn(css),
    };
    let fit = fitName(n._full, ask);
    // Beside its ID, or under it: the better one.
    const id = n.parentElement.classList.contains('sode-panel__withid') && n.parentElement.querySelector('.sode-panel__id');
    if (id) {
      const under = fitName(n._full, { ...ask, h: ask.h - id.offsetHeight });
      fit = fitName(n._full, { ...ask, w: ask.w - id.offsetWidth - px(getComputedStyle(n.parentElement).columnGap) });
      if (fit.cut !== under.cut ? fit.cut : under.size > fit.size) fit = under;
    }
    left -= fit.lines.length * fit.size * lead + gap;
    out.push({ n, own, base: css0, fit });
  }
  return out;
}

function put(b, fits) {
  for (const { n, own, base, fit, low } of fits) {
    n.hidden = !!low;
    if (low) continue;
    if (Math.abs(fit.size - base) > 0.05) own.style.setProperty('--sode-name-fs', `${fit.size.toFixed(2)}px`);
    n.dataset.fit = '';
    n.replaceChildren(...fit.lines.map((l, i) => el('span', 'sode-name__line', i < fit.lines.length - 1 ? `${l} ` : l)));
    if (!fit.cut) continue;
    n.setAttribute('role', 'img');
    n.setAttribute('aria-label', n._full);
  }
  const cut = fits.filter((x) => x.fit?.cut).map((x) => x.n._full);
  tipCut(b, cut.join(', '));
}

// The full names are the tip of a cell that cuts one. The reason that a cell is off comes before it (core.js whyTip).
function tipCut(b, text) {
  const at = b.hasAttribute('data-sode-tip-live') ? 'data-sode-tip-live' : 'data-sode-tip';
  const was = b.getAttribute(at) || '';
  if (was && was !== b._cutTip) return;
  b._cutTip = text;
  if (text) b.setAttribute(at, text);
  else if (was) b.setAttribute(at, '');
  if (!text && at === 'data-sode-tip') b.removeAttribute(at);
}

const states = new WeakMap();
const shown = new Set();
globalThis.document?.fonts?.addEventListener?.('loadingdone', () => {
  widths = new Map();
  for (const ref of shown) {
    const s = ref.deref();
    if (s) s.all();
    else shown.delete(ref);
  }
});

// nodes are the cells of the grid in host. A cell whose words changed (_fresh) is measured, and each one on a new size.
// before() places the cells first. Reads and writes are apart, so the page is laid out one time.
export function fitNames(host, nodes, fixed, before) {
  let s = states.get(host);
  if (!s) {
    s = { key: '', nodes: [], fixed };
    s.run = () => {
      s.before?.();
      const key = `${host.clientWidth} ${host.clientHeight} ${getComputedStyle(host).fontSize}`;
      const some = s.nodes.some((b) => b._fresh && inBar(b));
      const due = key === s.key ? s.nodes.filter((b) => b._fresh || (some && inBar(b))) : s.nodes;
      if (!due.length || !host.clientWidth) return;
      for (const b of due) for (const n of b.querySelectorAll(NAMES)) reset(n);
      const floor = FLOOR_REM * px(getComputedStyle(document.documentElement).fontSize);
      const fits = new Map(due.map((b) => [b, measure(b, s.fixed(b), floor)]));
      const bar = due.filter(inBar);
      if (bar.length) oneSize(bar, s.fixed, floor, fits);
      due.forEach((b) => {
        put(b, fits.get(b));
        b._fresh = false;
      });
      s.key = `${host.clientWidth} ${host.clientHeight} ${getComputedStyle(host).fontSize}`;
    };
    s.all = () => {
      s.key = '';
      s.run();
    };
    states.set(host, s);
    shown.add(new WeakRef(s));
    new ResizeObserver(() => s.run()).observe(host);
  }
  Object.assign(s, { nodes, fixed, before });
  s.run();
}
