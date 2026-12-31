// The sidebar's Panel tab: identity and size, appearance, behavior, device and feedback. Every control writes
// one key of the panel's settings through setSetting (sidebarrules.js), so the stored file only holds choices.
import { el, $, routerData, setTip } from './core.js';
import { field, check, opt, segmented } from './formbits.js';
import { THEMES } from './panellook.js';
import { featureSupport, fullscreenNote, LANDSCAPE_HINT } from './panelfeel.js';
import { modeChoices, modeOf, setMode, setSetting, TEXT_SIZES, textSizeOf } from './sidebarrules.js';
import { createSlugField } from './editorslug.js';
import { linkRow } from './panellinkrow.js';
import { createLevelBoxes } from './editorlevels.js';
import { levelsOn, putLevels } from './routerlevels.js';
import { createSizeFields } from './editorsize.js';
import { createFixedField } from './editorfixed.js';
import { createTieField } from './editorties.js';
import { createLayoutButton } from './editorlayout.js';
import { multiviewOn } from './multiviewrules.js';
import { nextStep } from './multiviewwarnings.js';
import { docsLink } from './docslink.js';
import { fixedDestsOf } from './panelrules.js';
import { CELL_SHAPES, cellShapeOf } from './cellshape.js';
import { isGridPanel } from './gridpaneledges.js';
import { followRouter, stopFollowing } from './editorgridrules.js';

// The sidebar's choices are as high as its text boxes, so the form has one control height.
const FULL = { full: true };

const section = (title, ...kids) => el('section', 'sode-side__sec', el('h3', 'bl-section__title sode-side__h', title), ...kids);
const select = (id, options) => {
  const s = el('select', 'bl-select', ...options.map(([v, t]) => opt(v, t)));
  s.id = id;
  return { node: el('span', 'bl-select-wrap', s), select: s };
};

export function createPanelTab(ed) {
  const node = el('div', 'sode-side__tab');
  const set = (key, value) => ed.setFields({ settings: setSetting(ed.fields().settings, key, value) });
  const toggles = [];
  const toggle = (key, text, hint) => {
    const c = check(text, { id: `ed-set-${key}`, onChange: (on) => set(key, on) });
    toggles.push({ key, input: c.input });
    return el('div', 'sode__field', c.label, ...(hint ? [el('span', 'bl-hint sode__hint', hint)] : []));
  };

  const name = el('input', 'bl-input');
  name.id = 'ed-side-name';
  name.maxLength = 64;
  name.autocomplete = 'off';
  name.addEventListener('input', () => {
    $('ed-name').value = name.value;
    $('ed-name').dispatchEvent(new Event('input'));
  });
  const ident = el('p', 'bl-hint sode__hint sode-side__ident');
  const slug = createSlugField(ed);
  const linkBox = el('div');
  let linkOf = ''; // id and mode the link row was built for, so a refresh does not rebuild it under a hand
  const sizes = createSizeFields(ed);
  // A new Grid panel starts with no sources and no destinations, as a Buttons panel starts with no buttons. Edits of
  // the other type's parts go, so a save never sends a Buttons panel's edges.
  const shape = segmented('ed-set-shape', 'Cell shape', CELL_SHAPES, (v) => set('cellShape', v), FULL);
  const shapeField = el('div', 'sode__field', el('span', 'sode__field-label', 'Cell shape'), shape.node);
  const type = segmented(
    'ed-set-type',
    'Panel type',
    [
      ['buttons', 'Buttons'],
      ['grid', 'Grid'],
    ],
    (v) =>
      ed.setFields(
        v === 'grid' ? { type: v, sources: { members: [] }, destinations: { members: [] } } : { type: v, sources: undefined, destinations: undefined },
      ),
    FULL,
  );
  const typeLabel = el('span', 'sode__field-label', 'Panel type');
  const typeHint = el('span', 'bl-hint sode__hint', 'Buttons: you place each cell. Grid: a table of sources and destinations.');
  const typeField = el('div', 'sode__field', typeLabel, type.node, typeHint);
  const identity = section('Identity', field('ed-side-name', 'Name', name), typeField, slug.node, sizes.node, shapeField, linkBox);
  identity.firstChild.replaceWith(el('div', 'sode-side__head', el('h3', 'sode-side__h', 'Identity'), ident));

  const textSize = segmented('ed-set-text', 'Text size', TEXT_SIZES, (v) => set('fontSize', Number(v)), FULL);
  const textNote = el('span', 'bl-hint sode__hint');
  textNote.id = 'ed-set-text-note';
  const sizeField = el('div', 'sode__field', el('span', 'sode__field-label', 'Text size'), textSize.node, textNote);
  const titleBar = toggle('titleBar', 'Show the title bar');
  const theme = select('ed-set-theme', [
    ['auto', 'Follow the browser'],
    ['light', 'Light'],
    ['dark', 'Dark'],
  ]);
  theme.select.addEventListener('change', () => set('theme', theme.select.value));
  const appearance = section(
    'Appearance',
    titleBar,
    sizeField,
    el('div', 'sode__field', Object.assign(el('label', null, 'Theme'), { htmlFor: 'ed-set-theme' }), theme.node),
  );

  // One control for Mode and the guard of Take. A select, since the choices of a Buttons panel do not fit one row.
  const mode = select('ed-set-mode', []);
  const modeNote = el('span', 'bl-hint sode__hint');
  modeNote.id = 'ed-set-mode-note';
  mode.select.setAttribute('aria-describedby', modeNote.id);
  mode.select.addEventListener('change', () => {
    const f = ed.fields();
    ed.editEdges({ settings: setMode(f.settings, mode.select.value, isGridPanel(f)) }, 'mode change');
  });
  const modeField = el('div', 'sode__field', Object.assign(el('label', null, 'Mode'), { htmlFor: 'ed-set-mode' }), mode.node, modeNote);
  const drawMode = (s, grid, ro) => {
    const choices = modeChoices(grid);
    if (mode.select.options.length !== choices.length) mode.select.replaceChildren(...choices.map((c) => opt(c.id, c.label)));
    mode.select.value = modeOf(s, grid);
    mode.select.disabled = ro;
    modeNote.textContent = choices.find((c) => c.id === mode.select.value).hint;
  };
  // The boxes edit the first router's subset; the subsets of other routers stay.
  const levelBoxes = createLevelBoxes({ ed, onPatch: (v) => set('levels', putLevels(ed.fields().settings?.levels, routerData('').uid, v?.length ? v : null)) });
  const levelField = el('div', 'sode__field', el('span', 'sode__field-label', 'Default levels'), levelBoxes.node);
  const multiview = toggle('multiview', 'Multiview', ' ');
  const multiviewNote = multiview.lastChild;
  multiviewNote.id = 'ed-multiview-note';
  multiviewNote.classList.add('sode-side__room');
  multiviewNote.setAttribute('role', 'status');
  toggles.at(-1).input.setAttribute('aria-describedby', multiviewNote.id);
  const multiviewWords = () => {
    const f = ed.fields();
    if (!ed.readOnly() && multiviewOn(f)) return nextStep({ ...f, pages: ed.pages() });
    if (!fixedDestsOf(f).length) return 'A Destination cell can open a Page of sources.';
    return f.settings.multiview === true ? 'No effect while Fixed destination is on.' : 'Remove the fixed destinations to use Multiview.';
  };
  // Unchanged words are not written again: a screen reader would read them again.
  const paintNote = () => {
    const words = multiviewWords();
    if (multiviewNote.textContent !== words) multiviewNote.textContent = words;
  };
  // A Page that is turned on or off runs no update().
  ed.onPaint(paintNote);
  const layouts = createLayoutButton(ed);
  multiview.append(layouts.node);
  // Beside the label and not in it: a click there turns the switch.
  const switchLabel = multiview.firstChild;
  const switchHead = el('div', 'sode-side__head sode-side__head--switch');
  switchLabel.replaceWith(switchHead);
  switchHead.append(switchLabel, docsLink('multiview', 'Multiview'));
  const fixed = createFixedField(ed);
  const multi = toggle('multi', 'Stage more than one destination');
  const multiNote = el('span', 'bl-hint sode__hint');
  multiNote.id = 'ed-multi-note';
  multi.append(multiNote);
  const resultText = toggle('resultText', 'Show the result as text on a Destination');
  const wrapPages = toggle('wrapPages', 'Wrap between Pages');
  // Settings that only a Buttons panel uses; a Grid panel keeps them stored but does not show them.
  const buttonsOnly = [sizes.node, shapeField, multiview, fixed.node, multi, resultText, wrapPages];
  const ties = createTieField(ed);
  let tiesFor = null; // the panel id the tie line list was read for
  const behavior = section('Behavior', modeField, multiview, fixed.node, multi, levelField, ties.node, resultText, toggle('kiosk', 'Kiosk mode'), wrapPages);

  // A Grid panel's edges: each one is the router's list, or holds its own.
  const followSwitches = ['sources', 'destinations'].map((key) => {
    const what = key === 'sources' ? 'source' : 'destination';
    const input = el('input', 'bl-switch__input');
    input.type = 'checkbox';
    input.id = `ed-${key}-all`;
    input.setAttribute('role', 'switch');
    input.addEventListener('change', () => {
      const edge = ed.fields()[key];
      const next = input.checked ? followRouter(edge) : stopFollowing(edge, ed.routerNames()?.[key] || []);
      if (next !== edge) ed.setFields({ [key]: next });
    });
    const label = el('label', 'bl-check', input, el('span', 'bl-check__label', `${what[0].toUpperCase()}${what.slice(1)}s follow the router`));
    return { key, input, node: el('div', 'sode__field', label) };
  });
  const router = section('Router', ...followSwitches.map((f) => f.node));

  const feel = featureSupport(navigator);
  const fullscreenField = toggle('fullscreen', 'Go to full screen at the first press');
  const fullscreenHint = el('span', 'bl-hint sode__hint');
  fullscreenHint.id = 'ed-fullscreen-note';
  fullscreenField.append(fullscreenHint);
  const wake = toggle('wake', 'Keep the screen awake');
  if (!feel.wake) setTip(wake.firstChild, 'This browser cannot keep the screen awake');
  const device = section(
    'Device and feedback',
    wake,
    toggle('landscape', 'Keep the page in landscape', LANDSCAPE_HINT),
    toggle('askInstanceName', 'Ask users to set an instance name'),
    toggle(
      'updateNow',
      'Apply updates immediately',
      'An open page shows a saved change with no countdown. A take in progress ends first. Staged routes hold the change until they are taken or cleared.',
    ),
    // Last, since Keep the page in landscape shows and hides its note.
    fullscreenField,
  );

  node.append(identity, router, appearance, behavior, device);

  return {
    node,
    resetLevels: () => levelBoxes.reset(),
    update() {
      const p = ed.panel();
      const s = ed.fields().settings;
      const ro = ed.readOnly();
      if (document.activeElement !== name) name.value = $('ed-name').value;
      name.disabled = ro;
      slug.update();
      const grid = isGridPanel(ed.fields());
      type.set(grid ? 'grid' : 'buttons');
      type.disable(ro || !!p);
      if (p) setTip(typeLabel, 'Fixed after the first save');
      else setTip(typeLabel, '');
      for (const n of buttonsOnly) n.hidden = grid;
      router.hidden = !grid;
      for (const f of followSwitches) {
        f.input.checked = grid && !Array.isArray(ed.fields()[f.key]?.members);
        f.input.disabled = ro;
      }
      ident.replaceChildren(...(p ? [`ID ${p.id}`, el('br'), `Owner: ${p.owner}`] : ['Not saved yet.']));
      const want = p ? `${p.id}|${p.acts}|${p.slug || ''}` : '';
      if (want !== linkOf) {
        linkOf = want;
        linkBox.replaceChildren(...(p ? [linkRow(p, { withHost: false })] : []));
      }
      for (const { key, input } of toggles) {
        const dflt = key === 'titleBar' || key === 'multi' || key === 'wrapPages' || key === 'askInstanceName';
        input.checked = dflt ? s[key] !== false : s[key] === true;
        // A switch the editor's own browser cannot honour still shows what the tablet will do; only turning it on is blocked.
        input.disabled = ro || (key === 'wake' && !feel.wake && !input.checked);
      }
      // The fixed set is always staged together, so the stored choice stays but has no effect.
      const fixedOn = fixedDestsOf({ settings: s }).length > 0;
      toggles.find((x) => x.key === 'multi').input.disabled = ro || fixedOn;
      multiNote.textContent = fixedOn ? 'No effect while Fixed destination is on: every press stages all of them together.' : '';
      // Only one of the two can be turned on. A Push can still store both, and then each can be turned off.
      toggles.find((x) => x.key === 'multiview').input.disabled = ro || (fixedOn && s.multiview !== true);
      paintNote();
      layouts.update();
      fixed.update();
      if ((p?.id || '') !== tiesFor) {
        tiesFor = p?.id || '';
        ties.read();
      }
      ties.update();
      fullscreenHint.textContent = fullscreenNote(s);
      const shownSize = textSizeOf(s.fontSize);
      textSize.set(shownSize.step);
      textSize.disable(ro);
      // Always one line, so a pick moves nothing.
      textNote.textContent = shownSize.custom || 'For all the text of the panel.';
      drawMode(s, grid, ro);
      levelField.hidden = !routerData('').levels.length;
      levelBoxes.draw(levelsOn(s.levels, routerData('').uid));
      sizes.update();
      shape.set(cellShapeOf(ed.fields()));
      shape.disable(ro);
      theme.select.value = THEMES.includes(s.theme) ? s.theme : 'auto';
      theme.select.disabled = ro;
      // The grid is the preview: its tokens switch with color-scheme, so the page around it keeps the editor's own theme.
      $('ed-grid').style.colorScheme = theme.select.value === 'auto' ? '' : theme.select.value;
    },
  };
}
