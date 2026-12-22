// The routes of the preset that the Presets dialog shows (presetdialog.js), in the take Confirm's table (preview.js
// previewEditNodes). It has the same rows, left-out parts and Broken reasons as planPreview. Each item of the preset is one part
// of the table. A click on a row, or Enter on it, edits its item in place with the Source, Destinations and Levels text
// (presetrow.js). Enter or leaving the row applies it, Esc reverts it. A row's remove button, or Delete on the row,
// removes its destination from the item. Up and Down move between rows; the table is one Tab stop.

import { el, icon, setTip, routerData } from './core.js';
import { btn, labeled } from './formbits.js';
import { parseLevels } from './levelview.js';
import { presetPlan, planBlocked, takePreview, PREVIEW_DRAW } from './plans.js';
import { swatchGrid } from './presetdialogrules.js';
import { previewEditNodes } from './preview.js';
import { across } from './presetref.js';
import { rowFromItem, parseRow, chooseTies, blankRow, levelRange, SRC_EXAMPLE, DST_EXAMPLE } from './presetrow.js';
import { dropRoute } from './presetdialogrules.js';
import { guardNext } from './pressguard.js';

let seq = 0;

// hooks: note(text, error), changed() after each change of the items, readOnly(), focusOut() when the editor should
// give focus back (an Esc).
// The routes in view show their levels as small swatches (sode-level--sm) in even rows. 17 levels are a tall first
// swatch, then two rows of 8, as on the main page. A router with one level shows the words "All levels", which stay as they are.
const ROUTE_DRAW = {
  ...PREVIEW_DRAW,
  bar: (levels, row) => {
    const bar = PREVIEW_DRAW.bar(levels, row);
    if (!bar.classList.contains('sode-preview__levels')) return bar;
    const g = swatchGrid(bar.children.length);
    bar.style.setProperty('--sode-swatch-cols', String(g.cols));
    // The level bar's odd rule (base.css sode__bar--odd): the first swatch is two rows high.
    bar.classList.toggle('sode__bar--odd', g.odd);
    for (const s of bar.children) {
      s.classList.add('sode-level--sm');
      s.classList.toggle('sode-level--two', s.textContent.length > 1);
    }
    return bar;
  },
};

export function routesView({ note, changed, readOnly }) {
  const id = `sode-presets-routes-${++seq}`;
  const node = el('div', { class: 'sode-presets__routes', id });
  let meta = { id: '', name: '', broken: [] };
  let items = [];
  // editing: { i, row, fresh, start } while a row is edited; i is items.length for a new one (Type a route).
  let editing = null;
  // The row to focus after a redraw: { i, dst }.
  let focusAt = null;
  let picking = false;

  const defaults = () => parseLevels('') || [];
  const planOf = (list) => presetPlan({ ...meta, items: list }, defaults());
  const takeOf = (plan) => takePreview(plan, planBlocked(plan).prot);

  function render() {
    const f = document.activeElement;
    const inside = node.contains(f);
    if (!items.length && !editing) {
      node.replaceChildren(
        el(
          'div',
          'bl-panel bl-empty sode-presets__empty',
          el('p', 'bl-empty__title', 'No routes'),
          el('p', 'bl-empty__msg', readOnly() ? 'This preset has no routes.' : 'Use Add routes to add routes from the patch boxes, from History, or as text.'),
        ),
      );
      return;
    }
    const parts = items.map((it, i) => ({ i, take: takeOf(planOf([it])) }));
    if (editing?.fresh) parts.push({ i: items.length, take: { routes: [], out: [] } });
    const ro = readOnly();
    node.replaceChildren(
      ...previewEditNodes(takeOf(planOf(items)), parts, ROUTE_DRAW, {
        label: 'Routes of the preset',
        edit: (part) => (editing && editing.i === part.i ? editorRow() : null),
        tail: (row, part) => (ro ? '' : removeBtn(row, part)),
        act: (tr, row, part) => {
          tr.dataset.part = String(part.i);
          tr.dataset.dst = row.dst ? String(row.dst.n) : '';
          if (ro) return;
          tr.tabIndex = -1;
          tr.classList.add('sode-presets__row');
          tr.addEventListener('click', (e) => {
            if (e.target.closest('button')) return;
            edit(part.i);
          });
        },
      }),
    );
    const rows = [...node.querySelectorAll('.sode-presets__row')];
    const want = focusAt && rows.find((r) => r.dataset.part === String(focusAt.i) && (focusAt.dst == null || r.dataset.dst === String(focusAt.dst)));
    const first = want || rows.find((r) => r.dataset.part === String(focusAt?.i)) || rows[Math.min(rows.length - 1, focusAt?.i ?? 0)] || rows[0];
    if (first) first.tabIndex = 0;
    if (editing?.start) {
      editing.start = false;
      node.querySelector('[data-editing] input')?.focus();
    } else if (inside && focusAt && first) first.focus();
    focusAt = null;
  }

  function removeBtn(row, part) {
    const name = row.dst?.label || row.dst?.name || 'this route';
    const b = el('button', { class: 'bl-btn bl-btn--ghost bl-btn--icon', type: 'button', tabIndex: -1, 'aria-label': `Remove ${name}` }, icon('x'));
    setTip(b, 'Remove this route from the preset (Delete)');
    b.addEventListener('click', (e) => {
      guardNext(e);
      remove(part.i, row.dst ? row.dst.n : null);
    });
    return b;
  }

  function remove(i, dst) {
    if (!apply()) return;
    const was = items.length;
    items = dropRoute(items, i, dst);
    focusAt = { i: Math.min(i, items.length - 1), dst: null };
    changed();
    render();
    note(items.length < was ? 'Removed the row.' : 'Removed the route.');
  }

  function edit(i) {
    if (readOnly()) return;
    if (editing && editing.i === i) return;
    if (!apply()) return;
    editing = { i, row: rowFromItem(items[i]), fresh: false, start: true };
    render();
  }

  // Type a route: a new row, in edit.
  function addTyped() {
    if (!apply()) return;
    editing = { i: items.length, row: blankRow(), fresh: true, start: true };
    render();
  }

  // Applies the row that is in edit. false: it does not read as a route, and the editor stays with the reason.
  function apply() {
    if (!editing) return true;
    const { i, row, fresh } = editing;
    const blank = !row.src.trim() && !row.dsts.trim() && !row.levels.trim();
    if (blank) {
      editing = null;
      if (!fresh) {
        items = items.filter((_, k) => k !== i);
        changed();
      }
      render();
      return true;
    }
    const p = parseRow(row);
    const err = p.error ? p.text : p.item.src < 0 ? 'Type the source of the row.' : !p.item.dsts.length ? 'Type the destinations of the row.' : '';
    if (err) {
      note(err, true);
      return false;
    }
    editing = null;
    const same = !fresh && JSON.stringify(rowFromItem(items[i])) === JSON.stringify(rowFromItem(p.item));
    if (fresh) items = [...items, p.item];
    else if (!same) items = items.map((it, k) => (k === i ? p.item : it));
    focusAt = { i, dst: null };
    if (!same) changed();
    render();
    return true;
  }

  function revert() {
    if (!editing) return;
    const { i, fresh } = editing;
    editing = null;
    focusAt = fresh ? { i: items.length - 1, dst: null } : { i, dst: null };
    render();
    note('');
  }

  function editorRow() {
    const r = editing.row;
    const hint = el('span', { class: 'bl-hint sode__hint sode-presets__edit-hint', 'aria-live': 'polite' });
    let ties = null;
    const upd = () => {
      const p = parseRow(r);
      hint.textContent = p.text || 'Enter applies the row. Esc reverts it.';
      hint.classList.toggle('sode__error-text', p.error || (!p.known && !!p.text));
      if (ties) ties.hidden = !across(p.item);
    };
    const n = editing.i + 1;
    const field = (key, ph, label, text) => {
      const inp = el('input', {
        class: 'bl-input',
        id: `${id}-${key}`,
        autocomplete: 'off',
        spellcheck: false,
        placeholder: ph,
        value: r[key],
        'aria-label': `Row ${n} ${label}`,
      });
      inp.value = r[key];
      inp.addEventListener('input', () => {
        r[key] = inp.value;
        upd();
        note('');
      });
      return labeled(`${id}-${key}`, text, inp);
    };
    // A route across routers stores its tie lines: the button opens the picker on them (docs/tielines-design.md,
    // Presets). It shows only while the row crosses routers.
    ties = btn('sode-presets__ties', 'Tie lines…', () => {
      const p = parseRow(r);
      if (p.error || p.item.src < 0 || !p.item.dsts.length) return note('Type the source and the destinations of the row first.', true);
      picking = true;
      chooseTies(p.item, {
        done: (tieIds) => {
          r.ties = tieIds;
          r.router = p.item.router;
          r.dstRouter = p.item.dstRouter;
          r.tieFor = `${p.item.router} ${p.item.dstRouter}`;
          upd();
          note('');
        },
        refused: (t) => note(t, true),
        onClose: () => {
          picking = false;
          if (ties.isConnected) ties.focus();
        },
      });
    });
    setTip(ties, 'Choose the tie lines of this route across routers');
    upd();
    const box = el(
      'div',
      'sode-presets__edit',
      field('src', SRC_EXAMPLE, 'source', 'Source'),
      field('dsts', DST_EXAMPLE, 'destinations', 'Destinations'),
      field('levels', levelRange(routerData('').levels), 'levels', 'Levels'),
      ties,
      hint,
    );
    box.addEventListener('keydown', (e) => {
      if (e.key === 'Enter' && !e.target.closest('button') && !e.isComposing) {
        e.preventDefault();
        e.stopPropagation();
        apply();
      } else if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        revert();
      }
    });
    // Leaving the row applies it. The Tie line picker takes focus for a while: that is not leaving.
    box.addEventListener('focusout', (e) => {
      if (picking || (e.relatedTarget && box.contains(e.relatedTarget))) return;
      setTimeout(() => {
        if (!picking && editing && box.isConnected && !box.contains(document.activeElement)) apply();
      });
    });
    return el('tr', { class: 'sode-presets__editrow' }, el('td', { colSpan: 4 }, box));
  }

  // Keys on a row: Up and Down move, Enter (or F2) edits, Delete removes its route.
  node.addEventListener('keydown', (e) => {
    const tr = e.target.closest?.('.sode-presets__row');
    if (!tr || e.target !== tr || e.altKey || e.ctrlKey || e.metaKey) return;
    const rows = [...node.querySelectorAll('.sode-presets__row')];
    const at = rows.indexOf(tr);
    const go = (k) => {
      const to = rows[Math.max(0, Math.min(rows.length - 1, k))];
      for (const r of rows) r.tabIndex = r === to ? 0 : -1;
      to.focus();
    };
    if (e.key === 'ArrowDown') go(at + 1);
    else if (e.key === 'ArrowUp') go(at - 1);
    else if (e.key === 'Home') go(0);
    else if (e.key === 'End') go(rows.length - 1);
    else if (e.key === 'Enter' || e.key === 'F2') edit(+tr.dataset.part);
    else if (e.key === 'Delete' || e.key === 'Backspace') remove(+tr.dataset.part, tr.dataset.dst === '' ? null : +tr.dataset.dst);
    else return;
    e.preventDefault();
    e.stopPropagation();
  });

  return {
    node,
    // A new preset to show: its items and its marks. Ends an edit with no apply.
    set(nextItems, nextMeta) {
      items = [...nextItems];
      meta = { id: nextMeta.id || '', name: nextMeta.name || '', broken: nextMeta.broken || [] };
      editing = null;
      render();
    },
    setName(name) {
      meta.name = name;
    },
    items: () => items,
    // Items added from the patch boxes or History, after the ones there.
    add(more) {
      if (!more.length) return;
      if (!apply()) return;
      items = [...items, ...more];
      changed();
      render();
    },
    render,
    editing: () => !!editing,
    apply,
    addTyped,
  };
}
