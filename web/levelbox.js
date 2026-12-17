// The Levels box: typed levels plus a picker of toggles and All/None. It gets its levels from a source function,
// so a page with no History, plans or routes can use it. Imports only core.js and levels.js.

import { el } from './core.js';
import { levelStyle, levelInputOf, parseLevelsIn, relabelLevelsFor } from './levels.js';

// ui: levels from the hello have {ui}, levels from /api/v1 have {level}.
const uiOf = (l) => l.ui ?? l.level;

// A level's color is the Look and feel > Level colors setting, else the kit's signal color of its position
// (levels.js levelStyle). The Grid panel's routed pie (gridpanellevels.js) reads the same, so one level has one color on
// every screen. --sode-c is the color of the kit's swatch (bl-level) and --sode-ink the number's ink on a filled swatch
// (base.css).
export function levelColor(node, l) {
  const st = levelStyle(l);
  node.style.setProperty('--sode-c', st.color);
  if (st.ink) node.style.setProperty('--sode-ink', st.ink);
  else node.style.removeProperty('--sode-ink');
  return node;
}

// A level in a row of levels (History, Routers, the Communication Log, a Grid Confirm): its label and its swatch. A
// level that is on is filled with its swatch. A level that is off has a muted label and no swatch, so color is never
// the only signal and the rows line up.
export function levelSlot(l, on = true) {
  const slot = el(
    'span',
    on ? 'sode__slot sode__slot--on' : 'sode__slot',
    el('span', `bl-num ${on ? 'bl-text-strong' : 'bl-text-muted'} sode__slot-label`, l.label),
    el('span', on ? 'bl-level' : 'sode__slot-none'),
  );
  return levelColor(slot, l);
}

// A pick is the kit's small button that latches (aria-pressed), with the level's swatch as a stripe under its label.
// A pick that is on is filled with its swatch (base.css). main: the sizes of the main page and the phone (sode__lpick,
// desktop.css and mobile.css). Else the size of a Grid panel, the panel editor and the setup wizard (sode__pick,
// base.css).
export function levelPicks(levels, onToggle, main = false) {
  return levels.map((l) => {
    const b = el('button', `bl-btn bl-btn--sm ${main ? 'sode__lpick' : 'sode__pick'}`, el('span', 'bl-num', l.label), el('span', 'bl-level'));
    b.type = 'button';
    b.tabIndex = -1;
    b.dataset.ui = uiOf(l);
    levelColor(b, l);
    b.setAttribute('aria-label', `Level ${l.label}`);
    b.addEventListener('click', () => onToggle(uiOf(l)));
    return b;
  });
}

// source() gives { levels, numbering, defaultLevels, prev, offered? } or null before the page has them. prev is
// { mode, max } of the numbering before the last change. offered, when set, is the subset of levels the picker
// shows and All selects; typed text still parses against all levels. hold: the event whose default is stopped so the
// picker and All do not get focus. It is 'mousedown' on desktop and 'pointerdown' on a phone, to keep the keyboard up.
// main: the main page's picks (levelPicks).
export function levelBox(input, picker, allBtn, source, { hold = 'mousedown', onChange = () => {}, main = false } = {}) {
  let none = false; // none: picker cleared to no levels (a blank box would mean default)
  // picking: the last change was a pick click. A click while every level is on and picking is false selects only that
  // level, as typing "2" does. So a set built up click by click to every level still loses a level on the next click.
  let picking = false;
  const parse = (src, text) => parseLevelsIn(text, src, none);
  const levels = () => {
    const src = source();
    return src ? parse(src, input.value) : null;
  };
  const shown = (src) => src.offered || src.levels;
  const allUi = (src) => shown(src).map(uiOf);

  function placeholder(src) {
    const def = parse(src, '') || [];
    const word = def.length === src.levels.length ? 'All' : 'default';
    return `${levelInputOf(def, src.levels, src.numbering)} (${word})`;
  }

  function render() {
    const src = source();
    if (!src) return;
    const list = parse(src, input.value);
    const on = new Set(list || []);
    input.classList.toggle('bl-input--invalid', !list);
    input.placeholder = none ? 'none' : placeholder(src);
    for (const b of picker.children) b.setAttribute('aria-pressed', String(on.has(+b.dataset.ui)));
    const full = shown(src).every((l) => on.has(uiOf(l)));
    allBtn.replaceChildren(el('span', null, 'Select'), el('span', null, full ? 'None' : 'All'));
    const def = (!none && parseLevelsIn('', src)) || [];
    const isDefault = !none && !!list && list.length === def.length && list.every((u, i) => u === def[i]);
    input.closest('.sode__keyed')?.classList.toggle('sode__keyed--default', isDefault);
  }

  function set(list) {
    picking = false;
    write(list);
  }

  function write(list) {
    const src = source();
    if (!src) return;
    none = list.length === 0;
    input.value = levelInputOf(list, src.levels, src.numbering);
    render();
    onChange();
  }

  function toggle(ui) {
    const src = source();
    if (!src) return;
    const on = new Set(levels() || []);
    const all = allUi(src).every((u) => on.has(u));
    if (all && !picking) on.clear();
    if (on.has(ui)) on.delete(ui);
    else on.add(ui);
    write([...on].sort((x, y) => x - y));
    picking = true;
  }

  // repick draws the picker again for the levels source() gives now, for example after the box moved to the levels of
  // another router. The typed text stays as it is.
  function repick() {
    const src = source();
    if (!src) return;
    const picks = shown(src);
    picker.replaceChildren(...levelPicks(picks, toggle, main));
    const odd = picks.length % 2;
    picker.classList.toggle('sode__levels--odd', !!odd);
    picker.style.setProperty('--sode-bar-cols', Math.floor(picks.length / 2) + odd);
    render();
  }

  input.addEventListener('input', () => {
    none = false;
    picking = false;
    render();
    onChange();
  });
  for (const n of [picker, allBtn]) n.addEventListener(hold, (e) => e.preventDefault());
  allBtn.addEventListener('click', () => {
    const src = source();
    if (!src) return;
    const on = new Set(levels() || []);
    set(allUi(src).every((u) => on.has(u)) ? [] : allUi(src));
  });

  return {
    levels,
    set,
    render,
    empty: () => !input.value && !none,
    clear() {
      input.value = '';
      none = false;
      picking = false;
      render();
    },
    reset() {
      const src = source();
      if (!src) return;
      input.value = relabelLevelsFor(input.value, src.levels, src.numbering, src.prev);
      repick();
    },
    repick,
  };
}
