// The instance name in the panel header, which a click turns into a field.
import { el, icon, setTip } from './core.js';

// rename(name) returns true when the name changed. Returns show(name, editable).
export function initName(box, rename) {
  const draw = (name, editable) => {
    box.hidden = false;
    if (!editable) return box.replaceChildren(el('span', 'bl-text-muted sode-panels__device', name));
    const named = !!box.closest('[data-sode-named]');
    const mark = icon('text-cursor-input');
    const b = named
      ? el('button', 'bl-btn bl-btn--ghost bl-btn--icon sode-panels__device', mark)
      : el('button', 'bl-btn bl-btn--ghost bl-btn--sm sode-panels__device', el('span', 'sode-panels__device-text', name), mark);
    b.type = 'button';
    b.setAttribute('aria-label', `Instance name ${name}. Rename`);
    b.addEventListener('click', () => edit(name));
    box.replaceChildren(b);
    if (named) {
      // The kit's button has a tighter line, which puts text a pixel lower than the label beside it.
      const text = el('strong', 'bl-text-strong sode-panels__device-name', name);
      text.addEventListener('click', () => edit(name));
      b.before(text);
    }
    setTip(b, 'Rename');
  };
  function edit(name) {
    const input = el('input', 'bl-input sode-panels__device-input');
    input.type = 'text';
    input.maxLength = 40;
    input.value = name;
    input.autocomplete = 'off';
    input.setAttribute('aria-label', 'Instance name');
    let done = false;
    const finish = (save) => {
      if (done) return;
      done = true;
      if (!save || !rename(input.value)) draw(name, true);
    };
    input.addEventListener('keydown', (e) => {
      if (e.key === 'Enter') finish(true);
      else if (e.key === 'Escape') finish(false);
    });
    input.addEventListener('blur', () => finish(true));
    box.replaceChildren(input);
    input.focus();
    input.select();
  }
  return draw;
}
