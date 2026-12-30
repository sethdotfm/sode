// Find or Filter: the switch and the step buttons that a Grid panel's search boxes (gridpanelfindbox.js) and the
// History search boxes (searchbox.js) share.
import { el, icon, setTip } from './core.js';
import { keyLabel } from './keys.js';
import { segmented } from './formbits.js';

export const FIND_MODE = { find: 'Find', filter: 'Filter' };

// By direction. Keep the key names in step with BOX in gridpanelkeys.js.
export const STEP_TIP = {
  [-1]: `Previous match. ${keyLabel('shift+enter')} or ${keyLabel('mod+k')}`,
  1: `Next match. Enter or ${keyLabel('mod+j')}`,
};

// Tab goes between the boxes, so a step button is out of the Tab order, as the switch is.
export function findStep(dir, name, tip, onPress) {
  const b = el('button', 'bl-btn bl-btn--ghost bl-btn--icon bl-btn--sm sode-gridpanel__find-step', icon(name));
  b.type = 'button';
  b.tabIndex = -1;
  b.dataset.dir = String(dir);
  setTip(b, tip);
  b.setAttribute('aria-label', tip.split('.')[0]);
  b.addEventListener('click', onPress);
  return b;
}

// One switch is the mode of both boxes: on is Filter, off is Find. A switch, not a button, so it reads as a mode and
// not as an action. A click gives the focus back (toBox), so Tab still goes between the boxes. id is the choice's, one
// for each place on a page. set(mode) paints both forms.
export function findModeSwitch(id, onMode, toBox) {
  let now = 'find';
  const sw = el('input', 'bl-switch__input');
  sw.type = 'checkbox';
  sw.setAttribute('role', 'switch');
  sw.setAttribute('aria-label', FIND_MODE.filter);
  sw.tabIndex = -1;
  sw.addEventListener('change', () => (sw.checked ? 'filter' : 'find') !== now && onMode());
  // A word sets its own mode, so it is not in a label: a label click toggles. A screen reader gets "Filter, on" or
  // "Filter, off" from the switch, so the words are hidden from it.
  // The word of the mode that is on is bold. Both forms of the word are in the box, one hidden, so the band does not
  // move when the bold one shows (gridpanel.css).
  const side = (m) => {
    const w = el('span', 'sode-gridpanel__find-side', el('strong', null, FIND_MODE[m]), el('span', null, FIND_MODE[m]));
    w.dataset.side = m;
    w.setAttribute('aria-hidden', 'true');
    w.addEventListener('click', () => m !== now && onMode());
    return w;
  };
  const sides = [side('find'), side('filter')];
  const paintSides = () => {
    for (const w of sides) {
      const on = w.dataset.side === now;
      w.firstChild.style.visibility = on ? '' : 'hidden';
      w.lastChild.style.visibility = on ? 'hidden' : '';
    }
  };
  const node = el('div', 'sode-gridpanel__find-mode', sides[0], sw, sides[1]);
  node.dataset.mode = now;
  paintSides();
  setTip(node, `Find marks the matches. Filter shows only the matches. ${keyLabel('ctrl+/')}`);
  node.addEventListener('click', toBox);
  // The phone shows the mode as two named choices in place of the switch (gridpanelphone.css).
  const choice = segmented(
    id,
    'Search mode',
    [
      ['find', FIND_MODE.find],
      ['filter', FIND_MODE.filter],
    ],
    (v) => v !== now && onMode(),
  );
  choice.set(now);
  return {
    node,
    choice: el('div', 'sode-gridpanel__find-choice', choice.node),
    set(mode) {
      now = mode;
      if (sw.checked !== (now === 'filter')) sw.checked = now === 'filter';
      if (node.dataset.mode !== now) {
        node.dataset.mode = now;
        paintSides();
      }
      choice.set(now);
    },
  };
}
