import { el } from './core.js';

// text is a string, a node or a list of them (an icon and its label).
export const btn = (cls, text, fn, id) => {
  const b = el('button', { class: `bl-btn ${cls}`, type: 'button', id }, ...[text].flat());
  if (fn) b.addEventListener('click', fn);
  return b;
};

export const opt = (value, text) => Object.assign(el('option', null, text), { value });

// A label tied to a control the caller already wrapped (bl-select-wrap, bl-number-wrap) or left bare.
export const labeled = (id, text, control) => el('div', 'sode__field', Object.assign(el('label', null, text), { htmlFor: id }), control);

export const field = (id, text, control, hint) =>
  el('div', 'sode__field', Object.assign(el('label', null, text), { htmlFor: id }), control, ...(hint ? [el('span', 'sode__hint', hint)] : []));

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
    group.append(
      r,
      Object.assign(el('label', full ? 'bl-btn bl-btn--outline sode-btn--fill' : 'bl-btn bl-btn--outline sode-btn--fill bl-btn--sm', label), { htmlFor: r.id }),
    );
    return r;
  });
  return {
    node: group,
    set: (v) => radios.forEach((r) => (r.checked = r.value === v)),
    disable: (off) => radios.forEach((r) => (r.disabled = off)),
  };
};
