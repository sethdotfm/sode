// The editor's Pages bar, left of the grid: the kit's vertical tabs, a row per Page. The Page's tab (number and name)
// opens it, and the focused Page is the kit's current tab (.active). The On switch is beside the tab.
// One row of icons below holds rename, Copy to, Move up, Move down and Delete Page. Cards are dragged to reorder, and Add
// Page is over the list. Rules are editorpagerules.js; orderedlist.js draws the rows' order controls; paneleditor.js holds the list and does each act.
import { el, icon, setTip, showSlot } from './core.js';
import { btn } from './formbits.js';
import { confirmBox } from './confirmbox.js';
import { pageLabel, PAGE_MAX, PAGE_NAME_MAX } from './panelpages.js';
import { leadsTo, leadsText, OPEN_MAX } from './editorpagerules.js';
import { createOrderedList } from './orderedlist.js';

// act: open(id, multi), rename(i, text), enable(i, on), move(i, to), copyTo(i), remove(i), add().
export function createPageBar(host, act) {
  const list = el('ol', 'bl-tabs bl-tabs--vertical sode-pages__list sode-pages__tabs');
  const add = btn('bl-btn--sm sode-pages__add', '', () => act.add());
  add.id = 'ed-page-add';
  add.append(icon('plus'), el('span', null, 'Add Page'));
  const full = el('p', 'bl-hint sode__hint', `A panel holds at most ${PAGE_MAX} Pages.`);
  const ask = confirmBox(host);
  // The kit's vertical tabs have square bottom corners; the panel gives the list one rounded rim (O8).
  const box = el('div', 'bl-panel sode-pages__box', list);
  // Add Page is over the list, so a list that grows does not move it.
  host.append(el('div', 'sode-pages__bar', el('h2', 'bl-label sode-pages__title', 'Pages'), add), box, full, ask.node);
  let renaming = -1;
  let drawn = '';
  let last = null;
  const rows = createOrderedList({
    rowClass: 'sode-pages__row',
    toolsClass: 'sode-pages__tools',
    move: (from, to) => act.move(from, to),
    remove: (i) => remove(last.pages, i),
    removeTip: 'Delete Page',
  });

  function nameField(p, i) {
    const input = el('input', 'bl-input sode-pages__rename');
    input.maxLength = PAGE_NAME_MAX;
    input.value = p.name || '';
    input.placeholder = `Page ${i + 1}`;
    input.setAttribute('aria-label', `Name of Page ${i + 1}`);
    input.dataset.act = 'rename-field';
    let done = false;
    const finish = (keep) => {
      if (done) return;
      done = true;
      renaming = -1;
      if (keep) act.rename(i, input.value);
      else paint(last, true);
      host.querySelector(`[data-act="rename"][data-i="${i}"]`)?.focus();
    };
    input.addEventListener('keydown', (e) => {
      if (e.key === 'Enter') finish(true);
      else if (e.key === 'Escape') finish(false);
      else return;
      e.preventDefault();
      e.stopPropagation();
    });
    input.addEventListener('blur', () => finish(true));
    return input;
  }

  function row(p, i, s) {
    const n = s.pages.length;
    const isOpen = s.open.includes(p.id);
    const open = el(
      'button',
      'bl-tab sode-pages__open',
      el('span', 'bl-num bl-text-muted sode-pages__num', String(i + 1)),
      el('span', `sode-pages__name${p.enabled === false ? ' bl-text-disabled' : ''}`, pageLabel(p, i)),
    );
    open.type = 'button';
    open.dataset.act = 'open';
    open.setAttribute('aria-pressed', String(isOpen));
    // The focused Page is where edits go: the current tab, its bar on the left (sode-here). aria-pressed tells a screen reader which Pages are open.
    if (p.id === s.focus) open.setAttribute('aria-current', 'page');
    open.classList.toggle('active', p.id === s.focus);
    open.classList.toggle('sode-here', p.id === s.focus);
    setTip(open, `Cmd- or Ctrl-click: open side by side (${OPEN_MAX} at most)`);
    open.addEventListener('click', (e) => act.open(p.id, e.metaKey || e.ctrlKey));
    // On a Mac, Ctrl-click is a right click and never fires click.
    open.addEventListener('contextmenu', (e) => {
      if (!e.ctrlKey) return;
      e.preventDefault();
      act.open(p.id, true);
    });
    const on = el('input', 'bl-switch__input');
    on.type = 'checkbox';
    on.setAttribute('role', 'switch');
    on.checked = p.enabled !== false;
    on.disabled = s.readOnly;
    on.dataset.act = 'enable';
    on.setAttribute('aria-label', `Page ${i + 1} enabled`);
    // A refused change (the last enabled Page) does not always repaint the bar, so the switch is put back here.
    on.addEventListener('change', () => {
      if (act.enable(i, on.checked) === false) on.checked = true;
    });
    // The rename field lies over the name, which keeps its room, so the row's buttons stay where they are.
    showSlot(open, renaming !== i);
    const place = el('div', 'sode-pages__place', open, renaming === i ? nameField(p, i) : null);
    const head = el('div', 'sode-pages__head', place, el('label', 'bl-check sode-pages__on', on, el('span', 'bl-check__label', 'On')));
    const li = rows.row({
      i,
      n,
      id: p.id,
      readOnly: s.readOnly,
      body: [head],
      actions: [
        {
          icon: 'text-cursor-input',
          tip: 'Rename',
          act: 'rename',
          run: () => {
            renaming = i;
            paint(last, true);
          },
        },
        { icon: 'copy', tip: 'Copy to', act: 'copy', run: () => act.copyTo(i), off: n < 2, why: 'Copy to needs a second Page. Add a Page first.' },
      ],
      removeOff: n < 2,
      why: {
        readOnly: 'You cannot edit this panel.',
        up: 'This is the first Page.',
        down: 'This is the last Page.',
        remove: 'A panel keeps at least one Page.',
      },
    });
    li.classList.toggle('is-open', isOpen);
    li.classList.toggle('is-focus', p.id === s.focus);
    li.classList.toggle('is-off', p.enabled === false);
    return li;
  }

  async function remove(pages, i) {
    const cells = leadsText(leadsTo(last.panel, pages[i].id));
    if (
      await ask.ask(
        `Delete Page ${i + 1}${pages[i].name?.trim() ? `, ${pageLabel(pages[i], i)},` : ''} and its cells? Undo cannot bring it back.${cells}`,
        'Delete',
        'bl-btn--danger',
      )
    )
      act.remove(i);
  }

  // s: { panel, pages, open, focus, readOnly }, where panel has the fields and pages that multiviewrules.js reads. Rows
  // are redrawn only when what they show changed, and keyboard focus goes back to the same control on the same Page.
  function paint(s, force = false) {
    last = s;
    const key = JSON.stringify([s.pages.map((p) => [p.id, p.name || '', p.enabled !== false, leadsTo(s.panel, p.id)]), s.open, s.focus, s.readOnly, renaming]);
    if (key === drawn && !force) return;
    drawn = key;
    const was = host.contains(document.activeElement) ? document.activeElement : null;
    const back = was && { act: was.dataset.act, id: was.closest('[data-id]')?.dataset.id };
    list.replaceChildren(...s.pages.map((p, i) => row(p, i, s)));
    add.disabled = s.readOnly || s.pages.length >= PAGE_MAX;
    full.hidden = s.pages.length < PAGE_MAX;
    host.querySelector('.sode-pages__rename')?.focus();
    if (!back?.act || host.contains(document.activeElement)) return;
    const li = [...list.children].find((x) => x.dataset.id === back.id);
    const target = li?.querySelector(`[data-act="${back.act}"]`);
    (target && !target.disabled ? target : li?.querySelector('[data-act="open"]'))?.focus();
  }

  return { paint, cancel: () => ask.cancel() };
}
