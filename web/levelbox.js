// The Levels box: typed levels plus a picker of toggles and All levels/No levels. It gets its levels from a source function,
// so a page with no History, plans or routes can use it. Imports only core.js and levels.js.

import { el } from './core.js';
import { roundLevels } from './levelcorners.js';
import { levelStyle, levelInputOf, parseLevelsIn, relabelLevelsFor } from './levels.js';

// ui: levels from the hello have {ui}, levels from /api/v1 have {level}.
const uiOf = (l) => l.ui ?? l.level;

// A level's color is the Look and feel > Level colors setting, else the kit's signal color of its position
// (levels.js levelStyle). The Grid panel's routed pie (gridpanellevels.js) reads the same, so one level has one color on
// every screen. --sode-c is the swatch's color and --sode-ink the number's ink on a filled swatch (sodeparts.css).
export function levelColor(node, l) {
  const st = levelStyle(l);
  node.style.setProperty('--sode-c', st.color);
  if (st.ink) node.style.setProperty('--sode-ink', st.ink);
  else node.style.removeProperty('--sode-ink');
  return node;
}

// The level swatch (sode-level, ADR 0015): its label over a mark in the level's color, a stripe when off and the whole
// fill when on. Every level on every screen is one.
const swatch = (tag, cls, l) => levelColor(el(tag, `sode-level ${cls}`, el('span', 'sode-level__num', l.label), el('span', 'sode-level__mark')), l);

// A level in a row of levels (History, Routers, the Communication Log, a Grid Confirm). Off keeps its box and its
// stripe, so color is never the only signal and the rows line up.
export const levelSlot = (l, on = true) => swatch('span', on ? 'sode-level--on sode__slot sode__slot--on' : 'sode__slot', l);

// A pick latches (aria-pressed): on is the fill. main: the sizes of the main page and the phone (sode__lpick,
// desktop.css and mobile.css). Else the size of a Grid panel, the panel editor and the setup wizard (sode__pick).
export function levelPicks(levels, onToggle, main = false) {
  return levels.map((l) => {
    const b = swatch('button', main ? 'sode__lpick' : 'sode__pick', l);
    b.type = 'button';
    b.tabIndex = -1;
    b.dataset.ui = uiOf(l);
    b.setAttribute('aria-label', `Level ${l.label}`);
    b.addEventListener('click', () => onToggle(uiOf(l)));
    return b;
  });
}

// source() gives { levels, numbering, defaultLevels, prev, offered? } or null before the page has them. prev is
// { mode, max } of the numbering before the last change. most, when set, is the most levels of any router. offered, when set, is the subset of levels the picker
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
    // Both words sit in one grid cell and the one not shown is invisible, so the button has the longer word's size
    // whichever it shows.
    const [now, other] = full ? ['No levels', 'All levels'] : ['All levels', 'No levels'];
    const ghost = el('span', 'sode__allword-ghost', other);
    ghost.setAttribute('aria-hidden', 'true');
    allBtn.replaceChildren(el('span', 'sode__allword', el('span', null, now), ghost));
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
    // The strip keeps the room of the router with the most levels, so All levels / No levels stays in its place.
    picker.style.setProperty('--sode-bar-room', Math.ceil(Math.max(picks.length, src.most || 0) / 2));
    if (main) roundLevels(picker);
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
    // What the box holds, for a second box of the same levels (gridpopup.js). It is 'default', 'none', the levels, or null
    // while its text is no list of levels. put writes a value.
    value: () => (none ? 'none' : input.value.trim() ? levels() : 'default'),
    put(v) {
      if (v === 'none') return set([]);
      if (v !== 'default') return set(v);
      this.clear();
      onChange();
    },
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
