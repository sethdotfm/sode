// Draws the panel chips (panelchips.js): the filter row above a list, and the tags on one panel.
import { el } from './core.js';
import { chipStates, chipsOf, pressChip } from './panelchips.js';

// onPress runs after a press changed pressed().
export function chipRow(node, onPress) {
  let pressed = [];
  let panels = [];
  // Set from a new list only, so a press never takes a chip away.
  let shown = new Set();
  const chips = chipStates([], []).map(({ id, label }) => {
    const b = el('button', 'bl-btn bl-btn--sm sode-chip sode-chip--sm', label);
    b.type = 'button';
    b.dataset.chip = id;
    b.addEventListener('click', () => {
      pressed = pressChip(pressed, id);
      paint();
      onPress();
    });
    return b;
  });
  node.replaceChildren(...chips);
  function paint() {
    chips.forEach((b) => {
      b.setAttribute('aria-pressed', String(pressed.includes(b.dataset.chip)));
      b.hidden = !shown.has(b.dataset.chip);
    });
    node.hidden = !shown.size;
  }
  paint();
  return {
    pressed: () => pressed,
    clear() {
      pressed = [];
      paint();
    },
    show(list) {
      if (list === panels) return;
      panels = list;
      shown = new Set(
        chipStates(panels, pressed)
          .filter((s) => s.shows)
          .map((s) => s.id),
      );
      paint();
    },
  };
}

// Null when the panel has none, so a row with no tags has no empty line.
export function panelTags(p) {
  const tags = chipsOf(p);
  return tags.length ? el('span', 'sode-ptags', ...tags.map((c) => el('span', 'bl-badge', c.label))) : null;
}

// A chip press makes the list shorter. The page must not also get shorter, since the browser then scrolls it and the
// chips move under the pointer. letGo is for the Find box, where no button is under the pointer.
export const holdHeight = (list) => (list.style.minHeight = `${list.offsetHeight}px`);
export const letGo = (list) => (list.style.minHeight = '');
