// The Source bar and Destination bar search boxes of a Grid panel. The rules are in gridpanelfind.js and
// the keys in gridpanelkeys.js (findBoxAction); the run (gridpanelrun.js) joins them.
import { el, icon, setTip } from './core.js';
import { keyLabel } from './keys.js';
import { segmented } from './formbits.js';

const NOUN = { srcs: 'sources', dsts: 'destinations' };
const KEY = { srcs: 's', dsts: 'd' };
const MODE = { find: 'Find', filter: 'Filter' };
// The role's strip on the box, as on the main page's Source and Destination boxes.
const ROLE = { srcs: 'src', dsts: 'dst' };

// Each bar's step buttons point along it. Keep the key names in step with BOX in gridpanelkeys.js.
const STEPS = {
  srcs: [
    [-1, 'chevron-left', `Previous match. ${keyLabel('shift+enter')} or ${keyLabel('mod+k')}`],
    [1, 'chevron-right', `Next match. Enter or ${keyLabel('mod+j')}`],
  ],
  dsts: [
    [-1, 'chevron-up', `Previous match. ${keyLabel('shift+enter')} or ${keyLabel('mod+k')}`],
    [1, 'chevron-down', `Next match. Enter or ${keyLabel('mod+j')}`],
  ],
};

// host is the deck's search slot, or g.head in the Live Editor. One mode serves both boxes. dir is 1 for the
// next match. The step buttons show only while the box has text, which is when the placeholder is gone.
export function findBoxes(host, { onText, onMode, onStep }) {
  const make = (kind) => {
    const input = el('input', `bl-input sode-role sode-role--${ROLE[kind]} sode-gridpanel__find-input`);
    input.type = 'text';
    input.autocomplete = 'off';
    input.spellcheck = false;
    input.placeholder = `${MODE.find} ${NOUN[kind]}`;
    input.setAttribute('aria-label', input.placeholder);
    input.setAttribute('aria-keyshortcuts', KEY[kind]);
    const count = el('span', 'bl-hint bl-num sode-gridpanel__find-count', document.createTextNode(''));
    count.setAttribute('aria-live', 'polite');
    const key = el('kbd', 'sode-gridpanel__find-key', KEY[kind]);
    key.setAttribute('aria-hidden', 'true');
    // Tab goes between the boxes, so the buttons are out of the Tab order, as the mode button is.
    const steps = STEPS[kind].map(([dir, name, tip]) => {
      const b = el('button', 'bl-btn bl-btn--ghost bl-btn--icon bl-btn--sm sode-gridpanel__find-step', icon(name));
      b.type = 'button';
      b.tabIndex = -1;
      b.hidden = true;
      b.dataset.dir = String(dir);
      setTip(b, tip);
      b.setAttribute('aria-label', tip.split('.')[0]);
      b.addEventListener('click', () => {
        onStep(kind, dir);
        input.focus();
      });
      return b;
    });
    const wrap = el('div', 'sode-gridpanel__find', el('span', 'sode-gridpanel__find-field', input, count, key), ...steps);
    wrap.dataset.kind = kind;
    wrap.dataset.mode = 'find';
    input.addEventListener('input', () => onText(kind, input.value));
    return { wrap, input, count, steps };
  };
  const boxes = { srcs: make('srcs'), dsts: make('dsts') };
  let last = 'srcs';
  let now = 'find';
  // One switch is the mode of both boxes: on is Filter, off is Find. A switch, not a button, so it reads as a mode
  // and not as an action. A click goes back to the box, so Tab still goes between the boxes.
  const sw = el('input', 'bl-switch__input');
  sw.type = 'checkbox';
  sw.setAttribute('role', 'switch');
  sw.setAttribute('aria-label', MODE.filter);
  sw.tabIndex = -1;
  sw.addEventListener('change', () => (sw.checked ? 'filter' : 'find') !== now && onMode());
  // A word sets its own mode, so it is not in a label: a label click toggles. A screen reader gets "Filter, on" or
  // "Filter, off" from the switch, so the words are hidden from it.
  // The word of the mode that is on is bold. Both forms of the word are in the box, one hidden, so the band does not
  // move when the bold one shows (gridpanel.css).
  const side = (m) => {
    const w = el('span', 'sode-gridpanel__find-side', el('strong', null, MODE[m]), el('span', null, MODE[m]));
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
  const mode = el('div', 'sode-gridpanel__find-mode', sides[0], sw, sides[1]);
  mode.dataset.mode = now;
  paintSides();
  setTip(mode, `Find marks the matches. Filter shows only the matches. ${keyLabel('ctrl+/')}`);
  // On a phone a focused box opens the keyboard, so a mode change leaves focus where it is.
  mode.addEventListener('click', () => document.documentElement.dataset.layout !== 'phone' && boxes[last].input.focus());
  // The phone shows the mode as two named choices in place of the switch (gridpanelphone.css).
  const choice = segmented(
    'panel-find-mode',
    'Search mode',
    [
      ['find', MODE.find],
      ['filter', MODE.filter],
    ],
    (v) => v !== now && onMode(),
  );
  choice.set(now);
  const choiceRow = el('div', 'sode-gridpanel__find-choice', choice.node);
  host.prepend(choiceRow, boxes.srcs.wrap, boxes.dsts.wrap, mode);
  return {
    input: (kind) => boxes[kind].input,
    // 'srcs' or 'dsts' when node is in that box, else null.
    kindOf(node) {
      for (const k of ['srcs', 'dsts']) if (node instanceof Node && boxes[k].wrap.contains(node)) return k;
      return null;
    },
    // find is gridpanelfind.js state; counts[kind] is { n: matches, at: the current match's place from 1 }.
    paint(find, counts) {
      last = find.last;
      now = find.mode;
      if (sw.checked !== (now === 'filter')) sw.checked = now === 'filter';
      if (mode.dataset.mode !== now) {
        mode.dataset.mode = now;
        paintSides();
      }
      choice.set(now);
      for (const k of ['srcs', 'dsts']) {
        const b = boxes[k];
        const box = find[k];
        if (b.input.value !== box.text) b.input.value = box.text;
        if (b.wrap.dataset.mode !== find.mode) b.wrap.dataset.mode = find.mode;
        const word = `${MODE[find.mode]} ${NOUN[k]}`;
        if (b.input.placeholder !== word) b.input.placeholder = word;
        if (b.input.getAttribute('aria-label') !== word) b.input.setAttribute('aria-label', word);
        const c = counts[k];
        const text = !box.text.trim() ? '' : c.n ? `${c.at} of ${c.n}` : 'No match';
        if (b.count.firstChild.data !== text) b.count.firstChild.data = text;
        b.wrap.toggleAttribute('data-counted', !!text);
        for (const s of b.steps) {
          if (s.hidden !== !text) s.hidden = !text;
          if (s.disabled !== !c.n) s.disabled = !c.n;
        }
      }
    },
  };
}
