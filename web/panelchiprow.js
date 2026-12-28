// Draws the panel chips (panelchips.js): the filter row above a list, and the tags on one panel.
import { el, setTip } from './core.js';
import { chipStates, chipsOf, pressChip } from './panelchips.js';

// onPress runs after a press changed pressed().
export function chipRow(node, onPress) {
  let pressed = [];
  let panels = [];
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
    chipStates(panels, pressed).forEach((s, i) => {
      chips[i].setAttribute('aria-pressed', String(s.on));
      chips[i].disabled = s.disabled;
      setTip(chips[i], s.disabled ? 'No panel here has this' : '');
    });
  }
  paint();
  return {
    pressed: () => pressed,
    clear() {
      pressed = [];
      paint();
    },
    show(list) {
      panels = list;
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
