// The artwork control of the Cell tab. Icon A is `art`: a vendored icon, an Icon library icon or an upload. Icon B is
// `artB`: a digit or letter glyph beside an icon or a corner badge on an image (panellook.js ART_B_CHOICES). An upload is resized and
// checked before sending (artcompress.js prepareArt); the server checks again by content.
import { el, icon, setTip } from './core.js';
import { sessionFetch, jsonCall } from './sessionkey.js';
import { btn } from './formbits.js';
import { ART_ICONS } from './sidebarrules.js';
import { artOf, artBOf, ART_B_CHOICES } from './panellook.js';
import { artNode, paintLabel } from './panelview.js';
import { prepareArt } from './artcompress.js';
import { createLabelPick } from './editorlabel.js';
import { createLibSection } from './editorlib.js';
import { pickerSections } from './iconlibrules.js';

// A panel's own picture or a Default artwork image, as opposed to an icon (vendored or from the Icon library).
const panelImage = (value) => {
  const a = artOf({ art: value });
  return !!a?.id && !a.lib;
};

const send = jsonCall(sessionFetch, { down: 'Sode did not answer, so the image was not uploaded.', failed: (s) => `The image was not uploaded (${s}).` });

export async function uploadArt(panelId, file, sent) {
  const body = await send(`api/v1/panels/${panelId}/artwork`, { method: 'POST', headers: { 'Content-Type': sent.type || file.type }, body: sent });
  return body?.id;
}

// A pane of the picker: a grid of choices, and a None button for the column header. pick(value) gets undefined for None.
// The smart menu's Artwork tool builds its picker from these too (editorarttool.js).
export function artPane(name, choices, draw, pick) {
  const grid = el('div', 'sode-side__icons');
  grid.setAttribute('role', 'group');
  grid.setAttribute('aria-label', name);
  const none = btn('bl-btn--ghost bl-btn--sm', 'None', () => pick(undefined));
  for (const c of choices) {
    const b = btn('bl-btn--ghost bl-btn--icon', '', () => pick(c));
    b.setAttribute('aria-label', c);
    setTip(b, c);
    b.append(draw(c));
    grid.append(b);
  }
  // Shows only these choices, in this order, from the top. A search can put a better match first.
  const buttons = new Map([...grid.children].map((b, i) => [choices[i], b]));
  const show = (list) => {
    for (const b of buttons.values()) b.hidden = true;
    for (const c of list) {
      const b = buttons.get(c);
      b.hidden = false;
      grid.append(b);
    }
    grid.scrollTop = 0;
  };
  return { grid, none, show };
}

// opts: {ed, icons, set(value), setB(glyph), setLabel(choice), setHideText(on), beside}. beside goes next to the Label buttons. Cells have the Label selector. A Grid
// panel's rows have only Hide text, since their names are not cells.
export function createArtControl({ ed, icons = false, set, setB, setLabel, setHideText, beside }) {
  const preview = el('div', 'bl-panel sode-side__art');
  const note = el('p', 'bl-hint sode__hint');
  note.setAttribute('role', 'status');
  const file = el('input');
  file.type = 'file';
  file.accept = 'image/jpeg,image/png,image/gif,image/svg+xml';
  file.hidden = true;
  const up = btn('bl-btn--sm', 'Upload image', () => file.click());
  const clearImage = btn('bl-btn--sm', 'Remove image', () => set(undefined));
  const clearIcon = btn('bl-btn--sm', 'Remove icon', () => {
    if (!panelImage(shownValue)) set(undefined);
    setB?.(undefined);
  });
  const picker = el('div', 'sode-side__picker');
  picker.hidden = true;
  // gone: a library icon was deleted, so the preview draws again even though the cell's value is the same.
  const lib = icons ? createLibSection({ ed, set, gone: () => ((shown = ''), last && control.update(last)) }) : null;
  const choose = btn('bl-btn--sm', 'Choose icon', () => {
    picker.hidden = !picker.hidden;
    if (!picker.hidden) lib?.load();
    choose.setAttribute('aria-expanded', String(!picker.hidden));
  });
  choose.setAttribute('aria-expanded', 'false');

  // Choosing keeps the picker open, so "[camera] 2" is two clicks.
  const column = (text, p) => el('div', 'sode-side__col', el('div', 'sode-side__col-top', el('span', 'bl-label sode-side__col-h', text), p.none), p.grid);
  let shownValue = '';
  const panes = [
    {
      id: 'a',
      ...artPane(
        'Icon A',
        ART_ICONS,
        (n) => icon(n),
        (v) => set(v === undefined ? undefined : `icon:${v}`),
      ),
    },
    ...(setB
      ? [
          {
            id: 'b',
            ...artPane(
              'Icon B',
              ART_B_CHOICES,
              (g) => el('span', 'bl-num bl-text-strong sode-side__glyph', g),
              (v) => setB(v),
            ),
          },
        ]
      : []),
  ];
  const find = el('input', 'bl-input sode-side__find');
  find.type = 'search';
  find.placeholder = 'Search icons';
  find.autocomplete = 'off';
  find.setAttribute('aria-label', 'Search icons');
  find.addEventListener('input', () => {
    panes[0].show(pickerSections(null, ART_ICONS, find.value)[1].tiles.map((t) => t.name));
    lib?.filter(find.value);
  });
  for (const p of panes) p.col = column(p.id === 'a' ? 'Icon A' : 'Icon B', p);
  // Default icons (the vendored set and the glyphs) come first, so the Icon A and Icon B lists start level. Uploaded
  // icons (the Icon library, Icon A only) go under both.
  const defaults = el('div', 'sode-side__cols', ...panes.map((p) => p.col));
  // Search is on its own line over both columns, before None A in Tab order as it was in Icon A's head.
  picker.append(el('span', 'bl-label sode-side__picker-h', 'Default icons'), find, defaults, ...(lib ? [lib.node] : []));

  let hidden = false;
  const hide = btn('bl-btn--sm', 'Hide text', () => setHideText(!hidden));
  hide.hidden = true;
  const pick = createLabelPick('ed-cell-label', setLabel, beside);
  // Two even pairs: the image and its Remove, then the icon and its Remove (panels.css .sode-side__artbtns).
  const bar = el('div', 'sode-side__artbtns', up, clearImage, ...(icons ? [choose] : []), clearIcon, hide);
  // The cell's own file input comes before the Uploaded section's, so it is the Cell tab's first.
  const node = el('div', 'sode__field', el('span', 'sode__field-label', 'Artwork'), preview, bar, pick.node, file, ...(icons ? [picker] : []), note);

  file.addEventListener('change', async () => {
    const f = file.files[0];
    file.value = '';
    if (!f) return;
    note.textContent = 'Uploading.';
    try {
      const { blob, problem } = await prepareArt(f);
      if (problem) {
        note.textContent = problem;
        return;
      }
      const id = await uploadArt(ed.panel().id, f, blob);
      note.textContent = '';
      set(id);
    } catch (e) {
      note.textContent = e.message;
    }
  });

  let shown = '';
  let last = null; // update's arguments, so a library delete can draw the preview again
  const control = {
    node,
    openPicker() {
      if (picker.hidden && !choose.disabled) choose.click();
    },
    // rows: the targets are a Grid panel's rows, and drawn says that one shows artwork, its own or its item's default, so
    // Hide text applies. For cells, label is sharedLabel's answer.
    update(o) {
      last = o;
      const { value, caption = '', hideText = false, artB = '', drawn = false, rows = false, label = '' } = o;
      const ro = ed.readOnly();
      const saved = !!ed.panel();
      const shownB = artBOf({ art: value, artB });
      const any = !!value || !!shownB;
      up.disabled = ro || !saved;
      choose.disabled = ro;
      shownValue = value;
      const upload = panelImage(value);
      clearImage.disabled = ro || !upload;
      clearIcon.disabled = ro || !(shownB || (value && !upload));
      hidden = !!hideText;
      hide.hidden = !rows || (!any && !drawn);
      hide.disabled = ro;
      pick.node.hidden = rows;
      pick.update(label, ro);
      hide.textContent = hideText ? 'Show text' : 'Hide text';
      for (const p of panes) for (const b of [p.none, ...p.grid.querySelectorAll('button')]) b.disabled = ro;
      for (const b of panes[0].grid.querySelectorAll('[aria-label]')) b.setAttribute('aria-pressed', String(value === `icon:${b.getAttribute('aria-label')}`));
      lib?.update(value);
      for (const b of panes[1]?.grid.querySelectorAll('[aria-label]') || []) b.setAttribute('aria-pressed', String(artB === b.getAttribute('aria-label')));
      if (!saved && !note.textContent) note.textContent = 'Save the panel before uploading an image.';
      else if (saved && note.textContent === 'Save the panel before uploading an image.') note.textContent = '';
      const key = `${value}|${shownB}|${caption}|${hideText}|${label}`;
      if (shown === key) return;
      shown = key;
      preview.replaceChildren();
      preview.hidden = !any;
      const cell = { art: value, artB: shownB, hideText: hideText || label === 'hide', labelPos: label };
      paintLabel(preview, cell); // full strength, as the cell (panels.css)
      if (!any) return;
      const row = artNode(cell, ed.art());
      if (!row) return;
      preview.append(row);
      if (!cell.hideText)
        preview.append(el('span', 'sode-side__art-text', caption || (artOf({ art: value })?.icon || artOf({ art: value })?.lib || shownB ? 'Caption' : '')));
    },
  };
  return control;
}
