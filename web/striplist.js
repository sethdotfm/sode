// A strip list: the rows of a listbox in the person's order (striporder.js). A saved row has a drag grip, and a drag or
// Alt+Up/Down on the selected row moves it. The caller draws each row's body and keeps the selection; a search turns
// the drag off. Generic, so another list of items with a strip can use it. The Presets dialog is the first user.
import { el, icon, setTip } from './core.js';
import { keyLabel } from './keys.js';

// Marks a drag as a row of this list, so a file or a chip dropped on a row moves nothing.
const ROW_TYPE = 'application/x-sode-strip-row';

// listEl: the listbox. idPrefix names the rows (idPrefix + index). pick(ref) selects a row; move(from, to) moves the
// saved row at place from to place to.
export function stripList({ listEl, idPrefix, pick, move }) {
  let dragFrom = -1;
  let shown = []; // the saved rows' refs, as drawn

  // While the pointer goes over the rows, the dragged row moves in the list. So the row itself shows where it
  // goes, and no drop mark is needed. A drag that ends with no drop puts it back.
  let dragged = null;
  let home = null; // [parent, next sibling] at the start
  const saved = () => [...listEl.querySelectorAll('[draggable="true"]')];

  function dragRow(row, i) {
    row.draggable = true;
    row.addEventListener('dragstart', (e) => {
      dragFrom = i;
      dragged = row;
      home = [row.parentNode, row.nextSibling];
      e.dataTransfer.effectAllowed = 'move';
      e.dataTransfer.setData('text/plain', String(i + 1));
      e.dataTransfer.setData(ROW_TYPE, '');
    });
    row.addEventListener('dragend', () => {
      if (dragFrom >= 0 && home) home[0].insertBefore(row, home[1]);
      dragFrom = -1;
      dragged = null;
      home = null;
    });
    row.addEventListener('dragover', (e) => {
      if (dragFrom < 0 || !e.dataTransfer?.types.includes(ROW_TYPE)) return;
      e.preventDefault();
      if (row === dragged) return;
      const r = row.getBoundingClientRect();
      if (e.clientY > r.top + r.height / 2) row.after(dragged);
      else row.before(dragged);
    });
  }
  listEl.addEventListener('dragover', (e) => {
    if (dragFrom >= 0 && e.dataTransfer?.types.includes(ROW_TYPE)) e.preventDefault();
  });
  listEl.addEventListener('drop', (e) => {
    if (dragFrom < 0 || !e.dataTransfer?.types.includes(ROW_TYPE)) return;
    e.preventDefault();
    const from = dragFrom;
    const to = saved().indexOf(dragged);
    dragFrom = -1;
    home = null;
    if (to >= 0 && to !== from) move(from, to);
  });

  // rows: [{ ref, draft, body: [nodes] }] in order. draft: a row not saved yet, which has no place to move. sel: the
  // selected ref. drag: the rows can move (no search text). Answers the row of sel, or null.
  function draw(rows, sel, drag) {
    shown = rows.filter((r) => !r.draft).map((r) => r.ref);
    let at = null;
    const nodes = [];
    let place = 0;
    rows.forEach((r, i) => {
      const on = r.ref === sel;
      const moves = drag && !r.draft;
      const grip = el('span', 'sode-strip__grip', moves ? icon('grip-vertical') : '');
      grip.setAttribute('aria-hidden', 'true');
      if (moves) setTip(grip, `Drag to move, or ${keyLabel('alt+up')} and ${keyLabel('alt+down')}`, 'start');
      const row = el(
        'div',
        {
          class: `bl-menu__item sode-strip__item${r.draft ? ' sode-strip__item--draft' : ''}${on ? ' active sode-cursor' : ''}`,
          id: `${idPrefix}${i}`,
          role: 'option',
          'aria-selected': String(on),
          'data-ref': r.ref,
        },
        // A search keeps the grip's room, so the names do not move. A row not saved yet has no grip and no key.
        ...(r.draft ? [] : [grip]),
        ...r.body,
      );
      row.addEventListener('click', () => pick(r.ref));
      if (moves) dragRow(row, place);
      if (!r.draft) place++;
      if (on) at = row;
      nodes.push(row);
    });
    listEl.replaceChildren(...nodes);
    return at;
  }

  // Alt+Up/Down on the selected row: true when the key was a move key, so the caller stops it.
  function nudge(sel, step, drag) {
    const i = shown.indexOf(sel);
    if (!drag || i < 0) return false;
    const j = i + step;
    if (j >= 0 && j < shown.length) move(i, j);
    return true;
  }

  return { draw, nudge };
}
