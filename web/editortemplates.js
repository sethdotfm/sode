// Templates in the panel editor: one toolbar button opens a modal to apply a saved layout or save this one. The
// rules (what a save sends, how an apply fills the grid) are templaterules.js; the server is /api/v1/panel-templates.
// initTemplates(editor) takes what runEditor returns.
import { $, el, icon, whyTip } from './core.js';
import { sessionFetch, jsonCall } from './sessionkey.js';
import { btn, check } from './formbits.js';
import { question } from './modal.js';
import { saveTemplateBody, groupTemplates, templateNote } from './templaterules.js';
import { pagesOf } from './panelpages.js';
import { focusBox } from './dialogkeys.js';
import { guardNext } from './pressguard.js';

const JSON_HEADERS = { 'Content-Type': 'application/json' };

const call = jsonCall(sessionFetch, { down: 'Sode did not answer.', failed: (s) => `The request failed (${s})` });

export function initTemplates(editor) {
  const open = el(
    'button',
    { class: 'bl-btn bl-btn--sm', type: 'button', id: 'ed-templates', 'aria-haspopup': 'dialog' },
    icon('layout-template'),
    'Templates',
  );
  $('ed-name').closest('.sode-ed__grp').append(open);
  open.addEventListener('click', openDialog);

  function openDialog() {
    const opener = document.activeElement;
    let templates = null; // null while loading
    let scope = 'me';
    let busy = false;
    let armed = null; // the Delete button that waits for its second press

    const note = el('span', { class: 'bl-hint sode__hint', role: 'status' });
    const listBox = el('div', 'sode-tpl__list');
    const name = el('input', {
      class: 'bl-input',
      type: 'text',
      maxLength: 64,
      autocomplete: 'off',
      id: 'tpl-name',
      value: editor.panel()?.name || '',
    });
    const scopes = el('div', { class: 'bl-btn-group', role: 'radiogroup', 'aria-label': 'Who sees this template' });
    const withSettings = check('Include the panel settings', { id: 'tpl-settings' });
    const withSources = check('Store with Sources and Presets', { id: 'tpl-sources' });
    const withDests = check('Store with Destinations', { id: 'tpl-dests' });
    const saveBtn = btn('', 'Save template', null, 'tpl-save');

    const form = el(
      'div',
      'sode-tpl__form',
      el('h3', 'bl-section__title sode-tpl__head', 'Save this layout'),
      el('label', 'sode-tpl__field', 'Name', name),
      scopes,
      withSettings.label,
      withSources.label,
      withDests.label,
      saveBtn,
    );

    function paintScopes() {
      scopes.replaceChildren(
        ...[
          ['me', 'Me'],
          ['everyone', 'Everyone'],
        ].flatMap(([id, text]) => {
          const r = el('input', 'bl-btn-check');
          r.type = 'radio';
          r.name = 'tpl-scope';
          r.id = `tpl-scope-${id}`;
          r.checked = scope === id;
          r.addEventListener('change', () => {
            scope = id;
          });
          const l = el('label', 'bl-btn', text);
          l.htmlFor = r.id;
          return [r, l];
        }),
      );
    }

    function paintList() {
      armed = null;
      listBox.replaceChildren();
      if (templates === null) return void listBox.append(el('p', 'bl-hint sode__hint', 'Loading templates.'));
      const { me, everyone } = groupTemplates(templates);
      if (!templates.length) listBox.append(el('div', 'bl-empty sode__empty', el('p', 'bl-empty__msg', 'No templates yet. Press Save template to add one.')));
      for (const [label, group] of [
        ['Me', me],
        ['Everyone', everyone],
      ]) {
        if (!group.length) continue;
        listBox.append(el('h3', 'bl-section__title sode-tpl__head', label));
        for (const t of group) listBox.append(row(t));
      }
    }

    function row(t) {
      const apply = el('button', 'bl-btn bl-btn--sm', 'Apply');
      apply.type = 'button';
      apply.dataset.apply = t.id;
      apply.setAttribute('aria-label', `Apply ${t.name}`);
      apply.disabled = busy || editor.readOnly();
      if (!busy && editor.readOnly()) whyTip(apply, 'You cannot edit this panel.');
      apply.addEventListener('click', () => applyTemplate(t));
      const kids = [el('strong', 'sode-tpl__name', t.name), el('span', 'bl-hint sode__hint', templateNote(t)), apply];
      if (t.canEdit) {
        const del = el('button', 'bl-btn bl-btn--ghost bl-btn--sm sode-tpl__delete', 'Delete');
        del.type = 'button';
        del.dataset.name = t.name;
        del.setAttribute('aria-label', `Delete ${t.name}`);
        del.disabled = busy;
        // Both presses are guarded: after the second one, the next row's Delete comes to this place.
        del.addEventListener('click', (e) => {
          guardNext(e);
          if (armed === del) return remove(t);
          arm(del);
        });
        kids.push(del);
      }
      return el('div', 'sode-tpl__row', ...kids);
    }

    // In place, not through paintList, so the focus stays on the button. null disarms.
    function arm(del) {
      const look = (b, on) => {
        b.classList.toggle('bl-btn--danger', on);
        b.classList.toggle('bl-btn--ghost', !on);
        b.textContent = on ? 'Confirm delete' : 'Delete';
        b.setAttribute('aria-label', `${b.textContent} ${b.dataset.name}`);
      };
      if (armed) look(armed, false);
      armed = del;
      if (armed) look(armed, true);
    }

    function applyTemplate(t) {
      editor.replacePages(pagesOf(t), { what: 'template', rows: t.rows, cols: t.cols });
      if (t.settings) editor.setFields({ settings: { ...editor.fields().settings, ...t.settings } });
      editor.status(`Applied ${t.name}.`);
      close();
      $('ed-grid').focus();
    }

    async function remove(t) {
      busy = true;
      paintList();
      try {
        await call(`api/v1/panel-templates/${t.id}`, { method: 'DELETE' });
        templates = templates.filter((x) => x.id !== t.id);
        note.textContent = `Deleted ${t.name}.`;
      } catch (e) {
        note.textContent = e.message;
      }
      busy = false;
      paintList();
    }

    saveBtn.addEventListener('click', async () => {
      if (!name.value.trim()) return void (note.textContent = 'Name required.');
      busy = true;
      saveBtn.disabled = true;
      note.textContent = '';
      try {
        const made = await call('api/v1/panel-templates', {
          method: 'POST',
          headers: JSON_HEADERS,
          body: JSON.stringify(
            saveTemplateBody({
              name: name.value,
              scope,
              grid: editor.storedGrid(),
              pages: editor.pages(),
              settings: editor.fields().settings,
              withSettings: withSettings.input.checked,
              withSources: withSources.input.checked,
              withDests: withDests.input.checked,
            }),
          ),
        });
        templates = [...(templates || []), made];
        note.textContent = `Saved ${made.name} to ${made.scope === 'me' ? 'Me' : 'Everyone'}.`;
      } catch (e) {
        note.textContent = e.message;
      }
      busy = false;
      saveBtn.disabled = false;
      paintList();
    });

    const q = question({
      back: opener,
      titleId: 'tpl-title',
      title: 'Templates',
      cls: 'bl-modal--md sode-tpl',
      body: [listBox, form],
      foot: [note, btn('', 'Close', () => close())],
    });
    const close = () => q.close(null);

    paintScopes();
    paintList();
    focusBox(q.dialog);
    call('api/v1/panel-templates')
      .then((r) => (templates = r.templates))
      .catch((e) => {
        templates = [];
        note.textContent = `Templates could not be loaded. ${e.message}`;
      })
      .finally(paintList);
  }
}
