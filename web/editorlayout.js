// The ready layouts of a Multiview Page: the button under the Multiview switch, and its dialog. The layout maths and the
// list of destinations are multiviewlayouts.js. An apply is one setGrid, so one undo brings back the cells and the size.
import { el, showSlot, whyTip } from './core.js';
import { btn, labeled, opt, segmented } from './formbits.js';
import { question } from './modal.js';
import { createGrid, sizeText, plural } from './gridmodel.js';
import { sameCells } from './gridundo.js';
import { LAYOUTS, layoutPlan, fillPips, layoutCells, pipsText } from './multiviewlayouts.js';
import { multiviewOn, inTakeMode } from './multiviewrules.js';
import { shapeFactor } from './cellshape.js';
import { targetChoices } from './panelnav.js';
import { createDestPick, destEntries, cellEntry } from './editordest.js';
import { tone } from './tones.js';

export function createLayoutButton(ed) {
  const open = btn('', 'Use a ready layout', () => openLayouts(ed, open), 'ed-layouts');
  open.setAttribute('aria-haspopup', 'dialog');
  return {
    node: el('div', 'sode-mvlay__open', open),
    update() {
      const off = ed.readOnly() || !multiviewOn(ed.fields());
      open.disabled = off;
      whyTip(open, !off ? '' : ed.readOnly() ? 'You cannot edit this panel.' : 'Turn on Multiview first.');
    },
  };
}

function openLayouts(ed, back) {
  const grid = ed.grid();
  const pages = ed.pages();
  const at = pages.findIndex((p) => p.id === ed.focus());
  const take = inTakeMode(ed.fields());
  let layout = LAYOUTS[0];
  let first = null;
  let dests = [];
  const own = new Map(); // place in the list -> the entry, or null, that the person chose there
  let plan = null;

  const kinds = segmented(
    'ed-layout-kind',
    'Layout',
    LAYOUTS.map((l) => [l.id, l.name]),
    (id) => {
      layout = LAYOUTS.find((l) => l.id === id);
      fill();
    },
    { full: true },
  );
  kinds.set(layout.id);
  const firstBox = createDestPick({
    ed,
    id: 'ed-layout-first',
    label: 'Destinations',
    onPick(e) {
      first = e;
      own.clear();
      fill();
    },
  });

  const pageSel = el('select', { class: 'bl-select', id: 'ed-layout-page' }, opt('', 'None'));
  const others = targetChoices(pages).filter((_, i) => i !== at);
  pageSel.append(...others.map((x) => Object.assign(opt(x.value, x.text), { disabled: x.disabled })));
  const pageField = labeled('ed-layout-page', 'All pips open', el('span', 'bl-select-wrap', pageSel));
  pageField.append(
    el(
      'span',
      'bl-hint sode__hint',
      others.length ? 'Choose the Page with the sources.' : 'This panel has no other Page yet. Set Opens Page later in the Cell tab.',
    ),
  );

  const drawing = el('div', 'sode-mvlay__pips');
  const room = el('div', { class: 'bl-panel sode-mvlay__drawing', 'aria-hidden': 'true' }, drawing);
  const grow = el('p', { class: tone('warn', 'note'), id: 'ed-layout-grow', hidden: true });
  const few = el('p', { class: tone('warn', 'note'), id: 'ed-layout-few', hidden: true });
  const count = grid.cells.length;
  const replaces = count
    ? el(
        'p',
        { class: tone('warn', 'note'), id: 'ed-layout-replaces' },
        `Page ${at + 1} has ${plural(count, 'cell')}. The layout replaces ${count > 1 ? 'them' : 'it'}.`,
      )
    : null;
  const notes = el('div', { class: 'sode-mvlay__notes', role: 'status' }, grow, few, replaces);

  // A box for each pip of the largest layout, so a press on a layout moves none. The ones it does not use are off.
  const rows = Array.from({ length: Math.max(...LAYOUTS.map((l) => l.pips.length)) }, (_, i) => {
    const id = `ed-layout-pip-${i + 1}`;
    const pick = createDestPick({
      ed,
      id,
      label: 'Destinations',
      onPick(e) {
        own.set(i, e);
        fill();
      },
    });
    const node = el('li', 'sode-mvlay__row', Object.assign(el('label', null, `Pip ${i + 1}`), { htmlFor: id }), pick.node);
    return { node, pick };
  });
  const list = el('ol', { class: 'sode-mvlay__list', 'aria-label': 'Pips' }, ...rows.map((r) => r.node));
  let marked = -1;
  const mark = (i) => {
    marked = i;
    [...drawing.children].forEach((n, k) => n.classList.toggle('bl-btn--selected', k === i));
  };
  list.addEventListener('focusin', (e) => mark(rows.findIndex((r) => r.node.contains(e.target))));
  list.addEventListener('focusout', () => mark(-1));
  drawing.addEventListener('click', (e) => {
    const i = [...drawing.children].indexOf(e.target.closest('[data-pip]'));
    if (i >= 0) rows[i].pick.input.focus();
  });

  function square(c, cls, ...kids) {
    const n = el('div', `bl-btn sode-mvlay__sq ${cls}`.trim(), ...kids);
    n.style.gridArea = `${c.r} / ${c.c} / span ${c.rs} / span ${c.cs}`;
    return n;
  }

  function fill() {
    const n = layout.pips.length;
    const filled = fillPips(destEntries(ed), first, n);
    dests = filled.map((e, i) => (own.has(i) ? own.get(i) : e));
    plan = layoutPlan(layout.id, { rows: grid.rows, cols: grid.cols, take });
    rows.forEach((r, i) => {
      r.pick.input.disabled = i >= n;
      if (document.activeElement !== r.pick.input) r.pick.set(dests[i] || null);
    });
    // Only the squares that the layout uses, each in the panel's Cell shape. The room is 16:9.
    const used = plan.take ? [...plan.pips, plan.take] : plan.pips;
    const down = Math.max(...used.map((c) => c.r + c.rs - 1));
    const over = Math.max(...used.map((c) => c.c + c.cs - 1));
    drawing.style.gridTemplate = `repeat(${down}, minmax(0, 1fr)) / repeat(${over}, minmax(0, 1fr))`;
    const wide = (over * shapeFactor(ed.fields())) / down;
    drawing.style.aspectRatio = String(wide);
    drawing.style.width = `${Math.min(1, wide / (16 / 9)) * 100}%`;
    drawing.replaceChildren(
      ...plan.pips.map((c, i) => {
        const sq = square(c, '', el('strong', null, `Pip ${i + 1}`), el('span', 'bl-truncate sode-mvlay__name', dests[i]?.label || 'None'));
        sq.dataset.pip = '';
        return sq;
      }),
      ...(plan.take ? [square(plan.take, 'bl-btn--outline', 'Take')] : []),
    );
    mark(marked);
    grow.hidden = plan.fits;
    grow.textContent = plan.fits
      ? ''
      : `This layout needs ${sizeText(plan.rows, plan.cols)}. The panel has ${sizeText(grid.rows, grid.cols)}. All Pages get the new size.`;
    const lack = first ? filled.map((e, i) => (e || own.has(i) ? 0 : i + 1)).filter(Boolean) : [];
    few.hidden = !lack.length;
    few.textContent = lack.length ? `The router has too few destinations. ${pipsText(lack)} ${lack.length > 1 ? 'have' : 'has'} none.` : '';
    showSlot(plain, plan.fits);
    showSlot(larger, !plan.fits);
  }

  function apply() {
    const page = pageSel.value;
    const now = ed.pages().find((p) => p.id === ed.focus());
    if (ed.readOnly() || !multiviewOn(ed.fields()) || ed.focus() !== pages[at].id || !sameCells(grid, { ...ed.grid(), cells: now.cells || [] })) {
      q.close(null);
      return ed.status('No layout applied: the panel changed.');
    }
    q.close(true);
    ed.setGrid(createGrid({ rows: plan.rows, cols: plan.cols, cells: layoutCells(plan, dests, page) }), { what: 'ready layout' });
    ed.status(`Page ${at + 1} has the ${layout.name} layout.${plan.fits ? '' : ` The panel is now ${sizeText(plan.rows, plan.cols)}.`}`);
  }

  // Both labels are in the button, so it has the width of the longer one.
  const plain = el('span', null, 'Apply');
  const larger = el('span', null, 'Make larger and apply');
  const go = btn('bl-btn--ok sode-mvlay__go', [plain, larger], apply, 'ed-layout-apply');

  // The Page as it is now gives the first answers.
  const old = grid.cells.filter((c) => c.kind === 'destination').sort((a, b) => a.r - b.r || a.c - b.c);
  const start = cellEntry(ed, old[0]);
  first = destEntries(ed).find((e) => e.n === start?.n && !e.off) || null;
  firstBox.set(first);
  if (old.length && old.every((c) => c.page === old[0].page) && others.some((x) => x.value && x.value === old[0].page)) pageSel.value = old[0].page;
  fill();

  const q = question({
    back,
    titleId: 'ed-layout-title',
    title: `Ready layout for Page ${at + 1}`,
    cls: 'bl-modal--lg sode-mvlay',
    rootId: 'ed-layout',
    barRoom: true,
    manual: 'multiview',
    body: [
      el('div', 'bl-field sode__field sode-mvlay__kinds', el('span', 'bl-field__label sode__field-label', 'Layout'), kinds.node),
      el(
        'div',
        'sode-mvlay__cols',
        el('div', 'sode-mvlay__set', labeled('ed-layout-first', 'First destination', firstBox.node), pageField, room),
        el(
          'div',
          'sode-mvlay__set sode-mvlay__set--pips',
          el('p', 'bl-hint sode__hint sode-mvlay__hint', 'Change a pip that is different. Empty its box for no destination.'),
          list,
          notes,
        ),
      ),
    ],
    foot: [btn('bl-btn--outline', 'Cancel', () => q.close(null), 'ed-layout-cancel'), go],
  });
  kinds.node.querySelector('input').focus();
}
