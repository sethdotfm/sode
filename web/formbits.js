import { el, icon, setTip } from './core.js';
import { toHex } from './hexcolor.js';

// text is a string, a node or a list of them (an icon and its label).
export const btn = (cls, text, fn, id) => {
  const b = el('button', { class: `bl-btn ${cls}`.trim(), type: 'button', id }, ...[text].flat());
  if (fn) b.addEventListener('click', fn);
  return b;
};

// The one empty state: what is not there yet, with no period, then one sentence with the next step. acts go under it.
export const emptyBox = (cls, title, msg, ...acts) =>
  el(
    'div',
    `bl-empty ${cls}`.trim(),
    el('p', 'bl-empty__title', title),
    el('p', 'bl-empty__msg', msg),
    ...(acts.length ? [el('div', 'bl-empty__actions', ...acts)] : []),
  );

export const opt = (value, text) => Object.assign(el('option', null, text), { value });

// A label tied to a control the caller already wrapped (bl-select-wrap, bl-number-wrap) or left bare.
export const labeled = (id, text, control) => el('div', 'bl-field sode__field', Object.assign(el('label', null, text), { htmlFor: id }), control);

export const field = (id, text, control, hint) =>
  el(
    'div',
    'bl-field sode__field',
    Object.assign(el('label', null, text), { htmlFor: id }),
    control,
    ...(hint ? [el('span', 'bl-hint sode__hint', hint)] : []),
  );

export const check = (text, { id, checked = false, onChange } = {}) => {
  const input = el('input', 'bl-check__input');
  input.type = 'checkbox';
  if (id) input.id = id;
  input.checked = checked;
  if (onChange) input.addEventListener('change', () => onChange(input.checked));
  return { input, label: el('label', 'bl-check', input, el('span', 'bl-check__label', text)) };
};

// For two or three choices. set() never fires onChange. full gives the choices the full control height, for a form
// whose text boxes stand beside them (the panel editor's sidebar).
export const segmented = (id, text, options, onChange, { full = false } = {}) => {
  const group = el('div', 'bl-btn-group');
  group.id = id;
  group.setAttribute('role', 'radiogroup');
  group.setAttribute('aria-label', text);
  const radios = options.map(([value, label]) => {
    const r = el('input', 'bl-btn-check');
    r.type = 'radio';
    r.name = id;
    r.id = `${id}-${value}`;
    r.value = value;
    r.addEventListener('change', () => r.checked && onChange?.(value));
    group.append(r, Object.assign(el('label', full ? 'bl-btn' : 'bl-btn bl-btn--sm', label), { htmlFor: r.id }));
    return r;
  });
  return {
    node: group,
    set: (v) => radios.forEach((r) => (r.checked = r.value === v)),
    disable: (off) => radios.forEach((r) => (r.disabled = off)),
  };
};

// The native picker for a hex box (Settings and the panel editor): a kit input group, the box with a palette button at
// its end. The invisible color input stays in the addon so the picker opens at the button. A pick goes in the box and
// fires its input event. The group takes the box's place in the page, if it has one.
export function colorPicker(box, { label, id }) {
  const pick = el('input', { type: 'color', class: 'sode__colorpick-under', tabIndex: -1, 'aria-hidden': 'true' });
  const b = el('button', { class: 'bl-btn bl-btn--ghost bl-btn--icon sode__colorpick', type: 'button', id }, icon('palette'));
  setTip(b, 'Pick a color');
  b.setAttribute('aria-label', label);
  b.addEventListener('click', () => {
    pick.value = toHex(box.value) || toHex(box.placeholder) || '#808080';
    try {
      pick.showPicker();
    } catch {
      pick.click();
    }
  });
  pick.addEventListener('input', () => {
    box.value = pick.value;
    box.dispatchEvent(new Event('input'));
  });
  const group = el('span', 'bl-input-group sode__colorgroup');
  box.replaceWith(group);
  group.append(box, el('span', 'bl-input-group__addon sode__colorpick-wrap', b, pick));
  return { node: group, button: b };
}
