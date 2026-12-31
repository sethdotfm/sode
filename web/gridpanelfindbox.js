// The Source bar and Destination bar search boxes of a Grid panel. The rules are in gridpanelfind.js and
// the keys in gridpanelkeys.js (findBoxAction); the run (gridpanelrun.js) joins them.
import { el } from './core.js';
import { FIND_MODE as MODE, STEP_TIP, findStep, findModeSwitch } from './findmode.js';

const NOUN = { srcs: 'sources', dsts: 'destinations' };
const KEY = { srcs: 's', dsts: 'd' };
// The role's strip on the box, as on the main page's Source and Destination boxes.
const ROLE = { srcs: 'src', dsts: 'dst' };

// Each bar's step buttons point along it. Their tips are in findmode.js.
const STEPS = {
  srcs: [
    [-1, 'chevron-left', STEP_TIP[-1]],
    [1, 'chevron-right', STEP_TIP[1]],
  ],
  dsts: [
    [-1, 'chevron-up', STEP_TIP[-1]],
    [1, 'chevron-down', STEP_TIP[1]],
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
    const steps = STEPS[kind].map(([dir, name, tip]) => {
      const b = findStep(dir, name, tip, () => {
        onStep(kind, dir);
        input.focus();
      });
      b.hidden = true;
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
  // On a phone a focused box opens the keyboard, so a mode change leaves focus where it is.
  const mode = findModeSwitch('panel-find-mode', onMode, () => document.documentElement.dataset.layout !== 'phone' && boxes[last].input.focus());
  host.prepend(mode.choice, boxes.srcs.wrap, boxes.dsts.wrap, mode.node);
  return {
    input: (kind) => boxes[kind].input,
    // 'srcs' or 'dsts' when node is in that box, else null.
    kindOf(node) {
      for (const k of ['srcs', 'dsts']) if (node instanceof Node && boxes[k].wrap.contains(node)) return k;
      return null;
    },
    // find is gridpanelfind.js state; counts[kind] is { n: matches, at: the current match's place from 1, 0 for none }.
    paint(find, counts) {
      last = find.last;
      mode.set(find.mode);
      for (const k of ['srcs', 'dsts']) {
        const b = boxes[k];
        const box = find[k];
        if (b.input.value !== box.text) b.input.value = box.text;
        if (b.wrap.dataset.mode !== find.mode) b.wrap.dataset.mode = find.mode;
        const word = `${MODE[find.mode]} ${NOUN[k]}`;
        if (b.input.placeholder !== word) b.input.placeholder = word;
        if (b.input.getAttribute('aria-label') !== word) b.input.setAttribute('aria-label', word);
        const c = counts[k];
        const text = !box.text.trim() ? '' : !c.n ? 'No match' : c.at ? `${c.at} of ${c.n}` : `${c.n} ${c.n === 1 ? 'match' : 'matches'}`;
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
