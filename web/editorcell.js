// The sidebar's Cell tab: the selected cells' settings, or on a Grid panel the selected rows' artwork. Fields are built
// one time and updated in place, so typing a caption keeps the caret.
import { el, routerData, setTip } from './core.js';
import { check, field } from './formbits.js';
import { single, setCells, selCells, cellLevelsPatch, LEVEL_KINDS } from './gridmodel.js';
import { kindLabel } from './editorrules.js';
import { fontPercent } from './sidebarrules.js';
import { createLevelBoxes, fitLevels, noneFit, allLevelsNote } from './editorlevels.js';
import { createArtControl } from './editorart.js';
import { createDefaultRow } from './editordefault.js';
import { createPageTarget } from './editorpagetarget.js';
import { createDestField } from './editordest.js';
import { createFacts } from './editorfacts.js';
import { createShowBoxes } from './editorshow.js';
import { createColorField } from './editorcolor.js';
import { withDefault } from './panellook.js';
import { isHeading } from './pagecells.js';
import { isGridPanel } from './gridpaneledges.js';
import { artToolPlan, applyArtTool, leftNote, sharedLabel } from './arttoolrules.js';
import { plural } from './gridclip.js';

const CAPTION_MAX = 40;

// Keep what the user is typing: a focused field is only overwritten when another cell is shown.
const put = (input, value, force) => {
  if ((force || input !== document.activeElement) && input.value !== value) input.value = value;
};
// The value every target has, or '' when they differ.
const same = (xs, k) => (xs.every((x) => (x[k] ?? '') === (xs[0][k] ?? '')) ? (xs[0][k] ?? '') : '');

// picked() gives the Grid panel's list with selected rows ({ list, rows }), or null.
export function createCellTab(ed, { picked }) {
  const node = el('div', 'sode-side__tab');
  const hint = el('p', 'bl-hint sode__hint');
  const form = el('div', 'sode-side__form');
  let at = '';

  const kindLine = el('h3', 'bl-section__title sode-side__h');
  kindLine.id = 'ed-cell-kind';
  const caption = el('input', 'bl-input');
  caption.id = 'ed-cell-caption';
  caption.maxLength = CAPTION_MAX;
  caption.autocomplete = 'off';
  const captionField = field('ed-cell-caption', 'Text on the cell', caption);
  const captionHint = el('span', 'bl-hint sode__hint');
  captionField.append(captionHint);
  // The boxes show the levels of the first cell's router, and a cell on another router gets those that its router has.
  const levelsRouter = () => cells().find((x) => LEVEL_KINDS.includes(x.kind))?.router || routerData('').uid;
  const levelBoxes = createLevelBoxes({
    ed,
    onPatch(v) {
      const lost = cells().filter((x) => LEVEL_KINDS.includes(x.kind) && noneFit(x.router, v)).length;
      patch((x) => cellLevelsPatch(x, fitLevels(x.router || levelsRouter(), v), levelsRouter()), null, LEVEL_KINDS);
      if (lost) ed.status(allLevelsNote(lost));
    },
  });
  const levelNote = el('span', 'bl-hint sode__hint');
  const levelField = el('div', 'sode__field', el('span', 'sode__field-label', 'Levels'), levelBoxes.node, levelNote);
  const size = el('input', 'bl-input');
  size.id = 'ed-cell-size';
  size.type = 'number';
  size.min = '50';
  size.max = '200';
  size.inputMode = 'numeric';
  size.placeholder = '100';
  const sizeNote = el('span', 'bl-hint sode__hint');
  sizeNote.setAttribute('role', 'status');
  const sizeField = el(
    'div',
    'sode__field sode-side__inline',
    Object.assign(el('label', null, 'Font size'), { htmlFor: 'ed-cell-size' }),
    // The kit's number field with its unit in an input group addon.
    el('div', 'bl-input-group bl-w-md', el('span', 'bl-number-wrap sode-number', size), el('span', 'bl-input-group__addon', '%')),
  );
  const sizeRow = el('div', 'sode-side__sizerow', sizeField, sizeNote);
  const artNote = el('p', 'bl-hint sode__hint');
  artNote.id = 'ed-cell-art-note';
  artNote.setAttribute('role', 'status');
  const facts = createFacts(ed);
  const showId = check('Show ID', { id: 'ed-cell-showid', onChange: (on) => patch({ showId: on || undefined }, null, LEVEL_KINDS) });
  setTip(showId.label, 'Shows the ID on the panel page too. The editor always shows it.');
  const art = createArtControl({
    ed,
    icons: true,
    beside: showId.label,
    set: (v) => artChoice({ a: v }),
    setB: (v) => artChoice({ b: v }),
    setLabel: (v) => artChoice({ label: v }),
    setHideText: (v) => picked()?.list.hideText(v),
  });
  const deflt = createDefaultRow({ ed, patch, done: () => update() });
  const dest = createDestField({ ed, patch });
  const target = createPageTarget({ ed, patch });
  const show = createShowBoxes({ ed, patch });
  const color = createColorField({ ed, patch });
  const cellOnly = [facts.node, captionField, sizeRow, levelField, dest.node, target.node, show.node, color.node];
  form.append(kindLine, facts.node, dest.node, target.node, show.node, captionField, sizeRow, color.node, levelField, art.node, artNote, deflt.node);
  node.append(hint, form);

  // The cells the fields edit: the one cell, or every whole cell in the selection.
  const cells = () => {
    const c = single(ed.grid());
    return c ? [c] : selCells(ed.grid());
  };
  // p is a patch, or a function of the cell giving one. kinds limits it to cells of those kinds. join: typing in one
  // field is one undo step, not one per key.
  function patch(p, join, kinds) {
    const cs = cells().filter((x) => !kinds || kinds.includes(x.kind));
    if (!cs.length) return;
    const key = cs.map((x) => `${x.r} ${x.c}`).join(' ');
    ed.setGrid(
      setCells(ed.grid(), cs, (x) => (typeof p === 'function' ? p(x) : p)),
      { what: 'cell edit', join: join && `${join} ${key}` },
    );
  }

  // One artwork choice on the selection: a Grid panel's selected rows, or the selected cells.
  function artChoice(choice) {
    const g = picked();
    let left = 0;
    let unit = 'cell';
    if (isGridPanel(ed.fields())) {
      if (!g) return;
      left = g.list.art(choice);
      unit = 'row';
    } else {
      const plan = artToolPlan(ed.grid(), choice, ed.fillOrder(), ed.defaults());
      if (!plan) return;
      ed.setGrid(applyArtTool(ed.grid(), plan), { what: 'artwork' });
      left = plan.left;
    }
    artNote.textContent = leftNote(left, unit);
  }

  caption.addEventListener('input', () => patch({ caption: caption.value.trim() ? caption.value : undefined }, 'caption'));
  size.addEventListener('input', () => {
    const t = size.value.trim();
    if (t === '') return void ((sizeNote.textContent = ''), patch({ fontSize: undefined }, 'size'));
    const r = fontPercent(t);
    sizeNote.textContent = r.error || '';
    if (!r.error) patch({ fontSize: r.value === 100 ? undefined : r.value }, 'size');
  });

  return {
    node,
    resetLevels() {
      at = '';
      levelBoxes.reset();
    },
    openPicker: () => art.openPicker(),
    update,
  };

  function showForm(on) {
    hint.hidden = on;
    form.hidden = !on;
  }

  function updateRows() {
    const g = picked();
    for (const n of [...cellOnly, deflt.node]) n.hidden = true;
    showForm(!!g);
    if (!g) {
      hint.textContent = 'Select a source or destination in a list to set its artwork.';
      return;
    }
    const off = ed.routerNames()?.numberOffset || 0;
    const { what } = g.list;
    const one = g.rows.length === 1 ? g.rows[0] : null;
    kindLine.textContent = one ? `${kindLabel(what)} ${one.n + off}, ${one.name || `${what} ${one.n + off}`}` : `${plural(g.rows.length, what)} selected`;
    const items = g.rows.map((r) => g.list.item(r.n));
    const key = `rows ${g.rows.map((r) => r.n).join()}`;
    if (key !== at) artNote.textContent = '';
    at = key;
    const drawn = g.rows.map((r, i) => withDefault({ kind: what, n: r.n, ...items[i] }, ed.defaults()));
    art.update({
      value: same(items, 'art'),
      artB: same(items, 'artB'),
      caption: g.rows[0].name || '',
      hideText: drawn.every((x) => x.hideText === true),
      drawn: drawn.some((x) => x.art || x.artB),
      rows: true,
    });
  }

  function update() {
    if (isGridPanel(ed.fields())) return updateRows();
    const cs = cells();
    const c = cs.length === 1 && single(ed.grid());
    const several = cs.length > 1;
    showForm(!!c || several);
    if (!c && !several) {
      hint.textContent =
        cs.length === 1
          ? 'Select the whole cell to change its settings.'
          : ed.grid().sel
            ? 'No cell here yet. Choose Type or Find in the menu.'
            : 'Select a square.';
      return;
    }
    const first = cs[0];
    const key = cs.map((x) => `${x.r},${x.c}`).join(' ');
    const fresh = key !== at;
    if (fresh) {
      levelBoxes.reset();
      artNote.textContent = '';
    }
    const kinds = new Set(cs.map((x) => x.kind));
    const oneKind = kinds.size === 1;
    kindLine.textContent = several
      ? `${cs.length} ${oneKind ? `${kindLabel(first.kind)} ` : ''}cells selected`
      : `${kindLabel(c.kind)}, row ${c.r}, column ${c.c}`;
    captionField.hidden = sizeRow.hidden = facts.node.hidden = false;
    facts.update(cs);
    captionHint.textContent = cs.every((x) => x.kind === 'source' || x.kind === 'destination') ? 'Empty shows the router name.' : '';
    const severalTexts = several && same(cs, 'caption') === '' && cs.some((x) => x.caption);
    caption.placeholder = severalTexts ? 'Several values' : cs.every(isHeading) ? 'Heading text' : '';
    put(caption, same(cs, 'caption'), fresh);
    put(size, String(same(cs, 'fontSize') || 100), fresh); // shown, so the arrows step from the default
    const levelCells = cs.filter((x) => LEVEL_KINDS.includes(x.kind));
    // Mixed cells show a dash in the box, and a press then sets every one of them.
    const ids = levelCells.filter((x) => x.showId === true).length;
    showId.input.checked = !!ids && ids === levelCells.length;
    showId.input.indeterminate = !!ids && ids < levelCells.length;
    showId.input.disabled = ed.readOnly() || !levelCells.length;
    levelField.hidden = !levelCells.length || !routerData(levelsRouter()).levels.length;
    const mixed = new Set(levelCells.map((x) => JSON.stringify(x.levels ?? null))).size > 1;
    levelNote.textContent = mixed ? 'The cells have different levels. A change sets these on all of them.' : '';
    levelBoxes.draw(levelCells[0]?.levels, levelsRouter());
    dest.update(cs);
    target.update(cs);
    // Show belongs to one kind of cell, so it shows when every cell is that kind.
    show.node.hidden = !oneKind;
    if (oneKind) show.update(first);
    color.update(cs, fresh);
    at = key;
    for (const i of [caption, size]) i.disabled = ed.readOnly();
    art.update({
      value: same(cs, 'art'),
      caption: several ? '' : first.caption || '',
      artB: same(cs, 'artB'),
      // As drawn, so a default that hides the text reads as Hide.
      label: sharedLabel(cs, ed.defaults()),
    });
    deflt.node.hidden = several;
    if (!several) deflt.update(c);
  }
}
