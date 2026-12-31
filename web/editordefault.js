// Wording: defaultNote in editorrules.js. The server refuses a user who is not Trusted.
import { el } from './core.js';
import { btn, check } from './formbits.js';
import { sessionFetch, jsonCall } from './sessionkey.js';
import { defaultFor, artOf, artBOf } from './panellook.js';
import { defaultNote, defaultBody, takesDefault } from './editorrules.js';
import { tone } from './tones.js';
import { pageRole } from './multiviewrules.js';

const send = jsonCall(sessionFetch, {
  down: 'Sode did not answer, so the Default artwork was not changed.',
  failed: (s) => `The Default artwork was not changed (${s}).`,
});

// patch(fields) changes the selected cell; done() repaints the Cell tab after the defaults are read again.
export function createDefaultRow({ ed, patch, done }) {
  const text = el('p', 'bl-hint sode__hint');
  const warn = el('div', tone('warn', 'note'));
  warn.id = 'ed-default-warn';
  const said = el('p', 'bl-hint sode__hint');
  said.setAttribute('role', 'status');
  let cell = null;

  async function change(set) {
    const body = defaultBody(cell, ed.panel()?.id || '', set);
    said.textContent = '';
    try {
      await send('api/v1/default-artwork', { method: set ? 'PUT' : 'DELETE', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
      said.textContent = set ? 'Saved as the Default artwork.' : 'Default artwork cleared.';
      await ed.loadDefaults();
      done();
    } catch (e) {
      said.textContent = e.message;
    }
  }

  const setBtn = btn('bl-btn--sm', 'Set as default', () => change(true));
  setBtn.id = 'ed-default-set';
  const clearBtn = btn('bl-btn--sm', 'Clear default', () => change(false));
  clearBtn.id = 'ed-default-clear';
  // Drops what the cell sets itself, so it shows the default again, its Label included.
  const follow = btn('bl-btn--sm', 'Use default', () => patch({ art: undefined, artB: undefined, hideText: undefined, labelPos: undefined }));
  follow.id = 'ed-default-use';
  // Of the Page, so it stands apart from the buttons of the item. A new Multiview Page or Source Page has it off.
  const page = check('Show Default artwork on this Page', {
    id: 'ed-default-page',
    onChange: (on) => ed.setGrid(ed.grid(), { what: 'Default artwork', page: { defaultArt: on ? undefined : false } }),
  });
  const node = el(
    'div',
    'sode__field',
    el('span', 'sode__field-label', 'Default artwork'),
    text,
    warn,
    el('div', 'sode-side__row', setBtn, follow, clearBtn),
    said,
    page.label,
  );

  return {
    node,
    // c is the stored cell, never one drawn with its default.
    update(c) {
      if (c !== cell && (c?.kind !== cell?.kind || c?.n !== cell?.n || c?.id !== cell?.id || c?.name !== cell?.name)) said.textContent = '';
      cell = c;
      const item = takesDefault(c);
      node.hidden = !item;
      if (!item) return;
      const pages = ed.pages();
      const role = pageRole({ ...ed.fields(), pages }, ed.focus());
      page.input.checked = pages.find((p) => p.id === ed.focus())?.defaultArt !== false;
      page.input.disabled = ed.readOnly();
      page.label.hidden = page.input.checked && !role.multiview && !role.source;
      const d = defaultFor(c, ed.allDefaults());
      const own = !!artOf(c) || !!artBOf(c);
      const n = defaultNote(d, own, ed.names().routerName(c.kind, c.n, c.router));
      text.textContent = n.text || `This ${c.kind} has no Default artwork.`;
      warn.textContent = n.warn;
      warn.hidden = !n.warn;
      const ro = ed.readOnly();
      setBtn.disabled = ro || !own;
      clearBtn.disabled = ro || !d;
      follow.hidden = !d;
      follow.disabled = ro || (!own && typeof c.hideText !== 'boolean' && !c.labelPos);
    },
  };
}
