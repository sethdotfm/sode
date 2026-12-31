// Add from the router, under a Grid panel's Sources or Destinations list: the router's items the panel does not have,
// narrowed by Find. A click selects (Shift-click a range, Cmd- or Ctrl-click one more) and + adds the selection. The
// keyboard has one highlight, moved by the arrows; hover does not move it. Only the rows in view have nodes, since a
// router can have thousands. Rules are editorgridrules.js.
import { el, icon, setTip } from './core.js';
import { keyLabel } from './keys.js';
import { btn } from './formbits.js';
import { axisSpan, spanMax, OVER } from './gridpanelwindow.js';
import { routerRows, findRows, addItems, selectRows, numChars, routerEmpty } from './editorgridrules.js';
import { allowed } from './rightsrules.js';
import { numText } from './routerids.js';

const ROW_REM = 2; // keep in step with .sode-rlist__row in panels.css

// o: { key, what, edge(), router(), rights(), kind, names() (the GET /names answer, routerids.js), readOnly(), fixed()
// (why adding is off, or ''), set(edge) }.
// The Live Editor's Insert (editorlivemenu.js) also gives title, at() and onAdd(ns). at() is the members index where
// the items go in (addItems), and onAdd gets the items added, in list order.
export function createRouterList(o) {
  const { key, what } = o;
  const find = el('input', 'bl-input');
  find.id = `ed-${key}-find`;
  find.type = 'search';
  find.autocomplete = 'off';
  find.spellcheck = false;
  find.placeholder = 'Name, number or range (101-140)';
  find.setAttribute('role', 'combobox');
  find.setAttribute('aria-expanded', 'true');
  find.setAttribute('aria-controls', `ed-${key}-router`);
  find.setAttribute('aria-label', `Find ${what}s on the router`);
  const FIND_TIP = `Enter: add the highlighted. ${keyLabel('shift+enter')}: add all.`;
  setTip(find, FIND_TIP);
  const count = el('span', 'bl-num bl-text-muted sode-edge__count');
  count.id = `ed-${key}-shown`;
  const addAll = btn('bl-btn--sm sode-edge__addall', '', () => addMatches());
  addAll.id = `ed-${key}-add`;
  setTip(addAll, keyLabel('shift+enter'));
  const box = el('div', 'bl-panel sode-rlist');
  box.id = `ed-${key}-router`;
  box.setAttribute('role', 'listbox');
  box.setAttribute('aria-multiselectable', 'true');
  box.setAttribute('aria-label', `${what[0].toUpperCase()}${what.slice(1)}s on the router`);
  const field = el('div', 'sode-rlist__field');
  box.append(field);
  // It takes the place of the list, so the parts over it stay.
  const empty = el('p', 'bl-hint bl-panel sode-rlist sode-rlist__empty');
  empty.id = `ed-${key}-router-empty`;
  empty.setAttribute('role', 'status');
  const search = el('div', 'bl-input-group sode-rlist__find', find, el('span', 'bl-input-group__addon', icon('search')));
  const selNote = el('span', 'bl-hint bl-num sode-edge__sel');
  selNote.id = `ed-${key}-rsel`;
  selNote.setAttribute('role', 'status');
  const ADD_TIP = 'Add selected';
  const addSel = btn('bl-btn--ghost bl-btn--icon bl-btn--sm', '', () => addPicked());
  addSel.append(icon('plus'));
  addSel.id = `ed-${key}-add-sel`;
  addSel.setAttribute('aria-label', 'Add the selected ones');
  setTip(addSel, ADD_TIP);
  // Their tips never cover the list's first rows (tooltip.js fieldBox).
  for (const n of [find, addAll, addSel]) n.dataset.sodeTipAvoid = box.id;
  const acts = el('div', 'sode-edge__acts', selNote, el('span', 'sode-panels__spacer'), addAll, addSel);
  acts.setAttribute('role', 'toolbar');
  acts.setAttribute('aria-label', `Selected ${what}s on the router`);
  const node = el(
    'section',
    'sode-edge__part sode-edge__add',
    el('div', 'sode-edge__head', el('h3', 'sode-edge__h3', o.title || 'Add from the router', count)),
    el('div', 'sode-rlist__bar', search),
    acts,
    box,
    empty,
  );

  let text = '';
  let hi = 0; // the highlighted row, an index in shown
  let sel = { selected: new Set(), anchor: null }; // router numbers, as in the panel's list (selectRows)
  let rows = [];
  let shown = [];
  let rowsKey = [];
  let shownKey = [];
  const pool = [];
  const texts = new WeakMap(); // row -> its Text nodes
  let rowPx = 0;

  function compute() {
    const now = [o.router(), o.edge(), o.rights()];
    if (!now.every((x, i) => x === rowsKey[i])) {
      rowsKey = now;
      rows = routerRows(now[0], now[1], now[2], o.kind);
      // From every row, not the found ones, so the names keep their edge while Find changes.
      box.style.setProperty('--sode-num-ch', String(numChars(rows, numText(o.names()))));
    }
    const s = [rows, text, o.names()];
    if (!s.every((x, i) => x === shownKey[i])) {
      shownKey = s;
      shown = findRows(rows, text, s[2]);
    }
    // An add takes the row out, so the next one slides into the highlight.
    hi = Math.max(0, Math.min(hi, shown.length - 1));
    // What Find hides or the panel now has leaves the selection.
    const left = new Set(shown.map((r) => r.n));
    if ([...sel.selected].some((n) => !left.has(n))) {
      sel = { selected: new Set([...sel.selected].filter((n) => left.has(n))), anchor: left.has(sel.anchor) ? sel.anchor : null };
    }
  }

  function makeRow() {
    const num = document.createTextNode('');
    const name = document.createTextNode('');
    const r = el('div', 'sode-rlist__row', el('span', 'bl-num bl-text-muted sode-pages__num', num), el('span', 'sode-pages__name', name));
    r.setAttribute('role', 'option');
    r.hidden = true;
    texts.set(r, { num, name });
    field.append(r);
    return r;
  }

  // Pooled rows move from item to item, so everything a row shows is set here from state.
  function drawRows() {
    rowPx = parseFloat(getComputedStyle(document.documentElement).fontSize) * ROW_REM || rowPx;
    const view = box.clientHeight;
    field.style.setProperty('--sode-rows', String(shown.length));
    find.removeAttribute('aria-activedescendant');
    if (!view || !rowPx) return;
    const axis = { n: shown.length, pins: 0, size: rowPx, head: 0, offset: box.scrollTop, view, over: OVER };
    const need = spanMax(axis);
    while (pool.length < need) pool.push(makeRow());
    const { lo, hi: end } = axisSpan(axis);
    const num = numText(o.names());
    pool.forEach((r, k) => {
      const i = lo + k;
      const row = i < end ? shown[i] : null;
      r.hidden = !row;
      if (!row) return r.removeAttribute('data-n');
      r.dataset.n = String(row.n);
      r.id = `ed-${key}-opt-${row.n}`;
      r.style.setProperty('--sode-i', String(i));
      r.setAttribute('aria-selected', String(sel.selected.has(row.n)));
      r.classList.toggle('is-cur', i === hi);
      if (i === hi) find.setAttribute('aria-activedescendant', r.id);
      const t = texts.get(r);
      setText(t.num, num(row.n));
      setText(t.name, row.name || `${what} ${num(row.n)}`);
    });
  }
  const setText = (t, s) => t.data !== s && (t.data = s);

  function drawState() {
    const why = o.fixed?.() || '';
    const off = o.readOnly() || !!why;
    count.textContent = text ? `${shown.length} of ${rows.length}` : String(rows.length);
    addAll.textContent = text && shown.length ? `Add all ${shown.length}` : 'Add all';
    addAll.disabled = off || !text || !shown.length;
    const n = sel.selected.size;
    selNote.textContent = `${n} selected`;
    addSel.disabled = off || !n;
    setTip(addSel, why || ADD_TIP);
    find.disabled = !!why;
    setTip(find, why || FIND_TIP);
    node.toggleAttribute('data-off', !!why);
    // While Follow the router is on nothing can be added, so the part hides.
    node.hidden = !!why;
    box.hidden = !shown.length;
    empty.hidden = !!shown.length;
    empty.textContent = shown.length || why ? '' : emptyWords();
  }

  function emptyWords() {
    const all = (o.router() || []).filter((x) => allowed(o.rights(), o.kind, x.n));
    return routerEmpty({ what, text, found: text ? findRows(all, text, o.names()).length : 0, all: all.length, left: rows.length });
  }

  function paint() {
    compute();
    drawRows();
    drawState();
  }

  // An add on an "all" edge would make it a list and end Follow the router, so fixed() stops it.
  const add = (ns) => {
    if (o.readOnly() || o.fixed?.()) return;
    const was = o.edge();
    const next = addItems(was, o.router(), new Set(ns), o.at ? { at: o.at() } : {});
    if (next === was) return;
    o.set(next);
    const had = new Set(Array.isArray(was?.members) ? was.members : []);
    o.onAdd?.(next.members.filter((n) => !had.has(n)));
  };
  function addMatches() {
    if (text && shown.length) add(shown.map((r) => r.n));
  }
  function addPicked() {
    if (!sel.selected.size) return;
    const ns = [...sel.selected];
    sel = { selected: new Set(), anchor: null };
    add(ns);
    paint();
  }

  // Scrolls the least that shows the highlighted row.
  function reveal() {
    const top = hi * rowPx;
    if (top < box.scrollTop) box.scrollTop = top;
    else if (top + rowPx > box.scrollTop + box.clientHeight) box.scrollTop = top + rowPx - box.clientHeight;
    drawRows();
  }

  find.addEventListener('input', () => {
    text = find.value;
    hi = 0;
    box.scrollTop = 0;
    paint();
  });
  find.addEventListener('keydown', (e) => {
    if (e.isComposing || e.altKey || e.ctrlKey || e.metaKey) return;
    const step = { ArrowDown: 1, ArrowUp: -1, PageDown: 10, PageUp: -10 }[e.key];
    if (step && shown.length) {
      e.preventDefault();
      hi = Math.max(0, Math.min(shown.length - 1, hi + step));
      return reveal();
    }
    if (e.key !== 'Enter') return;
    e.preventDefault();
    if (e.shiftKey) return addMatches();
    if (shown[hi]) add([shown[hi].n]);
  });
  // Shift-click would also mark the page's text.
  box.addEventListener('mousedown', (e) => e.shiftKey && e.preventDefault());
  box.addEventListener('click', (e) => {
    const r = e.target.closest('[data-n]');
    if (!r || o.fixed?.()) return;
    hi = Number(r.style.getPropertyValue('--sode-i')) || 0;
    sel = selectRows(sel, shown, Number(r.dataset.n), { shift: e.shiftKey, toggle: e.metaKey || e.ctrlKey });
    drawRows();
    drawState();
  });
  box.addEventListener('scroll', drawRows, { passive: true });
  // A list with no height yet (a Buttons panel, or before layout) draws nothing until it has one.
  new ResizeObserver(drawRows).observe(box);

  return { node, paint };
}
