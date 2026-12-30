// One box that finds a destination by name or number, for the Cell tab and the ready layouts (editorlayout.js). Its match
// list lies over what is around it, so no control moves.
import { el } from './core.js';
import { chord, resultStep } from './keys.js';
import { findEntries, rankFind, offTag } from './findrules.js';
import { numText } from './routerids.js';
import { myItemRights } from './editorrights.js';
import { destPatch } from './multiviewlayouts.js';
import { fitLevels, noneFit, allLevelsNote } from './editorlevels.js';

const SHOWN = 100; // rows drawn around the highlighted one; typing narrows the rest
let seq = 0;

export const destEntries = (ed) =>
  findEntries(ed.routerNames(), null, myItemRights(ed.places()), { places: ed.places() }).filter((e) => e.category === 'destination');

// A cell's destination as an entry, also when the router no longer has it. null for a cell with none.
export function cellEntry(ed, cell) {
  if (!Number.isInteger(cell?.n)) return null;
  const n = ed.places().id(cell.router || '', cell.n);
  return destEntries(ed).find((e) => e.n === n) || { n, num: numText(ed.routerNames())(n), label: ed.names().destination(n) };
}

const text = (e) => (e ? `${e.num} ${e.label}` : '');

// onPick gets an entry, or null when the box is emptied. set() never calls it.
export function createDestPick({ ed, id, label, onPick }) {
  let value = null;
  let results = [];
  let hi = 0;
  const input = el('input', { class: 'bl-input', type: 'search', id, autocomplete: 'off', spellcheck: false, placeholder: 'None', role: 'combobox' });
  const list = el('ul', { class: 'bl-menu sode-destpick__list', id: `destpick-${++seq}`, role: 'listbox', 'aria-label': label, hidden: true });
  input.setAttribute('aria-autocomplete', 'list');
  input.setAttribute('aria-controls', list.id);
  input.setAttribute('aria-expanded', 'false');
  const node = el('div', 'bl-menu-wrap sode-destpick', input, list);

  function row(e, i) {
    const li = el(
      'li',
      `bl-menu__item${i === hi ? ' active sode-cursor' : ''}`,
      el('span', 'sode__num', String(e.num)),
      el('span', 'sode-find__name', e.label),
    );
    if (e.off) {
      li.classList.add('sode__menu-off');
      li.append(el('span', 'sode__menu-tag', offTag(e)));
    }
    li.id = `${list.id}-${i}`;
    li.dataset.i = String(i);
    li.setAttribute('role', 'option');
    li.setAttribute('aria-selected', String(i === hi));
    li.setAttribute('aria-disabled', String(!!e.off));
    return li;
  }

  function paint() {
    const from = Math.max(0, hi - SHOWN / 2);
    const rows = results.slice(from, from + SHOWN).map((e, i) => row(e, from + i));
    const none = ed.routerNames()?.destinations ? 'No destination matches.' : 'Loading the router names.';
    list.replaceChildren(...(rows.length ? rows : [el('li', 'bl-text-muted sode-find__none', none)]));
    if (rows.length) input.setAttribute('aria-activedescendant', `${list.id}-${hi}`);
    else input.removeAttribute('aria-activedescendant');
    // Not scrollIntoView, which also scrolls the page and so moves the box.
    const at = list.querySelector('.active');
    if (!at) return;
    const over = at.offsetTop + at.offsetHeight - list.clientHeight;
    if (at.offsetTop < list.scrollTop) list.scrollTop = at.offsetTop;
    else if (over > list.scrollTop) list.scrollTop = over;
  }

  function open() {
    // The text of the present destination finds nothing new, so the box opens on the whole list, at that destination.
    const now = input.value === text(value);
    results = rankFind(destEntries(ed), now ? '' : input.value);
    hi =
      now && value
        ? Math.max(
            0,
            results.findIndex((e) => e.n === value.n),
          )
        : 0;
    if (list.hidden) {
      list.hidden = false;
      input.setAttribute('aria-expanded', 'true');
      const box = input.getBoundingClientRect();
      const room = node.closest('.bl-modal__body, .sode-ed__side')?.getBoundingClientRect();
      const under = Math.min(room?.bottom ?? innerHeight, innerHeight) - box.bottom;
      const over = box.top - Math.max(room?.top ?? 0, 0);
      node.toggleAttribute('data-up', under < parseFloat(getComputedStyle(list).maxHeight) && over > under);
    }
    paint();
  }

  function close() {
    list.hidden = true;
    input.setAttribute('aria-expanded', 'false');
    input.removeAttribute('aria-activedescendant');
  }

  function set(e) {
    value = e;
    input.value = text(e);
  }

  function pick(e) {
    if (!e || e.off) return;
    set(e);
    close();
    onPick(e);
  }

  input.addEventListener('focus', () => {
    input.select();
    open();
  });
  input.addEventListener('click', () => list.hidden && open());
  input.addEventListener('blur', () => {
    close();
    input.value = text(value);
  });
  input.addEventListener('input', () => {
    if (!input.value && value) {
      value = null;
      onPick(null);
    }
    open();
  });
  input.addEventListener('keydown', (e) => {
    const step = resultStep(e, results.length);
    const key = chord(e);
    if (step && !list.hidden) {
      hi = (hi + step + results.length) % results.length;
      paint();
    } else if (step || (key === 'enter' && list.hidden)) open();
    else if (key === 'enter') pick(results[hi]);
    else if (key === 'escape' && !list.hidden) {
      close();
      input.value = text(value);
      e.stopPropagation(); // the dialog stays open
    } else return;
    e.preventDefault();
  });
  list.addEventListener('pointerdown', (e) => e.preventDefault()); // keeps the focus in the box
  list.addEventListener('mousedown', (e) => e.preventDefault());
  list.addEventListener('click', (e) => {
    const li = e.target.closest('[data-i]');
    if (li) pick(results[Number(li.dataset.i)]);
  });

  return { node, input, set };
}

// The Cell tab's Destination field, for one selected Destination cell. patch keeps the cell's other fields, so a pip
// keeps the Page that it opens.
export function createDestField({ ed, patch }) {
  const onPick = (e) => {
    const lost = !!e && now?.router !== e.router && noneFit(e.router, now?.levels);
    patch((x) => destPatch(x, e, fitLevels), 'destination', ['destination']);
    if (lost) ed.status(allLevelsNote(1));
  };
  const pick = createDestPick({ ed, id: 'ed-cell-dest', label: 'Destinations', onPick });
  const node = el('div', 'sode__field', Object.assign(el('label', null, 'Destination'), { htmlFor: 'ed-cell-dest' }), pick.node);
  let shown = '';
  let now = null;
  return {
    node,
    update(cells) {
      const c = cells.length === 1 && cells[0].kind === 'destination' ? cells[0] : null;
      now = c;
      node.hidden = !c;
      if (!c) return void (shown = '');
      pick.input.disabled = ed.readOnly();
      // What a person types stays until another cell shows.
      const key = `${c.r},${c.c}`;
      if (key === shown && document.activeElement === pick.input) return;
      shown = key;
      pick.set(cellEntry(ed, c));
    },
  };
}
