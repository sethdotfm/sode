// Settings form fields: fill from S.cfg, read back for the one Save, check before save, and the live notes and
// previews beside the fields. settingssave.js wraps the form as formSource, a save source of the one Save.

import { $, el, S, icon, routerData, labelText, setTip } from './core.js';
import { levelColor, levelSlot } from './levelview.js';
import { levelDefaultOf } from './levels.js';
import { resolve, toGlobal } from './prefs.js';
import { parseFilter, compileFilter } from './filter.js';
import { routerName } from './routerlinkrules.js';
import { intProblem, positionTip, hiddenRouterChoice, hiddenProblem } from './settingsrules.js';

const root = document.documentElement;
export const form = $('settings-view');
export const isOpen = () => root.dataset.view === 'settings';
const fields = () => form.querySelectorAll('[data-key]');

// Level colors are one palette by position for every router: a slot for each level of the router with the most.
const colorSlots = () => Math.max(1, ...S.routers.map((r) => (r.levels || []).length));

// A computed rgb() color as #rrggbb.
const rgbHex = (css) =>
  '#' +
  (css.match(/\d+/g) || [])
    .slice(0, 3)
    .map((c) => Number(c).toString(16).padStart(2, '0'))
    .join('');

function fillHiddenRouters() {
  const { opts, hidden } = hiddenRouterChoice(S.cfg.hiddenDstsRouter || '', S.routers, routerName);
  $('cfg-hidden-router').replaceChildren(...opts.map((o) => Object.assign(el('option', null, o.text), { value: o.value })));
  $('cfg-hidden-router-wrap').hidden = hidden;
}

export function fillForm() {
  fillHiddenRouters();
  for (const f of fields()) {
    const v = S.cfg[f.dataset.key];
    if (f.dataset.type === 'bool') f.checked = !!v;
    else if (f.dataset.type === 'list') f.value = (v || []).join(', ');
    else f.value = v ?? '';
  }
  renderColors(S.cfg.levelColors || []);
  for (const f of roleColorFields()) f.classList.remove('bl-input--invalid');
  renderRoleColorsError();
  for (const page of ['main', 'log', 'panel']) $(`cfg-lock-${page}`).checked = !!S.cfg.locks?.[page];
  $('cfg-new-persistent').checked = !!S.cfg.newUserDefaults?.persistent;
  $('cfg-new-no-auto-lock').checked = !!S.cfg.newUserDefaults?.noAutoLock;
}

// After renderPrefs (devicesettings.js), which draws the This browser section.
export function fillGlobalDefaults() {
  for (const s of form.querySelectorAll('select[data-gpref]')) s.value = resolve(s.dataset.gpref, null, null, S.cfg.browserDefaults);
}

// The form's one Save fields as the page reads them. The review compares two reads, so a value the form shows
// differently from S.cfg (blank level colors, a rewritten default levels box) is no change.
export function readSettings() {
  const c = {};
  for (const f of fields()) {
    const k = f.dataset.key;
    if (f.dataset.type === 'bool') c[k] = f.checked;
    else if (f.dataset.type === 'list')
      c[k] = f.value
        .split(',')
        .map((x) => x.trim())
        .filter(Boolean);
    else if (f.dataset.type === 'int') c[k] = f.value.trim() === '' ? NaN : Number(f.value);
    else c[k] = f.value.trim();
  }
  if (Number.isNaN(c.autoLockMinutes)) c.autoLockMinutes = 0;
  c.locks = { main: $('cfg-lock-main').checked, log: $('cfg-lock-log').checked, panel: $('cfg-lock-panel').checked };
  c.newUserDefaults = { persistent: $('cfg-new-persistent').checked, noAutoLock: $('cfg-new-no-auto-lock').checked };
  c.levelColors = [...$('cfg-colors').querySelectorAll('input.bl-input')].map((f) => f.value.trim());
  c.browserDefaults = Object.fromEntries([...form.querySelectorAll('select[data-gpref]')].map((s) => [s.dataset.gpref, toGlobal(s.dataset.gpref, s.value)]));
  return c;
}

// The first field readSettings' result cannot be saved with: {text, node}, or null. The PIN fields are the save path's.
// The router settings check themselves (settingsrouterdetail.js).

export function formProblem(c) {
  const badColor = [...$('cfg-colors').querySelectorAll('input.bl-input')].find((f) => f.value.trim() && !HEX.test(f.value.trim()));
  if (badColor) return { text: `${badColor.getAttribute('aria-label')} must be hex, like #3a7bd5.`, node: badColor };
  const badRole = roleColorFields().find((f) => f.value.trim() && !HEX.test(f.value.trim()));
  if (badRole) return { text: `${colorName(badRole)} must be hex, like #3a7bd5.`, node: badRole };
  const hidden = hiddenProblem(c.hiddenDsts, c.hiddenDstsRouter, S.routers.length);
  if (hidden) return { text: `Hidden destinations in History: ${hidden.text}`, node: $(hidden.router ? 'cfg-hidden-router' : 'cfg-hidden') };
  const bad = [...fields()].find((f) => intProblem([{ key: f.dataset.key, type: f.dataset.type, value: f.value }]));
  if (bad) return { text: `${labelText(form.querySelector(`label[for="${bad.id}"]`)) || 'A number field'} must be a whole number.`, node: bad };
  return null;
}

const HEX = /^#?([0-9a-f]{3}|[0-9a-f]{6})$/i;
const toHex = (v) => {
  const h = v.trim().replace(/^#/, '').toLowerCase();
  return '#' + (h.length === 3 ? [...h].map((c) => c + c).join('') : h);
};

const swatchOf = (ui) => (ui === 1 ? 'video' : String(((ui - 2) % 16) + 1).padStart(2, '0'));
// The slot of a position in the color its box gives now, else its default. Every level pick, slot and Grid pie of that
// position shows this color.
const shownLevel = (ui, v) => ({ label: String(ui), swatch: swatchOf(ui), color: HEX.test(v.trim()) ? toHex(v) : levelDefaultOf(S.levelDefaults, ui) });

function defaultHex(ui) {
  if (levelDefaultOf(S.levelDefaults, ui)) return levelDefaultOf(S.levelDefaults, ui);
  const probe = el('span');
  probe.style.color = `var(--bl-signal-${swatchOf(ui)})`;
  document.body.append(probe);
  const hex = rgbHex(getComputedStyle(probe).color);
  probe.remove();
  return hex;
}

// A hex box's name: its aria-label (a Level colors slot), else its label.
const colorName = (f) => f.getAttribute('aria-label') || labelText(form.querySelector(`label[for="${f.id}"]`));

// The native picker for a hex box. The color input stays in layout (invisible) so the picker opens at the button.
function colorPick(f) {
  const pick = el('input', { type: 'color', class: 'sode__colorpick-under', tabIndex: -1, 'aria-hidden': 'true' });
  const b = el('button', 'bl-btn bl-btn--icon', icon('palette'));
  b.type = 'button';
  setTip(b, 'Pick a color');
  b.setAttribute('aria-label', `Pick ${colorName(f).toLowerCase()}`);
  b.addEventListener('click', () => {
    const v = f.value.trim() || f.placeholder;
    pick.value = HEX.test(v) ? toHex(v) : '#000000';
    try {
      pick.showPicker();
    } catch {
      pick.click();
    }
  });
  pick.addEventListener('input', () => {
    f.value = pick.value;
    f.dispatchEvent(new Event('input'));
  });
  return el('span', 'sode__colorpick-wrap', b, pick);
}

// Each slot is a position: level 1 of every router takes slot 1, whatever its numbering shows.
function renderColors(vals) {
  const n = colorSlots();
  const rows = [];
  for (let ui = 1; ui <= Math.min(n, 256); ui++) {
    const slot = levelSlot(shownLevel(ui, vals[ui - 1] || ''));
    slot.setAttribute('aria-hidden', 'true');
    const tip = positionTip(ui, S.routers);
    if (tip) setTip(slot, tip);
    const f = el('input', 'bl-input');
    f.id = `cfg-color-${ui}`;
    f.value = vals[ui - 1] || '';
    f.placeholder = defaultHex(ui);
    f.spellcheck = false;
    f.setAttribute('aria-label', `Position ${ui} color`);
    if (tip) f.setAttribute('aria-description', tip);
    f.addEventListener('input', () => {
      levelColor(slot, shownLevel(ui, f.value));
      f.classList.toggle('bl-input--invalid', f.value.trim() !== '' && !HEX.test(f.value.trim()));
      renderColorsError();
    });
    rows.push(el('div', 'sode__color', slot, f, colorPick(f)));
  }
  $('cfg-colors').replaceChildren(...rows);
  renderColorsError();
}

// The focus ring hides the invalid outline and the slot falls back to the default, so a bad color says so at once.
function renderColorsError() {
  const bad = $('cfg-colors').querySelector('input.bl-input--invalid');
  $('cfg-colors-err').hidden = !bad;
  $('cfg-colors-err').textContent = bad ? `${bad.getAttribute('aria-label')} must be hex, like #3a7bd5.` : '';
}

export function renderHiddenNote() {
  const f = $('cfg-hidden');
  const p = parseFilter(f.value);
  f.classList.toggle('bl-input--invalid', !!p.error);
  const router = $('cfg-hidden-router').value;
  const problem = hiddenProblem(f.value, router, S.routers.length);
  let text = '';
  if (problem) text = problem.text;
  else if (p.rules.length) {
    // The count is of one router's destinations: the router of the number terms, else the default router.
    const r = routerData(router);
    const fn = compileFilter(p.rules, { router, routers: S.routers.length });
    const n = r.dsts.filter((d) => fn(d.n + r.off, d.name, r.uid)).length;
    text = `${n} of ${r.dsts.length} destinations`;
  }
  $('cfg-hidden-note').textContent = text;
}

$('cfg-hidden').addEventListener('input', renderHiddenNote);
$('cfg-hidden-router').addEventListener('change', renderHiddenNote);
$('cfg-colors-reset').addEventListener('click', () => {
  for (const f of $('cfg-colors').querySelectorAll('input.bl-input')) {
    f.value = '';
    f.dispatchEvent(new Event('input'));
  }
});

// Role colors (Source, Destination, Preset and Take): plain one Save fields with a picker each. Blank is the kit's
// color. rolecolors.js shows a saved color on every page.
const roleColorFields = () => [...form.querySelectorAll('input[data-role-color]')];
function renderRoleColorsError() {
  const bad = roleColorFields().find((f) => f.classList.contains('bl-input--invalid'));
  $('cfg-role-colors-err').hidden = !bad;
  $('cfg-role-colors-err').textContent = bad ? `${colorName(bad)} must be hex, like #3a7bd5.` : '';
}
for (const f of roleColorFields()) {
  f.after(colorPick(f));
  f.addEventListener('input', () => {
    f.classList.toggle('bl-input--invalid', f.value.trim() !== '' && !HEX.test(f.value.trim()));
    renderRoleColorsError();
  });
}
